# AgentConversationListItemRole

The caller's role in the conversation, read from its owner and shares.

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AgentConversationListItemRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := components.AgentConversationListItemRole("custom_value")
```


## Values

| Name                                        | Value                                       |
| ------------------------------------------- | ------------------------------------------- |
| `AgentConversationListItemRoleOwner`        | owner                                       |
| `AgentConversationListItemRoleCollaborator` | collaborator                                |
| `AgentConversationListItemRoleViewer`       | viewer                                      |