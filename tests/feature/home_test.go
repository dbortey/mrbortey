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
		AssertPropCount("skills", 3).
		AssertProp("skills.0.label", "UI and UX").
		AssertProp("skills.0.value", 93).
		AssertPropCount("logos", 5).
		AssertPropCount("pills", 10).
		AssertProp("whatsappTel", "0552166517")
}
