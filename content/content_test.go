package content_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/content"
)

func load() *content.Loader { return content.New(".") }

func TestPreloadIncludesAllPagesAndImages(t *testing.T) {
	preload, err := load().Preload()
	if err != nil {
		t.Fatal(err)
	}
	if len(preload.Pages) != 9 {
		t.Fatalf("got %d preload pages: %v", len(preload.Pages), preload.Pages)
	}
	wantPages := []string{"/", "/about", "/works", "/start-project", "/works/einheit", "/works/fish-africa"}
	for _, want := range wantPages {
		found := false
		for _, page := range preload.Pages {
			if page == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("preload pages missing %q: %v", want, preload.Pages)
		}
	}
	for _, want := range []string{"/images/works/einheit.webp", "/images/works/screens/fish-africa-1.webp", "/images/start-success.gif"} {
		found := false
		for _, image := range preload.Images {
			if image == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("preload images missing %q", want)
		}
	}
}

func TestLoadsEmbeddedContentWhenDirectoryIsMissing(t *testing.T) {
	loader := content.New(filepath.Join(t.TempDir(), "missing"))

	page, err := loader.Page("home")
	if err != nil {
		t.Fatal(err)
	}
	if page.Meta.Title != "mrbortey" {
		t.Fatalf("page title %q", page.Meta.Title)
	}

	site, err := loader.Site()
	if err != nil {
		t.Fatal(err)
	}
	if len(site.Nav) != 4 {
		t.Fatalf("got %d nav items", len(site.Nav))
	}
}

func TestLoadsSiteNavAndContact(t *testing.T) {
	site, err := load().Site()
	if err != nil {
		t.Fatal(err)
	}
	if len(site.Nav) != 4 || site.Nav[0].Label != "Home" || site.Nav[3].Href != "/start-project" {
		t.Fatalf("unexpected nav: %+v", site.Nav)
	}
	if site.Contact.WhatsAppTel != "0552166517" {
		t.Fatalf("contact: %+v", site.Contact)
	}
}

func TestLoadsHomeSectionsInOrder(t *testing.T) {
	page, err := load().Page("home")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"logos", "hero", "tickers", "tech-pills", "contact-cards"}
	if len(page.Sections) != len(want) {
		t.Fatalf("got %d sections", len(page.Sections))
	}
	for i, typ := range want {
		if page.Sections[i].Type != typ || !page.Sections[i].Visible {
			t.Fatalf("section %d: %+v", i, page.Sections[i])
		}
	}
	if page.Meta.Title != "mrbortey" {
		t.Fatalf("meta title %q", page.Meta.Title)
	}

	var hero struct {
		Heading string `json:"heading"`
		Skills  []struct {
			Label string `json:"label"`
			Value int    `json:"value"`
		} `json:"skills"`
	}
	if err := json.Unmarshal(page.Sections[1].Content, &hero); err != nil {
		t.Fatal(err)
	}
	if hero.Heading != "David bortey. creates designs" || len(hero.Skills) != 3 || hero.Skills[0].Value != 93 {
		t.Fatalf("unexpected hero: %+v", hero)
	}
}

func TestVisibleDefaultsTrueWhenOmitted(t *testing.T) {
	dir := t.TempDir()
	pages := filepath.Join(dir, "pages")
	if err := os.MkdirAll(pages, 0o755); err != nil {
		t.Fatal(err)
	}
	fixture := `{"meta":{"title":"x"},"sections":[{"type":"hero","content":{}},{"type":"logos","visible":false,"content":{}}]}`
	if err := os.WriteFile(filepath.Join(pages, "home.json"), []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	page, err := content.New(dir).Page("home")
	if err != nil {
		t.Fatal(err)
	}
	if !page.Sections[0].Visible || page.Sections[1].Visible {
		t.Fatalf("unexpected visibility: %+v", page.Sections)
	}
}

func TestPageRejectsBadNames(t *testing.T) {
	for _, name := range []string{"../secret", "pages/home", "Home", "", "a/b"} {
		if _, err := load().Page(name); err == nil {
			t.Fatalf("page %q must not load", name)
		}
	}
}

func TestEverySchemaPageLoadsWithMatchingSections(t *testing.T) {
	schema, err := load().Schema()
	if err != nil {
		t.Fatal(err)
	}
	for name, pageSchema := range schema.Pages {
		page, err := load().Page(name)
		if err != nil {
			t.Fatalf("page %q: %v", name, err)
		}
		if len(page.Sections) != len(pageSchema.Sections) {
			t.Fatalf("page %q: got %d sections, schema lists %d", name, len(page.Sections), len(pageSchema.Sections))
		}
		for i, sectionSchema := range pageSchema.Sections {
			if page.Sections[i].Type != sectionSchema.Type {
				t.Fatalf("page %q section %d: got %q, schema lists %q", name, i, page.Sections[i].Type, sectionSchema.Type)
			}
		}
	}
}

func TestProjectsKeepFileOrder(t *testing.T) {
	projects, err := load().Projects()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"einheit", "my-escrow-africa", "melz-logistics", "kapitalpool", "fish-africa"}
	if len(projects) != len(want) {
		t.Fatalf("got %d projects", len(projects))
	}
	for i, slug := range want {
		if projects[i].Slug != slug {
			t.Fatalf("project %d: want %q, got %q", i, slug, projects[i].Slug)
		}
	}
	if projects[0].Cover.Src != "/images/works/einheit.webp" {
		t.Fatalf("cover: %+v", projects[0].Cover)
	}
}

func TestFindRejectsUnknownAndInvalidSlugs(t *testing.T) {
	for _, slug := range []string{"../secret", "does-not-exist", "fish-afria", ""} {
		if _, ok := load().Find(slug); ok {
			t.Fatalf("slug %q must not resolve", slug)
		}
	}
}

func TestOtherReturnsFirstProjectsExcludingCurrent(t *testing.T) {
	related := load().Other("einheit", 2)
	if len(related) != 2 || related[0].Slug != "my-escrow-africa" || related[1].Slug != "melz-logistics" {
		t.Fatalf("unexpected related projects for einheit: %+v", related)
	}

	related = load().Other("melz-logistics", 2)
	if len(related) != 2 || related[0].Slug != "einheit" || related[1].Slug != "my-escrow-africa" {
		t.Fatalf("unexpected related projects for melz-logistics: %+v", related)
	}
}

func TestSchemaListsPagesSectionsAndTokens(t *testing.T) {
	schema, err := load().Schema()
	if err != nil {
		t.Fatal(err)
	}
	if schema.Version != 1 {
		t.Fatalf("version: %d", schema.Version)
	}
	home := schema.Pages["home"]
	if len(home.Sections) != 5 || home.Sections[0].Type != "logos" || home.Sections[0].Slot != "top" {
		t.Fatalf("home schema: %+v", home.Sections)
	}
	if len(home.Slots) != 3 {
		t.Fatalf("home slots: %+v", home.Slots)
	}
	if schema.Tokens.File != "resources/css/app.css" || len(schema.Tokens.Groups) == 0 {
		t.Fatalf("tokens schema: %+v", schema.Tokens)
	}
	foundFont := false
	for _, group := range schema.Tokens.Groups {
		for _, token := range group.Tokens {
			if token.Name == "--m-font-base" && token.Kind == "font-family" && len(token.Options) > 0 {
				foundFont = true
			}
		}
	}
	if !foundFont {
		t.Fatal("font token with options not found in schema")
	}
	if len(schema.Works.Fields) == 0 {
		t.Fatal("works fields missing from schema")
	}
}
