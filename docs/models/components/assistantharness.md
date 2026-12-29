# AssistantHarness

Which harness a chat turn asks for; the server decides. `durable`: an
assistant turn in `agent` mode asks for the durable agent harness,
admitted when the organization's agent harness is on (Labs "Agent
harness"); other modes ignore it. `legacy`: the person chose the
classic chat (CTL-7). It is honoured for a conversation with no
durable turns, unless the agent has an engine profile and so runs
only on the harness. A conversation already on the harness stays
there. Absent: the server's default for the turn.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.AssistantHarnessDurable
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `AssistantHarnessDurable` | durable                   |
| `AssistantHarnessLegacy`  | legacy                    |