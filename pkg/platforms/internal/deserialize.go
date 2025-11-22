package platform_internal

import (
	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func DeserCtx(ctxSer []byte) (platforms.Context, error) {
	var nctx NormContext

	if len(ctxSer) > 0 {
		err := msgpack.Unmarshal(ctxSer, &nctx)
		if err != nil {
			return platforms.Context{}, &platforms.PlatformError{
				Message: "unable to deserialize context",
				Err:     err,
			}
		}
	}

	ctx := uninterContext(nctx)

	return ctx, nil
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
