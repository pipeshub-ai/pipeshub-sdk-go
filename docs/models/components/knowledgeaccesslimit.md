# KnowledgeAccessLimit

The connector's access limit. When it refuses a viewer who is not an
admin, `name` and `displayName` are the connector id and the saved
node titles in `filters` and `filtersParsed` are left out.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.KnowledgeAccessLimitCreator

// Open enum: custom values can be created with a direct type cast
custom := components.KnowledgeAccessLimit("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `KnowledgeAccessLimitCreator` | CREATOR                       |
| `KnowledgeAccessLimitOrg`     | ORG                           |
| `KnowledgeAccessLimitNone`    | NONE                          |