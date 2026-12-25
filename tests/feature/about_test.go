package feature_test

import (
	"testing"

	"app/tests"
)

func TestAboutPageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertProp("heading", "Some Context").
		AssertPropCount("bio", 3).
		AssertPropCount("testimonials", 2).
		AssertProp("testimonials.0.author", "Fredrick").
		AssertPropCount("expertise", 7).
		AssertPropCount("life", 2).
		AssertPropCount("socials", 3).
		AssertProp("socials.1.label", "Linkedin")
}
