# OrganizationAuthConfig

## Overview

Admin configuration of authentication methods including MFA steps and allowed providers

### Available Operations

* [GetAuthMethods](#getauthmethods) - Get organization authentication methods
* [UpdateAuthMethod](#updateauthmethod) - Update organization authentication methods
* [SetUpAuthConfig](#setupauthconfig) - Set up auth configuration

## GetAuthMethods

Retrieve the configured authentication methods for the organization.

**Response Structure:**

Returns an array of authentication steps, each containing:
- `order`: The step's position, 1, 2 or 3. Steps are returned in ascending order of the
  `order` they were saved with and renumbered from 1. A method removed in 1.0 is left out
  (`azureAd` reads as `microsoft`), and so is `samlSso` while it is held
  back; a step left with no method is dropped. When a method removed in 1.0 was left
  out, `password` is added to the first step. A step that `samlSso` leaves with no other
  method offers `password` in its place instead; one with another method left gets no
  `password`
- `allowedMethods`: Array of methods allowed for that step

`unavailableMethods` names the methods held back, so a settings page can leave them out: `samlSso`
while the license does not cover SSO, or once the install has had more users than its license
covers for over 14 days.

**Example Response:**

```json
{
  "authMethods": [
    { "order": 1, "allowedMethods": [{ "type": "password" }, { "type": "google" }] },
    { "order": 2, "allowedMethods": [{ "type": "otp" }] }
  ]
}
```

**Admin Access Required:** Only organization admins can view auth configuration, with
a session access token. The query string is not read.


### Example Usage

<!-- UsageSnippet language="go" operationID="getAuthMethods" method="get" path="/orgAuthConfig/authMethods" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.OrganizationAuthConfig.GetAuthMethods(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuthConfig != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetAuthMethodsResponse](../../models/operations/getauthmethodsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAuthMethod

Update the authentication methods configuration for an organization.
This allows admins to configure single or multi-factor authentication.

**Validation Rules:**
- Minimum 1 step, maximum 3 steps
- Each step must have a unique `order`. `order` is only checked to be a number and is
  stored as sent; sign-in runs the steps in ascending `order`
- No duplicate methods within the same step
- No method can appear in multiple steps
- Each step must have at least one allowed method
- `oauth` was removed in 1.0 and is refused; use `microsoft` in place of `azureAd`
- `github` is refused: no sign-in flow implements it
- Each step must have at least one method that is ready to use, or nobody could sign in:
  `password` always is; `otp` when email is set up and turned on; `google` and
  `microsoft` when their client ID is saved; `samlSso` when its entry point is saved
- `samlSso` is refused with `403` while SAML is held back (the license does not cover SSO, or the
  install has had more users than its license covers for over 14 days), and accepted only
  in a policy of one step
- While SAML is held back, a saved `samlSso` is kept where it was: a save
  that leaves it out (the settings page does not show it) puts it back in the same step.
  This works only when both the saved policy and the new one have one step. Otherwise
  the save is refused with `400 HTTP_BAD_REQUEST` and nothing changes, so a saved policy
  of more than one step that names `samlSso` can be changed only once SAML is no
  longer held back: a license key that covers SSO is in force, and the number of
  users is within its seats

The two rules that compare steps with each other (unique `order`, a method in only one
step) are not expressed in the request schema below; the API refuses a request that
breaks them with `400 VALIDATION_ERROR` naming `body.authMethod`.

Unknown fields, at any level of the body, and any query string are dropped by the
validator, not refused.

**Available Methods:**
- `password`: Email/password authentication
- `otp`: One-time password via email
- `google`: Google OAuth 2.0
- `microsoft`: Microsoft OAuth 2.0
- `samlSso`: SAML single sign-on, while it is not held back

**Example - Single Factor (Password or Google):**

```json
{
  "authMethod": [
    { "order": 1, "allowedMethods": [{ "type": "password" }, { "type": "google" }] }
  ]
}
```

**Example - Two Factor (Password + OTP):**

```json
{
  "authMethod": [
    { "order": 1, "allowedMethods": [{ "type": "password" }] },
    { "order": 2, "allowedMethods": [{ "type": "otp" }] }
  ]
}
```

**Admin Access Required:** Only organization admins can update auth configuration.

A change to the mail settings or to the sign-in methods waits for one already being saved, and after
10 seconds is answered `503` with nothing stored: send it again.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateAuthMethod" method="post" path="/orgAuthConfig/updateAuthMethod" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.OrganizationAuthConfig.UpdateAuthMethod(ctx, operations.UpdateAuthMethodRequest{
        AuthMethod: []components.AuthStep{
            components.AuthStep{
                Order: 195644.0,
                AllowedMethods: []components.AuthMethod{
                    components.AuthMethod{
                        Type: components.AuthMethodTypeMicrosoft,
                    },
                },
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.UpdateAuthMethodResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [operations.UpdateAuthMethodRequest](../../models/operations/updateauthmethodrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.UpdateAuthMethodResponse](../../models/operations/updateauthmethodresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## SetUpAuthConfig

Set up or initialize the organization's authentication configuration.

First-run only: when the deployment already has a sign-in configuration the answer is
`200` with `Org config already done`, and the request body is not read at all (a missing
body, missing or mistyped fields and unknown fields are all accepted). The route has no
validator; the body fields below are the ones read when the organization is created.
The query string is not read.


### Example Usage

<!-- UsageSnippet language="go" operationID="setUpAuthConfig" method="post" path="/orgAuthConfig" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.OrganizationAuthConfig.SetUpAuthConfig(ctx, components.OrgAuthConfigCreateRequest{
        ContactEmail: "Buster_Waelchi@yahoo.com",
        RegisteredName: "<value>",
        AdminFullName: "<value>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.OrgAuthConfigSetupResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `request`                                                                                      | [components.OrgAuthConfigCreateRequest](../../models/components/orgauthconfigcreaterequest.md) | :heavy_check_mark:                                                                             | The request object to use for the request.                                                     |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.SetUpAuthConfigResponse](../../models/operations/setupauthconfigresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 502                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |