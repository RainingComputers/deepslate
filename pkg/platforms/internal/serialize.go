package platform_internal

import (
	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func SerCtx(ctx platforms.Context) ([]byte, error) {
	nctx, err := interContext(ctx)
	if err != nil {
		return nil, err
	}

	data, err := msgpack.Marshal(nctx)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to serialize context",
			Err:     err,
		}
	}

	return data, nil
}

func SerEvents(events []platforms.Event) ([]byte, error) {
	if len(events) == 0 {
		return []byte{}, nil
	}

	unions := interEvents(events)

	data, err := msgpack.Marshal(unions)
	if err != nil {
		return nil, &platforms.PlatformError{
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

func GetStatus(await []platforms.Event, isolate_err error) (string, bool) {
	if len(await) > 0 {
		return "awaiting", false
	}

	if isolate_err != nil {
		return "error", true
	}

	return "done", true
}

func Keys(events []platforms.Event) []string {
	keys := make([]string, len(events))
	for i, event := range events {
		keys[i] = event.Key()
	}

	return keys
}
