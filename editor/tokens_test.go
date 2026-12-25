package editor_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokensReadsDeclaredValues(t *testing.T) {
	ws := testWorkspace(t)
	values, err := ws.Tokens()
	if err != nil {
		t.Fatal(err)
	}
	if values["--m-primary"] != "#3b0764" {
		t.Fatalf("--m-primary = %q", values["--m-primary"])
	}
	if values["--m-font-base"] != "'Coda', 'Couria'" {
		t.Fatalf("--m-font-base = %q", values["--m-font-base"])
	}
	if values["--m-fs-m"] != "16px" {
		t.Fatalf("--m-fs-m = %q", values["--m-fs-m"])
	}
}

func TestSaveTokensRewritesOnlyChangedDeclaration(t *testing.T) {
	ws := testWorkspace(t)
	before, err := os.ReadFile(ws.TokensFile)
	if err != nil {
		t.Fatal(err)
	}

	if err := ws.SaveTokens(map[string]string{"--m-primary": "#112233"}); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(ws.TokensFile)
	if err != nil {
		t.Fatal(err)
	}

	beforeLines := strings.Split(string(before), "\n")
	afterLines := strings.Split(string(after), "\n")
	if len(beforeLines) != len(afterLines) {
		t.Fatalf("line count changed: %d -> %d", len(beforeLines), len(afterLines))
	}
	changed := 0
	for i := range beforeLines {
		if beforeLines[i] != afterLines[i] {
			changed++
		}
	}
	if changed != 1 {
		t.Fatalf("changed lines = %d, want 1", changed)
	}
	if !strings.Contains(string(after), "    --m-primary: #112233;") {
		t.Fatalf("rewritten declaration missing:\n%s", after)
	}

	history, err := ws.History("tokens")
	if err != nil || len(history) != 1 {
		t.Fatalf("history = %+v, err %v", history, err)
	}
}

func TestSaveTokensAcceptsValidKinds(t *testing.T) {
	ws := testWorkspace(t)
	values := map[string]string{
		"--m-primary":       "rgba(17, 34, 51, 0.5)",
		"--m-font-base":     "'Inter', sans-serif",
		"--m-fs-m":          "clamp(14px, 1.2vw, 18px)",
		"--m-fill-gradient": "linear-gradient(90deg, #000 0%, #fff 100%)",
	}
	if err := ws.SaveTokens(values); err != nil {
		t.Fatal(err)
	}
	current, err := ws.Tokens()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range values {
		if current[name] != want {
			t.Fatalf("%s = %q, want %q", name, current[name], want)
		}
	}
}

func TestSaveTokensRejectsInvalidValues(t *testing.T) {
	ws := testWorkspace(t)
	before, err := os.ReadFile(ws.TokensFile)
	if err != nil {
		t.Fatal(err)
	}

	cases := []map[string]string{
		{"--m-unknown": "#112233"},
		{"--m-primary": "#112233; }"},
		{"--m-primary": "not-a-color!"},
		{"--m-primary": "#112233\nbody{color:red}"},
		{"--m-fs-m": "very-big"},
		{"--m-font-base": "'Comic Sans MS', cursive"},
	}
	for _, values := range cases {
		if err := ws.SaveTokens(values); err == nil {
			t.Fatalf("SaveTokens(%v) must fail", values)
		}
	}

	after, err := os.ReadFile(ws.TokensFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("tokens file changed after rejected saves")
	}
}

func TestSaveTokensMissingDeclarationFails(t *testing.T) {
	ws := testWorkspace(t)
	src, err := os.ReadFile(ws.TokensFile)
	if err != nil {
		t.Fatal(err)
	}
	without := strings.Replace(string(src), "    --m-fs-m: 16px;\n", "", 1)
	if err := os.WriteFile(filepath.Join(ws.Root, "resources", "css", "app.css"), []byte(without), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveTokens(map[string]string{"--m-fs-m": "18px"}); err == nil {
		t.Fatal("updating a token that is not declared in :root must fail")
	}
}
