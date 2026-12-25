package editor

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/config"

	"app/content"
)

type Workspace struct {
	Root       string
	ContentDir string
	TokensFile string
	ImagesDir  string
	BackupsDir string

	schema content.Schema
}

var pageNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func New(cfg *config.Config, schema content.Schema) (Workspace, error) {
	root := cfg.App.BasePath
	if root == "" {
		root = "."
	}
	tokens := filepath.Join(root, filepath.FromSlash(schema.Tokens.File))
	rel, err := filepath.Rel(root, tokens)
	if err != nil || strings.HasPrefix(rel, "..") {
		return Workspace{}, fmt.Errorf("editor: tokens file %q escapes the project root", schema.Tokens.File)
	}
	return Workspace{
		Root:       root,
		ContentDir: filepath.Join(root, "content"),
		TokensFile: tokens,
		ImagesDir:  cfg.App.PublicPath("images"),
		BackupsDir: cfg.App.StoragePath("editor", "backups"),
		schema:     schema,
	}, nil
}

// ParseTarget checks the target key shape: site, works, tokens or page-<name>.
func ParseTarget(value string) (string, bool) {
	switch value {
	case "site", "works", "tokens":
		return value, true
	}
	if name, ok := strings.CutPrefix(value, "page-"); ok && pageNamePattern.MatchString(name) {
		return value, true
	}
	return "", false
}

func (w Workspace) TargetPath(target string) (string, error) {
	var path string
	switch {
	case target == "site":
		path = filepath.Join(w.ContentDir, "site.json")
	case target == "works":
		path = filepath.Join(w.ContentDir, "works.json")
	case target == "tokens":
		path = w.TokensFile
	default:
		name, ok := strings.CutPrefix(target, "page-")
		if !ok || !pageNamePattern.MatchString(name) {
			return "", fmt.Errorf("editor: invalid target %q", target)
		}
		if _, ok := w.schema.Pages[name]; !ok {
			return "", fmt.Errorf("editor: unknown page %q", name)
		}
		path = filepath.Join(w.ContentDir, "pages", name+".json")
	}
	rel, err := filepath.Rel(w.Root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("editor: target %q escapes the project root", target)
	}
	return path, nil
}

func (w Workspace) Read(target string) ([]byte, error) {
	path, err := w.TargetPath(target)
	if err != nil {
		return nil, err
	}
	return readFile(path)
}
