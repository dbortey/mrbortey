package contact

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
)

func Page(r *web.Request) *web.Response {
	return inertia.Render("Contact")
}

type StoreContact struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
	Website string `json:"website"`
}

func (f *StoreContact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreContact]()
	if err != nil {
		return web.Fail(err)
	}

	// Honeypot: real visitors never fill the hidden field. Pretend success.
	if form.Website != "" {
		return web.Back()
	}

	name := strings.Join(strings.Fields(form.Name), " ")

	if err := mail.To(mail.Addr("mrdbortey@gmail.com")).
		Send(r, mails.ContactMessage{Name: name, Email: form.Email, Message: form.Message}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Thank you! Your submission has been received.")

	return web.Back()
}
