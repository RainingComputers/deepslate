package platform_internal

import (
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

type EventUnion struct {
	Type    string            `msgpack:"type,omitempty"`
	Method  string            `msgpack:"method,omitempty"`
	Url     string            `msgpack:"url,omitempty"`
	Headers map[string]string `msgpack:"headers,omitempty"`
	Data    []byte            `msgpack:"data,omitempty"`
	Id      string            `msgpack:"id,omitempty"`
	Expire  uint64            `msgpack:"expire,omitempty"`
}

func interEvents(events []platforms.Event) []EventUnion {
	result := make([]EventUnion, len(events))

	for i, event := range events {
		switch e := event.(type) {
		case platforms.HttpRequestEvent:
			result[i] = EventUnion{
				Type:    "HttpRequestEvent",
				Method:  e.Method,
				Url:     e.Url,
				Headers: e.Headers,
				Data:    e.Data,
			}

		case platforms.HttpListenEvent:
			result[i] = EventUnion{
				Type:   "HttpListenEvent",
				Method: e.Method,
				Url:    e.Url,
			}

		case platforms.TimerEvent:
			result[i] = EventUnion{
				Type:   "TimerEvent",
				Id:     e.Id,
				Expire: e.Expire,
			}
		}
	}

	return result
}

func uninterEvents(unions []EventUnion) []platforms.Event {
	result := make([]platforms.Event, len(unions))

	for i, u := range unions {
		switch u.Type {
		case "HttpRequestEvent":
			result[i] = platforms.HttpRequestEvent{
				Method:  u.Method,
				Url:     u.Url,
				Headers: u.Headers,
				Data:    u.Data,
			}

		case "HttpListenEvent":
			result[i] = platforms.HttpListenEvent{
				Method: u.Method,
				Url:    u.Url,
			}

		case "TimerEvent":
			result[i] = platforms.TimerEvent{
				Id:     u.Id,
				Expire: u.Expire,
			}
		}
	}

	return result
}

type NormContext struct {
	Ints      map[string]int           `msgpack:"ints,omitempty"`
	Durations map[string]time.Duration `msgpack:"durations,omitempty"`
	Bools     map[string]bool          `msgpack:"bools,omitempty"`
	Strs      map[string]string        `msgpack:"strs,omitempty"`
	Floats    map[string]float64       `msgpack:"floats,omitempty"`
	Bytes     map[string][]byte        `msgpack:"bytes,omitempty"`
	Errors    map[string]*string       `msgpack:"errors,omitempty"`
	Structs   map[string][]byte        `msgpack:"structs,omitempty"`
}

func interContext(ctx platforms.Context) (NormContext, error) {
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
				return NormContext{}, &platforms.PlatformError{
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

func uninterContext(nctx NormContext) platforms.Context {
	ctx := platforms.Context{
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
	for name, data := range nctx.Structs {
		ctx.VarsSer[name] = data
	}

	return ctx
}
