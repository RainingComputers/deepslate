package platforms

import (
	"encoding/json"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

type NormContext struct {
	Ints      map[string]int           `msgpack:"ints,omitempty"      json:"ints,omitempty"`
	Durations map[string]time.Duration `msgpack:"durations,omitempty" json:"durations,omitempty"`
	Bools     map[string]bool          `msgpack:"bools,omitempty"     json:"bools,omitempty"`
	Strs      map[string]string        `msgpack:"strs,omitempty"      json:"strs,omitempty"`
	Floats    map[string]float64       `msgpack:"floats,omitempty"    json:"floats,omitempty"`
	Bytes     map[string][]byte        `msgpack:"bytes,omitempty"     json:"bytes,omitempty"`
	Errors    map[string]*string       `msgpack:"errors,omitempty"    json:"errors,omitempty"`
	Structs   map[string][]byte        `msgpack:"structs,omitempty"   json:"structs,omitempty"`
}

type EventUnion struct {
	Type     string            `msgpack:"type,omitempty"      json:"type,omitempty"`
	Method   string            `msgpack:"method,omitempty"    json:"method,omitempty"`
	Url      string            `msgpack:"url,omitempty"       json:"url,omitempty"`
	Headers  map[string]string `msgpack:"headers,omitempty"   json:"headers,omitempty"`
	Data     []byte            `msgpack:"data,omitempty"      json:"data,omitempty"`
	Id       string            `msgpack:"id,omitempty"        json:"id,omitempty"`
	Expire   uint64            `msgpack:"expire,omitempty"    json:"expire,omitempty"`
	Program  string            `msgpack:"program,omitempty"   json:"program,omitempty"`
	Name     string            `msgpack:"name,omitempty"      json:"name,omitempty"`
	Args     []byte            `msgpack:"args,omitempty"      json:"args,omitempty"`
	Value    int               `msgpack:"value,omitempty"     json:"value,omitempty"`
	ValBytes []byte            `msgpack:"val_bytes,omitempty" json:"val_bytes,omitempty"`
}

type EventNotifyUnion struct {
	Type     string `msgpack:"type,omitempty"`
	Targ     uint   `msgpack:"targ,omitempty"`
	Idx      uint   `msgpack:"idx,omitempty"`
	Url      string `msgpack:"url,omitempty"`
	Id       string `msgpack:"id,omitempty"`
	Response []byte `msgpack:"response,omitempty"`
	Err      string `msgpack:"err,omitempty"`
	Value    []byte `msgpack:"value,omitempty"`
	Ctx      []byte `msgpack:"ctx,omitempty"`
}

type PlatformNotificationUnion struct {
	AckID   uint64            `msgpack:"ack_id,omitempty"`
	WriteID uint64            `msgpack:"write_id,omitempty"`
	ID      uint              `msgpack:"id,omitempty"`
	Arrival int64             `msgpack:"arrival,omitempty"`
	PC      []int             `msgpack:"pc,omitempty"`
	Line    []int             `msgpack:"line,omitempty"`
	Tick    []int             `msgpack:"tick,omitempty"`
	Program []string          `msgpack:"program,omitempty"`
	Ctx     [][]byte          `msgpack:"ctx,omitempty"`
	Notify  *EventNotifyUnion `msgpack:"notify,omitempty"`
}

func interContext(ctx Context) (NormContext, error) {
	nctx := NormContext{
		Ints:      make(map[string]int),
		Durations: make(map[string]time.Duration),
		Bools:     make(map[string]bool),
		Strs:      make(map[string]string),
		Floats:    make(map[string]float64),
		Bytes:     make(map[string][]byte),
		Errors:    make(map[string]*string),
		Structs:   make(map[string][]byte),
	}

	for name, value := range ctx.Vars {
		switch v := value.(type) {
		case int:
			nctx.Ints[name] = v
		case bool:
			nctx.Bools[name] = v
		case string:
			nctx.Strs[name] = v
		case float64:
			nctx.Floats[name] = v
		case []byte:
			nctx.Bytes[name] = v
		case *string:
			nctx.Errors[name] = v
		case time.Duration:
			nctx.Durations[name] = v
		default:
			data, err := msgpack.Marshal(v)
			if err != nil {
				return NormContext{}, &PlatformError{
					Message: "unable to serialize struct variable",
					Err:     err,
				}
			}

			nctx.Structs[name] = data
		}
	}

	for name, data := range ctx.VarsSer {
		if _, exists := ctx.Vars[name]; !exists {
			nctx.Structs[name] = data
		}
	}

	return nctx, nil
}

func uninterContext(nctx NormContext) Context {
	ctx := Context{
		Vars:         make(map[string]any),
		VarsSer:      make(map[string][]byte),
		VarsVolatile: make(map[string]any),
	}

	for name, value := range nctx.Ints {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Bools {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Strs {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Floats {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Bytes {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Errors {
		ctx.Vars[name] = value
	}
	for name, value := range nctx.Durations {
		ctx.Vars[name] = value
	}

	ctx.VarsSer = nctx.Structs

	return ctx
}

func interEvents(events []Event) []EventUnion {
	result := make([]EventUnion, len(events))

	for i, event := range events {
		switch e := event.(type) {
		case HttpRequestEvent:
			result[i] = EventUnion{
				Type:    "HttpRequestEvent",
				Method:  e.Method,
				Url:     e.Url,
				Headers: e.Headers,
				Data:    e.Data,
			}
		case HttpListenEvent:
			result[i] = EventUnion{
				Type:   "HttpListenEvent",
				Method: e.Method,
				Url:    e.Url,
			}
		case HttpListenExclEvent:
			result[i] = EventUnion{
				Type:   "HttpListenExclEvent",
				Method: e.Method,
				Url:    e.Url,
			}
		case TimerEvent:
			result[i] = EventUnion{
				Type:   "TimerEvent",
				Id:     e.Id,
				Expire: e.Expire,
			}
		case CheckpointEvent:
			result[i] = EventUnion{
				Type: "CheckpointEvent",
				Id:   e.Id,
			}
		case SpawnEvent:
			result[i] = EventUnion{
				Type:    "SpawnEvent",
				Id:      e.Id,
				Program: e.Program,
				Name:    e.Name,
				Args:    e.Args,
			}
		case ChannelCreateEvent:
			result[i] = EventUnion{
				Type: "ChannelCreateEvent",
				Id:   e.Id,
			}
		case ChannelSendEvent:
			result[i] = EventUnion{
				Type:     "ChannelSendEvent",
				Id:       e.Id,
				ValBytes: e.Value,
			}
		case ChannelRecvEvent:
			result[i] = EventUnion{
				Type: "ChannelRecvEvent",
				Id:   e.Id,
			}
		case WaitGroupCreateEvent:
			result[i] = EventUnion{
				Type:  "WaitGroupCreateEvent",
				Id:    e.Id,
				Value: e.Value,
			}
		case WaitGroupAddEvent:
			result[i] = EventUnion{
				Type:  "WaitGroupAddEvent",
				Id:    e.Id,
				Value: e.Value,
			}
		case WaitGroupDoneEvent:
			result[i] = EventUnion{
				Type: "WaitGroupDoneEvent",
				Id:   e.Id,
			}
		case WaitGroupWaitEvent:
			result[i] = EventUnion{
				Type: "WaitGroupWaitEvent",
				Id:   e.Id,
			}
		case MutexCreateEvent:
			result[i] = EventUnion{
				Type: "MutexCreateEvent",
				Id:   e.Id,
			}
		case MutexAcquireEvent:
			result[i] = EventUnion{
				Type: "MutexAcquireEvent",
				Id:   e.Id,
			}
		case MutexReleaseEvent:
			result[i] = EventUnion{
				Type: "MutexReleaseEvent",
				Id:   e.Id,
			}
		}
	}

	return result
}

func uninterEvents(unions []EventUnion) []Event {
	result := make([]Event, len(unions))

	for i, u := range unions {
		switch u.Type {
		case "HttpRequestEvent":
			result[i] = HttpRequestEvent{
				Method:  u.Method,
				Url:     u.Url,
				Headers: u.Headers,
				Data:    u.Data,
			}
		case "HttpListenEvent":
			result[i] = HttpListenEvent{
				Method: u.Method,
				Url:    u.Url,
			}
		case "HttpListenExclEvent":
			result[i] = HttpListenExclEvent{
				Method: u.Method,
				Url:    u.Url,
			}
		case "TimerEvent":
			result[i] = TimerEvent{
				Id:     u.Id,
				Expire: u.Expire,
			}
		case "CheckpointEvent":
			result[i] = CheckpointEvent{
				Id: u.Id,
			}
		case "SpawnEvent":
			result[i] = SpawnEvent{
				Id:      u.Id,
				Program: u.Program,
				Name:    u.Name,
				Args:    u.Args,
			}
		case "ChannelCreateEvent":
			result[i] = ChannelCreateEvent{Id: u.Id}
		case "ChannelSendEvent":
			result[i] = ChannelSendEvent{Id: u.Id, Value: u.ValBytes}
		case "ChannelRecvEvent":
			result[i] = ChannelRecvEvent{Id: u.Id}
		case "WaitGroupCreateEvent":
			result[i] = WaitGroupCreateEvent{Id: u.Id, Value: u.Value}
		case "WaitGroupAddEvent":
			result[i] = WaitGroupAddEvent{Id: u.Id, Value: u.Value}
		case "WaitGroupDoneEvent":
			result[i] = WaitGroupDoneEvent{Id: u.Id}
		case "WaitGroupWaitEvent":
			result[i] = WaitGroupWaitEvent{Id: u.Id}
		case "MutexCreateEvent":
			result[i] = MutexCreateEvent{Id: u.Id}
		case "MutexAcquireEvent":
			result[i] = MutexAcquireEvent{Id: u.Id}
		case "MutexReleaseEvent":
			result[i] = MutexReleaseEvent{Id: u.Id}
		}
	}

	return result
}

func interEventNotify(notify EventNotify) (*EventNotifyUnion, error) {
	if notify == nil {
		return nil, nil
	}

	switch n := notify.(type) {
	case HttpListenEventNotify:
		return &EventNotifyUnion{
			Type:     "HttpListenEventNotify",
			Targ:     n.Targ,
			Idx:      n.Idx,
			Url:      n.Url,
			Response: n.Response,
			Err:      n.Err,
		}, nil
	case HttpListenExclEventNotify:
		return &EventNotifyUnion{
			Type:     "HttpListenExclEventNotify",
			Targ:     n.Targ,
			Idx:      n.Idx,
			Url:      n.Url,
			Response: n.Response,
		}, nil
	case TimerEventNotify:
		return &EventNotifyUnion{
			Type: "TimerEventNotify",
			Targ: n.Targ,
			Idx:  n.Idx,
			Id:   n.Id,
			Err:  n.Err,
		}, nil
	case CheckpointEventNotify:
		return &EventNotifyUnion{
			Type: "CheckpointEventNotify",
			Targ: n.Targ,
			Idx:  n.Idx,
			Id:   n.Id,
			Err:  n.Err,
		}, nil
	case SpawnEventNotify:
		return &EventNotifyUnion{
			Type: "SpawnEventNotify",
			Targ: n.Targ,
			Idx:  n.Idx,
			Id:   n.Id,
			Err:  n.Err,
		}, nil
	case ChannelCreateEventNotify:
		return &EventNotifyUnion{
			Type: "ChannelCreateEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case ChannelSendEventNotify:
		return &EventNotifyUnion{
			Type: "ChannelSendEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case ChannelRecvEventNotify:
		return &EventNotifyUnion{
			Type: "ChannelRecvEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Value: n.Value, Err: n.Err,
		}, nil
	case WaitGroupCreateEventNotify:
		return &EventNotifyUnion{
			Type: "WaitGroupCreateEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case WaitGroupAddEventNotify:
		return &EventNotifyUnion{
			Type: "WaitGroupAddEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case WaitGroupDoneEventNotify:
		return &EventNotifyUnion{
			Type: "WaitGroupDoneEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case WaitGroupWaitEventNotify:
		return &EventNotifyUnion{
			Type: "WaitGroupWaitEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case MutexCreateEventNotify:
		return &EventNotifyUnion{
			Type: "MutexCreateEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case MutexAcquireEventNotify:
		return &EventNotifyUnion{
			Type: "MutexAcquireEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	case MutexReleaseEventNotify:
		return &EventNotifyUnion{
			Type: "MutexReleaseEventNotify",
			Targ: n.Targ, Idx: n.Idx, Id: n.Id, Err: n.Err,
		}, nil
	}

	return nil, nil
}

func uninterEventNotify(u *EventNotifyUnion) (EventNotify, error) {
	if u == nil {
		return nil, nil
	}

	switch u.Type {
	case "HttpListenEventNotify":
		return HttpListenEventNotify{
			Targ:     u.Targ,
			Idx:      u.Idx,
			Url:      u.Url,
			Response: u.Response,
			Err:      u.Err,
		}, nil
	case "HttpListenExclEventNotify":
		return HttpListenExclEventNotify{
			Targ:     u.Targ,
			Idx:      u.Idx,
			Url:      u.Url,
			Response: u.Response,
		}, nil
	case "TimerEventNotify":
		return TimerEventNotify{
			Targ: u.Targ,
			Idx:  u.Idx,
			Id:   u.Id,
			Err:  u.Err,
		}, nil
	case "CheckpointEventNotify":
		return CheckpointEventNotify{
			Targ: u.Targ,
			Idx:  u.Idx,
			Id:   u.Id,
			Err:  u.Err,
		}, nil
	case "SpawnEventNotify":
		return SpawnEventNotify{
			Targ: u.Targ,
			Idx:  u.Idx,
			Id:   u.Id,
			Err:  u.Err,
		}, nil
	case "ChannelCreateEventNotify":
		return ChannelCreateEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "ChannelSendEventNotify":
		return ChannelSendEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "ChannelRecvEventNotify":
		return ChannelRecvEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Value: u.Value, Err: u.Err,
		}, nil
	case "WaitGroupCreateEventNotify":
		return WaitGroupCreateEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "WaitGroupAddEventNotify":
		return WaitGroupAddEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "WaitGroupDoneEventNotify":
		return WaitGroupDoneEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "WaitGroupWaitEventNotify":
		return WaitGroupWaitEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "MutexCreateEventNotify":
		return MutexCreateEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "MutexAcquireEventNotify":
		return MutexAcquireEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	case "MutexReleaseEventNotify":
		return MutexReleaseEventNotify{
			Targ: u.Targ, Idx: u.Idx, Id: u.Id,
			Err: u.Err,
		}, nil
	}

	return nil, nil
}

func interNotification(
	ackID uint64,
	writeID uint64,
	notification PlatformNotification,
) (PlatformNotificationUnion, error) {
	ctxSers := make([][]byte, len(notification.Ctx))
	for i, ctx := range notification.Ctx {
		ctxSer, err := SerCtx(ctx)
		if err != nil {
			return PlatformNotificationUnion{}, err
		}

		ctxSers[i] = ctxSer
	}

	notify, err := interEventNotify(notification.Notify)
	if err != nil {
		return PlatformNotificationUnion{}, err
	}

	return PlatformNotificationUnion{
		AckID:   ackID,
		WriteID: writeID,
		ID:      notification.ID,
		Arrival: notification.Arrival,
		PC:      notification.PC,
		Line:    notification.Line,
		Tick:    notification.Tick,
		Program: notification.Program,
		Ctx:     ctxSers,
		Notify:  notify,
	}, nil
}

func uninterNotification(u PlatformNotificationUnion) (PlatformNotification, error) {
	notify, err := uninterEventNotify(u.Notify)
	if err != nil {
		return PlatformNotification{}, err
	}

	ctxs := make([]Context, len(u.Ctx))
	for i, ctxSer := range u.Ctx {
		ctx, err := DeserCtx(ctxSer)
		if err != nil {
			return PlatformNotification{}, err
		}

		ctxs[i] = ctx
	}

	return PlatformNotification{
		ID:      u.ID,
		Arrival: u.Arrival,
		PC:      u.PC,
		Line:    u.Line,
		Tick:    u.Tick,
		Program: u.Program,
		Ctx:     ctxs,
		Notify:  notify,
	}, nil
}

func GetStatus(await []Event, isolateErr error) (string, bool) {
	if len(await) > 0 {
		return "awaiting", false
	}

	if isolateErr != nil {
		return "error", true
	}

	return "done", true
}

func Keys(events []Event) []string {
	keys := make([]string, len(events))
	for i, event := range events {
		keys[i] = event.Key()
	}

	return keys
}

func SerErr(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

func SerIntList(values []int) ([]byte, error) {
	data, err := msgpack.Marshal(values)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize int list",
			Err:     err,
		}
	}

	return data, nil
}

func DeserIntList(data []byte) ([]int, error) {
	var values []int

	if len(data) > 0 {
		err := msgpack.Unmarshal(data, &values)
		if err != nil {
			return nil, &PlatformError{
				Message: "unable to deserialize int list",
				Err:     err,
			}
		}
	}

	return values, nil
}

func SerStrList(values []string) ([]byte, error) {
	data, err := msgpack.Marshal(values)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize string list",
			Err:     err,
		}
	}

	return data, nil
}

func DeserStrList(data []byte) ([]string, error) {
	var values []string

	if len(data) > 0 {
		err := msgpack.Unmarshal(data, &values)
		if err != nil {
			return nil, &PlatformError{
				Message: "unable to deserialize string list",
				Err:     err,
			}
		}
	}

	return values, nil
}

func SerCtx(ctx Context) ([]byte, error) {
	nctx, err := interContext(ctx)
	if err != nil {
		return nil, err
	}

	data, err := msgpack.Marshal(nctx)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize context",
			Err:     err,
		}
	}

	return data, nil
}

func DeserCtx(ctxSer []byte) (Context, error) {
	var nctx NormContext

	if len(ctxSer) > 0 {
		err := msgpack.Unmarshal(ctxSer, &nctx)
		if err != nil {
			return Context{}, &PlatformError{
				Message: "unable to deserialize context",
				Err:     err,
			}
		}
	}

	ctx := uninterContext(nctx)

	return ctx, nil
}

func SerCtxList(ctxs []Context) ([]byte, error) {
	ctxSers := make([][]byte, len(ctxs))

	for i, ctx := range ctxs {
		ctxSer, err := SerCtx(ctx)
		if err != nil {
			return nil, err
		}

		ctxSers[i] = ctxSer
	}

	data, err := msgpack.Marshal(ctxSers)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize context list",
			Err:     err,
		}
	}

	return data, nil
}

func DeserCtxList(ctxListSer []byte) ([]Context, error) {
	var ctxSers [][]byte

	if len(ctxListSer) > 0 {
		err := msgpack.Unmarshal(ctxListSer, &ctxSers)
		if err != nil {
			return nil, &PlatformError{
				Message: "unable to deserialize context list",
				Err:     err,
			}
		}
	}

	ctxs := make([]Context, len(ctxSers))
	for i, ctxSer := range ctxSers {
		ctx, err := DeserCtx(ctxSer)
		if err != nil {
			return nil, err
		}

		ctxs[i] = ctx
	}

	return ctxs, nil
}

func SerCtxJSON(ctx Context) ([]byte, error) {
	nctx, err := interContext(ctx)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(nctx)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize context",
			Err:     err,
		}
	}

	return data, nil
}

func DeserCtxJSON(ctxSer []byte) (Context, error) {
	var nctx NormContext

	if len(ctxSer) > 0 {
		err := json.Unmarshal(ctxSer, &nctx)
		if err != nil {
			return Context{}, &PlatformError{
				Message: "unable to deserialize context",
				Err:     err,
			}
		}
	}

	ctx := uninterContext(nctx)

	return ctx, nil
}

func SerCtxListJSON(ctxs []Context) ([][]byte, error) {
	ctxSers := make([][]byte, len(ctxs))

	for i, ctx := range ctxs {
		ctxSer, err := SerCtxJSON(ctx)
		if err != nil {
			return nil, err
		}

		ctxSers[i] = ctxSer
	}

	return ctxSers, nil
}

func DeserCtxListJSON(ctxSers [][]byte) ([]Context, error) {
	ctxs := make([]Context, len(ctxSers))

	for i, ctxSer := range ctxSers {
		ctx, err := DeserCtxJSON(ctxSer)
		if err != nil {
			return nil, err
		}

		ctxs[i] = ctx
	}

	return ctxs, nil
}

func SerEvents(events []Event) ([]byte, error) {
	if len(events) == 0 {
		return []byte{}, nil
	}

	unions := interEvents(events)

	data, err := msgpack.Marshal(unions)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize events",
			Err:     err,
		}
	}

	return data, nil
}

func DeserEvents(eventsSer []byte) ([]Event, error) {
	var events []Event

	if len(eventsSer) > 0 {
		var unions []EventUnion

		err := msgpack.Unmarshal(eventsSer, &unions)
		if err != nil {
			return nil, &PlatformError{
				Message: "unable to deserialize events",
				Err:     err,
			}
		}

		events = uninterEvents(unions)
	}

	if events == nil {
		events = []Event{}
	}

	return events, nil
}

func SerEventsJSON(events []Event) ([]byte, error) {
	if len(events) == 0 {
		return []byte("[]"), nil
	}

	unions := interEvents(events)

	data, err := json.Marshal(unions)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize events",
			Err:     err,
		}
	}

	return data, nil
}

func DeserEventsJSON(eventsSer []byte) ([]Event, error) {
	var events []Event

	if len(eventsSer) > 0 {
		var unions []EventUnion

		err := json.Unmarshal(eventsSer, &unions)
		if err != nil {
			return nil, &PlatformError{
				Message: "unable to deserialize events",
				Err:     err,
			}
		}

		events = uninterEvents(unions)
	}

	if events == nil {
		events = []Event{}
	}

	return events, nil
}

func SerNotification(
	ackID uint64,
	writeID uint64,
	notification PlatformNotification,
) ([]byte, error) {
	u, err := interNotification(ackID, writeID, notification)
	if err != nil {
		return nil, err
	}

	data, err := msgpack.Marshal(u)
	if err != nil {
		return nil, &PlatformError{
			Message: "unable to serialize notification",
			Err:     err,
		}
	}

	return data, nil
}

func DeserNotification(data []byte) (PlatformNotification, error) {
	var u PlatformNotificationUnion

	err := msgpack.Unmarshal(data, &u)
	if err != nil {
		return PlatformNotification{}, &PlatformError{
			Message: "unable to deserialize notification",
			Err:     err,
		}
	}

	return uninterNotification(u)
}
