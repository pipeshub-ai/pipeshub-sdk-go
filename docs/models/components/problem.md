# Problem

`not_configured`: no credentials yet. `not_authenticated`: set up but
not signed in. `not_found`: the MCP server was removed.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ProblemNotConfigured

// Open enum: custom values can be created with a direct type cast
custom := components.Problem("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `ProblemNotConfigured`    | not_configured            |
| `ProblemNotAuthenticated` | not_authenticated         |
| `ProblemNotFound`         | not_found                 |