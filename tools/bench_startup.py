#!/usr/bin/env python3
"""Measure desktop app startup time until the full UI is rendered (Windows).

The primary metric is T_full: time from launching the executable until the
window client area matches a calibrated "fully loaded" reference screenshot
and stays visually stable. This is framework-independent, so Go/MyGo, Tauri,
and Electron apps can be compared fairly.

Three modes:
  --calibrate          capture the "fully loaded" reference for one app
  --exe ...            measure a single app
  --suite apps.json    interleaved, rotating-order comparison of several apps

Requirements: Python 3.9+, `python -m pip install mss pillow`
"""

import argparse
import csv
import ctypes
import json
import math
import statistics
import subprocess
import sys
import time
from ctypes import wintypes
from pathlib import Path

IMPORT_ERROR = None
try:
    from PIL import Image, ImageChops, ImageStat
    import mss
except ImportError as exc:
    IMPORT_ERROR = exc

try:
    ctypes.windll.shcore.SetProcessDpiAwareness(2)
except Exception:
    ctypes.windll.user32.SetProcessDPIAware()

user32 = ctypes.windll.user32
WNDENUMPROC = ctypes.WINFUNCTYPE(wintypes.BOOL, wintypes.HWND, wintypes.LPARAM)
user32.EnumWindows.argtypes = [WNDENUMPROC, wintypes.LPARAM]
user32.GetWindowRect.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.RECT)]
user32.GetWindowThreadProcessId.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.DWORD)]
user32.IsWindowVisible.argtypes = [wintypes.HWND]
user32.GetClientRect.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.RECT)]
user32.ClientToScreen.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.POINT)]
user32.GetWindowTextLengthW.argtypes = [wintypes.HWND]
user32.GetWindowTextW.argtypes = [wintypes.HWND, wintypes.LPWSTR, ctypes.c_int]
user32.ShowWindow.argtypes = [wintypes.HWND, ctypes.c_int]
user32.SetWindowPos.argtypes = [
    wintypes.HWND, wintypes.HWND, ctypes.c_int, ctypes.c_int,
    ctypes.c_int, ctypes.c_int, wintypes.UINT,
]
user32.SetForegroundWindow.argtypes = [wintypes.HWND]
user32.GetForegroundWindow.restype = wintypes.HWND
user32.SwitchToThisWindow.argtypes = [wintypes.HWND, wintypes.BOOL]

REF_SIZE = (160, 100)
FIELDS = [
    "name", "mode", "run", "warmup", "t_window_ms", "t_first_content_ms",
    "t_full_ms", "wait_ms", "settle_ms", "ref_diff", "client_size", "title",
]


def focus_window(hwnd):
    """Keep the target window on top so screen grabs never capture an occluding app."""
    user32.ShowWindow(hwnd, 9)  # SW_RESTORE
    user32.SetWindowPos(hwnd, ctypes.c_void_p(-1), 0, 0, 0, 0, 0x0001 | 0x0002 | 0x0040)
    user32.SwitchToThisWindow(hwnd, True)
    user32.SetForegroundWindow(hwnd)


def ensure_on_screen(hwnd, monitor):
    """Shift an off-screen window into the virtual desktop without resizing; return (dx, dy)."""
    wrect = wintypes.RECT()
    if not user32.GetWindowRect(hwnd, ctypes.byref(wrect)):
        return 0, 0
    left, top = monitor["left"], monitor["top"]
    right, bottom = left + monitor["width"], top + monitor["height"]
    dx = max(0, left - wrect.left) - max(0, wrect.right - right)
    dy = max(0, top - wrect.top) - max(0, wrect.bottom - bottom)
    if dx or dy:
        # SWP_NOSIZE | SWP_NOZORDER | SWP_SHOWWINDOW
        user32.SetWindowPos(
            hwnd, ctypes.c_void_p(0), wrect.left + dx, wrect.top + dy, 0, 0,
            0x0001 | 0x0004 | 0x0040,
        )
    return dx, dy


def find_window(pid, title_hint):
    """Return (hwnd, title, (left, top, right, bottom)) of the main visible window."""
    result = []

    @WNDENUMPROC
    def callback(hwnd, _):
        if not user32.IsWindowVisible(hwnd):
            return True
        wpid = wintypes.DWORD()
        user32.GetWindowThreadProcessId(hwnd, ctypes.byref(wpid))
        length = user32.GetWindowTextLengthW(hwnd)
        buf = ctypes.create_unicode_buffer(length + 1)
        user32.GetWindowTextW(hwnd, buf, length + 1)
        title = buf.value
        owns = wpid.value == pid
        if not owns and title_hint:
            owns = title_hint.lower() in title.lower()
        if not owns:
            return True
        rect = wintypes.RECT()
        if not user32.GetClientRect(hwnd, ctypes.byref(rect)):
            return True
        width, height = rect.right - rect.left, rect.bottom - rect.top
        if width < 600 or height < 400:
            return True
        point = wintypes.POINT(0, 0)
        user32.ClientToScreen(hwnd, ctypes.byref(point))
        result.append((hwnd, title, (point.x, point.y, point.x + width, point.y + height)))
        return True

    user32.EnumWindows(callback, 0)
    return result[0] if result else None


def grab_client(sct, monitor, rect):
    """Capture the visible part of the client area as a small grayscale image."""
    left = max(rect[0], monitor["left"])
    top = max(rect[1], monitor["top"])
    right = min(rect[2], monitor["left"] + monitor["width"])
    bottom = min(rect[3], monitor["top"] + monitor["height"])
    if right - left < 200 or bottom - top < 200:
        return None, None
    raw = sct.grab({"left": left, "top": top, "width": right - left, "height": bottom - top})
    full = Image.frombytes("RGB", raw.size, raw.bgra, "raw", "BGRX")
    small = full.convert("L").resize(REF_SIZE)
    return small, full


def mean_diff(a, b):
    return ImageStat.Stat(ImageChops.difference(a, b)).mean[0]


def center_diff(a, b):
    """Difference in the central 50% region (catches centered loading spinners)."""
    w, h = a.size
    box = (w // 4, h // 4, w * 3 // 4, h * 3 // 4)
    return mean_diff(a.crop(box), b.crop(box))


def edge_density(img):
    """Fraction of strong horizontal/vertical gradients; near zero on splash screens."""
    w, h = img.size
    dx = ImageChops.difference(img.crop((0, 0, w - 1, h)), img.crop((1, 0, w, h)))
    dy = ImageChops.difference(img.crop((0, 0, w, h - 1)), img.crop((0, 1, w, h)))
    n = (w - 1) * (h - 1)
    return (sum(dx.histogram()[17:]) + sum(dy.histogram()[17:])) / (2 * n)


def kill_processes(names, force=True):
    for name in names:
        cmd = ["taskkill", "/T"] + (["/F"] if force else []) + ["/IM", name]
        subprocess.run(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def wait_for_exit(names, timeout=8.0):
    deadline = time.perf_counter() + timeout
    while time.perf_counter() < deadline:
        out = subprocess.run(
            ["tasklist", "/FO", "CSV", "/NH"], capture_output=True, text=True, errors="ignore"
        ).stdout.lower()
        if not any(name.lower() in out for name in names):
            return True
        time.sleep(0.2)
    return False


def launch_and_measure(args, reference, ref_edge, cal_size):
    with mss.MSS() as sct:
        monitor = sct.monitors[0]
        interval = 1.0 / args.fps
        t0 = time.perf_counter()
        proc = subprocess.Popen([args.exe] + args.launch_args)
        t_window = None
        t_first_content = None
        t_full = None
        final_ref_diff = None
        title = ""
        prev = None
        stable_times = []
        stable_first_full = None
        evidence = None
        client_size = ""

        while time.perf_counter() - t0 < args.timeout:
            frame_start = time.perf_counter()
            info = find_window(proc.pid, args.title)
            if info:
                hwnd, title, rect = info
                if t_window is None:
                    t_window = (frame_start - t0) * 1000
                focus_window(hwnd)
                if user32.GetForegroundWindow() != hwnd:
                    prev, stable_times, stable_first_full = None, [], None
                    time.sleep(max(0.0, interval - (time.perf_counter() - frame_start)))
                    continue
                if not client_size:
                    dx, dy = ensure_on_screen(hwnd, monitor)
                    rect = (rect[0] + dx, rect[1] + dy, rect[2] + dx, rect[3] + dy)
                small, full = grab_client(sct, monitor, rect)
                if small is not None:
                    if not client_size:
                        client_size = f"{full.width}x{full.height}"
                        if cal_size and (full.width, full.height) != cal_size:
                            sys.exit(
                                f"[{args.name}] client {full.width}x{full.height} "
                                f"!= calibrated {cal_size[0]}x{cal_size[1]}; "
                                "aborting run. Recalibrate at this size."
                            )
                    stddev = ImageStat.Stat(small).stddev[0]
                    blank_ok = stddev >= args.blank_stddev
                    density = edge_density(small)
                    content_like = blank_ok and density >= args.edge_ratio * ref_edge
                    if not blank_ok:
                        t_first_content = None
                    elif t_first_content is None and content_like:
                        t_first_content = (frame_start - t0) * 1000
                    ref_diff = mean_diff(small, reference) if reference is not None else None
                    c_diff = center_diff(small, reference) if reference is not None else None
                    frame_diff = mean_diff(small, prev) if prev is not None else 0.0
                    ref_ok = (
                        ref_diff is None
                        or (
                            ref_diff <= args.ref_tol
                            and c_diff <= args.center_tol
                            and density >= args.edge_ratio * ref_edge
                        )
                    )
                    if blank_ok and ref_ok and frame_diff < args.diff_tol:
                        if not stable_times:
                            stable_first_full = full
                        stable_times.append(frame_start)
                    else:
                        stable_times, stable_first_full = [], None
                    prev = small
                    final_ref_diff = ref_diff
                    if len(stable_times) >= args.stable and (reference is not None or blank_ok):
                        t_full = (stable_times[0] - t0) * 1000
                        evidence = stable_first_full
                        break
                else:
                    prev, stable_times, stable_first_full = None, [], None
            else:
                prev, stable_times, stable_first_full = None, [], None
            time.sleep(max(0.0, interval - (time.perf_counter() - frame_start)))

        if args.evidence and evidence is not None:
            args.evidence_dir.mkdir(parents=True, exist_ok=True)
            evidence.save(args.evidence_dir / f"{args.name}-full.png")

    return {
        "t_window_ms": "" if t_window is None else round(t_window, 1),
        "t_first_content_ms": "" if t_first_content is None else round(t_first_content, 1),
        "t_full_ms": "" if t_full is None else round(t_full, 1),
        "wait_ms": ""
        if t_window is None or t_full is None
        else round(t_full - t_window, 1),
        "settle_ms": ""
        if t_first_content is None or t_full is None
        else round(t_full - t_first_content, 1),
        "ref_diff": "" if final_ref_diff is None else round(final_ref_diff, 2),
        "client_size": client_size,
        "title": title,
    }


def calibrate(args):
    """Wait until a stable, non-blank UI appears before saving the reference."""
    with mss.MSS() as sct:
        monitor = sct.monitors[0]
        proc = subprocess.Popen([args.exe] + args.launch_args)
        interval = 1.0 / args.fps
        prev = None
        stable = []
        ready = None
        moved = False
        deadline = time.perf_counter() + args.timeout
        while time.perf_counter() < deadline:
            frame_start = time.perf_counter()
            info = find_window(proc.pid, args.title)
            if info:
                hwnd, title, rect = info
                focus_window(hwnd)
                if not moved:
                    dx, dy = ensure_on_screen(hwnd, monitor)
                    rect = (rect[0] + dx, rect[1] + dy, rect[2] + dx, rect[3] + dy)
                    moved = True
                small, full = grab_client(sct, monitor, rect)
                if small is not None:
                    stddev = ImageStat.Stat(small).stddev[0]
                    frame_diff = mean_diff(small, prev) if prev is not None else 0.0
                    ok = stddev >= args.blank_stddev and edge_density(small) >= 0.01
                    if ok and frame_diff < args.diff_tol:
                        stable.append(frame_start)
                    else:
                        stable = []
                    prev = small
                    if len(stable) >= args.stable:
                        ready = (title, full)
                        break
            time.sleep(max(0.0, interval - (time.perf_counter() - frame_start)))

        if ready is None:
            sys.exit("Calibration failed: no stable non-blank UI within --timeout. "
                     "Check --exe / --title / --blank-stddev.")
        title, full = ready
        time.sleep(args.calibrate_delay)
        info = find_window(proc.pid, args.title)
        if info is None:
            sys.exit("Calibration failed: main window disappeared after loading.")
        hwnd, title, rect = info
        dx, dy = ensure_on_screen(hwnd, monitor)
        rect = (rect[0] + dx, rect[1] + dy, rect[2] + dx, rect[3] + dy)
        small, full = grab_client(sct, monitor, rect)
        if full is None:
            sys.exit("Calibration failed: client area is not visible on screen.")
        args.reference.parent.mkdir(parents=True, exist_ok=True)
        small.save(args.reference)
        full.save(args.reference.with_name(args.reference.stem + "-full.png"))
        args.reference.with_suffix(".size").write_text(f"{full.width} {full.height}")
        print(f"Saved reference for '{title}' to {args.reference} (client {full.width}x{full.height})")
    exe_name = Path(args.exe).name
    kill_processes(list(dict.fromkeys(args.kill + [exe_name])))


def summarize(values):
    if not values:
        return "n/a"
    values = sorted(values)
    p95 = values[math.ceil(0.95 * len(values)) - 1]
    return (
        f"P50={statistics.median(values):.1f} ms  "
        f"P95={p95:.1f} ms  "
        f"min={min(values):.1f} ms  max={max(values):.1f} ms  (n={len(values)})"
    )


def load_reference(name):
    ref = Path("tools/references") / f"{name.lower()}.png"
    if not ref.exists():
        sys.exit(f"Reference not found: {ref}. Run with --calibrate first.")
    size_file = ref.with_suffix(".size")
    cal_size = tuple(map(int, size_file.read_text().split())) if size_file.exists() else None
    img = Image.open(ref).convert("L").resize(REF_SIZE)
    return img, edge_density(img), cal_size


def write_csv(out, rows):
    out.parent.mkdir(parents=True, exist_ok=True)
    with out.open("w", newline="", encoding="utf-8") as fh:
        writer = csv.DictWriter(fh, fieldnames=FIELDS)
        writer.writeheader()
        writer.writerows(rows)


def print_summary(label, rows, runs):
    def col(key):
        return [float(r[key]) for r in rows if not r["warmup"] and r[key] != ""]

    measured, windows = col("t_full_ms"), col("t_window_ms")
    content, waits, settles = col("t_first_content_ms"), col("wait_ms"), col("settle_ms")
    print(f"\n[{label}] T_full ({len(measured)}/{runs} ok): {summarize(measured)}")
    print(f"[{label}] T_window ({len(windows)}/{runs} ok): {summarize(windows)}")
    print(f"[{label}] T_first_content ({len(content)}/{runs} ok): {summarize(content)}")
    print(f"[{label}] Wait (T_full - T_window): {summarize(waits)}")
    print(f"[{label}] Settle (T_full - T_first_content): {summarize(settles)}")


def app_args(args, app):
    """Build the namespace expected by launch_and_measure for one app."""
    ns = argparse.Namespace(
        name=app["name"],
        exe=app["exe"],
        kill=app.get("kill", []),
        launch_args=app.get("launch_args", []),
        title=app.get("title"),
        fps=args.fps,
        ref_tol=args.ref_tol,
        center_tol=args.center_tol,
        edge_ratio=args.edge_ratio,
        diff_tol=args.diff_tol,
        stable=args.stable,
        blank_stddev=args.blank_stddev,
        timeout=args.timeout,
        evidence=args.evidence,
        evidence_dir=args.out_dir / "evidence" / app["name"].lower(),
        mode=args.mode,
    )
    ns.kill_webview2 = args.kill_webview2 and app.get("webview2", False)
    return ns


def run_suite(args):
    """Interleaved rotating-order comparison driven by a JSON app list."""
    apps = json.loads(args.suite.read_text(encoding="utf-8"))
    if not apps:
        sys.exit("Suite config has no apps.")
    refs = {a["name"]: load_reference(a["name"]) for a in apps}
    rows = {a["name"]: [] for a in apps}
    all_kill = [k for a in apps for k in a.get("kill", [])]
    total = args.warmup + args.runs

    for round_idx in range(total):
        shift = round_idx % len(apps)
        order = apps[shift:] + apps[:shift]
        for app in order:
            name = app["name"]
            cfg = app_args(args, app)
            # Clear all apps so a previous topmost window cannot cover the next one.
            # In warm mode only the target app is closed gracefully; others are force-killed.
            other_kill = [k for a in apps if a["name"] != name for k in a.get("kill", [])]
            b_kill = list(cfg.kill)
            kill_processes(other_kill, force=True)
            kill_processes(b_kill, force=(args.mode == "cold"))
            if cfg.kill_webview2:
                kill_processes(["msedgewebview2.exe"], force=True)
            watch = other_kill + b_kill + [Path(app["exe"]).name]
            if not wait_for_exit(watch):
                sys.exit(f"[{name}] previous instance did not exit; aborting round {round_idx + 1}.")
            time.sleep(args.cold_settle if args.mode == "cold" else args.warm_settle)
            reference, ref_edge, cal_size = refs[name]
            row = launch_and_measure(cfg, reference, ref_edge, cal_size)
            row.update({
                "name": name, "mode": args.mode, "run": round_idx + 1,
                "warmup": round_idx < args.warmup,
            })
            rows[name].append(row)
            print(
                f"[round {round_idx + 1}/{total}] {name} "
                f"({'warmup' if row['warmup'] else 'measured'}): "
                f"T_window={row['t_window_ms'] or 'timeout'} ms  "
                f"T_first_content={row['t_first_content_ms'] or 'timeout'} ms  "
                f"T_full={row['t_full_ms'] or 'timeout'} ms  "
                f"wait={row['wait_ms']} ms  settle={row['settle_ms']} ms"
            )

    for app in apps:
        name = app["name"]
        out = args.out_dir / f"{name.lower()}.csv"
        write_csv(out, rows[name])
        print_summary(name, rows[name], args.runs)
        print(f"CSV: {out}")


def add_common_args(parser):
    parser.add_argument("--mode", choices=["cold", "warm"], default="cold", help="cold = force kill, warm = graceful close")
    parser.add_argument("--runs", "--rounds", dest="runs", type=int, default=10,
                        help="Measured runs per app (alias: --rounds)")
    parser.add_argument("--warmup", type=int, default=1)
    parser.add_argument("--cold-settle", type=float, default=5.0, help="Seconds to wait after killing processes in cold mode")
    parser.add_argument("--warm-settle", type=float, default=0.5, help="Seconds to wait after the previous instance exits in warm mode")
    parser.add_argument("--evidence", action="store_true", help="Save the T_full-frame screenshot (default: off)")
    parser.add_argument("--fps", type=int, default=30)
    parser.add_argument("--ref-tol", type=float, default=18.0, help="Max grayscale diff vs reference (0-255)")
    parser.add_argument("--center-tol", type=float, default=12.0, help="Max grayscale diff in the central 50%% region (0-255)")
    parser.add_argument("--edge-ratio", type=float, default=0.6, help="Min fraction of the reference's edge density (rejects splash screens)")
    parser.add_argument("--diff-tol", type=float, default=1.0, help="Max frame-to-frame diff for stability (0-255)")
    parser.add_argument("--stable", type=int, default=3, help="Consecutive stable frames required")
    parser.add_argument("--blank-stddev", type=float, default=3.0, help="Min grayscale stddev to reject blank pages")
    parser.add_argument("--timeout", type=float, default=60.0, help="Max seconds to wait per run")
    parser.add_argument("--kill-webview2", dest="kill_webview2", action="store_true", default=None,
                        help="Kill all msedgewebview2.exe before each run (suite default: on; single-app default: off)")
    parser.add_argument("--no-kill-webview2", dest="kill_webview2", action="store_false",
                        help="Keep WebView2 warm (control group)")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--name", help="App label, e.g. WireReq (single-app / calibrate mode)")
    parser.add_argument("--exe", help="Path to the executable (single-app / calibrate mode)")
    parser.add_argument("--suite", type=Path, help="JSON app list for interleaved rotating-order comparison")
    parser.add_argument("--out-dir", type=Path, default=Path("results"), help="Output directory for CSVs (suite mode)")
    parser.add_argument("--launch-args", nargs="*", default=[], help="Extra launch arguments")
    parser.add_argument("--kill", nargs="*", default=[], help="Process image names to close, e.g. WireReq.exe")
    parser.add_argument("--title", default=None, help="Required substring in the main window title (also enables PID-independent matching)")
    parser.add_argument("--calibrate", action="store_true", help="Capture the reference screenshot instead of measuring")
    parser.add_argument("--calibrate-delay", type=float, default=2.0, help="Extra settle seconds after the UI becomes stable")
    parser.add_argument("--reference", type=Path, default=None)
    parser.add_argument("--out", type=Path, default=None)
    parser.add_argument("--evidence-dir", type=Path, default=None)
    add_common_args(parser)
    args = parser.parse_args()

    if IMPORT_ERROR is not None:
        sys.exit(f"Missing dependency ({IMPORT_ERROR}). Run: python -m pip install mss pillow")

    if args.suite:
        if args.kill_webview2 is None:
            args.kill_webview2 = True
        run_suite(args)
        return

    if args.kill_webview2 is None:
        args.kill_webview2 = False

    if not args.name or not args.exe:
        sys.exit("--name and --exe are required unless --suite is given.")

    if args.reference is None:
        args.reference = Path("tools/references") / f"{args.name.lower()}.png"
    if args.out is None:
        args.out = Path("results") / f"{args.name.lower()}.csv"
    if args.evidence_dir is None:
        args.evidence_dir = Path("results/evidence") / args.name.lower()

    if args.calibrate:
        calibrate(args)
        return

    if not args.reference.exists():
        sys.exit(f"Reference image not found: {args.reference}. Run with --calibrate first.")
    reference, ref_edge, cal_size = load_reference(args.name)

    kill_names = list(args.kill) + (["msedgewebview2.exe"] if args.kill_webview2 else [])
    rows = []
    for i in range(args.warmup + args.runs):
        kill_processes(kill_names, force=(args.mode == "cold"))
        if not wait_for_exit(kill_names + [Path(args.exe).name]):
            sys.exit(f"[{args.name}] previous instance did not exit; aborting run {i + 1}. "
                     "Check tray helpers / close-window confirmation in warm mode.")
        time.sleep(args.cold_settle if args.mode == "cold" else args.warm_settle)
        row = launch_and_measure(args, reference, ref_edge, cal_size)
        row["run"] = i + 1
        row["warmup"] = i < args.warmup
        row["mode"] = args.mode
        row["name"] = args.name
        rows.append(row)
        print(
            f"[{args.name}] run {row['run']} ({'warmup' if row['warmup'] else 'measured'}): "
            f"T_window={row['t_window_ms'] or 'timeout'} ms  "
            f"T_first_content={row['t_first_content_ms'] or 'timeout'} ms  "
            f"T_full={row['t_full_ms'] or 'timeout'} ms  "
            f"wait={row['wait_ms']} ms  settle={row['settle_ms']} ms  ref_diff={row['ref_diff']}"
        )

    write_csv(args.out, rows)
    print_summary(args.name, rows, args.runs)
    print(f"CSV: {args.out}")


if __name__ == "__main__":
    main()
