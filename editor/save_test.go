package editor_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"

	"app/content"
	"app/editor"
)

const testCSS = `:root {
    --m-primary: #3b0764;
    --m-font-base: 'Coda', 'Couria';
    --m-fs-m: 16px;
    --m-fill-gradient: linear-gradient(90deg, #3b0764 0%, #f3e8ff 100%);
}

body {
    color: var(--m-primary);
}
`

func testSchema() content.Schema {
	return content.Schema{
		Version: 1,
		Tokens: content.TokenSchema{
			File: "resources/css/app.css",
			Groups: []content.TokenGroup{
				{
					Label: "Brand",
					Tokens: []content.Token{
						{Name: "--m-primary", Label: "Primary", Kind: "color"},
						{
							Name: "--m-font-base", Label: "Display font", Kind: "font-family",
							Options: []string{"'Coda', 'Couria'", "'Inter', sans-serif"},
						},
						{Name: "--m-fs-m", Label: "Size M", Kind: "dimension"},
						{Name: "--m-fill-gradient", Label: "Fill gradient", Kind: "gradient"},
					},
				},
			},
		},
		Pages: map[string]content.PageSchema{
			"home": {Label: "Home", Path: "/", File: "pages/home.json"},
		},
	}
}

func testWorkspace(t *testing.T) editor.Workspace {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "content", "site.json"), []byte(`{"nav":[]}`))
	writeTestFile(t, filepath.Join(root, "content", "works.json"), []byte(`[]`))
	writeTestFile(t, filepath.Join(root, "content", "pages", "home.json"), []byte(`{"meta":{"title":"Home"},"sections":[]}`))
	writeTestFile(t, filepath.Join(root, "resources", "css", "app.css"), []byte(testCSS))
	writeTestFile(t, filepath.Join(root, "public", "images", "logo.png"), []byte("png"))
	writeTestFile(t, filepath.Join(root, "public", "images", "works", "cover.webp"), []byte("webp"))
	writeTestFile(t, filepath.Join(root, "public", "images", "notes.txt"), []byte("skip"))

	cfg := &config.Config{App: config.App{BasePath: root}}
	ws, err := editor.New(cfg, testSchema())
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSaveWritesFileAndSnapshotsPreviousContent(t *testing.T) {
	ws := testWorkspace(t)

	if err := ws.Save("site", []byte(`{"nav":[{"label":"Home","href":"/"}]}`)); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(ws.ContentDir, "site.json"))
	if err != nil || string(got) != `{"nav":[{"label":"Home","href":"/"}]}` {
		t.Fatalf("file content = %q, err %v", got, err)
	}

	history, err := ws.History("site")
	if err != nil || len(history) != 1 {
		t.Fatalf("history = %+v, err %v", history, err)
	}
	snapshot, err := ws.SnapshotBytes("site", history[0].ID)
	if err != nil || string(snapshot) != `{"nav":[]}` {
		t.Fatalf("snapshot = %q, err %v", snapshot, err)
	}

	other, err := os.ReadFile(filepath.Join(ws.ContentDir, "works.json"))
	if err != nil || string(other) != `[]` {
		t.Fatalf("other file changed: %q, err %v", other, err)
	}

	leftovers, _ := filepath.Glob(filepath.Join(ws.ContentDir, "site.json.tmp-*"))
	if len(leftovers) != 0 {
		t.Fatalf("temp files left behind: %v", leftovers)
	}
}

func TestHistoryKeepsNewestTwentySnapshots(t *testing.T) {
	ws := testWorkspace(t)
	for i := 0; i < 25; i++ {
		if err := ws.Save("works", []byte(fmt.Sprintf(`[{"i":%d}]`, i))); err != nil {
			t.Fatal(err)
		}
	}

	history, err := ws.History("works")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 20 {
		t.Fatalf("history length = %d, want 20", len(history))
	}
	for i := 1; i < len(history); i++ {
		if history[i-1].ID <= history[i].ID {
			t.Fatalf("history not newest-first: %v then %v", history[i-1], history[i])
		}
	}
}

func TestRestoreWritesSnapshotAndSnapshotsReplacedContent(t *testing.T) {
	ws := testWorkspace(t)
	if err := ws.Save("site", []byte(`{"v":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := ws.Save("site", []byte(`{"v":2}`)); err != nil {
		t.Fatal(err)
	}

	history, err := ws.History("site")
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %+v, err %v", history, err)
	}
	original := history[1].ID

	if err := ws.Restore("site", original); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(ws.ContentDir, "site.json"))
	if err != nil || string(got) != `{"nav":[]}` {
		t.Fatalf("restored content = %q, err %v", got, err)
	}

	history, err = ws.History("site")
	if err != nil || len(history) != 3 {
		t.Fatalf("history after restore = %+v, err %v", history, err)
	}
}

func TestParseTargetAcceptsOnlyKnownKeys(t *testing.T) {
	for _, value := range []string{"site", "works", "tokens", "page-home"} {
		if got, ok := editor.ParseTarget(value); !ok || got != value {
			t.Fatalf("ParseTarget(%q) = %q, %v", value, got, ok)
		}
	}
	for _, value := range []string{"../x", "page-../x", "page-", "page-Home", "pages/home", "", "page-a/b", "nope"} {
		if _, ok := editor.ParseTarget(value); ok {
			t.Fatalf("ParseTarget(%q) must fail", value)
		}
	}
}

func TestTargetPathResolvesWhitelist(t *testing.T) {
	ws := testWorkspace(t)

	path, err := ws.TargetPath("page-home")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(ws.ContentDir, "pages", "home.json")
	if path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}

	if _, err := ws.TargetPath("page-about"); err == nil {
		t.Fatal("page not in schema must not resolve")
	}
	if _, err := ws.TargetPath("nope"); err == nil {
		t.Fatal("unknown target must not resolve")
	}
}

func TestNewRejectsEscapingTokensFile(t *testing.T) {
	cfg := &config.Config{App: config.App{BasePath: t.TempDir()}}
	schema := testSchema()
	schema.Tokens.File = "../outside.css"
	if _, err := editor.New(cfg, schema); err == nil {
		t.Fatal("tokens file escaping the project root must fail")
	}
}
