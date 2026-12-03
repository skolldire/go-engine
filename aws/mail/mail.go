// Package mail sends Go email values with AWS SES.
package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/skolldire/go-engine/aws/core"
)

const maxEmailBytes = 10 << 20

// Attachment contains one named file and its raw bytes.
type Attachment struct {
	Name string
	Body []byte
}

// Email contains recipient addresses, content and optional attachments.
type Email struct {
	To, CC              []string
	Subject, HTML, Text string
	Attachments         []Attachment
}

// Mailer sends application emails.
type Mailer interface {
	Send(context.Context, Email) (string, error)
}

// Config selects the verified sender and bounds encoded message size.
type Config struct {
	From     string `json:"from" mapstructure:"from"`
	MaxBytes int    `json:"max_bytes" mapstructure:"max_bytes"`
}

// ConfigError describes rejected mail settings.
type ConfigError = core.ConfigError

// DefaultConfig provides an encoded message size limit of 10 MiB.
func DefaultConfig() Config { return Config{MaxBytes: maxEmailBytes} }

// Validate checks the address and message size limit.
func (c Config) Validate() error {
	if _, err := address(c.From); err != nil {
		return &ConfigError{Field: "From", Reason: "must be a valid email address"}
	}
	if c.MaxBytes < 0 || c.MaxBytes > maxEmailBytes {
		return &ConfigError{Field: "MaxBytes", Reason: "must be between 0 and 10 MiB"}
	}
	return nil
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client sends mail through SES.
type Client struct {
	session *core.Session
	native  *ses.Client
	wrap    core.Middleware
	cfg     Config
}

// New constructs a client without sending a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxBytes == 0 {
		cfg.MaxBytes = DefaultConfig().MaxBytes
	}
	return &Client{session, ses.NewFromConfig(session.Raw()), deps.Wrap, cfg}, nil
}

// Raw returns the native SDK client.
func (c *Client) Raw() *ses.Client { return c.native }

// Send validates and encodes the message before contacting SES.
func (c *Client) Send(ctx context.Context, email Email) (string, error) {
	data, recipients, err := encode(c.cfg, email)
	if err != nil {
		return "", err
	}
	return core.Call(ctx, c.session, c.wrap, "send email", "", func(ctx context.Context) (string, error) {
		out, err := c.native.SendRawEmail(ctx, &ses.SendRawEmailInput{Destinations: recipients, RawMessage: &types.RawMessage{Data: data}})
		if err != nil {
			return "", err
		}
		return aws.ToString(out.MessageId), nil
	})
}

func address(value string) (*mail.Address, error) {
	if strings.ContainsAny(value, "\r\n") {
		return nil, core.ErrInvalidInput
	}
	return mail.ParseAddress(value)
}

func encode(cfg Config, msg Email) ([]byte, []string, error) {
	if len(msg.To) == 0 || len(msg.To)+len(msg.CC) > 50 || len(msg.Subject) > 512 ||
		strings.ContainsAny(msg.Subject, "\r\n") || msg.Text == "" && msg.HTML == "" {
		return nil, nil, &ConfigError{Field: "Email", Reason: "requires recipients, a valid subject and a body"}
	}
	size := len(msg.Text) + len(msg.HTML)
	for _, file := range msg.Attachments {
		if file.Name == "" || len(file.Name) > 255 || strings.ContainsAny(file.Name, "\r\n") || len(file.Body) > cfg.MaxBytes-size {
			return nil, nil, &ConfigError{Field: "Attachments", Reason: "contains an invalid name or exceeds the size limit"}
		}
		size += len(file.Body)
	}
	if size > cfg.MaxBytes {
		return nil, nil, &ConfigError{Field: "Body", Reason: "exceeds the size limit"}
	}
	from, _ := address(cfg.From) // Config is validated before encoding.
	var raw bytes.Buffer
	var recipients []string
	fmt.Fprintf(&raw, "From: %s\r\n", from.String())
	for _, group := range []struct {
		name      string
		addresses []string
	}{{"To", msg.To}, {"Cc", msg.CC}} {
		var addrs []string
		for _, input := range group.addresses {
			addr, err := address(input)
			if err != nil {
				return nil, nil, &ConfigError{Field: group.name, Reason: "contains an invalid address"}
			}
			recipients = append(recipients, addr.Address)
			addrs = append(addrs, addr.String())
		}
		if len(addrs) > 0 {
			fmt.Fprintf(&raw, "%s: %s\r\n", group.name, strings.Join(addrs, ",\r\n "))
		}
	}
	root := multipart.NewWriter(&raw)
	fmt.Fprintf(&raw, "Subject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=%q\r\n\r\n",
		mime.QEncoding.Encode("utf-8", msg.Subject), root.Boundary())
	body := root
	if msg.Text != "" && msg.HTML != "" {
		var alternative bytes.Buffer
		writer := multipart.NewWriter(&alternative)
		if err := writePart(writer, "text/plain; charset=utf-8", "", []byte(msg.Text)); err != nil {
			return nil, nil, err
		}
		if err := writePart(writer, "text/html; charset=utf-8", "", []byte(msg.HTML)); err != nil {
			return nil, nil, err
		}
		if err := writer.Close(); err != nil {
			return nil, nil, err
		}
		part, err := root.CreatePart(textproto.MIMEHeader{"Content-Type": []string{fmt.Sprintf("multipart/alternative; boundary=%q", writer.Boundary())}})
		if err != nil {
			return nil, nil, err
		}
		if _, err = part.Write(alternative.Bytes()); err != nil {
			return nil, nil, err
		}
	} else if msg.HTML != "" {
		if err := writePart(body, "text/html; charset=utf-8", "", []byte(msg.HTML)); err != nil {
			return nil, nil, err
		}
	} else {
		if err := writePart(body, "text/plain; charset=utf-8", "", []byte(msg.Text)); err != nil {
			return nil, nil, err
		}
	}
	for _, file := range msg.Attachments {
		kind := mime.TypeByExtension(filepath.Ext(file.Name))
		if kind == "" {
			kind = "application/octet-stream"
		}
		if err := writePart(root, kind, file.Name, file.Body); err != nil {
			return nil, nil, err
		}
	}
	if err := root.Close(); err != nil {
		return nil, nil, err
	}
	if raw.Len() > cfg.MaxBytes {
		return nil, nil, &ConfigError{Field: "Email", Reason: "encoded email exceeds the size limit"}
	}
	return raw.Bytes(), recipients, nil
}

func writePart(writer *multipart.Writer, kind, name string, body []byte) error {
	header := textproto.MIMEHeader{}
	header.Set("Content-Type", kind)
	header.Set("Content-Transfer-Encoding", "base64")
	if name != "" {
		header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	}
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	var line [78]byte
	for len(body) > 0 {
		n := min(len(body), 57)
		length := base64.StdEncoding.EncodedLen(n)
		base64.StdEncoding.Encode(line[:length], body[:n])
		line[length], line[length+1] = '\r', '\n'
		if _, err := part.Write(line[:length+2]); err != nil {
			return err
		}
		body = body[n:]
	}
	return nil
}
