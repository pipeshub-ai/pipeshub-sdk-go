# ReasonCode

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ReasonCodeConverterUnavailable

// Open enum: custom values can be created with a direct type cast
custom := components.ReasonCode("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `ReasonCodeConverterUnavailable` | converter_unavailable            |
| `ReasonCodeConversionFailed`     | conversion_failed                |
| `ReasonCodeConversionTimedOut`   | conversion_timed_out             |