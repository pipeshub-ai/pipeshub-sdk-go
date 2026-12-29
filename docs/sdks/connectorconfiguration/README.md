# ConnectorConfiguration

## Overview

Configure authentication, sync settings, and filters for connectors

### Available Operations

* [GetConnectorConfig](#getconnectorconfig) - Get connector configuration
* [UpdateConnectorConfig](#updateconnectorconfig) - Update connector configuration
* [UpdateConnectorAuthConfig](#updateconnectorauthconfig) - Update authentication configuration
* [UpdateConnectorFiltersSyncConfig](#updateconnectorfilterssyncconfig) - Update filters and sync configuration

## GetConnectorConfig

Get the current configuration for a connector instance.

**Security:**

Stored credentials and OAuth tokens (`credentials`, `oauth`)
are never returned. The saved `auth` values are returned so the
form can be edited, except that each secret (an `isSecret` or
`PASSWORD` field of the connector type's auth schema, and a
legacy `private_key`) comes back as `••••••••`.
Sending that mask back on a save keeps the stored value. A personal connector's configuration is only
readable by its creator: to anyone else, admins included, it is
answered `404` as if it did not exist. A team connector of another
user is answered `404` to a member.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorConfig" method="get" path="/connectors/{connectorId}/config" -->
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

    res, err := s.ConnectorConfiguration.GetConnectorConfig(ctx, "<id>")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `connectorID`                                            | `string`                                                 | :heavy_check_mark:                                       | Connector instance ID                                    |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetConnectorConfigResponse](../../models/operations/getconnectorconfigresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateConnectorConfig

Update authentication, sync, and filter configuration.

**Prerequisites:**

Connector must be **disabled** before updating configuration.
Disable it first using `POST /{id}/toggle`.

**Partial Updates:**

Only provide the sections you want to update. Omitted sections
are not modified.

**Secrets:**

A secret field in `auth` sent as `••••••••` keeps the
stored value, so the configuration can be sent back as it was read. The
response masks stored secrets the same way.

**Signing out:**

A change to `auth`, a different top-level `oauthConfigId`,
or a linked OAuth app that now holds a different client signs the connector
out and clears its OAuth tokens. Sending `auth` back as it was read,
with secrets as the mask or in full, keeps it signed in.

**OAuth apps (OAUTH connectors):**

An OAUTH connector signs in with the client ID and secret of its linked OAuth
app, so client credentials an admin sends in `auth`, or anyone sends for
their own personal connector, go into an app, as on `PUT /{connectorId}/config/auth`:

- On a connector with no app, an app is created from them and linked (`auth.oauthConfigId` in the response) once every required OAuth field is present; until then the values are kept on the connector.
- On a linked connector, changed values update the app named in `auth.oauthConfigId`, and only the fields that changed. Without that field a new app is created and linked; the previously linked app, which other connectors may share, is not changed.
- The new app is named `auth.oauthInstanceName`, or else after the connector.
- On a personal connector the app is the caller's own, which only they can use. It is built only from what was sent: changing a field of an organization app the caller may not change needs every required field, the secret too, and creates their own app.

A linked connector stores no copy of its app's secret fields: they are not
stored, and not returned, in `config.auth`. Its client ID and provider
URLs are the app's. An organization app is created or changed only by an admin, and only
from a team connector; a person's own app only by them. `auth.connectorScope` is
set by the server from the connector; a sent value is ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateConnectorConfig" method="put" path="/connectors/{connectorId}/config" -->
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

    res, err := s.ConnectorConfiguration.UpdateConnectorConfig(ctx, "<id>", components.UpdateConnectorConfigRequest{
        Auth: &components.ConnectorAuthConfig{
            AdditionalProperties: map[string]any{
                "baseUrl": "https://mycompany.atlassian.net",
                "email": "admin@mycompany.com",
                "apiToken": "ATATT3x...",
            },
        },
        BaseURL: pipeshub.Pointer("https://confluence.mycompany.com"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `connectorID`                                                                                      | `string`                                                                                           | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `body`                                                                                             | [components.UpdateConnectorConfigRequest](../../models/components/updateconnectorconfigrequest.md) | :heavy_check_mark:                                                                                 | Request payload                                                                                    |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.UpdateConnectorConfigResponse](../../models/operations/updateconnectorconfigresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorResponse      | 400, 401, 403, 404, 409, 422 | application/json             |
| apierrors.ErrorResponse      | 500, 503                     | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## UpdateConnectorAuthConfig

Update only the authentication configuration.

**Use Case:**

Use this when you need to update credentials without changing
sync or filter settings. Useful for credential rotation.

**Prerequisites:**

Connector must be disabled. This endpoint clears OAuth state,
requiring re-authentication for OAuth connectors.

**Secrets:**

A secret field sent as `••••••••` keeps the stored value; send a
new value to replace it. The response masks stored secrets the same way.

**OAuth app:**

On a personal connector, client credentials update the caller's own OAuth app named in
`auth.oauthConfigId`, or create one (every required field, the secret too) when that
app is the organization's or not named. They never change an organization app, an admin's
included. `auth.connectorScope` is set by the server from the connector; a sent
value is ignored.

**Interactive session only:**

OAuth access tokens and personal access tokens are refused with `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateConnectorAuthConfig" method="put" path="/connectors/{connectorId}/config/auth" -->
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

    res, err := s.ConnectorConfiguration.UpdateConnectorAuthConfig(ctx, "<id>", components.UpdateConnectorAuthRequest{
        Auth: components.ConnectorAuthConfig{
            AdditionalProperties: map[string]any{
                "baseUrl": "https://mycompany.atlassian.net",
                "email": "admin@mycompany.com",
                "apiToken": "ATATT3x...",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `connectorID`                                                                                  | `string`                                                                                       | :heavy_check_mark:                                                                             | Connector instance ID                                                                          |
| `body`                                                                                         | [components.UpdateConnectorAuthRequest](../../models/components/updateconnectorauthrequest.md) | :heavy_check_mark:                                                                             | Request payload                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.UpdateConnectorAuthConfigResponse](../../models/operations/updateconnectorauthconfigresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateConnectorFiltersSyncConfig

Update filter selections and sync settings without touching auth.

**Use Case:**

Use this to change what data is synced or adjust sync schedule
without re-authenticating.

**Merging:**

`sync` is merged key by key into the saved sync settings. Each of
`filters.sync` and `filters.indexing` that is sent replaces the saved
one. At least one of `sync` and `filters` must be truthy in
JavaScript (`400` otherwise), so `{"filters": false}` on its own is a
`400`. Past that check, a `sync` value that is not an object, and a
falsy `filters` value (`null`, `false`, `0`, `""` or `[]`), is
skipped without an error; any other `filters` value that is not an object, such as
`true`, `[null]` or a non-empty string, is answered `502` (the connector
service fails on it). Fields
other than `sync` and `filters`, `baseUrl`
included, are dropped without an error.

The connector must be disabled (`400` otherwise).


### Example Usage

<!-- UsageSnippet language="go" operationID="updateConnectorFiltersSyncConfig" method="put" path="/connectors/{connectorId}/config/filters-sync" -->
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

    res, err := s.ConnectorConfiguration.UpdateConnectorFiltersSyncConfig(ctx, "<id>", components.CreateUpdateConnectorFiltersSyncRequestUnionUpdateConnectorFiltersSyncRequest1(
        components.UpdateConnectorFiltersSyncRequest1{
            Sync: components.ConnectorSyncConfig{},
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                              | Type                                                                                                                   | Required                                                                                                               | Description                                                                                                            |
| ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                                  | :heavy_check_mark:                                                                                                     | The context to use for the request.                                                                                    |
| `connectorID`                                                                                                          | `string`                                                                                                               | :heavy_check_mark:                                                                                                     | Connector instance ID                                                                                                  |
| `body`                                                                                                                 | [components.UpdateConnectorFiltersSyncRequestUnion](../../models/components/updateconnectorfilterssyncrequestunion.md) | :heavy_check_mark:                                                                                                     | Request payload                                                                                                        |
| `opts`                                                                                                                 | [][operations.Option](../../models/operations/option.md)                                                               | :heavy_minus_sign:                                                                                                     | The options for this request.                                                                                          |

### Response

**[*operations.UpdateConnectorFiltersSyncConfigResponse](../../models/operations/updateconnectorfilterssyncconfigresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 502, 503           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |