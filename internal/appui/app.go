package appui

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	sidebarCollections = 0
	sidebarHistory     = 1

	requestHeightDefault = 356
	variantWidthDefault  = 336
	sidebarWidthDefault  = 264
)

var environmentOptions = []string{"dev", "staging", "prod"}

// App holds the demo workspace and the UI-only state for the M1 preview.
type App struct {
	mode          *ui.Signal[int]
	sidebarTab    *ui.Signal[int]
	query         *ui.Signal[string]
	env           *ui.Signal[string]
	sidebarWidth  *ui.Signal[float32]
	requestHeight *ui.Signal[float32]
	variantWidth  *ui.Signal[float32]

	collections  []*treeNode
	requests     map[string]*request
	history      []*historyEntry
	treeSelected *ui.Signal[string]
	treeExpanded *ui.Set[string]

	httpTabs     *ui.Signal[[]*request]
	httpSelected *ui.Signal[int]
	wsTabs       *ui.Signal[[]*request]
	wsSelected   *ui.Signal[int]

	httpActive *ui.Memo[*request]
	wsActive   *ui.Memo[*request]

	filteredTree    *ui.Memo[[]*treeNode]
	filteredHistory *ui.Memo[[]*historyEntry]

	nextScratch int
}

// New builds the M1 preview using in-memory sample data. No request is sent
// and nothing is persisted in this milestone.
func New() *App {
	collections, requests, history, initialHTTP, initialWS, expanded := newDemoWorkspace()

	a := &App{
		mode:          ui.NewSignal(modeHTTP),
		sidebarTab:    ui.NewSignal(sidebarCollections),
		query:         ui.NewSignal(""),
		env:           ui.NewSignal("dev"),
		sidebarWidth:  ui.NewSignal[float32](sidebarWidthDefault),
		requestHeight: ui.NewSignal[float32](requestHeightDefault),
		variantWidth:  ui.NewSignal[float32](variantWidthDefault),
		collections:   collections,
		requests:      requests,
		history:       history,
		treeExpanded:  ui.NewSet(expanded...),
	}

	a.treeSelected = ui.NewSignal(initialHTTP[0].id)
	a.httpTabs = ui.NewSignalFunc(initialHTTP, nil)
	a.httpSelected = ui.NewSignal(0)
	a.wsTabs = ui.NewSignalFunc(initialWS, nil)
	a.wsSelected = ui.NewSignal(0)

	a.httpActive = activeTab(a.httpTabs, a.httpSelected)
	a.wsActive = activeTab(a.wsTabs, a.wsSelected)

	a.filteredTree = ui.NewMemoFunc(func() []*treeNode {
		return filterTree(a.collections, a.query.Get())
	}, nil)
	a.filteredHistory = ui.NewMemoFunc(func() []*historyEntry {
		return filterHistory(a.history, a.query.Get())
	}, nil)

	return a
}

func activeTab(tabs *ui.Signal[[]*request], selected *ui.Signal[int]) *ui.Memo[*request] {
	return ui.NewMemo(func() *request {
		list := tabs.Get()
		index := selected.Get()
		if index < 0 || index >= len(list) {
			return nil
		}
		return list[index]
	})
}

// View returns the content of the window. It is called once for the window.
func (a *App) View() {
	a.installWatchers()

	ui.Column().Style(rootStyle).Children(func() {
		ui.Split(a.sidebarWidth, a.sidebar, a.workbench).
			Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 380}).
			Reset(sidebarWidthDefault).
			Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (a *App) installWatchers() {
	// A tab becoming active moves the tree selection to its request.
	ui.Watch(func() string {
		if a.mode.Get() == modeHTTP {
			if req := a.httpActive.Get(); req != nil && a.inTree(req.id) {
				return req.id
			}
			return ""
		}
		if req := a.wsActive.Get(); req != nil && a.inTree(req.id) {
			return req.id
		}
		return ""
	}, func(id, _ string) {
		if a.treeSelected.Peek() != id {
			a.treeSelected.Set(id)
		}
	})

	// Choosing a request in the tree opens or activates its tab.
	ui.Watch(a.treeSelected.Get, func(id, _ string) {
		if req := a.requests[id]; req != nil {
			a.openRequest(req)
		}
	})
}

func (a *App) inTree(id string) bool {
	_, ok := a.requests[id]
	return ok
}

func (a *App) tabsForMode(mode int) (*ui.Signal[[]*request], *ui.Signal[int]) {
	if mode == modeHTTP {
		return a.httpTabs, a.httpSelected
	}
	return a.wsTabs, a.wsSelected
}

func (a *App) openRequest(req *request) {
	tabs, selected := a.tabsForMode(req.kind)
	index := -1
	list := tabs.Peek()
	for i, tab := range list {
		if tab.id == req.id {
			index = i
			break
		}
	}
	if index < 0 {
		list = append(slices.Clone(list), req)
		tabs.Set(list)
		index = len(list) - 1
	}
	if selected.Peek() != index {
		selected.Set(index)
	}
	if a.mode.Peek() != req.kind {
		a.mode.Set(req.kind)
	}
	if a.inTree(req.id) && a.treeSelected.Peek() != req.id {
		a.treeSelected.Set(req.id)
	}
}

// newScratch opens a new unsaved request tab in the given mode. Scratch tabs
// are not part of the collection tree and are not persisted.
func (a *App) newScratch(mode int) {
	a.nextScratch++
	id := fmt.Sprintf("scratch-%d", a.nextScratch)
	var req *request
	if mode == modeHTTP {
		req = newScratchHTTP(id)
	} else {
		req = newScratchWS(id)
	}

	tabs, selected := a.tabsForMode(mode)
	list := append(slices.Clone(tabs.Peek()), req)
	tabs.Set(list)
	selected.Set(len(list) - 1)
	if a.mode.Peek() != mode {
		a.mode.Set(mode)
	}
	if a.treeSelected.Peek() != "" {
		a.treeSelected.Set("")
	}
}

func (a *App) closeTab(mode, index int) {
	tabs, _ := a.tabsForMode(mode)
	list := tabs.Peek()
	if index < 0 || index >= len(list) {
		return
	}
	tabs.Set(slices.Delete(slices.Clone(list), index, index+1))
}

func (a *App) activeKey() string {
	if a.mode.Get() == modeHTTP {
		if req := a.httpActive.Get(); req != nil {
			return "http:" + req.id
		}
		return "http:"
	}
	if req := a.wsActive.Get(); req != nil {
		return "ws:" + req.id
	}
	return "ws:"
}

func (a *App) workbench() {
	ui.Column().Style(workbenchStyle).Children(func() {
		a.topBar()
		ui.Box().Style(workbenchContentStyle).Children(func() {
			ui.DynamicOn(a.activeKey, func(_ string) {
				mode := a.mode.Peek()
				if mode == modeHTTP {
					if req := a.httpActive.Peek(); req != nil {
						a.httpWorkspace(req)
					} else {
						emptyState("⇄", "还没有打开的请求", "从左侧选择一个请求，或点击顶部的 + 新建请求。")
					}
					return
				}
				if req := a.wsActive.Peek(); req != nil {
					a.wsWorkspace(req)
				} else {
					emptyState("⇆", "还没有打开的 WebSocket 连接", "从左侧选择 WebSocket 连接，或点击顶部的 + 新建连接。")
				}
			})
		})
	})
}
