package platform_internal

import "github.com/RainingComputers/dupher/pkg/platforms"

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
