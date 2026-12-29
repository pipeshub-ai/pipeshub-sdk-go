# GetKnowledgeHubRootNodesSortBy

Field to sort results by. Omitted → default `updatedAt`.
`type` and `origin` list by name where the graph store keeps no such order.
Any other value is answered `400` ("Invalid sort_by: ...").


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.GetKnowledgeHubRootNodesSortByName
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `GetKnowledgeHubRootNodesSortByName`      | name                                      |
| `GetKnowledgeHubRootNodesSortByCreatedAt` | createdAt                                 |
| `GetKnowledgeHubRootNodesSortByUpdatedAt` | updatedAt                                 |
| `GetKnowledgeHubRootNodesSortBySize`      | size                                      |
| `GetKnowledgeHubRootNodesSortByType`      | type                                      |
| `GetKnowledgeHubRootNodesSortByOrigin`    | origin                                    |