package client

import (
	"encoding/json"
	"fmt"
	"os"
)

// SurfaceNameProvider is optionally implemented by backends that can report
// the name the user gave a tab. The live tree only has the title on screen,
// which mixes names the user chose with titles the shell or an AI CLI sets
// (a path, "✳ Claude Code"), and saving those would freeze a passing title
// as the tab's name. cmux keeps a user's name apart in its session file
// ("customTitle"), so only that is reported.
type SurfaceNameProvider interface {
	// SurfaceNames maps surface refs to the name the user gave them; a tab
	// the user never renamed is absent. Callers must treat an error as "no
	// information" — this reads the backend's private state and must never
	// fail a save.
	SurfaceNames() (map[string]string, error)
}

// parseSessionSurfaceNames extracts panel UUID → user-given name from cmux's
// session persistence JSON. The walk is generic (any object with a string
// "id", a "type" and a non-empty "customTitle") so nesting changes in the
// session schema don't break it. Workspaces carry a customTitle too but no
// panel type, so they are skipped.
func parseSessionSurfaceNames(data []byte) (map[string]string, error) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse session file: %w", err)
	}
	out := make(map[string]string)
	var walk func(v any)
	walk = func(v any) {
		switch node := v.(type) {
		case map[string]any:
			id, _ := node["id"].(string)
			typ, _ := node["type"].(string)
			name, _ := node["customTitle"].(string)
			if id != "" && (typ == "terminal" || typ == "browser") && name != "" {
				out[id] = name
			}
			for _, child := range node {
				walk(child)
			}
		case []any:
			for _, child := range node {
				walk(child)
			}
		}
	}
	walk(root)
	return out, nil
}

// SurfaceNames implements SurfaceNameProvider by correlating cmux's session
// file (panel UUID → name) with the live tree (surface UUID → ref).
func (c *CLIClient) SurfaceNames() (map[string]string, error) {
	path, err := newestSessionFile(c.sessionDir())
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	panelNames, err := parseSessionSurfaceNames(data)
	if err != nil {
		return nil, err
	}
	if len(panelNames) == 0 {
		return map[string]string{}, nil
	}

	// --all for the same reason as SurfaceDirectories: save captures the
	// caller's window, which need not be the focused one.
	out, err := c.run("tree", "--all", "--json", "--id-format", "both")
	if err != nil {
		return nil, err
	}
	idToRef, err := parseTreeSurfaceIDs(out)
	if err != nil {
		return nil, err
	}
	return composeSurfaceDirs(panelNames, idToRef), nil
}
