package platform_internal

import (
	"bytes"
	"encoding/gob"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

func SerCtx(ctx platforms.NormContext) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(ctx.Vars)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to serialize context",
			Err:     err,
		}
	}

	return buf.Bytes(), nil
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
