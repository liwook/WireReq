package appui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	grpcPlain   = "plain"
	grpcTLSMode = "tls"
)

type grpcStreamState struct {
	mu       sync.Mutex
	session  *grpcengine.StreamSession
	cancel   context.CancelFunc
	live     *responseVariant
	timeline strings.Builder
	seq      int
	start    time.Time
}

func securityMode(tls bool) string {
	if tls {
		return grpcTLSMode
	}
	return grpcPlain
}

const (
	grpcLockOpenSVG   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6b7280" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 7.6-1.7"/></svg>`
	grpcLockClosedSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#16a34a" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/></svg>`
)

var (
	grpcLockOpenIcon       = ui.MustParseSVG([]byte(grpcLockOpenSVG))
	grpcLockClosedIcon     = ui.MustParseSVG([]byte(grpcLockClosedSVG))
	grpcLockOpenMenuIcon   = mustOwnColorMenuIcon(grpcLockOpenSVG)
	grpcLockClosedMenuIcon = mustOwnColorMenuIcon(grpcLockClosedSVG)
)

func mustOwnColorMenuIcon(doc string) *mygo.MenuIcon {
	icon, err := mygo.NewMenuIconSVG(ui.MustParseSVG([]byte(doc)), false)
	if err != nil {
		panic(err)
	}
	return icon
}

func grpcTLSColor() s.Color {
	return s.LightDark(s.Hex("#16a34a"), s.Hex("#4ade80"))
}

func grpcSecuritySelector(value *ui.Signal[string]) ui.Element {
	return ui.Box().Style(grpcSecurityStyle).Children(func() {
		ui.Show(func() bool { return value.Get() == grpcTLSMode },
			func() {
				grpcSecurityMenuButton(value, grpcLockClosedIcon, "gRPCs", s.TextColor(grpcTLSColor()))
			},
			func() {
				grpcSecurityMenuButton(value, grpcLockOpenIcon, "gRPC", s.Attr{})
			})
	})
}

func grpcSecurityMenuButton(value *ui.Signal[string], icon *ui.SVG, label string, color s.Attr) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(0, 6), s.Gap(2), color).Children(func() {
		ui.Icon(icon).Style(s.Width(13), s.Height(13), s.NoShrink(true))
		ui.PopoverMenuButton(label, func(m *ui.Menu) {
			m.MaxWidth(136)
			m.ItemStyle(s.Height(28), s.Padding(3, 8))
			m.Item("gRPC").Icon(grpcLockOpenMenuIcon).Checked(value.Get() == grpcPlain).
				OnClick(func() { value.Set(grpcPlain) })
			m.Item("gRPC TLS").Icon(grpcLockClosedMenuIcon).Checked(value.Get() == grpcTLSMode).
				OnClick(func() { value.Set(grpcTLSMode) })
		}, ui.PopoverMenuButtonOptions{
			Item: s.Height(28),
		}).Label(locales.Msg0523()).Style(s.Grow(1), s.MinWidth(0), s.Height(30),
			s.Padding(0, 0), s.Background(s.Transparent), s.BorderWidth(0),
			s.Hover(s.Background(accentStrong)), s.Hover(s.TextColor(s.Palette.AccentText)))
	})
}

func (a *App) grpcWorkspace(req *request) {
	ui.SplitVertical(a.requestHeight,
		func() { a.grpcRequest(req) },
		func() { a.httpResponse(req) },
	).Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 520, SecondMin: 220}).
		Reset(requestHeightDefault).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) grpcRequest(req *request) {
	ui.Watch(req.grpcFullMethod.Get, func(value, _ string) {
		if service, method, ok := strings.Cut(value, "/"); ok {
			req.grpcService.Set(service)
			req.grpcMethod.Set(method)
		}
	})
	ui.Watch(req.grpcSecurity.Get, func(value, _ string) {
		req.grpcTLS.Set(value == grpcTLSMode)
	})
	// Load methods for already-configured requests when their tab opens.
	ui.Current().After(0, func() {
		if len(req.grpcMethods.Peek()) == 0 && !req.grpcLoading.Peek() {
			a.loadGRPCMethods(req)
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(requestBarStyle).Children(func() {
			grpcSecuritySelector(req.grpcSecurity)
			ui.TextInput(req.grpcAddress).Placeholder(locales.Msg0522()).Label(locales.Msg0522()).
				Style(requestURLStyle)
			ui.Show(func() bool { return !req.grpcCalling.Get() },
				func() {
					ui.PrimaryButton(locales.Msg0536).Label(locales.Msg0536()).
						Tooltip(shortcutTooltip(locales.Msg0536(), ui.Cmd, ui.KeyEnter)).
						OnClick(func() { a.invokeGRPC(req) }).Style(requestSendStyle)
				},
				func() {
					ui.Button(locales.Msg0018).Label(locales.Msg0018()).
						Tooltip(shortcutTooltip(locales.Msg0074(), ui.Cmd, ui.KeyPeriod) + " 或 " + ui.ShortcutText(0, ui.KeyEscape)).
						OnClick(func() { a.cancelGRPC(req) }).Style(requestSendStyle)
				})
		})

		ui.Show(func() bool {
			return req.grpcLoadErr.Get() != "" &&
				(req.grpcProtoSrc.Get() == protoFiles || strings.TrimSpace(req.grpcAddress.Get()) != "")
		}, func() {
			ui.Box().Style(wsErrorBarStyle).Children(func() {
				ui.Text(req.grpcLoadErr).Style(wsErrorTextStyle).Selectable()
			})
		})

		ui.Row().Style(optionTabsRowStyle).Children(func() {
			tabs := ui.Tabs(req.grpcSection, locales.Msg0532(), locales.Msg0533(), locales.Msg0526())
			tabs.Label(locales.Msg0076())
		})

		ui.Box().Style(requestContentStyle).Children(func() {
			a.grpcMessagePanel(req).Hidden(func() bool { return req.grpcSection.Get() != 0 })
			kvPanel(req.grpcMetadata).Hidden(func() bool { return req.grpcSection.Get() != 1 })
			a.grpcProtoPanel(req).Hidden(func() bool { return req.grpcSection.Get() != 2 })
		})
	})
}

func (a *App) grpcMessagePanel(req *request) ui.Element {
	return ui.Column().Style(panelFillStyle).Children(func() {
		ui.Box().Style(editorFrameStyle).Children(func() {
			editor.View(req.grpcMessage).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		ui.Show(func() bool { return req.grpcStreaming.Get() }, func() {
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Checkbox(req.grpcClearAfterSend, locales.Msg0568())
				ui.Show(func() bool { return !req.grpcStreamEnding.Get() }, func() {
					ui.Button(locales.Msg0567()).Label(locales.Msg0567()).
						OnClick(func() { a.endGRPCStream(req) }).Style(requestSendStyle)
				})
				ui.PrimaryButton(locales.Msg0072()).Label(locales.Msg0072()).
					Tooltip(shortcutTooltip(locales.Msg0566(), ui.Cmd, ui.KeyEnter)).
					OnClick(func() { a.sendGRPCStreamMessage(req) }).Style(requestSendStyle)
			})
		})
	})
}

func selectedGRPCMethod(req *request) *grpcengine.Method {
	value := req.grpcFullMethod.Get()
	methods := req.grpcMethods.Get()
	for i := range methods {
		if methods[i].FullName == value {
			return &methods[i]
		}
	}
	return nil
}

func grpcStreamLabel(stream grpcengine.StreamType) string {
	switch stream {
	case grpcengine.StreamServer:
		return locales.Msg0563()
	case grpcengine.StreamClient:
		return locales.Msg0564()
	case grpcengine.StreamBidi:
		return locales.Msg0565()
	default:
		return locales.Msg0562()
	}
}

func (a *App) grpcProtoPanel(req *request) ui.Element {
	fullMethods := func() []string {
		var out []string
		for _, m := range req.grpcMethods.Peek() {
			out = append(out, m.FullName)
		}
		return out
	}
	packageName := func() string {
		methods := req.grpcMethods.Get()
		if len(methods) == 0 {
			return ""
		}
		svc := methods[0].Service
		if i := strings.LastIndex(svc, "."); i > 0 {
			return svc[:i]
		}
		return svc
	}
	statusHint := func() string {
		if req.grpcLoading.Get() {
			return locales.Msg0537()
		}
		if count := len(req.grpcMethods.Get()); count > 0 {
			return fmt.Sprintf("%d", count)
		}
		if req.grpcLoadErr.Get() != "" {
			return ""
		}
		if req.grpcProtoSrc.Get() == protoFiles && len(splitCSV(req.grpcProtoFiles.Get())) == 0 {
			return locales.Msg0544()
		}
		if strings.TrimSpace(req.grpcAddress.Get()) == "" {
			return locales.Msg0543()
		}
		return locales.Msg0538()
	}
	return ui.Column().Style(panelFillStyle).Children(func() {
		ui.Box().Style(grpcInfoCardStyle).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text(locales.Msg0555).Style(s.FontWeight(s.Semibold))
				ui.Row().Style(bodyToolbarStyle).Children(func() {
					ui.Text(locales.Msg0556).Style(bodyModeLabelStyle)
					ui.Text(packageName).Style(grpcInfoChipStyle).Selectable()
				})
			})
		})
		ui.Box().Style(grpcInfoCardStyle).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Row().Style(bodyToolbarStyle).Children(func() {
					ui.Text(locales.Msg0557).Style(s.FontWeight(s.Semibold))
					ui.Spacer()
					ui.Button(locales.Msg0552()).Label(locales.Msg0552()).
						Tooltip(locales.Msg0552()).
						OnClick(func() { a.openGRPCProtoDialog(req) }).Style(responseLiveButtonStyle)
				})
				ui.Row().Style(bodyToolbarStyle).Children(func() {
					ui.Text(locales.Msg0558).Style(bodyModeLabelStyle)
					ui.Text(func() string {
						if req.grpcProtoSrc.Get() == protoFiles {
							return locales.Msg0546()
						}
						return locales.Msg0547()
					}).Style(grpcInfoChipStyle)
				})
				ui.Row().Style(bodyToolbarStyle).Children(func() {
					ui.Text(func() string {
						if req.grpcProtoSrc.Get() == protoFiles {
							return locales.Msg0559()
						}
						return locales.Msg0550()
					}).Style(bodyModeLabelStyle)
					ui.Text(func() string {
						if req.grpcProtoSrc.Get() == protoFiles {
							return strings.Join(splitCSV(req.grpcProtoFiles.Get()), ", ")
						}
						if addr := strings.TrimSpace(req.grpcReflectionAddr.Get()); addr != "" {
							return addr
						}
						return req.grpcAddress.Get()
					}).Style(grpcInfoChipStyle, s.MinWidth(0), s.MaxWidth(s.Fill)).Selectable()
				})
			})
		})
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text(locales.Msg0531).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.grpcFullMethod, fullMethods, func(value string) string { return value }).
				Label(locales.Msg0531()).Style(s.Grow(1), s.MinWidth(0), s.MaxWidth(560))
			ui.Text(statusHint).Style(responseMetaStyle)
		})
		ui.Show(func() bool { return selectedGRPCMethod(req) != nil }, func() {
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Text(func() string {
					if m := selectedGRPCMethod(req); m != nil {
						return grpcStreamLabel(m.Stream)
					}
					return ""
				}).Style(grpcInfoChipStyle)
				ui.Show(func() bool {
					m := selectedGRPCMethod(req)
					return m != nil && (m.Stream == grpcengine.StreamClient || m.Stream == grpcengine.StreamBidi)
				}, func() {
					ui.Text(locales.Msg0539()).Style(responseMetaStyle)
				})
			})
		})
	})
}

func (a *App) resolvedGRPCSpec(req *request) (workspace.Request, error) {
	spec := req.toWorkspace()
	resolved, err := a.resolveRequest(spec)
	if err != nil {
		return workspace.Request{}, err
	}
	return resolved, nil
}

// pickGRPCPaths asks the OS for existing files or directories and stores only
// their paths (never their contents) in target.
func (a *App) pickGRPCPaths(target *ui.Signal[string], opts mygo.OpenDialogOptions) {
	open := a.openFile
	if open == nil {
		open = mygo.Dialog.Open
	}
	paths, err := open(opts)
	if err != nil || len(paths) == 0 {
		return
	}
	if !opts.Multiple {
		target.Set(paths[0])
		return
	}
	existing := splitCSV(target.Get())
	seen := make(map[string]bool, len(existing))
	for _, path := range existing {
		seen[path] = true
	}
	for _, path := range paths {
		if !seen[path] {
			existing = append(existing, path)
			seen[path] = true
		}
	}
	target.Set(strings.Join(existing, ", "))
}

func (a *App) loadGRPCMethods(req *request) {
	if req.grpcLoading.Peek() {
		return
	}
	spec, err := a.resolvedGRPCSpec(req)
	if err != nil {
		req.grpcLoadErr.Set(err.Error())
		return
	}
	if req.grpcProtoSrc.Get() == protoFiles {
		if len(splitCSV(req.grpcProtoFiles.Get())) == 0 {
			req.grpcLoadErr.Set("")
			req.grpcMethods.Set(nil)
			return
		}
	} else if strings.TrimSpace(req.grpcAddress.Get()) == "" {
		req.grpcLoadErr.Set("")
		return
	}
	req.grpcLoading.Set(true)
	req.grpcLoadErr.Set("")
	c := ui.Current()
	go func() {
		methods, err := a.grpcClient.Methods(context.Background(), spec.GRPC)
		c.Post(func() {
			req.grpcLoading.Set(false)
			if err != nil {
				req.grpcLoadErr.Set(formatGRPCError(err))
				return
			}
			req.grpcMethods.Set(methods)
			service := req.grpcService.Peek()
			method := req.grpcMethod.Peek()
			validService, validMethod := false, false
			for _, m := range methods {
				if m.Service == service {
					validService = true
					if m.Name == method {
						validMethod = true
					}
				}
			}
			if !validService || !validMethod {
				if len(methods) > 0 {
					req.grpcService.Set(methods[0].Service)
					req.grpcMethod.Set(methods[0].Name)
					req.grpcFullMethod.Set(methods[0].FullName)
				} else {
					req.grpcService.Set("")
					req.grpcMethod.Set("")
					req.grpcFullMethod.Set("")
					req.grpcLoadErr.Set(locales.Msg0538())
				}
			}
		})
	}()
}

func (a *App) invokeGRPC(req *request) {
	if req.grpcCalling.Peek() {
		return
	}
	if strings.TrimSpace(req.grpcAddress.Get()) == "" {
		req.grpcLoadErr.Set("")
		req.showLive.Set(true)
		req.live.Set(nil)
		req.sendErr.Set(locales.Msg0543())
		return
	}
	spec, err := a.resolvedGRPCSpec(req)
	if err != nil {
		msg := err.Error()
		if strings.TrimSpace(req.grpcAddress.Get()) == "" {
			msg = locales.Msg0543()
		}
		req.grpcLoadErr.Set("")
		req.showLive.Set(true)
		req.live.Set(nil)
		req.sendErr.Set(msg)
		return
	}
	if m := selectedGRPCMethod(req); m != nil &&
		(m.Stream == grpcengine.StreamClient || m.Stream == grpcengine.StreamBidi) {
		a.startGRPCStream(req, spec)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	req.grpcSeq++
	seq := req.grpcSeq
	req.grpcCancel = cancel
	req.grpcCalling.Set(true)
	req.sending.Set(true)
	req.showLive.Set(true)
	req.live.Set(nil)
	req.sendErr.Set("")
	c := ui.Current()
	var (
		streamed     *responseVariant
		pendingBytes int
		lastPost     time.Time
	)
	go func() {
		resp, err := a.grpcClient.InvokeStream(ctx, spec.GRPC, func(chunk []byte) {
			if streamed == nil {
				streamed = newStreamResponseVariant(fmt.Sprintf("grpc-live-%d", seq), 0, "application/json", "", nil)
			}
			streamed.appendBody(string(chunk))
			pendingBytes += len(chunk)
			now := time.Now()
			if lastPost.IsZero() || pendingBytes >= 32<<10 || now.Sub(lastPost) >= 50*time.Millisecond {
				pendingBytes = 0
				lastPost = now
				live := streamed
				c.Post(func() {
					if req.grpcSeq != seq {
						return
					}
					req.live.Set(live)
					req.sendErr.Set("")
					req.showLive.Set(true)
				})
			}
		})
		cancel()
		c.Post(func() {
			if req.grpcSeq != seq {
				return
			}
			req.grpcCancel = nil
			req.grpcCalling.Set(false)
			req.sending.Set(false)
			if err != nil {
				req.live.Set(nil)
				req.sendErr.Set(formatGRPCError(err))
				return
			}
			req.live.Set(grpcResponseVariant(resp, seq))
		})
	}()
}

func (a *App) startGRPCStream(req *request, spec workspace.Request) {
	ctx, cancel := context.WithCancel(context.Background())
	session, err := a.grpcClient.OpenStream(ctx, spec.GRPC)
	if err != nil {
		cancel()
		req.grpcLoadErr.Set("")
		req.live.Set(nil)
		req.showLive.Set(true)
		req.sendErr.Set(formatGRPCError(err))
		return
	}
	req.grpcSeq++
	seq := req.grpcSeq
	live := newStreamResponseVariant(fmt.Sprintf("grpc-live-%d", seq), 0, "text/plain", "", nil)
	st := &grpcStreamState{
		session: session,
		cancel:  cancel,
		live:    live,
		seq:     seq,
		start:   time.Now(),
	}
	req.grpcStream = st
	req.grpcSection.Set(0)
	req.grpcStreamEnding.Set(false)
	req.grpcStreaming.Set(true)
	req.grpcCalling.Set(true)
	req.sending.Set(false)
	req.showLive.Set(true)
	req.live.Set(live)
	req.sendErr.Set("")
	c := ui.Current()
	go func() {
		callErr := session.RecvLoop(func(chunk []byte) {
			a.grpcStreamAppend(st, "↓ ", string(chunk))
			c.Post(func() {})
		})
		header, trailer := session.Header(), session.Trailer()
		duration := time.Since(st.start)
		c.Post(func() { a.finishGRPCStream(req, st, callErr, header, trailer, duration) })
	}()
}

func (a *App) grpcStreamAppend(st *grpcStreamState, prefix, text string) {
	line := prefix + strings.TrimSpace(text) + "\n"
	st.mu.Lock()
	st.timeline.WriteString(line)
	st.live.appendBody(line)
	st.mu.Unlock()
}

func (a *App) sendGRPCStreamMessage(req *request) {
	st := req.grpcStream
	if st == nil || !req.grpcStreaming.Peek() || req.grpcStreamEnding.Peek() {
		return
	}
	text := req.grpcMessage.Buffer.String()
	if strings.TrimSpace(text) == "" {
		return
	}
	c := ui.Current()
	session := st.session
	go func() {
		sent, err := session.SendMessage(text)
		c.Post(func() {
			if req.grpcStream != st {
				return
			}
			if err != nil {
				a.grpcStreamAppend(st, "! ", formatGRPCError(err))
				c.Post(func() {})
				return
			}
			a.grpcStreamAppend(st, "↑ ", sent)
			if req.grpcClearAfterSend.Get() {
				req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: ""})
			}
			req.sendErr.Set("")
			c.Post(func() {})
		})
	}()
}

func (a *App) endGRPCStream(req *request) {
	st := req.grpcStream
	if st == nil || req.grpcStreamEnding.Peek() {
		return
	}
	req.grpcStreamEnding.Set(true)
	go func() { _ = st.session.CloseSend() }()
}

func (a *App) finishGRPCStream(req *request, st *grpcStreamState, callErr error, header, trailer metadata.MD, duration time.Duration) {
	if req.grpcStream != st {
		return
	}
	req.grpcStream = nil
	req.grpcStreaming.Set(false)
	req.grpcStreamEnding.Set(false)
	req.grpcCalling.Set(false)
	st.cancel()
	st.session.Close()
	statusCode := 0
	statusText := "OK"
	if callErr != nil && !errors.Is(callErr, io.EOF) {
		if errors.Is(callErr, context.Canceled) || status.Code(callErr) == codes.Canceled {
			req.live.Set(nil)
			req.sendErr.Set(locales.Msg0241())
			return
		}
		if errors.Is(callErr, context.DeadlineExceeded) || status.Code(callErr) == codes.DeadlineExceeded {
			req.live.Set(nil)
			req.sendErr.Set(formatGRPCError(callErr))
			return
		}
		if s, ok := status.FromError(callErr); ok {
			statusCode = int(s.Code())
			statusText = fmt.Sprintf("%d %s", statusCode, s.Code().String())
		} else {
			req.live.Set(nil)
			req.sendErr.Set(formatGRPCError(callErr))
			return
		}
	}
	st.mu.Lock()
	body := st.timeline.String()
	st.mu.Unlock()
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("grpc-live-%d", st.seq),
		Status:      statusCode,
		DurationMS:  int(duration / time.Millisecond),
		Size:        len(body),
		ContentType: "text/plain",
		Headers:     append(grpcMetadataKVs(header, ""), grpcMetadataKVs(trailer, "Trailer: ")...),
		Body:        body,
	})
	variant.statusText = statusText
	variant.live = true
	req.live.Set(variant)
	req.sendErr.Set("")
	req.showLive.Set(true)
}

func (a *App) cancelGRPC(req *request) {
	if st := req.grpcStream; st != nil {
		req.grpcStream = nil
		req.grpcStreaming.Set(false)
		req.grpcStreamEnding.Set(false)
		req.grpcCalling.Set(false)
		req.sending.Set(false)
		st.cancel()
		st.session.Close()
		req.live.Set(nil)
		req.sendErr.Set(locales.Msg0241())
		req.showLive.Set(true)
		return
	}
	if !req.grpcCalling.Peek() {
		return
	}
	req.grpcSeq++
	req.grpcCalling.Set(false)
	req.sending.Set(false)
	if req.grpcCancel != nil {
		req.grpcCancel()
		req.grpcCancel = nil
	}
	req.live.Set(nil)
	req.sendErr.Set(locales.Msg0241())
	req.showLive.Set(true)
}

func (a *App) cancelAllGRPC() {
	for _, req := range a.requests {
		if req.grpcCalling.Peek() {
			a.cancelGRPC(req)
		}
	}
}

func grpcMetadataKVs(md metadata.MD, prefix string) []workspace.KV {
	keys := make([]string, 0, len(md))
	for key := range md {
		keys = append(keys, strings.ToLower(key))
	}
	sort.Strings(keys)
	var out []workspace.KV
	for _, key := range keys {
		for _, value := range md[key] {
			out = append(out, workspace.KV{Enabled: true, Key: prefix + key, Value: value})
		}
	}
	return out
}

func grpcResponseVariant(resp *grpcengine.Response, seq int) *responseVariant {
	statusText := "OK"
	if resp.StatusCode != 0 {
		statusText = fmt.Sprintf("%d %s", resp.StatusCode, codes.Code(resp.StatusCode).String())
	}
	headers := append(grpcMetadataKVs(resp.Header, ""), grpcMetadataKVs(resp.Trailer, "Trailer: ")...)
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("grpc-live-%d", seq),
		Status:      resp.StatusCode,
		DurationMS:  int(resp.Duration / time.Millisecond),
		Size:        resp.Size,
		Truncated:   resp.Truncated,
		ContentType: "application/json",
		Headers:     headers,
		Body:        string(resp.Body),
	})
	variant.statusText = statusText
	variant.live = true
	return variant
}

func formatGRPCError(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return locales.Msg0241()
	case errors.Is(err, context.DeadlineExceeded) || status.Code(err) == codes.DeadlineExceeded:
		return locales.Msg0242()
	case errors.Is(err, grpcengine.ErrNoDescriptors), errors.Is(err, grpcengine.ErrMethodNotFound):
		return locales.Msg0538()
	case errors.Is(err, grpcengine.ErrInvalidMessage):
		return locales.Msg0517()
	case status.Code(err) == codes.Unavailable:
		return locales.Msg0561()
	default:
		return err.Error()
	}
}
