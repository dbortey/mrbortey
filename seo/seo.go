package seo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/web"

	"app/content"
)

const SiteName = "mrbortey"

func HeadConfig() head.Config {
	return head.Config{
		Defaults: head.Head{
			TitleTemplate: "%s",
			SiteName:      SiteName,
			Type:          "website",
			Canonical:     head.CurrentURL(),
			Robots:        "index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1",
			TwitterCard:   "summary_large_image",
			Images: []head.Image{
				{
					URL:    "/images/Landing-Page.webp",
					Alt:    "David Bortey — designer and developer",
					Width:  2141,
					Height: 1267,
				},
			},
			ThemeColors: []head.ThemeColor{{Color: "#3b0764"}},
			Preloads: []head.Preload{
				{Href: "/fonts/inter-latin.woff2", As: "font", Type: "font/woff2"},
				{Href: "/fonts/coda-400.woff2", As: "font", Type: "font/woff2"},
				{Href: "/fonts/coda-800.woff2", As: "font", Type: "font/woff2"},
			},
		},
		Errors: func(status int) head.Head {
			description := "Something went wrong while loading this page."
			if status == http.StatusNotFound {
				description = "The page you requested could not be found on David Bortey's portfolio."
			}
			return head.Head{
				Title:         fmt.Sprintf("%d – %s", status, SiteName),
				TitleTemplate: "%s",
				Description:   description,
				Robots:        "noindex, follow",
			}
		},
	}
}

func BaseURL(r *web.Request) string {
	if base := strings.TrimRight(strings.TrimSpace(config.From(r).App.URL), "/"); base != "" {
		return base
	}
	return strings.TrimRight(r.Root(), "/")
}

func ApplyPage(r *web.Request, page content.Page) {
	description := strings.TrimSpace(page.Meta.Description)
	head.Merge(r, head.Head{
		Title:         page.Meta.Title,
		TitleTemplate: "%s",
		Description:   description,
		Schemas: []head.Schema{
			jsonld.WebPage{
				Name:        page.Meta.Title,
				Description: description,
				URL:         absoluteURL(r, r.URL.Path),
			},
		},
	})
}

func ApplyWork(r *web.Request, project content.Project) {
	description := excerpt(project.TLDR.Text, 160)
	title := project.Title + " – " + SiteName
	url := absoluteURL(r, "/works/"+project.Slug)
	base := requestBaseURL(r)
	image := absoluteURL(r, project.Cover.Src)

	head.Merge(r, head.Head{
		Title:         title,
		TitleTemplate: "%s",
		Description:   description,
		Type:          "article",
		Images: []head.Image{
			{URL: project.Cover.Src, Alt: project.Title + " case study", Width: 1802, Height: 937},
		},
		Schemas: []head.Schema{
			jsonld.WebPage{
				Name:        title,
				Description: description,
				URL:         url,
			},
			jsonld.Thing{
				"@type":       "CreativeWork",
				"name":        project.Title,
				"description": description,
				"url":         url,
				"image":       image,
				"creator": map[string]any{
					"@type": "Person",
					"name":  "David Bortey",
					"url":   base,
				},
			},
			jsonld.Breadcrumbs{
				{Name: "Home", URL: base + "/"},
				{Name: "Works", URL: base + "/works"},
				{Name: project.Title, URL: url},
			},
		},
	})
}

func MergeSiteSchemas(r *web.Request, loader *content.Loader) {
	base := requestBaseURL(r)
	person := jsonld.Thing{
		"@type": "Person",
		"name":  "David Bortey",
		"url":   base + "/",
		"image": base + "/images/profile-shot.webp",
	}
	if home, err := loader.Page("home"); err == nil {
		if description := strings.TrimSpace(home.Meta.Description); description != "" {
			person["description"] = description
		}
		if role, topics := homeProfile(home); role != "" || len(topics) > 0 {
			if role != "" {
				person["jobTitle"] = role
			}
			if len(topics) > 0 {
				person["knowsAbout"] = topics
			}
		}
	}
	if links := socialLinks(loader); len(links) > 0 {
		person["sameAs"] = links
	}

	head.Merge(r, head.Head{
		Schemas: []head.Schema{
			person,
			jsonld.WebSite{
				Name: SiteName,
				URL:  base + "/",
			},
		},
	})
}

func homeProfile(page content.Page) (string, []string) {
	var hero struct {
		Skills []struct {
			Label string `json:"label"`
		} `json:"skills"`
		Profile struct {
			Role string `json:"role"`
		} `json:"profile"`
	}
	var tickers struct {
		Services []string `json:"services"`
	}
	for _, section := range page.Sections {
		if !section.Visible {
			continue
		}
		switch section.Type {
		case "hero":
			_ = json.Unmarshal(section.Content, &hero)
		case "tickers":
			_ = json.Unmarshal(section.Content, &tickers)
		}
	}

	seen := map[string]bool{}
	topics := make([]string, 0, len(hero.Skills)+len(tickers.Services))
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			return
		}
		seen[value] = true
		topics = append(topics, value)
	}
	for _, skill := range hero.Skills {
		add(skill.Label)
	}
	for _, service := range tickers.Services {
		add(service)
	}

	return strings.TrimSpace(hero.Profile.Role), topics
}

func absoluteURL(r *web.Request, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return requestBaseURL(r) + path
}

func requestBaseURL(r *web.Request) string {
	return strings.TrimRight(r.Root(), "/")
}

func excerpt(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	cut := string(runes[:limit])
	if index := strings.LastIndex(cut, " "); index > 0 {
		cut = cut[:index]
	}
	return strings.TrimRight(cut, ".,;: ") + "…"
}

func socialLinks(loader *content.Loader) []string {
	page, err := loader.Page("about")
	if err != nil {
		return nil
	}
	for _, section := range page.Sections {
		if section.Type != "socials" {
			continue
		}
		var body struct {
			Cards []struct {
				Href string `json:"href"`
			} `json:"cards"`
		}
		if err := json.Unmarshal(section.Content, &body); err != nil {
			return nil
		}
		var links []string
		for _, card := range body.Cards {
			href := strings.TrimSpace(card.Href)
			if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
				if index := strings.Index(href, "?"); index >= 0 {
					href = href[:index]
				}
				links = append(links, href)
			}
		}
		return links
	}
	return nil
}
