# SemanticSearch

## Overview

Enterprise semantic search across all indexed knowledge with relevance scoring

### Available Operations

* [Retrieve](#retrieve) - Retrieve chunks with citations
* [Search](#search) - Perform semantic search
* [SearchHistory](#searchhistory) - Get search history
* [DeleteSearchHistory](#deletesearchhistory) - Clear all search history
* [GetSearchByID](#getsearchbyid) - Get search by ID
* [DeleteSearchByID](#deletesearchbyid) - Delete search by ID
* [ArchiveSearch](#archivesearch) - Archive a search
* [UnarchiveSearch](#unarchivesearch) - Unarchive a search
* [GrepRecords](#greprecords) - Find an exact string or regular expression
* [SearchEntities](#searchentities) - Search knowledge-graph entities
* [EntityNeighbors](#entityneighbors) - Get an entity's records, related entities and relation types

## Retrieve

Ranked passages ("chunks") for a query, each with its record and a
citation link, for building your own RAG pipeline or agent on
PipesHub. Results are filtered by the caller's permissions exactly as
`POST /search` is, and take the same `filters` and date bounds.

Unlike `POST /search`, nothing is stored: no search history and no
citation documents, so an application can call this on every request
it serves. The query text is always searched; `rewriteQuery` adds the
model's rewritten and expanded versions.

Nothing to find (no match, no accessible records, nothing indexed
yet) is a `200` with an empty `chunks` list and a `message` saying
why. When `filters` leave nothing the caller can read, the message
says so ("No documents you can access match these filters. ..."), so
a wrong id is not mistaken for an empty workspace.

`limit` is the most chunks returned. Fewer come back when fewer
passages match, or when a heading is joined to the passage after it
(see `RetrieveChunk.text`).

A search that takes longer than the server's search deadline (50
seconds by default) is stopped and answered `503`; see that response.
Every response, an error included, carries the request's id in the
`X-Request-Id` header: the caller's `X-Request-ID` with any character
outside `A-Za-z0-9._:-` removed and cut to 64 characters (`trace/42`
comes back as `trace42`), or a new one when none was sent or nothing
usable is left. Quote it when reporting a problem.

**Scope:** `semantic:write`. A token holding only `semantic:read` gets `403`, unlike
`POST /search`.


### Example Usage: basic

<!-- UsageSnippet language="go" operationID="retrieve" method="post" path="/retrieve" example="basic" -->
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

    res, err := s.SemanticSearch.Retrieve(ctx, components.RetrieveRequest{
        Query: "how do we roll back a canary?",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.RetrieveResponse != nil {
        // handle response
    }
}
```
### Example Usage: simple

<!-- UsageSnippet language="go" operationID="retrieve" method="post" path="/retrieve" example="simple" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.SemanticSearch.Retrieve(ctx, components.RetrieveRequest{
        Query: "how do we roll back a canary?",
        Filters: optionalnullable.From(&components.Filters{
            Kb: optionalnullable.From(pipeshub.Pointer([]string{
                "3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90",
            })),
        }),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.RetrieveResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                | Type                                                                     | Required                                                                 | Description                                                              |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| `ctx`                                                                    | [context.Context](https://pkg.go.dev/context#Context)                    | :heavy_check_mark:                                                       | The context to use for the request.                                      |
| `request`                                                                | [components.RetrieveRequest](../../models/components/retrieverequest.md) | :heavy_check_mark:                                                       | The request object to use for the request.                               |
| `opts`                                                                   | [][operations.Option](../../models/operations/option.md)                 | :heavy_minus_sign:                                                       | The options for this request.                                            |

### Response

**[*operations.RetrieveResponse](../../models/operations/retrieveresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 422 | application/json        |
| apierrors.ErrorResponse | 500, 503, 504           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## Search

Run a semantic search across your organization's knowledge base.
Matching is meaning-based, so relevant results surface even when
the wording differs from the query.

Use optional `filters` to narrow the scope (see `Filters`):

- `filters.apps` — restrict to whole apps: connector instances
  (for example Google Drive or Confluence) and collections.
  `filters.kb` is the older name for collections and means the
  same.
- `filters.recordGroups` — restrict to record groups (a drive, a
  space, a project), each with the groups nested in it.
- `filters.records` — restrict to folders or records, each with
  everything under it.
- `filters.recordsExact` — restrict to records alone, without
  what is under them.

The keys are a union. With any of the last three present, an
absent or empty `apps` / `kb` means no whole app.

The response returns a `searchId` for the persisted search along
with ranked matches, each carrying a relevance score and the
source document's metadata. Past searches can be retrieved via
`GET /search`. With `saveHistory: false` nothing is saved and
there is no `searchId`. Nothing is saved either when the answer has
no `searchResults` and `storageIncomplete` is `true` (records matched
by name only, in `unindexedMatches`): a saved search keeps neither the
flag nor those matches, so it would read back later as a search that
matched nothing.

**Scopes:** an OAuth token needs `semantic:read` or `semantic:write`; either one is enough, so
the requirement below names the smaller one.


### Example Usage: filtered

<!-- UsageSnippet language="go" operationID="search" method="post" path="/search" example="filtered" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.SemanticSearch.Search(ctx, components.SemanticSearchRequest{
        Query: "API documentation examples",
        Filters: optionalnullable.From(&components.Filters{
            Apps: optionalnullable.From(pipeshub.Pointer([]string{
                "drive",
            })),
        }),
        Limit: pipeshub.Pointer[int64](20),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.SemanticSearchExecuteResponse != nil {
        // handle response
    }
}
```
### Example Usage: foundByNameOnly

<!-- UsageSnippet language="go" operationID="search" method="post" path="/search" example="foundByNameOnly" -->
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

    res, err := s.SemanticSearch.Search(ctx, components.SemanticSearchRequest{
        Query: "employee onboarding procedures",
        CreatedAfter: pipeshub.Pointer("2026-01-01"),
        CreatedBefore: pipeshub.Pointer("2026-03-31"),
        ModifiedAfter: pipeshub.Pointer("2026-09-01"),
        ModifiedBefore: pipeshub.Pointer("2026-09-30T23:59:59Z"),
        RewriteQuery: pipeshub.Pointer(false),
        Timeline: components.TimelineCreated.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.SemanticSearchExecuteResponse != nil {
        // handle response
    }
}
```
### Example Usage: simple

<!-- UsageSnippet language="go" operationID="search" method="post" path="/search" example="simple" -->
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

    res, err := s.SemanticSearch.Search(ctx, components.SemanticSearchRequest{
        Query: "company vacation policy",
        RewriteQuery: pipeshub.Pointer(false),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.SemanticSearchExecuteResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [components.SemanticSearchRequest](../../models/components/semanticsearchrequest.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.SearchResponse](../../models/operations/searchresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorResponse      | 400, 401, 403, 404, 409, 422 | application/json             |
| apierrors.ErrorResponse      | 500, 502, 503, 504           | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## SearchHistory

Retrieve the authenticated user's persisted search history.

Returns searches the user owns along with searches shared with them,
scoped to the caller's organization. Archived and deleted entries are
excluded. Citation references on this endpoint are returned as raw
identifier strings; use `GET /search/{searchId}` to fetch a single
search with its citations fully expanded.

Pagination defaults to `page=1, limit=20` (maximum `limit` is 100).
Results are sorted by most recent activity by default.

`pagination.totalCount` (and with it `totalPages` and `hasNextPage`)
counts the searches the listing itself holds: the caller's own and those
shared with them in their organization.

For a token limited to some knowledge, `query` is a short notice in
place of the search text, unless the search found something and the
token can reach all of it. `GET /search/{searchId}` does the same.


### Example Usage

<!-- UsageSnippet language="go" operationID="searchHistory" method="get" path="/search" -->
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

    res, err := s.SemanticSearch.SearchHistory(ctx, operations.SearchHistoryRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.SemanticSearchHistoryResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [operations.SearchHistoryRequest](../../models/operations/searchhistoryrequest.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.SearchHistoryResponse](../../models/operations/searchhistoryresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.BadRequestError                  | 400                                        | application/json                           |
| apierrors.UnauthorizedError                | 401                                        | application/json                           |
| apierrors.ForbiddenError                   | 403                                        | application/json                           |
| apierrors.SearchHistoryInternalServerError | 500                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## DeleteSearchHistory

Permanently delete every persisted search row the authenticated
user owns, along with the citation rows those searches reference.
The action cannot be undone. Searches other users shared with the
caller are left alone.

Scoped to the caller's org; archived searches are deleted too. The
optional `shared`, `startDate` and `endDate` query filters narrow
what is deleted; `search` is validated but has no effect. If nothing
matches, the endpoint returns `404` rather than a successful no-op.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteSearchHistory" method="delete" path="/search" -->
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

    res, err := s.SemanticSearch.DeleteSearchHistory(ctx, nil, nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                            | Type                                                                                                                                                                 | Required                                                                                                                                                             | Description                                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                | :heavy_check_mark:                                                                                                                                                   | The context to use for the request.                                                                                                                                  |
| `search`                                                                                                                                                             | `*string`                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                   | Validated, then dropped: a stored search has no title to match, so it never narrows<br/>the deletion. More than 1000 characters, or HTML markup, is refused with `400`.<br/> |
| `shared`                                                                                                                                                             | [*operations.DeleteSearchHistoryShared](../../models/operations/deletesearchhistoryshared.md)                                                                        | :heavy_minus_sign:                                                                                                                                                   | Restrict the deletion to rows with this `isShared` value. `'true'` / `'1'` and<br/>`'false'` / `'0'`, case-insensitive; anything else is refused with `400`.<br/>    |
| `startDate`                                                                                                                                                          | `*string`                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                   | ISO 8601 date or date-time lower bound for `createdAt`. A value JavaScript's `Date`<br/>cannot parse is refused with `400`.<br/>                                     |
| `endDate`                                                                                                                                                            | `*string`                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                   | ISO 8601 date or date-time upper bound for `createdAt`. A value JavaScript's `Date`<br/>cannot parse is refused with `400`.<br/>                                     |
| `opts`                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                             | :heavy_minus_sign:                                                                                                                                                   | The options for this request.                                                                                                                                        |

### Response

**[*operations.DeleteSearchHistoryResponse](../../models/operations/deletesearchhistoryresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetSearchByID

Retrieve a previously persisted search by its id, scoped to the
caller's org. The caller must own the search or have it shared with
them; archived searches are not returned.

The response body is always an **array** containing zero or one
persisted search document. An unknown id, a search the caller
cannot see, an archived search, or one that fails a query filter
all return an empty array with a `200` status — this route never
answers `404`, so callers should check the array length.

The optional `shared`, `startDate` and `endDate` query filters are
applied to the one search; `search` is validated but has no effect.


### Example Usage

<!-- UsageSnippet language="go" operationID="getSearchById" method="get" path="/search/{searchId}" -->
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

    res, err := s.SemanticSearch.GetSearchByID(ctx, operations.GetSearchByIDRequest{
        SearchID: "<value>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PersistedSemanticSearchEnvelope != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [operations.GetSearchByIDRequest](../../models/operations/getsearchbyidrequest.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.GetSearchByIDResponse](../../models/operations/getsearchbyidresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteSearchByID

Permanently delete a single persisted search row, plus every
citation row referenced by its `citationIds`. Only the owner can
delete it; a user the search was shared with gets `404`.

Scoped to the caller's org. An archived search is deleted too; an
already-deleted one is `404`.
The optional `shared`, `startDate` and `endDate` query filters must
also match, otherwise `404`; `search` is validated but has no effect.

**Scope:** `semantic:delete`. The default scope set of a new personal access token leaves it
out; ask for it when creating the token.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteSearchById" method="delete" path="/search/{searchId}" -->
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

    res, err := s.SemanticSearch.DeleteSearchByID(ctx, operations.DeleteSearchByIDRequest{
        SearchID: "<value>",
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

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [operations.DeleteSearchByIDRequest](../../models/operations/deletesearchbyidrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.DeleteSearchByIDResponse](../../models/operations/deletesearchbyidresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ArchiveSearch

Archive a specific search result. Archived searches are hidden
from the search history and from `GET /search/{searchId}`, and
cannot be shared or unshared until they are unarchived. They can
still be deleted.

Only the owner can archive it; a user the search was shared with
gets `404`.


### Example Usage

<!-- UsageSnippet language="go" operationID="archiveSearch" method="patch" path="/search/{searchId}/archive" -->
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

    res, err := s.SemanticSearch.ArchiveSearch(ctx, operations.ArchiveSearchRequest{
        SearchID: "<value>",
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [operations.ArchiveSearchRequest](../../models/operations/archivesearchrequest.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.ArchiveSearchResponse](../../models/operations/archivesearchresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UnarchiveSearch

Restore a previously archived search result back to the active search history.
Only the owner can unarchive it.


### Example Usage

<!-- UsageSnippet language="go" operationID="unarchiveSearch" method="patch" path="/search/{searchId}/unarchive" -->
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

    res, err := s.SemanticSearch.UnarchiveSearch(ctx, operations.UnarchiveSearchRequest{
        SearchID: "<value>",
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
| `request`                                                                              | [operations.UnarchiveSearchRequest](../../models/operations/unarchivesearchrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.UnarchiveSearchResponse](../../models/operations/unarchivesearchresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GrepRecords

Find records whose text contains an exact string or matches a regular
expression, and return the matching lines with their line numbers and
surrounding lines. Use it for identifiers, error codes, ticket keys and
code, where meaning-based search ranks the wrong things.

The pattern is literal text unless `regex` is `true`, when it is a
regular expression (see `regex` on the request for what is refused).
Matching ignores case unless `caseSensitive` is `true`. Any characters
can be searched, including `<`, `>`, `&`, `;` and `->`. A pattern that
is one line, at most 500 characters, and a valid regular expression is
accepted.

**Who can see what:** only records the caller can read are searched and
returned, decided by the same access check as `POST /search`. A record
the caller cannot read is never counted or named.

**Scope:** `filters.apps` and `filters.kb` limit the search to
connectors and collections, as in `POST /search`. `paths` keeps only
records whose name (or, for code, file path) matches a shell-style
glob such as `*.py`. `filters.apps` or `filters.kb` ids the caller
cannot reach are ignored; if none remain the result is empty.
Exact-text search does not apply `filters.people`:
a request with it returns no records, with `coverage.complete`
`false` and a `coverage.note` that says so.

**Scopes:** a token with `semantic:read` or `semantic:write` may call
this; it only reads.

**Line numbers:** for source code they are the file's own line numbers,
and each match names the enclosing function or class in `symbol` when
the record was indexed as code. For other records they count lines of
the record's indexed text.

**Completeness:** searching and reading the records stops at
`timeBudgetMs`; the access check that decides which records the caller
can read has no deadline of its own. When it stopped early or could not cover every
source, `coverage.complete` is `false` and `coverage.note` says what was
missed; a record missing from the result is then not evidence that the
text is absent. `coverage` describes only records the caller can read. Nothing is saved
to search history.

Needs local file storage; otherwise `501`.


### Example Usage: literal

<!-- UsageSnippet language="go" operationID="grepRecords" method="post" path="/search/grep" example="literal" -->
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

    res, err := s.SemanticSearch.GrepRecords(ctx, components.GrepRequest{
        Pattern: "compute_invoice_total_v2",
        Limit: pipeshub.Pointer[int64](10),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.GrepResponse != nil {
        // handle response
    }
}
```
### Example Usage: regex

<!-- UsageSnippet language="go" operationID="grepRecords" method="post" path="/search/grep" example="regex" -->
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

    res, err := s.SemanticSearch.GrepRecords(ctx, components.GrepRequest{
        Pattern: "def \\w+_v2\\(",
        Regex: pipeshub.Pointer(true),
        Paths: []string{
            "*.py",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.GrepResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                        | Type                                                             | Required                                                         | Description                                                      |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `ctx`                                                            | [context.Context](https://pkg.go.dev/context#Context)            | :heavy_check_mark:                                               | The context to use for the request.                              |
| `request`                                                        | [components.GrepRequest](../../models/components/greprequest.md) | :heavy_check_mark:                                               | The request object to use for the request.                       |
| `opts`                                                           | [][operations.Option](../../models/operations/option.md)         | :heavy_minus_sign:                                               | The options for this request.                                    |

### Response

**[*operations.GrepRecordsResponse](../../models/operations/greprecordsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 422      | application/json        |
| apierrors.ErrorResponse | 500, 501, 503, 504      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## SearchEntities

Find entities in the organisation's knowledge graph by name or meaning:
departments, categories, subcategories, topics, languages, record
groups (a drive, a space, a project), record titles, people
(`person`: members of the organisation named by records) and
organisations (`organization`, such as CRM accounts) and, where
named-entity extraction is on, other named entities (`named_entity`).
`entityTypes` narrows the search to some of these kinds.

Only entities connected to records the caller can read are returned,
decided by the same access check as the assistant's entity tools. Each
result carries an `entityId` and `entityType`; pass both to
`POST /search/entities/neighbors` to see the records and related
entities around it (not for `person` or `organization` results, which
that call refuses).


### Example Usage

<!-- UsageSnippet language="go" operationID="searchEntities" method="post" path="/search/entities" example="topic" -->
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

    res, err := s.SemanticSearch.SearchEntities(ctx, components.EntitySearchRequest{
        Query: "payments",
        EntityTypes: []components.EntitySearchResultType{
            components.EntitySearchResultTypeTopic,
            components.EntitySearchResultTypeCategory,
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EntitySearchResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                        | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `ctx`                                                                            | [context.Context](https://pkg.go.dev/context#Context)                            | :heavy_check_mark:                                                               | The context to use for the request.                                              |
| `request`                                                                        | [components.EntitySearchRequest](../../models/components/entitysearchrequest.md) | :heavy_check_mark:                                                               | The request object to use for the request.                                       |
| `opts`                                                                           | [][operations.Option](../../models/operations/option.md)                         | :heavy_minus_sign:                                                               | The options for this request.                                                    |

### Response

**[*operations.SearchEntitiesResponse](../../models/operations/searchentitiesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 503, 504           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## EntityNeighbors

Walk one step out from an entity: the records connected to it that the
caller can read (newest first), the other entities those records are
tagged with or mention (most shared first), and the relation types
that join them (`belongsToCategory`, `belongsToTopic`,
`belongsToLanguage`, `belongsToDepartment`, `mentionsEntity`).

Related entities are counted over the records listed in the same
response, never over records the caller cannot read. An entity the
caller cannot reach and an entity with no readable records answer the
same way: empty lists. Use `cursor` to page the records.


### Example Usage

<!-- UsageSnippet language="go" operationID="entityNeighbors" method="post" path="/search/entities/neighbors" example="topic" -->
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

    res, err := s.SemanticSearch.EntityNeighbors(ctx, components.EntityNeighborsRequest{
        EntityID: "0c9b3e0e-6f4e-4f07-a6d3-2a8c1d7e9b11",
        EntityType: components.EntityNeighborsRequestEntityTypeTopic,
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EntityNeighborsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [components.EntityNeighborsRequest](../../models/components/entityneighborsrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.EntityNeighborsResponse](../../models/operations/entityneighborsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 503, 504           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |