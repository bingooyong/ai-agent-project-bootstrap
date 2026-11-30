package scanner

import "testing"

func TestWorkflowEventOptions(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		ok               bool
	}{
		{"optionless events", ".github/workflows/test.yml", "on:\n  push:\n  pull_request:\njobs: {}\n", true},
		{"explicit null event", ".github/workflows/test.yaml", "on: {push: null}\njobs: {}\n", true},
		{"null nested field", ".github/workflows/test.yml", "on: {push: {branches: null}}\n", false},
		{"null jobs", ".github/workflows/test.yml", "on: push\njobs: null\n", false},
		{"duplicate event", ".github/workflows/test.yml", "on: {push: null, push: null}\n", false},
		{"anchor on null", ".github/workflows/test.yml", "on: {push: &event null}\n", false},
		{"null tagged collection", ".github/workflows/test.yml", "on: {push: !!null [1]}\n", false},
		{"multiple documents", ".github/workflows/test.yml", "on: push\n---\non: push\n", false},
		{"gitlab strict mapping", ".gitlab-ci.yml", "on: {push: null}\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile, err := Scan(t.Context(), project(t, map[string]string{
				tc.path: tc.body, "go.mod": "module example.test/workflow\ngo 1.25\n",
			}), DefaultOptions())
			if tc.ok {
				if err != nil || profile.Coverage.Status != "complete" || !hasFact(profile, "ci", "github-actions") || !hasFact(profile, "language", "go") {
					t.Fatalf("workflow with unconfigured trigger blocked scan: %+v, %v", profile, err)
				}
			} else if err == nil || profile.Coverage.Status != "incomplete" {
				t.Fatalf("invalid declaration accepted: %+v", profile)
			}
		})
	}
}
