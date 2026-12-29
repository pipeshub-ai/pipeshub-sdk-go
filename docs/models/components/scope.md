# Scope

An action's instance: the organization's (`org`), or one person's
own (`personal`, only they can connect it); `userCanConnect` says
whether the requester can.
`unknown` when its owner could not be read: nobody is offered
Connect. MCP servers always read `org`. An answer saved before
scopes has none.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ScopeOrg

// Open enum: custom values can be created with a direct type cast
custom := components.Scope("custom_value")
```


## Values

| Name            | Value           |
| --------------- | --------------- |
| `ScopeOrg`      | org             |
| `ScopePersonal` | personal        |
| `ScopeUnknown`  | unknown         |