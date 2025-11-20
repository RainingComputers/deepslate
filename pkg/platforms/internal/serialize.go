package platform_internal

import (
	"bytes"
	"encoding/gob"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

func SerCtx(ctx *platforms.Context) ([]byte, error) {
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

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(events)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to serialize events",
			Err:     err,
		}
	}

	return buf.Bytes(), nil
}

func SerErr(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

func init() {
	gob.Register(platforms.HttpRequestEvent{})
	gob.Register(platforms.HttpListenEvent{})
	gob.Register(platforms.TimerEvent{})
}
