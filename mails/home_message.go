package mails

import (
	"context"

	"go.laravel.com/mail"
)

type HomeMessage struct {
	Name  string
	Email string
}

const Recipient = "mrdbortey@gmail.com"

func (m HomeMessage) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "New inquiry from " + m.Name,
		ReplyTo: []mail.Address{mail.Addr(m.Email, m.Name)},
		View:    "mails.home",
		Data: map[string]any{
			"name":  m.Name,
			"email": m.Email,
		},
	}
}
