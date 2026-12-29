# AgentUpdateResponseStatus

`partial_success`: the edit was saved but publishing it failed; it stays a draft

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AgentUpdateResponseStatusSuccess

// Open enum: custom values can be created with a direct type cast
custom := components.AgentUpdateResponseStatus("custom_value")
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `AgentUpdateResponseStatusSuccess`        | success                                   |
| `AgentUpdateResponseStatusPartialSuccess` | partial_success                           |