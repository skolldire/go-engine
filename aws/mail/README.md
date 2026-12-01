# aws/mail

```go
sender, err := mail.New(session, mail.Config{From: "orders@example.com"}, mail.Dependencies{})
if err != nil { return err }
_, err = sender.Send(ctx, mail.Email{To: []string{"buyer@example.com"}, Subject: "Order ready", Text: "Ready"})
```

Verify the sender in SES before using the module. The optional Templates helper uses Go text and HTML templates. Email supports text and HTML bodies, CC addresses and named attachments.

Use `mailtest` to exercise the port without AWS.
