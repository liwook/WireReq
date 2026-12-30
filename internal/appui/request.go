package appui

import (
	"context"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
	"github.com/liwook/WireReq/locales"
	"strconv"
	"strings"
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

type request struct {
	id        string
	kind      int
	name      *ui.Signal[string]
	ephemeral bool

	requestHTTP
	requestWS
	requestGRPC
}

// requestHTTP holds the HTTP/GraphQL editing, auth and response state.
type requestHTTP struct {
	method          *ui.Signal[string]
	url             *ui.Signal[string]
	params          *kvList
	headers         *kvList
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
	variants        *ui.Signal[[]*responseVariant]
	selected        *ui.Signal[*responseVariant]
	responseTab     *ui.Signal[int]
	live            *ui.Signal[*responseVariant]
	sending         *ui.Signal[bool]
	sendErr         *ui.Signal[string]
	showLive        *ui.Signal[bool]
	cancel          context.CancelFunc
	sendSeq         int
}

// requestWS holds the WebSocket connection and message state.
type requestWS struct {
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
}

// requestGRPC holds the gRPC proto, method, call and stream state.
type requestGRPC struct {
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
		id:   m.ID,
		kind: kind,
		name: ui.NewSignal(name),
		requestHTTP: requestHTTP{
			method:          ui.NewSignal(method),
			url:             ui.NewSignal(m.URL),
			params:          newKVList(m.ID+"-param", m.QueryParams),
			headers:         newKVList(m.ID+"-header", m.Headers),
			section:         ui.NewSignal(0),
			paramsTab:       ui.NewSignal(0),
			pathParams:      newKVList(m.ID+"-path", m.PathParams),
			bodyMode:        ui.NewSignal(bodyMode),
			body:            &editor.State{Buffer: bodyBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0214()},
			gqlQuery:        &editor.State{Buffer: gqlQueryBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0513(), Placeholder: locales.Msg0519()},
			gqlVariables:    &editor.State{Buffer: gqlVarsBuf, Font: editor.Font{Size: editorFontSize()}, SoftWrap: true, Label: locales.Msg0514(), Placeholder: locales.Msg0520()},
			gqlOperation:    ui.NewSignal(gql.Operation),
			gqlSplit:        ui.NewSignal(float32(65)),
			form:            newKVList(m.ID+"-form", m.Body.Form),
			multipart:       newMultipartList(m.ID+"-multipart", m.Body.Multipart),
			binaryPath:      ui.NewSignal(m.Body.FilePath),
			authType:        ui.NewSignal(authTypeFromWorkspace(m.Auth.Type)),
			authToken:       ui.NewSignal(m.Auth.Token.Value),
			authUsername:    ui.NewSignal(m.Auth.Username),
			authPassword:    ui.NewSignal(m.Auth.Password.Value),
			authAPIKeyName:  ui.NewSignal(m.Auth.APIKeyName),
			authAPIKeyValue: ui.NewSignal(m.Auth.APIKeyValue.Value),
			authAPIKeyIn:    ui.NewSignal(apiKeyLocationFromWorkspace(m.Auth.APIKeyIn)),
			authError:       ui.NewSignal(""),
			responseTab:     ui.NewSignal(0),
			live:            ui.NewSignal[*responseVariant](nil),
			sending:         ui.NewSignal(false),
			sendErr:         ui.NewSignal(""),
			showLive:        ui.NewSignal(false),
		},
		requestWS: requestWS{
			wsSection:     ui.NewSignal(0),
			subprotocol:   ui.NewSignal(m.Subprotocol),
			messages:      ui.NewSignalFunc([]*wsMessage{}, nil),
			compose:       ui.NewSignal(""),
			composeType:   ui.NewSignal(composeText),
			wsBinaryPath:  ui.NewSignal(""),
			wsState:       ui.NewSignal(wsDisconnected),
			wsError:       ui.NewSignal(""),
			wsCloseCode:   ui.NewSignal(0),
			wsCloseReason: ui.NewSignal(""),
			wsSending:     ui.NewSignal(false),
		},
		requestGRPC: requestGRPC{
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
		},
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
	return r.toWorkspaceWith(snapshotFull)
}

// snapshotMode selects how editor texts are represented in the persisted model:
// real text, cheap version tokens for change detection, or empty text left for
// the save goroutine to fill from editor snapshots.
type snapshotMode uint8

const (
	snapshotFull snapshotMode = iota
	snapshotKey
	snapshotDeferred
)

// toWorkspaceWith converts the request to its persisted model. snapshotKey
// replaces editor texts and saved response bodies with cheap tokens (buffer
// versions and variant IDs) so autosave change detection stays cheap while
// still following every persisted field. snapshotDeferred keeps variant data
// but leaves editor texts empty for fillRequestBodies to fill off the UI thread.
func (r *request) toWorkspaceWith(mode snapshotMode) workspace.Request {
	kind := workspace.KindHTTP
	switch r.kind {
	case modeWS:
		kind = workspace.KindWebSocket
	case modeGRPC:
		kind = workspace.KindGRPC
	}
	bodyMode := bodyModeToWorkspace(r.bodyMode.Get())
	bodyText := ""
	switch mode {
	case snapshotKey:
		bodyText = strconv.FormatUint(r.body.Version(), 16)
	case snapshotFull:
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
		switch mode {
		case snapshotKey:
			query = strconv.FormatUint(r.gqlQuery.Version(), 16)
			variables = strconv.FormatUint(r.gqlVariables.Version(), 16)
		case snapshotFull:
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
		message := ""
		switch mode {
		case snapshotKey:
			message = strconv.FormatUint(r.grpcMessage.Version(), 16)
		case snapshotFull:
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
		if mode == snapshotKey {
			out.ResponseVariants = append(out.ResponseVariants, workspace.ResponseVariant{ID: variant.id})
			continue
		}
		out.ResponseVariants = append(out.ResponseVariants, variant.toWorkspace())
	}
	return out
}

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
