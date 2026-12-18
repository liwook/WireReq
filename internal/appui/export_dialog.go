package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/export"
)

var exportFormats = []string{"Postman v2.1", "OpenAPI 3.1", "cURL"}

type exportScopeMeta struct {
	Method string
}

var (
	exportDialogStyle = s.Of(s.Width(460), s.Gap(10))

	exportSelectTriggerStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.NoShrink(false), s.Height(32),
		s.Padding(4, 8), s.Radius(6), s.Gap(6), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	)
	exportSelectTextStyle  = s.Of(s.FontSize(12), s.SingleLine(true), s.MinWidth(0), s.NoShrink(false))
	exportSelectPopupStyle = s.Of(
		s.Width(420), s.Padding(4), s.Radius(8), s.Gap(2),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	exportSelectItemStyle = s.Of(
		s.Height(34), s.Padding(0, 8), s.Radius(6), s.Gap(6), s.Align(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Focused(s.Background(accentTint)),
		s.Checked(s.Background(accentTint)),
	)
	exportCancelButtonStyle = s.Of(
		s.Height(30), s.Padding(4, 14), s.Radius(7), s.FontSize(12), s.NoShrink(true),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	exportPrimaryButtonStyle = s.Of(
		s.Height(30), s.Padding(6, 14), s.Radius(7), s.FontSize(12), s.NoShrink(true),
		s.Background(accentStrong), s.TextColor(s.LightDark(s.Hex("#ffffff"), s.Hex("#ffffff"))),
		s.Hover(s.Background(accentHover)),
	)
	exportSecondaryButtonStyle = s.Of(
		s.Height(30), s.Padding(6, 12), s.Radius(7), s.FontSize(12), s.NoShrink(true),
		s.Background(cyan.Alpha(0.12)), s.TextColor(cyan),
		s.Hover(s.Background(cyan.Alpha(0.2))),
	)
)

func uniqueExportLabel(base string, used map[string]bool) string {
	if !used[base] {
		used[base] = true
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s（%d）", base, i)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

func (a *App) openExportDialog(preferred string) {
	options := []string{"全部请求"}
	scopes := map[string]export.Scope{
		"全部请求": {Kind: export.ScopeAll},
	}
	used := map[string]bool{"全部请求": true}
	meta := make(map[string]exportScopeMeta)
	for _, root := range a.collections {
		if root.kind != nodeCollection {
			continue
		}
		collectionLabel := uniqueExportLabel("集合："+root.nameNow(), used)
		options = append(options, collectionLabel)
		scopes[collectionLabel] = export.Scope{Kind: export.ScopeCollection, NodeID: root.id}
		var walk func([]*treeNode, string)
		walk = func(children []*treeNode, prefix string) {
			for _, child := range children {
				switch child.kind {
				case nodeFolder:
					path := prefix + child.nameNow()
					label := uniqueExportLabel("文件夹："+path, used)
					options = append(options, label)
					scopes[label] = export.Scope{Kind: export.ScopeFolder, NodeID: child.id}
					walk(child.children, path+" / ")
				case nodeRequest:
					label := uniqueExportLabel("请求："+prefix+child.nameNow(), used)
					options = append(options, label)
					scopes[label] = export.Scope{Kind: export.ScopeRequest, NodeID: child.id}
					if child.request != nil {
						meta[label] = exportScopeMeta{Method: strings.ToUpper(child.request.method.Get())}
					}
				}
			}
		}
		walk(root.children, root.nameNow()+" / ")
	}
	a.exportScopeMap = scopes
	a.exportScopeMeta = meta
	a.exportScopes.Set(options)
	selected := preferred
	if _, ok := scopes[selected]; !ok {
		selected = options[0]
	}
	a.exportScope.Set(selected)
	a.exportFormat.Set(exportFormats[0])
	a.exportBusy.Set(false)
	a.exportError.Set("")
	a.exportSummary.Set("")
	a.exportResult = nil
	a.exportOpen.Set(true)
}

func (a *App) openExportDialogForNode(node *treeNode) {
	a.openExportDialog("")
	if node == nil {
		return
	}
	kind := ""
	switch node.kind {
	case nodeCollection:
		kind = export.ScopeCollection
	case nodeFolder:
		kind = export.ScopeFolder
	case nodeRequest:
		kind = export.ScopeRequest
	}
	for label, scope := range a.exportScopeMap {
		if scope.Kind == kind && scope.NodeID == node.id {
			a.exportScope.Set(label)
			return
		}
	}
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

func (a *App) generateExport(scope export.Scope, format export.Format) (export.Result, error) {
	selected, err := export.SelectScope(a.snapshotWorkspace().Nodes, scope)
	if err != nil {
		return export.Result{}, err
	}
	name := "WireReq"
	if scope.Kind == export.ScopeCollection || scope.Kind == export.ScopeFolder || scope.Kind == export.ScopeRequest {
		if node := a.nodes[scope.NodeID]; node != nil {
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
	return export.Result{}, fmt.Errorf("不支持的导出格式：%s", format)
}

func (a *App) exportSummaryText(result export.Result, destination string) string {
	summary := fmt.Sprintf("已导出 %d 个请求", result.Exported)
	if destination != "" {
		summary += "：" + destination
	}
	if result.SkippedWS > 0 {
		summary += fmt.Sprintf("，跳过 %d 个 WebSocket 请求", result.SkippedWS)
	}
	if result.SkippedAuth > 0 {
		summary += fmt.Sprintf("，跳过 %d 项鉴权配置", result.SkippedAuth)
	}
	if len(result.Notes) > 0 {
		summary += "；" + strings.Join(result.Notes, "；")
	}
	return summary
}

func (a *App) performExport(ctx *ui.Context, clipboard bool) {
	if a.exportBusy.Peek() {
		return
	}
	format := exportFormatValue(a.exportFormat.Peek())
	scope := a.exportScopeMap[a.exportScope.Peek()]
	a.exportBusy.Set(true)
	a.exportError.Set("")
	a.exportSummary.Set("")

	result, err := a.generateExport(scope, format)
	if err != nil {
		a.exportBusy.Set(false)
		a.exportError.Set("导出失败：" + err.Error())
		a.logger.Error("export failed", "err", err)
		return
	}
	a.exportResult = &result

	if format == export.FormatCURL && clipboard {
		if err := a.writeClipboard(string(result.Data)); err != nil {
			a.exportBusy.Set(false)
			a.exportError.Set("复制失败：" + err.Error())
			a.logger.Error("export clipboard failed", "err", err)
			return
		}
		summary := a.exportSummaryText(result, "剪贴板")
		a.exportSummary.Set(summary)
		a.notice.Set(summary)
		a.exportBusy.Set(false)
		return
	}

	if a.saveFile == nil {
		a.exportBusy.Set(false)
		a.exportError.Set("当前环境不支持保存文件")
		return
	}
	filename, data := result.Filename, result.Data
	go func() {
		path, err := a.saveFile(filename, data)
		ctx.Post(func() {
			a.exportBusy.Set(false)
			if err != nil {
				a.exportError.Set("保存失败：" + err.Error())
				a.logger.Error("export save failed", "err", err)
				return
			}
			if path == "" {
				a.exportSummary.Set("已取消保存")
				return
			}
			summary := a.exportSummaryText(result, path)
			a.exportSummary.Set(summary)
			a.notice.Set(summary)
		})
	}()
}

func (a *App) exportDialog() {
	ui.Dialog(a.exportOpen, func(_ ui.Element) {
		ui.Column().Style(exportDialogStyle).Children(func() {
			ui.Text("导出").Style(envManagerTitleStyle)
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Text("范围").Style(paramsHintStyle)
				scopeSelect := ui.SelectBase(a.exportScope)
				scopeSelect.Trigger.Label("导出范围").Style(exportSelectTriggerStyle).Children(func() {
					ui.DynamicOn(a.exportScope.Get, func(label string) {
						meta := a.exportScopeMeta[label]
						if meta.Method != "" {
							method := meta.Method
							methodBadge(func() string { return method })
						}
						ui.Text(label).Style(exportSelectTextStyle)
					})
				})
				scopeSelect.Popup(func(panel ui.Element) {
					panel.Style(exportSelectPopupStyle)
					for _, label := range a.exportScopes.Peek() {
						method := a.exportScopeMeta[label].Method
						item := scopeSelect.Item(label).Label(label).Style(exportSelectItemStyle)
						item.Children(func() {
							if method != "" {
								methodBadge(func() string { return method })
							}
							ui.Text(label).Style(exportSelectTextStyle)
						})
					}
				})
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Text("格式").Style(paramsHintStyle)
				ui.Select(a.exportFormat, exportFormats).Style(exportSelectTriggerStyle)
			})
			ui.DynamicOn(a.exportError.Get, func(message string) {
				if strings.TrimSpace(message) != "" {
					ui.Text(message).Style(paramsHintStyle)
				}
			})
			ui.DynamicOn(a.exportSummary.Get, func(summary string) {
				if strings.TrimSpace(summary) != "" {
					ui.Text(summary).Style(paramsHintStyle)
				}
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button("取消").Label("取消导出").
					OnClick(func() { a.exportOpen.Set(false) }).
					Style(exportCancelButtonStyle)
				ui.DynamicOn(a.exportFormat.Get, func(format string) {
					if format == "cURL" {
						ui.Button("保存为 .txt").Label("保存 cURL 文件").
							Disabled(func() bool { return a.exportBusy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), false) }).
							Style(exportSecondaryButtonStyle)
						ui.Button("复制 cURL").Label("复制 cURL 命令").
							Disabled(func() bool { return a.exportBusy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), true) }).
							Style(exportPrimaryButtonStyle)
						return
					}
					ui.Button("导出文件").Label("导出文件").
						Disabled(func() bool { return a.exportBusy.Get() }).
						OnClick(func() { a.performExport(ui.Current(), false) }).
						Style(exportPrimaryButtonStyle)
				})
			})
		})
	})
}
