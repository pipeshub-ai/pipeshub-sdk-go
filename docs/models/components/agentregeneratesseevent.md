# AgentRegenerateSSEEvent

SSE event envelope for `POST /agents/{agentKey}/conversations/{conversationId}/message/{messageId}/regenerate`.
AG-UI is the sole wire protocol.

`event` carries the AG-UI type name and `data` is a JSON-encoded
object that includes a `"type"` field matching `event`, plus
type-specific fields. Stable gateway-generated top-level outcomes:

- `RUN_FINISHED` returns `{ type, result }` where
  `result` is `{ conversation, recordsUsed, meta }` — the updated
  conversation plus request metadata after the regenerated response
  is persisted.
  Optional `result.meta.searchDegraded` (`true`) is present only when a search behind the answer was answered from a partial search.
- `RUN_ERROR` returns `{ type, message, code? }`. Conversation
  lookup failures, unauthorized conversation access, and regenerate
  rule failures such as "not the last message" are reported here.

Other events are forwarded from the agent backend and should be
treated as informational updates. Those forwarded lifecycle and
child-run events may contain `runId`, `threadId`, and `parentRunId`;
the gateway-generated root terminal event does not.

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
| `Event`                                                                                                                                        | [*components.AgentRegenerateSSEEventEvent](../../models/components/agentregeneratesseeventevent.md)                                            | :heavy_minus_sign:                                                                                                                             | N/A                                                                                                                                            |
| `Data`                                                                                                                                         | `*string`                                                                                                                                      | :heavy_minus_sign:                                                                                                                             | JSON-encoded event payload. The decoded JSON includes a `"type"`<br/>field matching `event`, plus type-specific fields. Shape depends<br/>on `event`.<br/> |