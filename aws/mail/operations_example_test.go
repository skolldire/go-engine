package mail_test

import (
	"context"
	"fmt"
	"text/template"

	"github.com/skolldire/go-engine/aws/mail"
	"github.com/skolldire/go-engine/aws/mail/mailtest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}

func ExampleClient_Send() {
	ctx := context.Background()
	m := mailtest.New()
	id, err := m.Send(ctx, mail.Email{To: []string{"buyer@example.com"}, Subject: "Ready", Text: "Your order is ready."})
	checkExample(err)
	fmt.Println(id)
	// Output: 1
}

func ExampleTemplates_Render() {
	templates := mail.Templates{Text: template.Must(template.New("body").Parse("Order {{.}}"))}
	email, err := templates.Render(mail.Email{}, 42)
	checkExample(err)
	fmt.Println(email.Text)
	// Output: Order 42
}
