# MessagePartType

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.MessagePartTypeText

// Open enum: custom values can be created with a direct type cast
custom := components.MessagePartType("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `MessagePartTypeText`      | text                       |
| `MessagePartTypeReasoning` | reasoning                  |
| `MessagePartTypeToolCall`  | tool_call                  |
| `MessagePartTypeSubAgent`  | sub_agent                  |
| `MessagePartTypeUserInput` | user_input                 |
| `MessagePartTypeNotice`    | notice                     |