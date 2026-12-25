package feature_test

import (
	"testing"

	"app/tests"
)

func TestAboutPageRendersSections(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertProp("meta.title", "About – mrbortey").
		AssertPropCount("sections", 5).
		AssertProp("sections.0.type", "bio").
		AssertProp("sections.0.content.heading", "Some Context").
		AssertPropCount("sections.0.content.paragraphs", 3).
		AssertProp("sections.1.type", "testimonials").
		AssertProp("sections.1.content.title", "Testimonials").
		AssertPropCount("sections.1.content.items", 2).
		AssertProp("sections.1.content.items.0.author", "Fredrick").
		AssertProp("sections.2.type", "expertise").
		AssertPropCount("sections.2.content.icons", 7).
		AssertProp("sections.3.type", "life").
		AssertPropCount("sections.3.content.cards", 2).
		AssertProp("sections.4.type", "socials").
		AssertProp("sections.4.content.title", "Online").
		AssertPropCount("sections.4.content.cards", 3).
		AssertProp("sections.4.content.cards.1.label", "Linkedin")
}
