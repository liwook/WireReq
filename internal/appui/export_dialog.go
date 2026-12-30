package appui

import (
	"fmt"
	"github.com/liwook/WireReq/locales"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/export"
)

// exportState holds the export dialog, picker and scope selection state.
type exportState struct {
	open           *ui.Signal[bool]
	collection     *ui.Signal[string]
	collectionOpts *ui.Signal[[]string]
	scopeMode      *ui.Signal[string]
	selectedIDs    *ui.Signal[[]string]
	pickerOpen     *ui.Signal[bool]
	format         *ui.Signal[string]
	busy           *ui.Signal[bool]
	error          *ui.Signal[string]
	summary        *ui.Signal[string]

	result          *export.Result
	collectionNames map[string]string
	requestOptions  []exportRequestOption
}

func newExportState() *exportState {
	return &exportState{
		open:            ui.NewSignal(false),
		collection:      ui.NewSignal(""),
		collectionOpts:  ui.NewSignalFunc([]string{""}, nil),
		scopeMode:       ui.NewSignal("all"),
		selectedIDs:     ui.NewSignalFunc([]string{}, nil),
		pickerOpen:      ui.NewSignal(false),
		format:          ui.NewSignal(exportFormats[0]),
		busy:            ui.NewSignal(false),
		error:           ui.NewSignal(""),
		summary:         ui.NewSignal(""),
		collectionNames: make(map[string]string),
	}
}

type exportRequestOption struct {
	ID           string
	Label        string
	Method       string
	CollectionID string
}

var exportFormats = []string{"Postman v2.1", "OpenAPI 3.1", "cURL"}

var exportFormatIcons = map[string]string{
	"Postman v2.1": "P",
	"OpenAPI 3.1":  "OAS",
	"cURL":         "curl",
}

var (
	exportDialogStyle = s.Of(s.Width(520), s.Gap(10))

	exportSectionTitleStyle = s.Of(fontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))

	exportFormatCardStyle = s.Of(
		s.Width(120), s.Height(64), s.Radius(8), s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	exportFormatCardSelectedStyle = s.Of(
		s.Background(accentTint), s.BorderColor(accentStrong), s.TextColor(accentStrong),
	)
	exportFormatIconStyle = s.Of(
		s.Width(26), s.Height(22), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		fontSize(10), s.FontWeight(s.Bold), s.SingleLine(true),
	)

	exportSelectTriggerStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.NoShrink(false), s.Height(32),
		s.Padding(4, 8), s.Radius(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	)
	exportSelectTextStyle = s.Of(fontSize(12), s.SingleLine(true), s.MinWidth(0), s.NoShrink(false))

	exportRangeButtonStyle = s.Of(
		s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Radius(6), s.Align(s.Center), s.Gap(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)

	exportCancelButtonStyle = s.Of(
		s.Height(30), s.Padding(4, 14), s.Radius(7), fontSize(12), s.NoShrink(true),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	exportPrimaryButtonStyle = s.Of(
		s.Height(30), s.Padding(6, 14), s.Radius(6), fontSize(12), s.NoShrink(true),
		s.Background(accentStrong), s.BorderWidth(0),
		s.TextColor(s.LightDark(s.Hex("#ffffff"), s.Hex("#ffffff"))),
		s.Hover(s.Background(accentHover)),
		s.Focused(s.Background(accentHover)),
	)
	exportSecondaryButtonStyle = s.Of(
		s.Height(30), s.Padding(6, 12), s.Radius(6), fontSize(12), s.NoShrink(true),
		s.Background(cyan.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(cyan), s.TextColor(cyan),
		s.Hover(s.Background(cyan.Alpha(0.2))),
	)

	exportPickerStyle     = s.Of(s.Width(560), s.Height(520), s.Gap(10))
	exportRequestRowStyle = s.Of(
		s.Width(s.Fill), s.Height(38), s.Padding(0, 10), s.Radius(6), s.Gap(8), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	exportRequestRowSelectedStyle = s.Of(
		s.Background(accentTint), s.BorderColor(accentStrong),
	)
	exportCheckStyle = s.Of(
		s.Width(16), s.Height(16), s.Radius(4), s.BorderWidth(1), s.BorderColor(accentStrong),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	exportCheckFilledStyle = s.Of(s.Background(accentStrong))
)

func exportFormatColor(label string) s.Color {
	switch label {
	case "Postman v2.1":
		return s.LightDark(s.Hex("#ea580c"), s.Hex("#fb923c"))
	case "OpenAPI 3.1":
		return cyan
	case "cURL":
		return purple
	}
	return s.Palette.TextMuted
}

func (a *App) openExportDialog(_ string) {
	collectionIDs := []string{""}
	collectionNames := map[string]string{"": locales.Msg0037()}
	for _, root := range a.collections {
		if root.kind != nodeCollection {
			continue
		}
		collectionIDs = append(collectionIDs, root.id)
		collectionNames[root.id] = root.nameNow()
	}
	a.exports.collectionNames = collectionNames
	a.exports.collectionOpts.Set(collectionIDs)
	a.exports.requestOptions = a.collectExportRequests()

	a.exports.collection.Set("")
	a.exports.scopeMode.Set("all")
	a.exports.selectedIDs.Set([]string{})
	a.exports.pickerOpen.Set(false)
	a.exports.format.Set(exportFormats[0])
	a.exports.busy.Set(false)
	a.exports.error.Set("")
	a.exports.summary.Set("")
	a.exports.result = nil
	a.exports.open.Set(true)
}

func (a *App) collectExportRequests() []exportRequestOption {
	var options []exportRequestOption
	for _, root := range a.collections {
		if root.kind != nodeCollection {
			continue
		}
		var walk func([]*treeNode, string)
		walk = func(children []*treeNode, prefix string) {
			for _, child := range children {
				switch child.kind {
				case nodeFolder:
					walk(child.children, prefix+child.nameNow()+" / ")
				case nodeRequest:
					if child.request == nil {
						continue
					}
					options = append(options, exportRequestOption{
						ID:           child.id,
						Label:        prefix + child.nameNow(),
						Method:       strings.ToUpper(child.request.method.Get()),
						CollectionID: root.id,
					})
				}
			}
		}
		walk(root.children, root.nameNow()+" / ")
	}
	return options
}

func (a *App) openExportDialogForNode(node *treeNode) {
	a.openExportDialog("")
	if node == nil {
		return
	}
	root := node
	for root.parent != nil && root.kind != nodeCollection {
		root = root.parent
	}
	if root.kind != nodeCollection {
		return
	}
	a.exports.collection.Set(root.id)
	a.exports.scopeMode.Set("partial")

	seen := make(map[string]bool)
	var ids []string
	var collect func(*treeNode)
	collect = func(current *treeNode) {
		if current.kind == nodeRequest {
			if current.request != nil && !seen[current.id] {
				seen[current.id] = true
				ids = append(ids, current.id)
			}
			return
		}
		for _, child := range current.children {
			collect(child)
		}
	}
	collect(node)
	a.exports.selectedIDs.Set(ids)
}

func (a *App) exportFilteredRequests() []exportRequestOption {
	collectionID := a.exports.collection.Peek()
	out := make([]exportRequestOption, 0, len(a.exports.requestOptions))
	for _, option := range a.exports.requestOptions {
		if collectionID == "" || option.CollectionID == collectionID {
			out = append(out, option)
		}
	}
	return out
}

func (a *App) exportScopeIDs() []string {
	selected := a.exports.selectedIDs.Peek()
	collectionID := a.exports.collection.Peek()
	if collectionID == "" {
		return selected
	}
	allowed := make(map[string]bool)
	for _, option := range a.exports.requestOptions {
		if option.CollectionID == collectionID {
			allowed[option.ID] = true
		}
	}
	out := make([]string, 0, len(selected))
	for _, id := range selected {
		if allowed[id] {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) toggleExportRequest(id string) {
	ids := slices.Clone(a.exports.selectedIDs.Peek())
	if index := slices.Index(ids, id); index >= 0 {
		ids = slices.Delete(ids, index, index+1)
	} else {
		ids = append(ids, id)
	}
	a.exports.selectedIDs.Set(ids)
}

func exportFormatValue(label string) export.Format {
	switch label {
	case "OpenAPI 3.1":
		return export.FormatOpenAPI
	case "cURL":
		return export.FormatCURL
	}
	return export.FormatPostman
}

func (a *App) generateExport(_ export.Scope, format export.Format) (export.Result, error) {
	scope := export.Scope{Kind: export.ScopeAll}
	if a.exports.scopeMode.Peek() == "partial" {
		scope = export.Scope{Kind: export.ScopeSelected, NodeIDs: a.exportScopeIDs()}
	}
	selected, err := export.SelectScope(a.snapshotWorkspace().Nodes, scope)
	if err != nil {
		return export.Result{}, err
	}
	name := "WireReq"
	if collectionID := a.exports.collection.Peek(); collectionID != "" {
		if node := a.nodes[collectionID]; node != nil {
			name = node.nameNow()
		}
	}
	switch format {
	case export.FormatPostman:
		return export.Postman(selected, name)
	case export.FormatOpenAPI:
		return export.OpenAPI(selected, name)
	case export.FormatCURL:
		return export.CURL(selected, name)
	}
	return export.Result{}, fmt.Errorf("%s", locales.Msg0038(string(format)))
}

func (a *App) exportSummaryText(result export.Result, destination string) string {
	summary := locales.Msg0039(result.Exported)
	if destination != "" {
		summary += "：" + destination
	}
	if result.SkippedWS > 0 {
		summary += locales.Msg0040(result.SkippedWS)
	}
	if result.SkippedGRPC > 0 {
		summary += locales.Msg0540(result.SkippedGRPC)
	}
	if result.SkippedAuth > 0 {
		summary += locales.Msg0041(result.SkippedAuth)
	}
	if len(result.Notes) > 0 {
		summary += "；" + strings.Join(result.Notes, "；")
	}
	return summary
}

func (a *App) performExport(ctx *ui.Context, clipboard bool) {
	if a.exports.busy.Peek() {
		return
	}
	format := exportFormatValue(a.exports.format.Peek())
	a.exports.busy.Set(true)
	a.exports.error.Set("")
	a.exports.summary.Set("")

	result, err := a.generateExport(export.Scope{}, format)
	if err != nil {
		a.exports.busy.Set(false)
		a.exports.error.Set(locales.Msg0042() + err.Error())
		a.logger.Error("export failed", "err", err)
		return
	}
	a.exports.result = &result

	if format == export.FormatCURL && clipboard {
		if err := a.writeClipboard(string(result.Data)); err != nil {
			a.exports.busy.Set(false)
			a.exports.error.Set(locales.Msg0043() + err.Error())
			a.logger.Error("export clipboard failed", "err", err)
			return
		}
		summary := a.exportSummaryText(result, locales.Msg0044())
		a.exports.summary.Set(summary)
		a.notice.Set(summary)
		a.exports.busy.Set(false)
		return
	}

	if a.saveFile == nil {
		a.exports.busy.Set(false)
		a.exports.error.Set(locales.Msg0045())
		return
	}
	filename, data := result.Filename, result.Data
	go func() {
		path, err := a.saveFile(filename, data)
		ctx.Post(func() {
			a.exports.busy.Set(false)
			if err != nil {
				a.exports.error.Set(locales.Msg0046() + err.Error())
				a.logger.Error("export save failed", "err", err)
				return
			}
			if path == "" {
				a.exports.summary.Set(locales.Msg0047())
				return
			}
			summary := a.exportSummaryText(result, path)
			a.exports.summary.Set(summary)
			a.notice.Set(summary)
		})
	}()
}

func (a *App) exportDialog() {
	ui.Dialog(a.exports.open, func(_ ui.Element) {
		ui.Column().Style(exportDialogStyle).Children(func() {
			ui.Text(locales.Msg0048).Style(envManagerTitleStyle)
			ui.Text(locales.Msg0049).Style(exportSectionTitleStyle)
			ui.DynamicOn(a.exports.format.Get, func(format string) {
				ui.Row().Style(bodyToolbarStyle).Children(func() {
					for _, item := range exportFormats {
						name := item
						card := ui.Button("").Label(locales.Msg0050() + name).Style(exportFormatCardStyle)
						if name == format {
							card.Style(exportFormatCardSelectedStyle)
						}
						card.OnClick(func() { a.exports.format.Set(name) })
						card.Children(func() {
							icon := ui.Box().Style(exportFormatIconStyle)
							icon.Style(s.TextColor(exportFormatColor(name)))
							icon.Children(func() { ui.Text(exportFormatIcons[name]) })
							ui.Text(name).Style(fontSize(12))
						})
					}
				})
			})
			ui.Text(locales.Msg0051).Style(exportSectionTitleStyle)
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Text(locales.Msg0052).Style(paramsHintStyle)
				ui.SelectNamed(a.exports.collection, a.exports.collectionOpts, func(id string) string {
					return a.exports.collectionNames[id]
				}).Style(exportSelectTriggerStyle)
			})
			ui.RadioGroup(func() {
				ui.Radio(a.exports.scopeMode, "all", locales.Msg0053())
				ui.Radio(a.exports.scopeMode, "partial", locales.Msg0054())
			})
			ui.DynamicOn(a.exports.scopeMode.Get, func(mode string) {
				if mode != "partial" {
					return
				}
				ui.DynamicOn(func() string { return strings.Join(a.exports.selectedIDs.Get(), "\x00") }, func(string) {
					count := len(a.exportScopeIDs())
					button := ui.Button("").Label(locales.Msg0055()).Style(exportRangeButtonStyle)
					button.OnClick(func() { a.exports.pickerOpen.Set(true) })
					button.Children(func() {
						ui.Text(locales.Msg0056(count)).Style(s.TextColor(accentStrong))
						ui.Spacer()
						ui.Text("›").Style(s.TextColor(s.Palette.TextMuted))
					})
				})
			})
			ui.DynamicOn(a.exports.error.Get, func(message string) {
				if strings.TrimSpace(message) != "" {
					ui.Text(message).Style(paramsHintStyle)
				}
			})
			ui.DynamicOn(a.exports.summary.Get, func(summary string) {
				if strings.TrimSpace(summary) != "" {
					ui.Text(summary).Style(paramsHintStyle)
				}
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0018).Label(locales.Msg0057()).
					OnClick(func() { a.exports.open.Set(false) }).
					Style(exportCancelButtonStyle)
				ui.DynamicOn(a.exports.format.Get, func(format string) {
					if format == "cURL" {
						ui.Button(locales.Msg0058).Label(locales.Msg0059()).
							Disabled(func() bool { return a.exports.busy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), false) }).
							Style(exportSecondaryButtonStyle)
						ui.PrimaryButton(locales.Msg0060).Label(locales.Msg0061()).
							Disabled(func() bool { return a.exports.busy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), true) }).
							Style(exportPrimaryButtonStyle).FocusRing(false)
						return
					}
					ui.PrimaryButton(locales.Msg0062).Label(locales.Msg0062()).
						Disabled(func() bool { return a.exports.busy.Get() }).
						OnClick(func() { a.performExport(ui.Current(), false) }).
						Style(exportPrimaryButtonStyle).FocusRing(false)
				})
			})
		})
	})
}

func (a *App) exportPickerDialog() {
	ui.Dialog(a.exports.pickerOpen, func(panel ui.Element) {
		panel.Style(exportPickerStyle)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(locales.Msg0063).Style(envManagerTitleStyle)
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(8)).Children(func() {
				ui.DynamicOn(func() string { return strings.Join(a.exports.selectedIDs.Get(), "\x00") }, func(string) {
					ids := a.exports.selectedIDs.Peek()
					for _, option := range a.exportFilteredRequests() {
						selected := slices.Contains(ids, option.ID)
						row := ui.Button("").Label(locales.Msg0064() + option.Label).Style(exportRequestRowStyle)
						if selected {
							row.Style(exportRequestRowSelectedStyle)
						}
						id, method, label := option.ID, option.Method, option.Label
						row.OnClick(func() { a.toggleExportRequest(id) })
						row.Children(func() {
							mark := ui.Box().Style(exportCheckStyle)
							if selected {
								mark.Style(exportCheckFilledStyle)
							}
							_ = mark
							if method != "" {
								methodBadge(func() string { return method })
							}
							ui.Text(label).Style(exportSelectTextStyle)
						})
					}
				})
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0018).Label(locales.Msg0065()).
					OnClick(func() { a.exports.pickerOpen.Set(false) }).
					Style(exportCancelButtonStyle)
				count := len(a.exportScopeIDs())
				ui.PrimaryButton(locales.Msg0066(count)).Label(locales.Msg0067()).
					OnClick(func() { a.exports.pickerOpen.Set(false) }).
					Style(exportPrimaryButtonStyle).FocusRing(false)
			})
		})
	})
}
