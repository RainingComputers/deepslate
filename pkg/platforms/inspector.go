package platforms

type WorkersSummary struct {
	Total    uint `db:"total"`
	Awaiting uint `db:"awaiting"`
	Success  uint `db:"success"`
	Error    uint `db:"error"`
	Events   uint `db:"events"`
}

type IsolateState struct {
	ID        uint     `db:"id"`
	Name      string   `db:"name"`
	Program   string   `db:"program"`
	Source    string   `db:"source"`
	Lang      string   `db:"lang"`
	Line      int      `db:"line"`
	Tick      int      `db:"tick"`
	Await     []string `db:"await"`
	Status    string   `db:"status"`
	Error     string   `db:"error"`
	Context   []byte   `db:"context"`
	CreatedAt int64    `db:"created_at"`
}

type IsolateListResult struct {
	Isolates   []IsolateState
	HasPrev    bool
	HasNext    bool
	PrevAfter  uint
	NextBefore uint
}

type PlatformInspector interface {
	InspectorVersion() (string, string)
	InspectorSummary() (WorkersSummary, error)
	InspectorGet(id uint) (IsolateState, error)
	InspectorTraces(id uint) ([]Trace, error)
	InspectorList(before uint, after uint, limit uint) (IsolateListResult, error)
}
