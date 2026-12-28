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
		AssertProp("meta.title", "Works – mrbortey").
		AssertPropCount("projects", 5).
		AssertProp("projects.0.slug", "einheit").
		AssertProp("projects.0.title", "Einheit").
		AssertProp("projects.0.cover", "/images/works/einheit.webp").
		AssertProp("projects.4.slug", "fish-africa")
}

func TestUnknownSlugIs404(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/does-not-exist").AssertNotFound()
	client.Get("/works/..%2Fsecret").AssertNotFound()
}

func TestWorksShowRendersProjectAndRelated(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/einheit").
		AssertOK().
		AssertInertia("Works/Show").
		AssertProp("project.slug", "einheit").
		AssertProp("project.title", "Einheit").
		AssertProp("project.cover.src", "/images/works/einheit.webp").
		AssertProp("template.goalsLabel", "Goals").
		AssertProp("project.role", "Designer").
		AssertProp("project.siteUrl", "https://einheit.co/").
		AssertPropCount("project.goals", 3).
		AssertPropCount("project.process", 1).
		AssertPropCount("project.screenshots", 1).
		AssertPropCount("project.deliverables", 4).
		AssertPropCount("related", 2).
		AssertProp("related.0.slug", "my-escrow-africa")
}

func TestWorksShowDropsDuplicateProcessCard(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/kapitalpool").
		AssertOK().
		AssertInertia("Works/Show").
		AssertPropCount("project.process", 7).
		AssertPropCount("project.screenshots", 3).
		AssertPropCount("related", 2).
		AssertProp("related.0.slug", "einheit")
}

func TestWorksShowExposesTemplateFields(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/melz-logistics").
		AssertOK().
		AssertInertia("Works/Show").
		AssertProp("project.showcase.0.src", "/images/works/melz-logistics.webp").
		AssertPropCount("project.showcase", 1).
		AssertProp("project.stats.0.value", "89%").
		AssertProp("project.stats.0.label", "Conversion rate").
		AssertPropCount("project.stack", 2).
		AssertProp("project.stack.0", "Figma").
		AssertProp("template.detailsLabel", "Project Details").
		AssertProp("template.overviewLabel", "Overview & Goals").
		AssertProp("template.liveLabel", "Visit Live Site").
		AssertProp("template.figmaLabel", "View Figma").
		AssertProp("template.prevLabel", "Previous image").
		AssertProp("template.nextLabel", "Next image")
}
