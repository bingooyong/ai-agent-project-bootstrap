package scanner

import (
	"strings"
	"testing"
)

func TestPyProjectMultilineStringsCannotDeclareFacts(t *testing.T) {
	for _, delimiter := range []string{"\"\"\"", "'''"} {
		for _, start := range []string{"notes = ", "notes = [\n", "[project]\ndependencies = [\n"} {
			body := start + delimiter + "\n[tool.pytest.ini_options]\n[tool.poetry.dependencies]\nfastapi = '1'\n" + delimiter + "\n"
			if strings.HasSuffix(start, "[\n") {
				body += "]\n"
			}
			dir := project(t, map[string]string{"pyproject.toml": body})
			p, err := Scan(t.Context(), dir, DefaultOptions())
			if err == nil || p.Coverage.Status != "incomplete" || len(p.Facts) != 0 || len(p.Modules) != 0 {
				t.Fatalf("unsupported multiline string (%q): err=%v profile=%#v", start+delimiter, err, p)
			}
		}
	}
}

func TestPyProjectQuoteMarkersInStringsAndComments(t *testing.T) {
	body := `[project]
name = 'app'
summary = "Example ''' inside a string"
notes = 'Example """ inside a literal'
description = "Escaped \" before '''" # """
dependencies = [
  # Skip both ''' and """
  "fastapi",
]
`
	dir := project(t, map[string]string{"pyproject.toml": body})
	p, err := Scan(t.Context(), dir, DefaultOptions())
	if err != nil || p.Coverage.Status != "complete" || !hasFact(p, "framework", "fastapi") {
		t.Fatalf("missed declared dependency: err=%v profile=%#v", err, p)
	}
}

func TestPyProjectMalformedTableHeadersAreIncomplete(t *testing.T) {
	for _, header := range []string{"[project", "[project..extras]", "[.project]", "[project.]", "[[example]", "[[example..key]]"} {
		dir := project(t, map[string]string{"pyproject.toml": header + "\n[tool.pytest.ini_options]\n"})
		p, err := Scan(t.Context(), dir, DefaultOptions())
		if err == nil || p.Coverage.Status != "incomplete" || hasFact(p, "test_tool", "pytest") {
			t.Fatalf("invalid table %q: err=%v profile=%#v", header, err, p)
		}
	}
}

func TestPyProjectDependencyArrayWithLongCommentGap(t *testing.T) {
	body := "[project]\ndependencies = [\n" + strings.Repeat(" # comment before closing bracket ]\n", 8192) + "'fastapi',\n]\n"
	p, err := Scan(t.Context(), project(t, map[string]string{"pyproject.toml": body}), DefaultOptions())
	if err != nil || !hasFact(p, "framework", "fastapi") {
		t.Fatalf("dependency after comment gap: err=%v facts=%v", err, p.Facts)
	}
}
