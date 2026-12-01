# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/clients/ses.Attachment` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.BulkSendResult` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.Config` | Construct `mail.New` with a shared session and inject its port. |
| `aws/pkg/clients/ses.DefaultTimeout` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.EmailAddress` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.EmailMessage` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.ErrInvalidAddress` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.ErrInvalidInput` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.ErrSendEmail` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.NewClient` | Construct `mail.New` with a shared session and inject its port. |
| `aws/pkg/clients/ses.RecipientResult` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.DeleteVerifiedEmailAddress` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.EnableLogging` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.GetSendQuota` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.GetSendStatistics` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.ListVerifiedEmailAddresses` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.SendBulkEmail` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SESClient.SendEmail` | Use `mail.Send` through the Go port. |
| `aws/pkg/clients/ses.SESClient.SendRawEmail` | Use `mail.Send` through the Go port. |
| `aws/pkg/clients/ses.SESClient.VerifyEmailAddress` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SendDataPoint` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SendEmailResult` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.SendQuota` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/ses.Service` | Construct `mail.New` with a shared session and inject its port. |
