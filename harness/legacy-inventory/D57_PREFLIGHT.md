# D57 — preflight por área

Estado inicial:587 filas PLANIFICADO. Desglose por ruta/capacidad: AWS238, NoSQL89, SQL76, mensajería45, gRPC40, builder44, telemetría11, resto44. Los nombres de áreas se usan solo para informar; modules.tsv sigue siendo el catálogo.

Revisión D56.1: no quedan métodos de cliente que simplemente reenvíen operaciones nativas como PLANIFICADO. Los métodos Error/Unwrap de errores son contratos de error, Ping/Close son health/lifecycle y presign es semántica conservada. Los siguientes tipos, constantes y providers siguen pendientes de decidir/implementar en su lote: listarlos no aprueba recrear DTOs o errores del SDK. D56.10 exige demostrar uso antes de trasladar una operación.

| Identificador pendiente | Motivo concreto / frontera pendiente |
|---|---|
| `aws/pkg/clients/cognito.AuthTokens` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.AuthenticateRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.Authenticator` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.Client` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/cognito.CognitoError` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.CognitoError.Error` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.CognitoError.Unwrap` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/cognito.ConfirmForgotPasswordRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.ConfirmSignUpRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/cognito.ErrClientNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrCodeExpired` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrForbidden` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidAccessToken` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidConfig` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidConfirmationCode` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidCredentials` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidEmail` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidMFACode` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidPhoneNumber` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrInvalidUsername` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrMFAAlreadyEnabled` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrMFACodeExpired` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrMFACodeMismatch` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrMFAConfigurationRequired` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrMissingRequiredField` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrPasswordSameAsPrevious` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrPasswordTooShort` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrPasswordTooWeak` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrServiceUnavailable` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrTimeout` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrTooManyRequests` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUnauthorized` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUnexpectedResponse` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUserAlreadyExists` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUserNotConfirmed` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUserNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ErrUserPoolNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.ForgotPasswordRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.GroupService` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.IsCognitoError` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.IsMFARequiredError` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.MFAChallengeRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.MFAChallengeType` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.MFAChallengeTypeSMS` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.MFAChallengeTypeSoftwareToken` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.MFAManager` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.MFARequiredError` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.MFARequiredError.Error` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/cognito.MFAStatus` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/cognito.PasswordManager` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.RefreshTokenRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.RegisterUserRequest` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.Registrar` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/cognito.SessionManager` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.SoftwareTokenAssociation` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.User` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatus` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusArchived` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusCompromised` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusConfirmed` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusForceChangePassword` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusResetRequired` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusUnconfirmed` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/cognito.UserStatusUnknown` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/s3.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/s3.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/s3.ErrDownloadFailed` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/s3.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/s3.ErrObjectNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/s3.ErrUploadFailed` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/s3.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/s3.ObjectMetadata` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/s3.S3Client` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/s3.S3Client.GetPresignedPutURL` | Presign de S3: semántica propia conservada por D56.1, pendiente del adaptador. |
| `aws/pkg/clients/s3.S3Client.GetPresignedURL` | Presign de S3: semántica propia conservada por D56.1, pendiente del adaptador. |
| `aws/pkg/clients/s3.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ses.Attachment` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.BulkSendResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/ses.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/ses.EmailAddress` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.EmailMessage` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.ErrInvalidAddress` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ses.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ses.ErrSendEmail` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ses.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ses.RecipientResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.SESClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ses.SendDataPoint` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.SendEmailResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.SendQuota` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ses.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/sns.BulkSMSResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.Cliente` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/sns.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/sns.Endpoint` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.ErrCreatePlatformApp` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrCreatePlatformEndpoint` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrCreateTopic` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrDeleteEndpoint` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrDeleteTopic` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrListTopics` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrPublication` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrSMSFailed` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.ErrSubscription` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sns.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/sns.PlatformApplication` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.Publisher` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.PushNotifier` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.SMSResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.SMSSender` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/sns.SubscriptionManager` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sns.TopicManager` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sqs.Cliente` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sqs.Cliente.ReceiveMessages` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/sqs.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/sqs.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/sqs.ErrCreateQueue` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrDeleteMessage` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrDeleteQueue` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrGetQueueURL` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrListQueues` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrReceiveMessages` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.ErrSendMessage` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/sqs.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/sqs.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ssm.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/ssm.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/clients/ssm.DeleteParametersResult` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.ErrDeleteParameter` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ssm.ErrGetParameter` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ssm.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ssm.ErrParameterNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ssm.ErrPutParameter` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/clients/ssm.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ssm.Parameter` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.ParameterHistory` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.ParameterTypeSecureString` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.ParameterTypeString` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.ParameterTypeStringList` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/clients/ssm.SSMClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/clients/ssm.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/database/dynamo.DefaultItemNotFoundMsg` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/database/dynamo.DefaultMaxBatchItems` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/database/dynamo.DefaultQueryLimit` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/database/dynamo.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `aws/pkg/database/dynamo.DynamoClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo.ErrBatchSizeExceed` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/database/dynamo.ErrInvalidKey` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/database/dynamo.ErrItemNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/database/dynamo.ErrMarshal` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/database/dynamo.ErrUnmarshal` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `aws/pkg/database/dynamo.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo/mock.NewService` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo/mock.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/database/dynamo/mock.Service.BatchGetItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.BatchWriteItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.DeleteItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.GetItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.PutItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.Query` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.Scan` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.TransactWriteItems` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/database/dynamo/mock.Service.UpdateItem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/testutil.MockS3Client.AssertUploaded` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.CopyObject` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.DeleteObject` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.GetObject` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.GetPresignedURL` | Presign de S3: semántica propia conservada por D56.1, pendiente del adaptador. |
| `aws/pkg/testutil.MockS3Client.HeadObject` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.ListObjects` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockS3Client.PutObject` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/testutil.MockSQSClient.CreateQueue` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.DeleteMessage` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.DeleteQueue` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.GetURLQueue` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.ListQueue` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.ReceiveMessages` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.SendJSON` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.MockSQSClient.SendMessage` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/pkg/testutil.NewMockS3Client` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/pkg/testutil.NewMockSQSClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `aws/preset.Options` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/preset.Providers` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `aws/provider/awsbase.Client` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Config` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.NewProvider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Provider.Close` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Provider.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Provider.Init` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Provider.Name` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/awsbase.Settings` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.Provider.Close` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.Provider.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.Provider.Init` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/cognito.Provider.Name` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/dynamo.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/dynamo.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/dynamo.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/dynamo.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/s3.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/s3.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/s3.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/s3.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ses.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ses.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ses.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ses.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sns.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sns.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sns.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sns.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sqs.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sqs.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sqs.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/sqs.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ssm.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ssm.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ssm.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `aws/provider/ssm.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/pkg/database/memcached.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/memcached/pkg/database/memcached.DefaultExpiration` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/memcached/pkg/database/memcached.DefaultMaxIdleConns` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/memcached/pkg/database/memcached.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/memcached/pkg/database/memcached.ErrConnection` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/memcached/pkg/database/memcached.ErrInvalidValue` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/memcached/pkg/database/memcached.ErrKeyNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/memcached/pkg/database/memcached.MemcachedClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Ping` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/memcached/pkg/database/memcached.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/memcached/pkg/database/memcached.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/memcached/provider/memcached.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.Provider.Close` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.Provider.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.Provider.Init` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/memcached/provider/memcached.Provider.Name` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/pkg/database/mongodb.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/mongodb/pkg/database/mongodb.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/mongodb/pkg/database/mongodb.ErrConnection` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/mongodb/pkg/database/mongodb.ErrInvalidInput` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/mongodb/pkg/database/mongodb.ErrNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.Disconnect` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.GetCollection` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.GetDatabase` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.Ping` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/mongodb/pkg/database/mongodb.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/mongodb/pkg/database/mongodb.Service` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/mongodb/provider/mongodb.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.Provider.Close` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.Provider.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.Provider.Init` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/mongodb/provider/mongodb.Provider.Name` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/pkg/database/redis.Config` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultDialTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultExpiration` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultPoolSize` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultReadTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.DefaultWriteTimeout` | Construcción y validación explícitas: defaults/campos deben cerrarse en el lote del adaptador. |
| `database/redis/pkg/database/redis.ErrConnection` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/redis/pkg/database/redis.ErrInvalidValue` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/redis/pkg/database/redis.ErrKeyNotFound` | Contrato local de errores pendiente del adaptador; no se aprueba copiar clasificación universal del SDK. |
| `database/redis/pkg/database/redis.NewClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/redis/pkg/database/redis.RedisClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/redis/pkg/database/redis.RedisClient.Client` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/redis/pkg/database/redis.RedisClient.Close` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/redis/pkg/database/redis.RedisClient.Ping` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/redis/pkg/testutil.MockRedisClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/redis/pkg/testutil.MockRedisClient.Close` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/redis/pkg/testutil.MockRedisClient.Del` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Exists` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Expire` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Get` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.HGet` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.HGetAll` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.HSet` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Incr` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.IncrBy` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.LPush` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.LRange` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Ping` | Health/lifecycle del recurso, no operación remota de negocio; pendiente del adaptador. |
| `database/redis/pkg/testutil.MockRedisClient.RPop` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SAdd` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SIsMember` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SMembers` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SRem` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.Set` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SetNX` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SetupGetReturn` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SetupKeyNotFound` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.SetupSetOK` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.MockRedisClient.TTL` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/pkg/testutil.NewMockRedisClient` | Constructor y acceso a cliente nativo pendientes; no se conservarán sus métodos envoltorio descartados. |
| `database/redis/pkg/testutil.RedisStore` | Tipo/constante/helper heredado pendiente de auditar con uso real en el adaptador; D56 no autoriza trasladarlo por mera existencia. |
| `database/redis/provider/redis.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.From` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.New` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.Provider` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.Provider.Close` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.Provider.ConfigKey` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.Provider.Init` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
| `database/redis/provider/redis.Provider.Name` | Ensamblado de L20: Config validada, cliente nativo y cierre explícito; no implementado en L10. |
