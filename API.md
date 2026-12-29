# ofam.dev/o-agentkit — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/o-agentkit/bisect` (`package bisect`)

Package bisect locates a breaking branch among candidates in O(log N) probes, checking the full merged set first so flakes finish in O(1) and on-top commits in 2 probes.

### Functions
- `func Find(baseName string, names []string, topName string, run Probe) (blamed string, onTop, baseFailed, undecided bool, err error)` — Find locates a breaking branch (or topName / baseName) using inverted O(1) checks followed by O(log N) binary search and pair-interaction narrowing.

### Types
#### `type Outcome`
Outcome reports whether one trial passed, failed, or exceeded its time limit.
```go
type Outcome int
```

#### `type Probe`
Probe runs the command on the subset of branch indices in with and returns its outcome.
```go
type Probe func(what string, with []int) (Outcome, error)
```


## `ofam.dev/o-agentkit/recover` (`package recover`)

### Constants
```go
const (
	ClassInfra		= "infra"
	ClassFlake		= "flake"
	ClassClash		= "clash"
	ClassAgentSilent	= "agent_silent"
	ClassCode		= "code"
)
const DefaultSilentAutoRetrySec = 120
```

### Functions
- `func Classify(output string, err error) string` — Classify categorizes a step failure from its full pre-truncation output and error.
- `func LastLines(text string, maxLines int) string` — LastLines returns up to maxLines trailing non-empty trimmed lines of text.

### Types
#### `type Budget`
Budget tracks automatic fresh-agent recovery attempts and silence timing for one agent step. Strictly encapsulated: zero exported fields.
```go
type Budget struct {
	// contains filtered or unexported fields
}
```
- `func NewBudget(retries, silentSec int) *Budget` — NewBudget creates a recovery budget from step configuration. When retries <= 0, automatic recovery is disabled.
- `func (b *Budget) Limit() int` — Limit reports the maximum configured automatic fresh-agent retries.
- `func (b *Budget) OnPaneGone(harness, paneID string) (string, bool)` — OnPaneGone consumes one automatic retry when a strict agent pane exits without completing the step.
- `func (b *Budget) OnTick(now time.Time, active, bgKnown, userActive bool, bgCheck func() bool, harness, paneID string) (string, bool)` — OnTick observes pane activity and consumes one automatic retry after sustained silence with zero background work and zero user input.
- `func (b *Budget) ResetSilence()` — ResetSilence clears the silence clock at the start of a fresh wait.
- `func (b *Budget) Used() int` — Used reports how many automatic fresh-agent retries have been consumed.


## `ofam.dev/o-agentkit/runlayer` (`package runlayer`)

Package runlayer talks to the owner's Runlayer proxy: one MCP server (Streamable HTTP, JSON-RPC 2.0) through which the tools of Slack, Linear and others are found and run.

### Constants
```go
const (
	Tools	= "tools"
	Skills	= "skills"
	Agents	= "agents"
)
```

### Functions
- `func Channels(text string) []string` — Channels reads a list of channel names, separated by commas or lines. * stands for all.
- `func Digest(v any) string` — Digest is a short name for a value: the same value has the same one.
- `func Fill(args map[string]any, value func(name string) any) map[string]any` — Fill puts values into arguments: {{name}} alone becomes the value itself, inside a longer text it becomes text. An argument whose only value is missing is left out.
- `func PickReader(found []Found, server string) string` — PickReader chooses the tool to read with, among those that a search found: one of server that does not write by its name. It gives "" when none is sure.
- `func Text(v any) string` — Text is a value as text; empty for a list or an object.
- `func Time(v any) (time.Time, bool)` — Time reads RFC 3339, or seconds or milliseconds since 1970 as Slack gives them.
- `func Watched(channels []string, name string) bool` — Watched is true for a channel in the list, or for each one when the list has *.

### Types
#### `type Answer`
Answer is what a tool gave: its data, the list in it, and its text.
```go
type Answer struct {
	Raw	map[string]any		`json:"data,omitempty"`
	Items	[]map[string]any	`json:"-"`
	Text	string			`json:"text,omitempty"`
	Failed	bool			`json:"failed,omitempty"`
}
```
- `func (a Answer) Fault(tool string) error` — Fault is what a tool that failed says.

#### `type Client`
Client is one session with the proxy, for one goroutine. The proxy runs only tools that were searched for in the same session, so finding and running go through the same Client.
```go
type Client struct {
	// contains filtered or unexported fields
}
```
- `func Open(ctx context.Context, at Endpoint) (*Client, error)` — Open begins a session.
- `func (c *Client) Close(ctx context.Context)` — Close ends the session. A proxy that does not know how forgets it by itself.
- `func (c *Client) Find(ctx context.Context, what, query string) ([]Found, error)` — Find searches the tools, skills or agents of the proxy.
- `func (c *Client) Run(ctx context.Context, tool string, args map[string]any) (Answer, error)` — Run runs a tool that Find found in this session.

#### `type Endpoint`
Endpoint says where the proxy is. Header and Value are one more header for a proxy that wants a key; without a Header none is sent.
```go
type Endpoint struct {
	URL, Header, Value string
}
```

#### `type FieldMap`
FieldMap says how the answer of a tool is read. Each source is a path such as channel.name or messages.0.text; a|b takes the first one that is there.
```go
type FieldMap struct {
	Items	string			`json:"items"`
	ID	string			`json:"id"`
	Props	map[string]string	`json:"props"`
}
```
- `func (m FieldMap) Read(a Answer) []Item` — Read takes the things out of an answer.

#### `type Found`
Found is a tool, a skill or an agent of the proxy.
```go
type Found struct {
	ID		string		`json:"id,omitempty"`
	Name		string		`json:"name"`
	Server		string		`json:"server,omitempty"`
	Description	string		`json:"description,omitempty"`
	Input		map[string]any	`json:"input,omitempty"`
}
```

#### `type Item`
Item is one thing of a service: its ID there, and properties for a record.
```go
type Item struct {
	ID	string
	Props	map[string]any
}
```

