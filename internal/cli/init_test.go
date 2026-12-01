package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitUsesCurrentDirectoryAndIsIdempotent(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)

	paths := []string{"AGENTS.md", ".ombp/profile.json", ".ombp/project.yaml", ".ombp/lock.yaml"}
	output := string(runReportCommand(t, 0, "init"))
	before := make(map[string][]byte)
	for _, path := range paths {
		if !strings.Contains(output, "created  "+path+"\n") {
			t.Fatalf("missing applied change for %s: %s", path, output)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		before[path] = data
	}
	output = string(runReportCommand(t, 0, "init"))
	if !strings.Contains(output, "No file changes.") {
		t.Fatalf("repeat init: %s", output)
	}
	for _, path := range paths {
		if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, before[path]) {
			t.Fatalf("repeat init changed %s: %v", path, err)
		}
	}
}

func TestInitPreviewOptionsAndExplicitTarget(t *testing.T) {
	project := t.TempDir()
	for _, flag := range []string{"--dry-run", "--ci", "--print-diff"} {
		output := runReportCommand(t, 0, "init", project, flag)
		if !bytes.Contains(output, []byte("Preview")) {
			t.Fatalf("missing preview label for %s: %s", flag, output)
		}
		assertDirectoryNames(t, project, []string{})
	}

	output := runReportCommand(t, 0, "init", project, "--format", "json")
	var report struct {
		Mode string `json:"mode"`
		Data struct {
			Created []string `json:"created"`
		} `json:"data"`
	}
	if err := json.Unmarshal(output, &report); err != nil || report.Mode != "local-write" || len(report.Data.Created) != 4 {
		t.Fatalf("unexpected write report %s: %v", output, err)
	}
	assertDirectoryNames(t, project, []string{".ombp", "AGENTS.md"})
}

func TestInitProtectsExistingFiles(t *testing.T) {
	t.Run("unmanaged instructions", func(t *testing.T) {
		project := t.TempDir()
		path := filepath.Join(project, "AGENTS.md")
		manual := []byte("# Existing project guidance\n")
		if err := os.WriteFile(path, manual, 0600); err != nil {
			t.Fatal(err)
		}
		runReportCommand(t, 4, "init", project)
		assertDirectoryNames(t, project, []string{"AGENTS.md"})
		if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, manual) {
			t.Fatalf("manual instructions changed: %v", err)
		}
	})
	t.Run("managed update with missing output", func(t *testing.T) {
		project := t.TempDir()
		runReportCommand(t, 0, "init", project)
		profile := filepath.Join(project, ".ombp", "profile.json")
		before, err := os.ReadFile(profile)
		if err != nil {
			t.Fatal(err)
		}
		instructions := filepath.Join(project, "AGENTS.md")
		if err := os.Remove(instructions); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.test/init\n\ngo 1.25.0\n"), 0600); err != nil {
			t.Fatal(err)
		}
		runReportCommand(t, 4, "init", project)
		if _, err := os.Stat(instructions); !os.IsNotExist(err) {
			t.Fatalf("mixed plan created instructions: %v", err)
		}
		if after, err := os.ReadFile(profile); err != nil || !bytes.Equal(before, after) {
			t.Fatalf("mixed plan updated the stored profile: %v", err)
		}
	})
}
