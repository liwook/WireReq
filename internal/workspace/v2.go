package workspace

import "encoding/json"

// DecodeV2 converts a v2 workspace document into the current v3 layout. The
// node tree and preferences are unchanged; v3 adds optional gRPC fields and
// gRPC session tabs, so existing documents need no field renaming.
func DecodeV2(raw []byte) (Workspace, error) {
	var ws Workspace
	if err := json.Unmarshal(raw, &ws); err != nil {
		return Workspace{}, err
	}
	ws.SchemaVersion = SchemaVersion
	return ws, nil
}
