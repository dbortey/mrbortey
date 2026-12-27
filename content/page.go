package content

import (
	"encoding/json"
	"fmt"
	"path/filepath"
)

type PageMeta struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type Section struct {
	Type    string          `json:"type"`
	Variant string          `json:"variant,omitempty"`
	Visible bool            `json:"visible"`
	Content json.RawMessage `json:"content"`
}

type Page struct {
	Meta     PageMeta  `json:"meta"`
	Sections []Section `json:"sections"`
}

func (l *Loader) Page(name string) (Page, error) {
	if !namePattern.MatchString(name) {
		return Page{}, fmt.Errorf("content: invalid page name %q", name)
	}
	var raw struct {
		Meta     PageMeta `json:"meta"`
		Sections []struct {
			Type    string          `json:"type"`
			Variant string          `json:"variant,omitempty"`
			Visible *bool           `json:"visible"`
			Content json.RawMessage `json:"content"`
		} `json:"sections"`
	}
	if err := l.read(filepath.ToSlash(filepath.Join("pages", name+".json")), &raw); err != nil {
		return Page{}, err
	}
	page := Page{Meta: raw.Meta, Sections: make([]Section, 0, len(raw.Sections))}
	for _, s := range raw.Sections {
		visible := s.Visible == nil || *s.Visible
		page.Sections = append(page.Sections, Section{
			Type:    s.Type,
			Variant: s.Variant,
			Visible: visible,
			Content: s.Content,
		})
	}
	return page, nil
}
