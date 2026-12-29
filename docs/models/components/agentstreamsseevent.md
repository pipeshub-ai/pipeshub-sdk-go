# AgentStreamSSEEvent

SSE event envelope for `POST /agents/{agentKey}/conversations/stream`.
AG-UI is the sole wire protocol.

`event` carries the AG-UI type name and `data` is a JSON-encoded
object that includes a `"type"` field matching `event`, plus
type-specific fields. A request without `chatMode` runs in `quick`.
Forwarded lifecycle events may carry `runId`, `threadId`, and
`parentRunId`; gateway-generated root terminal events do not.

Stable gateway-generated top-level outcomes are `RUN_FINISHED` as
`{ type, result }` and `RUN_ERROR` as `{ type, message, code? }`.
Clients should ignore unknown event names rather than treating them
as errors.
Optional `result.meta.searchDegraded` (`true`) is present on `RUN_FINISHED` only when a search behind the
answer was answered from a partial search.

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
| `Event`                                                                                                                                        | [*components.AgentStreamSSEEventEvent](../../models/components/agentstreamsseeventevent.md)                                                    | :heavy_minus_sign:                                                                                                                             | N/A                                                                                                                                            |
| `Data`                                                                                                                                         | `*string`                                                                                                                                      | :heavy_minus_sign:                                                                                                                             | JSON-encoded event payload. The decoded JSON includes a `"type"`<br/>field matching `event`, plus type-specific fields. Shape depends<br/>on `event`.<br/> |