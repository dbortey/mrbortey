package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"app/content"
)

var documentSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidateDocument checks a raw JSON document against the site schema for the
// target before it is saved. Unknown keys are allowed so fields the editor does
// not expose round-trip untouched.
func ValidateDocument(schema content.Schema, target string, raw []byte) error {
	if !json.Valid(raw) {
		return errors.New("document is not valid JSON")
	}
	switch {
	case target == "site":
		return validateSite(raw)
	case target == "works":
		return validateWorks(raw)
	case strings.HasPrefix(target, "page-"):
		name := strings.TrimPrefix(target, "page-")
		pageSchema, ok := schema.Pages[name]
		if !ok {
			return fmt.Errorf("unknown page %q", name)
		}
		return validatePage(pageSchema, raw)
	}
	return fmt.Errorf("unsupported target %q", target)
}

func validateSite(raw []byte) error {
	var site struct {
		Nav []struct {
			Label string `json:"label"`
			Href  string `json:"href"`
		} `json:"nav"`
	}
	if err := json.Unmarshal(raw, &site); err != nil {
		return fmt.Errorf("site must be an object: %v", err)
	}
	for i, item := range site.Nav {
		path := fmt.Sprintf("nav[%d]", i)
		if strings.TrimSpace(item.Label) == "" {
			return fmt.Errorf("%s.label must not be empty", path)
		}
		if !isLink(item.Href) {
			return fmt.Errorf("%s.href must start with / or http(s)://", path)
		}
	}
	return nil
}

func validateWorks(raw []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		return errors.New("works must be a JSON array")
	}
	var projects []struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
		Cover struct {
			Src string `json:"src"`
		} `json:"cover"`
		Showcase []struct {
			Src    string   `json:"src"`
			Width  *float64 `json:"width"`
			Height *float64 `json:"height"`
		} `json:"showcase"`
		Screenshots []struct {
			Src    string   `json:"src"`
			Width  *float64 `json:"width"`
			Height *float64 `json:"height"`
		} `json:"screenshots"`
	}
	if err := json.Unmarshal(raw, &projects); err != nil {
		return fmt.Errorf("works: %v", err)
	}
	seen := map[string]bool{}
	for i, project := range projects {
		path := fmt.Sprintf("works[%d]", i)
		if !documentSlugPattern.MatchString(project.Slug) {
			return fmt.Errorf("%s.slug must be lowercase words separated by dashes", path)
		}
		if seen[project.Slug] {
			return fmt.Errorf("%s.slug %q is duplicated", path, project.Slug)
		}
		seen[project.Slug] = true
		if strings.TrimSpace(project.Title) == "" {
			return fmt.Errorf("%s.title must not be empty", path)
		}
		if strings.TrimSpace(project.Cover.Src) == "" {
			return fmt.Errorf("%s.cover.src must not be empty", path)
		}
		for j, image := range project.Showcase {
			imagePath := fmt.Sprintf("%s.showcase[%d]", path, j)
			if strings.TrimSpace(image.Src) == "" {
				return fmt.Errorf("%s.src must not be empty", imagePath)
			}
			if image.Width == nil || *image.Width <= 0 || image.Height == nil || *image.Height <= 0 {
				return fmt.Errorf("%s must have positive width and height", imagePath)
			}
		}
		for j, shot := range project.Screenshots {
			shotPath := fmt.Sprintf("%s.screenshots[%d]", path, j)
			if strings.TrimSpace(shot.Src) == "" {
				return fmt.Errorf("%s.src must not be empty", shotPath)
			}
			if shot.Width == nil || *shot.Width <= 0 || shot.Height == nil || *shot.Height <= 0 {
				return fmt.Errorf("%s must have positive width and height", shotPath)
			}
		}
	}
	return nil
}

func validatePage(pageSchema content.PageSchema, raw []byte) error {
	var page struct {
		Sections []struct {
			Type    string          `json:"type"`
			Variant string          `json:"variant"`
			Visible *bool           `json:"visible"`
			Content json.RawMessage `json:"content"`
		} `json:"sections"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		return fmt.Errorf("page must be an object: %v", err)
	}
	definitions := map[string]content.SectionSchema{}
	for _, definition := range pageSchema.Sections {
		definitions[definition.Type] = definition
	}
	for i, section := range page.Sections {
		path := fmt.Sprintf("sections[%d]", i)
		definition, ok := definitions[section.Type]
		if !ok {
			return fmt.Errorf("%s.type %q is not defined for this page", path, section.Type)
		}
		if section.Variant != "" && !containsString(definition.Variants, section.Variant) {
			return fmt.Errorf("%s.variant %q is not one of the defined variants", path, section.Variant)
		}
		if section.Visible == nil {
			return fmt.Errorf("%s.visible must be a boolean", path)
		}
		if err := validateFields(definition.Fields, section.Content, path+".content"); err != nil {
			return err
		}
	}
	return nil
}

func validateFields(fields []content.FieldSchema, raw json.RawMessage, path string) error {
	if len(raw) == 0 {
		return fmt.Errorf("%s must be an object", path)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return fmt.Errorf("%s must be an object", path)
	}
	for _, field := range fields {
		value, ok := object[field.Key]
		if !ok {
			continue
		}
		if err := validateField(field, value, path+"."+field.Key); err != nil {
			return err
		}
	}
	return nil
}

func validateField(field content.FieldSchema, raw json.RawMessage, path string) error {
	switch field.Kind {
	case "text", "textarea":
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("%s must be a string", path)
		}
		return nil
	case "url":
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("%s must be a string", path)
		}
		if s != "" && !isLink(s) {
			return fmt.Errorf("%s must start with /, http(s)://, tel: or mailto:", path)
		}
		return nil
	case "number":
		var n float64
		if err := json.Unmarshal(raw, &n); err != nil {
			return fmt.Errorf("%s must be a number", path)
		}
		if field.Min != nil && n < *field.Min {
			return fmt.Errorf("%s must be at least %v", path, *field.Min)
		}
		if field.Max != nil && n > *field.Max {
			return fmt.Errorf("%s must be at most %v", path, *field.Max)
		}
		return nil
	case "boolean":
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return fmt.Errorf("%s must be a boolean", path)
		}
		return nil
	case "select":
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("%s must be a string", path)
		}
		if len(field.Options) > 0 && !hasOption(field.Options, s) {
			return fmt.Errorf("%s must be one of the options", path)
		}
		return nil
	case "highlight-paragraph":
		return validateHighlightParagraph(raw, path)
	case "image":
		return validateImage(field.Focal, field.Dims, raw, path)
	case "group":
		return validateFields(field.Fields, raw, path)
	case "list":
		return validateList(field.Item, raw, path)
	default:
		return fmt.Errorf("%s has unknown field kind %q", path, field.Kind)
	}
}

func validateHighlightParagraph(raw json.RawMessage, path string) error {
	var paragraph struct {
		Text     string `json:"text"`
		Emphasis string `json:"emphasis"`
	}
	if err := json.Unmarshal(raw, &paragraph); err != nil {
		return fmt.Errorf("%s must be an object with text and emphasis", path)
	}
	if paragraph.Emphasis != "" && !strings.Contains(paragraph.Text, paragraph.Emphasis) {
		return fmt.Errorf("%s.emphasis must be a substring of text", path)
	}
	return nil
}

func validateList(item *content.FieldItem, raw json.RawMessage, path string) error {
	if item == nil {
		return fmt.Errorf("%s has no item schema", path)
	}
	var elements []json.RawMessage
	if err := json.Unmarshal(raw, &elements); err != nil {
		return fmt.Errorf("%s must be an array", path)
	}
	for i, element := range elements {
		elementPath := fmt.Sprintf("%s[%d]", path, i)
		switch {
		case item.Kind == "string":
			var s string
			if err := json.Unmarshal(element, &s); err != nil {
				return fmt.Errorf("%s must be a string", elementPath)
			}
		case item.Kind == "image":
			if err := validateImage(item.Focal, item.Dims, element, elementPath); err != nil {
				return err
			}
		case item.Kind == "highlight-paragraph":
			if err := validateHighlightParagraph(element, elementPath); err != nil {
				return err
			}
		case len(item.Fields) > 0:
			if err := validateFields(item.Fields, element, elementPath); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s has unknown item kind %q", path, item.Kind)
		}
	}
	return nil
}

func validateImage(focal bool, dims bool, raw json.RawMessage, path string) error {
	var image struct {
		Src    string   `json:"src"`
		Alt    *string  `json:"alt"`
		FocalX *float64 `json:"focalX"`
		FocalY *float64 `json:"focalY"`
		Width  *float64 `json:"width"`
		Height *float64 `json:"height"`
	}
	if err := json.Unmarshal(raw, &image); err != nil {
		return fmt.Errorf("%s must be an image object", path)
	}
	if strings.TrimSpace(image.Src) == "" {
		return fmt.Errorf("%s.src must not be empty", path)
	}
	if (image.FocalX == nil) != (image.FocalY == nil) {
		return fmt.Errorf("%s needs both focalX and focalY", path)
	}
	if image.FocalX != nil {
		if !focal {
			return fmt.Errorf("%s does not support a focal point", path)
		}
		if *image.FocalX < 0 || *image.FocalX > 100 || *image.FocalY < 0 || *image.FocalY > 100 {
			return fmt.Errorf("%s focal point must be between 0 and 100", path)
		}
	}
	if dims && (image.Width == nil || image.Height == nil || *image.Width <= 0 || *image.Height <= 0) {
		return fmt.Errorf("%s must have positive width and height", path)
	}
	return nil
}

func isLink(value string) bool {
	for _, prefix := range []string{"/", "http://", "https://", "tel:", "mailto:"} {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func hasOption(options []content.FieldOption, want string) bool {
	for _, option := range options {
		if option.Value == want {
			return true
		}
	}
	return false
}
