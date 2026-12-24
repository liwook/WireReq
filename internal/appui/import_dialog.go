package appui

import (
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/locales"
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
		a.importError.Set(locales.Msg0152())
		return
	}
	path := strings.TrimSpace(files[0])
	if path == "" {
		a.importError.Set(locales.Msg0153())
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
			ui.Text(locales.Msg0154).Style(envManagerTitleStyle)
			ui.Text(locales.Msg0155).
				Style(paramsHintStyle)
			ui.Text(locales.Msg0156).
				Style(paramsHintStyle)
			ui.Text(locales.Msg0157).Style(bodyModeLabelStyle)
			ui.TextInput(a.importSource).
				Placeholder(locales.Msg0158()).
				Label(locales.Msg0157()).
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
					ui.Text(locales.Msg0159).Style(paramsHintStyle)
				})
			ui.Text(locales.Msg0160).Style(paramsHintStyle).
				Hidden(func() bool { return !a.importBusy.Get() })
			ui.Text(a.importError).Style(fieldErrorStyle).Selectable().
				Hidden(func() bool { return a.importError.Get() == "" })
			ui.Show(func() bool { return a.importDone.Get() }, func() {
				ui.Text(a.importSummary).Style(importSummaryStyle)
				ui.Show(func() bool { return a.importWarnings.Get() != "" }, func() {
					ui.Text(locales.Msg0161).Style(bodyModeLabelStyle)
					ui.ScrollView().Style(importWarningListStyle).Children(func() {
						ui.Text(a.importWarnings).Style(paramsHintStyle).Selectable()
					})
				})
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Show(func() bool { return !a.importDone.Get() }, func() {
					ui.Button(locales.Msg0018).Label(locales.Msg0018()).
						Disabled(func() bool { return a.importBusy.Get() }).
						OnClick(func() { a.closeImportDialog() })
				})
				primaryLabel := func() string {
					if a.importDone.Get() {
						return locales.Msg0021()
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
		return locales.Msg0162()
	}
	return locales.Msg0163()
}

func (a *App) importDocument() {
	if a.importBusy.Peek() || a.importDone.Peek() {
		return
	}
	source := strings.TrimSpace(a.importSource.Peek())
	if source == "" {
		a.importError.Set(locales.Msg0164())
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
				a.importError.Set(locales.Msg0165() + err.Error())
				a.logger.Error("import failed", "err", err)
			})
			return
		}
		if postman.Detect(data) {
			result, err := postman.Import(data)
			if err != nil {
				c.Post(func() {
					a.importBusy.Set(false)
					a.importError.Set(locales.Msg0165() + err.Error())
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
				a.importError.Set(locales.Msg0165() + err.Error())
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
		a.importError.Set(locales.Msg0166())
		a.logger.Warn("import contained no requests", "collection", root.Name)
		return
	}
	a.addImportedEnvironment(environment)
	a.importError.Set("")
	summary := locales.Msg0167(root.Name, count)
	if len(warnings) > 0 {
		a.logger.Warn("import completed with warnings", "collection", root.Name, "count", len(warnings))
		withWarnings := locales.Msg0168(summary, len(warnings))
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
		name = locales.Msg0169()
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
			return nil, i18n.Wrap(err, locales.Msg0170(err.Error()))
		}
		request.Header.Set("User-Agent", "WireReq")
		client := &http.Client{Timeout: 30 * time.Second}
		response, err := client.Do(request)
		if err != nil {
			return nil, i18n.Wrap(err, locales.Msg0170(err.Error()))
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return nil, errors.New(locales.Msg0171(response.Status))
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, maxImportSourceBytes+1))
		if err != nil {
			return nil, i18n.Wrap(err, locales.Msg0172(err.Error()))
		}
		if len(data) > maxImportSourceBytes {
			return nil, errors.New(locales.Msg0173(formatBytes(maxImportSourceBytes)))
		}
		return data, nil
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, i18n.Wrap(err, locales.Msg0174(err.Error()))
	}
	if info.IsDir() {
		return nil, errors.New(locales.Msg0175(source))
	}
	if info.Size() > maxImportSourceBytes {
		return nil, errors.New(locales.Msg0176(formatBytes(maxImportSourceBytes)))
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, i18n.Wrap(err, locales.Msg0174(err.Error()))
	}
	return data, nil
}

func isHTTPURL(source string) bool {
	lower := strings.ToLower(source)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}
