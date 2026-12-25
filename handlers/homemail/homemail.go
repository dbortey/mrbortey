package homemail

import (
	"strings"

	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
)

type NewInquiry struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Website string `json:"website"`
}

func (f *NewInquiry) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInquiry]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Website != "" {
		return web.Back()
	}

	name := strings.Join(strings.Fields(form.Name), " ")
	if err := mail.To(mail.Addr(mails.Recipient)).
		Send(r, mails.HomeMessage{Name: name, Email: form.Email}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
