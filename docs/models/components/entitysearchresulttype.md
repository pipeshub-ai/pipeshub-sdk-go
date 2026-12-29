# EntitySearchResultType

Kind of entity a search result is, and what `POST /search/entities` can be narrowed to: one of the `EntityType` values, or `person` (a member of the organisation named by records) or `organization` (an external organisation, such as a CRM account).

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.EntitySearchResultTypeDepartment

// Open enum: custom values can be created with a direct type cast
custom := components.EntitySearchResultType("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `EntitySearchResultTypeDepartment`   | department                           |
| `EntitySearchResultTypeCategory`     | category                             |
| `EntitySearchResultTypeSubcategory`  | subcategory                          |
| `EntitySearchResultTypeTopic`        | topic                                |
| `EntitySearchResultTypeLanguage`     | language                             |
| `EntitySearchResultTypeRecordGroup`  | record_group                         |
| `EntitySearchResultTypeRecord`       | record                               |
| `EntitySearchResultTypeNamedEntity`  | named_entity                         |
| `EntitySearchResultTypePerson`       | person                               |
| `EntitySearchResultTypeOrganization` | organization                         |