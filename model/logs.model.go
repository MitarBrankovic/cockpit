package model

// Log query models. Requests carry the proto field names (snake_case), as the
// gateway's grpcurl parser accepts them; the node goes in the route. Answers
// follow the protobuf JSON mapping: camelCase, 64-bit counters as strings,
// empty fields left out.

// LogPeriod bounds a query in time: From is included, To is not. Both are
// RFC 3339 times; an empty one leaves that side open.
type LogPeriod struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

type LogNodesRequest struct {
	Period *LogPeriod `json:"period,omitempty"`
}

type LogNode struct {
	Node     string `json:"node"`
	LogLines string `json:"logLines,omitempty"`
	Events   string `json:"events,omitempty"`
	First    string `json:"first,omitempty"`
	Last     string `json:"last,omitempty"`
}

type LogNodesResponse struct {
	Nodes []LogNode `json:"nodes"`
}

type LogContainersRequest struct {
	Period *LogPeriod `json:"period,omitempty"`
}

type LogContainer struct {
	ContainerID string `json:"containerId"`
	Name        string `json:"name,omitempty"`
	Image       string `json:"image,omitempty"`
	App         string `json:"app,omitempty"`
	LogLines    string `json:"logLines,omitempty"`
	Events      string `json:"events,omitempty"`
	First       string `json:"first,omitempty"`
	Last        string `json:"last,omitempty"`
}

type LogContainersResponse struct {
	Containers []LogContainer `json:"containers"`
}

type LogLinesRequest struct {
	Period    *LogPeriod `json:"period,omitempty"`
	App       string     `json:"app,omitempty"`
	Container string     `json:"container,omitempty"`
	Stream    string     `json:"stream,omitempty"`
	Contains  string     `json:"contains,omitempty"`
	PageSize  int        `json:"page_size,omitempty"`
	PageToken string     `json:"page_token,omitempty"`
}

type LogLine struct {
	Time        string `json:"time"`
	Node        string `json:"node,omitempty"`
	App         string `json:"app,omitempty"`
	ContainerID string `json:"containerId,omitempty"`
	Name        string `json:"name,omitempty"`
	Image       string `json:"image,omitempty"`
	Stream      string `json:"stream,omitempty"`
	Line        string `json:"line"`
	State       string `json:"state,omitempty"`
	Epoch       int    `json:"epoch,omitempty"`
	Truncated   bool   `json:"truncated,omitempty"`
}

type LogLinesResponse struct {
	Lines         []LogLine `json:"lines"`
	NextPageToken string    `json:"nextPageToken,omitempty"`
}

type LogEventsRequest struct {
	Period    *LogPeriod `json:"period,omitempty"`
	Container string     `json:"container,omitempty"`
	Kind      string     `json:"kind,omitempty"`
	PageSize  int        `json:"page_size,omitempty"`
	PageToken string     `json:"page_token,omitempty"`
}

type LogEvent struct {
	Time        string `json:"time"`
	Node        string `json:"node,omitempty"`
	App         string `json:"app,omitempty"`
	ContainerID string `json:"containerId,omitempty"`
	Name        string `json:"name,omitempty"`
	Image       string `json:"image,omitempty"`
	Runtime     string `json:"runtime,omitempty"`
	Action      string `json:"action,omitempty"`
	Kind        string `json:"kind,omitempty"`
	State       string `json:"state,omitempty"`
	Epoch       int    `json:"epoch,omitempty"`
	ExitCode    *int   `json:"exitCode,omitempty"`
	OomKilled   bool   `json:"oomKilled,omitempty"`
	Inferred    bool   `json:"inferred,omitempty"`
}

type LogEventsResponse struct {
	Events        []LogEvent `json:"events"`
	NextPageToken string     `json:"nextPageToken,omitempty"`
}
