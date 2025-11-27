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
	Line      int      `db:"line"`
	Tick      int      `db:"tick"`
	Await     []string `db:"await"`
	Status    string   `db:"status"`
	Error     string   `db:"error"`
	Context   []byte   `db:"context"`
	CreatedAt int64    `db:"created_at"`
}

type PlatformInspector interface {
	InspectorVersion() (string, string)
	InspectorSummary() (WorkersSummary, error)
	InspectorGet(id uint) (IsolateState, error)
	InspectorTraces(id uint) ([]Trace, error)
	InspectorList(last uint, limit uint) ([]IsolateState, error)
	InspectorGetSource(program string) (bool, string)
}
