# ExpiryDays

Token lifetime in days. Defaults to `30` if omitted. Any other
value, including `"never"`, `null` and the string `"30"`, is a
`400` validation error. Tokens created earlier keep the
expiry they were issued with.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ExpiryDaysSeven
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `ExpiryDaysSeven`                    | 7                                    |
| `ExpiryDaysThirty`                   | 30                                   |
| `ExpiryDaysNinety`                   | 90                                   |
| `ExpiryDaysThreeHundredAndSixtyFive` | 365                                  |