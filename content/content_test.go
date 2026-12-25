package content_test

import (
	"testing"

	"app/content"
)

func TestFindRejectsUnknownAndInvalidSlugs(t *testing.T) {
	for _, slug := range []string{"../secret", "does-not-exist", "fish-afria", ""} {
		if _, ok := content.Find(slug); ok {
			t.Fatalf("slug %q must not resolve", slug)
		}
	}
}

func TestAllRetainsDisplayOrder(t *testing.T) {
	want := []string{"einheit", "my-escrow-africa", "melz-logistics", "kapitalpool", "fish-africa"}
	projects := content.All()

	if len(projects) != len(want) {
		t.Fatalf("expected %d projects, got %d", len(want), len(projects))
	}
	for i, slug := range want {
		if projects[i].Slug != slug {
			t.Fatalf("project %d: want %q, got %q", i, slug, projects[i].Slug)
		}
	}
}

func TestOtherReturnsFirstProjectsExcludingCurrent(t *testing.T) {
	related := content.Other("einheit", 2)
	if len(related) != 2 || related[0].Slug != "my-escrow-africa" || related[1].Slug != "melz-logistics" {
		t.Fatalf("unexpected related projects for einheit: %+v", related)
	}

	related = content.Other("melz-logistics", 2)
	if len(related) != 2 || related[0].Slug != "einheit" || related[1].Slug != "my-escrow-africa" {
		t.Fatalf("unexpected related projects for melz-logistics: %+v", related)
	}
}
