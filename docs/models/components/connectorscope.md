# ConnectorScope

Scope determines visibility and access control for connectors:

- `team` - Available to all users in the organization (admin-only creation)
- `personal` - Private to the creating user only


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ConnectorScopeTeam

// Open enum: custom values can be created with a direct type cast
custom := components.ConnectorScope("custom_value")
```


## Values

| Name                     | Value                    |
| ------------------------ | ------------------------ |
| `ConnectorScopeTeam`     | team                     |
| `ConnectorScopePersonal` | personal                 |