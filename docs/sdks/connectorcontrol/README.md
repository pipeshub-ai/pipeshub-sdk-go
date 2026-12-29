# ConnectorControl

## Overview

Enable/disable connectors for sync or agent functionality

### Available Operations

* [ToggleConnector](#toggleconnector) - Toggle connector sync or agent

## ToggleConnector

Turn a connector's sync or agent use on or off. Send `enabled` with the state you
want: a call for the state the connector is already in changes nothing and answers
`changed: false`, so a request can be sent again safely after a dropped connection
or a timeout. Without `enabled` the call flips the current state (on when off, off
when on); sent twice, that turns the connector back, so read `isActive` /
`isAgentActive` first. Turning sync on starts the first sync.

**Toggle Types:**

- `sync` - data synchronization
- `agent` - use by AI agents

**Before Sync Can Be Turned On:**

- The connector is configured (`isConfigured: true`)
- OAuth connectors: sign-in has completed
- The connection test against the source passes
- For agent: the connector supports agents (`supportsAgent: true`)
- Local FS: must be enabled from the owner device via the desktop app, which sends `deviceId` and `deviceName`. The first enable claims that device as owner.

**Permissions:**

- Team scope: Requires admin
- Personal scope: Only creator can toggle


### Example Usage

<!-- UsageSnippet language="go" operationID="toggleConnector" method="post" path="/connectors/{connectorId}/toggle" -->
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

    res, err := s.ConnectorControl.ToggleConnector(ctx, "<id>", components.ConnectorToggleRequest{
        Type: components.ConnectorToggleRequestTypeSync,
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
| `connectorID`                                                                          | `string`                                                                               | :heavy_check_mark:                                                                     | Connector instance ID                                                                  |
| `body`                                                                                 | [components.ConnectorToggleRequest](../../models/components/connectortogglerequest.md) | :heavy_check_mark:                                                                     | Request payload                                                                        |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.ToggleConnectorResponse](../../models/operations/toggleconnectorresponse.md), error**

### Errors

| Error Type                               | Status Code                              | Content Type                             |
| ---------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| apierrors.ToggleConnectorConflict        | 409                                      | application/json                         |
| apierrors.ErrorResponse                  | 400, 401, 403, 404, 424                  | application/json                         |
| apierrors.ToggleConnectorTooManyRequests | 429                                      | application/json                         |
| apierrors.ErrorResponse                  | 500, 502, 503, 504                       | application/json                         |
| apierrors.APIError                       | 4XX, 5XX                                 | \*/\*                                    |