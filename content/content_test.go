package content_test

import (
	"os"
	"path/filepath"
	"testing"

	"app/content"
)

func TestFindRejectsTraversal(t *testing.T) {
	for _, slug := range []string{"../secret", "foo/bar", "..", "", "UPPER", "with space"} {
		if _, ok := content.Find(slug); ok {
			t.Fatalf("slug %q must not resolve", slug)
		}
	}
}

func TestSkipsInvalidFrontMatter(t *testing.T) {
	dir := t.TempDir()

	good := "---\ntitle: Good Project\nyear: \"2025\"\nrole: [UI/UX]\ntools: [Figma]\ncover: /images/works/good.webp\nsummary: A good one.\n---\n\n## Overview\n\nBody text.\n"
	bad := "---\ntitle: [unclosed\n---\nbody\n"

	if err := os.WriteFile(filepath.Join(dir, "good-project.md"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad-project.md"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("CONTENT_DIR", dir)

	projects, err := content.All()
	if err != nil {
		t.Fatalf("All() error: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}
	if projects[0].Slug != "good-project" || projects[0].Title != "Good Project" {
		t.Fatalf("unexpected project: %+v", projects[0])
	}
	if projects[0].Body == "" {
		t.Fatal("expected rendered markdown body")
	}
}
