# AgentUpdateResponseSource

`migration`: version 1 of an agent made before versions (GA-01)

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AgentUpdateResponseSourcePublish

// Open enum: custom values can be created with a direct type cast
custom := components.AgentUpdateResponseSource("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `AgentUpdateResponseSourcePublish`   | publish                              |
| `AgentUpdateResponseSourceRollback`  | rollback                             |
| `AgentUpdateResponseSourceMigration` | migration                            |