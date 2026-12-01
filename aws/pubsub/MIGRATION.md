# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/clients/sns.BulkSMSResult` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente` | `pubsub.Publisher` for application dependencies. |
| `aws/pkg/clients/sns.Cliente.CheckPhoneNumberOptedOut` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.CreatePlatformApplication` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.CreatePlatformEndpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.CreateSubscription` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.CreateTopic` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.DeleteEndpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.DeletePlatformApplication` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.DeleteSubscription` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.DeleteTopic` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.EnableLogging` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.GetEndpointAttributes` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.GetSMSAttributes` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.GetTopics` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.ListEndpointsByPlatformApplication` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.ListOptedOutPhoneNumbers` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.ListPlatformApplications` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.OptInPhoneNumber` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.PublishJSON` | `pubsub.Publish` through the neutral port. |
| `aws/pkg/clients/sns.Cliente.PublishMessage` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.PublishToEndpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.SendBulkSMS` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.SendSMS` | `pubsub.SMS` through the neutral port. |
| `aws/pkg/clients/sns.Cliente.SetEndpointAttributes` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Cliente.SetSMSAttributes` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Config` | `pubsub.Config` plus independent core session settings. |
| `aws/pkg/clients/sns.DefaultTimeout` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Endpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrCreatePlatformApp` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrCreatePlatformEndpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrCreateTopic` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrDeleteEndpoint` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrDeleteTopic` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrInvalidInput` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrListTopics` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrPublication` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrSMSFailed` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.ErrSubscription` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.NewClient` | `pubsub.New` with a shared core session. |
| `aws/pkg/clients/sns.PlatformApplication` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Publisher` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.PushNotifier` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.SMSResult` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.SMSSender` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.Service` | `pubsub.Publisher` for application dependencies. |
| `aws/pkg/clients/sns.SubscriptionManager` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/sns.TopicManager` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
