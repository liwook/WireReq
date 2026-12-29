package appui

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

func (a *App) openGRPCProtoDialog(req *request) {
	if req == nil {
		return
	}
	a.grpcProtoFilesDraft.Set(req.grpcProtoFiles.Get())
	a.grpcProtoDirsDraft.Set(req.grpcImportPaths.Get())
	a.grpcProtoURLDraft.Set(req.grpcReflectionAddr.Get())
	a.grpcProtoSecurityDraft.Set(securityMode(req.grpcTLS.Get()))
	a.grpcProtoSkipDraft.Set(req.grpcSkipTLS.Get())
	a.grpcProtoCADraft.Set(req.grpcCACert.Get())
	a.grpcProtoErr.Set("")
	if req.grpcProtoSrc.Get() == protoFiles {
		a.grpcProtoTab.Set(0)
	} else {
		a.grpcProtoTab.Set(1)
	}
	a.grpcProtoOpen.Set(true)
}

func (a *App) applyGRPCProtoDialog() {
	req := a.grpcActive.Get()
	if req == nil {
		a.grpcProtoOpen.Set(false)
		return
	}
	if a.grpcProtoTab.Get() == 0 {
		if len(splitCSV(a.grpcProtoFilesDraft.Get())) == 0 {
			a.grpcProtoErr.Set(locales.Msg0544())
			return
		}
		req.grpcProtoSrc.Set(protoFiles)
		req.grpcProtoFiles.Set(a.grpcProtoFilesDraft.Get())
		req.grpcImportPaths.Set(a.grpcProtoDirsDraft.Get())
	} else {
		url := strings.TrimSpace(a.grpcProtoURLDraft.Get())
		if url == "" && strings.TrimSpace(req.grpcAddress.Get()) == "" {
			a.grpcProtoErr.Set(locales.Msg0543())
			return
		}
		tls := a.grpcProtoSecurityDraft.Get() == grpcTLSMode
		req.grpcProtoSrc.Set(protoReflection)
		req.grpcReflectionAddr.Set(url)
		req.grpcTLS.Set(tls)
		req.grpcSecurity.Set(securityMode(tls))
		req.grpcSkipTLS.Set(a.grpcProtoSkipDraft.Get())
		req.grpcCACert.Set(a.grpcProtoCADraft.Get())
	}
	a.grpcProtoErr.Set("")
	a.grpcProtoOpen.Set(false)
	a.loadGRPCMethods(req)
}

func (a *App) grpcProtoDialog() {
	ui.Dialog(a.grpcProtoOpen, func(panel ui.Element) {
		panel.Style(s.Width(600), s.MaxWidth(600))
		ui.Watch(a.grpcProtoTab.Get, func(_, _ int) { a.grpcProtoErr.Set("") })
		ui.Watch(a.grpcProtoSecurityDraft.Get, func(_, _ string) { a.grpcProtoErr.Set("") })
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(locales.Msg0545).Style(envManagerTitleStyle)
				ui.Spacer()
				ui.Button("×").Label(locales.Msg0021()).Tooltip(locales.Msg0021()).
					OnClick(func() {
						a.grpcProtoErr.Set("")
						a.grpcProtoOpen.Set(false)
					}).Style(sidebarClearButtonStyle)
			})
			ui.Tabs(a.grpcProtoTab, locales.Msg0546(), locales.Msg0547()).Label(locales.Msg0545())

			ui.Show(func() bool { return a.grpcProtoTab.Get() == 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Text(locales.Msg0526).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProtoFilesDraft).Placeholder(locales.Msg0534()).Label(locales.Msg0534()).
							Style(s.Grow(1), s.MinWidth(0))
						ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
							Tooltip(locales.Msg0541()).
							OnClick(func() {
								a.pickGRPCPaths(a.grpcProtoFilesDraft, mygo.OpenDialogOptions{
									Title:    locales.Msg0541(),
									Filters:  []mygo.FileFilter{{Name: "Protobuf", Extensions: []string{"proto"}}},
									Multiple: true,
								})
							}).Style(responseLiveButtonStyle)
					})
					ui.Text(locales.Msg0548).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProtoDirsDraft).Placeholder(locales.Msg0535()).Label(locales.Msg0535()).
							Style(s.Grow(1), s.MinWidth(0))
						ui.Button(locales.Msg0549()).Label(locales.Msg0549()).
							Tooltip(locales.Msg0549()).
							OnClick(func() {
								a.pickGRPCPaths(a.grpcProtoDirsDraft, mygo.OpenDialogOptions{
									Title:     locales.Msg0549(),
									Directory: true,
									Multiple:  true,
								})
							}).Style(responseLiveButtonStyle)
					})
					ui.Text(locales.Msg0554).Style(paramsHintStyle)
				})
			})

			ui.Show(func() bool { return a.grpcProtoTab.Get() == 1 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Text(locales.Msg0550).Style(bodyModeLabelStyle)
					ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
						ui.TextInput(a.grpcProtoURLDraft).Placeholder(locales.Msg0560()).Label(locales.Msg0550()).
							Style(s.Grow(1), s.MinWidth(0))
						ui.SelectNamed(a.grpcProtoSecurityDraft, []string{grpcPlain, grpcTLSMode}, securityLabel).
							Label(locales.Msg0523()).Style(s.Width(104), s.NoShrink(true))
						ui.Show(func() bool { return a.grpcProtoSecurityDraft.Get() == grpcTLSMode }, func() {
							ui.Checkbox(a.grpcProtoSkipDraft, locales.Msg0524()).Style(s.NoShrink(true))
						})
					})
					ui.Show(func() bool { return a.grpcProtoSecurityDraft.Get() == grpcTLSMode }, func() {
						ui.Row().Style(bodyToolbarStyle, s.MinWidth(0)).Children(func() {
							ui.TextInput(a.grpcProtoCADraft).Placeholder(locales.Msg0525()).Label(locales.Msg0525()).
								Style(s.Grow(1), s.MinWidth(0))
							ui.Button(locales.Msg0541()).Label(locales.Msg0541()).
								Tooltip(locales.Msg0541()).
								OnClick(func() {
									a.pickGRPCPaths(a.grpcProtoCADraft, mygo.OpenDialogOptions{
										Title:   locales.Msg0541(),
										Filters: []mygo.FileFilter{{Name: "CA Certificate", Extensions: []string{"pem", "crt", "cer"}}},
									})
								}).Style(responseLiveButtonStyle)
						})
					})
					ui.Text(locales.Msg0551).Style(paramsHintStyle)
				})
			})

			ui.Text(a.grpcProtoErr).Style(fieldErrorStyle).
				Hidden(func() bool { return a.grpcProtoErr.Get() == "" })
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0018).Label(locales.Msg0018()).
					OnClick(func() {
						a.grpcProtoErr.Set("")
						a.grpcProtoOpen.Set(false)
					})
				ui.PrimaryButton(locales.Msg0553).Label(locales.Msg0553()).
					OnClick(func() { a.applyGRPCProtoDialog() })
			})
		})
	})
}
