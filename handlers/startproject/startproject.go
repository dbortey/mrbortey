package startproject

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/content"
	"app/mails"
	"app/seo"
)

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func loader(r *web.Request) *content.Loader {
	return content.New(filepath.Join(config.From(r).App.BasePath, "content"))
}

func Show(r *web.Request) *web.Response {
	page, err := loader(r).Page("start-project")
	if err != nil {
		return web.Fail(err)
	}
	seo.ApplyPage(r, page)
	return inertia.Render("StartProject", inertia.Props{"meta": page.Meta, "sections": page.Sections})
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
		rule.Field(&f.Project, rule.Required),
		rule.Field(&f.Budget, rule.Required),
		rule.Field(&f.Timeline, rule.Required),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

type formContent struct {
	Projects  []Option `json:"projects"`
	Budgets   []Option `json:"budgets"`
	Timelines []Option `json:"timelines"`
}

func options(r *web.Request) (formContent, error) {
	page, err := loader(r).Page("start-project")
	if err != nil {
		return formContent{}, err
	}
	for _, section := range page.Sections {
		if section.Type != "start-form" {
			continue
		}
		var content formContent
		if err := json.Unmarshal(section.Content, &content); err != nil {
			return formContent{}, err
		}
		return content, nil
	}
	return formContent{}, errors.New("startproject: start-form section is missing")
}

func allowed(options []Option, value string) bool {
	for _, option := range options {
		if option.Value == value {
			return true
		}
	}
	return false
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewProject]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Website != "" {
		return web.Back()
	}

	available, err := options(r)
	if err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	if !allowed(available.Projects, form.Project) {
		invalid.Add("project", "Select a project type.")
	}
	if !allowed(available.Budgets, form.Budget) {
		invalid.Add("budget", "Select a budget.")
	}
	if !allowed(available.Timelines, form.Timeline) {
		invalid.Add("timeline", "Select a timeline.")
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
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
