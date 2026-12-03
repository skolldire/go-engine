# Migration

| Legacy identifier | Replacement |
|---|---|
| `aws/provider/cognito.ConfigKey` | `aws.auth.instances` and the stateless Open function. |
| `aws/provider/cognito.From` | `aws.auth.instances` and the stateless Open function. |
| `aws/provider/cognito.New` | `aws.auth.instances` and the stateless Open function. |
| `aws/provider/cognito.Provider` | `aws.auth.instances` and the stateless Open function. |
| `cap:yaml.cognito` | Use aws.auth.instances and inject the token verification policy. |
| `aws/provider/cognito.Provider.Close` | Use a named auth instance with Open and pass a JWTVerifier separately. |
| `aws/provider/cognito.Provider.ConfigKey` | Use a named auth instance with Open and pass a JWTVerifier separately. |
| `aws/provider/cognito.Provider.Init` | Use a named auth instance with Open and pass a JWTVerifier separately. |
| `aws/provider/cognito.Provider.Name` | Use a named auth instance with Open and pass a JWTVerifier separately. |
