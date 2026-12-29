# Connector

## Overview

Connector-related operations

### Available Operations

* [GetRecordContent](#getrecordcontent) - Get a record's full parsed content and metadata
* [NavigateKnowledgeGraph](#navigateknowledgegraph) - Browse the knowledge graph from a node
* [LookupRecordByIdentifier](#lookuprecordbyidentifier) - Resolve a URL, issue key or external ID to a Record ID

## GetRecordContent

Retrieve the full parsed content and metadata of a single record —
the same content PipesHub's own RAG/chat pipeline uses to answer
questions, returned directly instead of via chat.

**When to use this vs. the other record endpoints:**
- `GET /knowledgeBase/record/{recordId}` returns metadata only
  (name, type, indexing status, size) — no content.
- `GET /knowledgeBase/stream/record/{recordId}` returns the original,
  unparsed file bytes — use it to download/open the source file.
- **This endpoint** returns the record's full parsed content as a
  single plain-text `content` string (a metadata header, then the
  block/table text in reading order, then any foreign-key related
  tables) — use it when you need the record's actual textual/tabular
  content without downloading and re-parsing the original file yourself.

**Typical flow:** obtain a `recordId` from a `pipeshub_search` hit or
a chat citation's `recordId`, then call this endpoint to read the
full content when the search snippet or citation excerpt isn't
enough to answer the question.

**Reading part of a long record, or a whole Slack or email thread:**

With no query parameters the record is returned up to 140,000
characters (a longer one is cut and marked `truncated`), which for a
pull request with its diffs or a long document is a large response. Pass any of `maxChars`, `startBlock`, `startRecord`,
`query`, `mode` or `extract` for a budgeted read instead: the response stays within
`maxChars` and says how to continue (`nextStartBlock`, or
`nextStartRecord` for a thread). `query` makes a record too large for
the budget show its most relevant blocks first, with the skipped
ranges marked. `mode=thread` returns every message of the Slack
thread the record belongs to, oldest first, as far as the caller may
see them. A Slack record in no single thread (several channel
messages in one record, or a message without replies) returns itself,
then the replies of each thread its messages started; the first page
opens with a bracketed note saying which. For an email, `mode=thread`
returns the emails of its thread that the caller may open, oldest
first.

**Permission scoping:**

The requesting user/token must have access to the record; access is
verified via the knowledge graph before content is returned — a
caller with a valid scope but no access to this specific record gets
a `403`.

**A connected app with a limit:** the rendered text names nothing
outside the limit beside the record. A parent the limit leaves out
is not named: a budgeted read (any of `maxChars`, `startBlock`,
`startRecord`, `query`, `mode` or `extract`) leaves its
`External Parent ID` line out, and a read with none of them shows it
as `N/A`. A code file's `Path:`
line is left out unless the limit covers the whole app. Linked
records, related tables, a deal's orgs and products, and live Jira
parent, epic, sub-task and linked-issue lines appear only for
records inside the limit. `Web URL` is kept, though it can contain
folder names.


### Example Usage

<!-- UsageSnippet language="go" operationID="getRecordContent" method="get" path="/connectors/record/{recordId}/content" -->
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

    res, err := s.Connector.GetRecordContent(ctx, operations.GetRecordContentRequest{
        RecordID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.GetRecordContentResponseSchema != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [operations.GetRecordContentRequest](../../models/operations/getrecordcontentrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.GetRecordContentResponse](../../models/operations/getrecordcontentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 422 | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## NavigateKnowledgeGraph

Open a node in the knowledge graph and see what is inside it — a file
explorer across every connected source.

Call it with no `nodeId` for a flat listing of every record group and
record the caller can reach, newest first. This is a starting point to
pick a node from, not a roster of connected apps — app nodes are not
returned in a listing (except at the root of a limited connected app,
below), though an app's `id` is accepted as a `nodeId` and lists that
app's record groups. Pass a node's `id` to descend:
record groups contain records and folders, and a record contains its
own children — comments, attachments, sub-tasks — plus a `related`
section of cross-referenced records, such as the Confluence page linked
from a Jira ticket. `nodeId` is tolerant: a URL or an issue key such as
`PA-1787` is resolved to its record before navigating, so a link can be
pasted straight in without a separate lookup call.

The response carries a rendered `text` view — breadcrumbs, the current
node, the children listing, `Related:`, and a closing `Next:` line
naming a follow-up call. The structured fields carry the same
information for programmatic use.

**When to use this vs. the other record endpoints:**
- **This endpoint** is for structural exploration — "what is in this
  project", "what is attached to this ticket", "what else links to this
  page". It returns names, types and IDs; it never returns document
  text.
- `GET /connectors/record/{recordId}/content` returns one record's
  actual parsed text. Use it once navigation has identified the record
  you want to read.
- `GET /connectors/record/lookup` is the way in when you hold a URL or
  an issue key rather than a position in the tree.

**Typical flow:** call with no `nodeId` to see what is reachable → pass
a record group's `id` to list its records → take a row whose
`is_record` is true and call
`GET /connectors/record/{recordId}/content` to read it.

**Paging and depth:** results are paginated; `pagination.has_next`
tells you whether there is a next page. Request it by passing
`pagination.next_cursor` as `cursor`: a cursor resumes after the last
row of the page it came with, while `page` numbers stop at 50.
`pagination.total` is a lower bound when `pagination.total_capped` is
`true`. `depth` above 1 returns
all descendants down to that level as one flat list, each row carrying
its own `level`, instead of only direct children.

**Scope:** everything the caller can read, across both connectors and
Knowledge Base collections. No connector-level filter is applied — the
listing is bounded by per-node permissions, and for a connected app
with a limit by that limit too: no row, breadcrumb or related node
outside it is returned.

**A connected app with a limit:** with no `nodeId`, the root depends
on what the limit names.
- Whole sources (apps or collections) only: the usual flat root,
  every record group and record in those sources.
- Any spaces, folders or files, alone or beside whole sources: one
  row for each whole source, space (record group), folder and file
  the limit names, and nothing from inside them. `pagination.total`
  counts those rows, not the records inside them. `depth` is not
  applied on this call; pass a row's `id` as `nodeId` to open it.

**Permission scoping:**

`rows` and `related` carry only nodes the caller can see, and the
opened node itself is access-checked before any of its details are
returned. A node that does not exist and a node the caller cannot
access are deliberately indistinguishable — both return an empty view
rather than an error.

`breadcrumbs` is the exception: the ancestor trail is resolved by id
alone, without a permission check. For a record shared directly with
the caller, it can therefore name ancestors the caller cannot open.
Treat breadcrumb entries as labels, not as nodes guaranteed to be
navigable.

**A connected app with a limit:** the opened record's `context_block`, and each row's
`context_summary`, names nothing
outside the limit beside the record. Its `External Parent ID` reads
`N/A` for a parent the limit leaves out, and a code file's `Path:`
line is left out unless the limit covers the whole app. Linked
records, related tables, a deal's orgs and products, and live Jira
parent, epic, sub-task and linked-issue lines appear only for
records inside the limit. `Web URL` is kept, though it can contain
folder names.

**Connector and knowledge base nodes:** opening the `id` of a
connector instance the caller has no permission on in the graph (for
example one that has never synced, even for its creator) returns the
same empty view as a missing node. Opening a knowledge base at
`depth` 1 lists nothing; its records appear from `depth` 2.

An OAuth token holding `connector:read` instead of `kb:read` is accepted too.


### Example Usage

<!-- UsageSnippet language="go" operationID="navigateKnowledgeGraph" method="get" path="/connectors/navigate" -->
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

    res, err := s.Connector.NavigateKnowledgeGraph(ctx, operations.NavigateKnowledgeGraphRequest{
        CreatedAfter: pipeshub.Pointer("2026-01-15T08:00:00Z"),
        CreatedBefore: pipeshub.Pointer("2026-01-15T08:00:00Z"),
        ModifiedAfter: pipeshub.Pointer("2026-01-15T08:00:00Z"),
        ModifiedBefore: pipeshub.Pointer("2026-01-15T08:00:00Z"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.NavigateKnowledgeGraphResponseSchema != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.NavigateKnowledgeGraphRequest](../../models/operations/navigateknowledgegraphrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.NavigateKnowledgeGraphResponse](../../models/operations/navigateknowledgegraphresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## LookupRecordByIdentifier

Turn an external reference into the matching PipesHub record. Accepts a
pasted link, a Jira-style issue key, or a bare external system ID from
any connected source. Repeat `identifiers` to batch-resolve up to ten
in one call.

The response carries a rendered `text` view — each match's metadata
block followed by a `Next:` line naming a follow-up call. The structured
fields carry the same information for programmatic use.

**Accepted identifiers**
- Jira issue URL — `https://acme.atlassian.net/browse/PA-1787`
- Jira issue key — `PA-1787`
- Confluence page URL —
  `https://acme.atlassian.net/wiki/spaces/SD/pages/450625553/Agent+Loop`
- Google Drive / Docs URL — `https://docs.google.com/document/d/1AbC.../edit`
- Slack message link — `https://acme.slack.com/archives/C0123/p1720000000000100`
- Bare external system ID — `450625553`

**When to use this vs. the other record endpoints:**
- **This endpoint** converts an *external* reference into an internal
  Record ID. Reach for it whenever you meet a link or ticket key and
  need the record behind it.
- `GET /connectors/record/{recordId}/content` reads a record you have
  already identified. It needs an internal Record ID, which is exactly
  what this endpoint returns.
- `GET /connectors/navigate` browses the hierarchy when you have a
  position in the tree rather than a specific identifier.

**Typical flow:** call this with the reference, take a match's `id`
from the response, then call
`GET /connectors/record/{recordId}/content` to read the record.

**Multiple matches:** one identifier can legitimately match more than
one record — the same external ID may exist in several connected
instances. In that case the response sets `ambiguous: true` and
`matches` holds every candidate. Present the choice rather than taking
the first; `connectorName` narrows a retry.

**Misses are not errors.**

Only records the caller can see are returned, and a miss is a `200`
with an empty `matches` array and the input echoed in
`not_found_identifiers` — not a `404`. The identifier resolved to
nothing *or* to something the caller may not access; the two are
deliberately indistinguishable, because an identifier is
caller-supplied and guessable, and confirming existence would leak
records across organizations. `searched_connectors` names what was
covered, so a retry with `connectorName` is often the right next move.

**Scope:** resolution searches every connector the caller can access,
regardless of any source filter used elsewhere.

**A connected app with a limit:** each match's `context_block` names nothing
outside the limit beside the record. Its `External Parent ID` reads
`N/A` for a parent the limit leaves out, and a code file's `Path:`
line is left out unless the limit covers the whole app. Linked
records, related tables, a deal's orgs and products, and live Jira
parent, epic, sub-task and linked-issue lines appear only for
records inside the limit. `Web URL` is kept, though it can contain
folder names.

An OAuth token holding `connector:read` instead of `kb:read` is accepted too.


### Example Usage

<!-- UsageSnippet language="go" operationID="lookupRecordByIdentifier" method="get" path="/connectors/record/lookup" -->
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

    res, err := s.Connector.LookupRecordByIdentifier(ctx, []string{
        "<value 1>",
    }, pipeshub.Pointer("DRIVE"))
    if err != nil {
        log.Fatal(err)
    }
    if res.LookupRecordResponseSchema != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                            | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `identifiers`                                                                                                                                                                                                                                                                                                                                                                                                                                                 | []`string`                                                                                                                                                                                                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                            | The reference(s) to resolve: a URL, an issue key such as `PA-1787`, or a bare external system ID. Repeat the parameter to batch: `?identifiers=PA-1787&identifiers=PA-1788`. Maximum 10.                                                                                                                                                                                                                                                                      |
| `connectorName`                                                                                                                                                                                                                                                                                                                                                                                                                                               | `*string`                                                                                                                                                                                                                                                                                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                            | Optional hint that prioritises resolution order, e.g. `JIRA`, `CONFLUENCE`, `DRIVE`, `SLACK` (the `ConnectorNameEnum` values). Any other non-empty string is accepted too and simply matches no connector, so it changes nothing. It cannot widen the search beyond the connectors the caller can already access. Useful on a retry when a lookup came back empty. An empty or blank value is refused with `400` (the value is trimmed before it is checked). |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                            | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                 |

### Response

**[*operations.LookupRecordByIdentifierResponse](../../models/operations/lookuprecordbyidentifierresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |