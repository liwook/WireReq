package appui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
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

func (a *App) grpcWorkspace(req *request) {
	ui.SplitVertical(a.requestHeight,
		func() { a.grpcRequest(req) },
		func() { a.httpResponse(req) },
	).Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 520, SecondMin: 220}).
		Reset(requestHeightDefault).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) grpcRequest(req *request) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(requestBarStyle).Children(func() {
			neutralBadge(func() string { return "gRPC" })
			ui.TextInput(req.grpcAddress).Placeholder(locales.Msg0522()).Label(locales.Msg0522()).
				Style(requestURLStyle)
			ui.Checkbox(req.grpcTLS, locales.Msg0523()).Style(s.NoShrink(true))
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
	})
}

func (a *App) grpcProtoPanel(req *request) ui.Element {
	services := func() []string {
		seen := map[string]bool{}
		var out []string
		for _, m := range req.grpcMethods.Peek() {
			if !seen[m.Service] {
				seen[m.Service] = true
				out = append(out, m.Service)
			}
		}
		sort.Strings(out)
		return out
	}
	methods := func() []string {
		var out []string
		for _, m := range req.grpcMethods.Peek() {
			if m.Service == req.grpcService.Peek() {
				out = append(out, m.Name)
			}
		}
		return out
	}
	methodLabel := func(value string) string {
		for _, m := range req.grpcMethods.Peek() {
			if m.Service == req.grpcService.Peek() && m.Name == value {
				if m.IsStreaming {
					return value + " (Stream)"
				}
				return value + " (Unary)"
			}
		}
		return value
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
		// Row 1: source, reload, service, method and a compact status hint.
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text(locales.Msg0526).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.grpcProtoSrc, []string{protoReflection, protoFiles}, func(v string) string {
				if v == protoFiles {
					return locales.Msg0528()
				}
				return locales.Msg0527()
			}).Label(locales.Msg0526()).Style(s.Width(150)).
				OnChange(func() { a.loadGRPCMethods(req) })
			ui.Button(locales.Msg0529()).Label(locales.Msg0529()).
				Tooltip(locales.Msg0529()).
				OnClick(func() { a.loadGRPCMethods(req) }).Style(responseLiveButtonStyle)
			ui.Spacer()
			ui.Text(locales.Msg0530).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.grpcService, services, func(v string) string { return v }).
				Label(locales.Msg0530()).Style(s.Width(220), s.MinWidth(0))
			ui.Text(locales.Msg0531).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.grpcMethod, methods, methodLabel).
				Label(locales.Msg0531()).Style(s.Width(200), s.MinWidth(0))
			ui.Text(statusHint).Style(responseMetaStyle)
		})

		// Row 2: local proto paths, shown only for local files.
		ui.Show(func() bool { return req.grpcProtoSrc.Get() == protoFiles }, func() {
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.TextInput(req.grpcProtoFiles).Placeholder(locales.Msg0534()).Label(locales.Msg0534()).
						Style(s.Grow(1), s.MinWidth(0))
					ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
						Tooltip(locales.Msg0541()).
						OnClick(func() {
							a.pickGRPCPaths(req.grpcProtoFiles, mygo.OpenDialogOptions{
								Title:    locales.Msg0541(),
								Filters:  []mygo.FileFilter{{Name: "Protobuf", Extensions: []string{"proto"}}},
								Multiple: true,
							})
							a.loadGRPCMethods(req)
						}).Style(responseLiveButtonStyle)
				})
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.TextInput(req.grpcImportPaths).Placeholder(locales.Msg0535()).Label(locales.Msg0535()).
						Style(s.Grow(1), s.MinWidth(0))
					ui.Button(locales.Msg0542()).Label(locales.Msg0542()).
						Tooltip(locales.Msg0542()).
						OnClick(func() {
							a.pickGRPCPaths(req.grpcImportPaths, mygo.OpenDialogOptions{
								Title:     locales.Msg0542(),
								Directory: true,
								Multiple:  true,
							})
							a.loadGRPCMethods(req)
						}).Style(responseLiveButtonStyle)
				})
			})
		})

		// Row 3: TLS options, shown only when TLS is enabled.
		ui.Show(func() bool { return req.grpcTLS.Get() }, func() {
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Checkbox(req.grpcSkipTLS, locales.Msg0524()).Style(s.NoShrink(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.TextInput(req.grpcCACert).Placeholder(locales.Msg0525()).Label(locales.Msg0525()).
						Style(s.Grow(1), s.MinWidth(0))
					ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
						Tooltip(locales.Msg0541()).
						OnClick(func() {
							a.pickGRPCPaths(req.grpcCACert, mygo.OpenDialogOptions{
								Title:   locales.Msg0541(),
								Filters: []mygo.FileFilter{{Name: "CA Certificate", Extensions: []string{"pem", "crt", "cer"}}},
							})
						}).Style(responseLiveButtonStyle)
				})
			})
		})

		ui.Show(func() bool {
			for _, m := range req.grpcMethods.Get() {
				if m.Service == req.grpcService.Get() && m.Name == req.grpcMethod.Get() {
					return m.IsStreaming
				}
			}
			return false
		}, func() {
			ui.Text(locales.Msg0539).Style(fieldErrorStyle)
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
				} else {
					req.grpcService.Set("")
					req.grpcMethod.Set("")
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
	go func() {
		resp, err := a.grpcClient.Invoke(ctx, spec.GRPC)
		cancel()
		c.Post(func() {
			if req.grpcSeq != seq {
				return
			}
			req.grpcCancel = nil
			req.grpcCalling.Set(false)
			req.sending.Set(false)
			if err != nil {
				req.sendErr.Set(formatGRPCError(err))
				return
			}
			req.live.Set(grpcResponseVariant(resp, seq))
		})
	}()
}

func (a *App) cancelGRPC(req *request) {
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
	case errors.Is(err, grpcengine.ErrUnsupportedStream):
		return locales.Msg0539()
	case errors.Is(err, grpcengine.ErrNoDescriptors), errors.Is(err, grpcengine.ErrMethodNotFound):
		return locales.Msg0538()
	case errors.Is(err, grpcengine.ErrInvalidMessage):
		return locales.Msg0517()
	default:
		return err.Error()
	}
}
