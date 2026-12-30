package appui

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/cli"
	"github.com/liwook/WireReq/internal/export"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/logging"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
	"github.com/liwook/WireReq/locales"
)

const (
	sidebarCollections = 0
	sidebarHistory     = 1

	requestHeightDefault = 300
	sidebarWidthDefault  = 264
)

// Options configures the desktop app. DataDir is the directory where the
// workspace and its backup live; main passes MyGo's PathUserData.
type Options struct {
	DataDir string
	// Prepared is the workspace read by Prepare before the window opens. Nil
	// makes New open and read the workspace itself.
	Prepared *Prepared
	// Logger receives warning and error records. Nil uses a discard logger.
	Logger *slog.Logger
	// AppIcon is the PNG shown in the custom title bar. Nil uses a text mark.
	AppIcon []byte
	// Secrets is the credential store. Nil uses the operating system's
	// credential store through MyGo. Tests pass a memory store.
	Secrets secrets.Store
	// SaveFile saves response bytes to a file the user chooses. It receives
	// a suggested file name and returns the saved path, or "" when canceled.
	// Nil disables saving responses to files. It may block and is called off
	// the UI thread.
	SaveFile func(suggestedName string, data []byte) (string, error)
	// CheckUpdate checks for a newer version. Nil uses mygo.Updater.Check.
	// Tests inject a fake to avoid network access.
	CheckUpdate func(context.Context) (*mygo.Update, error)
	// InstallUpdate downloads and installs an update. Nil uses MyGo's Update.Install.
	InstallUpdate func(context.Context, *mygo.Update, func(downloaded, total int64)) error
	// Relaunch restarts the app after an update is installed. Nil uses MyGo's Relaunch.
	Relaunch func(args ...string)
	// WriteClipboard copies text for cURL exports. Nil uses MyGo's clipboard.
	WriteClipboard func(text string) error
	// OpenFile picks existing files or directories for reading. Nil uses
	// mygo.Dialog.Open. Tests inject a fake.
	OpenFile func(opts mygo.OpenDialogOptions) ([]string, error)
	// Executable is the path shown in the AI Agent page. Nil uses os.Executable().
	Executable string
}

// App holds the persisted workspace state and the UI-only state of the
// window.
type App struct {
	store                 *store.Store
	httpClient            *httpengine.Client
	wsClient              *wsengine.Client
	grpcClient            *grpcengine.Client
	secretStore           secrets.Store
	saveFile              func(suggestedName string, data []byte) (string, error)
	checkUpdate           func(context.Context) (*mygo.Update, error)
	installUpdate         func(context.Context, *mygo.Update, func(downloaded, total int64)) error
	relaunch              func(args ...string)
	windowControls        WindowControls
	windowMaximized       *ui.Signal[bool]
	lastRelaunchArgs      []string
	writeClipboard        func(text string) error
	openFile              func(opts mygo.OpenDialogOptions) ([]string, error)
	executable            string
	exportResult          *export.Result
	exportCollectionNames map[string]string
	exportRequestOptions  []exportRequestOption
	downloadCancel        context.CancelFunc
	downloadToken         uint64
	logger                *slog.Logger
	titleIcon             *ui.Bitmap

	mode          *ui.Signal[int]
	notice        *ui.Signal[string]
	sidebarTab    *ui.Signal[int]
	query         *ui.Signal[string]
	env           *ui.Signal[string]
	sidebarWidth  *ui.Signal[float32]
	requestHeight *ui.Signal[float32]

	collections  []*treeNode
	nodes        map[string]*treeNode
	requests     map[string]*request
	envs         *ui.Signal[[]*environment]
	history      *ui.Signal[[]*historyEntry]
	treeRev      *ui.Signal[int]
	treeSelected *ui.Signal[string]
	treeExpanded *ui.Set[string]

	renameTarget *ui.Signal[*treeNode]
	renameDraft  *ui.Signal[string]
	deleteOpen   *ui.Signal[bool]
	deleteTarget *ui.Signal[*treeNode]

	envManagerOpen  *ui.Signal[bool]
	envDeleteOpen   *ui.Signal[bool]
	envDeleteTarget *ui.Signal[*environment]

	importOpen           *ui.Signal[bool]
	importSource         *ui.Signal[string]
	importError          *ui.Signal[string]
	importBusy           *ui.Signal[bool]
	importDragOver       *ui.Signal[bool]
	importDone           *ui.Signal[bool]
	importSummary        *ui.Signal[string]
	importWarnings       *ui.Signal[string]
	exportOpen           *ui.Signal[bool]
	exportCollection     *ui.Signal[string]
	exportCollectionOpts *ui.Signal[[]string]
	exportScopeMode      *ui.Signal[string]
	exportSelectedIDs    *ui.Signal[[]string]
	exportPickerOpen     *ui.Signal[bool]
	exportFormat         *ui.Signal[string]
	exportBusy           *ui.Signal[bool]
	exportError          *ui.Signal[string]
	exportSummary        *ui.Signal[string]
	shortcutsOpen        *ui.Signal[bool]
	updateChecking       *ui.Signal[bool]
	updateNoticeOpen     *ui.Signal[bool]
	updateNoticeKey      *ui.Signal[string]
	updateStatusToken    uint64
	updateInfo           *ui.Signal[*mygo.Update]
	updateOpen           *ui.Signal[bool]
	downloadState        *ui.Signal[string]
	downloadProgress     *ui.Signal[float32]
	downloadDetail       *ui.Signal[string]
	downloadError        *ui.Signal[string]

	language        *ui.Signal[i18n.Language]
	theme           *ui.Signal[string]
	preferencesOpen *ui.Signal[bool]
	settingsOpen    *ui.Signal[bool]
	settingsPage    *ui.Signal[string]
	appliedLanguage i18n.Language
	appliedTheme    string

	accent            *ui.Signal[string]
	background        *ui.Signal[string]
	fontScale         *ui.Signal[float64]
	requestTimeoutMs  *ui.Signal[int64]
	timeoutDraft      *ui.Signal[string]
	followRedirects   *ui.Signal[bool]
	noCacheHeaders    *ui.Signal[bool]
	onWindowClose     *ui.Signal[string]
	density           *ui.Signal[string]
	appliedAppearance string

	httpTabs     *ui.Signal[[]*request]
	httpSelected *ui.Signal[int]
	wsTabs       *ui.Signal[[]*request]
	wsSelected   *ui.Signal[int]
	grpcTabs     *ui.Signal[[]*request]
	grpcSelected *ui.Signal[int]

	httpActive *ui.Memo[*request]
	wsActive   *ui.Memo[*request]
	grpcActive *ui.Memo[*request]

	grpcProtoOpen          *ui.Signal[bool]
	grpcProtoTab           *ui.Signal[int]
	grpcProtoFilesDraft    *ui.Signal[string]
	grpcProtoDirsDraft     *ui.Signal[string]
	grpcProtoURLDraft      *ui.Signal[string]
	grpcProtoSecurityDraft *ui.Signal[string]
	grpcProtoErr           *ui.Signal[string]
	grpcProtoTLSDraft      *ui.Signal[bool]
	grpcProtoSkipDraft     *ui.Signal[bool]
	grpcProtoCADraft       *ui.Signal[string]

	filteredTree    *ui.Memo[[]*treeNode]
	filteredHistory *ui.Memo[[]*historyEntry]

	saveTimer     func()
	saveWriting   bool
	saveQueued    bool
	saveGen       uint64
	writtenGen    uint64
	savedGen      uint64
	savedKey      string
	lastSaveError string
	saveWriteMu   sync.Mutex
}

// New opens the workspace under opts.DataDir. On first launch it creates a
// default collection and the dev environment; a damaged workspace is
// recovered from its backup by the store.
func New(opts Options) (*App, error) {
	var (
		st     *store.Store
		loaded store.LoadResult
		err    error
	)
	if opts.Prepared != nil && opts.Prepared.store != nil {
		st, loaded = opts.Prepared.store, opts.Prepared.loaded
	} else {
		if opts.DataDir == "" {
			return nil, errors.New("appui: the data directory is empty")
		}
		if st, err = store.Open(opts.DataDir); err != nil {
			return nil, err
		}
		if loaded, err = st.Load(); err != nil {
			return nil, err
		}
	}

	ws := loaded.Workspace
	needsSave := false
	if !loaded.Found {
		ws = defaultWorkspace()
		needsSave = true
	}
	if len(ws.Nodes) == 0 {
		ws.Nodes = []workspace.Node{{
			ID:   workspace.NewID("col"),
			Kind: workspace.NodeCollection,
			Name: "默认集合",
		}}
		needsSave = true
	}
	if len(ws.Environments) == 0 {
		id := workspace.NewID("env")
		ws.Environments = []workspace.Environment{{ID: id, Name: "dev"}}
		ws.ActiveEnvironment = id
		needsSave = true
	}
	activeEnv := ws.ActiveEnvironment
	if _, ok := findEnvironment(ws.Environments, activeEnv); !ok {
		activeEnv = ws.Environments[0].ID
		ws.ActiveEnvironment = activeEnv
		needsSave = true
	}
	if loaded.Recovered {
		needsSave = true
	}
	preferredLanguage := i18n.ParseLanguage(ws.Preferences.Language)
	preferredTheme := normalizeTheme(ws.Preferences.Theme)
	normalizedPrefs := normalizePreferences(ws.Preferences, preferredLanguage, preferredTheme)
	if normalizedPrefs != ws.Preferences {
		ws.Preferences = normalizedPrefs
		needsSave = true
	}
	i18n.SetLanguage(preferredLanguage)
	setFontScale(ws.Preferences.FontScale)
	setDensity(ws.Preferences.Density)
	if needsSave {
		if err := st.Save(ws); err != nil {
			return nil, err
		}
	}

	secretStore := opts.Secrets
	if secretStore == nil {
		secretStore = secrets.NewMyGo()
	}
	logger := opts.Logger
	if logger == nil {
		logger = logging.Discard()
	}
	checkUpdate := opts.CheckUpdate
	if checkUpdate == nil {
		checkUpdate = mygo.Updater.Check
	}
	installUpdate := opts.InstallUpdate
	if installUpdate == nil {
		installUpdate = func(ctx context.Context, update *mygo.Update, onProgress func(downloaded, total int64)) error {
			return update.Install(ctx, onProgress)
		}
	}
	writeClipboard := opts.WriteClipboard
	if writeClipboard == nil {
		writeClipboard = func(text string) error {
			mygo.Clipboard.WriteText(text)
			return nil
		}
	}
	executable := opts.Executable
	if executable == "" {
		executable = cli.ExecutablePath()
	}

	collections, requests, _ := buildRuntimeWorkspace(ws.Nodes)
	environments := buildRuntimeEnvironments(ws.Environments)
	history := buildRuntimeHistory(ws.History, requests)

	a := &App{
		store:                  st,
		httpClient:             httpengine.New(httpOptionsFromPreferences(ws.Preferences)),
		wsClient:               wsengine.New(wsengine.Options{}),
		grpcClient:             grpcengine.New(grpcengine.Options{Timeout: time.Duration(*ws.Preferences.RequestTimeoutMs) * time.Millisecond}),
		secretStore:            secretStore,
		saveFile:               opts.SaveFile,
		checkUpdate:            checkUpdate,
		installUpdate:          installUpdate,
		relaunch:               opts.Relaunch,
		writeClipboard:         writeClipboard,
		openFile:               opts.OpenFile,
		executable:             executable,
		exportCollectionNames:  make(map[string]string),
		logger:                 logger,
		mode:                   ui.NewSignal(modeHTTP),
		windowMaximized:        ui.NewSignal(false),
		notice:                 ui.NewSignal(""),
		sidebarTab:             ui.NewSignal(sidebarCollections),
		query:                  ui.NewSignal(""),
		env:                    ui.NewSignal(activeEnv),
		sidebarWidth:           ui.NewSignal(ws.Preferences.PanelWidths.Sidebar),
		requestHeight:          ui.NewSignal(ws.Preferences.PanelWidths.RequestHeight),
		collections:            collections,
		nodes:                  map[string]*treeNode{},
		requests:               requests,
		envs:                   ui.NewSignalFunc(environments, nil),
		history:                ui.NewSignalFunc(history, nil),
		treeRev:                ui.NewSignal(0),
		treeExpanded:           ui.NewSet[string](),
		renameTarget:           ui.NewSignal[*treeNode](nil),
		renameDraft:            ui.NewSignal(""),
		deleteOpen:             ui.NewSignal(false),
		deleteTarget:           ui.NewSignal[*treeNode](nil),
		envManagerOpen:         ui.NewSignal(false),
		envDeleteOpen:          ui.NewSignal(false),
		envDeleteTarget:        ui.NewSignal[*environment](nil),
		importOpen:             ui.NewSignal(false),
		importSource:           ui.NewSignal(""),
		importError:            ui.NewSignal(""),
		importBusy:             ui.NewSignal(false),
		importDragOver:         ui.NewSignal(false),
		importDone:             ui.NewSignal(false),
		importSummary:          ui.NewSignal(""),
		importWarnings:         ui.NewSignal(""),
		exportOpen:             ui.NewSignal(false),
		exportCollection:       ui.NewSignal(""),
		exportCollectionOpts:   ui.NewSignalFunc([]string{""}, nil),
		exportScopeMode:        ui.NewSignal("all"),
		exportSelectedIDs:      ui.NewSignalFunc([]string{}, nil),
		exportPickerOpen:       ui.NewSignal(false),
		exportFormat:           ui.NewSignal("Postman v2.1"),
		exportBusy:             ui.NewSignal(false),
		exportError:            ui.NewSignal(""),
		exportSummary:          ui.NewSignal(""),
		shortcutsOpen:          ui.NewSignal(false),
		updateChecking:         ui.NewSignal(false),
		updateNoticeOpen:       ui.NewSignal(false),
		updateNoticeKey:        ui.NewSignal(""),
		updateInfo:             ui.NewSignal[*mygo.Update](nil),
		updateOpen:             ui.NewSignal(false),
		downloadState:          ui.NewSignal("idle"),
		downloadProgress:       ui.NewSignal[float32](0),
		downloadDetail:         ui.NewSignal(""),
		downloadError:          ui.NewSignal(""),
		language:               ui.NewSignal(preferredLanguage),
		theme:                  ui.NewSignal(preferredTheme),
		preferencesOpen:        ui.NewSignal(false),
		settingsOpen:           ui.NewSignal(false),
		settingsPage:           ui.NewSignal(settingsPageAppearance),
		appliedLanguage:        preferredLanguage,
		appliedTheme:           preferredTheme,
		accent:                 ui.NewSignal(normalizeAccent(ws.Preferences.Accent)),
		background:             ui.NewSignal(normalizeBackground(ws.Preferences.Background)),
		fontScale:              ui.NewSignal(clampFontScale(ws.Preferences.FontScale)),
		requestTimeoutMs:       ui.NewSignal(*ws.Preferences.RequestTimeoutMs),
		timeoutDraft:           ui.NewSignal(strconv.FormatInt(*ws.Preferences.RequestTimeoutMs, 10)),
		followRedirects:        ui.NewSignal(*ws.Preferences.FollowRedirects),
		noCacheHeaders:         ui.NewSignal(ws.Preferences.NoCacheHeaders),
		onWindowClose:          ui.NewSignal(normalizeOnWindowClose(ws.Preferences.OnWindowClose)),
		density:                ui.NewSignal(normalizeDensity(ws.Preferences.Density)),
		grpcProtoOpen:          ui.NewSignal(false),
		grpcProtoTab:           ui.NewSignal(0),
		grpcProtoFilesDraft:    ui.NewSignal(""),
		grpcProtoDirsDraft:     ui.NewSignal(""),
		grpcProtoURLDraft:      ui.NewSignal(""),
		grpcProtoSecurityDraft: ui.NewSignal(grpcPlain),
		grpcProtoErr:           ui.NewSignal(""),
		grpcProtoTLSDraft:      ui.NewSignal(false),
		grpcProtoSkipDraft:     ui.NewSignal(false),
		grpcProtoCADraft:       ui.NewSignal(""),
	}
	if len(opts.AppIcon) > 0 {
		if icon, err := ui.DecodeBitmapScaled(opts.AppIcon, 64); err == nil {
			a.titleIcon = icon
		}
	}
	a.indexTree()

	a.treeSelected = ui.NewSignal("")
	httpTabs, httpSelected := restoreSessionTabs(loaded.Workspace.Session.HTTPTabs, loaded.Workspace.Session.HTTPSelected, requests)
	wsTabs, wsSelected := restoreSessionTabs(loaded.Workspace.Session.WSTabs, loaded.Workspace.Session.WSSelected, requests)
	grpcTabs, grpcSelected := restoreSessionTabs(loaded.Workspace.Session.GRPCTabs, loaded.Workspace.Session.GRPCSelected, requests)
	a.httpTabs = ui.NewSignalFunc(httpTabs, nil)
	a.httpSelected = ui.NewSignal(httpSelected)
	a.wsTabs = ui.NewSignalFunc(wsTabs, nil)
	a.wsSelected = ui.NewSignal(wsSelected)
	a.grpcTabs = ui.NewSignalFunc(grpcTabs, nil)
	a.grpcSelected = ui.NewSignal(grpcSelected)

	switch loaded.Workspace.Session.Mode {
	case "ws":
		a.mode = ui.NewSignal(modeWS)
	case "grpc":
		a.mode = ui.NewSignal(modeGRPC)
	}

	a.httpActive = activeTab(a.httpTabs, a.httpSelected)
	a.wsActive = activeTab(a.wsTabs, a.wsSelected)
	a.grpcActive = activeTab(a.grpcTabs, a.grpcSelected)

	var active *request
	switch a.mode.Peek() {
	case modeWS:
		active = a.wsActive.Peek()
	case modeGRPC:
		active = a.grpcActive.Peek()
	default:
		active = a.httpActive.Peek()
	}
	if active != nil {
		if node := a.nodes[active.id]; node != nil {
			a.expandTo(node)
		}
	} else if len(a.collections) > 0 {
		a.treeExpanded.Add(a.collections[0].id)
	}

	a.filteredTree = ui.NewMemoFunc(func() []*treeNode {
		_ = a.treeRev.Get()
		return filterTree(a.collections, a.query.Get())
	}, nil)
	a.filteredHistory = ui.NewMemoFunc(func() []*historyEntry {
		return filterHistory(a.history.Get(), a.query.Get())
	}, nil)

	a.loadAuthSecrets()
	a.loadEnvSecrets()
	a.savedKey = a.snapshotKey()
	return a, nil
}

func defaultWorkspace() workspace.Workspace {
	envID := workspace.NewID("env")
	return workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID:   workspace.NewID("col"),
			Kind: workspace.NodeCollection,
			Name: "默认集合",
		}},
		Environments: []workspace.Environment{{
			ID:   envID,
			Name: "dev",
		}},
		ActiveEnvironment: envID,
	}
}

func findEnvironment(environments []workspace.Environment, id string) (workspace.Environment, bool) {
	for _, env := range environments {
		if env.ID == id {
			return env, true
		}
	}
	return workspace.Environment{}, false
}

func buildRuntimeEnvironments(values []workspace.Environment) []*environment {
	out := make([]*environment, 0, len(values))
	for _, value := range values {
		out = append(out, environmentFromModel(value))
	}
	return out
}

func buildRuntimeWorkspace(nodes []workspace.Node) ([]*treeNode, map[string]*request, []string) {
	requests := make(map[string]*request)
	expanded := make([]string, 0)
	return buildRuntimeNodes(nodes, requests, &expanded), requests, expanded
}

func buildRuntimeNodes(nodes []workspace.Node, requests map[string]*request, expanded *[]string) []*treeNode {
	out := make([]*treeNode, 0, len(nodes))
	for _, value := range nodes {
		switch value.Kind {
		case workspace.NodeRequest:
			if value.Request == nil {
				continue
			}
			req := requestFromModel(*value.Request)
			requests[req.id] = req
			out = append(out, requestNode(req))
		case workspace.NodeFolder, workspace.NodeCollection:
			kind := nodeFolder
			if value.Kind == workspace.NodeCollection {
				kind = nodeCollection
			}
			node := containerNode(kind, value.ID, value.Name)
			*expanded = append(*expanded, value.ID)
			for _, child := range buildRuntimeNodes(value.Children, requests, expanded) {
				appendChild(node, child)
			}
			out = append(out, node)
		}
	}
	return out
}

func (a *App) indexTree() {
	clear(a.nodes)
	var walk func(*treeNode)
	walk = func(n *treeNode) {
		a.nodes[n.id] = n
		for _, child := range n.children {
			child.parent = n
			walk(child)
		}
	}
	for _, root := range a.collections {
		root.parent = nil
		walk(root)
	}
}

func (a *App) environmentIDs() []string {
	environments := a.envs.Get()
	ids := make([]string, 0, len(environments))
	for _, env := range environments {
		ids = append(ids, env.id)
	}
	return ids
}

func (a *App) environmentName(id string) string {
	for _, env := range a.envs.Get() {
		if env.id == id {
			return env.name.Get()
		}
	}
	return id
}

func (a *App) environmentByID(id string) *environment {
	for _, env := range a.envs.Get() {
		if env.id == id {
			return env
		}
	}
	return nil
}

func (a *App) activeEnvironment() *environment {
	return a.environmentByID(a.env.Get())
}

func restoreSessionTabs(saved []workspace.SessionTab, selected int, requests map[string]*request) ([]*request, int) {
	tabs := make([]*request, 0, len(saved))
	for _, tab := range saved {
		req := requests[tab.RequestID]
		if req == nil {
			continue
		}
		section := tab.Section
		if section < 0 || section > 3 {
			section = 0
		}
		req.section.Set(section)
		tabs = append(tabs, req)
	}
	return tabs, clampSessionIndex(selected, len(tabs))
}

func clampSessionIndex(index, length int) int {
	if length == 0 {
		return 0
	}
	if index < 0 {
		return 0
	}
	if index >= length {
		return length - 1
	}
	return index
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
	a.installThemeWatcher()
	a.installWatchers()
	a.installAutosave()
	a.installSecretNotice()
	a.installUpdateCheck()
	ui.OnCleanup(func() {
		a.flushPendingAuthSecrets()
		a.flushPendingEnvSecrets()
		a.closeAllWebSockets()
		a.cancelAllGRPC()
	})

	ui.Column().Style(rootStyle).Children(func() {
		a.installShortcuts()
		a.titleBar()
		ui.Box().Style(s.Dynamic(func() s.Attr {
			p := a.shellPadding()
			return s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(p))
		})).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				r := a.shellRadius()
				attr := s.Of(innerPanelStyle, s.Radius(r))
				if r > 0 {
					return s.Of(attr, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				}
				return attr
			})).Children(func() {
				ui.Split(a.sidebarWidth, a.sidebar, a.workbench).
					Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 380}).
					Reset(sidebarWidthDefault).
					Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
	a.renameDialog()
	a.deleteDialog()
	a.environmentDialog()
	a.environmentDeleteDialog()
	a.importDialog()
	a.exportDialog()
	a.exportPickerDialog()
	a.preferencesDialog()
	a.settingsDialog()
	a.shortcutsDialog()
	a.grpcProtoDialog()
	a.updateNoticeDialog()
	a.updateDialog()
}

func (a *App) installWatchers() {
	// A tab becoming active moves the tree selection to its request.
	ui.Watch(func() string {
		var active *request
		switch a.mode.Get() {
		case modeHTTP:
			active = a.httpActive.Get()
		case modeWS:
			active = a.wsActive.Get()
		case modeGRPC:
			active = a.grpcActive.Get()
		}
		if active != nil && a.inTree(active.id) {
			return active.id
		}
		return ""
	}, func(id, _ string) {
		if a.treeSelected.Peek() != id {
			if node := a.nodes[id]; node != nil {
				a.expandTo(node)
			}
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
	switch mode {
	case modeWS:
		return a.wsTabs, a.wsSelected
	case modeGRPC:
		return a.grpcTabs, a.grpcSelected
	default:
		return a.httpTabs, a.httpSelected
	}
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
	if node := a.nodes[req.id]; node != nil {
		a.expandTo(node)
		if a.treeSelected.Peek() != req.id {
			a.treeSelected.Set(req.id)
		}
	}
}

// newRequest creates a persisted request under the selected container (or in
// the first collection when nothing suitable is selected) and opens it.
func (a *App) newRequest(mode int) {
	a.newRequestIn(a.requestTarget(), mode)
}

func (a *App) closeTab(mode, index int) {
	tabs, _ := a.tabsForMode(mode)
	list := tabs.Peek()
	if index < 0 || index >= len(list) {
		return
	}
	req := list[index]
	tabs.Set(slices.Delete(slices.Clone(list), index, index+1))
	if req != nil && req.ephemeral {
		a.releaseEphemeral(req)
	}
}

// releaseEphemeral cancels in-flight work and removes credentials a history
// tab may have written under its temporary ID.
func (a *App) releaseEphemeral(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	if req.cancel != nil {
		req.cancel()
		req.cancel = nil
	}
	if req.wsConn != nil || req.wsState.Peek() != wsDisconnected {
		a.disconnectWebSocket(req)
	}
	if req.wsCancel != nil {
		req.wsCancel()
		req.wsCancel = nil
	}
	if req.grpcCancel != nil {
		req.grpcCancel()
		req.grpcCancel = nil
	}
	for _, field := range []string{secrets.AuthTokenField, secrets.AuthPasswordField, secrets.AuthAPIKeyField} {
		_ = a.secretStore.Delete(secrets.AuthKey(req.id, field))
	}
}

func (a *App) activeKey() string {
	switch a.mode.Get() {
	case modeWS:
		if req := a.wsActive.Get(); req != nil {
			return "ws:" + req.id
		}
		return "ws:"
	case modeGRPC:
		if req := a.grpcActive.Get(); req != nil {
			return "grpc:" + req.id
		}
		return "grpc:"
	default:
		if req := a.httpActive.Get(); req != nil {
			return "http:" + req.id
		}
		return "http:"
	}
}

func (a *App) workbench() {
	ui.Column().Style(workbenchStyle).Children(func() {
		a.topBar()
		ui.Box().Style(workbenchContentStyle).Children(func() {
			ui.DynamicOn(a.activeKey, func(_ string) {
				switch a.mode.Peek() {
				case modeWS:
					if req := a.wsActive.Peek(); req != nil {
						a.wsWorkspace(req)
					} else {
						emptyState("⇆", locales.Msg0005, locales.Msg0006)
					}
				case modeGRPC:
					if req := a.grpcActive.Peek(); req != nil {
						a.grpcWorkspace(req)
					} else {
						emptyState("⚡", locales.Msg0521(), locales.Msg0004)
					}
				default:
					if req := a.httpActive.Peek(); req != nil {
						a.httpWorkspace(req)
					} else {
						emptyState("⇄", locales.Msg0003, locales.Msg0004)
					}
				}
			})
		})
	})
}
