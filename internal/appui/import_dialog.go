package appui

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/openapi"
	"github.com/liwook/WireReq/internal/workspace"
)

const maxOpenAPISourceBytes = 10 << 20

func (a *App) openImportDialog() {
	a.importError.Set("")
	a.importDragOver.Set(false)
	a.importOpen.Set(true)
}

func (a *App) acceptImportFiles(files []string) {
	a.importDragOver.Set(false)
	if a.importBusy.Peek() || len(files) == 0 {
		return
	}
	if len(files) != 1 {
		a.importError.Set("一次只能拖入一个 OpenAPI 文件")
		return
	}
	path := strings.TrimSpace(files[0])
	if path == "" {
		a.importError.Set("拖入的文件路径为空")
		return
	}
	a.importSource.Set(path)
	a.importError.Set("")
}

func (a *App) importDialog() {
	ui.Dialog(a.importOpen, func(panel ui.Element) {
		panel.
			OnFileDragOver(a.importDragOver.Set).
			OnFileDrop(func(files []string) { a.acceptImportFiles(files) })
		ui.Column().Style(importDialogStyle).Children(func() {
			ui.Text("导入 OpenAPI").Style(envManagerTitleStyle)
			ui.Text("支持本地文件路径或 HTTP(S) URL，OpenAPI 3.0 / 3.1 的 JSON 或 YAML。").
				Style(paramsHintStyle)
			ui.Text("文档没有 servers 时，导入的请求 URL 只保留路径。").
				Style(paramsHintStyle)
			ui.Text("OpenAPI 文件或 URL").Style(bodyModeLabelStyle)
			ui.TextInput(a.importSource).
				Placeholder("文件路径或 URL").
				Label("OpenAPI 文件或 URL").
				Style(s.Width(s.Fill), s.MinWidth(0)).
				Disabled(func() bool { return a.importBusy.Get() })
			ui.Box().
				Style(s.Dynamic(func() s.Attr {
					if a.importDragOver.Get() {
						return importDropZoneHotStyle
					}
					return importDropZoneStyle
				})).
				OnFileDragOver(a.importDragOver.Set).
				OnFileDrop(func(files []string) { a.acceptImportFiles(files) }).
				Children(func() {
					ui.Text("也可以把 OpenAPI 文件拖到这里").Style(paramsHintStyle)
				})
			ui.Text("正在导入…").Style(paramsHintStyle).
				Hidden(func() bool { return !a.importBusy.Get() })
			ui.Text(a.importError).Style(fieldErrorStyle).Selectable().
				Hidden(func() bool { return a.importError.Get() == "" })
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button("取消").Label("取消").
					Disabled(func() bool { return a.importBusy.Get() }).
					OnClick(func() { a.importOpen.Set(false) })
				ui.PrimaryButton(func() string { return importActionLabel(a.importBusy.Get()) }).
					Label(func() string { return importActionLabel(a.importBusy.Get()) }).
					Disabled(func() bool {
						return a.importBusy.Get() || strings.TrimSpace(a.importSource.Get()) == ""
					}).
					OnClick(func() { a.importOpenAPI() })
			})
		})
	})
}

func importActionLabel(busy bool) string {
	if busy {
		return "导入中…"
	}
	return "导入"
}

func (a *App) importOpenAPI() {
	if a.importBusy.Peek() {
		return
	}
	source := strings.TrimSpace(a.importSource.Peek())
	if source == "" {
		a.importError.Set("请输入 OpenAPI 文件路径或 URL")
		return
	}
	a.importBusy.Set(true)
	a.importError.Set("")
	c := ui.Current()
	go func() {
		data, err := loadOpenAPISource(source)
		if err != nil {
			c.Post(func() {
				a.importBusy.Set(false)
				a.importError.Set("导入失败：" + err.Error())
			})
			return
		}
		collection, err := openapi.Import(data)
		if err != nil {
			c.Post(func() {
				a.importBusy.Set(false)
				a.importError.Set("导入失败：" + err.Error())
			})
			return
		}
		c.Post(func() {
			a.finishImport(collection)
		})
	}()
}

func (a *App) finishImport(collection workspace.Collection) {
	count := a.addImportedCollection(collection)
	a.importBusy.Set(false)
	if count == 0 {
		a.importError.Set("OpenAPI 文件中没有可导入的请求")
		return
	}
	a.importError.Set("")
	a.importOpen.Set(false)
	a.notice.Set(fmt.Sprintf("已导入“%s”，%d 个请求", collection.Name, count))
}

func (a *App) addImportedCollection(collection workspace.Collection) int {
	roots, requests, expanded := buildRuntimeWorkspace([]workspace.Collection{collection})
	if len(roots) == 0 {
		return 0
	}
	a.collections = append(a.collections, roots[0])
	for id, request := range requests {
		a.requests[id] = request
	}
	for _, id := range expanded {
		a.treeExpanded.Add(id)
	}
	a.indexTree()
	a.sidebarTab.Set(sidebarCollections)
	a.query.Set("")
	a.treeSelected.Set(roots[0].id)
	a.treeRev.Update(func(value int) int { return value + 1 })
	return len(requests)
}

func loadOpenAPISource(source string) ([]byte, error) {
	if isHTTPURL(source) {
		request, err := http.NewRequest(http.MethodGet, source, nil)
		if err != nil {
			return nil, fmt.Errorf("下载 OpenAPI 文件失败：%w", err)
		}
		request.Header.Set("User-Agent", "WireReq")
		client := &http.Client{Timeout: 30 * time.Second}
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf("下载 OpenAPI 文件失败：%w", err)
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return nil, fmt.Errorf("下载 OpenAPI 文件失败：HTTP %s", response.Status)
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, maxOpenAPISourceBytes+1))
		if err != nil {
			return nil, fmt.Errorf("读取下载内容失败：%w", err)
		}
		if len(data) > maxOpenAPISourceBytes {
			return nil, fmt.Errorf("下载内容超过 %s 上限", formatBytes(maxOpenAPISourceBytes))
		}
		return data, nil
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败：%w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("读取文件失败：%s 是目录", source)
	}
	if info.Size() > maxOpenAPISourceBytes {
		return nil, fmt.Errorf("文件超过 %s 上限", formatBytes(maxOpenAPISourceBytes))
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败：%w", err)
	}
	return data, nil
}

func isHTTPURL(source string) bool {
	lower := strings.ToLower(source)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}
