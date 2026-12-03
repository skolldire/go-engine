# engine/providers/aws/auth

Open finds its alias under aws.auth.instances and injects the shared AWS session.

Create a verifier with NewJWTVerifier and pass it in auth.Dependencies.
Select `access` or `id` explicitly. Use a trusted issuer, the app client's
identifier as the expected audience, and the matching issuer JWKS endpoint.
