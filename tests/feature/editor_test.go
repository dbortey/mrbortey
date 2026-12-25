package feature_test

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

func editorRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyEditorTree(t, filepath.Join("..", "..", "content"), filepath.Join(root, "content"))
	copyEditorFile(t, filepath.Join("..", "..", "resources", "css", "app.css"), filepath.Join(root, "resources", "css", "app.css"))
	if err := os.MkdirAll(filepath.Join(root, "public", "images", "editor"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func copyEditorTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func copyEditorFile(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func editorClient(t *testing.T, root string) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":       "local",
		"APP_BASE_PATH": root,
	})).WithIP("127.0.0.1")
}

func editorAPI(t *testing.T, root string) *laraveltest.Client {
	t.Helper()
	return editorClient(t, root).WithHeader("Accept", "application/json")
}

func TestEditorRoutesAreDevOnly(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/editor").AssertNotFound()
	client.Get("/editor/api/state").AssertNotFound()
}

func TestEditorRejectsNonLoopbackClients(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)
	remote := editorClient(t, root).WithIP("203.0.113.10")

	remote.Get("/editor").AssertNotFound()
	remote.WithHeader("Accept", "application/json").Get("/editor/api/state").AssertNotFound()
}

func TestEditorStateReturnsContract(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)

	editorClient(t, root).Get("/editor").AssertOK().AssertInertia("Editor")
	editorAPI(t, root).Get("/editor/api/state").AssertOK().
		AssertJSONPath("schema.version", 1).
		AssertJSONPath("site.nav.0.label", "Home").
		AssertJSONPath("pages.home.meta.title", "mrbortey").
		AssertJSONPath("tokens.--m-primary", "#3b0764").
		AssertJSONCount("media", 0)
}

func TestEditorSavesPageWithValidation(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)
	api := editorAPI(t, root)

	path := filepath.Join(root, "content", "pages", "home.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	hero := doc["sections"].([]any)[1].(map[string]any)
	hero["content"].(map[string]any)["heading"] = "Changed heading"
	updated, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}

	api.PutJSON("/editor/api/pages/home", json.RawMessage(updated)).AssertOK().AssertJSONPath("ok", true)

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(after), "Changed heading") {
		t.Fatal("page file was not updated")
	}

	api.Get("/editor/api/history/page-home").AssertOK().AssertJSONCount("snapshots", 1)

	bad := []byte(`{"meta":{"title":"Home"},"sections":[{"type":"nope","visible":true,"content":{}}]}`)
	api.PutJSON("/editor/api/pages/home", json.RawMessage(bad)).AssertUnprocessable()

	unchanged, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(unchanged) != string(after) {
		t.Fatal("invalid save must not touch the file")
	}

	api.PutJSON("/editor/api/pages/nope", json.RawMessage(updated)).AssertNotFound()
	api.Get("/editor/api/history/page-nope").AssertNotFound()
	api.Get("/editor/api/history/page-..%2Fsecret").AssertNotFound()
}

func TestEditorRestoresSnapshot(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)
	api := editorAPI(t, root)

	path := filepath.Join(root, "content", "pages", "home.json")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var doc map[string]any
	if err := json.Unmarshal(original, &doc); err != nil {
		t.Fatal(err)
	}
	hero := doc["sections"].([]any)[1].(map[string]any)
	hero["content"].(map[string]any)["heading"] = "Temporary heading"
	updated, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	api.PutJSON("/editor/api/pages/home", json.RawMessage(updated)).AssertOK()

	response := api.Get("/editor/api/history/page-home").AssertOK()
	var history struct {
		Snapshots []struct {
			ID string `json:"id"`
		} `json:"snapshots"`
	}
	if err := json.Unmarshal([]byte(response.Body), &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Snapshots) != 1 {
		t.Fatalf("snapshots = %+v", history.Snapshots)
	}

	api.PostJSON("/editor/api/history/page-home/restore", map[string]string{
		"snapshot": history.Snapshots[0].ID,
	}).AssertOK()

	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != string(original) {
		t.Fatal("restore did not bring back the original content")
	}

	api.PostJSON("/editor/api/history/page-home/restore", map[string]string{"snapshot": "../bad"}).AssertNotFound()
}

func TestEditorSavesTokens(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)
	api := editorAPI(t, root)

	api.PutJSON("/editor/api/tokens", map[string]any{
		"values": map[string]string{"--m-primary": "#112233"},
	}).AssertOK().AssertJSONPath("ok", true)

	css, err := os.ReadFile(filepath.Join(root, "resources", "css", "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), "--m-primary: #112233;") {
		t.Fatal("token declaration was not rewritten")
	}

	api.PutJSON("/editor/api/tokens", map[string]any{
		"values": map[string]string{"--m-primary": "not-a-color!"},
	}).AssertUnprocessable()
}

func TestEditorUploadsMedia(t *testing.T) {
	t.Parallel()
	root := editorRoot(t)
	api := editorAPI(t, root)

	api.Upload(
		"/editor/api/media",
		url.Values{"width": {"640"}, "height": {"480"}},
		webtest.FakeImage("file", "My Photo.png", 640, 480),
	).AssertOK().
		AssertJSONPath("src", "/images/editor/my-photo.png").
		AssertJSONPath("width", 640)

	saved := filepath.Join(root, "public", "images", "editor", "my-photo.png")
	if _, err := os.Stat(saved); err != nil {
		t.Fatalf("uploaded file missing: %v", err)
	}

	api.Upload("/editor/api/media", nil, webtest.FakeFile("file", "notes.txt", 1)).AssertUnprocessable()
}
