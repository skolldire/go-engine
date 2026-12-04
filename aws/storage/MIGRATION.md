# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/clients/s3.Config` | `storage.Config` plus independent core session settings. |
| `aws/pkg/clients/s3.DefaultTimeout` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.ErrDownloadFailed` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.ErrInvalidInput` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.ErrObjectNotFound` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.ErrUploadFailed` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.NewClient` | `storage.New` with a shared core session. |
| `aws/pkg/clients/s3.ObjectMetadata` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.S3Client` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.S3Client.CopyObject` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.S3Client.DeleteObject` | `storage.Delete` through the neutral port. |
| `aws/pkg/clients/s3.S3Client.EnableLogging` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.S3Client.GetObject` | Use `Client.Get` for bounded reads or `Client.Open` for streaming and byte ranges. |
| `aws/pkg/clients/s3.S3Client.GetPresignedPutURL` | Use `PresignPutURL` for a URL or `PresignUpload` and `ConfirmUpload` for size and SHA-256 checks. |
| `aws/pkg/clients/s3.S3Client.GetPresignedURL` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/s3.S3Client.HeadObject` | `storage.Exists` through the neutral port. |
| `aws/pkg/clients/s3.S3Client.ListObjects` | `storage.List` through the neutral port. |
| `aws/pkg/clients/s3.S3Client.PutObject` | `storage.Put` through the neutral port. |
| `aws/pkg/clients/s3.Service` | `storage.Storage` for application dependencies. |
| `aws/pkg/testutil.MockS3Client` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.AssertUploaded` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.CopyObject` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.DeleteObject` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.EnableLogging` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.GetObject` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.GetPresignedURL` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.HeadObject` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.ListObjects` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockS3Client.PutObject` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.NewMockS3Client` | Use `storagetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |

Multipart sessions from older builds must be restarted to enable SHA-256 per part. Save each successful PUT receipt for completion.

Replace `URLDescarga` with `PresignGetURL` and `URLSubida` with `PresignPutURL` in calls and custom implementations of `Storage`.

## v0.3.0

For verified uploads with a signed Content-Type, use
`PresignUploadWithOptions` and read the stored type with
`ConfirmUploadWithMetadata`. The original verified upload methods remain
available.
