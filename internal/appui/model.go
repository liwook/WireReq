package appui

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/liwook/WireReq/locales"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
)

const (
	modeHTTP = 0
	modeWS   = 1
	modeGRPC = 2

	protoReflection = "reflection"
	protoFiles      = "files"

	wsDisconnected = "disconnected"
	wsConnecting   = "connecting"
	wsConnected    = "connected"

	bodyJSON      = "JSON"
	bodyText      = "文本"
	bodyForm      = "表单"
	bodyMultipart = "Multipart"
	bodyBinary    = "二进制"
	bodyGraphQL   = "GraphQL"
	bodyNone      = "无"

	multipartText = "text"
	multipartFile = "file"

	composeText   = "文本"
	composeJSON   = "JSON"
	composeBinary = "二进制"

	authNone     = "无鉴权"
	authBearer   = "Bearer Token"
	authBasic    = "Basic Auth"
	authAPIKey   = "API Key"
	apiKeyHeader = "header"
	apiKeyQuery  = "query"
)

type nodeKind uint8

const (
	nodeCollection nodeKind = iota + 1
	nodeFolder
	nodeRequest
)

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

func newKVList(prefix string, values []workspace.KV) *kvList {
	l := &kvList{prefix: prefix}
	rows := make([]*kvRow, 0, len(values))
	for _, value := range values {
		l.next++
		rows = append(rows, &kvRow{
			id:      prefix + "-" + strconv.Itoa(l.next),
			enabled: ui.NewSignal(value.Enabled),
			key:     ui.NewSignal(value.Key),
			value:   ui.NewSignal(value.Value),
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

func (l *kvList) toWorkspace() []workspace.KV {
	rows := l.rows.Get()
	out := make([]workspace.KV, 0, len(rows))
	for _, row := range rows {
		out = append(out, workspace.KV{
			Enabled: row.enabled.Get(),
			Key:     row.key.Get(),
			Value:   row.value.Get(),
		})
	}
	return out
}

type multipartPart struct {
	id          string
	enabled     *ui.Signal[bool]
	name        *ui.Signal[string]
	kind        *ui.Signal[string]
	value       *ui.Signal[string]
	filePath    *ui.Signal[string]
	contentType *ui.Signal[string]
}

type multipartList struct {
	prefix string
	parts  *ui.Signal[[]*multipartPart]
	next   int
}

func newMultipartList(prefix string, values []workspace.MultipartPart) *multipartList {
	l := &multipartList{prefix: prefix}
	parts := make([]*multipartPart, 0, len(values))
	for _, value := range values {
		l.next++
		parts = append(parts, &multipartPart{
			id:          prefix + "-" + strconv.Itoa(l.next),
			enabled:     ui.NewSignal(value.Enabled),
			name:        ui.NewSignal(value.Name),
			kind:        ui.NewSignal(normalizeMultipartKind(value.Kind)),
			value:       ui.NewSignal(value.Value),
			filePath:    ui.NewSignal(value.FilePath),
			contentType: ui.NewSignal(value.ContentType),
		})
	}
	l.parts = ui.NewSignalFunc(parts, nil)
	return l
}

func (l *multipartList) add(kind string) {
	l.next++
	part := &multipartPart{
		id:          l.prefix + "-" + strconv.Itoa(l.next),
		enabled:     ui.NewSignal(true),
		name:        ui.NewSignal(""),
		kind:        ui.NewSignal(normalizeMultipartKind(kind)),
		value:       ui.NewSignal(""),
		filePath:    ui.NewSignal(""),
		contentType: ui.NewSignal(""),
	}
	l.parts.Update(func(parts []*multipartPart) []*multipartPart {
		return append(parts, part)
	})
}

func (l *multipartList) remove(id string) {
	l.parts.Update(func(parts []*multipartPart) []*multipartPart {
		out := make([]*multipartPart, 0, len(parts))
		for _, part := range parts {
			if part.id != id {
				out = append(out, part)
			}
		}
		return out
	})
}

func (l *multipartList) toWorkspace() []workspace.MultipartPart {
	parts := l.parts.Get()
	out := make([]workspace.MultipartPart, 0, len(parts))
	for _, part := range parts {
		out = append(out, workspace.MultipartPart{
			Enabled:     part.enabled.Get(),
			Name:        part.name.Get(),
			Kind:        part.kind.Get(),
			Value:       part.value.Get(),
			FilePath:    part.filePath.Get(),
			ContentType: part.contentType.Get(),
		})
	}
	return out
}

func normalizeMultipartKind(kind string) string {
	if kind == multipartFile {
		return multipartFile
	}
	return multipartText
}

func multipartKindName(kind string) string {
	if kind == multipartFile {
		return locales.Msg0210()
	}
	return locales.Msg0205()
}

func localizedBodyMode(value string) string {
	switch value {
	case bodyNone:
		return locales.Msg0208()
	case bodyText:
		return locales.Msg0205()
	case bodyForm:
		return locales.Msg0206()
	case bodyBinary:
		return locales.Msg0207()
	default:
		return value
	}
}

func localizedAuthType(value string) string {
	if value == authNone {
		return locales.Msg0209()
	}
	return value
}

func localizedComposeType(value string) string {
	switch value {
	case composeText:
		return locales.Msg0205()
	case composeBinary:
		return locales.Msg0207()
	default:
		return value
	}
}

const asyncFormatThresholdBytes = 500 << 10 // 500 KB

type responseVariant struct {
	id              string
	name            string
	status          int
	statusText      string
	duration        int
	size            int
	contentType     string
	headers         []workspace.KV
	body            string
	finalURL        string
	redirects       []string
	binary          bool
	truncated       bool
	savedAt         time.Time
	live            bool
	ed              *editor.State
	canFormatJSON   bool
	jsonFormatted   *ui.Signal[bool]
	formatKind      *ui.Signal[string]
	formatBusy      *ui.Signal[bool]
	formattedEd     *editor.State
	formatTried     bool
	formatKindCache string
	asyncLaunched   map[string]bool
	canPreviewImage bool
	showHex         *ui.Signal[bool]
	imageSource     ui.ImageSource
	imageErr        error
	imageTried      bool
	imageWarned     bool
}

func newResponseVariant(v workspace.ResponseVariant) *responseVariant {
	binary := isBinaryResponse(v.ContentType, v.Body)
	var ed *editor.State
	if !binary {
		buf := editor.NewBuffer(v.Body)
		if lang := languageForContentType(v.ContentType); lang != nil {
			buf.SetLanguage(lang)
		}
		ed = &editor.State{
			Buffer:       buf,
			Font:         editor.Font{Size: editorFontSize()},
			ReadOnly:     true,
			SoftWrap:     true,
			Label:        locales.Msg0211(),
			NoActiveLine: true,
		}
	}
	size := v.Size
	if size == 0 {
		size = len(v.Body)
	}
	return &responseVariant{
		id:              v.ID,
		name:            v.Name,
		status:          v.Status,
		duration:        v.DurationMS,
		size:            size,
		contentType:     v.ContentType,
		headers:         append([]workspace.KV(nil), v.Headers...),
		body:            v.Body,
		finalURL:        v.FinalURL,
		redirects:       append([]string(nil), v.Redirects...),
		binary:          binary,
		truncated:       v.Truncated,
		savedAt:         v.SavedAt,
		ed:              ed,
		canFormatJSON:   isJSONResponse(v.ContentType, v.Body),
		jsonFormatted:   ui.NewSignal(true),
		formatKind:      ui.NewSignal("auto"),
		formatBusy:      ui.NewSignal(false),
		canPreviewImage: isImageResponse(v.ContentType),
		showHex:         ui.NewSignal(false),
	}
}

func (v *responseVariant) toWorkspace() workspace.ResponseVariant {
	return workspace.ResponseVariant{
		ID:          v.id,
		Name:        v.name,
		Status:      v.status,
		DurationMS:  v.duration,
		Size:        v.size,
		Truncated:   v.truncated,
		ContentType: v.contentType,
		Headers:     append([]workspace.KV(nil), v.headers...),
		Body:        v.body,
		FinalURL:    v.finalURL,
		Redirects:   append([]string(nil), v.redirects...),
		SavedAt:     v.savedAt,
	}
}

func responseHeaderKV(headers http.Header) []workspace.KV {
	out := make([]workspace.KV, 0, len(headers))
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range headers[key] {
			out = append(out, workspace.KV{Enabled: true, Key: key, Value: value})
		}
	}
	return out
}

func newStreamResponseVariant(id string, status int, contentType, finalURL string, headers []workspace.KV) *responseVariant {
	buf := editor.NewBuffer("")
	if lang := languageForContentType(contentType); lang != nil {
		buf.SetLanguage(lang)
	}
	return &responseVariant{
		id:            id,
		status:        status,
		contentType:   contentType,
		headers:       headers,
		finalURL:      finalURL,
		live:          true,
		jsonFormatted: ui.NewSignal(true),
		formatKind:    ui.NewSignal("auto"),
		formatBusy:    ui.NewSignal(false),
		showHex:       ui.NewSignal(false),
		ed: &editor.State{
			Buffer:       buf,
			Font:         editor.Font{Size: editorFontSize()},
			ReadOnly:     true,
			SoftWrap:     true,
			Label:        locales.Msg0211(),
			NoActiveLine: true,
		},
	}
}

func (v *responseVariant) appendBody(text string) {
	if v == nil || v.ed == nil || v.ed.Buffer == nil {
		return
	}
	v.ed.Buffer.Edit(editor.Edit{Start: v.ed.Buffer.Len(), Text: text})
}

// effectiveFormat resolves "auto" to a concrete kind from the content type.
func (v *responseVariant) effectiveFormat() string {
	kind := "text"
	if v.formatKind != nil {
		kind = v.formatKind.Peek()
	}
	if kind != "auto" {
		return kind
	}
	ct := strings.ToLower(v.contentType)
	switch {
	case strings.Contains(ct, "json"):
		return "json"
	case strings.Contains(ct, "html"):
		return "html"
	default:
		return "text"
	}
}

// formattedEditor returns the editor to display. Formatting is lazy: the
// first call for a kind formats synchronously for small bodies and starts a
// background job for large ones, showing the raw body until it is done.
func (v *responseVariant) formattedEditor(formatted bool) *editor.State {
	if v == nil || v.ed == nil || !formatted {
		return v.ed
	}
	kind := v.effectiveFormat()
	if kind == "text" {
		return v.ed
	}
	if v.formatTried && v.formatKindCache == kind && v.formattedEd != nil {
		return v.formattedEd
	}
	if !v.formatTried || v.formatKindCache != kind {
		v.formatTried = true
		v.formatKindCache = kind
		v.formattedEd = nil
		if len(v.body) > asyncFormatThresholdBytes {
			// The UI layer marks the busy state and starts the background job
			// from an effect; writing a signal here would be a view-body write.
		} else if formatted, ok := formatBodyByKind(v.body, kind); ok {
			v.formattedEd = newFormattedEditor(formatted, kind)
		}
	}
	if v.formattedEd != nil {
		return v.formattedEd
	}
	return v.ed
}

// setFormattedEditor applies a background formatting result. Call on the UI
// thread. It ignores results for a kind that is no longer selected.
func (v *responseVariant) setFormattedEditor(body, kind string, ok bool) {
	if v == nil {
		return
	}
	if ok && v.effectiveFormat() == kind {
		v.formattedEd = newFormattedEditor(body, kind)
		v.formatKindCache = kind
		v.formatTried = true
	}
	if v.formatBusy != nil {
		v.formatBusy.Set(false)
	}
}

func newFormattedEditor(body, kind string) *editor.State {
	buf := editor.NewBuffer(body)
	switch kind {
	case "json":
		buf.SetLanguage(editor.LanguageNamed("JSON"))
	case "html":
		buf.SetLanguage(editor.LanguageNamed("HTML"))
	}
	return &editor.State{Buffer: buf, Font: editor.Font{Size: editorFontSize()}, ReadOnly: true, SoftWrap: true, Label: locales.Msg0211(), NoActiveLine: true}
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
	id        string
	kind      int
	name      *ui.Signal[string]
	ephemeral bool

	method  *ui.Signal[string]
	url     *ui.Signal[string]
	params  *kvList
	headers *kvList

	section         *ui.Signal[int]
	paramsTab       *ui.Signal[int]
	pathParams      *kvList
	bodyMode        *ui.Signal[string]
	body            *editor.State
	gqlQuery        *editor.State
	gqlVariables    *editor.State
	gqlOperation    *ui.Signal[string]
	gqlSplit        *ui.Signal[float32]
	form            *kvList
	multipart       *multipartList
	binaryPath      *ui.Signal[string]
	authType        *ui.Signal[string]
	authToken       *ui.Signal[string]
	authUsername    *ui.Signal[string]
	authPassword    *ui.Signal[string]
	authAPIKeyName  *ui.Signal[string]
	authAPIKeyValue *ui.Signal[string]
	authAPIKeyIn    *ui.Signal[string]
	authError       *ui.Signal[string]
	authTimer       func()

	variants    *ui.Signal[[]*responseVariant]
	selected    *ui.Signal[*responseVariant]
	responseTab *ui.Signal[int]
	live        *ui.Signal[*responseVariant]
	sending     *ui.Signal[bool]
	sendErr     *ui.Signal[string]
	showLive    *ui.Signal[bool]
	cancel      context.CancelFunc
	sendSeq     int

	wsSection     *ui.Signal[int]
	subprotocol   *ui.Signal[string]
	messages      *ui.Signal[[]*wsMessage]
	compose       *ui.Signal[string]
	composeType   *ui.Signal[string]
	wsBinaryPath  *ui.Signal[string]
	wsState       *ui.Signal[string]
	wsError       *ui.Signal[string]
	wsCloseCode   *ui.Signal[int]
	wsCloseReason *ui.Signal[string]
	wsSending     *ui.Signal[bool]
	wsConn        *wsengine.Conn
	wsCtx         context.Context
	wsCancel      context.CancelFunc
	wsSeq         int

	grpcSection        *ui.Signal[int]
	grpcAddress        *ui.Signal[string]
	grpcReflectionAddr *ui.Signal[string]
	grpcSecurity       *ui.Signal[string]
	grpcTLS            *ui.Signal[bool]
	grpcSkipTLS        *ui.Signal[bool]
	grpcCACert         *ui.Signal[string]
	grpcProtoSrc       *ui.Signal[string]
	grpcProtoFiles     *ui.Signal[string]
	grpcImportPaths    *ui.Signal[string]
	grpcService        *ui.Signal[string]
	grpcMethod         *ui.Signal[string]
	grpcFullMethod     *ui.Signal[string]
	grpcMessage        *editor.State
	grpcMetadata       *kvList
	grpcMethods        *ui.Signal[[]grpcengine.Method]
	grpcLoadErr        *ui.Signal[string]
	grpcLoading        *ui.Signal[bool]
	grpcCalling        *ui.Signal[bool]
	grpcCancel         context.CancelFunc
	grpcSeq            int
	grpcStreaming      *ui.Signal[bool]
	grpcStreamEnding   *ui.Signal[bool]
	grpcClearAfterSend *ui.Signal[bool]
	grpcStream         *grpcStreamState
}

func requestFromModel(m workspace.Request) *request {
	kind := modeHTTP
	switch m.Kind {
	case workspace.KindWebSocket:
		kind = modeWS
	case workspace.KindGRPC:
		kind = modeGRPC
	}
	method := m.Method
	if method == "" {
		switch kind {
		case modeWS:
			method = "WS"
		case modeGRPC:
			method = "GRPC"
		default:
			method = "GET"
		}
	}
	name := m.Name
	if name == "" {
		switch kind {
		case modeWS:
			name = "未命名 WebSocket"
		case modeGRPC:
			name = "未命名 gRPC"
		default:
			name = "未命名请求"
		}
	}

	bodyMode := bodyModeFromWorkspace(m.Body.Mode)
	bodyBuf := editor.NewBuffer(m.Body.Text)
	if bodyMode == bodyJSON {
		bodyBuf.SetLanguage(editor.LanguageNamed("JSON"))
	}
	var gql workspace.GraphQLBody
	if m.Body.GraphQL != nil {
		gql = *m.Body.GraphQL
	}
	gqlQueryBuf := editor.NewBuffer(gql.Query)
	gqlQueryBuf.SetLanguage(editor.LanguageNamed("GraphQL"))
	gqlVarsBuf := editor.NewBuffer(gql.Variables)
	gqlVarsBuf.SetLanguage(editor.LanguageNamed("JSON"))
	var grpcModel workspace.GRPCRequest
	if m.GRPC != nil {
		grpcModel = *m.GRPC
	}
	protoSrc := string(grpcModel.ProtoSource)
	if protoSrc == "" {
		protoSrc = protoReflection
	}
	grpcMsgBuf := editor.NewBuffer(grpcModel.MessageJSON)
	grpcMsgBuf.SetLanguage(editor.LanguageNamed("JSON"))
	fullMethod := ""
	if grpcModel.Service != "" && grpcModel.Method != "" {
		fullMethod = grpcModel.Service + "/" + grpcModel.Method
	}
	req := &request{
		id:                 m.ID,
		kind:               kind,
		name:               ui.NewSignal(name),
		method:             ui.NewSignal(method),
		url:                ui.NewSignal(m.URL),
		params:             newKVList(m.ID+"-param", m.QueryParams),
		headers:            newKVList(m.ID+"-header", m.Headers),
		section:            ui.NewSignal(0),
		paramsTab:          ui.NewSignal(0),
		pathParams:         newKVList(m.ID+"-path", m.PathParams),
		bodyMode:           ui.NewSignal(bodyMode),
		body:               &editor.State{Buffer: bodyBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0214()},
		gqlQuery:           &editor.State{Buffer: gqlQueryBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0513(), Placeholder: locales.Msg0519()},
		gqlVariables:       &editor.State{Buffer: gqlVarsBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0514(), Placeholder: locales.Msg0520()},
		gqlOperation:       ui.NewSignal(gql.Operation),
		gqlSplit:           ui.NewSignal(float32(65)),
		form:               newKVList(m.ID+"-form", m.Body.Form),
		multipart:          newMultipartList(m.ID+"-multipart", m.Body.Multipart),
		binaryPath:         ui.NewSignal(m.Body.FilePath),
		authType:           ui.NewSignal(authTypeFromWorkspace(m.Auth.Type)),
		authToken:          ui.NewSignal(m.Auth.Token.Value),
		authUsername:       ui.NewSignal(m.Auth.Username),
		authPassword:       ui.NewSignal(m.Auth.Password.Value),
		authAPIKeyName:     ui.NewSignal(m.Auth.APIKeyName),
		authAPIKeyValue:    ui.NewSignal(m.Auth.APIKeyValue.Value),
		authAPIKeyIn:       ui.NewSignal(apiKeyLocationFromWorkspace(m.Auth.APIKeyIn)),
		authError:          ui.NewSignal(""),
		responseTab:        ui.NewSignal(0),
		live:               ui.NewSignal[*responseVariant](nil),
		sending:            ui.NewSignal(false),
		sendErr:            ui.NewSignal(""),
		showLive:           ui.NewSignal(false),
		wsSection:          ui.NewSignal(0),
		subprotocol:        ui.NewSignal(m.Subprotocol),
		messages:           ui.NewSignalFunc([]*wsMessage{}, nil),
		compose:            ui.NewSignal(""),
		composeType:        ui.NewSignal(composeText),
		wsBinaryPath:       ui.NewSignal(""),
		wsState:            ui.NewSignal(wsDisconnected),
		wsError:            ui.NewSignal(""),
		wsCloseCode:        ui.NewSignal(0),
		wsCloseReason:      ui.NewSignal(""),
		wsSending:          ui.NewSignal(false),
		grpcSection:        ui.NewSignal(0),
		grpcAddress:        ui.NewSignal(grpcModel.Address),
		grpcReflectionAddr: ui.NewSignal(grpcModel.ReflectionAddress),
		grpcSecurity:       ui.NewSignal(securityMode(grpcModel.TLS)),
		grpcTLS:            ui.NewSignal(grpcModel.TLS),
		grpcSkipTLS:        ui.NewSignal(grpcModel.SkipTLSVerify),
		grpcCACert:         ui.NewSignal(grpcModel.CACertPath),
		grpcProtoSrc:       ui.NewSignal(protoSrc),
		grpcProtoFiles:     ui.NewSignal(strings.Join(grpcModel.ProtoFiles, ", ")),
		grpcImportPaths:    ui.NewSignal(strings.Join(grpcModel.ProtoImportPaths, ", ")),
		grpcService:        ui.NewSignal(grpcModel.Service),
		grpcMethod:         ui.NewSignal(grpcModel.Method),
		grpcFullMethod:     ui.NewSignal(fullMethod),
		grpcMessage:        &editor.State{Buffer: grpcMsgBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0532(), Placeholder: "{}"},
		grpcMetadata:       newKVList(m.ID+"-grpc-md", grpcModel.Metadata),
		grpcMethods:        ui.NewSignalFunc([]grpcengine.Method{}, nil),
		grpcLoadErr:        ui.NewSignal(""),
		grpcLoading:        ui.NewSignal(false),
		grpcCalling:        ui.NewSignal(false),
		grpcStreaming:      ui.NewSignal(false),
		grpcStreamEnding:   ui.NewSignal(false),
		grpcClearAfterSend: ui.NewSignal(true),
	}
	if kind == modeWS {
		req.bodyMode.Set(bodyNone)
	}
	variants := make([]*responseVariant, 0, len(m.ResponseVariants))
	for _, variant := range m.ResponseVariants {
		variants = append(variants, newResponseVariant(variant))
	}
	req.variants = ui.NewSignalFunc(variants, nil)
	req.selected = ui.NewSignal[*responseVariant](nil)
	if len(variants) > 0 {
		req.selected.Set(variants[0])
	}
	return req
}

func (r *request) toWorkspace() workspace.Request {
	return r.toWorkspaceWith(false)
}

// toWorkspaceWith converts the request to its persisted model. When key is
// true, editor texts and saved response bodies are replaced by cheap tokens
// (buffer versions and variant IDs) so autosave change detection stays cheap
// while still following every persisted field.
func (r *request) toWorkspaceWith(key bool) workspace.Request {
	bodyVersion := r.body.Version()
	gqlQueryVersion := r.gqlQuery.Version()
	gqlVariablesVersion := r.gqlVariables.Version()
	grpcMessageVersion := r.grpcMessage.Version()
	kind := workspace.KindHTTP
	switch r.kind {
	case modeWS:
		kind = workspace.KindWebSocket
	case modeGRPC:
		kind = workspace.KindGRPC
	}
	bodyMode := bodyModeToWorkspace(r.bodyMode.Get())
	bodyText := ""
	if key {
		bodyText = strconv.FormatUint(bodyVersion, 16)
	} else {
		bodyText = r.body.Buffer.String()
	}
	out := workspace.Request{
		ID:          r.id,
		Name:        r.name.Get(),
		Kind:        kind,
		Method:      r.method.Get(),
		URL:         r.url.Get(),
		PathParams:  r.pathParams.toWorkspace(),
		QueryParams: r.params.toWorkspace(),
		Headers:     r.headers.toWorkspace(),
		Body: workspace.Body{
			Mode:      bodyMode,
			Text:      bodyText,
			Form:      r.form.toWorkspace(),
			Multipart: r.multipart.toWorkspace(),
			FilePath:  r.binaryPath.Get(),
		},
		Auth:        r.toWorkspaceAuth(),
		Subprotocol: r.subprotocol.Get(),
	}
	if bodyMode == workspace.BodyGraphQL {
		var query, variables string
		if key {
			query = strconv.FormatUint(gqlQueryVersion, 16)
			variables = strconv.FormatUint(gqlVariablesVersion, 16)
		} else {
			query = r.gqlQuery.Buffer.String()
			variables = r.gqlVariables.Buffer.String()
		}
		out.Body.GraphQL = &workspace.GraphQLBody{
			Query:     query,
			Variables: variables,
			Operation: r.gqlOperation.Get(),
		}
	}
	if r.kind == modeGRPC {
		out.URL = ""
		out.Method = ""
		out.Body = workspace.Body{}
		var message string
		if key {
			message = strconv.FormatUint(grpcMessageVersion, 16)
		} else {
			message = r.grpcMessage.Buffer.String()
		}
		out.GRPC = &workspace.GRPCRequest{
			Address:           r.grpcAddress.Get(),
			ReflectionAddress: r.grpcReflectionAddr.Get(),
			TLS:               r.grpcTLS.Get(),
			SkipTLSVerify:     r.grpcSkipTLS.Get(),
			CACertPath:        r.grpcCACert.Get(),
			ProtoSource:       workspace.ProtoSource(r.grpcProtoSrc.Get()),
			ProtoFiles:        splitCSV(r.grpcProtoFiles.Get()),
			ProtoImportPaths:  splitCSV(r.grpcImportPaths.Get()),
			Service:           r.grpcService.Get(),
			Method:            r.grpcMethod.Get(),
			MessageJSON:       message,
			Metadata:          r.grpcMetadata.toWorkspace(),
		}
	}
	for _, variant := range r.variants.Get() {
		if key {
			out.ResponseVariants = append(out.ResponseVariants, workspace.ResponseVariant{ID: variant.id})
			continue
		}
		out.ResponseVariants = append(out.ResponseVariants, variant.toWorkspace())
	}
	return out
}

// cloneForEphemeral builds an independent copy for a history tab. It carries
// the current runtime values (including plain auth values) so the copy can be
// resent, but it is never persisted or registered in the workspace tree.
func (r *request) cloneForEphemeral() *request {
	model := r.toWorkspace()
	model.ID = workspace.NewID("history-tab")
	model.Name = r.name.Peek() + locales.Msg0215()
	model.ResponseVariants = nil
	model.Auth = workspace.Auth{Type: r.toWorkspaceAuth().Type}
	switch r.authType.Peek() {
	case authBearer:
		model.Auth.Token = workspace.SensitiveValue{Value: r.authToken.Peek()}
	case authBasic:
		model.Auth.Username = r.authUsername.Peek()
		model.Auth.Password = workspace.SensitiveValue{Value: r.authPassword.Peek()}
	case authAPIKey:
		model.Auth.APIKeyName = r.authAPIKeyName.Peek()
		model.Auth.APIKeyValue = workspace.SensitiveValue{Value: r.authAPIKeyValue.Peek()}
		model.Auth.APIKeyIn = apiKeyLocationToWorkspace(r.authAPIKeyIn.Peek())
	}
	clone := requestFromModel(model)
	clone.ephemeral = true
	return clone
}

func newEmptyGraphQLRequest() *request {
	model := workspace.Request{
		ID:     workspace.NewID("req"),
		Kind:   workspace.KindHTTP,
		Name:   "未命名 GraphQL",
		Method: "POST",
		Body: workspace.Body{
			Mode:    workspace.BodyGraphQL,
			GraphQL: &workspace.GraphQLBody{},
		},
	}
	return requestFromModel(model)
}

func newEmptyRequest(kind int) *request {
	model := workspace.Request{
		ID:     workspace.NewID("req"),
		Kind:   workspace.KindHTTP,
		Name:   "未命名请求",
		Method: "GET",
	}
	switch kind {
	case modeWS:
		model.Kind = workspace.KindWebSocket
		model.Name = "未命名 WebSocket"
		model.Method = "WS"
	case modeGRPC:
		model.Kind = workspace.KindGRPC
		model.Name = "未命名 gRPC"
		model.Method = "GRPC"
		model.GRPC = &workspace.GRPCRequest{
			ProtoSource: workspace.ProtoReflection,
			MessageJSON: "{}",
		}
	}
	return requestFromModel(model)
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func authTypeFromWorkspace(kind workspace.AuthType) string {
	switch kind {
	case workspace.AuthBearer:
		return authBearer
	case workspace.AuthBasic:
		return authBasic
	case workspace.AuthAPIKey:
		return authAPIKey
	default:
		return authNone
	}
}

func authTypeToWorkspace(kind string) workspace.AuthType {
	switch kind {
	case authBearer:
		return workspace.AuthBearer
	case authBasic:
		return workspace.AuthBasic
	case authAPIKey:
		return workspace.AuthAPIKey
	default:
		return workspace.AuthNone
	}
}

func apiKeyLocationFromWorkspace(location workspace.APIKeyLocation) string {
	if location == workspace.APIKeyQuery {
		return apiKeyQuery
	}
	return apiKeyHeader
}

func apiKeyLocationToWorkspace(location string) workspace.APIKeyLocation {
	if location == apiKeyQuery {
		return workspace.APIKeyQuery
	}
	return workspace.APIKeyHeader
}

func apiKeyLocationName(location string) string {
	if location == apiKeyQuery {
		return locales.Msg0077()
	}
	return locales.Msg0216()
}

func (r *request) sensitiveAuthValue(field, value string) workspace.SensitiveValue {
	if isSecretTemplate(value) {
		return workspace.SensitiveValue{Value: value}
	}
	return workspace.SensitiveValue{SecretRef: secrets.AuthKey(r.id, field)}
}

func (r *request) toWorkspaceAuth() workspace.Auth {
	kind := r.authType.Get()
	out := workspace.Auth{Type: authTypeToWorkspace(kind)}
	switch kind {
	case authBearer:
		out.Token = r.sensitiveAuthValue(secrets.AuthTokenField, r.authToken.Get())
	case authBasic:
		out.Username = r.authUsername.Get()
		out.Password = r.sensitiveAuthValue(secrets.AuthPasswordField, r.authPassword.Get())
	case authAPIKey:
		out.APIKeyName = r.authAPIKeyName.Get()
		out.APIKeyValue = r.sensitiveAuthValue(secrets.AuthAPIKeyField, r.authAPIKeyValue.Get())
		out.APIKeyIn = apiKeyLocationToWorkspace(r.authAPIKeyIn.Get())
	}
	return out
}

func bodyModeFromWorkspace(mode workspace.BodyMode) string {
	switch mode {
	case workspace.BodyJSON:
		return bodyJSON
	case workspace.BodyText:
		return bodyText
	case workspace.BodyForm:
		return bodyForm
	case workspace.BodyMultipart:
		return bodyMultipart
	case workspace.BodyBinary:
		return bodyBinary
	case workspace.BodyGraphQL:
		return bodyGraphQL
	default:
		return bodyNone
	}
}

func bodyModeToWorkspace(mode string) workspace.BodyMode {
	switch mode {
	case bodyJSON:
		return workspace.BodyJSON
	case bodyText:
		return workspace.BodyText
	case bodyForm:
		return workspace.BodyForm
	case bodyMultipart:
		return workspace.BodyMultipart
	case bodyBinary:
		return workspace.BodyBinary
	case bodyGraphQL:
		return workspace.BodyGraphQL
	default:
		return workspace.BodyNone
	}
}

type environment struct {
	id          string
	name        *ui.Signal[string]
	variables   *ui.Signal[[]*envVariable]
	secretTimer func()
	secretError *ui.Signal[string]
}

type envVariable struct {
	id     string
	name   *ui.Signal[string]
	value  *ui.Signal[string]
	secret *ui.Signal[bool]
}

func environmentFromModel(m workspace.Environment) *environment {
	env := &environment{
		id:          m.ID,
		name:        ui.NewSignal(m.Name),
		secretError: ui.NewSignal(""),
	}
	variables := make([]*envVariable, 0, len(m.Variables))
	for _, variable := range m.Variables {
		variables = append(variables, envVariableFromModel(variable))
	}
	env.variables = ui.NewSignalFunc(variables, nil)
	return env
}

func envVariableFromModel(m workspace.Variable) *envVariable {
	id := m.ID
	if id == "" {
		id = workspace.NewID("var")
	}
	return &envVariable{
		id:     id,
		name:   ui.NewSignal(m.Name),
		value:  ui.NewSignal(m.Value),
		secret: ui.NewSignal(m.Secret),
	}
}

func (e *environment) addVariable() *envVariable {
	variable := &envVariable{
		id:     workspace.NewID("var"),
		name:   ui.NewSignal(""),
		value:  ui.NewSignal(""),
		secret: ui.NewSignal(false),
	}
	e.variables.Update(func(variables []*envVariable) []*envVariable {
		return append(variables, variable)
	})
	return variable
}

func (e *environment) removeVariable(id string) {
	e.variables.Update(func(variables []*envVariable) []*envVariable {
		out := make([]*envVariable, 0, len(variables))
		for _, variable := range variables {
			if variable.id != id {
				out = append(out, variable)
			}
		}
		return out
	})
}

func (e *environment) findVariable(id string) *envVariable {
	for _, variable := range e.variables.Get() {
		if variable.id == id {
			return variable
		}
	}
	return nil
}

func (e *environment) toWorkspace() workspace.Environment {
	out := workspace.Environment{ID: e.id, Name: e.name.Get()}
	for _, variable := range e.variables.Get() {
		out.Variables = append(out.Variables, variable.toWorkspace(e.id))
	}
	return out
}

func (v *envVariable) toWorkspace(environmentID string) workspace.Variable {
	out := workspace.Variable{
		ID:   v.id,
		Name: v.name.Get(),
	}
	if v.secret.Get() {
		out.Secret = true
		out.SecretRef = secrets.EnvironmentKey(environmentID, v.id)
	} else {
		out.Value = v.value.Get()
	}
	return out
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
	size      int
	at        string
	content   string
}

type historyEntry struct {
	workspace.HistoryEntry
	req *request
}

type treeNode struct {
	id       string
	kind     nodeKind
	name     *ui.Signal[string]
	request  *request
	parent   *treeNode
	children []*treeNode
}

func requestNode(req *request) *treeNode {
	return &treeNode{id: req.id, kind: nodeRequest, name: req.name, request: req}
}

func containerNode(kind nodeKind, id, name string) *treeNode {
	return &treeNode{id: id, kind: kind, name: ui.NewSignal(name)}
}

func (n *treeNode) nameNow() string {
	if n == nil || n.name == nil {
		return ""
	}
	return n.name.Peek()
}

// appendChild links child under parent and returns child.
func appendChild(parent, child *treeNode) *treeNode {
	child.parent = parent
	parent.children = append(parent.children, child)
	return child
}

func matchesRequest(req *request, query string) bool {
	if req == nil {
		return false
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(req.name.Get()), q) ||
		strings.Contains(strings.ToLower(req.method.Get()), q) ||
		strings.Contains(strings.ToLower(req.url.Get()), q) {
		return true
	}
	if req.bodyMode.Peek() == bodyGraphQL && strings.Contains("gql", q) {
		return true
	}
	return req.kind == modeGRPC && strings.Contains("grpc", q)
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
		if strings.Contains(strings.ToLower(entry.Name), q) ||
			strings.Contains(strings.ToLower(entry.Method), q) ||
			strings.Contains(strings.ToLower(entry.URL), q) {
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
