package platforms

type WorkersSummary struct {
	Total    uint `db:"total"`
	Awaiting uint `db:"awaiting"`
	Success  uint `db:"success"`
	Error    uint `db:"error"`
	Events   uint `db:"events"`
}

type IsolateState struct {
	ID      uint     `db:"id"`
	Name    string   `db:"name"`
	Program string   `db:"program"`
	Await   []string `db:"await"`
	Status  string   `db:"status"`
	Error   string   `db:"error"`
	Context []byte   `db:"context"`
}

type PlatformInspectorEvent interface {
	Type() string
}
type IsolateCreateEvent struct {
	IsolateState
}
type IsolateUpdateEvent struct {
	IsolateState
}
type IsolateTraceEvent struct {
	Trace
}

func (*IsolateCreateEvent) Type() string { return "IsolateCreateEvent" }
func (*IsolateUpdateEvent) Type() string { return "IsolateUpdateEvent" }
func (*IsolateTraceEvent) Type() string  { return "IsolateTraceEvent" }

type PlatformInspector interface {
	InspectorVersion() (string, string)
	InspectorSummary() (WorkersSummary, error)
	InspectorGet(id uint) (IsolateState, error)
	InspectorTraces(id uint) ([]Trace, error)
	InspectorList(last uint, limit uint) ([]IsolateState, error)
	InspectorListen() (chan PlatformInspectorEvent, error)
}
