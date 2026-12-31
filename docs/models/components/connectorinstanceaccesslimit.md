# ConnectorInstanceAccessLimit

Set when only some people may open the connector: CREATOR its creator,
ORG the members of its organization, NONE nobody. A member is never listed a limited
connector its limit refuses; an admin sees every one with this field.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ConnectorInstanceAccessLimitCreator

// Open enum: custom values can be created with a direct type cast
custom := components.ConnectorInstanceAccessLimit("custom_value")
```


## Values

| Name                                  | Value                                 |
| ------------------------------------- | ------------------------------------- |
| `ConnectorInstanceAccessLimitCreator` | CREATOR                               |
| `ConnectorInstanceAccessLimitOrg`     | ORG                                   |
| `ConnectorInstanceAccessLimitNone`    | NONE                                  |