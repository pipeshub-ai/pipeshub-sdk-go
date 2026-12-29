# Locality

Present when the admin declared the model local: it runs on a model server on this deployment's private network. On such a model the model thinks only when a reasoning effort was chosen (by the user, the agent or the model's own default), or by the Private AI mode's own default when none was: `gpu_large` defaults to `high`, `cpu` and `gpu_small` to off.

## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/operations"
)

value := operations.LocalityLocal
```


## Values

| Name            | Value           |
| --------------- | --------------- |
| `LocalityLocal` | local           |