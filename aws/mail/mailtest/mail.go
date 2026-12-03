// Package mailtest captures email without contacting a server.
package mailtest

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/mail"
)

// Mailer buffers test messages in memory.
type Mailer struct {
	mu   sync.Mutex
	sent []mail.Email
}

// New constructs an empty mailer.
func New() *Mailer { return &Mailer{} }

// Send stores an independent copy of the message.
func (m *Mailer) Send(ctx context.Context, email mail.Email) (string, error) {
	if ctx == nil || len(email.To) == 0 {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, copyMail(email))
	return fmt.Sprint(len(m.sent)), nil
}

// Messages returns an independent snapshot of the sent messages.
func (m *Mailer) Messages() []mail.Email {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]mail.Email, len(m.sent))
	for i, message := range m.sent {
		out[i] = copyMail(message)
	}
	return out
}

func copyMail(email mail.Email) mail.Email {
	email.To = slices.Clone(email.To)
	email.CC = slices.Clone(email.CC)
	email.Attachments = slices.Clone(email.Attachments)
	for i := range email.Attachments {
		email.Attachments[i].Body = slices.Clone(email.Attachments[i].Body)
	}
	return email
}
