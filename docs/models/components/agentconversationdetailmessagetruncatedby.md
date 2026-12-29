# AgentConversationDetailMessageTruncatedBy

Set on an answer whose run was cut short (BUDGETEND) and answered from what it had gathered:
the spending limit (`budget`), the turn limit (`turns`) or the working time (`time`) ran out,
its steps repeated without progress (`stall`), a model provider stayed unavailable
(`provider`), the coding engine ended on an error of its own (`engine_error`), or a model
request was blocked because it looked like it carried a secret (`secret_blocked`). The web
app and the Slack bot show a notice with the answer.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AgentConversationDetailMessageTruncatedByBudget

// Open enum: custom values can be created with a direct type cast
custom := components.AgentConversationDetailMessageTruncatedBy("custom_value")
```


## Values

| Name                                                     | Value                                                    |
| -------------------------------------------------------- | -------------------------------------------------------- |
| `AgentConversationDetailMessageTruncatedByBudget`        | budget                                                   |
| `AgentConversationDetailMessageTruncatedByTurns`         | turns                                                    |
| `AgentConversationDetailMessageTruncatedByTime`          | time                                                     |
| `AgentConversationDetailMessageTruncatedByStall`         | stall                                                    |
| `AgentConversationDetailMessageTruncatedByProvider`      | provider                                                 |
| `AgentConversationDetailMessageTruncatedByEngineError`   | engine_error                                             |
| `AgentConversationDetailMessageTruncatedBySecretBlocked` | secret_blocked                                           |