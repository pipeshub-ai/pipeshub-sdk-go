# PersonalAccessTokens

## Overview

Self-service, long-lived, scoped, revocable credentials that act as their
creator — unlike an OAuth app's `client_credentials` flow, which acts as
the app.

**Who can create one**
- **Any authenticated org member** — unlike OAuth apps, this is
  deliberately not admin-gated.

**Session only**
- Every `/personal-access-tokens/*` route requires the user's interactive
  session JWT. OAuth access tokens and personal access tokens (`phpat_...`)
  are rejected with `403`. `scopes` is capped by the caller's role, not by
  the caller's own token, so a narrowly scoped token could otherwise
  mint itself a full-scope, non-expiring PAT.

**How it's issued**
- Minted through the same OAuth access-token machinery as `/oauth2/token`,
  against one lazily-created, per-org synthetic OAuth app
  (`clientId: pat-system:<orgId>`) that every PAT in that org shares.
  That app is hidden from `/oauth-clients/*` — it never appears in your
  own OAuth app list and can't be managed through those routes.
- The raw token is prefixed `phpat_` ahead of the underlying JWT (see the
  `bearerAuth` security scheme) so it's recognizable to secret scanners.
  It's shown exactly once, at creation.

**Expiry and scopes**
- `expiryDays`: `7`, `30` (default), `90`, or `365`.
- A PAT may carry any scope an OAuth app registered by the same user
  may carry (admin-only scopes for org admins only), except a scope from
  the stock `MCP_SCOPES` list that the instance's `MCP_SCOPES` leaves out.
- Scopes default to the instance's `MCP_SCOPES` set (cut to what the
  caller may hold) if none are requested; `GET
  /personal-access-tokens/scopes` lists what's available.

**What a token can see**
- `knowledgeLimit` on create limits the token to the sources, record
  groups, folders and records it names; omit it for everything the
  owner can see.
- `PATCH /personal-access-tokens/{tokenId}` changes it later. The token
  and its secret stay the same, and the new limit applies from the
  token's next request.

**Admin visibility**
- Regular members only ever see and revoke their own tokens.
- Org admins can list and revoke *any* member's token via
  `/personal-access-tokens/admin*` — for incident response (a departed
  employee, a compromised laptop) — without needing the OAuth app CRUD
  access described above.


### Available Operations

* [ListPersonalAccessTokens](#listpersonalaccesstokens) - List your own personal access tokens
* [CreatePersonalAccessToken](#createpersonalaccesstoken) - Create a personal access token
* [ListPersonalAccessTokenScopes](#listpersonalaccesstokenscopes) - List scopes available for a new personal access token
* [UpdatePersonalAccessTokenKnowledgeLimit](#updatepersonalaccesstokenknowledgelimit) - Change what one of your own personal access tokens can see
* [RevokePersonalAccessToken](#revokepersonalaccesstoken) - Revoke one of your own personal access tokens
* [AdminListPersonalAccessTokens](#adminlistpersonalaccesstokens) - Admin: list every active personal access token in the org
* [AdminRevokePersonalAccessToken](#adminrevokepersonalaccesstoken) - Admin: revoke any user's personal access token by id

## ListPersonalAccessTokens

Lists the caller's own active (non-revoked, unexpired) personal
access tokens, newest first, capped at 100 rows server-side. Never
returns another user's tokens — see `GET /personal-access-tokens/admin`
for the org-admin, cross-user view. The handler reads no query parameters
and ignores any that are sent.

Shares the same per-user rate limiter as `/oauth-clients/*`
(default 1000 req/min, `MAX_OAUTH_CLIENT_REQUESTS_PER_MINUTE`).

Needs an interactive user session: an OAuth access token or a personal access token gets `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="listPersonalAccessTokens" method="get" path="/personal-access-tokens" -->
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

    res, err := s.PersonalAccessTokens.ListPersonalAccessTokens(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.ListPatResponse != nil {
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

**[*operations.ListPersonalAccessTokensResponse](../../models/operations/listpersonalaccesstokensresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403                    | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## CreatePersonalAccessToken

Mints a new personal access token for the caller. Deliberately not
admin-gated — any authenticated org member may create their own,
unlike OAuth app registration.

The token is minted against a lazily-created, per-org synthetic
OAuth app (`clientId: pat-system:<orgId>`) shared by every PAT in
that org — the same signing, hashing, and revocation machinery as
`/oauth2/token`, reused rather than duplicated.

`scopes` is validated against the caller's role, as for an OAuth app
the caller registers: a member may request any scope except the
admin-only ones, an org admin any scope. A scope from the stock
`MCP_SCOPES` list that the instance's `MCP_SCOPES` leaves out is
refused, so an operator can still narrow PATs that way.

**Session only.** The bearer token must be the user's interactive
session JWT. OAuth access tokens and personal access tokens
(`phpat_...`) are rejected with `403`, so a token that is already
issued cannot mint another with wider scopes or a longer life.

The response's `accessToken` is shown **once**; only its SHA-256
hash is stored. It's prefixed `phpat_` (see the `bearerAuth`
security scheme).


### Example Usage

<!-- UsageSnippet language="go" operationID="createPersonalAccessToken" method="post" path="/personal-access-tokens" -->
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

    res, err := s.PersonalAccessTokens.CreatePersonalAccessToken(ctx, components.CreatePatRequest{
        Name: "Claude Desktop",
        Scopes: []string{
            "kb:read",
            "semantic:write",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.CreatePatResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                  | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `ctx`                                                                      | [context.Context](https://pkg.go.dev/context#Context)                      | :heavy_check_mark:                                                         | The context to use for the request.                                        |
| `request`                                                                  | [components.CreatePatRequest](../../models/components/createpatrequest.md) | :heavy_check_mark:                                                         | The request object to use for the request.                                 |
| `opts`                                                                     | [][operations.Option](../../models/operations/option.md)                   | :heavy_minus_sign:                                                         | The options for this request.                                              |

### Response

**[*operations.CreatePersonalAccessTokenResponse](../../models/operations/createpersonalaccesstokenresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403                    | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## ListPersonalAccessTokenScopes

Returns the scopes the caller may grant a new PAT as a flat array of
scope definitions, for populating the create-token scope picker: what
`GET /oauth-clients/scopes` offers the same caller (admin-only scopes
for org admins only), less `offline_access` (a PAT gets no refresh
token) and any stock `MCP_SCOPES` scope the instance's `MCP_SCOPES`
leaves out.
Unlike that route, it is **not** grouped by category. The handler reads no query
parameters and ignores any that are sent.

Needs an interactive user session: an OAuth access token or a personal access token gets `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="listPersonalAccessTokenScopes" method="get" path="/personal-access-tokens/scopes" -->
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

    res, err := s.PersonalAccessTokens.ListPersonalAccessTokenScopes(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.PatScopesListResponse != nil {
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

**[*operations.ListPersonalAccessTokenScopesResponse](../../models/operations/listpersonalaccesstokenscopesresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403                    | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## UpdatePersonalAccessTokenKnowledgeLimit

Replaces the token's knowledge limit, scoped to
`{tokenId, clientId, callerUserId}`: a caller can only change their own
live (not revoked, not expired) token. The token and its secret stay
the same, so nothing that uses it needs updating. The new limit applies
from the token's next request, and never reaches more than the owner
can see. Send `null` to let the token see everything its owner can.

Session only, like every `/personal-access-tokens/*` route: a token can
never change its own limit.


### Example Usage

<!-- UsageSnippet language="go" operationID="updatePersonalAccessTokenKnowledgeLimit" method="patch" path="/personal-access-tokens/{tokenId}" example="onlyPicked" -->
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

    res, err := s.PersonalAccessTokens.UpdatePersonalAccessTokenKnowledgeLimit(ctx, "<id>", components.UpdatePatKnowledgeLimitRequest{
        KnowledgeLimit: &components.UpdatePatKnowledgeLimitRequestKnowledgeLimit{
            Apps: []string{
                "3f1c2a4e-9b7d-4c1a-8e2f-5a6b7c8d9e0f",
            },
            RecordGroups: []string{},
            Records: []string{
                "8a7b6c5d-4e3f-4a1b-9c8d-7e6f5a4b3c2d",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.UpdatePatKnowledgeLimitResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                              | Type                                                                                                   | Required                                                                                               | Description                                                                                            |
| ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                  | :heavy_check_mark:                                                                                     | The context to use for the request.                                                                    |
| `tokenID`                                                                                              | `string`                                                                                               | :heavy_check_mark:                                                                                     | Personal access token ID                                                                               |
| `body`                                                                                                 | [components.UpdatePatKnowledgeLimitRequest](../../models/components/updatepatknowledgelimitrequest.md) | :heavy_check_mark:                                                                                     | The token's new knowledge limit, or null for everything you can see                                    |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.UpdatePersonalAccessTokenKnowledgeLimitResponse](../../models/operations/updatepersonalaccesstokenknowledgelimitresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403, 404               | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## RevokePersonalAccessToken

Revokes a token by id, scoped to `{tokenId, clientId, callerUserId}`
— a caller can never revoke another user's token through this route,
even though everyone in the org shares the same underlying
`pat-system:<orgId>` client. Revocation takes effect immediately: the
token's next verification attempt fails, including one already in
flight.

Needs an interactive user session: an OAuth access token or a personal access token gets `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="revokePersonalAccessToken" method="delete" path="/personal-access-tokens/{tokenId}" -->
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

    res, err := s.PersonalAccessTokens.RevokePersonalAccessToken(ctx, "<id>", &components.RevokePatRequest{
        Reason: pipeshub.Pointer("rotated"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.RevokePatResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                   | Type                                                                        | Required                                                                    | Description                                                                 |
| --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `ctx`                                                                       | [context.Context](https://pkg.go.dev/context#Context)                       | :heavy_check_mark:                                                          | The context to use for the request.                                         |
| `tokenID`                                                                   | `string`                                                                    | :heavy_check_mark:                                                          | Personal access token ID                                                    |
| `body`                                                                      | [*components.RevokePatRequest](../../models/components/revokepatrequest.md) | :heavy_minus_sign:                                                          | Optional request body for Revoke personal access token                      |
| `opts`                                                                      | [][operations.Option](../../models/operations/option.md)                    | :heavy_minus_sign:                                                          | The options for this request.                                               |

### Response

**[*operations.RevokePersonalAccessTokenResponse](../../models/operations/revokepersonalaccesstokenresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403, 404               | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## AdminListPersonalAccessTokens

Lists every active personal access token across every member of the
org, and the unexpired ones that stopped working when their owner was
removed (`isRevoked: true`), paginated, with each token's owner attached (including owners
who've since been deleted from the org — see `ownerDeleted` on
`AdminPatListItem`). For incident response: a departed employee or a
compromised laptop, where only the token's own creator could
otherwise see or revoke it.

Requires org-admin privileges (`userAdminCheck`): a non-admin caller
gets `403` (`ForbiddenError`, message
"You need admin access to do this. Ask an admin in your organisation.").
The admin check runs before the query is validated, so a non-admin gets
`403` even for an invalid `page` or `limit`. Query parameters other than
`page` and `limit` are ignored. A page past the end answers `200` with an
empty `data` array.

Needs an interactive user session: an OAuth access token or a personal access token gets `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="adminListPersonalAccessTokens" method="get" path="/personal-access-tokens/admin" -->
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

    res, err := s.PersonalAccessTokens.AdminListPersonalAccessTokens(ctx, pipeshub.Pointer[int64](1), pipeshub.Pointer[int64](100))
    if err != nil {
        log.Fatal(err)
    }
    if res.AdminPatListResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                         | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `ctx`                                                             | [context.Context](https://pkg.go.dev/context#Context)             | :heavy_check_mark:                                                | The context to use for the request.                               |
| `page`                                                            | `*int64`                                                          | :heavy_minus_sign:                                                | Page number (defaults to `1` when omitted or empty)               |
| `limit`                                                           | `*int64`                                                          | :heavy_minus_sign:                                                | Items per page (defaults to `100` when omitted or empty; max 100) |
| `opts`                                                            | [][operations.Option](../../models/operations/option.md)          | :heavy_minus_sign:                                                | The options for this request.                                     |

### Response

**[*operations.AdminListPersonalAccessTokensResponse](../../models/operations/adminlistpersonalaccesstokensresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403                    | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## AdminRevokePersonalAccessToken

Revokes a token by id, scoped to the org's PAT client but **not** to
a specific owning user — the admin counterpart to
`DELETE /personal-access-tokens/{tokenId}`. Requires org-admin
privileges (`userAdminCheck`); a non-admin caller gets `403`
(`ForbiddenError`), same as `GET /personal-access-tokens/admin`.

A token that stopped working when its owner was removed (`isRevoked: true`
in that list) leaves the list.

Needs an interactive user session: an OAuth access token or a personal access token gets `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="adminRevokePersonalAccessToken" method="delete" path="/personal-access-tokens/admin/{tokenId}" -->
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

    res, err := s.PersonalAccessTokens.AdminRevokePersonalAccessToken(ctx, "<id>", &components.RevokePatRequest{
        Reason: pipeshub.Pointer("rotated"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.RevokePatResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                   | Type                                                                        | Required                                                                    | Description                                                                 |
| --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `ctx`                                                                       | [context.Context](https://pkg.go.dev/context#Context)                       | :heavy_check_mark:                                                          | The context to use for the request.                                         |
| `tokenID`                                                                   | `string`                                                                    | :heavy_check_mark:                                                          | Personal access token ID                                                    |
| `body`                                                                      | [*components.RevokePatRequest](../../models/components/revokepatrequest.md) | :heavy_minus_sign:                                                          | Optional request body for Admin revoke personal access token                |
| `opts`                                                                      | [][operations.Option](../../models/operations/option.md)                    | :heavy_minus_sign:                                                          | The options for this request.                                               |

### Response

**[*operations.AdminRevokePersonalAccessTokenResponse](../../models/operations/adminrevokepersonalaccesstokenresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.ErrorResponse          | 400, 401, 403, 404               | application/json                 |
| apierrors.RateLimitErrorResponse | 429                              | application/json                 |
| apierrors.ErrorResponse          | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |