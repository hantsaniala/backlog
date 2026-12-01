package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyConfigMigratedOnRead(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app", ".backlog")
	be := filepath.Join(root, "backend", ".backlog")
	write(t, filepath.Join(app, "project.md"), `---
id: "hoento-app"
name: "App"
tech_stack: ["Flutter"]
external_projects:
  backend:
    repo: "github.com/x/backend"
    backlog: "../backend/.backlog/"
---
body stays
`)
	write(t, filepath.Join(app, "tasks", "APP-TASK-001.md"), "")
	write(t, filepath.Join(app, "tasks", "APP-TASK-002.md"), "")
	write(t, filepath.Join(app, "tasks", "HOE-TASK-001.md"), "")
	write(t, filepath.Join(be, "project.md"), "---\nid: \"hoento-backend\"\nname: \"BE\"\n---\n")
	write(t, filepath.Join(be, "tasks", "BE-TASK-001.md"), "")

	cfg, err := loadProjectConfig(filepath.Join(app, "project.md"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProjectID != "APP" || cfg.Name != "App" || cfg.ExternalProjects["BE"] != "../backend/.backlog" {
		t.Fatalf("bad migration: %+v", cfg)
	}

	data, _ := os.ReadFile(filepath.Join(app, "project.md"))
	s := string(data)
	for _, want := range []string{"project_id: APP", "BE: ../backend/.backlog", "tech_stack:", "---\nbody stays"} {
		if !strings.Contains(s, want) {
			t.Errorf("rewritten file missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "\nid:") {
		t.Errorf("old id key kept:\n%s", s)
	}

	// Second read parses as the new format and gives the same result.
	again, err := loadProjectConfig(filepath.Join(app, "project.md"))
	if err != nil || again.ProjectID != "APP" || again.ExternalProjects["BE"] != "../backend/.backlog" {
		t.Fatalf("re-read failed: %+v %v", again, err)
	}
}
