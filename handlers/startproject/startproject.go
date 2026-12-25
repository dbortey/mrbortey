package startproject

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
)

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func projects() []Option {
	return []Option{
		{Value: "website", Label: "Website"},
		{Value: "branding", Label: "Branding"},
		{Value: "front-end-only", Label: "Front-end Only"},
		{Value: "wordpress", Label: "Wordpress"},
		{Value: "mobile-app", Label: "Mobile App"},
		{Value: "user-interface-design", Label: "User interface Design"},
	}
}

func budgets() []Option {
	return []Option{
		{Value: "less-than-$200", Label: "less than $200"},
		{Value: "$200 - $1,000", Label: "$200 - $1,000"},
		{Value: "$1,000 - $10,000", Label: "$1,000 - $10,000"},
		{Value: "more-than-$10,000", Label: "More than $10,000"},
	}
}

func timelines() []Option {
	return []Option{
		{Value: "1-week", Label: "1 Week"},
		{Value: "1-month", Label: "1 Month"},
		{Value: "3-months", Label: "3 Months"},
		{Value: "employment", Label: "Employment"},
	}
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("StartProject", inertia.Props{
		"projects":  projects(),
		"budgets":   budgets(),
		"timelines": timelines(),
	})
}

type NewProject struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Business    string `json:"business"`
	Project     string `json:"project"`
	Budget      string `json:"budget"`
	Timeline    string `json:"timeline"`
	Description string `json:"description"`
	Website     string `json:"website"`
}

func (f *NewProject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.Business, rule.Required, rule.Max(160)),
		rule.Field(&f.Project, rule.Required, rule.In("website", "branding", "front-end-only", "wordpress", "mobile-app", "user-interface-design")),
		rule.Field(&f.Budget, rule.Required, rule.In("less-than-$200", "$200 - $1,000", "$1,000 - $10,000", "more-than-$10,000")),
		rule.Field(&f.Timeline, rule.Required, rule.In("1-week", "1-month", "3-months", "employment")),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewProject]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Website != "" {
		return web.Back()
	}

	inquiry := mails.ProjectInquiry{
		Name:        strings.Join(strings.Fields(form.Name), " "),
		Email:       form.Email,
		Phone:       strings.Join(strings.Fields(form.Phone), " "),
		Business:    strings.Join(strings.Fields(form.Business), " "),
		Project:     form.Project,
		Budget:      form.Budget,
		Timeline:    form.Timeline,
		Description: form.Description,
	}

	if err := mail.To(mail.Addr(mails.Recipient)).Send(r, inquiry); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
