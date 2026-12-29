# AgentMessageStreamSSEEvent

Server-Sent Event envelope for `POST /agents/{agentKey}/conversations/{conversationId}/messages/stream`.
AG-UI is the sole wire protocol.

`event` carries the AG-UI type name and `data` is a JSON-encoded
object that includes a `"type"` field matching `event`, plus
type-specific fields. A request without `chatMode` runs in `quick`.
Forwarded lifecycle events may carry `runId`, `threadId`, and
`parentRunId`. Stable gateway-generated top-level outcomes:

- `CUSTOM` (`name: "conversation_created"`) — fired once after the
  SSE stream opens.
- `RUN_FINISHED` — fired once after the upstream AI's result is
  parsed, citations are saved, and the updated conversation is
  persisted. The gateway emits `{ type, result }`; `result` carries
  `{ conversation, recordsUsed, meta }`.
  Optional `result.meta.searchDegraded` (`true`) is present only when a search behind the answer was answered from a partial search.
- `RUN_ERROR` — fired for runtime failures after the stream has
  already started, including conversation lookup failures, upstream
  AI startup failures, save failures, and stream transport errors.

Gateway-generated root terminal events do not contain `runId`,
`threadId`, or `parentRunId`.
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

| Field                                                                                                                                          | Type                                                                                                                                           | Required                                                                                                                                       | Description                                                                                                                                    |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `Event`                                                                                                                                        | [*components.AgentMessageStreamSSEEventEvent](../../models/components/agentmessagestreamsseeventevent.md)                                      | :heavy_minus_sign:                                                                                                                             | N/A                                                                                                                                            |
| `Data`                                                                                                                                         | `*string`                                                                                                                                      | :heavy_minus_sign:                                                                                                                             | JSON-encoded event payload. The decoded JSON includes a `"type"`<br/>field matching `event`, plus type-specific fields. Shape depends<br/>on `event`.<br/> |