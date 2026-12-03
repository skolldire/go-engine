# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/clients/ssm.Config` | `secrets.Config` plus independent core session settings. |
| `aws/pkg/clients/ssm.DefaultTimeout` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.DeleteParametersResult` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ErrDeleteParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ErrGetParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ErrInvalidInput` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ErrParameterNotFound` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ErrPutParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.NewClient` | `secrets.New` with a shared core session. |
| `aws/pkg/clients/ssm.Parameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ParameterHistory` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ParameterTypeSecureString` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ParameterTypeString` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.ParameterTypeStringList` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.AddTagsToResource` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.DeleteParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.DeleteParameters` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.EnableLogging` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.GetParameter` | `secrets.Get` through the neutral port. |
| `aws/pkg/clients/ssm.SSMClient.GetParameterHistory` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.GetParameters` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.GetParametersByPath` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.ListTagsForResource` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.ParameterExists` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.PutParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.SSMClient.PutSecureParameter` | Use infrastructure for provisioning and administration. Advanced runtime operations remain available through Raw. |
| `aws/pkg/clients/ssm.Service` | `secrets.Secrets` for application dependencies. |
