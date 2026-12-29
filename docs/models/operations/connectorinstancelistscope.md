# ConnectorInstanceListScope

Scope determines visibility and access control for connectors:

- `team` - Available to all users in the organization (admin-only creation)
- `personal` - Private to the creating user only


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.ConnectorInstanceListScopeTeam
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `ConnectorInstanceListScopeTeam`     | team                                 |
| `ConnectorInstanceListScopePersonal` | personal                             |