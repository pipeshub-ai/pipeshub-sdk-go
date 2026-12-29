# ConversationListItemRole

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.ConversationListItemRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := operations.ConversationListItemRole("custom_value")
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `ConversationListItemRoleOwner`        | owner                                  |
| `ConversationListItemRoleCollaborator` | collaborator                           |
| `ConversationListItemRoleViewer`       | viewer                                 |