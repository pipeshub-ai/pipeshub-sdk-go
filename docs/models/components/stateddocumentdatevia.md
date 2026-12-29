# StatedDocumentDateVia

How statedDocumentDate was stated: `user` through a person's session or
personal access token, `app` through an app or service token.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.StatedDocumentDateViaUser

// Open enum: custom values can be created with a direct type cast
custom := components.StatedDocumentDateVia("custom_value")
```


## Values

| Name                        | Value                       |
| --------------------------- | --------------------------- |
| `StatedDocumentDateViaUser` | user                        |
| `StatedDocumentDateViaApp`  | app                         |