package mails

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
)

func TestSMTPSendsRenderedEmailToEveryEnvelopeRecipient(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	type capture struct {
		recipients []string
		message    string
		err        error
	}
	done := make(chan capture, 1)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- capture{err: err}
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

		reader := bufio.NewReader(conn)
		write := func(line string) error {
			_, err := conn.Write([]byte(line + "\r\n"))
			return err
		}

		if err := write("220 localhost ESMTP"); err != nil {
			done <- capture{err: err}
			return
		}

		var recipients []string
		var message strings.Builder
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				done <- capture{err: err}
				return
			}
			line = strings.TrimRight(line, "\r\n")
			upper := strings.ToUpper(line)

			switch {
			case strings.HasPrefix(upper, "EHLO"):
				err = write("250-localhost\r\n250 PIPELINING")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				err = write("250 OK")
			case strings.HasPrefix(upper, "RCPT TO:"):
				recipients = append(recipients, strings.Trim(strings.TrimSpace(line[len("RCPT TO:"):]), "<>"))
				err = write("250 OK")
			case upper == "DATA":
				if err = write("354 End data with <CR><LF>.<CR><LF>"); err != nil {
					done <- capture{err: err}
					return
				}
				for {
					dataLine, err := reader.ReadString('\n')
					if err != nil {
						done <- capture{err: err}
						return
					}
					if dataLine == ".\r\n" || dataLine == ".\n" {
						break
					}
					message.WriteString(dataLine)
				}
				err = write("250 OK queued")
			case upper == "QUIT":
				_ = write("221 Bye")
				done <- capture{recipients: recipients, message: message.String()}
				return
			default:
				err = write("250 OK")
			}
			if err != nil {
				done <- capture{err: err}
				return
			}
		}
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	err = SMTP{Host: "127.0.0.1", Port: port}.Send(context.Background(), &mail.Email{
		ID:      "test-message",
		From:    mail.Addr("jane@example.com", "Jane Doe"),
		To:      []mail.Address{mail.Addr("ops@example.com")},
		CC:      []mail.Address{mail.Addr("cc@example.com")},
		BCC:     []mail.Address{mail.Addr("bcc@example.com")},
		Subject: "Test subject",
		HTML:    "<p>Hello from the site</p>",
		Text:    "Hello from the site",
	})
	if err != nil {
		t.Fatalf("Send returned an error: %v", err)
	}

	got := <-done
	if got.err != nil {
		t.Fatalf("fake SMTP server: %v", got.err)
	}
	for _, want := range []string{"ops@example.com", "cc@example.com", "bcc@example.com"} {
		found := false
		for _, recipient := range got.recipients {
			if recipient == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("recipient %s missing from envelope: %v", want, got.recipients)
		}
	}
	for _, want := range []string{"Subject: Test subject", "From: \"Jane Doe\" <jane@example.com>", "<p>Hello from the site</p>"} {
		if !strings.Contains(got.message, want) {
			t.Errorf("message missing %q:\n%s", want, got.message)
		}
	}
}

func TestSMTPRequiresHostAndPort(t *testing.T) {
	t.Parallel()

	if err := (SMTP{}).Send(context.Background(), &mail.Email{From: mail.Addr("jane@example.com")}); err == nil {
		t.Fatal("expected an error when SMTP host and port are missing")
	}
}
