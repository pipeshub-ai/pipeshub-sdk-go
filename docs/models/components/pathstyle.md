# PathStyle

Folder path fields only. `windows` (file shares): `\` and `/` both separate folders and names match whatever their case. `posix` (object stores): names are matched as stored. Absent on other fields.

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.PathStylePosix

// Open enum: custom values can be created with a direct type cast
custom := components.PathStyle("custom_value")
```


## Values

| Name               | Value              |
| ------------------ | ------------------ |
| `PathStylePosix`   | posix              |
| `PathStyleWindows` | windows            |