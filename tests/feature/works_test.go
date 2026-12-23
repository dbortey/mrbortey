package feature_test

import (
	"testing"

	"app/tests"
)

func TestWorksIndexListsProjects(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works").
		AssertOK().
		AssertInertia("Works/Index").
		AssertPropCount("projects", 1)
}

func TestUnknownSlugIs404(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/does-not-exist").AssertNotFound()
	client.Get("/works/..%2Fsecret").AssertNotFound()
}
