package workspace

import (
	"encoding/json"
	"strings"
)

// LegacyCollection and LegacyFolder describe the v1 persisted layout. They
// exist only so old workspace.json files can be converted into Node trees.
type LegacyCollection struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Requests []Request      `json:"requests,omitempty"`
	Folders  []LegacyFolder `json:"folders,omitempty"`
}

// LegacyFolder is a folder in the v1 layout.
type LegacyFolder struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Requests []Request      `json:"requests,omitempty"`
	Folders  []LegacyFolder `json:"folders,omitempty"`
}

// LegacyWorkspace is the v1 workspace JSON shape.
type LegacyWorkspace struct {
	SchemaVersion     int                `json:"schemaVersion"`
	Collections       []LegacyCollection `json:"collections"`
	Environments      []Environment      `json:"environments"`
	ActiveEnvironment string             `json:"activeEnvironment,omitempty"`
	History           []HistoryEntry     `json:"history,omitempty"`
	Session           Session            `json:"session,omitempty"`
}

// FlatFolderSeparator is the separator the old importer used when it
// flattened nested folders into a single name.
const FlatFolderSeparator = " / "

// DecodeV1 converts a v1 workspace document into the current Node tree. It
// keeps IDs, restores flattened folder names, and is safe to call on backups.
func DecodeV1(raw []byte) (Workspace, error) {
	var old LegacyWorkspace
	if err := json.Unmarshal(raw, &old); err != nil {
		return Workspace{}, err
	}
	collections := make([]LegacyCollection, len(old.Collections))
	copy(collections, old.Collections)
	for i := range collections {
		collections[i].Folders = migrateLegacyFolders(collections[i].Folders)
	}
	return Workspace{
		SchemaVersion:     SchemaVersion,
		Nodes:             legacyCollectionsToNodes(collections),
		Environments:      old.Environments,
		ActiveEnvironment: old.ActiveEnvironment,
		History:           old.History,
		Session:           old.Session,
	}, nil
}

func legacyCollectionsToNodes(collections []LegacyCollection) []Node {
	nodes := make([]Node, 0, len(collections))
	for _, collection := range collections {
		root := Node{ID: collection.ID, Kind: NodeCollection, Name: collection.Name}
		root.Children = appendRequests(root.Children, collection.Requests)
		root.Children = append(root.Children, legacyFoldersToNodes(collection.Folders)...)
		nodes = append(nodes, root)
	}
	return nodes
}

func legacyFoldersToNodes(folders []LegacyFolder) []Node {
	nodes := make([]Node, 0, len(folders))
	for _, folder := range folders {
		node := Node{ID: folder.ID, Kind: NodeFolder, Name: folder.Name}
		node.Children = appendRequests(node.Children, folder.Requests)
		node.Children = append(node.Children, legacyFoldersToNodes(folder.Folders)...)
		nodes = append(nodes, node)
	}
	return nodes
}

func appendRequests(nodes []Node, requests []Request) []Node {
	for i := range requests {
		request := requests[i]
		nodes = append(nodes, Node{
			ID:      request.ID,
			Kind:    NodeRequest,
			Name:    request.Name,
			Request: &request,
		})
	}
	return nodes
}

func migrateLegacyFolders(folders []LegacyFolder) []LegacyFolder {
	if len(folders) == 0 {
		return folders
	}
	out := make([]LegacyFolder, 0, len(folders))
	index := make(map[string]int, len(folders))
	add := func(folder LegacyFolder) *LegacyFolder {
		out = append(out, folder)
		index[folder.Name] = len(out) - 1
		return &out[len(out)-1]
	}
	findOrAdd := func(name string) *LegacyFolder {
		if i, ok := index[name]; ok {
			return &out[i]
		}
		return add(LegacyFolder{ID: NewID("folder"), Name: name})
	}
	for _, folder := range folders {
		folder.Folders = migrateLegacyFolders(folder.Folders)
		parts := splitFlatFolderName(folder.Name)
		if len(parts) <= 1 {
			if i, ok := index[folder.Name]; ok {
				mergeLegacyFolder(&out[i], folder)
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
			mergeLegacyFolder(child, folder)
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

func mergeLegacyFolder(dst *LegacyFolder, src LegacyFolder) {
	dst.Requests = append(dst.Requests, src.Requests...)
	for _, child := range src.Folders {
		if existing := findChild(dst, child.Name); existing != nil {
			mergeLegacyFolder(existing, child)
			continue
		}
		dst.Folders = append(dst.Folders, child)
	}
}

func findChild(parent *LegacyFolder, name string) *LegacyFolder {
	for i := range parent.Folders {
		if parent.Folders[i].Name == name {
			return &parent.Folders[i]
		}
	}
	return nil
}

func findOrAddChild(parent *LegacyFolder, name string) *LegacyFolder {
	if child := findChild(parent, name); child != nil {
		return child
	}
	parent.Folders = append(parent.Folders, LegacyFolder{ID: NewID("folder"), Name: name})
	return &parent.Folders[len(parent.Folders)-1]
}
