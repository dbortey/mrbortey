package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/tests"
)

func validInquiry() url.Values {
	return url.Values{
		"name":        {"Jane Doe"},
		"email":       {"jane@example.com"},
		"phone":       {"030 1000 100"},
		"business":    {"Acme Studio"},
		"project":     {"website"},
		"budget":      {"$200 - $1,000"},
		"timeline":    {"1-month"},
		"description": {"A new marketing site."},
	}
}

func TestStartProjectPageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/start-project").
		AssertOK().
		AssertInertia("StartProject").
		AssertProp("meta.title", "Start Project – mrbortey").
		AssertPropCount("sections", 2).
		AssertProp("sections.0.type", "start-intro").
		AssertProp("sections.0.content.title", "Start A Project").
		AssertProp("sections.1.type", "start-form").
		AssertPropCount("sections.1.content.projects", 6).
		AssertProp("sections.1.content.projects.0.label", "Website").
		AssertPropCount("sections.1.content.budgets", 4).
		AssertPropCount("sections.1.content.timelines", 4)
}

func TestStartProjectSendsInquiry(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/start-project", validInquiry()).AssertRedirect("/")

	sent.AssertSent(func(m mails.ProjectInquiry, email *mail.Email) bool {
		return m.Name == "Jane Doe" &&
			m.Email == "jane@example.com" &&
			m.Phone == "030 1000 100" &&
			m.Business == "Acme Studio" &&
			m.Project == "website" &&
			m.Budget == "$200 - $1,000" &&
			m.Timeline == "1-month" &&
			m.Description == "A new marketing site."
	})
}

func TestStartProjectValidation(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/start-project", url.Values{
		"name": {""}, "email": {"not-an-email"}, "phone": {""}, "business": {""},
		"project": {""}, "budget": {""}, "timeline": {""},
	}).
		AssertRedirect("/").
		AssertInvalid("name").
		AssertInvalid("email").
		AssertInvalid("phone").
		AssertInvalid("business").
		AssertInvalid("project").
		AssertInvalid("budget").
		AssertInvalid("timeline")
}

func TestStartProjectRejectsUnknownOptions(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	values := validInquiry()
	values.Set("project", "bogus")
	values.Set("budget", "free")
	values.Set("timeline", "eventually")

	client.Post("/start-project", values).
		AssertRedirect("/").
		AssertInvalid("project").
		AssertInvalid("budget").
		AssertInvalid("timeline")
}

func TestStartProjectHoneypotBlocksBots(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	values := validInquiry()
	values.Set("website", "http://spam.example")

	client.Post("/start-project", values).AssertRedirect("/")

	sent.AssertNothingSent()
}

func TestStartProjectRejectsTooLongDescription(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	values := validInquiry()
	values.Set("description", strings.Repeat("a", 5001))

	client.Post("/start-project", values).
		AssertRedirect("/").
		AssertInvalid("description")
}

func TestStartProjectSanitizesNameHeaderInjection(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	values := validInquiry()
	values.Set("name", "Jane\r\nBcc: evil@example.com")

	client.Post("/start-project", values).AssertRedirect("/")

	sent.AssertSent(func(m mails.ProjectInquiry, email *mail.Email) bool {
		return !strings.ContainsAny(m.Name, "\r\n")
	})
}
