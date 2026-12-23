package content

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"gopkg.in/yaml.v3"
)

type Project struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Year    string   `json:"year"`
	Role    []string `json:"role"`
	Tools   []string `json:"tools"`
	Cover   string   `json:"cover"`
	Summary string   `json:"summary"`
	Body    string   `json:"body"`
}

type frontMatter struct {
	Title   string   `yaml:"title"`
	Year    string   `yaml:"year"`
	Role    []string `yaml:"role"`
	Tools   []string `yaml:"tools"`
	Cover   string   `yaml:"cover"`
	Summary string   `yaml:"summary"`
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func dir() string {
	if d := os.Getenv("CONTENT_DIR"); d != "" {
		return d
	}
	if wd, err := os.Getwd(); err == nil {
		for {
			candidate := filepath.Join(wd, "content", "projects")
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				return candidate
			}
			parent := filepath.Dir(wd)
			if parent == wd {
				break
			}
			wd = parent
		}
	}
	return "content/projects"
}

func All() ([]Project, error) {
	entries, err := os.ReadDir(dir())
	if err != nil {
		return nil, err
	}

	projects := make([]Project, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		if !slugPattern.MatchString(slug) {
			continue
		}
		project, err := load(slug)
		if err != nil {
			continue
		}
		projects = append(projects, project)
	}

	sort.Slice(projects, func(i, j int) bool { return projects[i].Year > projects[j].Year })

	return projects, nil
}

func Find(slug string) (Project, bool) {
	if !slugPattern.MatchString(slug) {
		return Project{}, false
	}
	project, err := load(slug)
	if err != nil {
		return Project{}, false
	}
	return project, true
}

func load(slug string) (Project, error) {
	raw, err := os.ReadFile(filepath.Join(dir(), slug+".md"))
	if err != nil {
		return Project{}, err
	}

	fm, body, err := split(raw)
	if err != nil {
		return Project{}, err
	}

	var meta frontMatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Project{}, err
	}

	var rendered bytes.Buffer
	if err := goldmark.Convert(body, &rendered); err != nil {
		return Project{}, err
	}

	return Project{
		Slug:    slug,
		Title:   meta.Title,
		Year:    meta.Year,
		Role:    meta.Role,
		Tools:   meta.Tools,
		Cover:   meta.Cover,
		Summary: meta.Summary,
		Body:    rendered.String(),
	}, nil
}

func split(raw []byte) (fm, body []byte, err error) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, nil, errors.New("content: missing front matter")
	}

	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, nil, errors.New("content: unterminated front matter")
	}

	return []byte(rest[:end]), []byte(rest[end+len("\n---\n"):]), nil
}
