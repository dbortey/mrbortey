package content

import (
	"encoding/json"
	"sort"
	"strings"
)

type Preload struct {
	Pages  []string `json:"pages"`
	Images []string `json:"images"`
}

func (l *Loader) Preload() (Preload, error) {
	schema, err := l.Schema()
	if err != nil {
		return Preload{}, err
	}

	images := map[string]struct{}{}
	addImage := func(src string) {
		if src = strings.TrimSpace(src); src != "" {
			images[src] = struct{}{}
		}
	}

	for name := range schema.Pages {
		page, err := l.Page(name)
		if err != nil {
			return Preload{}, err
		}
		for _, section := range page.Sections {
			var value any
			if err := json.Unmarshal(section.Content, &value); err != nil {
				return Preload{}, err
			}
			collectImageSources(value, addImage)
		}
	}

	projects, err := l.Projects()
	if err != nil {
		return Preload{}, err
	}

	pages := make([]string, 0, 4+len(projects))
	pages = append(pages, "/", "/about", "/works", "/start-project")
	for _, project := range projects {
		pages = append(pages, "/works/"+project.Slug)
		addImage(project.Cover.Src)
		for _, image := range project.Showcase {
			addImage(image.Src)
		}
		for _, screenshot := range project.Screenshots {
			addImage(screenshot.Src)
		}
	}
	addImage("/images/start-success.gif")

	imageList := make([]string, 0, len(images))
	for src := range images {
		imageList = append(imageList, src)
	}
	sort.Strings(imageList)

	return Preload{Pages: pages, Images: imageList}, nil
}

func collectImageSources(value any, add func(string)) {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if key == "src" {
				if src, ok := child.(string); ok {
					add(src)
				}
			}
			collectImageSources(child, add)
		}
	case []any:
		for _, child := range v {
			collectImageSources(child, add)
		}
	}
}
