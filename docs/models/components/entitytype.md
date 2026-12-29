# EntityType

Kind of knowledge-graph entity `POST /search/entities/neighbors` can expand. `person` and `organization` results (`EntitySearchResultType`) cannot be expanded there (400).

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.EntityTypeDepartment

// Open enum: custom values can be created with a direct type cast
custom := components.EntityType("custom_value")
```


## Values

| Name                    | Value                   |
| ----------------------- | ----------------------- |
| `EntityTypeDepartment`  | department              |
| `EntityTypeCategory`    | category                |
| `EntityTypeSubcategory` | subcategory             |
| `EntityTypeTopic`       | topic                   |
| `EntityTypeLanguage`    | language                |
| `EntityTypeRecordGroup` | record_group            |
| `EntityTypeRecord`      | record                  |
| `EntityTypeNamedEntity` | named_entity            |