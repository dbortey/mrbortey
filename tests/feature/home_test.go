package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomePageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("meta.title", "mrbortey").
		AssertPropCount("sections", 5).
		AssertProp("sections.0.type", "logos").
		AssertProp("sections.1.type", "hero").
		AssertProp("sections.1.visible", true).
		AssertProp("sections.1.content.heading", "David bortey. creates designs").
		AssertPropCount("sections.1.content.skills", 3).
		AssertProp("sections.2.type", "tickers").
		AssertProp("sections.3.type", "tech-pills").
		AssertProp("sections.4.type", "contact-cards").
		AssertProp("site.contact.whatsappTel", "0552166517")
}
