# GetConversationByIDSortOrderEnum

Accepted, and returned in the response's `filters`, but it does not
change the order of the page: `createdAt` keeps the stored order
whichever direction is asked for, and `messageType` and `content`
sort ascending.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.GetConversationByIDSortOrderEnumAsc
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `GetConversationByIDSortOrderEnumAsc`  | asc                                    |
| `GetConversationByIDSortOrderEnumDesc` | desc                                   |