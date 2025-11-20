package platform_internal

import (
	"bytes"
	"encoding/gob"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

func DeserCtx(ctxSer []byte) (platforms.NormContext, error) {
	vars := make(map[string]any)
	if len(ctxSer) > 0 {
		buf := bytes.NewReader(ctxSer)
		dec := gob.NewDecoder(buf)
		err := dec.Decode(&vars)
		if err != nil {
			return platforms.NormContext{}, &platforms.PlatformError{
				Message: "unable to deserialize context",
				Err:     err,
			}
		}
	}

	return platforms.NormContext{Vars: vars}, nil
}

func DeserEvents(eventsSer []byte) ([]platforms.Event, error) {
	var events []platforms.Event
	if len(eventsSer) > 0 {
		var unions []EventUnion

		err := msgpack.Unmarshal(eventsSer, &unions)
		if err != nil {
			return nil, &platforms.PlatformError{
				Message: "unable to deserialize events",
				Err:     err,
			}
		}

		events = uninterEvents(unions)
	}

	if events == nil {
		events = []platforms.Event{}
	}

	return events, nil
}
