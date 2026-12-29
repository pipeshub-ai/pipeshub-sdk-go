# AuthMethodType

Type of authentication method:
- `password`: Email/password authentication
- `otp`: One-time password via email (6-digit, expires in 10 minutes)
- `google`: Google OAuth 2.0
- `microsoft`: Microsoft OAuth 2.0
- `samlSso`: SAML single sign-on. It is held back while the install's license does not
  cover SSO, and once the install has had more users than its license covers for over
  14 days, until it is back within them. It signs in through `/saml/signIn`, never `/userAccount/authenticate`, and must
  be a one-step sign-in
- `github`: no sign-in flow implements it, so `/orgAuthConfig/updateAuthMethod` refuses
  it. A policy saved before that may still name it: `/userAccount/initAuth` never lists
  it and `/userAccount/authenticate` answers `400`

`oauth` (removed in 1.0) and `azureAd` (now `microsoft`) are refused when a policy is
saved. A stored policy that still names one is read without it (`azureAd` reads as
`microsoft`), with `password` added to the first step. A stored `samlSso` is kept
while SAML is held back and read without it until it no longer is; a step it leaves with no other method offers `password` in its place.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AuthMethodTypeOtp

// Open enum: custom values can be created with a direct type cast
custom := components.AuthMethodType("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `AuthMethodTypeOtp`       | otp                       |
| `AuthMethodTypePassword`  | password                  |
| `AuthMethodTypeGoogle`    | google                    |
| `AuthMethodTypeMicrosoft` | microsoft                 |
| `AuthMethodTypeSamlSso`   | samlSso                   |
| `AuthMethodTypeGithub`    | github                    |