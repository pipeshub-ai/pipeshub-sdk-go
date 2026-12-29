# ConnectorRegistry

## Overview

Browse available connector types and their configuration schemas

### Available Operations

* [GetConnectorRegistry](#getconnectorregistry) - List available connector types
* [GetConnectorSchema](#getconnectorschema) - Get connector configuration schema
* [TestConnectorConnection](#testconnectorconnection) - Test connector credentials before saving
* [GetConnectorEgressIps](#getconnectoregressips) - Get the IP addresses connectors connect from

## GetConnectorRegistry

Get all available connector types from the registry.

**Overview:**

The registry contains all connector types that can be configured as instances.
Each type has specific authentication requirements, supported scopes, and capabilities.

Each entry's `appGroup` (for example Google Workspace or Microsoft 365) and
`appCategories` say what kind of system it connects to.

**Filtering:**

Use `scope` to filter by team or personal connectors.
Use `search` to match words against the name, type, app group, description,
auth types and categories. The list is paged with `page` and `limit`.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorRegistry" method="get" path="/connectors/registry" -->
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

    res, err := s.ConnectorRegistry.GetConnectorRegistry(ctx, operations.GetConnectorRegistryRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.GetConnectorRegistryRequest](../../models/operations/getconnectorregistryrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.GetConnectorRegistryResponse](../../models/operations/getconnectorregistryresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetConnectorSchema

The configuration form for one connector type.

**Sections:**

- **auth:** `supportedAuthTypes`, and per auth type in `schemas` the fields to send in `config.auth` (by `name`) plus, for OAuth, the `redirectUri` path
- **sync:** `supportedStrategies`, `scheduledConfig` defaults, and the connector's own settings in `customFields` (sent in `config.sync` by `name`)
- **filters:** the `sync` and `indexing` filter fields; a field with `optionSourceType: dynamic` gets its values from `GET /connectors/{connectorId}/filters/{filterKey}/options`


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorSchema" method="get" path="/connectors/registry/{connectorType}/schema" -->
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

    res, err := s.ConnectorRegistry.GetConnectorSchema(ctx, "Jira")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `connectorType`                                          | `string`                                                 | :heavy_check_mark:                                       | Connector type: `type` from GET /connectors/registry     | Jira                                                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetConnectorSchemaResponse](../../models/operations/getconnectorschemaresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## TestConnectorConnection

Try the auth settings from a connector's setup form without creating or
changing an instance.

**Overview:**

Only connector types whose schema has `supportsConnectionCheck: true`
can be tested. A failed check is not an error: the response is
`200` with `success: false` and a `message`
to show the user (for example a wrong password, an unknown database, or a
timeout because a firewall blocks PipesHub's IP address).

**Editing an instance:**

Pass `connectorId` to lay the settings over the instance's saved
ones, as `PUT /connectors/{connectorId}/config/auth` does. The
caller must be allowed to update that instance.

**Addresses:**

A check runs under the rules of the connector it is for. A personal
connector (any check by a non-admin, or with the `connectorId` of
a personal instance) can only reach servers on public addresses; any other
host gets `200` with `success: false` and one message
for every refused host. A team connector follows the deployment's
address policy.

**Access tokens:**

An OAuth access token or a personal access token can only test saved
settings: send `connectorId` with an empty `auth`. Any auth value from
a token is refused with `403`.


### Example Usage

<!-- UsageSnippet language="go" operationID="testConnectorConnection" method="post" path="/connectors/registry/{connectorType}/test-connection" -->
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

    res, err := s.ConnectorRegistry.TestConnectorConnection(ctx, "PostgreSQL", operations.TestConnectorConnectionRequestBody{
        Auth: map[string]any{
            "host": "db.example.com",
            "port": "5432",
            "database": "analytics",
            "username": "reader",
            "password": "your-password",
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

| Parameter                                                                                                        | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      | Example                                                                                                          |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                            | :heavy_check_mark:                                                                                               | The context to use for the request.                                                                              |                                                                                                                  |
| `connectorType`                                                                                                  | `string`                                                                                                         | :heavy_check_mark:                                                                                               | Connector type as listed by `GET /connectors/registry` (its `type`),<br/>URL-encoded. The lookup is case-sensitive.<br/> | PostgreSQL                                                                                                       |
| `body`                                                                                                           | [operations.TestConnectorConnectionRequestBody](../../models/operations/testconnectorconnectionrequestbody.md)   | :heavy_check_mark:                                                                                               | N/A                                                                                                              |                                                                                                                  |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |                                                                                                                  |

### Response

**[*operations.TestConnectorConnectionResponse](../../models/operations/testconnectorconnectionresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetConnectorEgressIps

Public IP addresses PipesHub's connectors use to reach external systems, for
users to allow in a database's or API's firewall.

Set by the deployment through `CONNECTOR_EGRESS_IPS`; otherwise
looked up by the connector service and cached. The list is empty when the
address cannot be determined, or when the deployment sets
`CONNECTOR_EGRESS_IPS=none`.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorEgressIps" method="get" path="/connectors/network/egress-ips" -->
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

    res, err := s.ConnectorRegistry.GetConnectorEgressIps(ctx)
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
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetConnectorEgressIpsResponse](../../models/operations/getconnectoregressipsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |