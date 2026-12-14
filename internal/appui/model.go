package appui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	modeHTTP = 0
	modeWS   = 1

	bodyJSON = "JSON"
	bodyText = "文本"
	bodyNone = "无"

	authNone   = "无鉴权"
	authBearer = "Bearer Token"
)

type kvSeed struct {
	key     string
	value   string
	enabled bool
}

func seed(key, value string) kvSeed {
	return kvSeed{key: key, value: value, enabled: true}
}

type kvRow struct {
	id      string
	enabled *ui.Signal[bool]
	key     *ui.Signal[string]
	value   *ui.Signal[string]
}

type kvList struct {
	prefix string
	rows   *ui.Signal[[]*kvRow]
	next   int
}

func newKVList(prefix string, seeds []kvSeed) *kvList {
	l := &kvList{prefix: prefix}
	rows := make([]*kvRow, 0, len(seeds))
	for _, seed := range seeds {
		l.next++
		rows = append(rows, &kvRow{
			id:      prefix + "-" + strconv.Itoa(l.next),
			enabled: ui.NewSignal(seed.enabled),
			key:     ui.NewSignal(seed.key),
			value:   ui.NewSignal(seed.value),
		})
	}
	l.rows = ui.NewSignalFunc(rows, nil)
	return l
}

func (l *kvList) add() {
	l.next++
	row := &kvRow{
		id:      l.prefix + "-" + strconv.Itoa(l.next),
		enabled: ui.NewSignal(true),
		key:     ui.NewSignal(""),
		value:   ui.NewSignal(""),
	}
	l.rows.Update(func(rows []*kvRow) []*kvRow {
		return append(rows, row)
	})
}

func (l *kvList) remove(id string) {
	l.rows.Update(func(rows []*kvRow) []*kvRow {
		out := make([]*kvRow, 0, len(rows))
		for _, row := range rows {
			if row.id != id {
				out = append(out, row)
			}
		}
		return out
	})
}

type responseVariant struct {
	id          string
	name        string
	status      int
	duration    int
	size        int
	contentType string
	headers     []kvSeed
	body        string
	ed          *editor.State
}

type variantSeed struct {
	id          string
	name        string
	status      int
	duration    int
	contentType string
	headers     []kvSeed
	body        string
}

func newResponseVariant(seed variantSeed) *responseVariant {
	buf := editor.NewBuffer(seed.body)
	if lang := languageForContentType(seed.contentType); lang != nil {
		buf.SetLanguage(lang)
	}
	ed := &editor.State{
		Buffer:       buf,
		ReadOnly:     true,
		SoftWrap:     true,
		Label:        "响应正文",
		NoActiveLine: true,
	}
	return &responseVariant{
		id:          seed.id,
		name:        seed.name,
		status:      seed.status,
		duration:    seed.duration,
		size:        len(seed.body),
		contentType: seed.contentType,
		headers:     seed.headers,
		body:        seed.body,
		ed:          ed,
	}
}

func languageForContentType(contentType string) *editor.Language {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "json"):
		return editor.LanguageNamed("JSON")
	case strings.Contains(ct, "xml"):
		return editor.LanguageNamed("XML")
	case strings.Contains(ct, "html"):
		return editor.LanguageNamed("HTML")
	}
	return nil
}

type request struct {
	id   string
	kind int
	name string

	method  *ui.Signal[string]
	url     *ui.Signal[string]
	params  *kvList
	headers *kvList

	section   *ui.Signal[int]
	bodyMode  *ui.Signal[string]
	body      *editor.State
	authType  *ui.Signal[string]
	authValue *ui.Signal[string]

	variants    []*responseVariant
	selected    *ui.Signal[*responseVariant]
	responseTab *ui.Signal[int]

	wsSection   *ui.Signal[int]
	subprotocol *ui.Signal[string]
	messages    []*wsMessage
	compose     *ui.Signal[string]
	composeType *ui.Signal[string]
}

func newHTTPRequest(id, name, method, url string, section int, params, headers []kvSeed, bodyMode, bodyText, authType, authValue string, variants []variantSeed) *request {
	bodyBuf := editor.NewBuffer(bodyText)
	if bodyMode == bodyJSON {
		bodyBuf.SetLanguage(editor.LanguageNamed("JSON"))
	}
	req := &request{
		id:          id,
		kind:        modeHTTP,
		name:        name,
		method:      ui.NewSignal(method),
		url:         ui.NewSignal(url),
		params:      newKVList(id+"-param", params),
		headers:     newKVList(id+"-header", headers),
		section:     ui.NewSignal(section),
		bodyMode:    ui.NewSignal(bodyMode),
		body:        &editor.State{Buffer: bodyBuf, SoftWrap: true, Label: "请求正文"},
		authType:    ui.NewSignal(authType),
		authValue:   ui.NewSignal(authValue),
		responseTab: ui.NewSignal(0),
	}
	for _, seed := range variants {
		req.variants = append(req.variants, newResponseVariant(seed))
	}
	req.selected = ui.NewSignal[*responseVariant](nil)
	if len(req.variants) > 0 {
		req.selected.Set(req.variants[0])
	}
	return req
}

func newWSRequest(id, name, url string, headers []kvSeed, subprotocol string, messages []*wsMessage) *request {
	req := &request{
		id:          id,
		kind:        modeWS,
		name:        name,
		method:      ui.NewSignal("WS"),
		url:         ui.NewSignal(url),
		params:      newKVList(id+"-param", nil),
		headers:     newKVList(id+"-ws-header", headers),
		section:     ui.NewSignal(0),
		bodyMode:    ui.NewSignal(bodyNone),
		body:        &editor.State{Buffer: editor.NewBuffer(""), Label: "请求正文"},
		authType:    ui.NewSignal(authNone),
		authValue:   ui.NewSignal(""),
		responseTab: ui.NewSignal(0),
		wsSection:   ui.NewSignal(0),
		subprotocol: ui.NewSignal(subprotocol),
		messages:    messages,
		compose:     ui.NewSignal(""),
		composeType: ui.NewSignal("文本"),
	}
	req.selected = ui.NewSignal[*responseVariant](nil)
	return req
}

func newScratchHTTP(id string) *request {
	return newHTTPRequest(id, "未命名请求", "GET", "", 0,
		[]kvSeed{{enabled: true}}, []kvSeed{{enabled: true}}, bodyNone, "", authNone, "", nil)
}

func newScratchWS(id string) *request {
	return newWSRequest(id, "未命名 WebSocket", "", []kvSeed{{enabled: true}}, "", nil)
}

type wsDirection int

const (
	wsSent wsDirection = iota
	wsReceived
)

type wsMessage struct {
	id        string
	direction wsDirection
	kind      string
	at        string
	content   string
}

type historyEntry struct {
	id     string
	req    *request
	method string
	name   string
	url    string
	status int
	at     string
}

type treeNode struct {
	id       string
	name     string
	request  *request
	children []*treeNode
}

func requestNode(req *request) *treeNode {
	return &treeNode{id: req.id, name: req.name, request: req}
}

func matchesRequest(req *request, query string) bool {
	if req == nil {
		return false
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(req.name), q) ||
		strings.Contains(strings.ToLower(req.method.Get()), q) ||
		strings.Contains(strings.ToLower(req.url.Get()), q)
}

func filterTree(nodes []*treeNode, query string) []*treeNode {
	if strings.TrimSpace(query) == "" {
		return nodes
	}
	out := make([]*treeNode, 0, len(nodes))
	for _, n := range nodes {
		if n.request != nil {
			if matchesRequest(n.request, query) {
				out = append(out, n)
			}
			continue
		}
		kids := filterTree(n.children, query)
		if len(kids) == 0 {
			continue
		}
		clone := *n
		clone.children = kids
		out = append(out, &clone)
	}
	return out
}

func filterHistory(entries []*historyEntry, query string) []*historyEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return entries
	}
	out := make([]*historyEntry, 0, len(entries))
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.name), q) ||
			strings.Contains(strings.ToLower(entry.method), q) ||
			strings.Contains(strings.ToLower(entry.url), q) {
			out = append(out, entry)
		}
	}
	return out
}

func countRequests(n *treeNode) int {
	if n.request != nil {
		return 1
	}
	total := 0
	for _, child := range n.children {
		total += countRequests(child)
	}
	return total
}
