# ConnectorRegistryScope

Scope determines visibility and access control for connectors:

- `team` - Available to all users in the organization (admin-only creation)
- `personal` - Private to the creating user only


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.ConnectorRegistryScopeTeam
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `ConnectorRegistryScopeTeam`     | team                             |
| `ConnectorRegistryScopePersonal` | personal                         |