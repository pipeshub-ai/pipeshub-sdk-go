# ConversationListItemRole

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ConversationListItemRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := components.ConversationListItemRole("custom_value")
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `ConversationListItemRoleOwner`        | owner                                  |
| `ConversationListItemRoleCollaborator` | collaborator                           |
| `ConversationListItemRoleViewer`       | viewer                                 |