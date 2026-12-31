package server

import (
	"os"
	"path/filepath"
	"testing"
)

// layout builds a synthetic workspace with a task tree and a session tree.
func layout(t *testing.T) (string, func(rel, content string)) {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, write
}

// T14 (ARTEX-AUD-004): when the same relative path exists in the task tree and in a
// session, the task copy wins regardless of modification time.
func TestResolveExportScreenshotPrefersOwningTask(t *testing.T) {
	root, write := layout(t)
	write("tasks/7/findings/screenshots/step-1.png", "own")
	write("sessions/other/findings/screenshots/step-1.png", "foreign-newer")
	taskID := int64(7)

	got, ok := resolveExportScreenshot(root, &taskID, "findings/screenshots/step-1.png")
	if !ok {
		t.Fatal("the owning task copy must resolve")
	}
	body, _ := os.ReadFile(got)
	if string(body) != "own" {
		t.Fatalf("resolved the wrong copy: %q", string(body))
	}
}

// T15: two session copies and no task copy is ambiguous, and the resolver must refuse
// rather than pick one by recency.
func TestResolveExportScreenshotRefusesAmbiguity(t *testing.T) {
	root, write := layout(t)
	write("sessions/a/findings/screenshots/step-1.png", "a")
	write("sessions/b/findings/screenshots/step-1.png", "b")

	if got, ok := resolveExportScreenshot(root, nil, "findings/screenshots/step-1.png"); ok {
		t.Fatalf("ambiguous session copies must not resolve, got %q", got)
	}
}

// T16: traversal, glob metacharacters and non-image files must be rejected.
func TestResolveExportScreenshotRejectsUnsafePaths(t *testing.T) {
	root, write := layout(t)
	write("tasks/7/findings/screenshots/step-1.png", "ok")
	write("tasks/7/findings/screenshots/notes.txt", "not an image")
	taskID := int64(7)
	write("findings/screenshots/evil.png", "outside the task tree")

	cases := []string{
		"findings/screenshots/../../../etc/passwd",
		"findings/screenshots/*.png",
		"findings/screenshots/step-?png",
		"findings/screenshots/notes.txt",
		"/etc/passwd",
		"",
	}
	for _, raw := range cases {
		if got, ok := resolveExportScreenshot(root, &taskID, raw); ok {
			t.Fatalf("%q must be rejected, resolved %q", raw, got)
		}
	}
}
