# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/clients/cognito.AuthTokens` | Read `auth.Result.Tokens` after sign-in or MFA, and use `auth.Tokens` for the refresh result. |
| `aws/pkg/clients/cognito.AuthenticateRequest` | Pass the username and password directly to `Client.SignIn`. Handle a challenge before using tokens. |
| `aws/pkg/clients/cognito.Authenticator` | Inject `auth.Authenticator` at the application boundary. |
| `aws/pkg/clients/cognito.Client` | Construct `auth.New` with a shared session and inject its port. |
| `aws/pkg/clients/cognito.Client.AddUserToGroup` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.AssociateSoftwareToken` | Use `auth.BeginMFA` through the Go port. |
| `aws/pkg/clients/cognito.Client.Authenticate` | Call `Client.SignIn` and handle the returned tokens or MFA challenge. |
| `aws/pkg/clients/cognito.Client.ConfirmForgotPassword` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.ConfirmSignUp` | Use `auth.ConfirmSignUp` through the Go port. |
| `aws/pkg/clients/cognito.Client.ForgotPassword` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.GetUserByAccessToken` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.GetUserMFAStatus` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.GlobalSignOut` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.ListGroupsForUser` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.RefreshToken` | Use `auth.Refresh` through the Go port. |
| `aws/pkg/clients/cognito.Client.RegisterUser` | Call `Client.SignUp` and confirm the registration with `Client.ConfirmSignUp`. |
| `aws/pkg/clients/cognito.Client.RemoveUserFromGroup` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.RespondToMFAChallenge` | Use `auth.RespondMFA` through the Go port. |
| `aws/pkg/clients/cognito.Client.SetUserMFAPreference` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.SignOut` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Client.ValidateToken` | Use `auth.ValidateToken` through the Go port. |
| `aws/pkg/clients/cognito.Client.VerifySoftwareToken` | Use `auth.FinishMFA` through the Go port. |
| `aws/pkg/clients/cognito.CognitoError` | Match the shared sentinels in `aws/core` using `errors.Is`. Use `errors.As` for the underlying SDK cause. |
| `aws/pkg/clients/cognito.CognitoError.Error` | Use the operation error message. It identifies the operation and app rather than including credentials. |
| `aws/pkg/clients/cognito.CognitoError.Unwrap` | Use `errors.As` or `errors.Unwrap` to inspect the original cause. |
| `aws/pkg/clients/cognito.Config` | Construct `auth.New` with a shared session and inject its port. |
| `aws/pkg/clients/cognito.ConfirmForgotPasswordRequest` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ConfirmSignUpRequest` | Pass the username and confirmation code directly to `Client.ConfirmSignUp`. |
| `aws/pkg/clients/cognito.DefaultJWKSCacheTTL` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.DefaultJWKSRefreshThreshold` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.DefaultTimeout` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrClientNotFound` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrCodeExpired` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrExpiredToken` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrForbidden` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidAccessToken` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidConfig` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidConfirmationCode` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidCredentials` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidEmail` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidMFACode` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidPhoneNumber` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidToken` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrInvalidUsername` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrMFAAlreadyEnabled` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrMFACodeExpired` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrMFACodeMismatch` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrMFAConfigurationRequired` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrMissingRequiredField` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrPasswordSameAsPrevious` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrPasswordTooShort` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrPasswordTooWeak` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrServiceUnavailable` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrTimeout` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrTooManyRequests` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUnauthorized` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUnexpectedResponse` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUserAlreadyExists` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUserNotConfirmed` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUserNotFound` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ErrUserPoolNotFound` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.ForgotPasswordRequest` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.GroupService` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.IsCognitoError` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.IsMFARequiredError` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.JWKSClient` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.JWKSClient.ClearCache` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.JWKSClient.GetKey` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAChallengeRequest` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAChallengeType` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAChallengeTypeSMS` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAChallengeTypeSoftwareToken` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAManager` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFARequiredError` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFARequiredError.Error` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.MFAStatus` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.NewClient` | Construct `auth.New` with a shared session and inject its port. |
| `aws/pkg/clients/cognito.NewJWKSClient` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.PasswordManager` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.RefreshTokenRequest` | Pass the opaque refresh token directly to `Client.Refresh`. |
| `aws/pkg/clients/cognito.RegisterUserRequest` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Registrar` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.Service` | Construct `auth.New` with a shared session and inject its port. |
| `aws/pkg/clients/cognito.SessionManager` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.SoftwareTokenAssociation` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.TokenClaims` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.TokenValidator` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.User` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatus` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusArchived` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusCompromised` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusConfirmed` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusForceChangePassword` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusResetRequired` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusUnconfirmed` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/clients/cognito.UserStatusUnknown` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
