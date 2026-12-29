# SSEEvent

Server-Sent Event envelope for streaming chat responses. AG-UI is
the sole wire protocol.

`event` carries the AG-UI type name and `data` is a JSON-encoded
object that includes a `"type"` field matching `event`, plus
type-specific fields. Stable gateway-generated top-level outcomes:

- `RUN_FINISHED` — `{ type, result }`; `result` carries the
  persisted `conversation` (which rows: see the `frame` query
  parameter) and a `meta` block with `requestId`, `timestamp` and
  `duration`.
  Optional `result.meta.searchDegraded` (`true`) is present only when a search behind the answer was answered from a partial search.
- `RUN_ERROR` — `{ type, message, code? }`. The conversation row is
  marked FAILED before the stream closes. In a Private AI mode that
  turns built agents off (`cpu`, `gpu_small`; `gpu_large` runs them) a
  built agent's turn is refused with `code` `AI_MODE_AGENTS_OFF`, and a
  model the mode does not allow with `AI_MODE_PLACEMENT_REFUSED`.
  A model call that timed out, found the model busy or could not reach
  it ends with an error answer instead (`RUN_FINISHED`), whose
  `errorCode` the saved message keeps (`ConversationMessage.errorCode`).

Forwarded upstream lifecycle or child-run events may contain `runId`,
`threadId`, and `parentRunId`. Gateway-generated root terminal events
do not. Clients should ignore unknown event names.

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
| `Event`                                                                                                                                        | [*components.SSEEventEvent](../../models/components/sseeventevent.md)                                                                          | :heavy_minus_sign:                                                                                                                             | N/A                                                                                                                                            |
| `Data`                                                                                                                                         | `*string`                                                                                                                                      | :heavy_minus_sign:                                                                                                                             | JSON-encoded event payload. The decoded JSON includes a `"type"`<br/>field matching `event`, plus type-specific fields. Shape depends<br/>on `event`.<br/> |