package llms

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/content"
	"app/seo"
)

func Show(r *web.Request) *web.Response {
	body, err := renderOverview(r)
	if err != nil {
		return web.Fail(err)
	}
	return textResponse(body)
}

func Full(r *web.Request) *web.Response {
	body, err := renderFull(r)
	if err != nil {
		return web.Fail(err)
	}
	return textResponse(body)
}

func textResponse(body string) *web.Response {
	res := web.Text(body)
	res.Header.Set("Content-Type", "text/plain; charset=utf-8")
	res.Header.Set("Cache-Control", "public, max-age=3600")
	return res
}

func renderOverview(r *web.Request) (string, error) {
	loader := loader(r)
	site, err := loader.Site()
	if err != nil {
		return "", err
	}
	pages, err := loadPages(loader)
	if err != nil {
		return "", err
	}
	projects, err := loader.Projects()
	if err != nil {
		return "", err
	}

	base := seo.BaseURL(r)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n> %s\n\n## Pages\n\n", seo.SiteName, pages["home"].Meta.Description)
	descriptions := map[string]string{
		"/":              pages["home"].Meta.Description,
		"/about":         pages["about"].Meta.Description,
		"/works":         pages["works"].Meta.Description,
		"/start-project": pages["start-project"].Meta.Description,
	}
	for _, item := range site.Nav {
		fmt.Fprintf(&b, "- [%s](%s%s): %s\n", item.Label, base, item.Href, descriptions[item.Href])
	}

	b.WriteString("\n## Selected work\n\n")
	for _, project := range projects {
		fmt.Fprintf(&b, "- [%s](%s/works/%s): %s — %s\n", project.Title, base, project.Slug, project.Role, projectSummary(project))
	}

	b.WriteString("\n## Resources\n\n")
	fmt.Fprintf(&b, "- [Full content](%s/llms-full.txt)\n", base)
	fmt.Fprintf(&b, "- [Sitemap](%s/sitemap.xml)\n", base)
	fmt.Fprintf(&b, "- [Robots](%s/robots.txt)\n", base)

	if site.Contact.WhatsApp != "" || site.Contact.WhatsAppTel != "" {
		b.WriteString("\n## Contact\n\n")
		if site.Contact.WhatsApp != "" {
			fmt.Fprintf(&b, "- WhatsApp: %s\n", site.Contact.WhatsApp)
		}
		if site.Contact.WhatsAppTel != "" {
			fmt.Fprintf(&b, "- WhatsApp link: tel:%s\n", site.Contact.WhatsAppTel)
		}
	}

	return b.String(), nil
}

func renderFull(r *web.Request) (string, error) {
	loader := loader(r)
	site, err := loader.Site()
	if err != nil {
		return "", err
	}
	pages, err := loadPages(loader)
	if err != nil {
		return "", err
	}
	projects, err := loader.Projects()
	if err != nil {
		return "", err
	}

	base := seo.BaseURL(r)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — Full Content\n\n> %s\n\n%s/\n", seo.SiteName, pages["home"].Meta.Description, base)

	writeHome(&b, pages["home"], site)
	writeAbout(&b, pages["about"], site)
	writeWorks(&b, pages["works"], projects, site, base)
	writeStart(&b, pages["start-project"], site, base)

	if site.Contact.WhatsApp != "" || site.Contact.WhatsAppTel != "" {
		b.WriteString("\n## Contact\n\n")
		if site.Contact.WhatsApp != "" {
			fmt.Fprintf(&b, "- WhatsApp: %s\n", site.Contact.WhatsApp)
		}
		if site.Contact.WhatsAppTel != "" {
			fmt.Fprintf(&b, "- WhatsApp link: tel:%s\n", site.Contact.WhatsAppTel)
		}
	}

	return b.String(), nil
}

func writeHome(b *strings.Builder, page content.Page, site content.Site) {
	fmt.Fprintf(b, "\n## %s\n\n", navLabel(site, "/"))
	var hero struct {
		Heading string `json:"heading"`
		Lede    string `json:"lede"`
		Skills  []struct {
			Label string `json:"label"`
			Value int    `json:"value"`
		} `json:"skills"`
		Profile struct {
			Role  string `json:"role"`
			Badge string `json:"badge"`
		} `json:"profile"`
	}
	if decodeSection(page, "hero", &hero) {
		if hero.Heading != "" {
			fmt.Fprintf(b, "### %s\n\n", hero.Heading)
		}
		if hero.Lede != "" {
			fmt.Fprintf(b, "%s\n\n", hero.Lede)
		}
		if hero.Profile.Role != "" {
			fmt.Fprintf(b, "- Role: %s", hero.Profile.Role)
			if hero.Profile.Badge != "" {
				fmt.Fprintf(b, " (%s)", hero.Profile.Badge)
			}
			b.WriteString("\n")
		}
		if len(hero.Skills) > 0 {
			parts := make([]string, 0, len(hero.Skills))
			for _, skill := range hero.Skills {
				parts = append(parts, fmt.Sprintf("%s (%d%%)", skill.Label, skill.Value))
			}
			fmt.Fprintf(b, "- Skills: %s\n", strings.Join(parts, ", "))
		}
		b.WriteString("\n")
	}

	var tickers struct {
		Services []string `json:"services"`
		Words    []string `json:"words"`
	}
	if decodeSection(page, "tickers", &tickers) {
		if len(tickers.Services) > 0 {
			fmt.Fprintf(b, "- Services: %s\n", strings.Join(tickers.Services, ", "))
		}
		if len(tickers.Words) > 0 {
			fmt.Fprintf(b, "- Tools: %s\n", strings.Join(tickers.Words, ", "))
		}
		b.WriteString("\n")
	}
}

func writeAbout(b *strings.Builder, page content.Page, site content.Site) {
	fmt.Fprintf(b, "## %s\n\n", navLabel(site, "/about"))

	var bio struct {
		Heading    string `json:"heading"`
		Paragraphs []struct {
			Lead string `json:"lead"`
			Text string `json:"text"`
		} `json:"paragraphs"`
	}
	if decodeSection(page, "bio", &bio) {
		if bio.Heading != "" {
			fmt.Fprintf(b, "### %s\n\n", bio.Heading)
		}
		for _, paragraph := range bio.Paragraphs {
			line := strings.TrimSpace(paragraph.Lead)
			text := strings.TrimSpace(paragraph.Text)
			if line != "" && text != "" {
				line += " " + text
			} else if text != "" {
				line = text
			}
			if line != "" {
				fmt.Fprintf(b, "%s\n\n", line)
			}
		}
	}

	var testimonials struct {
		Title string `json:"title"`
		Items []struct {
			Quote  []string `json:"quote"`
			Author string   `json:"author"`
			Role   string   `json:"role"`
		} `json:"items"`
	}
	if decodeSection(page, "testimonials", &testimonials) {
		if testimonials.Title != "" {
			fmt.Fprintf(b, "### %s\n\n", testimonials.Title)
		}
		for _, item := range testimonials.Items {
			quote := strings.Join(item.Quote, " ")
			author := strings.TrimSpace(item.Author)
			role := strings.TrimSpace(item.Role)
			if author != "" && role != "" {
				author += " (" + role + ")"
			}
			if quote != "" {
				fmt.Fprintf(b, "- %s: %s\n", author, quote)
			}
		}
		b.WriteString("\n")
	}

	var expertise struct {
		Title string `json:"title"`
		Icons []struct {
			Icon struct {
				Alt string `json:"alt"`
			} `json:"icon"`
		} `json:"icons"`
	}
	if decodeSection(page, "expertise", &expertise) {
		parts := make([]string, 0, len(expertise.Icons))
		for _, item := range expertise.Icons {
			if alt := strings.TrimSpace(item.Icon.Alt); alt != "" {
				parts = append(parts, alt)
			}
		}
		if len(parts) > 0 {
			if expertise.Title != "" {
				fmt.Fprintf(b, "### %s\n\n", expertise.Title)
			}
			fmt.Fprintf(b, "%s\n\n", strings.Join(parts, ", "))
		}
	}

	var life struct {
		Cards []struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"cards"`
	}
	if decodeSection(page, "life", &life) {
		for _, card := range life.Cards {
			if card.Title != "" {
				fmt.Fprintf(b, "### %s\n\n", card.Title)
			}
			if card.Body != "" {
				fmt.Fprintf(b, "%s\n\n", card.Body)
			}
		}
	}

	var socials struct {
		Title string `json:"title"`
		Cards []struct {
			Label string `json:"label"`
			Value string `json:"value"`
			Href  string `json:"href"`
		} `json:"cards"`
	}
	if decodeSection(page, "socials", &socials) {
		if socials.Title != "" {
			fmt.Fprintf(b, "### %s\n\n", socials.Title)
		}
		for _, card := range socials.Cards {
			fmt.Fprintf(b, "- %s: %s (%s)\n", card.Label, card.Value, card.Href)
		}
		b.WriteString("\n")
	}
}

func writeWorks(b *strings.Builder, page content.Page, projects []content.Project, site content.Site, base string) {
	fmt.Fprintf(b, "## %s\n\n%s\n\n", navLabel(site, "/works"), page.Meta.Description)
	for _, project := range projects {
		fmt.Fprintf(b, "### %s\n\n", project.Title)
		fmt.Fprintf(b, "- Page: %s/works/%s\n", base, project.Slug)
		if project.SiteURL != "" {
			fmt.Fprintf(b, "- Live site: [%s](%s)\n", project.SiteLabel, project.SiteURL)
		}
		if project.Role != "" {
			fmt.Fprintf(b, "- Role: %s\n", project.Role)
		}
		if project.RoleText != "" {
			fmt.Fprintf(b, "- Role summary: %s\n", project.RoleText)
		}
		if project.TLDR.Text != "" {
			fmt.Fprintf(b, "- TL;DR: %s\n", projectSummary(project))
		}
		if len(project.Goals) > 0 {
			b.WriteString("- Goals:\n")
			for _, goal := range project.Goals {
				fmt.Fprintf(b, "  - %s\n", goal)
			}
		}
		if len(project.Process) > 0 {
			b.WriteString("- How it went:\n")
			for _, paragraph := range project.Process {
				text := strings.TrimSpace(paragraph.Emphasis)
				body := strings.TrimSpace(paragraph.Text)
				if text != "" && body != "" {
					text += " — " + body
				} else if body != "" {
					text = body
				}
				if text != "" {
					fmt.Fprintf(b, "  - %s\n", text)
				}
			}
		}
		if len(project.Deliverables) > 0 {
			b.WriteString("- Deliverables:\n")
			for _, item := range project.Deliverables {
				fmt.Fprintf(b, "  - %s\n", item)
			}
		}
		if project.Cover.Src != "" {
			fmt.Fprintf(b, "- Cover image: %s%s\n", base, project.Cover.Src)
		}
		if len(project.Screenshots) > 0 {
			b.WriteString("- Screenshots:\n")
			for _, shot := range project.Screenshots {
				fmt.Fprintf(b, "  - %s%s\n", base, shot.Src)
			}
		}
		b.WriteString("\n")
	}
}

func writeStart(b *strings.Builder, page content.Page, site content.Site, base string) {
	fmt.Fprintf(b, "## %s\n\n%s\n\n", navLabel(site, "/start-project"), page.Meta.Description)
	var intro struct {
		Title string `json:"title"`
	}
	if decodeSection(page, "start-intro", &intro) && intro.Title != "" {
		fmt.Fprintf(b, "### %s\n\n", intro.Title)
	}
	fmt.Fprintf(b, "- Project form: %s/start-project\n", base)
	var form struct {
		Projects []struct {
			Label string `json:"label"`
		} `json:"projects"`
		Budgets []struct {
			Label string `json:"label"`
		} `json:"budgets"`
		Timelines []struct {
			Label string `json:"label"`
		} `json:"timelines"`
	}
	if decodeSection(page, "start-form", &form) {
		if labels := labels(form.Projects); len(labels) > 0 {
			fmt.Fprintf(b, "- Project types: %s\n", strings.Join(labels, ", "))
		}
		if labels := labels(form.Budgets); len(labels) > 0 {
			fmt.Fprintf(b, "- Budget ranges: %s\n", strings.Join(labels, ", "))
		}
		if labels := labels(form.Timelines); len(labels) > 0 {
			fmt.Fprintf(b, "- Timelines: %s\n", strings.Join(labels, ", "))
		}
	}
	b.WriteString("\n")
}

func labels(items []struct {
	Label string `json:"label"`
}) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if label := strings.TrimSpace(item.Label); label != "" {
			out = append(out, label)
		}
	}
	return out
}

func projectSummary(project content.Project) string {
	emphasis := strings.TrimSpace(project.TLDR.Emphasis)
	text := strings.TrimSpace(project.TLDR.Text)
	if emphasis != "" && text != "" {
		return emphasis + " — " + text
	}
	if text != "" {
		return text
	}
	return emphasis
}

func navLabel(site content.Site, href string) string {
	for _, item := range site.Nav {
		if item.Href == href {
			return item.Label
		}
	}
	return href
}

func loader(r *web.Request) *content.Loader {
	return content.New(filepath.Join(config.From(r).App.BasePath, "content"))
}

func loadPages(loader *content.Loader) (map[string]content.Page, error) {
	out := make(map[string]content.Page, 4)
	for _, name := range []string{"home", "about", "works", "start-project"} {
		page, err := loader.Page(name)
		if err != nil {
			return nil, err
		}
		out[name] = page
	}
	return out, nil
}

func decodeSection(page content.Page, kind string, target any) bool {
	for _, section := range page.Sections {
		if !section.Visible || section.Type != kind {
			continue
		}
		return json.Unmarshal(section.Content, target) == nil
	}
	return false
}
