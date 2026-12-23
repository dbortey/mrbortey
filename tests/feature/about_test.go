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
		AssertPropCount("testimonials", 3).
		AssertProp("links.0.label", "Linkedin")
}
