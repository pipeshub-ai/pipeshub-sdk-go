# ConnectorInstances

## Overview

Create, manage, and delete connector instances for your organization

### Available Operations

* [ListConnectorInstances](#listconnectorinstances) - List connector instances
* [CreateConnectorInstance](#createconnectorinstance) - Create connector instance
* [GetConnectorInstance](#getconnectorinstance) - Get connector instance
* [DeleteConnectorInstance](#deleteconnectorinstance) - Delete connector instance
* [GetConnectorDeletionStatus](#getconnectordeletionstatus) - Get how far a connector's removal has got
* [GetConnectorStats](#getconnectorstats) - Get connector statistics
* [ResyncConnector](#resyncconnector) - Resync connector
* [StopConnectorSync](#stopconnectorsync) - Stop the running sync for a connector

## ListConnectorInstances

Get all configured connector instances for your organization.

**Overview:**

Returns instances created by users, filtered by scope and permissions.
Team-scope connectors are visible to all org users. Personal connectors
are only visible to their creators, not even to admins. Knowledge bases
(instances of type `KB`) are not listed here. A connected app with a knowledge
limit gets only the instances its limit names, and the totals count only those.

**Instance States:**

- **isConfigured:** All required settings are complete
- **isAuthenticated:** OAuth flow complete or credentials valid
- **isActive:** Connector is enabled for sync/agent
- **desktopOnline:** Owner device's desktop app connected (Local FS only)
- **ownerDeviceId / ownerDeviceName:** Desktop device that owns the connector, set on first enable (Local FS only)


### Example Usage

<!-- UsageSnippet language="go" operationID="listConnectorInstances" method="get" path="/connectors" -->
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

    res, err := s.ConnectorInstances.ListConnectorInstances(ctx, operations.ListConnectorInstancesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.ListConnectorInstancesRequest](../../models/operations/listconnectorinstancesrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.ListConnectorInstancesResponse](../../models/operations/listconnectorinstancesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateConnectorInstance

Create a connector instance from a registry type.

**Body:**

Put the auth fields the registry schema lists for `authType` in `config.auth`,
flat, and the connector's own sync settings in `config.sync`. A connector that needs no
OAuth sign-in is configured on creation.

**OAuth:**

The OAuth app's credentials may be sent in `config.auth`: the app is saved and linked.
On a team connector (admins only) it is the organization's app. On a personal connector it is the
caller's own app, admins included: only they can list, link, change or sign in with it, every
required OAuth field (the client secret too) must be sent, and an address field must be a public
`https://` address. Otherwise send `config.auth.oauthConfigId` to use a saved
app: an organization app, or on a personal connector one of the caller's own. Someone else's own
app answers like one that does not exist. A non-admin must send one or the other.
Send `baseUrl`: the provider redirects to `{baseUrl}/{redirectUri}`.

**Scope Permissions:**

- `team` scope requires admin privileges
- `personal` scope available to all users

**Next Steps After Creation:**

1. OAuth only: `GET /{id}/oauth/authorize`, then `GET /oauth/callback`
2. Optionally set sync and filters via `PUT /{id}/config/filters-sync`
3. Turn sync on via `POST /{id}/toggle`

**Tokens:** with an OAuth access token or a personal access token, only `connectorType`,
`instanceName`, `scope`, `authType` and `config.sync` / `config.filters` may be sent, and
`config.auth` only when empty; any other key gets `403`. Sending credentials needs an
interactive user session.


### Example Usage: confluence

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="confluence" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "confluence",
        InstanceName: "My Confluence",
        Scope: components.ConnectorScopePersonal,
        AuthType: components.ConnectorAuthTypeAPIToken.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: googleDrive

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="googleDrive" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "google-drive",
        InstanceName: "Company Google Drive",
        Scope: components.ConnectorScopeTeam,
        AuthType: components.ConnectorAuthTypeOauthAdminConsent.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: jiraNewOAuthApp

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="jiraNewOAuthApp" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "Jira",
        InstanceName: "Engineering Jira",
        Scope: components.ConnectorScopeTeam,
        AuthType: components.ConnectorAuthTypeOauth.ToPointer(),
        Config: &components.CreateConnectorRequestConfig{
            Auth: &components.ConnectorAuthConfig{
                OauthInstanceName: pipeshub.Pointer("Atlassian app"),
                AdditionalProperties: map[string]any{
                    "clientId": "your-atlassian-client-id",
                    "clientSecret": "your-atlassian-client-secret",
                },
            },
        },
        BaseURL: pipeshub.Pointer("https://pipeshub.example.com"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: jiraPersonal

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="jiraPersonal" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "Jira Cloud Personal",
        InstanceName: "My Jira",
        Scope: components.ConnectorScopePersonal,
        AuthType: components.ConnectorAuthTypeAPIToken.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: jiraSavedOAuthApp

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="jiraSavedOAuthApp" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "Jira",
        InstanceName: "Engineering Jira",
        Scope: components.ConnectorScopeTeam,
        AuthType: components.ConnectorAuthTypeOauth.ToPointer(),
        Config: &components.CreateConnectorRequestConfig{
            Auth: &components.ConnectorAuthConfig{
                OauthConfigID: pipeshub.Pointer("3fa85f64-5717-4562-b3fc-2c963f66afa6"),
            },
        },
        BaseURL: pipeshub.Pointer("https://pipeshub.example.com"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: oneDrive

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="oneDrive" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "OneDrive",
        InstanceName: "Company OneDrive",
        Scope: components.ConnectorScopeTeam,
        AuthType: components.ConnectorAuthTypeOauthAdminConsent.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: postgresBasicAuth

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="postgresBasicAuth" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "PostgreSQL",
        InstanceName: "Analytics database",
        Scope: components.ConnectorScopeTeam,
        AuthType: components.ConnectorAuthTypeBasicAuth.ToPointer(),
        Config: &components.CreateConnectorRequestConfig{
            Auth: &components.ConnectorAuthConfig{
                AdditionalProperties: map[string]any{
                    "host": "db.example.com",
                    "port": 5432,
                    "database": "analytics",
                    "username": "reader",
                    "password": "your-password",
                },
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
### Example Usage: rss

<!-- UsageSnippet language="go" operationID="createConnectorInstance" method="post" path="/connectors" example="rss" -->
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

    res, err := s.ConnectorInstances.CreateConnectorInstance(ctx, components.CreateConnectorRequest{
        ConnectorType: "RSS",
        InstanceName: "Company blog",
        Scope: components.ConnectorScopeTeam,
        Config: &components.CreateConnectorRequestConfig{
            Sync: &components.ConnectorSyncConfig{
                AdditionalProperties: map[string]any{
                    "feed_urls": "https://example.com/feed.xml",
                    "max_articles_per_feed": 50,
                },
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

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [components.CreateConnectorRequest](../../models/components/createconnectorrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.CreateConnectorInstanceResponse](../../models/operations/createconnectorinstanceresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorResponse      | 400, 401, 403, 404, 409, 424 | application/json             |
| apierrors.ErrorResponse      | 500, 503                     | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## GetConnectorInstance

Retrieve a specific connector instance by ID, together with the setup
form of its connector type (`config`).

**Who can read an instance:**

- Team scope: the creator and org admins. Other members get `404`, although the lists show them the instance.
- Personal scope: the creator only. An admin gets `404`.

The ID of a knowledge base is accepted too: a knowledge base is stored
as a connector instance of type `KB`.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorInstance" method="get" path="/connectors/{connectorId}" -->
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

    res, err := s.ConnectorInstances.GetConnectorInstance(ctx, "conn_abc123")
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
| `connectorID`                                            | `string`                                                 | :heavy_check_mark:                                       | Connector instance ID (`_key` of the instance)           |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetConnectorInstanceResponse](../../models/operations/getconnectorinstanceresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteConnectorInstance

Start the deletion of a connector instance and all associated data.

**Asynchronous:**

The request is answered with `202` as soon as the instance is
marked `DELETING`; its sync is stopped and its records,
vectors and configuration are removed in the background.

**Permissions:**

- The creator can delete their own instance
- An org admin can delete any instance, including another user's personal one (which the admin cannot read)
- Anyone else gets `404`

**In use:**

Refused with `409` while an agent uses the instance as a
knowledge source. Only the sources the agent has now count, not
those that only a published version names. If the instance is a
connector shared with the whole organization, or if its state
can't be read, every agent that names it counts. Otherwise an
agent counts if its owner can use the instance, and a service
agent only if the instance is a collection that its service
account can open: the account it has now, or that of a
published version that names the collection. While a personal
instance or a collection is turned off or signed out so that its
records are hidden, it can't be told who can use it: an agent then
counts whoever its owner is, and the message says to turn the
instance on and try again. The message names only agents the
caller can open and counts the others. Also `409` when the
agents that use the instance, or who can open it, changed while
the request ran: nothing is deleted, and it can be sent again.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteConnectorInstance" method="delete" path="/connectors/{connectorId}" -->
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

    res, err := s.ConnectorInstances.DeleteConnectorInstance(ctx, "<id>")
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
| `connectorID`                                            | `string`                                                 | :heavy_check_mark:                                       | Connector instance ID (`_key` of the instance)           |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.DeleteConnectorInstanceResponse](../../models/operations/deleteconnectorinstanceresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetConnectorDeletionStatus

While a connector is being removed (status `DELETING`), how many of its records
are left, when the removal started and whether a step is being retried. Once the
connector is gone this answers `404`; if its status left `DELETING` and it is still
here, the removal failed and the connector was put back.

<b>Who can read it:</b> whoever may delete the connector: an org admin, or the
user who created it. Anyone else, and an ID no instance of the caller's
organization has, get <code>404</code>.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorDeletionStatus" method="get" path="/connectors/{connectorId}/deletion" -->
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

    res, err := s.ConnectorInstances.GetConnectorDeletionStatus(ctx, "<id>")
    if err != nil {
        log.Fatal(err)
    }
    if res.ConnectorDeletionStatus != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `connectorID`                                            | `string`                                                 | :heavy_check_mark:                                       | Connector instance ID (`_key` of the instance)           |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetConnectorDeletionStatusResponse](../../models/operations/getconnectordeletionstatusresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetConnectorStats

Retrieve record counts of a connector instance, in total and per record
type, broken down by indexing status. The ID of a knowledge base is
accepted too (a knowledge base is stored as a connector instance of type
`KB`); its stats report `origin: COLLECTION`.

**Who can read them:** the creator of the instance and, for a team
instance, org admins. Stats use the same read gate as
`GET /connectors/{connectorId}`: anyone else, including an
admin reading another user's personal instance, gets `404`
("This connector was removed, or you no longer have access. ..."), so
the instance's existence is not confirmed.

An OAuth token holding `kb:read` instead of `connector:read` passes the scope check too.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorStats" method="get" path="/connectors/{connectorId}/stats" -->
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

    res, err := s.ConnectorInstances.GetConnectorStats(ctx, "<id>")
    if err != nil {
        log.Fatal(err)
    }
    if res.ConnectorStats != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                 | Type                                                                                                                                                                                      | Required                                                                                                                                                                                  | Description                                                                                                                                                                               |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                        | The context to use for the request.                                                                                                                                                       |
| `connectorID`                                                                                                                                                                             | `string`                                                                                                                                                                                  | :heavy_check_mark:                                                                                                                                                                        | Connector instance ID (`_key` of the instance) or knowledge base ID.<br/>Unlike the other instance routes, the ID is not checked against a<br/>pattern: an ID no instance has is answered `404`.<br/> |
| `opts`                                                                                                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                                                                                                  | :heavy_minus_sign:                                                                                                                                                                        | The options for this request.                                                                                                                                                             |

### Response

**[*operations.GetConnectorStatsResponse](../../models/operations/getconnectorstatsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ResyncConnector

Trigger a resync of records from a connector instance.

**Overview:**

Fetches content from the external source and updates local records. Use when you suspect data is out of sync.

Only a connector in the caller's list of active connectors
(`GET /connectors/active`, knowledge bases included) can be resynced.
Any other ID, including one that does not exist, is refused with `400`.
The reply only acknowledges that the resync event was published.

Fields of the body other than `connectorName` and `fullSync` are dropped without an error.

**Warning:** This can be resource-intensive for large connectors.

The scope check also accepts `kb:write` in place of `connector:write`.


### Example Usage

<!-- UsageSnippet language="go" operationID="resyncConnector" method="post" path="/connectors/{connectorId}/resync" -->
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

    res, err := s.ConnectorInstances.ResyncConnector(ctx, "<id>", components.ResyncConnectorRequestBody{
        ConnectorName: "GOOGLE_DRIVE",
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

| Parameter                                                                                                                                   | Type                                                                                                                                        | Required                                                                                                                                    | Description                                                                                                                                 |
| ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                       | [context.Context](https://pkg.go.dev/context#Context)                                                                                       | :heavy_check_mark:                                                                                                                          | The context to use for the request.                                                                                                         |
| `connectorID`                                                                                                                               | `string`                                                                                                                                    | :heavy_check_mark:                                                                                                                          | Connector instance ID. An ID that decodes to a path separator or<br/>another unsafe segment is refused with `400` before the token is checked.<br/> |
| `body`                                                                                                                                      | [components.ResyncConnectorRequestBody](../../models/components/resyncconnectorrequestbody.md)                                              | :heavy_check_mark:                                                                                                                          | Request body for resync connector                                                                                                           |
| `opts`                                                                                                                                      | [][operations.Option](../../models/operations/option.md)                                                                                    | :heavy_minus_sign:                                                                                                                          | The options for this request.                                                                                                               |

### Response

**[*operations.ResyncConnectorResponse](../../models/operations/resyncconnectorresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.ResyncConnectorConflict | 409                               | application/json                  |
| apierrors.ErrorResponse           | 400, 401, 403, 424                | application/json                  |
| apierrors.ErrorResponse           | 500, 503                          | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## StopConnectorSync

Ask the in-flight sync for a connector instance to stop.

**Overview:**

Returns as soon as the request is recorded; the sync halts at its next
interruptible point, which for a connector inside a long provider call
is when that call returns. `stopped` reports whether a sync was actually
running, and `false` is a normal answer rather than a failure.

Deliberately not refused while the connector is busy or locked: this is
the endpoint that has to work precisely then, including against a lock a
crashed process left behind. When nothing is running it also repairs a
stale SYNCING or FULL_SYNCING status, unless the service cannot tell a
live sync on another worker from a stale one, in which case it changes
nothing and says so.


### Example Usage

<!-- UsageSnippet language="go" operationID="stopConnectorSync" method="post" path="/connectors/{connectorId}/sync/stop" -->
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

    res, err := s.ConnectorInstances.StopConnectorSync(ctx, "<id>")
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

**[*operations.StopConnectorSyncResponse](../../models/operations/stopconnectorsyncresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |