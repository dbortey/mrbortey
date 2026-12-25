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

func TestHomeMailSendsMail(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/mail-me", url.Values{
		"name": {"Jane"}, "email": {"jane@example.com"},
	}).AssertRedirect("/")

	sent.AssertSent(func(m mails.HomeMessage, email *mail.Email) bool {
		return m.Name == "Jane" && m.Email == "jane@example.com"
	})
}

func TestHomeMailValidation(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/mail-me", url.Values{"name": {""}, "email": {"not-an-email"}}).
		AssertRedirect("/").
		AssertInvalid("name").
		AssertInvalid("email")
}

func TestHomeMailHoneypotBlocksBots(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/mail-me", url.Values{
		"name": {"Bot"}, "email": {"bot@example.com"}, "website": {"http://spam.example"},
	}).AssertRedirect("/")

	sent.AssertNothingSent()
}

func TestHomeMailSanitizesNameHeaderInjection(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/mail-me", url.Values{
		"name": {"Jane\r\nBcc: evil@example.com"}, "email": {"jane@example.com"},
	}).AssertRedirect("/")

	sent.AssertSent(func(m mails.HomeMessage, email *mail.Email) bool {
		return !strings.ContainsAny(m.Name, "\r\n")
	})
}
