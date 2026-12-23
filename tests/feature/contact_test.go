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

func TestContactPageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/contact").AssertOK().AssertInertia("Contact")
}

func TestContactFormSendsMail(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/contact", url.Values{
		"name": {"Jane"}, "email": {"jane@example.com"}, "message": {"Hello there"},
	}).AssertRedirect("/")

	sent.AssertSent(func(m mails.ContactMessage, email *mail.Email) bool {
		return m.Email == "jane@example.com" && m.Message == "Hello there"
	})
}

func TestContactFormValidation(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/contact", url.Values{"name": {""}, "email": {"not-an-email"}, "message": {""}}).
		AssertRedirect("/").
		AssertInvalid("name").
		AssertInvalid("email").
		AssertInvalid("message")
}

func TestContactRejectsHeaderInjection(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/contact", url.Values{
		"name": {"Jane"}, "email": {"jane@example.com\r\nBcc: evil@example.com"}, "message": {"Hi"},
	}).AssertRedirect("/").AssertInvalid("email")
}

func TestContactHoneypotBlocksBots(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/contact", url.Values{
		"name": {"Bot"}, "email": {"bot@example.com"}, "message": {"spam"}, "website": {"http://spam.example"},
	}).AssertRedirect("/")

	sent.AssertNothingSent()
}

func TestContactSanitizesNameHeaderInjection(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/contact", url.Values{
		"name": {"Jane\r\nBcc: evil@example.com"}, "email": {"jane@example.com"}, "message": {"Hi"},
	}).AssertRedirect("/")

	sent.AssertSent(func(m mails.ContactMessage, email *mail.Email) bool {
		return !strings.ContainsAny(m.Name, "\r\n")
	})
}

