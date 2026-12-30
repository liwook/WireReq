package appui

import (
	"context"
	"fmt"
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
)

// grpcProtoState holds the gRPC proto source dialog state.
type grpcProtoState struct {
	open          *ui.Signal[bool]
	tab           *ui.Signal[int]
	filesDraft    *ui.Signal[string]
	dirsDraft     *ui.Signal[string]
	urlDraft      *ui.Signal[string]
	securityDraft *ui.Signal[string]
	err           *ui.Signal[string]
	tlsDraft      *ui.Signal[bool]
	skipDraft     *ui.Signal[bool]
	caDraft       *ui.Signal[string]
}

func newGRPCProtoState() *grpcProtoState {
	return &grpcProtoState{
		open:          ui.NewSignal(false),
		tab:           ui.NewSignal(0),
		filesDraft:    ui.NewSignal(""),
		dirsDraft:     ui.NewSignal(""),
		urlDraft:      ui.NewSignal(""),
		securityDraft: ui.NewSignal(grpcPlain),
		err:           ui.NewSignal(""),
		tlsDraft:      ui.NewSignal(false),
		skipDraft:     ui.NewSignal(false),
		caDraft:       ui.NewSignal(""),
	}
}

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
	ui.Row().Style(s.Height(30), s.Align(s.Center), s.Padding(0, 8), s.Gap(4), color).Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true))
		ui.PopoverMenuButton(label, func(m *ui.Menu) {
			m.Item("gRPC").Icon(grpcLockOpenMenuIcon).
				OnClick(func() { value.Set(grpcPlain) })
			m.Item("gRPC TLS").Icon(grpcLockClosedMenuIcon).
				OnClick(func() { value.Set(grpcTLSMode) })
		}, ui.PopoverMenuButtonOptions{
			Panel: s.Of(s.MinWidth(0), s.Padding(4)),
			Item: s.Of(s.Height(28), s.Padding(2, 8),
				s.Hover(s.Background(s.Palette.SurfaceHover)), s.Hover(s.TextColor(s.Palette.Text))),
		}).Label(locales.Msg0523()).Style(s.MinWidth(0), s.Height(30),
			s.Justify(s.Start), s.Gap(3), s.Padding(0, 0), s.Background(s.Transparent), s.BorderWidth(0))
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
func (a *App) openGRPCProtoDialog(req *request) {
	if req == nil {
		return
	}
	a.grpcProto.filesDraft.Set(req.grpcProtoFiles.Get())
	a.grpcProto.dirsDraft.Set(req.grpcImportPaths.Get())
	a.grpcProto.urlDraft.Set(req.grpcReflectionAddr.Get())
	a.grpcProto.securityDraft.Set(securityMode(req.grpcTLS.Get()))
	a.grpcProto.skipDraft.Set(req.grpcSkipTLS.Get())
	a.grpcProto.caDraft.Set(req.grpcCACert.Get())
	a.grpcProto.err.Set("")
	if req.grpcProtoSrc.Get() == protoFiles {
		a.grpcProto.tab.Set(0)
	} else {
		a.grpcProto.tab.Set(1)
	}
	a.grpcProto.open.Set(true)
}

func (a *App) applyGRPCProtoDialog() {
	req := a.tabs[modeGRPC].active.Get()
	if req == nil {
		a.grpcProto.open.Set(false)
		return
	}
	if a.grpcProto.tab.Get() == 0 {
		if len(splitCSV(a.grpcProto.filesDraft.Get())) == 0 {
			a.grpcProto.err.Set(locales.Msg0544())
			return
		}
		req.grpcProtoSrc.Set(protoFiles)
		req.grpcProtoFiles.Set(a.grpcProto.filesDraft.Get())
		req.grpcImportPaths.Set(a.grpcProto.dirsDraft.Get())
	} else {
		url := strings.TrimSpace(a.grpcProto.urlDraft.Get())
		if url == "" && strings.TrimSpace(req.grpcAddress.Get()) == "" {
			a.grpcProto.err.Set(locales.Msg0543())
			return
		}
		tls := a.grpcProto.securityDraft.Get() == grpcTLSMode
		req.grpcProtoSrc.Set(protoReflection)
		req.grpcReflectionAddr.Set(url)
		req.grpcTLS.Set(tls)
		req.grpcSecurity.Set(securityMode(tls))
		req.grpcSkipTLS.Set(a.grpcProto.skipDraft.Get())
		req.grpcCACert.Set(a.grpcProto.caDraft.Get())
	}
	a.grpcProto.err.Set("")
	a.grpcProto.open.Set(false)
	a.loadGRPCMethods(req)
}

func (a *App) grpcProtoDialog() {
	ui.Dialog(a.grpcProto.open, func(panel ui.Element) {
		panel.Style(s.Width(600), s.MaxWidth(600))
		ui.Watch(a.grpcProto.tab.Get, func(_, _ int) { a.grpcProto.err.Set("") })
		ui.Watch(a.grpcProto.securityDraft.Get, func(_, _ string) { a.grpcProto.err.Set("") })
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(locales.Msg0545).Style(envManagerTitleStyle)
				ui.Spacer()
				ui.Button("×").Label(locales.Msg0021()).Tooltip(locales.Msg0021()).
					OnClick(func() {
						a.grpcProto.err.Set("")
						a.grpcProto.open.Set(false)
					}).Style(sidebarClearButtonStyle)
			})
			ui.Tabs(a.grpcProto.tab, locales.Msg0546(), locales.Msg0547()).Label(locales.Msg0545())

			ui.Show(func() bool { return a.grpcProto.tab.Get() == 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Text(locales.Msg0526).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProto.filesDraft).Placeholder(locales.Msg0534()).Label(locales.Msg0534()).
							Style(s.Grow(1), s.MinWidth(0))
						ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
							Tooltip(locales.Msg0541()).
							OnClick(func() {
								a.pickGRPCPaths(a.grpcProto.filesDraft, mygo.OpenDialogOptions{
									Title:    locales.Msg0541(),
									Filters:  []mygo.FileFilter{{Name: "Protobuf", Extensions: []string{"proto"}}},
									Multiple: true,
								})
							}).Style(responseLiveButtonStyle)
					})
					ui.Text(locales.Msg0548).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProto.dirsDraft).Placeholder(locales.Msg0535()).Label(locales.Msg0535()).
							Style(s.Grow(1), s.MinWidth(0))
						ui.Button(locales.Msg0549()).Label(locales.Msg0549()).
							Tooltip(locales.Msg0549()).
							OnClick(func() {
								a.pickGRPCPaths(a.grpcProto.dirsDraft, mygo.OpenDialogOptions{
									Title:     locales.Msg0549(),
									Directory: true,
									Multiple:  true,
								})
							}).Style(responseLiveButtonStyle)
					})
					ui.Text(locales.Msg0554).Style(paramsHintStyle)
				})
			})

			ui.Show(func() bool { return a.grpcProto.tab.Get() == 1 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Text(locales.Msg0550).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProto.urlDraft).Placeholder(locales.Msg0560()).Label(locales.Msg0550()).
							Style(s.Grow(1), s.MinWidth(0))
						grpcSecuritySelector(a.grpcProto.securityDraft)
						ui.Show(func() bool { return a.grpcProto.securityDraft.Get() == grpcTLSMode }, func() {
							ui.Checkbox(a.grpcProto.skipDraft, locales.Msg0524()).Style(s.NoShrink(true))
						})
					})
					ui.Show(func() bool { return a.grpcProto.securityDraft.Get() == grpcTLSMode }, func() {
						ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
							ui.TextInput(a.grpcProto.caDraft).Placeholder(locales.Msg0525()).Label(locales.Msg0525()).
								Style(s.Grow(1), s.MinWidth(0))
							ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
								Tooltip(locales.Msg0541()).
								OnClick(func() {
									a.pickGRPCPaths(a.grpcProto.caDraft, mygo.OpenDialogOptions{
										Title:   locales.Msg0541(),
										Filters: []mygo.FileFilter{{Name: "CA Certificate", Extensions: []string{"pem", "crt", "cer"}}},
									})
								}).Style(responseLiveButtonStyle)
						})
					})
					ui.Text(locales.Msg0551).Style(paramsHintStyle)
				})
			})

			ui.Text(a.grpcProto.err).Style(fieldErrorStyle).
				Hidden(func() bool { return a.grpcProto.err.Get() == "" })
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0018).Label(locales.Msg0018()).
					OnClick(func() {
						a.grpcProto.err.Set("")
						a.grpcProto.open.Set(false)
					})
				ui.PrimaryButton(locales.Msg0553).Label(locales.Msg0553()).
					OnClick(func() { a.applyGRPCProtoDialog() })
			})
		})
	})
}
