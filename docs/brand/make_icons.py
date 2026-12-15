"""Regenerate WireReq icon assets. Requires Pillow; see requirements.txt."""

import os
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

OUT = Path(__file__).resolve().parent / "out"
OUT.mkdir(parents=True, exist_ok=True)
S = 4
BG = (19, 26, 36, 255)
BLUE = (91, 156, 255, 255)
GREEN = (52, 211, 153, 255)
TRANS = (0, 0, 0, 0)

def canvas(): return Image.new("RGBA", (1024*S, 1024*S), TRANS)
def sc(v): return int(v*S)
def down(img, size=1024): return img.resize((size, size), Image.LANCZOS)

def base(d):
    d.rounded_rectangle([sc(64), sc(64), sc(960), sc(960)], radius=sc(200), fill=BG)

def line(d, pts, width, color=BLUE):
    d.line([(sc(x), sc(y)) for x, y in pts], fill=color, width=sc(width), joint="curve")
    r = sc(width)/2
    for x, y in (pts[0], pts[-1]):
        d.ellipse([sc(x)-r, sc(y)-r, sc(x)+r, sc(y)+r], fill=color)

def arrow(d, x1, x2, y, width, headw, headh, color=GREEN):
    line(d, [(x1, y), (x2-headw*0.55, y)], width, color)
    d.polygon([(sc(x2), sc(y)), (sc(x2-headw), sc(y-headh/2)),
               (sc(x2-headw), sc(y+headh/2))], fill=color)

# A+ 最终：蓝导线缩到左侧并带端点，绿箭头从线间穿出并越出右端
def icon_final():
    img = canvas(); d = ImageDraw.Draw(img); base(d)
    line(d, [(232, 400), (660, 400)], 76)
    line(d, [(232, 624), (660, 624)], 76)
    arrow(d, 300, 884, 512, 72, 178, 190)
    return down(img)

# 上一版 A（留作决策记录）
def icon_a():
    img = canvas(); d = ImageDraw.Draw(img); base(d)
    line(d, [(232, 402), (688, 402)], 76)
    line(d, [(232, 622), (688, 622)], 76)
    arrow(d, 236, 856, 512, 72, 178, 190)
    return down(img)

def icon_b():
    img = canvas(); d = ImageDraw.Draw(img); base(d)
    d.ellipse([sc(382), sc(382), sc(642), sc(642)], fill=BLUE)
    line(d, [(232, 512), (382, 512)], 64, GREEN)
    line(d, [(642, 512), (792, 512)], 64, GREEN)
    d.polygon([(sc(196), sc(512)), (sc(268), sc(438)), (sc(268), sc(586))], fill=GREEN)
    d.polygon([(sc(828), sc(512)), (sc(756), sc(438)), (sc(756), sc(586))], fill=GREEN)
    return down(img)

def icon_c():
    img = canvas(); d = ImageDraw.Draw(img); base(d)
    line(d, [(226, 356), (352, 668), (512, 470), (672, 668), (798, 356)], 92)
    return down(img)

icons = {"final": icon_final(), "a": icon_a(), "b": icon_b(), "c": icon_c()}

SVG_HEAD = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">\n'
SVG_BASE = '  <rect x="64" y="64" width="896" height="896" rx="200" fill="#131A24"/>\n'
def svg_line(pts, w, color="#5B9CFF"):
    d = "M " + " L ".join(f"{x} {y}" for x, y in pts)
    return (f'  <path d="{d}" fill="none" stroke="{color}" stroke-width="{w}" '
            f'stroke-linecap="round" stroke-linejoin="round"/>\n')

svg_final = (SVG_HEAD + SVG_BASE
    + svg_line([(232, 400), (660, 400)], 76)
    + svg_line([(232, 624), (660, 624)], 76)
    + svg_line([(300, 512), (786, 512)], 72, "#34D399")
    + '  <polygon points="884,512 706,417 706,607" fill="#34D399"/>\n</svg>\n')
svg_a = (SVG_HEAD + SVG_BASE
    + svg_line([(232, 402), (688, 402)], 76)
    + svg_line([(232, 622), (688, 622)], 76)
    + svg_line([(236, 512), (756, 512)], 72, "#34D399")
    + '  <polygon points="856,512 678,417 678,607" fill="#34D399"/>\n</svg>\n')
svg_b = (SVG_HEAD + SVG_BASE
    + '  <circle cx="512" cy="512" r="130" fill="#5B9CFF"/>\n'
    + svg_line([(232, 512), (382, 512)], 64, "#34D399")
    + svg_line([(642, 512), (792, 512)], 64, "#34D399")
    + '  <polygon points="196,512 268,438 268,586" fill="#34D399"/>\n'
    + '  <polygon points="828,512 756,438 756,586" fill="#34D399"/>\n</svg>\n')
svg_c = (SVG_HEAD + SVG_BASE
    + svg_line([(226, 356), (352, 668), (512, 470), (672, 668), (798, 356)], 92)
    + '</svg>\n')

open(f"{OUT}/icon.svg", "w").write(svg_final)
open(f"{OUT}/alt-a.svg", "w").write(svg_a)
open(f"{OUT}/alt-b.svg", "w").write(svg_b)
open(f"{OUT}/alt-c.svg", "w").write(svg_c)

icons["final"].save(f"{OUT}/icon.png")
for s in (16, 32, 48, 256):
    icons["final"].resize((s, s), Image.LANCZOS).save(f"{OUT}/icon-{s}.png")
icons["final"].save(f"{OUT}/icon.ico", sizes=[(16,16),(32,32),(48,48),(256,256)])

W, H = 1640, 570
prev = Image.new("RGB", (W, H), "#F7F8FA")
dp = ImageDraw.Draw(prev)
fp = next((p for p in ["/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
                       "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc"]
           if os.path.exists(p)), None)
def font(sz): return ImageFont.truetype(fp, sz) if fp else ImageFont.load_default()
f_title, f_lab, f_small = font(26), font(19), font(15)
dp.text((40, 20), "WireReq  最终图标 A+ 与备选对比", fill="#1A2230", font=f_title)
dp.text((40, 58), "蓝导线带端点、绿箭头越出右端 = Wire 上发出的 Req；不加文字与渐变，16px 仍可辨", fill="#8A94A2", font=f_small)

items = [
    ("final", 40,  "A+  最终选用", "线与箭头分层，16px 最清晰"),
    ("a",     440, "A  上一版",   "三条平行横线，小尺寸易糊"),
    ("b",     840, "B  节点双向", "语义直白但元素偏多"),
    ("c",    1240, "C  几何 W",  "最简，看不出 API 工具"),
]
for k, x, title, sub in items:
    im = icons[k].resize((240, 240), Image.LANCZOS)
    prev.paste(im, (x, 96), im)
    dp.rectangle([x-1, 95, x+241, 337], outline="#CCD3DD", width=1)
    dp.text((x, 350), title, fill="#1A2230" if k=="final" else "#3A4452", font=f_lab)
    dp.text((x, 382), sub, fill="#6B7686", font=f_small)
    dp.line([(x, 424), (x+240, 424)], fill="#E1E6ED", width=1)
    for i, s in enumerate((16, 32, 64)):
        small = icons[k].resize((s, s), Image.LANCZOS)
        prev.paste(small, (x + 4 + i*70, 448), small)
    dp.text((x, 524), "16      32      64 px", fill="#8A94A2", font=f_small)
prev.save(f"{OUT}/preview-final.png")

open(f"{OUT}/README.md", "w").write("""# WireReq 最终图标（A+）

## 用哪张
把 `icon.png`（1024x1024 RGBA）覆盖到仓库 `resources/icon.png` 即可。
MyGo 在 `go tool mygo build` 时自动转 macOS .icns、Windows EXE 图标资源、
Linux desktop entry 图标；`mygo.json` 不需要加 icon 字段。

## 文件
- `icon.svg`     唯一真源（改这里再跑 make_icons.py 导出）
- `icon.png`     落库用
- `icon-16/32/48/256.png`, `icon.ico`  多尺寸导出，用于小尺寸验收
- `alt-a.svg` / `alt-b.svg` / `alt-c.svg`  备选，仅作决策记录，不参与构建
- `preview-final.png`  四方案对比 + 16/32/64px 演示
- `make_icons.py` 生成脚本（Pillow，4x 超采样）

## 入库位置建议
    resources/icon.png          构建输入（唯一必需）
    docs/brand/wirereq-mark.svg  SVG 真源
    docs/brand/make_icons.py     导出脚本
    docs/brand/alternatives/     三个备选 SVG
其余 PNG / ICO / preview 不入库，需要时脚本再生成，避免被 MyGo 复制进每个安装包。

## 约束
不放文字、不用渐变/3D/插画；#131A24 底 + #5B9CFF 蓝 + #34D399 青绿；
避开橙色；圆角方底 (64,64)-(960,960)，四周留 64/1024 安全边距。
""")
print("files:", sorted(os.listdir(OUT)))
