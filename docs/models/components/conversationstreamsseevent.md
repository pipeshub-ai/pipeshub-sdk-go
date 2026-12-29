# ConversationStreamSSEEvent

Server-Sent Event envelope for public conversation streams using
`agent`, `internal_search`, or `web_search`. AG-UI is the sole wire
protocol.

`event` carries the AG-UI type name and `data` is a JSON-encoded
object that includes a `"type"` field matching `event`, plus
type-specific fields. Universal `agent` mode may emit `STEP_STARTED`,
`STEP_FINISHED`, and nested child-run events carrying `parentRunId`.
Stable gateway-generated top-level outcomes:

- `CUSTOM` (`name: "conversation_created"`) — fired once on
  connection. Carries the newly created `conversationId` and
  `title` so the client can link the stream to the new row before
  any tokens arrive.
- `RUN_FINISHED` — fired once after the AI backend finishes.
  The gateway emits `{ type, result }`; `result` carries the
  persisted `conversation` (which rows: see the `frame` query
  parameter) and a `meta` block.
  Optional `result.meta.searchDegraded` (`true`) is present only when a search behind the answer was answered from a partial search.
- `RUN_ERROR` — fired when the stream fails. Carries a `message`
  and optional `code`; the conversation row is marked FAILED
  before close.

Forwarded upstream lifecycle or child-run events may contain `runId`,
`threadId`, and `parentRunId`. Gateway-generated root terminal events
do not.
Clients should ignore unknown event names rather than treating them
as errors.

An agent run that can't use some of its tools for this requester
(an action or MCP server they have not connected) still answers with
the rest. The model sees each one as a stub that runs nothing; the
saved answer carries, as `unavailableTools` (each marked `needed`),
only those whose stub it called. A
service-account agent missing its own tools is refused instead:
`RUN_ERROR` with `code` `toolset_config_missing` or
`mcp_server_config_missing` and
`details: { agentId, serviceAccount: true, items: UnavailableTool[], servers }`.



## Fields

| Field                                                                                                                                                                                                                       | Type                                                                                                                                                                                                                        | Required                                                                                                                                                                                                                    | Description                                                                                                                                                                                                                 |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Event`                                                                                                                                                                                                                     | [*components.ConversationStreamSSEEventEvent](../../models/components/conversationstreamsseeventevent.md)                                                                                                                   | :heavy_minus_sign:                                                                                                                                                                                                          | N/A                                                                                                                                                                                                                         |
| `Data`                                                                                                                                                                                                                      | `*string`                                                                                                                                                                                                                   | :heavy_minus_sign:                                                                                                                                                                                                          | JSON-encoded event payload. The decoded JSON includes a `"type"`<br/>field matching `event`, plus type-specific fields. Shape depends<br/>on `event`. Forwarded lifecycle events may carry `runId`,<br/>`threadId`, and `parentRunId`.<br/> |