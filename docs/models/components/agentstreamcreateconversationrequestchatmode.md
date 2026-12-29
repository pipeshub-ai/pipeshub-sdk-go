# AgentStreamCreateConversationRequestChatMode

Execution mode. The server routes each turn: `quick`, `auto`,
`react` and `deep` run on the durable agent harness when it is on
for the organization; `planExecute` (old name `verification`) on
the agent loop. Required on the `/stream` route; optional on the
non-streaming route.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AgentStreamCreateConversationRequestChatModeQuick
```


## Values

| Name                                                       | Value                                                      |
| ---------------------------------------------------------- | ---------------------------------------------------------- |
| `AgentStreamCreateConversationRequestChatModeQuick`        | quick                                                      |
| `AgentStreamCreateConversationRequestChatModeAuto`         | auto                                                       |
| `AgentStreamCreateConversationRequestChatModeReact`        | react                                                      |
| `AgentStreamCreateConversationRequestChatModeDeep`         | deep                                                       |
| `AgentStreamCreateConversationRequestChatModePlanExecute`  | planExecute                                                |
| `AgentStreamCreateConversationRequestChatModeVerification` | verification                                               |