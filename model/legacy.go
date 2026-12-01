package model

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// migrateLegacyConfig converts the old project.md frontmatter
// (`id:` + `external_projects: {name: {repo, backlog}}`) to the current schema.
// Unknown fields (description, repo, tech_stack...) are kept.
// It returns the parsed config and the rewritten frontmatter.
func migrateLegacyConfig(frontmatter string, backlogRoot string) (*ProjectConfig, []byte, error) {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(frontmatter), &raw); err != nil {
		return nil, nil, err
	}
	if raw == nil {
		raw = map[string]any{}
	}

	cfg := ProjectConfig{ExternalProjects: map[string]string{}}
	cfg.ProjectID, _ = raw["project_id"].(string)
	if cfg.ProjectID == "" {
		id, _ := raw["id"].(string)
		cfg.ProjectID = deriveLegacyPrefix(backlogRoot, id)
	}
	cfg.Name, _ = raw["name"].(string)

	projectRoot := filepath.Dir(backlogRoot)
	if ext, ok := raw["external_projects"].(map[string]any); ok {
		for key, v := range ext {
			var path string
			switch val := v.(type) {
			case string: // already new style
				cfg.ExternalProjects[key] = val
				continue
			case map[string]any:
				path, _ = val["backlog"].(string)
			}
			if path == "" {
				continue
			}
			path = strings.TrimSuffix(path, "/")
			cfg.ExternalProjects[externalPrefix(resolvePath(projectRoot, path), key)] = path
		}
	}

	delete(raw, "id")
	raw["project_id"] = cfg.ProjectID
	raw["external_projects"] = cfg.ExternalProjects
	out, err := yaml.Marshal(raw)
	if err != nil {
		return nil, nil, err
	}
	return &cfg, out, nil
}

// externalPrefix returns the project_id of the backlog at dir: its configured
// project_id if already migrated, otherwise the same derivation its own migration will use.
func externalPrefix(dir, fallback string) string {
	if data, err := os.ReadFile(filepath.Join(dir, "project.md")); err == nil {
		if parts := strings.SplitN(string(data), "---", 3); len(parts) == 3 {
			var raw map[string]any
			if yaml.Unmarshal([]byte(parts[1]), &raw) == nil {
				if id, _ := raw["project_id"].(string); id != "" {
					return id
				}
				if id, _ := raw["id"].(string); id != "" {
					fallback = id
				}
			}
		}
	}
	return deriveLegacyPrefix(dir, fallback)
}

// deriveLegacyPrefix picks the most common task filename prefix (APP in APP-TASK-001.md).
// shortcut: majority vote over tasks/, falls back to the uppercased old id when there are no tasks.
func deriveLegacyPrefix(backlogRoot, fallback string) string {
	counts := map[string]int{}
	best := ""
	entries, _ := os.ReadDir(filepath.Join(backlogRoot, "tasks"))
	for _, e := range entries {
		name := e.Name()
		i := strings.Index(name, "-")
		if e.IsDir() || !strings.HasSuffix(name, ".md") || i <= 0 {
			continue
		}
		p := name[:i]
		counts[p]++
		if counts[p] > counts[best] || (counts[p] == counts[best] && p < best) {
			best = p
		}
	}
	if best != "" {
		return best
	}
	return strings.ToUpper(fallback)
}
