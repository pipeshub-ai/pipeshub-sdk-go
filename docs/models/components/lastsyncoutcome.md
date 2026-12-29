# LastSyncOutcome

How the last sync run ended. `partial`: the sync ran to the end, but could not read all of the source or could not remove what is gone there.

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.LastSyncOutcomeSucceeded

// Open enum: custom values can be created with a direct type cast
custom := components.LastSyncOutcome("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `LastSyncOutcomeSucceeded` | succeeded                  |
| `LastSyncOutcomePartial`   | partial                    |
| `LastSyncOutcomeFailed`    | failed                     |
| `LastSyncOutcomeStopped`   | stopped                    |
| `LastSyncOutcomeSkipped`   | skipped                    |