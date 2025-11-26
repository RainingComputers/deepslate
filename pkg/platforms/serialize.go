package platforms

import (
	"github.com/vmihailenco/msgpack/v5"
)

// === Types ===

type NormContext struct {
	Ints      map[string]int      `msgpack:"ints,omitempty"`
	Durations map[string]Duration `msgpack:"durations,omitempty"`
	Bools     map[string]bool     `msgpack:"bools,omitempty"`
	Strs      map[string]string   `msgpack:"strs,omitempty"`
	Floats    map[string]float64  `msgpack:"floats,omitempty"`
	Bytes     map[string][]byte   `msgpack:"bytes,omitempty"`
	Errors    map[string]*string  `msgpack:"errors,omitempty"`
	Structs   map[string][]byte   `msgpack:"structs,omitempty"`
}

type EventUnion struct {
	Type    string            `msgpack:"type,omitempty"`
	Method  string            `msgpack:"method,omitempty"`
	Url     string            `msgpack:"url,omitempty"`
	Headers map[string]string `msgpack:"headers,omitempty"`
	Data    []byte            `msgpack:"data,omitempty"`
	Id      string            `msgpack:"id,omitempty"`
	Expire  uint64            `msgpack:"expire,omitempty"`
}

// === Intermediate (inter/uninter) ===

func interContext(ctx Context) (NormContext, error) {
	nctx := NormContext{
		Ints:      make(map[string]int),
		Durations: make(map[string]Duration),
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
		case Duration:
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

func UninterContext(nctx NormContext) Context {
	ctx := Context{
		Vars:    make(map[string]any),
		VarsSer: make(map[string][]byte),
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

		case TimerEvent:
			result[i] = EventUnion{
				Type:   "TimerEvent",
				Id:     e.Id,
				Expire: e.Expire,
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

		case "TimerEvent":
			result[i] = TimerEvent{
				Id:     u.Id,
				Expire: u.Expire,
			}
		}
	}

	return result
}

// === Serialize ===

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

func SerErr(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

// === Deserialize ===

func DeserializeContext(ctxSer []byte) (Context, error) {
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

	ctx := UninterContext(nctx)

	return ctx, nil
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

// === Utilities ===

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
