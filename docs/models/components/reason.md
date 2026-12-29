# Reason

`no_access`: the source is not the viewer's to read (shared chats and
searches). `no_longer_accessible`: the viewer's own saved search holds
a hit on a record they can no longer read. `access_check_unavailable`:
access could not be confirmed; try again. Left out of a source stored
that way: a copied question's.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ReasonNoAccess

// Open enum: custom values can be created with a direct type cast
custom := components.Reason("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `ReasonNoAccess`               | no_access                      |
| `ReasonNoLongerAccessible`     | no_longer_accessible           |
| `ReasonAccessCheckUnavailable` | access_check_unavailable       |