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
		AssertProp("skills.0.value", 93)
}
