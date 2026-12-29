package workspace

import "time"

// SchemaVersion is the version of the persisted workspace layout.
const SchemaVersion = 3

// Kind is the protocol a request speaks.
type Kind string

const (
	KindHTTP      Kind = "http"
	KindWebSocket Kind = "websocket"
	KindGRPC      Kind = "grpc"
)

// ProtoSource tells where a gRPC request gets its Protobuf descriptors.
type ProtoSource string

const (
	ProtoReflection ProtoSource = "reflection"
	ProtoFiles      ProtoSource = "files"
)

// BodyMode is the encoding of an HTTP request body.
type BodyMode string

const (
	BodyNone      BodyMode = "none"
	BodyJSON      BodyMode = "json"
	BodyText      BodyMode = "text"
	BodyForm      BodyMode = "form"
	BodyMultipart BodyMode = "multipart"
	BodyBinary    BodyMode = "binary"
	BodyGraphQL   BodyMode = "graphql"
)

// AuthType is the authentication scheme of an HTTP request.
type AuthType string

const (
	AuthNone   AuthType = "none"
	AuthBearer AuthType = "bearer"
	AuthBasic  AuthType = "basic"
	AuthAPIKey AuthType = "apiKey"
)

// APIKeyLocation is where an API key is sent.
type APIKeyLocation string

const (
	APIKeyHeader APIKeyLocation = "header"
	APIKeyQuery  APIKeyLocation = "query"
)

// NodeKind tells how to interpret a persisted tree node.
type NodeKind string

const (
	NodeCollection NodeKind = "collection"
	NodeFolder     NodeKind = "folder"
	NodeRequest    NodeKind = "request"
)

// Node is one entry in a collection tree. Collection and folder nodes carry
// a name and children; request nodes carry a request and have no children.
type Node struct {
	ID       string   `json:"id"`
	Kind     NodeKind `json:"kind"`
	Name     string   `json:"name,omitempty"`
	Request  *Request `json:"request,omitempty"`
	Children []Node   `json:"children,omitempty"`
}

// PanelWidths stores the sizes of the user-resizable workspace splits.
type PanelWidths struct {
	Sidebar       float32 `json:"sidebar,omitempty"`
	RequestHeight float32 `json:"requestHeight,omitempty"`
}

// Preferences are application-wide UI settings persisted with the workspace.
type Preferences struct {
	Language         string      `json:"language,omitempty"`
	Theme            string      `json:"theme,omitempty"`
	Accent           string      `json:"accent,omitempty"`
	Background       string      `json:"background,omitempty"`
	FontScale        float64     `json:"fontScale,omitempty"`
	RequestTimeoutMs *int64      `json:"requestTimeoutMs,omitempty"`
	FollowRedirects  *bool       `json:"followRedirects,omitempty"`
	NoCacheHeaders   bool        `json:"noCacheHeaders,omitempty"`
	OnWindowClose    string      `json:"onWindowClose,omitempty"`
	Density          string      `json:"density,omitempty"`
	PanelWidths      PanelWidths `json:"panelWidths,omitempty"`
}

// Workspace is the whole user workspace.
type Workspace struct {
	SchemaVersion     int            `json:"schemaVersion"`
	Nodes             []Node         `json:"nodes"`
	Environments      []Environment  `json:"environments"`
	ActiveEnvironment string         `json:"activeEnvironment,omitempty"`
	History           []HistoryEntry `json:"history,omitempty"`
	Session           Session        `json:"session,omitempty"`
	Preferences       Preferences    `json:"preferences,omitempty"`
}

// SessionTab is one restored tab: the request it refers to and the config
// section that was open. Ephemeral history tabs are never included.
type SessionTab struct {
	RequestID string `json:"requestId"`
	Section   int    `json:"section,omitempty"`
}

// Session records the UI work state to restore on the next launch. Response
// bodies and the live/saved view are deliberately not persisted.
type Session struct {
	Mode         string       `json:"mode,omitempty"`
	HTTPTabs     []SessionTab `json:"httpTabs,omitempty"`
	WSTabs       []SessionTab `json:"wsTabs,omitempty"`
	GRPCTabs     []SessionTab `json:"grpcTabs,omitempty"`
	HTTPSelected int          `json:"httpSelected,omitempty"`
	WSSelected   int          `json:"wsSelected,omitempty"`
	GRPCSelected int          `json:"grpcSelected,omitempty"`
}

// GRPCRequest is a gRPC call configuration. MessageJSON is kept as text so
// environment templates can be interpolated before protojson decoding.
type GRPCRequest struct {
	Address           string      `json:"address"`
	ReflectionAddress string      `json:"reflectionAddress,omitempty"`
	TLS               bool        `json:"tls,omitempty"`
	SkipTLSVerify     bool        `json:"skipTlsVerify,omitempty"`
	CACertPath        string      `json:"caCertPath,omitempty"`
	ProtoSource       ProtoSource `json:"protoSource,omitempty"`
	ProtoFiles        []string    `json:"protoFiles,omitempty"`
	ProtoImportPaths  []string    `json:"protoImportPaths,omitempty"`
	Service           string      `json:"service,omitempty"`
	Method            string      `json:"method,omitempty"`
	MessageJSON       string      `json:"messageJson,omitempty"`
	Metadata          []KV        `json:"metadata,omitempty"`
}

// Request is an HTTP, WebSocket, or gRPC request. Fields that belong to the
// other protocols are left empty.
type Request struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Kind             Kind              `json:"kind"`
	Method           string            `json:"method,omitempty"`
	URL              string            `json:"url"`
	PathParams       []KV              `json:"pathParams,omitempty"`
	QueryParams      []KV              `json:"queryParams,omitempty"`
	Headers          []KV              `json:"headers,omitempty"`
	Body             Body              `json:"body"`
	Auth             Auth              `json:"auth"`
	Subprotocol      string            `json:"subprotocol,omitempty"`
	GRPC             *GRPCRequest      `json:"grpc,omitempty"`
	ResponseVariants []ResponseVariant `json:"responseVariants,omitempty"`
}

// KV is an enabled or disabled key/value row. Params and headers keep their
// order and may contain duplicate keys.
type KV struct {
	Enabled bool   `json:"enabled"`
	Key     string `json:"key"`
	Value   string `json:"value"`
}

// SensitiveValue is a value that is either literal text, which may contain
// {{variable}} references, or a reference to a secret stored outside the
// workspace file. At most one of Value and SecretRef is set.
type SensitiveValue struct {
	Value     string `json:"value,omitempty"`
	SecretRef string `json:"secretRef,omitempty"`
}

// GraphQLBody holds the parts of a GraphQL operation sent as an HTTP JSON
// request body. Variables is kept as JSON text so environment templates can
// be interpolated before the payload is assembled.
type GraphQLBody struct {
	Query     string `json:"query,omitempty"`
	Variables string `json:"variables,omitempty"`
	Operation string `json:"operationName,omitempty"`
}

// Body is the request body and its encoding.
type Body struct {
	Mode      BodyMode        `json:"mode"`
	Text      string          `json:"text,omitempty"`
	Form      []KV            `json:"form,omitempty"`
	Multipart []MultipartPart `json:"multipart,omitempty"`
	FilePath  string          `json:"filePath,omitempty"`
	GraphQL   *GraphQLBody    `json:"graphql,omitempty"`
}

// MultipartPart is one text or file part of a multipart/form-data body.
type MultipartPart struct {
	Enabled     bool   `json:"enabled"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // "text" or "file"
	Value       string `json:"value,omitempty"`
	FilePath    string `json:"filePath,omitempty"`
	ContentType string `json:"contentType,omitempty"`
}

// Auth is the authentication configuration of a request.
type Auth struct {
	Type        AuthType       `json:"type"`
	Token       SensitiveValue `json:"token"`
	Username    string         `json:"username,omitempty"`
	Password    SensitiveValue `json:"password"`
	APIKeyName  string         `json:"apiKeyName,omitempty"`
	APIKeyValue SensitiveValue `json:"apiKeyValue"`
	APIKeyIn    APIKeyLocation `json:"apiKeyIn,omitempty"`
}

// Environment is a named set of variables.
type Environment struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Variables []Variable `json:"variables,omitempty"`
}

// Variable is one environment variable. A secret variable stores its value
// under SecretRef and leaves Value empty.
type Variable struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Value     string `json:"value,omitempty"`
	Secret    bool   `json:"secret,omitempty"`
	SecretRef string `json:"secretRef,omitempty"`
}

// ResponseVariant is a saved response example for a request.
type ResponseVariant struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Status      int       `json:"status"`
	DurationMS  int       `json:"durationMs"`
	Size        int       `json:"size"`
	Truncated   bool      `json:"truncated,omitempty"`
	ContentType string    `json:"contentType,omitempty"`
	Headers     []KV      `json:"headers,omitempty"`
	Body        string    `json:"body,omitempty"`
	FinalURL    string    `json:"finalUrl,omitempty"`
	Redirects   []string  `json:"redirects,omitempty"`
	SavedAt     time.Time `json:"savedAt"`
}

// HistoryEntry is a safe record of a sent HTTP request. It deliberately has
// no request headers, cookies, authentication material, or body.
type HistoryEntry struct {
	ID         string    `json:"id"`
	RequestID  string    `json:"requestId,omitempty"`
	Name       string    `json:"name"`
	Method     string    `json:"method"`
	URL        string    `json:"url"`
	Status     int       `json:"status"`
	DurationMS int       `json:"durationMs"`
	At         time.Time `json:"at"`
}
