# RecordsWhenOff

What the connector's records do while it is off. `keep`: they stay searchable, with the
access they had when it went off. `hide`: an admin turning it off hides them at once;
credentials the source rejected keep them searchable for 24 hours, then hide them until
someone signs in again; a connector turned off only to save its configuration keeps them
searchable. Nothing is deleted either way. A new connector starts with `hide`; one created
before this setting existed reads as `keep`.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.RecordsWhenOffKeep

// Open enum: custom values can be created with a direct type cast
custom := components.RecordsWhenOff("custom_value")
```


## Values

| Name                 | Value                |
| -------------------- | -------------------- |
| `RecordsWhenOffKeep` | keep                 |
| `RecordsWhenOffHide` | hide                 |