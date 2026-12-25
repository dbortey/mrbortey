package mails

import (
	"context"

	"go.laravel.com/mail"
)

type ProjectInquiry struct {
	Name        string
	Email       string
	Phone       string
	Business    string
	Project     string
	Budget      string
	Timeline    string
	Description string
}

func (m ProjectInquiry) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "New project inquiry from " + m.Name,
		ReplyTo: []mail.Address{mail.Addr(m.Email, m.Name)},
		View:    "mails.start_project",
		Data: map[string]any{
			"name":        m.Name,
			"email":       m.Email,
			"phone":       m.Phone,
			"business":    m.Business,
			"project":     m.Project,
			"budget":      m.Budget,
			"timeline":    m.Timeline,
			"description": m.Description,
		},
	}
}
