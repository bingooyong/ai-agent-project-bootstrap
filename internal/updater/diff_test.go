package updater

import "testing"

func TestPlanDiffLineBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name     string
		old, new []byte
		want     string
	}{
		{"create", nil, []byte("one\n\n"), "--- /dev/null\n+++ b/file\n@@ -0,0 +1,2 @@\n+one\n+\n"},
		{"empty-old", []byte{}, []byte("new"), "--- a/file\n+++ b/file\n@@ -0,0 +1,1 @@\n+new\n\\ No newline at end of file\n"},
		{"empty-new", []byte("old"), []byte{}, "--- a/file\n+++ b/file\n@@ -1,1 +0,0 @@\n-old\n\\ No newline at end of file\n"},
		{"mixed", []byte("a\nb"), []byte("a\nc\n"), "--- a/file\n+++ b/file\n@@ -1,2 +1,2 @@\n-a\n-b\n\\ No newline at end of file\n+a\n+c\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := Plan{Inputs: map[string]string{}}
			p.add("file", tc.old, tc.new)
			if len(p.Changes) != 1 || p.Changes[0].Diff != tc.want {
				t.Fatalf("changes = %#v, want diff %q", p.Changes, tc.want)
			}
		})
	}
}
