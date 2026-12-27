package sitemap

import (
	"bytes"
	"encoding/xml"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/content"
	"app/seo"
)

type urlEntry struct {
	Loc string `xml:"loc"`
}

type urlSet struct {
	XMLName xml.Name   `xml:"urlset"`
	XMLNS   string     `xml:"xmlns,attr"`
	URLs    []urlEntry `xml:"url"`
}

func Show(r *web.Request) *web.Response {
	cfg := config.From(r)
	projects, err := content.New(filepath.Join(cfg.App.BasePath, "content")).Projects()
	if err != nil {
		return web.Fail(err)
	}

	base := seo.BaseURL(r)
	paths := []string{"/", "/about", "/works", "/start-project"}
	for _, project := range projects {
		paths = append(paths, "/works/"+project.Slug)
	}

	set := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: make([]urlEntry, 0, len(paths))}
	for _, path := range paths {
		set.URLs = append(set.URLs, urlEntry{Loc: base + path})
	}

	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")
	if err := encoder.Encode(set); err != nil {
		return web.Fail(err)
	}

	res := web.Text(buf.String())
	res.Header.Set("Content-Type", "application/xml; charset=utf-8")
	res.Header.Set("Cache-Control", "public, max-age=3600")
	return res
}
