package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bingooyong/oh-my-blueprint/internal/updater"
)

func TestPlanPreviewText(t *testing.T) {
	project := t.TempDir()
	plan := filepath.Join(t.TempDir(), "plan.json")
	summary := string(runReportCommand(t, 0, "init", project, "--plan-out", plan))
	if !strings.Contains(summary, "create  AGENTS.md\n") || strings.Contains(summary, "@@") || strings.Contains(summary, project) || strings.Contains(summary, "ombp:begin") {
		t.Fatalf("unexpected init summary %q", summary)
	}
	for _, args := range [][]string{{"init", project, "--dry-run", "--print-diff"}, {"diff", project}} {
		out := string(runReportCommand(t, 0, args...))
		if !strings.Contains(out, "--- /dev/null\n+++ b/AGENTS.md\n@@") || !strings.Contains(out, "\n+<!-- ombp:begin") {
			t.Fatalf("missing multiline patch from %v", args)
		}
	}
	runReportCommand(t, 0, "init", project, "--print-diff", "--output", "review.txt")
	report, err := os.ReadFile(filepath.Join(project, "review.txt"))
	if err != nil || !bytes.Contains(report, []byte("AGENTS.md")) || bytes.Contains(report, []byte("ombp:begin")) || bytes.Contains(report, []byte(project)) {
		t.Fatalf("unexpected saved text report, error %v", err)
	}
	runReportCommand(t, 0, "init", project, "--apply", "--plan", plan)
	out := string(runReportCommand(t, 0, "diff", project))
	if !strings.Contains(out, "No file changes.") {
		t.Fatalf("clean diff = %q", out)
	}
}

func TestPlanPreviewTextEscapesTerminalControls(t *testing.T) {
	const untrusted = "正常\x1b[2J\r\u202e\u009b\x9b"
	var out bytes.Buffer
	r := Report{Command: "ombp init", Data: updater.Plan{Changes: []updater.Change{{Path: untrusted, BeforeSHA256: "old", Diff: "+line\n+" + untrusted + "\n"}}}}
	if err := writeReport(&out, "text", r); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if strings.ContainsAny(text, "\x1b\r\u202e\u009b") || !strings.Contains(text, "update  正常") || !strings.Contains(text, "\n+line\n+正常") || !strings.Contains(text, "\\u202e") || !strings.Contains(text, "\\x9b") {
		t.Fatalf("unsafe or unreadable text %q", text)
	}
}
