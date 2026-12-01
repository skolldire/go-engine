package mail

import (
	"bytes"
	htmltemplate "html/template"
	texttemplate "text/template"
)

// Templates renders optional HTML and text bodies using Go templates.
type Templates struct {
	HTML *htmltemplate.Template
	Text *texttemplate.Template
}

// Render returns a copy of the email with rendered bodies.
func (t Templates) Render(email Email, data any) (Email, error) {
	var output bytes.Buffer
	if t.HTML != nil {
		if err := t.HTML.Execute(&output, data); err != nil {
			return Email{}, err
		}
		email.HTML = output.String()
		output.Reset()
	}
	if t.Text != nil {
		if err := t.Text.Execute(&output, data); err != nil {
			return Email{}, err
		}
		email.Text = output.String()
	}
	return email, nil
}
