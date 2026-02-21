package platforms

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"
)

type Context struct {
	VarsSer map[string][]byte `msgpack:"varsser,omitempty"`
	Vars    map[string]any    `msgpack:"vars,omitempty"`
}

func (c Context) GenKey() string {
	return uuid.Must(uuid.NewV7()).String()
}

func (c Context) MillisNow() int64 {
	return time.Now().UTC().UnixMilli()
}

func (c Context) SetVar(name string, value any) {
	c.Vars[name] = value
}

func GetVarNoPanic(c Context, name string) (any, error) {
	if v, ok := c.Vars[name]; ok {
		return v, nil
	}

	data, ok := c.VarsSer[name]
	if !ok {
		return nil, &PlatformVarDoesNotExistError{
			VarName: name,
		}
	}

	var value any
	err := msgpack.Unmarshal(data, &value)
	if err != nil {
		return nil, &PlatformError{
			Message: fmt.Sprintf("unable to unmarshal variable %s", name),
			Err:     err,
		}
	}

	c.Vars[name] = value

	return value, nil
}

func GetVar[T any](c Context, name string) T {
	value, err := GetVarNoPanic(c, name)
	if err != nil {
		panic(err.Error())
	}

	return value.(T)
}

func GetError(c Context, name string) *string {
	if v, ok := c.Vars[name]; ok {
		if v == nil {
			return nil
		}

		vStr := v.(*string)
		if vStr == nil || *vStr == "" {
			return nil
		}

		return vStr
	}

	return nil
}

type Event interface{ Key() string }

type HttpRequestEvent struct {
	Method  string            `json:"method"`
	Url     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Data    []byte            `json:"data"`
}

type HttpListenEvent struct {
	Method string `json:"method"`
	Url    string `json:"url"`
}

type TimerEvent struct {
	Id     string `json:"id"`
	Expire uint64 `json:"expire"`
}

type CheckpointEvent struct {
	Id string `json:"id"`
}

type SpawnEvent struct {
	Id      string `json:"id"`
	Program string `json:"program"`
	Name    string `json:"name"`
	Args    []byte `json:"args"`
}

func (e HttpRequestEvent) Key() string { return e.Url }
func (e HttpListenEvent) Key() string  { return e.Url }
func (e TimerEvent) Key() string       { return e.Id }
func (e CheckpointEvent) Key() string  { return e.Id }
func (e SpawnEvent) Key() string       { return e.Id }

type EventNotify interface {
	Target() uint
	Index() uint
	Key() string
}

type HttpListenEventNotify struct {
	Targ     uint
	Idx      uint
	Url      string
	Response []byte
	Err      string
}
type TimerEventNotify struct {
	Targ uint
	Idx  uint
	Id   string
	Err  string
}
type CheckpointEventNotify struct {
	Targ uint
	Idx  uint
	Id   string
	Err  string
}
type SpawnEventNotify struct {
	Targ uint
	Idx  uint
	Id   string
	Err  string
}

func (e HttpListenEventNotify) Target() uint { return e.Targ }
func (e TimerEventNotify) Target() uint      { return e.Targ }
func (e CheckpointEventNotify) Target() uint { return e.Targ }
func (e SpawnEventNotify) Target() uint      { return e.Targ }
func (e HttpListenEventNotify) Index() uint  { return e.Idx }
func (e TimerEventNotify) Index() uint       { return e.Idx }
func (e CheckpointEventNotify) Index() uint  { return e.Idx }
func (e SpawnEventNotify) Index() uint       { return e.Idx }
func (e HttpListenEventNotify) Key() string  { return e.Url }
func (e TimerEventNotify) Key() string       { return e.Id }
func (e CheckpointEventNotify) Key() string  { return e.Id }
func (e SpawnEventNotify) Key() string       { return e.Id }

type Trace struct {
	ID           uint   `db:"id"`
	Isolate      uint   `db:"isolate"`
	Key          string `db:"key"`
	BeforePC     int    `db:"before_pc"`
	AfterPC      int    `db:"after_pc"`
	LineBefore   int    `db:"line_before"`
	LineAfter    int    `db:"line_after"`
	BeforeSource string `db:"before_source"`
	AfterSource  string `db:"after_source"`
	BeforeCtx    []byte `db:"before_ctx"`
	AfterCtx     []byte `db:"after_ctx"`
	Arrival      int64  `db:"arrival"`
	Updated      int64  `db:"updated"`
	Terminated   bool   `db:"terminated"`
}

type PlatformNotification struct {
	Ack     func(txn any, err error)
	Notify  EventNotify
	ID      uint
	PC      int
	Line    int
	Tick    int
	Program string
	Arrival int64
	Ctx     Context
}

type WorkersSummary struct {
	Total    uint `db:"total"`
	Awaiting uint `db:"awaiting"`
	Success  uint `db:"success"`
	Error    uint `db:"error"`
	Events   uint `db:"events"`
}

type IsolateState struct {
	ID        uint   `db:"id"`
	Name      string `db:"name"`
	Program   string `db:"program"`
	Source    string `db:"source"`
	Lang      string `db:"lang"`
	Line      int    `db:"line"`
	Tick      int    `db:"tick"`
	Events    []byte `db:"events"`
	Status    string `db:"status"`
	Error     string `db:"error"`
	Context   []byte `db:"context"`
	CreatedAt int64  `db:"created_at"`
}

type IsolateListResult struct {
	Isolates   []IsolateState
	HasPrev    bool
	HasNext    bool
	PrevAfter  uint
	NextBefore uint
	PrevBefore uint
}

type Platform interface {
	Allocate() (uint, error)
	Spawn(
		pc int,
		line int,
		tick int,
		events []Event,
		err error,
		name string,
		program string,
		source string,
		lang string,
		allocid uint,
		ctx Context,
		txn any,
	) (uint, bool, error)
	Update(
		notification PlatformNotification,
		pc int,
		line int,
		next_tick int,
		events []Event,
		err error,
		source string,
		ctx Context,
	) (any, error)
	GetVar(name string, var_ string) (any, error)
	GetTrace(name string) ([]Trace, error)
	Listen(
		parallelism uint,
		spawnChildFn func(name string, program string, args []byte, txn any) error,
		shutdownCtx context.Context,
	) (chan PlatformNotification, error)
	InspectorVersion() (string, string)
	InspectorSummary() (WorkersSummary, error)
	InspectorGet(id uint) (IsolateState, error)
	InspectorTraces(id uint) ([]Trace, error)
	InspectorList(before uint, after uint, limit uint) (IsolateListResult, error)
}
