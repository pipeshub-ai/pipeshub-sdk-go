# EntityNeighborsRequestEntityType

`entityType` from `POST /search/entities`. A `person` or `organization` result cannot be expanded here (400), nor a `named_entity` while named-entity extraction is off.

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.EntityNeighborsRequestEntityTypeDepartment
```


## Values

| Name                                          | Value                                         |
| --------------------------------------------- | --------------------------------------------- |
| `EntityNeighborsRequestEntityTypeDepartment`  | department                                    |
| `EntityNeighborsRequestEntityTypeCategory`    | category                                      |
| `EntityNeighborsRequestEntityTypeSubcategory` | subcategory                                   |
| `EntityNeighborsRequestEntityTypeTopic`       | topic                                         |
| `EntityNeighborsRequestEntityTypeLanguage`    | language                                      |
| `EntityNeighborsRequestEntityTypeRecordGroup` | record_group                                  |
| `EntityNeighborsRequestEntityTypeRecord`      | record                                        |
| `EntityNeighborsRequestEntityTypeNamedEntity` | named_entity                                  |