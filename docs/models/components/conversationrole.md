# ConversationRole

Computed per request. The requester's role: `owner`; a `write`
share is `collaborator`, a `read` share (or no share, such as a
project member) is `viewer`.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ConversationRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := components.ConversationRole("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `ConversationRoleOwner`        | owner                          |
| `ConversationRoleCollaborator` | collaborator                   |
| `ConversationRoleViewer`       | viewer                         |