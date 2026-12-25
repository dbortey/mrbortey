package mails

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	if s.Host == "" || s.Port <= 0 {
		return errors.New("mails: SMTP host and port are required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	recipients := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, recipient := range group {
			recipients = append(recipients, recipient.Email)
		}
	}
	if len(recipients) == 0 {
		return errors.New("mails: email has no recipients")
	}

	address := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: s.Host}
	conn, err := s.dial(ctx, address, tlsConfig)
	if err != nil {
		return fmt.Errorf("mails: connect to SMTP %s: %w", address, err)
	}

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("mails: start SMTP session with %s: %w", s.Host, err)
	}
	defer client.Close()

	if s.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("mails: start TLS with %s: %w", s.Host, err)
			}
		} else if s.Username != "" {
			return errors.New("mails: SMTP server does not support STARTTLS")
		}
	}

	if s.Username != "" {
		auth := smtp.PlainAuth("", s.Username, s.Password, s.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("mails: authenticate with %s: %w", s.Host, err)
		}
	}

	if err := client.Mail(email.From.Email); err != nil {
		return fmt.Errorf("mails: MAIL FROM rejected by %s: %w", s.Host, err)
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("mails: RCPT TO %s rejected by %s: %w", recipient, s.Host, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("mails: DATA rejected by %s: %w", s.Host, err)
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return fmt.Errorf("mails: write message to %s: %w", s.Host, err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("mails: finish message to %s: %w", s.Host, err)
	}

	return client.Quit()
}

func (s SMTP) dial(ctx context.Context, address string, tlsConfig *tls.Config) (net.Conn, error) {
	if s.Port == 465 {
		dialer := tls.Dialer{Config: tlsConfig}
		return dialer.DialContext(ctx, "tcp", address)
	}
	dialer := net.Dialer{Timeout: 10 * time.Second}
	return dialer.DialContext(ctx, "tcp", address)
}
