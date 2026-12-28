package editor_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/content"
	"app/editor"
)

func realSchema(t *testing.T) content.Schema {
	t.Helper()
	schema, err := content.New(filepath.Join("..", "content")).Schema()
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestValidateAcceptsRepositoryContent(t *testing.T) {
	schema := realSchema(t)
	for name := range schema.Pages {
		raw, err := os.ReadFile(filepath.Join("..", "content", "pages", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := editor.ValidateDocument(schema, "page-"+name, raw); err != nil {
			t.Fatalf("page-%s: %v", name, err)
		}
	}
	for target, file := range map[string]string{"site": "site.json", "works": "works.json"} {
		raw, err := os.ReadFile(filepath.Join("..", "content", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := editor.ValidateDocument(schema, target, raw); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
	}
}

func miniSchema() content.Schema {
	min := 0.0
	max := 100.0
	return content.Schema{
		Pages: map[string]content.PageSchema{
			"home": {
				Sections: []content.SectionSchema{
					{
						Type:     "hero",
						Variants: []string{"default"},
						Fields: []content.FieldSchema{
							{Key: "heading", Kind: "text"},
							{
								Key:  "skills",
								Kind: "list",
								Item: &content.FieldItem{Fields: []content.FieldSchema{
									{Key: "label", Kind: "text"},
									{Key: "value", Kind: "number", Min: &min, Max: &max},
								}},
							},
							{Key: "tldr", Kind: "highlight-paragraph"},
							{Key: "photo", Kind: "image", Focal: true},
							{Key: "shots", Kind: "list", Item: &content.FieldItem{Kind: "image", Dims: true}},
						},
					},
				},
			},
		},
	}
}

func homeDoc(sections string) []byte {
	return []byte(`{"meta":{"title":"Home"},"sections":[` + sections + `]}`)
}

func TestValidateAcceptsValidPage(t *testing.T) {
	doc := homeDoc(`{
		"type": "hero", "variant": "default", "visible": true,
		"content": {
			"heading": "Hi",
			"skills": [{"label": "UI", "value": 93}],
			"tldr": {"text": "a 90% rate", "emphasis": "90%"},
			"photo": {"src": "/a.png", "focalX": 50, "focalY": 50},
			"shots": [{"src": "/s.png", "width": 10, "height": 20}],
			"unknownKey": {"kept": true}
		}
	}`)
	if err := editor.ValidateDocument(miniSchema(), "page-home", doc); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsInvalidPages(t *testing.T) {
	cases := map[string]string{
		"unknown section type":     `{"type":"nope","visible":true,"content":{}}`,
		"variant not defined":      `{"type":"hero","variant":"wide","visible":true,"content":{}}`,
		"visible missing":          `{"type":"hero","content":{}}`,
		"non numeric skill value":  `{"type":"hero","visible":true,"content":{"skills":[{"label":"UI","value":"high"}]}}`,
		"skill value out of range": `{"type":"hero","visible":true,"content":{"skills":[{"label":"UI","value":101}]}}`,
		"emphasis not substring":   `{"type":"hero","visible":true,"content":{"tldr":{"text":"hello","emphasis":"world"}}}`,
		"focal needs both axes":    `{"type":"hero","visible":true,"content":{"photo":{"src":"/a.png","focalX":10}}}`,
		"focal out of range":       `{"type":"hero","visible":true,"content":{"photo":{"src":"/a.png","focalX":10,"focalY":200}}}`,
		"image without src":        `{"type":"hero","visible":true,"content":{"photo":{"src":""}}}`,
		"screenshot without dims":  `{"type":"hero","visible":true,"content":{"shots":[{"src":"/s.png"}]}}`,
		"content not an object":    `{"type":"hero","visible":true,"content":[]}`,
	}
	for name, section := range cases {
		if err := editor.ValidateDocument(miniSchema(), "page-home", homeDoc(section)); err == nil {
			t.Fatalf("%s: expected validation error", name)
		}
	}
}

func TestValidateRejectsUnknownPageAndBadJSON(t *testing.T) {
	if err := editor.ValidateDocument(miniSchema(), "page-about", []byte(`{"sections":[]}`)); err == nil {
		t.Fatal("unknown page must fail")
	}
	if err := editor.ValidateDocument(miniSchema(), "page-home", []byte(`{`)); err == nil {
		t.Fatal("invalid JSON must fail")
	}
}

func TestValidateWorks(t *testing.T) {
	valid := []byte(`[{"slug":"einheit","title":"Einheit","cover":{"src":"/images/a.webp"},"showcase":[{"src":"/images/h.webp","width":10,"height":10}],"stats":[{"value":"90%","label":"Conversion rate"}],"stack":["Figma"],"screenshots":[{"src":"/images/s.webp","width":10,"height":10}]}]`)
	if err := editor.ValidateDocument(miniSchema(), "works", valid); err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"not an array":          `{"slug":"einheit"}`,
		"bad slug":              `[{"slug":"../secret","title":"X","cover":{"src":"/a.webp"}}]`,
		"duplicate slug":        `[{"slug":"a","title":"A","cover":{"src":"/a.webp"}},{"slug":"a","title":"B","cover":{"src":"/b.webp"}}]`,
		"empty title":           `[{"slug":"a","title":"","cover":{"src":"/a.webp"}}]`,
		"cover without src":     `[{"slug":"a","title":"A","cover":{}}]`,
		"showcase without src":  `[{"slug":"a","title":"A","cover":{"src":"/a.webp"},"showcase":[{"src":"","width":10,"height":10}]}]`,
		"showcase without dims": `[{"slug":"a","title":"A","cover":{"src":"/a.webp"},"showcase":[{"src":"/h.webp","width":10}]}]`,
		"shot without dims":     `[{"slug":"a","title":"A","cover":{"src":"/a.webp"},"screenshots":[{"src":"/s.webp","width":10}]}]`,
	}
	for name, doc := range cases {
		if err := editor.ValidateDocument(miniSchema(), "works", []byte(doc)); err == nil {
			t.Fatalf("%s: expected validation error", name)
		}
	}
}

func TestValidateSite(t *testing.T) {
	valid := []byte(`{"nav":[{"label":"Home","href":"/"}],"contact":{"whatsapp":"1","whatsappTel":"2"}}`)
	if err := editor.ValidateDocument(miniSchema(), "site", valid); err != nil {
		t.Fatal(err)
	}
	bad := []byte(`{"nav":[{"label":"","href":"/"},{"label":"X","href":"javascript:alert(1)"}]}`)
	err := editor.ValidateDocument(miniSchema(), "site", bad)
	if err == nil {
		t.Fatal("invalid nav must fail")
	}
	if !strings.Contains(err.Error(), "nav[0].label") {
		t.Fatalf("error %q should name the first offending field", err)
	}
}
