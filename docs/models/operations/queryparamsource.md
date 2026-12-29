# QueryParamSource

`owned` — owner list (`userId` filter only).
`shared` — explicit share grant list (`isShared` + `sharedWith`). Includes agent
conversations shared with the caller; those rows carry `agentKey`. Chats in a project
are left out unless `search` or `projectId` is given (see the description above).
Defaults to `owned` when omitted.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.QueryParamSourceOwned
```


## Values

| Name                     | Value                    |
| ------------------------ | ------------------------ |
| `QueryParamSourceOwned`  | owned                    |
| `QueryParamSourceShared` | shared                   |