# MessagePartTruncatedBy

On the final `text` part (BUDGETEND): the run's work was cut short, and the answer is what it
had gathered. The chat shows a notice. The values are those of `truncatedBy` on `Message`.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.MessagePartTruncatedByBudget

// Open enum: custom values can be created with a direct type cast
custom := components.MessagePartTruncatedBy("custom_value")
```


## Values

| Name                                  | Value                                 |
| ------------------------------------- | ------------------------------------- |
| `MessagePartTruncatedByBudget`        | budget                                |
| `MessagePartTruncatedByTurns`         | turns                                 |
| `MessagePartTruncatedByTime`          | time                                  |
| `MessagePartTruncatedByStall`         | stall                                 |
| `MessagePartTruncatedByProvider`      | provider                              |
| `MessagePartTruncatedByEngineError`   | engine_error                          |
| `MessagePartTruncatedBySecretBlocked` | secret_blocked                        |