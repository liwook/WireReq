package workspace

import (
	"strings"
	"time"
)

// SchemaVersion is the version of the persisted workspace layout.
const SchemaVersion = 1

// Kind is the protocol a request speaks.
type Kind string

const (
	KindHTTP      Kind = "http"
	KindWebSocket Kind = "websocket"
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

// Workspace is the whole user workspace.
type Workspace struct {
	SchemaVersion     int            `json:"schemaVersion"`
	Collections       []Collection   `json:"collections"`
	Environments      []Environment  `json:"environments"`
	ActiveEnvironment string         `json:"activeEnvironment,omitempty"`
	History           []HistoryEntry `json:"history,omitempty"`
	Session           Session        `json:"session,omitempty"`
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
	HTTPSelected int          `json:"httpSelected,omitempty"`
	WSSelected   int          `json:"wsSelected,omitempty"`
}

// Collection is a top-level group of requests and folders.
type Collection struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Requests []Request `json:"requests,omitempty"`
	Folders  []Folder  `json:"folders,omitempty"`
}

// Folder groups requests and subfolders inside a collection.
type Folder struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Requests []Request `json:"requests,omitempty"`
	Folders  []Folder  `json:"folders,omitempty"`
}

// FlatFolderSeparator is the separator the importer used when it flattened
// nested folders into a single name. MigrateFlatFolders splits names on it.
const FlatFolderSeparator = " / "

// MigrateFlatFolders turns legacy flattened folder names such as
// "A / B" into nested folders. It is idempotent, keeps request IDs, and
// merges siblings that share the same generated parent name.
func MigrateFlatFolders(collections []Collection) []Collection {
	if len(collections) == 0 {
		return collections
	}
	out := make([]Collection, len(collections))
	copy(out, collections)
	for i := range out {
		out[i].Folders = migrateFolderList(out[i].Folders)
	}
	return out
}

func migrateFolderList(folders []Folder) []Folder {
	if len(folders) == 0 {
		return folders
	}
	out := make([]Folder, 0, len(folders))
	index := make(map[string]int, len(folders))
	add := func(folder Folder) *Folder {
		out = append(out, folder)
		index[folder.Name] = len(out) - 1
		return &out[len(out)-1]
	}
	findOrAdd := func(name string) *Folder {
		if i, ok := index[name]; ok {
			return &out[i]
		}
		return add(Folder{ID: NewID("folder"), Name: name})
	}
	for _, folder := range folders {
		folder.Folders = migrateFolderList(folder.Folders)
		parts := splitFlatFolderName(folder.Name)
		if len(parts) <= 1 {
			if i, ok := index[folder.Name]; ok {
				out[i].Requests = append(out[i].Requests, folder.Requests...)
				out[i].Folders = append(out[i].Folders, folder.Folders...)
				continue
			}
			add(folder)
			continue
		}
		parent := findOrAdd(parts[0])
		for _, part := range parts[1 : len(parts)-1] {
			parent = findOrAddChild(parent, part)
		}
		leaf := parts[len(parts)-1]
		if child := findChild(parent, leaf); child != nil {
			child.Requests = append(child.Requests, folder.Requests...)
			child.Folders = append(child.Folders, folder.Folders...)
			continue
		}
		folder.Name = leaf
		parent.Folders = append(parent.Folders, folder)
	}
	return out
}

func splitFlatFolderName(name string) []string {
	raw := strings.Split(name, FlatFolderSeparator)
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return []string{name}
	}
	return parts
}

func findChild(parent *Folder, name string) *Folder {
	for i := range parent.Folders {
		if parent.Folders[i].Name == name {
			return &parent.Folders[i]
		}
	}
	return nil
}

func findOrAddChild(parent *Folder, name string) *Folder {
	if child := findChild(parent, name); child != nil {
		return child
	}
	parent.Folders = append(parent.Folders, Folder{ID: NewID("folder"), Name: name})
	return &parent.Folders[len(parent.Folders)-1]
}

// Request is an HTTP or WebSocket request. Fields that belong to the other
// protocol are left empty.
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

// Body is the request body and its encoding.
type Body struct {
	Mode      BodyMode        `json:"mode"`
	Text      string          `json:"text,omitempty"`
	Form      []KV            `json:"form,omitempty"`
	Multipart []MultipartPart `json:"multipart,omitempty"`
	FilePath  string          `json:"filePath,omitempty"`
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
