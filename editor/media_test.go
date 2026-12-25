package editor_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImagesListsImageFiles(t *testing.T) {
	ws := testWorkspace(t)
	images, err := ws.Images()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/images/logo.png", "/images/works/cover.webp"}
	if len(images) != len(want) {
		t.Fatalf("images = %v, want %v", images, want)
	}
	for i := range want {
		if images[i] != want[i] {
			t.Fatalf("images = %v, want %v", images, want)
		}
	}
}

func TestSaveImageSanitizesAndDeduplicates(t *testing.T) {
	ws := testWorkspace(t)

	first, err := ws.SaveImage("My Photo (1).WEBP", []byte("one"))
	if err != nil {
		t.Fatal(err)
	}
	if first != "/images/editor/my-photo-1.webp" {
		t.Fatalf("first = %q", first)
	}

	second, err := ws.SaveImage("My Photo (1).webp", []byte("two"))
	if err != nil {
		t.Fatal(err)
	}
	if second != "/images/editor/my-photo-1-2.webp" {
		t.Fatalf("second = %q", second)
	}

	if _, err := ws.SaveImage("notes.txt", []byte("x")); err == nil {
		t.Fatal("non-image upload must fail")
	}

	evil, err := ws.SaveImage("../../evil.png", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if evil != "/images/editor/evil.png" {
		t.Fatalf("evil = %q", evil)
	}

	got, err := os.ReadFile(filepath.Join(ws.ImagesDir, "editor", "my-photo-1.webp"))
	if err != nil || string(got) != "one" {
		t.Fatalf("saved bytes = %q, err %v", got, err)
	}
}
