package platforms

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type NormContext struct {
	Vars map[string]any
}

func (c NormContext) SetVar(name string, value any) {
	c.Vars[name] = value
}
func (c NormContext) GetVar(name string) any {
	return c.Vars[name]
}
func (c NormContext) GenKey() string {
	return uuid.Must(uuid.NewV7()).String()
}
func (c NormContext) MillisNow() int64 {
	return time.Now().UnixMilli()
}

type Event interface{ Key() string }

type HttpRequestEvent struct {
	Method  string
	Url     string
	Headers map[string]string
	Data    []byte
}
type HttpListenEvent struct {
	Method string
	Url    string
}
type TimerEvent struct {
	Id     string
	Expire uint64
}

func (e HttpRequestEvent) Key() string { return e.Url }
func (e HttpListenEvent) Key() string  { return e.Url }
func (e TimerEvent) Key() string       { return e.Id }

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

func (e HttpListenEventNotify) Target() uint { return e.Targ }
func (e TimerEventNotify) Target() uint      { return e.Targ }
func (e HttpListenEventNotify) Index() uint  { return e.Idx }
func (e TimerEventNotify) Index() uint       { return e.Idx }
func (e HttpListenEventNotify) Key() string  { return e.Url }
func (e TimerEventNotify) Key() string       { return e.Id }

type Trace struct {
	Isolate    uint64 `db:"isolate"`
	Key        string `db:"key"`
	PC         int    `db:"pc"`
	Arrival    uint64 `db:"arrival"`
	Updated    uint64 `db:"updated"`
	Terminated bool   `db:"terminated"`
}

type PlatformNotification struct {
	Ack     func(err error)
	Notify  EventNotify
	ID      uint
	PC      int
	Tick    int
	Program string
	Arrival uint64
	Ctx     NormContext
}

type Platform interface {
	Allocate() (uint, NormContext, error)
	Create(
		pc int,
		tick int,
		events []Event,
		err error,
		name string,
		program string,
		allocid uint,
		ctx NormContext,
	) (uint, bool, error)
	Update(
		notification PlatformNotification,
		pc int,
		next_tick int,
		events []Event,
		err error,
		ctx NormContext,
	) error
	GetVar(name string, var_ string) (any, error)
	GetTrace(name string) ([]Trace, error)
	Listen(
		parallelism uint,
		shutdownCtx context.Context,
	) (chan PlatformNotification, error)
}
