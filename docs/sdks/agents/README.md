# Agents

## Overview

Custom AI agents with specialized capabilities and tool integrations

### Available Operations

* [ListAgents](#listagents) - List agents
* [CreateAgent](#createagent) - Create agent
* [GetAgent](#getagent) - Get agent
* [UpdateAgent](#updateagent) - Update agent
* [DeleteAgent](#deleteagent) - Delete agent
* [ListAgentArchivedConversationsGrouped](#listagentarchivedconversationsgrouped) - List archived agent conversations grouped by agent
* [ListAgentConversationArchives](#listagentconversationarchives) - List archived conversations for an agent
* [UploadAgentConversationChatAttachments](#uploadagentconversationchatattachments) - Upload agent chat attachments
* [DeleteAgentConversationChatAttachment](#deleteagentconversationchatattachment) - Delete an agent chat attachment
* [StreamAgentConversation](#streamagentconversation) - Create agent conversation with streaming response
* [StreamAgentConversationMessage](#streamagentconversationmessage) - Add message to agent conversation with streaming response
* [RegenerateAgentConversationMessage](#regenerateagentconversationmessage) - Regenerate agent conversation message
* [ForkAgentConversation](#forkagentconversation) - Fork agent conversation from a message
* [CancelAgentConversationStream](#cancelagentconversationstream) - Cancel an in-flight agent chat stream
* [UpdateAgentConversationMessageFeedback](#updateagentconversationmessagefeedback) - Submit feedback for an agent message
* [AddAgentConversationMessage](#addagentconversationmessage) - Add message to agent conversation (non-streaming)
* [ArchiveAgentConversation](#archiveagentconversation) - Archive an agent conversation
* [UnarchiveAgentConversation](#unarchiveagentconversation) - Unarchive an agent conversation
* [UpdateAgentConversationTitle](#updateagentconversationtitle) - Update agent conversation title
* [DeleteAgentConversationByID](#deleteagentconversationbyid) - Delete an agent conversation
* [GetAgentConversationByID](#getagentconversationbyid) - Get agent conversation by ID
* [ListAgentConversations](#listagentconversations) - List agent conversations
* [CreateAgentConversation](#createagentconversation) - Create agent conversation (non-streaming)

## ListAgents

Retrieve a paginated list of agents available to the authenticated user.
A connected app with a knowledge limit is shown a knowledge source outside its limit by its id,
without its name or the titles of its folders and files.

**Overview**

Returns agents accessible through direct, team, or org-level permissions.
Search is performed across agent name, description, and tags. Sorting and
pagination are applied by the AI backend and the resulting envelope is
forwarded unchanged by the Node gateway.

**Gateway contract**

The Node route supports only these query params: `page`, `limit`, `search`,
`sort_by`, and `sort_order`.

The Python backend also understands `isDeleted`, but this gateway route
does not forward it, so it is not part of the public API contract here.
Any other query parameter is ignored, not refused.


### Example Usage

<!-- UsageSnippet language="go" operationID="listAgents" method="get" path="/agents" example="success" -->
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

    res, err := s.Agents.ListAgents(ctx, operations.ListAgentsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentListResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                    | Type                                                                         | Required                                                                     | Description                                                                  |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `ctx`                                                                        | [context.Context](https://pkg.go.dev/context#Context)                        | :heavy_check_mark:                                                           | The context to use for the request.                                          |
| `request`                                                                    | [operations.ListAgentsRequest](../../models/operations/listagentsrequest.md) | :heavy_check_mark:                                                           | The request object to use for the request.                                   |
| `opts`                                                                       | [][operations.Option](../../models/operations/option.md)                     | :heavy_minus_sign:                                                           | The options for this request.                                                |

### Response

**[*operations.ListAgentsResponse](../../models/operations/listagentsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 502, 503, 504      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateAgent

Create a new custom AI agent.

A connected app with a knowledge limit can attach only knowledge its limit covers; any other
source is a 400, as one that does not exist is.

**Overview:**
Agents are specialized AI assistants configured for specific tasks.
They can have custom system prompts, access to specific tools, and
be limited to certain knowledge bases.

**Agent Configuration:**
- **System prompt:** Instructions that define agent behavior
- **Tools:** Capabilities like web search, code execution, etc.
- **Knowledge bases:** Data sources the agent can access
- **Model config:** AI model settings (temperature, max tokens)

**Use Cases:**
- Customer support bot with product knowledge
- Code review assistant with repository access
- HR assistant with policy documents

**Scope:** `agent:write`. The default scope set of a new personal access token leaves it
out; ask for it when creating the token.


### Example Usage

<!-- UsageSnippet language="go" operationID="createAgent" method="post" path="/agents/create" -->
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

    res, err := s.Agents.CreateAgent(ctx, components.AgentCreateRequest{
        Name: "Product Support Agent",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentCreateResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `request`                                                                      | [components.AgentCreateRequest](../../models/components/agentcreaterequest.md) | :heavy_check_mark:                                                             | The request object to use for the request.                                     |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.CreateAgentResponse](../../models/operations/createagentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetAgent

Retrieve agent details by its unique key.
A connected app with a knowledge limit is shown a knowledge source outside its limit by its id,
without its name or the titles of its folders and files.

**Gateway not-found behavior:**
Unknown `agentKey`, lookup after soft-delete, and other AI-backend failures
that return 404 from the Python query service are surfaced by the Node
gateway as **HTTP 404** with an `ErrorResponse` body. An agent the caller
has no access to (another user's agent that is not shared) is also a
`404`, not a `403`.

The route reads no query parameter; any that is sent is ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="getAgent" method="get" path="/agents/{agentKey}" -->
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

    res, err := s.Agents.GetAgent(ctx, "customer-support-agent")
    if err != nil {
        log.Fatal(err)
    }
    if res.GetAgentResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `agentKey`                                               | `string`                                                 | :heavy_check_mark:                                       | Unique agent identifier                                  | customer-support-agent                                   |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetAgentResponse](../../models/operations/getagentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAgent

Apply a partial update to an existing agent configuration.

**Gateway contract**

The Node gateway validates the request body via Zod middleware before
forwarding to the Python agent service. The `agentKey` path param and
the request body are both validated. Query parameters are ignored by
the controller, and body fields the validator does not know are dropped
rather than refused. The body may be omitted: an empty update succeeds
and changes nothing.

**Update semantics**

A connected app with a knowledge limit can add only knowledge its limit covers; any other source is a
400. A source already on the agent that its limit does not cover whole stays as it is, whether
`knowledge` names it or not.

Only fields present in the request body are updated. `models` may be
omitted (the agent's existing models are kept), set to an empty array
(clears the agent's models so it falls back to the organization's
default LLM at chat time), or set to a non-empty array. When a
non-empty array is provided, the gateway Zod middleware requires at
least one object entry with `isReasoning: true`.

**Permissions**

The authenticated user must have `can_edit` on the agent (typically the
owner). Turning on `shareWithOrg` for an agent that is not shared also
needs `can_share`. Converting a regular agent into a service-account
agent (changing `isServiceAccount` from `false` to `true`) is limited
to the agent's owner or an organization administrator, because a
service-account agent searches with its creator's access unless it is
bound to a service account (`serviceAccountUserId`). A conversion
may turn on `shareWithOrg` in the same request without `can_share`.
Resending `isServiceAccount: true` for an agent that is already a
service-account agent needs no extra permission. Changing the
`knowledge` of a service-account agent that has no
`serviceAccountUserId` is also limited to its owner or an
administrator, because it searches with its creator's access. What
counts is what the agent can search: resending the same sources with
the same record-group and record limits, in any order or spelling, is
not a change, while adding or removing a source or changing its
limits, including narrowing one, is.

On a service-account agent bound to a service account, an editor who
is neither its owner nor an administrator may keep, narrow or remove a
team connector without an access limit, but not widen or lift its
limit. They may add one only with a limit, to items they can open,
and with access to that connector; adding it whole is the owner's or
an administrator's call, also when it was on the agent before. An
added connector they have no access to is answered with 400, like one
that does not exist.

**Success response**

Returns a lightweight success envelope only. Use
`GET /agents/{agentKey}` to read the persisted agent after an update.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateAgent" method="put" path="/agents/{agentKey}" -->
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

    res, err := s.Agents.UpdateAgent(ctx, "customer-support-agent", &components.AgentUpdateRequest{
        Name: pipeshub.Pointer("Renamed Agent"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentUpdateResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                       | Type                                                                            | Required                                                                        | Description                                                                     | Example                                                                         |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `ctx`                                                                           | [context.Context](https://pkg.go.dev/context#Context)                           | :heavy_check_mark:                                                              | The context to use for the request.                                             |                                                                                 |
| `agentKey`                                                                      | `string`                                                                        | :heavy_check_mark:                                                              | Unique agent identifier                                                         | customer-support-agent                                                          |
| `body`                                                                          | [*components.AgentUpdateRequest](../../models/components/agentupdaterequest.md) | :heavy_minus_sign:                                                              | Partial agent configuration fields to update                                    |                                                                                 |
| `opts`                                                                          | [][operations.Option](../../models/operations/option.md)                        | :heavy_minus_sign:                                                              | The options for this request.                                                   |                                                                                 |

### Response

**[*operations.UpdateAgentResponse](../../models/operations/updateagentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteAgent

Soft-delete an agent (tombstone) in the graph database.

**Overview:**
The Python query service marks the agent instance deleted inside a transaction.
List and search endpoints exclude tombstoned agents. Toolsets, tools, and
knowledge linked to the agent are not removed by this call.

**Permissions:**
Only the agent owner may delete (`can_delete` on the permission check).

**Warning:**
All conversations with this agent will become inaccessible.

**Gateway not-found behavior:**
Unknown `agentKey`, deleting an already-deleted agent, deleting another
user's agent that is not shared with the caller, and `GET /agents/{agentKey}`
after delete return **HTTP 404** with an `ErrorResponse` body.

The route reads neither a query nor a body; anything sent is ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAgent" method="delete" path="/agents/{agentKey}" -->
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

    res, err := s.Agents.DeleteAgent(ctx, "customer-support-agent")
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentDeleteResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                        | Type                                                             | Required                                                         | Description                                                      | Example                                                          |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `ctx`                                                            | [context.Context](https://pkg.go.dev/context#Context)            | :heavy_check_mark:                                               | The context to use for the request.                              |                                                                  |
| `agentKey`                                                       | `string`                                                         | :heavy_check_mark:                                               | Unique agent identifier (gateway Zod requires non-empty string). | customer-support-agent                                           |
| `opts`                                                           | [][operations.Option](../../models/operations/option.md)         | :heavy_minus_sign:                                               | The options for this request.                                    |                                                                  |

### Response

**[*operations.DeleteAgentResponse](../../models/operations/deleteagentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListAgentArchivedConversationsGrouped

Returns archived agent conversations for the current user, grouped by
`agentKey`, with pagination over agent groups. Excludes conversations
whose agent was soft-deleted upstream.


### Example Usage

<!-- UsageSnippet language="go" operationID="listAgentArchivedConversationsGrouped" method="get" path="/agents/conversations/show/archives" -->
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

    res, err := s.Agents.ListAgentArchivedConversationsGrouped(ctx, pipeshub.Pointer[int64](1), pipeshub.Pointer[int64](5))
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentArchivedGroupsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                            | Type                                                                                                                                                                 | Required                                                                                                                                                             | Description                                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                | :heavy_check_mark:                                                                                                                                                   | The context to use for the request.                                                                                                                                  |
| `agentPage`                                                                                                                                                          | `*int64`                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                   | 1-based page over agent groups. Values below 1 are read as 1 and a<br/>non-numeric value as the default; neither is refused.<br/>                                    |
| `agentLimit`                                                                                                                                                         | `*int64`                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                   | Agent groups per page. Values are clamped to 1..100 and a non-numeric<br/>value is read as the default; neither is refused. Each group carries at<br/>most 5 conversations.<br/> |
| `opts`                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                             | :heavy_minus_sign:                                                                                                                                                   | The options for this request.                                                                                                                                        |

### Response

**[*operations.ListAgentArchivedConversationsGroupedResponse](../../models/operations/listagentarchivedconversationsgroupedresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListAgentConversationArchives

Paginated list of the caller's archived conversations for the given agent
key. The `agentKey` is matched against the stored conversations only; the
agent itself is not looked up. On rows the caller does not own, `sharedWith`
is left out.

The query is strict: a parameter not listed here is refused with `400`
(`VALIDATION_ERROR` on `query`, "These fields aren't accepted here").


### Example Usage

<!-- UsageSnippet language="go" operationID="listAgentConversationArchives" method="get" path="/agents/{agentKey}/conversations/show/archives" -->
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

    res, err := s.Agents.ListAgentConversationArchives(ctx, operations.ListAgentConversationArchivesRequest{
        AgentKey: "<value>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentArchivedConversationListResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                          | Type                                                                                                               | Required                                                                                                           | Description                                                                                                        |
| ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                                              | :heavy_check_mark:                                                                                                 | The context to use for the request.                                                                                |
| `request`                                                                                                          | [operations.ListAgentConversationArchivesRequest](../../models/operations/listagentconversationarchivesrequest.md) | :heavy_check_mark:                                                                                                 | The request object to use for the request.                                                                         |
| `opts`                                                                                                             | [][operations.Option](../../models/operations/option.md)                                                           | :heavy_minus_sign:                                                                                                 | The options for this request.                                                                                      |

### Response

**[*operations.ListAgentConversationArchivesResponse](../../models/operations/listagentconversationarchivesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UploadAgentConversationChatAttachments

Multipart upload of chat attachment files (the MIME types listed on `files`) for
agent chat: up to 10 files, 5 MiB each (25 MiB for a presentation, 50 MiB per upload in all).
Proxies to the AI backend, and answers its refusals in the `ErrorResponse` envelope. A client
that disconnects while the upload is still running cancels it, and what it stored is removed; an
upload that had already finished keeps its attachments, though the client never receives them.
Optional `conversationId` associates uploads with an existing agent thread.


### Example Usage

<!-- UsageSnippet language="go" operationID="uploadAgentConversationChatAttachments" method="post" path="/agents/{agentKey}/conversations/attachments/upload" -->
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

    res, err := s.Agents.UploadAgentConversationChatAttachments(ctx, "<value>", operations.UploadAgentConversationChatAttachmentsRequestBody{
        Files: []operations.UploadAgentConversationChatAttachmentsFile{},
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ChatAttachmentUploadResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `agentKey`                                                                                                                                   | `string`                                                                                                                                     | :heavy_check_mark:                                                                                                                           | N/A                                                                                                                                          |
| `body`                                                                                                                                       | [operations.UploadAgentConversationChatAttachmentsRequestBody](../../models/operations/uploadagentconversationchatattachmentsrequestbody.md) | :heavy_check_mark:                                                                                                                           | Multipart form with attachment files and optional `conversationId`.                                                                          |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.UploadAgentConversationChatAttachmentsResponse](../../models/operations/uploadagentconversationchatattachmentsresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorResponse      | 400, 401, 403, 413, 422, 424 | application/json             |
| apierrors.ErrorResponse      | 500, 502, 503                | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## DeleteAgentConversationChatAttachment

Deletes a previously uploaded attachment by proxying `DELETE` to the query service
(`/api/v1/chat/attachments/{recordId}`). The Node handler always ends the response **without
a JSON body** on success (empty body); the **status code** is the upstream status, or **204**
if none is returned.

On validation failure in the gateway (invalid / blank path params), the response is **400**
with a small JSON error object. Same fire-and-forget semantics as
`DELETE /conversations/attachments/{recordId}` on the client.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAgentConversationChatAttachment" method="delete" path="/agents/{agentKey}/conversations/attachments/{recordId}" -->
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

    res, err := s.Agents.DeleteAgentConversationChatAttachment(ctx, "<value>", "<id>")
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `agentKey`                                                                     | `string`                                                                       | :heavy_check_mark:                                                             | Agent key path parameter. Must be non-empty.                                   |
| `recordID`                                                                     | `string`                                                                       | :heavy_check_mark:                                                             | Attachment record id (from the upload response). Must be non-blank after trim. |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.DeleteAgentConversationChatAttachmentResponse](../../models/operations/deleteagentconversationchatattachmentresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500, 502, 503           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## StreamAgentConversation

Start a new conversation with the specified agent and stream the AI
response as Server-Sent Events (SSE). The caller's access to the agent
is checked first; a refusal is a JSON error before the stream opens
and saves no conversation or message.
Then the first user message is saved and forwarded to the upstream
agent backend; subsequent tokens, tool calls, and lifecycle events are
emitted on the open SSE connection.

AG-UI is the sole wire protocol. The request must include
`chatMode`; see `AgentStreamSSEEvent` for the event vocabulary. The
server decides, in this one request, whether the durable agent harness
or the agent loop answers (see `Idempotency-Key`).


### Example Usage

<!-- UsageSnippet language="go" operationID="streamAgentConversation" method="post" path="/agents/{agentKey}/conversations/stream" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.Agents.StreamAgentConversation(ctx, "<value>", components.AgentStreamCreateConversationRequest{
        Query: "what are some latest tech news?",
        Filters: optionalnullable.From(&components.Filters{
            Apps: optionalnullable.From(pipeshub.Pointer([]string{
                "2605c882-61d4-4aa2-b480-a68c957c151d",
                "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",
            })),
            Kb: optionalnullable.From(pipeshub.Pointer([]string{
                "8747da12-4724-4a95-ac92-827b88d79647",
            })),
        }),
        AppliedFilters: &components.AppliedFiltersInput{
            Apps: []components.AppInput{
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "2605c882-61d4-4aa2-b480-a68c957c151d",
                        Name: pipeshub.Pointer("US Headlines, abcnews"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                        Name: pipeshub.Pointer("ABC News RSS"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",
                        Name: pipeshub.Pointer("Hacker news rss"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
            },
            Kb: []components.KbInput{
                components.CreateKbInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "8747da12-4724-4a95-ac92-827b88d79647",
                        Name: pipeshub.Pointer("Siddhant Ota's Private"),
                        NodeType: pipeshub.Pointer("recordGroup"),
                        Connector: pipeshub.Pointer("KB"),
                    },
                ),
            },
        },
        ChatMode: components.AgentStreamCreateConversationRequestChatModeQuick.ToPointer(),
        ModelKey: pipeshub.Pointer("5c1832f4-fa19-4167-b913-307fad3a6551"),
        ModelName: pipeshub.Pointer("gpt-5.6-luna"),
        ModelFriendlyName: pipeshub.Pointer("GPT 5.4 mini"),
        Timezone: pipeshub.Pointer("Asia/Kolkata"),
        CurrentTime: types.MustNewTimeFromString("2026-05-19T12:58:01+05:30"),
        Tools: []string{},
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentStreamSSEEvent != nil {
        defer res.AgentStreamSSEEvent.Close()

        for res.AgentStreamSSEEvent.Next() {
            event := res.AgentStreamSSEEvent.Value()
            log.Print(event)
            // Handle the event
	      }
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `agentKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Stable key identifying the agent that owns this conversation.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `body`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [components.AgentStreamCreateConversationRequest](../../models/components/agentstreamcreateconversationrequest.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Initial turn payload for the new agent conversation stream.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | {<br/>"query": "what are some latest tech news?",<br/>"modelKey": "5c1832f4-fa19-4167-b913-307fad3a6551",<br/>"modelName": "gpt-5.6-luna",<br/>"modelFriendlyName": "GPT 5.4 mini",<br/>"chatMode": "quick",<br/>"timezone": "Asia/Kolkata",<br/>"currentTime": "2026-05-19T12:58:01+05:30",<br/>"tools": [],<br/>"filters": {<br/>"apps": [<br/>"2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"aeab9ddc-fb9b-47c8-ad98-bd4744e19555"<br/>],<br/>"kb": [<br/>"8747da12-4724-4a95-ac92-827b88d79647"<br/>]<br/>},<br/>"appliedFilters": {<br/>"apps": [<br/>{<br/>"id": "2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"name": "US Headlines, abcnews",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"name": "ABC News RSS",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",<br/>"name": "Hacker news rss",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>}<br/>],<br/>"kb": [<br/>{<br/>"id": "8747da12-4724-4a95-ac92-827b88d79647",<br/>"name": "Siddhant Ota's Private",<br/>"nodeType": "recordGroup",<br/>"connector": "KB"<br/>}<br/>]<br/>}<br/>} |
| `idempotencyKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `*string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Names this turn so a client can send it again without a second run:<br/>a turn the durable agent harness admitted under the same key streams<br/>that run again. Without it, the body's `runId` names the turn.<br/>1-128 characters of `A-Z a-z 0-9 . _ : -`; anything else is a `400`.<br/>                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |

### Response

**[*operations.StreamAgentConversationResponse](../../models/operations/streamagentconversationresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorResponse      | 400, 401, 403, 404, 409, 424 | application/json             |
| apierrors.ErrorResponse      | 500, 503                     | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## StreamAgentConversationMessage

Append a user message to an existing agent conversation and stream the
assistant reply over SSE.

AG-UI is the sole wire protocol. The request must include
`chatMode`; see `AgentMessageStreamSSEEvent` for the event
vocabulary. The server decides, in this one request, whether the
durable agent harness or the agent loop answers.


### Example Usage

<!-- UsageSnippet language="go" operationID="streamAgentConversationMessage" method="post" path="/agents/{agentKey}/conversations/{conversationId}/messages/stream" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.Agents.StreamAgentConversationMessage(ctx, "<value>", "<value>", components.AgentAddMessageStreamRequest{
        Query: "can you elaborate on the latest headlines?",
        Filters: optionalnullable.From(&components.Filters{
            Apps: optionalnullable.From(pipeshub.Pointer([]string{
                "2605c882-61d4-4aa2-b480-a68c957c151d",
                "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
            })),
            Kb: optionalnullable.From(pipeshub.Pointer([]string{
                "8747da12-4724-4a95-ac92-827b88d79647",
            })),
        }),
        AppliedFilters: &components.AppliedFiltersInput{
            Apps: []components.AppInput{
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "2605c882-61d4-4aa2-b480-a68c957c151d",
                        Name: pipeshub.Pointer("US Headlines, abcnews"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                        Name: pipeshub.Pointer("ABC News RSS"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
            },
            Kb: []components.KbInput{
                components.CreateKbInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "8747da12-4724-4a95-ac92-827b88d79647",
                        Name: pipeshub.Pointer("Siddhant Ota's Private"),
                        NodeType: pipeshub.Pointer("recordGroup"),
                        Connector: pipeshub.Pointer("KB"),
                    },
                ),
            },
        },
        ChatMode: components.AgentAddMessageStreamRequestChatModeQuick.ToPointer(),
        ModelKey: pipeshub.Pointer("5c1832f4-fa19-4167-b913-307fad3a6551"),
        ModelName: pipeshub.Pointer("gpt-5.6-luna"),
        ModelFriendlyName: pipeshub.Pointer("GPT 5.4 mini"),
        Timezone: pipeshub.Pointer("Asia/Kolkata"),
        CurrentTime: types.MustNewTimeFromString("2026-05-19T12:58:01+05:30"),
        Tools: []string{},
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentMessageStreamSSEEvent != nil {
        defer res.AgentMessageStreamSSEEvent.Close()

        for res.AgentMessageStreamSSEEvent.Next() {
            event := res.AgentMessageStreamSSEEvent.Value()
            log.Print(event)
            // Handle the event
	      }
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `agentKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | N/A                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `conversationID`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | N/A                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `body`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [components.AgentAddMessageStreamRequest](../../models/components/agentaddmessagestreamrequest.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Follow-up message payload for the agent conversation stream.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | {<br/>"query": "can you elaborate on the latest headlines?",<br/>"modelKey": "5c1832f4-fa19-4167-b913-307fad3a6551",<br/>"modelName": "gpt-5.6-luna",<br/>"modelFriendlyName": "GPT 5.4 mini",<br/>"chatMode": "quick",<br/>"timezone": "Asia/Kolkata",<br/>"currentTime": "2026-05-19T12:58:01+05:30",<br/>"tools": [],<br/>"filters": {<br/>"apps": [<br/>"2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"ed6d6cc4-70bd-4838-9aeb-488e910c833a"<br/>],<br/>"kb": [<br/>"8747da12-4724-4a95-ac92-827b88d79647"<br/>]<br/>},<br/>"appliedFilters": {<br/>"apps": [<br/>{<br/>"id": "2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"name": "US Headlines, abcnews",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"name": "ABC News RSS",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>}<br/>],<br/>"kb": [<br/>{<br/>"id": "8747da12-4724-4a95-ac92-827b88d79647",<br/>"name": "Siddhant Ota's Private",<br/>"nodeType": "recordGroup",<br/>"connector": "KB"<br/>}<br/>]<br/>}<br/>} |
| `idempotencyKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `*string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Names this turn so a client can send it again without a second run:<br/>a turn the durable agent harness admitted under the same key streams<br/>that run again. Without it, the body's `runId` names the turn.<br/>1-128 characters of `A-Z a-z 0-9 . _ : -`; anything else is a `400`.<br/>                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |

### Response

**[*operations.StreamAgentConversationMessageResponse](../../models/operations/streamagentconversationmessageresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.ErrorResponse           | 400, 401, 403, 404, 409, 422, 424 | application/json                  |
| apierrors.ErrorResponse           | 500, 503                          | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## RegenerateAgentConversationMessage

Regenerate the AI response for a specific message in an agent
conversation and stream the new answer over Server-Sent Events.

**Constraints:**

- Only the last message in the conversation can be regenerated.
- The target message must be of type `bot_response`.

**Request body:**

`chatMode` is required. Other fields are optional and reuse
the original model/context when omitted. The body supports:
- `query` and `attachments` (an edited question and its files, as on the assistant endpoint)
- `filters`
- `chatMode`
- `modelKey`
- `modelName`
- `modelFriendlyName`
- `timezone`
- `currentTime`
- `tools`
- `protocol`
- `agentCapabilities`

**Streaming behavior:**

The response is delivered as an AG-UI `text/event-stream`. Stable
outcomes are `RUN_FINISHED` and `RUN_ERROR`; see
`AgentRegenerateSSEEvent`.

Additional agent/tool lifecycle events may be forwarded by the
backend and should be treated as informational updates.

Validation failures on params/body are returned as normal HTTP `400`
responses before the stream starts. Valid-shape requests that fail
conversation lookup or regenerate rules are reported as
`RUN_ERROR` events after stream initialization.

**Routing (one request)**

The server decides whether the durable agent harness or today's
loop regenerates the answer, as it does for a new message, and the
answer streams on this response either way. On the durable harness
the stored question is asked again, the first `conversation_created`
frame carries the conversation's id and `runId`, and each frame an
SSE `id`: a client whose connection drops follows the same run with
`GET .../runs/{runId}/stream` and `Last-Event-ID`. The body's
`runId` (or `Idempotency-Key`) names the regenerate, so sending it
again streams the same run. A refusal answers its HTTP error before
any SSE byte.


### Example Usage

<!-- UsageSnippet language="go" operationID="regenerateAgentConversationMessage" method="post" path="/agents/{agentKey}/conversations/{conversationId}/message/{messageId}/regenerate" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/types"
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

    res, err := s.Agents.RegenerateAgentConversationMessage(ctx, operations.RegenerateAgentConversationMessageRequest{
        AgentKey: "<value>",
        ConversationID: "<value>",
        MessageID: "<value>",
        Body: components.AgentRegenerateRequest{
            CreatedAfter: pipeshub.Pointer("2025-03-31"),
            CreatedBefore: pipeshub.Pointer("2025-03-31"),
            ModifiedAfter: pipeshub.Pointer("2025-03-31"),
            ModifiedBefore: pipeshub.Pointer("2025-03-31"),
            Answers: pipeshub.Pointer("User selections:\n1. \"Which region?\" → EU"),
            ModelKey: pipeshub.Pointer("05438a37-68f2-4641-a8dc-6c47e63278ca"),
            ModelName: pipeshub.Pointer("gpt-5.4-mini"),
            ModelFriendlyName: pipeshub.Pointer("mini"),
            ChatMode: components.AgentRegenerateRequestChatModeQuick,
            Timezone: pipeshub.Pointer("Asia/Calcutta"),
            CurrentTime: types.MustNewTimeFromString("2026-05-11T15:43:21+05:30"),
            Tools: []string{
                "jira.create_issue",
                "confluence.search_content",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentRegenerateSSEEvent != nil {
        defer res.AgentRegenerateSSEEvent.Close()

        for res.AgentRegenerateSSEEvent.Next() {
            event := res.AgentRegenerateSSEEvent.Value()
            log.Print(event)
            // Handle the event
	      }
    }
}
```

### Parameters

| Parameter                                                                                                                    | Type                                                                                                                         | Required                                                                                                                     | Description                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                        | :heavy_check_mark:                                                                                                           | The context to use for the request.                                                                                          |
| `request`                                                                                                                    | [operations.RegenerateAgentConversationMessageRequest](../../models/operations/regenerateagentconversationmessagerequest.md) | :heavy_check_mark:                                                                                                           | The request object to use for the request.                                                                                   |
| `opts`                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                     | :heavy_minus_sign:                                                                                                           | The options for this request.                                                                                                |

### Response

**[*operations.RegenerateAgentConversationMessageResponse](../../models/operations/regenerateagentconversationmessageresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.ErrorResponse           | 400, 401, 403, 404, 409, 422, 424 | application/json                  |
| apierrors.ErrorResponse           | 500, 503                          | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## ForkAgentConversation

Copy this agent conversation into a new private chat owned by the
caller, including every message up to and including `messageId`. The
original conversation is left unchanged.

Only the owner of the conversation can fork it, unless collaborative
chats are on, where the rules of `forkConversation` apply. Anyone else
gets 404.

The copy stands on its own. Copied messages keep their text, saved
steps (`parts`) and attachments and are marked `copied: true`, but
they name none of the original's runs: a run's timeline, follow-ups
and activity are read only through the conversation it ran in.
Citations become new documents of the fork's own, so erasing either
conversation leaves the other whole. A collaborator's turn becomes a
placeholder (`foreignTurn: true`). A fork of a conversation on the
durable agent harness stays on it, with a workspace of its own that
starts empty.


### Example Usage

<!-- UsageSnippet language="go" operationID="forkAgentConversation" method="post" path="/agents/{agentKey}/conversations/{conversationId}/message/{messageId}/fork" -->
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

    res, err := s.Agents.ForkAgentConversation(ctx, "<value>", "<value>", "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.ForkConversationResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `agentKey`                                               | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `conversationID`                                         | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `messageID`                                              | `string`                                                 | :heavy_check_mark:                                       | Inclusive last message to copy into the new chat         |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ForkAgentConversationResponse](../../models/operations/forkagentconversationresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CancelAgentConversationStream

Cooperatively stop a `POST /agents/{agentKey}/conversations/stream`
or `.../messages/stream` run that is still generating, using the
`runId` sent when that stream started.

Same synchronous JSON ack contract as the assistant
`POST /conversations/{conversationId}/cancel` — both forward to the
same backend cancellation endpoint, since the run registry is keyed
by `runId` alone.

`cancelled` reports whether a stop request was issued, not whether a
run was actually stopped. With the default shared (key-value backed)
run registry, a `runId` that the answering worker does not hold is
published for whichever worker owns it, and the answer is
`{ cancelled: true }` even when the run already finished or was
never registered. `{ cancelled: false }` is returned for such a
`runId` only when the registry is in-process, or when the stop
request could not be published.

`runId` must belong to a run started on THIS `conversationId` — a
`runId` that exists but was registered under a different
conversation (even one owned by the same caller) is rejected with
`403`, same as a `runId` owned by a different user/org.

**Durable turns**

When the durable agent harness took the turn, this route stops it
too: `runId` may be the one the turn was sent with or the durable
run's own (from `conversation_created`), and the answer is
`{ cancelled: true }` once the cancel is recorded. Closing the
stream does not stop a durable turn; this route does.


### Example Usage

<!-- UsageSnippet language="go" operationID="cancelAgentConversationStream" method="post" path="/agents/{agentKey}/conversations/{conversationId}/cancel" -->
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

    res, err := s.Agents.CancelAgentConversationStream(ctx, "<value>", "<value>", operations.CancelAgentConversationStreamRequestBody{
        RunID: "e5d40653-b5ed-4342-a031-b88c15731956",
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

| Parameter                                                                                                                  | Type                                                                                                                       | Required                                                                                                                   | Description                                                                                                                |
| -------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                                                      | :heavy_check_mark:                                                                                                         | The context to use for the request.                                                                                        |
| `agentKey`                                                                                                                 | `string`                                                                                                                   | :heavy_check_mark:                                                                                                         | Stable key identifying the agent that owns this conversation.                                                              |
| `conversationID`                                                                                                           | `string`                                                                                                                   | :heavy_check_mark:                                                                                                         | ID of the agent conversation to cancel a run for.                                                                          |
| `body`                                                                                                                     | [operations.CancelAgentConversationStreamRequestBody](../../models/operations/cancelagentconversationstreamrequestbody.md) | :heavy_check_mark:                                                                                                         | N/A                                                                                                                        |
| `opts`                                                                                                                     | [][operations.Option](../../models/operations/option.md)                                                                   | :heavy_minus_sign:                                                                                                         | The options for this request.                                                                                              |

### Response

**[*operations.CancelAgentConversationStreamResponse](../../models/operations/cancelagentconversationstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAgentConversationMessageFeedback

Append structured feedback to a bot-response message in an agent
conversation. Uses the same request body shape as
`updateMessageFeedback` (helpfulness, categories, comments). Feedback
can only be submitted on `bot_response` messages.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateAgentConversationMessageFeedback" method="post" path="/agents/{agentKey}/conversations/{conversationId}/message/{messageId}/feedback" -->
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

    res, err := s.Agents.UpdateAgentConversationMessageFeedback(ctx, "<value>", "<value>", "<value>", components.MessageFeedbackSubmitRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageFeedbackUpdateResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `agentKey`                                                                                         | `string`                                                                                           | :heavy_check_mark:                                                                                 | Unique agent identifier (gateway Zod requires non-empty string).                                   |
| `conversationID`                                                                                   | `string`                                                                                           | :heavy_check_mark:                                                                                 | Unique conversation identifier.                                                                    |
| `messageID`                                                                                        | `string`                                                                                           | :heavy_check_mark:                                                                                 | Identifier of the bot-response message being rated.                                                |
| `body`                                                                                             | [components.MessageFeedbackSubmitRequest](../../models/components/messagefeedbacksubmitrequest.md) | :heavy_check_mark:                                                                                 | Feedback payload for the agent message.                                                            |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.UpdateAgentConversationMessageFeedbackResponse](../../models/operations/updateagentconversationmessagefeedbackresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## AddAgentConversationMessage

Ask a follow-up in an existing agent conversation and wait for the
complete answer. The JSON counterpart of
`POST /agents/{agentKey}/conversations/{conversationId}/messages/stream`.

**How a turn runs**

1. The user's message is saved (in its own short transaction on a
   replica set).
2. The AI backend runs the same agent-loop pipeline as the `/stream`
   route and returns only its final result. No transaction is held
   during this call, and the call is never retried.
3. The answer, citations and status are saved exactly as the
   streaming route saves them, and the updated conversation is
   returned.

Every failure after step 1 is persisted: the conversation ends with
status `Failed`, a `failReason`, and an `error` message, and the
response carries `X-Conversation-Id` so the caller can fetch it.
A run that ends on an error answer (the model provider failed
partway, or the run's spending limit stopped it) is saved exactly as
the streaming route saves it, and is answered with that error's
status, not a success: 400, 403 (no access
to the selected model), 409 (a tool action needs an admin to
reconcile it), 413, 422, 424, 429, 502 or 504. A 4xx carries the
answer's words; a 5xx carries a generic message unless the words
are on PipesHub's reader-safety allowlist (messages written for the
reader), and the answer's words stay in the saved conversation.
Any other 4xx from the AI backend (for example no model
configured) keeps its status and user-facing message; any other 5xx
is a 502 (501, 503 and 504 kept) with a generic message. A successful
AI-service response with no answer, or an answer that could not be
saved, is a 500.

The response arrives only when the whole answer is ready, which can
take minutes for agent runs. Allow a generous client and proxy
timeout, or use the `/stream` variant for interactive clients.


### Example Usage

<!-- UsageSnippet language="go" operationID="addAgentConversationMessage" method="post" path="/agents/{agentKey}/conversations/{conversationId}/messages" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.Agents.AddAgentConversationMessage(ctx, "<value>", "<value>", components.AgentAddMessageRequest{
        Query: "can you elaborate on the latest headlines?",
        Filters: optionalnullable.From(&components.Filters{
            Apps: optionalnullable.From(pipeshub.Pointer([]string{
                "2605c882-61d4-4aa2-b480-a68c957c151d",
                "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
            })),
            Kb: optionalnullable.From(pipeshub.Pointer([]string{
                "8747da12-4724-4a95-ac92-827b88d79647",
            })),
        }),
        AppliedFilters: &components.AppliedFiltersInput{
            Apps: []components.AppInput{
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "2605c882-61d4-4aa2-b480-a68c957c151d",
                        Name: pipeshub.Pointer("US Headlines, abcnews"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                        Name: pipeshub.Pointer("ABC News RSS"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
            },
            Kb: []components.KbInput{
                components.CreateKbInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "8747da12-4724-4a95-ac92-827b88d79647",
                        Name: pipeshub.Pointer("Siddhant Ota's Private"),
                        NodeType: pipeshub.Pointer("recordGroup"),
                        Connector: pipeshub.Pointer("KB"),
                    },
                ),
            },
        },
        ChatMode: components.AgentAddMessageRequestChatModeQuick.ToPointer(),
        ModelKey: pipeshub.Pointer("5c1832f4-fa19-4167-b913-307fad3a6551"),
        ModelName: pipeshub.Pointer("gpt-5.6-luna"),
        ModelFriendlyName: pipeshub.Pointer("GPT 5.4 mini"),
        Timezone: pipeshub.Pointer("Asia/Kolkata"),
        CurrentTime: types.MustNewTimeFromString("2026-05-19T12:58:01+05:30"),
        Tools: []string{},
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentAddMessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `agentKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | N/A                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `conversationID`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | N/A                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `body`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [components.AgentAddMessageRequest](../../models/components/agentaddmessagerequest.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The follow-up question, with optional scope, model and tool overrides. A `query` that<br/>holds markup or a printf-style format specifier is refused with `400`<br/>`HTTP_BAD_REQUEST`, and so is one of only whitespace ("Query is required").<br/>                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | {<br/>"query": "can you elaborate on the latest headlines?",<br/>"modelKey": "5c1832f4-fa19-4167-b913-307fad3a6551",<br/>"modelName": "gpt-5.6-luna",<br/>"modelFriendlyName": "GPT 5.4 mini",<br/>"chatMode": "quick",<br/>"timezone": "Asia/Kolkata",<br/>"currentTime": "2026-05-19T12:58:01+05:30",<br/>"tools": [],<br/>"filters": {<br/>"apps": [<br/>"2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"ed6d6cc4-70bd-4838-9aeb-488e910c833a"<br/>],<br/>"kb": [<br/>"8747da12-4724-4a95-ac92-827b88d79647"<br/>]<br/>},<br/>"appliedFilters": {<br/>"apps": [<br/>{<br/>"id": "2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"name": "US Headlines, abcnews",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"name": "ABC News RSS",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>}<br/>],<br/>"kb": [<br/>{<br/>"id": "8747da12-4724-4a95-ac92-827b88d79647",<br/>"name": "Siddhant Ota's Private",<br/>"nodeType": "recordGroup",<br/>"connector": "KB"<br/>}<br/>]<br/>}<br/>} |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |

### Response

**[*operations.AddAgentConversationMessageResponse](../../models/operations/addagentconversationmessageresponse.md), error**

### Errors

| Error Type                                           | Status Code                                          | Content Type                                         |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| apierrors.ErrorResponse                              | 400, 401, 403                                        | application/json                                     |
| apierrors.ErrorResponse                              | 404, 409, 413, 422, 424                              | application/json                                     |
| apierrors.AddAgentConversationMessageTooManyRequests | 429                                                  | application/json                                     |
| apierrors.ErrorResponse                              | 500, 502, 503, 504                                   | application/json                                     |
| apierrors.APIError                                   | 4XX, 5XX                                             | \*/\*                                                |

## ArchiveAgentConversation

Marks the conversation as archived for the authenticated owner. The route
reads no query parameter and no body; anything sent is ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="archiveAgentConversation" method="post" path="/agents/{agentKey}/conversations/{conversationId}/archive" -->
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

    res, err := s.Agents.ArchiveAgentConversation(ctx, "<value>", "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationArchiveResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `agentKey`                                               | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `conversationID`                                         | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ArchiveAgentConversationResponse](../../models/operations/archiveagentconversationresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UnarchiveAgentConversation

Restores an archived agent conversation to the active list. The route
reads no query parameter and no body; anything sent is ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="unarchiveAgentConversation" method="post" path="/agents/{agentKey}/conversations/{conversationId}/unarchive" -->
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

    res, err := s.Agents.UnarchiveAgentConversation(ctx, "<value>", "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationUnarchiveResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `agentKey`                                               | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `conversationID`                                         | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.UnarchiveAgentConversationResponse](../../models/operations/unarchiveagentconversationresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAgentConversationTitle

Updates the display title for an agent conversation owned by the caller.

The controller looks up the conversation by `_id`, `orgId`, `userId`,
`agentKey`, and `isDeleted: false`.

The request body uses the shared title validator (`1..200` chars) and the
title is trimmed before it is saved; a whitespace-only title is refused
with `400` (`VALIDATION_ERROR`). Unknown body fields are dropped and query
parameters are ignored.


### Example Usage

<!-- UsageSnippet language="go" operationID="updateAgentConversationTitle" method="patch" path="/agents/{agentKey}/conversations/{conversationId}/title" -->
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

    res, err := s.Agents.UpdateAgentConversationTitle(ctx, "<value>", "<value>", components.ConversationTitleUpdateRequest{
        Title: "ABC News Follow-up",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationTitleUpdateResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                              | Type                                                                                                   | Required                                                                                               | Description                                                                                            |
| ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                  | :heavy_check_mark:                                                                                     | The context to use for the request.                                                                    |
| `agentKey`                                                                                             | `string`                                                                                               | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `conversationID`                                                                                       | `string`                                                                                               | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `body`                                                                                                 | [components.ConversationTitleUpdateRequest](../../models/components/conversationtitleupdaterequest.md) | :heavy_check_mark:                                                                                     | New title for the agent conversation.<br/><br/>The server trims the provided string before saving it.<br/> |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.UpdateAgentConversationTitleResponse](../../models/operations/updateagentconversationtitleresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteAgentConversationByID

Deletes an agent conversation owned by the authenticated user and
schedules the erasure of everything stored for it, as
`DELETE /conversations/{conversationId}` does.

The controller scopes the lookup by `_id`, `orgId`, `userId`, and
`agentKey`. If no matching writable conversation is found, the route answers
`404` (`CONVERSATION_NOT_FOUND`): a conversation that does not exist, belongs
to a different `agentKey`, or was already deleted.

**Artifacts:** before the conversation is marked deleted, every artifact
the caller created in it is deleted for good (every version and stored
file). Artifacts another participant created stay theirs. If the cleanup
cannot be done the conversation is left in place and the error is
returned (for example 503); repeating the request finishes it.


### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAgentConversationById" method="delete" path="/agents/{agentKey}/conversations/{conversationId}" -->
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

    res, err := s.Agents.DeleteAgentConversationByID(ctx, "<value>", "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationDeleteResponse != nil {
        switch res.AgentConversationDeleteResponse.Conversation.Type {
            case components.ConversationUnionTypeStoredAgentConversation:
                // res.AgentConversationDeleteResponse.Conversation.StoredAgentConversation is populated
            case components.ConversationUnionTypeAgentConversationDeleteResponseConversation:
                // res.AgentConversationDeleteResponse.Conversation.AgentConversationDeleteResponseConversation is populated
            default:
                // Unknown type - use res.AgentConversationDeleteResponse.Conversation.GetUnknownRaw() for raw JSON
        }

    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `agentKey`                                               | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `conversationID`                                         | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.DeleteAgentConversationByIDResponse](../../models/operations/deleteagentconversationbyidresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500, 502                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetAgentConversationByID

Returns the conversation with one page of its messages and filter metadata.

**Message Pagination:**

Messages are paginated newest-first: `page=1` returns the most recent
batch. Increment `page` to load older batches (used by the infinite-scroll
"load older messages" feature).

- `page`: Page number (default: 1)
- `limit`: Messages per page (default: 20, max: 100)

The messages are not filtered: `startDate`, `endDate` and
`messageType` are accepted and have no effect.


### Example Usage

<!-- UsageSnippet language="go" operationID="getAgentConversationById" method="get" path="/agents/{agentKey}/conversations/{conversationId}" -->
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

    res, err := s.Agents.GetAgentConversationByID(ctx, operations.GetAgentConversationByIDRequest{
        AgentKey: "<value>",
        ConversationID: "<value>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationDetailResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `request`                                                                                                | [operations.GetAgentConversationByIDRequest](../../models/operations/getagentconversationbyidrequest.md) | :heavy_check_mark:                                                                                       | The request object to use for the request.                                                               |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.GetAgentConversationByIDResponse](../../models/operations/getagentconversationbyidresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListAgentConversations

Paginated list of conversations for the agent (owned and shared-with-me),
excluding archived threads.


### Example Usage

<!-- UsageSnippet language="go" operationID="listAgentConversations" method="get" path="/agents/{agentKey}/conversations" -->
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

    res, err := s.Agents.ListAgentConversations(ctx, operations.ListAgentConversationsRequest{
        AgentKey: "<value>",
        StartDate: pipeshub.Pointer("2026-05-26T00:00:00.000Z"),
        EndDate: pipeshub.Pointer("2026-05-27T00:00:00.000Z"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConversationListResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.ListAgentConversationsRequest](../../models/operations/listagentconversationsrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.ListAgentConversationsResponse](../../models/operations/listagentconversationsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorResponse | 400, 401, 403           | application/json        |
| apierrors.ErrorResponse | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateAgentConversation

Start a conversation with an agent and wait for the complete answer.
The JSON counterpart of `POST /agents/{agentKey}/conversations/stream`.

**How a turn runs**

0. The caller's access to the agent is checked. A refusal (404, or
   503 when the agent check cannot be
   answered) saves no conversation or message and sends no
   `X-Conversation-Id`.
1. The user's message is saved (in its own short transaction on a
   replica set).
2. The AI backend runs the same agent-loop pipeline as the `/stream`
   route and returns only its final result. No transaction is held
   during this call, and the call is never retried.
3. The answer, citations and status are saved exactly as the
   streaming route saves them, and the updated conversation is
   returned.

Every failure after step 1 is persisted: the conversation ends with
status `Failed`, a `failReason`, and an `error` message, and the
response carries `X-Conversation-Id` so the caller can fetch it.
A run that ends on an error answer (the model provider failed
partway, or the run's spending limit stopped it) is saved exactly as
the streaming route saves it, and is answered with that error's
status, not a success: 400, 403 (no access
to the selected model), 409 (a tool action needs an admin to
reconcile it), 413, 422, 424, 429, 502 or 504. A 4xx carries the
answer's words; a 5xx carries a generic message unless the words
are on PipesHub's reader-safety allowlist (messages written for the
reader), and the answer's words stay in the saved conversation.
Any other 4xx from the AI backend (for example no model
configured) keeps its status and user-facing message; any other 5xx
is a 502 (501, 503 and 504 kept) with a generic message. A successful
AI-service response with no answer, or an answer that could not be
saved, is a 500.

The response arrives only when the whole answer is ready, which can
take minutes for agent runs. Allow a generous client and proxy
timeout, or use the `/stream` variant for interactive clients.


### Example Usage

<!-- UsageSnippet language="go" operationID="createAgentConversation" method="post" path="/agents/{agentKey}/conversations" -->
```go
package main

import(
	"context"
	"os"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
	pipeshub "github.com/pipeshub-ai/pipeshub-sdk-go/v3"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/optionalnullable"
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := pipeshub.New(
        pipeshub.WithSecurity(components.Security{
            BearerAuth: pipeshub.Pointer(os.Getenv("PIPESHUB_BEARER_AUTH")),
        }),
    )

    res, err := s.Agents.CreateAgentConversation(ctx, "<value>", components.AgentCreateConversationRequest{
        Query: "what are some latest tech news?",
        Filters: optionalnullable.From(&components.Filters{
            Apps: optionalnullable.From(pipeshub.Pointer([]string{
                "2605c882-61d4-4aa2-b480-a68c957c151d",
                "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",
            })),
            Kb: optionalnullable.From(pipeshub.Pointer([]string{
                "8747da12-4724-4a95-ac92-827b88d79647",
            })),
        }),
        AppliedFilters: &components.AppliedFiltersInput{
            Apps: []components.AppInput{
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "2605c882-61d4-4aa2-b480-a68c957c151d",
                        Name: pipeshub.Pointer("US Headlines, abcnews"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "ed6d6cc4-70bd-4838-9aeb-488e910c833a",
                        Name: pipeshub.Pointer("ABC News RSS"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
                components.CreateAppInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",
                        Name: pipeshub.Pointer("Hacker news rss"),
                        NodeType: pipeshub.Pointer("app"),
                        Connector: pipeshub.Pointer("RSS"),
                    },
                ),
            },
            Kb: []components.KbInput{
                components.CreateKbInputAppliedFilterNodeInput(
                    components.AppliedFilterNodeInput{
                        ID: "8747da12-4724-4a95-ac92-827b88d79647",
                        Name: pipeshub.Pointer("Siddhant Ota's Private"),
                        NodeType: pipeshub.Pointer("recordGroup"),
                        Connector: pipeshub.Pointer("KB"),
                    },
                ),
            },
        },
        ChatMode: components.AgentCreateConversationRequestChatModeQuick.ToPointer(),
        ModelKey: pipeshub.Pointer("5c1832f4-fa19-4167-b913-307fad3a6551"),
        ModelName: pipeshub.Pointer("gpt-5.6-luna"),
        ModelFriendlyName: pipeshub.Pointer("GPT 5.4 mini"),
        Timezone: pipeshub.Pointer("Asia/Kolkata"),
        CurrentTime: types.MustNewTimeFromString("2026-05-19T12:58:01+05:30"),
        Tools: []string{},
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.CreateAgentConversationResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `agentKey`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | N/A                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `body`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [components.AgentCreateConversationRequest](../../models/components/agentcreateconversationrequest.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The first question, with optional scope, model, project and tool overrides. A `query`<br/>that holds markup or a printf-style format specifier is refused with `400`<br/>`HTTP_BAD_REQUEST`, and so is one of only whitespace ("Query is required").<br/>                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | {<br/>"query": "what are some latest tech news?",<br/>"modelKey": "5c1832f4-fa19-4167-b913-307fad3a6551",<br/>"modelName": "gpt-5.6-luna",<br/>"modelFriendlyName": "GPT 5.4 mini",<br/>"chatMode": "quick",<br/>"timezone": "Asia/Kolkata",<br/>"currentTime": "2026-05-19T12:58:01+05:30",<br/>"tools": [],<br/>"filters": {<br/>"apps": [<br/>"2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"aeab9ddc-fb9b-47c8-ad98-bd4744e19555"<br/>],<br/>"kb": [<br/>"8747da12-4724-4a95-ac92-827b88d79647"<br/>]<br/>},<br/>"appliedFilters": {<br/>"apps": [<br/>{<br/>"id": "2605c882-61d4-4aa2-b480-a68c957c151d",<br/>"name": "US Headlines, abcnews",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "ed6d6cc4-70bd-4838-9aeb-488e910c833a",<br/>"name": "ABC News RSS",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>},<br/>{<br/>"id": "aeab9ddc-fb9b-47c8-ad98-bd4744e19555",<br/>"name": "Hacker news rss",<br/>"nodeType": "app",<br/>"connector": "RSS"<br/>}<br/>],<br/>"kb": [<br/>{<br/>"id": "8747da12-4724-4a95-ac92-827b88d79647",<br/>"name": "Siddhant Ota's Private",<br/>"nodeType": "recordGroup",<br/>"connector": "KB"<br/>}<br/>]<br/>}<br/>} |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |

### Response

**[*operations.CreateAgentConversationResponse](../../models/operations/createagentconversationresponse.md), error**

### Errors

| Error Type                                       | Status Code                                      | Content Type                                     |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| apierrors.ErrorResponse                          | 400, 401, 403, 409                               | application/json                                 |
| apierrors.ErrorResponse                          | 404, 413, 422, 424                               | application/json                                 |
| apierrors.CreateAgentConversationTooManyRequests | 429                                              | application/json                                 |
| apierrors.ErrorResponse                          | 500, 502, 503, 504                               | application/json                                 |
| apierrors.APIError                               | 4XX, 5XX                                         | \*/\*                                            |