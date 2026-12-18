package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/export"
)

var exportFormats = []string{"Postman v2.1", "OpenAPI 3.1", "cURL"}

var exportDialogStyle = s.Of(s.Width(460), s.Gap(10))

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
				}
			}
		}
		walk(root.children, root.nameNow()+" / ")
	}
	a.exportScopeMap = scopes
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
				ui.Select(a.exportScope, a.exportScopes)
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Text("格式").Style(paramsHintStyle)
				ui.Select(a.exportFormat, exportFormats)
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
					Style(responseLiveButtonStyle)
				ui.DynamicOn(a.exportFormat.Get, func(format string) {
					if format == "cURL" {
						ui.Button("保存为 .txt").Label("保存 cURL 文件").
							Disabled(func() bool { return a.exportBusy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), false) }).
							Style(responseLiveButtonStyle)
						ui.Button("复制 cURL").Label("复制 cURL 命令").
							Disabled(func() bool { return a.exportBusy.Get() }).
							OnClick(func() { a.performExport(ui.Current(), true) }).
							Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
						return
					}
					ui.Button("导出文件").Label("导出文件").
						Disabled(func() bool { return a.exportBusy.Get() }).
						OnClick(func() { a.performExport(ui.Current(), false) }).
						Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
				})
			})
		})
	})
}
