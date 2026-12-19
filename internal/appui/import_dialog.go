package appui

import (
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/openapi"
	"github.com/liwook/WireReq/internal/postman"
	"github.com/liwook/WireReq/internal/workspace"
)

const maxImportSourceBytes = 10 << 20

func (a *App) openImportDialog() {
	a.importError.Set("")
	a.importDragOver.Set(false)
	a.importDone.Set(false)
	a.importSummary.Set("")
	a.importWarnings.Set("")
	a.importOpen.Set(true)
}

func (a *App) closeImportDialog() {
	a.importOpen.Set(false)
	a.importBusy.Set(false)
	a.importDragOver.Set(false)
}

func (a *App) acceptImportFiles(files []string) {
	a.importDragOver.Set(false)
	if a.importBusy.Peek() || a.importDone.Peek() || len(files) == 0 {
		return
	}
	if len(files) != 1 {
		a.importError.Set(i18n.S("一次只能拖入一个导入文件"))
		return
	}
	path := strings.TrimSpace(files[0])
	if path == "" {
		a.importError.Set(i18n.S("拖入的文件路径为空"))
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
			ui.Text(i18n.L("导入 API 文档")).Style(envManagerTitleStyle)
			ui.Text(i18n.L("支持本地文件路径或 HTTP(S) URL，OpenAPI 3.0 / 3.1 与 Postman Collection v2.1。")).
				Style(paramsHintStyle)
			ui.Text(i18n.L("OpenAPI 文档没有 servers 时，导入的请求 URL 只保留路径。")).
				Style(paramsHintStyle)
			ui.Text(i18n.L("OpenAPI 或 Postman 文件或 URL")).Style(bodyModeLabelStyle)
			ui.TextInput(a.importSource).
				Placeholder(i18n.S("文件路径或 URL")).
				Label(i18n.S("OpenAPI 或 Postman 文件或 URL")).
				Style(s.Width(s.Fill), s.MinWidth(0)).
				Disabled(func() bool { return a.importBusy.Get() || a.importDone.Get() })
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
					ui.Text(i18n.L("也可以把 OpenAPI 或 Postman 文件拖到这里")).Style(paramsHintStyle)
				})
			ui.Text(i18n.L("正在导入…")).Style(paramsHintStyle).
				Hidden(func() bool { return !a.importBusy.Get() })
			ui.Text(a.importError).Style(fieldErrorStyle).Selectable().
				Hidden(func() bool { return a.importError.Get() == "" })
			ui.Show(func() bool { return a.importDone.Get() }, func() {
				ui.Text(a.importSummary).Style(importSummaryStyle)
				ui.Show(func() bool { return a.importWarnings.Get() != "" }, func() {
					ui.Text(i18n.L("导入提示：")).Style(bodyModeLabelStyle)
					ui.ScrollView().Style(importWarningListStyle).Children(func() {
						ui.Text(a.importWarnings).Style(paramsHintStyle).Selectable()
					})
				})
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Show(func() bool { return !a.importDone.Get() }, func() {
					ui.Button(i18n.L("取消")).Label(i18n.S("取消")).
						Disabled(func() bool { return a.importBusy.Get() }).
						OnClick(func() { a.closeImportDialog() })
				})
				primaryLabel := func() string {
					if a.importDone.Get() {
						return i18n.S("关闭")
					}
					return importActionLabel(a.importBusy.Get())
				}
				ui.PrimaryButton(primaryLabel).
					Label(primaryLabel).
					Disabled(func() bool {
						return a.importBusy.Get() || (!a.importDone.Get() && strings.TrimSpace(a.importSource.Get()) == "")
					}).
					OnClick(func() {
						if a.importDone.Peek() {
							a.closeImportDialog()
							return
						}
						a.importDocument()
					})
			})
		})
	})
}

func importActionLabel(busy bool) string {
	if busy {
		return i18n.S("导入中…")
	}
	return i18n.S("导入")
}

func (a *App) importDocument() {
	if a.importBusy.Peek() || a.importDone.Peek() {
		return
	}
	source := strings.TrimSpace(a.importSource.Peek())
	if source == "" {
		a.importError.Set(i18n.S("请输入 API 文档文件路径或 URL"))
		return
	}
	a.importBusy.Set(true)
	a.importError.Set("")
	a.importDone.Set(false)
	a.importSummary.Set("")
	a.importWarnings.Set("")
	c := ui.Current()
	go func() {
		data, err := loadImportSource(source)
		if err != nil {
			c.Post(func() {
				a.importBusy.Set(false)
				a.importError.Set(i18n.S("导入失败：") + err.Error())
				a.logger.Error("import failed", "err", err)
			})
			return
		}
		if postman.Detect(data) {
			result, err := postman.Import(data)
			if err != nil {
				c.Post(func() {
					a.importBusy.Set(false)
					a.importError.Set(i18n.S("导入失败：") + err.Error())
				})
				return
			}
			c.Post(func() {
				a.finishImport(result.Root, result.Environment, result.Warnings)
			})
			return
		}
		collection, err := openapi.Import(data)
		if err != nil {
			c.Post(func() {
				a.importBusy.Set(false)
				a.importError.Set(i18n.S("导入失败：") + err.Error())
				a.logger.Error("import failed", "err", err)
			})
			return
		}
		c.Post(func() {
			a.finishImport(collection, nil, nil)
		})
	}()
}

func (a *App) finishImport(root workspace.Node, environment *workspace.Environment, warnings []string) {
	count := a.addImportedCollection(root)
	a.importBusy.Set(false)
	if count == 0 {
		a.importError.Set(i18n.S("导入文件中没有可导入的请求"))
		a.logger.Warn("import contained no requests", "collection", root.Name)
		return
	}
	a.addImportedEnvironment(environment)
	a.importError.Set("")
	summary := fmt.Sprintf(i18n.S("已导入“%s”，%d 个请求"), root.Name, count)
	if len(warnings) > 0 {
		a.logger.Warn("import completed with warnings", "collection", root.Name, "count", len(warnings))
		withWarnings := fmt.Sprintf(i18n.S("%s，%d 条提示"), summary, len(warnings))
		a.importDone.Set(true)
		a.importSummary.Set(withWarnings)
		a.importWarnings.Set(strings.Join(warnings, "\n"))
		a.notice.Set(withWarnings)
		return
	}
	a.importOpen.Set(false)
	a.notice.Set(summary)
}

func (a *App) addImportedEnvironment(model *workspace.Environment) {
	if model == nil {
		return
	}
	name := strings.TrimSpace(model.Name)
	if name == "" {
		name = i18n.S("导入环境")
	}
	used := make(map[string]bool)
	for _, env := range a.envs.Peek() {
		used[env.name.Peek()] = true
	}
	finalName := name
	for n := 2; used[finalName]; n++ {
		finalName = fmt.Sprintf("%s (%d)", name, n)
	}
	copy := *model
	copy.ID = workspace.NewID("env")
	copy.Name = finalName
	env := environmentFromModel(copy)
	environments := append([]*environment(nil), a.envs.Peek()...)
	environments = append(environments, env)
	a.envs.Set(environments)
	a.env.Set(env.id)
}

func (a *App) addImportedCollection(root workspace.Node) int {
	roots, requests, expanded := buildRuntimeWorkspace([]workspace.Node{root})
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

func loadImportSource(source string) ([]byte, error) {
	if isHTTPURL(source) {
		request, err := http.NewRequest(http.MethodGet, source, nil)
		if err != nil {
			return nil, fmt.Errorf(i18n.S("下载文档失败：%w"), err)
		}
		request.Header.Set("User-Agent", "WireReq")
		client := &http.Client{Timeout: 30 * time.Second}
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf(i18n.S("下载文档失败：%w"), err)
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return nil, fmt.Errorf(i18n.S("下载文档失败：HTTP %s"), response.Status)
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, maxImportSourceBytes+1))
		if err != nil {
			return nil, fmt.Errorf(i18n.S("读取下载内容失败：%w"), err)
		}
		if len(data) > maxImportSourceBytes {
			return nil, fmt.Errorf(i18n.S("下载内容超过 %s 上限"), formatBytes(maxImportSourceBytes))
		}
		return data, nil
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, fmt.Errorf(i18n.S("读取文件失败：%w"), err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf(i18n.S("读取文件失败：%s 是目录"), source)
	}
	if info.Size() > maxImportSourceBytes {
		return nil, fmt.Errorf(i18n.S("文件超过 %s 上限"), formatBytes(maxImportSourceBytes))
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf(i18n.S("读取文件失败：%w"), err)
	}
	return data, nil
}

func isHTTPURL(source string) bool {
	lower := strings.ToLower(source)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}
