package mails

import (
	"context"

	"go.laravel.com/mail"
)

type ContactMessage struct {
	Name    string
	Email   string
	Message string
}

func (m ContactMessage) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "New project inquiry from " + m.Name,
		ReplyTo: []mail.Address{mail.Addr(m.Email, m.Name)},
		View:    "mails.contact",
		Data: map[string]any{
			"name":    m.Name,
			"email":   m.Email,
			"message": m.Message,
		},
	}
}
