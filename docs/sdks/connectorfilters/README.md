# ConnectorFilters

## Overview

Dynamic filter options for selecting which data to sync

### Available Operations

* [GetConnectorFilters](#getconnectorfilters) - Get filter options
* [~~SaveConnectorFilters~~](#saveconnectorfilters) - Save filter selections (deprecated) :warning: **Deprecated**
* [GetFilterFieldOptions](#getfilterfieldoptions) - Get dynamic filter options

## GetConnectorFilters

Get available filter options for a connector.

**Overview:**

Returns filter fields that can be used to limit what data is synced.
For example, a Google Drive connector might offer filters for
specific folders or file types.

**Dynamic Filters:**

Some filter fields have `dynamic: true` (i.e.
`optionSourceType: dynamic`), meaning their options are
loaded separately via the filter options endpoint.
For such fields, call
`GET /connectors/{connectorId}/filters/{filterKey}/options`.
When scoping options to a specific parent (e.g. GitLab projects within
a selected group), pass the parent paths via the
`contextGroupPath` query parameter on that endpoint.

**Which connectors answer:**

An `OAUTH` connector answers once it has completed sign-in. A connector with
any other auth type (`API_TOKEN`, `BEARER_TOKEN`,
`OAUTH_ADMIN_CONSENT`, `BASIC_AUTH`, `ACCESS_KEY`,
`KEY_PAIR`, `IAM_ROLE`, `ACCOUNT_KEY`, `CONNECTION_STRING`, `ENTRA_ID`, `CUSTOM`) answers once its settings,
including the auth section, are saved. A `NONE` connector (for example RSS)
needs saved settings but no auth section. Otherwise the request is refused with
`400`.


### Example Usage

<!-- UsageSnippet language="go" operationID="getConnectorFilters" method="get" path="/connectors/{connectorId}/filters" -->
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

    res, err := s.ConnectorFilters.GetConnectorFilters(ctx, "<id>")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                    | Type                                                                                                                                                                                         | Required                                                                                                                                                                                     | Description                                                                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                           | The context to use for the request.                                                                                                                                                          |
| `connectorID`                                                                                                                                                                                | `string`                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                           | Connector instance ID: 1-64 letters, digits, `_` or `-`<br/>(`400 VALIDATION_ERROR` otherwise). An ID that decodes to an unsafe<br/>path segment is refused with `400` before the token is checked.<br/> |
| `opts`                                                                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                           | The options for this request.                                                                                                                                                                |

### Response

**[*operations.GetConnectorFiltersResponse](../../models/operations/getconnectorfiltersresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ~~SaveConnectorFilters~~

**Deprecated.** Save filters with
`PUT /connectors/{connectorId}/config/filters-sync` instead, which is what the
PipesHub app uses. That route takes `{sync?, filters?: {sync, indexing}}`. It ignores the
flat `filters` map this one takes: the call still returns 200, but nothing is saved.
It also refuses while the connector is active, so disable it first.
This endpoint will be removed in a future release.

What this endpoint saves goes to `filters.values`, which sync does not read:
sync reads `filters.sync` and `filters.indexing`.

Save the user's filter selections for a connector.

**Request:**

`filters` must hold at least one entry: `{"filters": {}}` is
refused with `400`. The server stores whatever it is given under the
connector's saved filter values without checking it against the filter schema.
Use `PUT /connectors/{connectorId}/config/filters-sync` to save typed
sync and indexing filters.


> :warning: **DEPRECATED**: Use PUT /connectors/{connectorId}/config/filters-sync instead, with a body of {sync?, filters?: {sync, indexing}} (the flat filters map this route takes is ignored there: the call returns 200 and saves none of it), and only while the connector is disabled. This endpoint will be removed in a future release..

### Example Usage

<!-- UsageSnippet language="go" operationID="saveConnectorFilters" method="post" path="/connectors/{connectorId}/filters" -->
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

    res, err := s.ConnectorFilters.SaveConnectorFilters(ctx, "<id>", components.SaveConnectorFiltersRequest{
        Filters: map[string]any{
            "folders": []any{
                map[string]any{
                    "id": "folder_123",
                    "name": "Documents",
                },
                map[string]any{
                    "id": "folder_456",
                    "name": "Reports",
                },
            },
            "fileTypes": []any{
                "pdf",
                "docx",
            },
            "modifiedAfter": "2024-01-01",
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

| Parameter                                                                                                                                                                                                            | Type                                                                                                                                                                                                                 | Required                                                                                                                                                                                                             | Description                                                                                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                                  |
| `connectorID`                                                                                                                                                                                                        | `string`                                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                                   | Connector instance ID. Unlike `GET` on this path, not checked for<br/>shape: an ID that matches no instance is a `404`. An ID that decodes<br/>to an unsafe path segment is refused with `400` before the token is checked.<br/> |
| `body`                                                                                                                                                                                                               | [components.SaveConnectorFiltersRequest](../../models/components/saveconnectorfiltersrequest.md)                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                   | Request payload                                                                                                                                                                                                      |
| `opts`                                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                                   | The options for this request.                                                                                                                                                                                        |

### Response

**[*operations.SaveConnectorFiltersResponse](../../models/operations/saveconnectorfiltersresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetFilterFieldOptions

Get options for a dynamic filter field with pagination.

**Overview:**

For filters with `optionSourceType: dynamic`, options are loaded
from the connected service. This supports pagination and search. The
connector is started on demand with its saved credentials, so the
connected service must be reachable.

**Scoped options (GitLab):**

When fetching options for the `project_ids` filter key, pass
one or more `contextGroupPath` query parameters to restrict
the returned repositories to those that belong to the specified GitLab
group namespace paths (e.g. `myorg/team`). This is used to
populate the project filter after the user has selected groups. Other
connectors accept and ignore both group path parameters.

**Examples:**

- Google Drive folders list
- Slack channels list
- Confluence spaces list
- GitLab groups list (`filterKey=group_ids`)
- GitLab projects scoped to groups (`filterKey=project_ids&contextGroupPath=myorg/team`)

**Labels of saved values:**

Pass the values a filter has saved as repeated `ids` parameters to get their labels instead of a
page of options, so a form can show them again (a renamed folder shows its new name). The answer holds one
option per value that still names something, with that value as its `id`, and `missing`
lists the values that name nothing any more. A connector that cannot look a filter's values up answers no
options and no `missing`.

Query parameters other than the seven below are dropped without an error.


### Example Usage

<!-- UsageSnippet language="go" operationID="getFilterFieldOptions" method="get" path="/connectors/{connectorId}/filters/{filterKey}/options" -->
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

    res, err := s.ConnectorFilters.GetFilterFieldOptions(ctx, operations.GetFilterFieldOptionsRequest{
        ConnectorID: "<id>",
        FilterKey: "buckets",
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
| `request`                                                                                          | [operations.GetFilterFieldOptionsRequest](../../models/operations/getfilterfieldoptionsrequest.md) | :heavy_check_mark:                                                                                 | The request object to use for the request.                                                         |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.GetFilterFieldOptionsResponse](../../models/operations/getfilterfieldoptionsresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.ErrorResponse                        | 400, 401, 403, 404, 409                        | application/json                               |
| apierrors.GetFilterFieldOptionsTooManyRequests | 429                                            | application/json                               |
| apierrors.ErrorResponse                        | 500, 502, 503, 504                             | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |