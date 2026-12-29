# AgentConversationDeleteResponse

Envelope returned by `DELETE /agents/{agentKey}/conversations/{conversationId}`.
A conversation that does not exist, belongs to a different agent, or was
already deleted is a `404`.
`conversation` is null when another request deleted it while this one was running.



## Fields

| Field                                                                         | Type                                                                          | Required                                                                      | Description                                                                   |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `Message`                                                                     | [components.MessageEnum](../../models/components/messageenum.md)              | :heavy_check_mark:                                                            | N/A                                                                           |
| `Conversation`                                                                | [*components.ConversationUnion](../../models/components/conversationunion.md) | :heavy_check_mark:                                                            | N/A                                                                           |