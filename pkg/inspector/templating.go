package inspector

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

type consoleData struct {
	Title    string
	Version  string
	Platform string
}

type isolatesPageData struct {
	consoleData
	Summary  platforms.WorkersSummary
	Isolates []platforms.IsolateState
	LastId   uint
	Limit    uint
	HasPrev  bool
	HasNext  bool
	PrevLast uint
	NextLast uint
}

type traceView struct {
	ArrivalUTC string
	Key        string
	PC         int
	BeforeVars map[string]string
	AfterVars  map[string]string
	UpdatedUTC string
}

type inspectPageData struct {
	consoleData
	Isolate   platforms.IsolateState
	Variables map[string]string
	Traces    []traceView
}

type errorPageData struct {
	consoleData
	Status  int
	Message string
}

func formatContext(ctxBytes []byte) map[string]string {
	if len(ctxBytes) == 0 {
		return nil
	}

	ctx, err := platforms.DeserializeContext(ctxBytes)
	if err != nil {
		return nil
	}

	result := make(map[string]string)

	for k, v := range ctx.Vars {
		if strings.HasPrefix(k, "_") {
			continue
		}

		switch val := v.(type) {
		case int:
			result[k] = strconv.Itoa(val)
		case bool:
			result[k] = strconv.FormatBool(val)
		case string:
			result[k] = val
		case float64:
			result[k] = strconv.FormatFloat(val, 'f', -1, 64)
		case []byte:
			result[k] = base64.StdEncoding.EncodeToString(val)
		case *string:
			if val != nil {
				result[k] = "error: " + *val
			} else {
				result[k] = "nil"
			}
		case time.Duration:
			result[k] = val.String()
		}
	}

	for k, v := range ctx.VarsSer {
		if strings.HasPrefix(k, "_") {
			continue
		}

		var decoded any
		if err := msgpack.Unmarshal(v, &decoded); err == nil {
			if jsonBytes, err := json.Marshal(decoded); err == nil {
				result[k] = string(jsonBytes)
			}
		}
	}

	return result
}

func formatTraces(traces []platforms.Trace) []traceView {
	result := make([]traceView, len(traces))
	for i, t := range traces {
		result[i] = traceView{
			ArrivalUTC: time.UnixMilli(t.Arrival).UTC().Format(time.RFC3339),
			Key:        t.Key,
			PC:         t.PC,
			UpdatedUTC: time.UnixMilli(t.Updated).UTC().Format(time.RFC3339),
			BeforeVars: formatContext(t.BeforeCtx),
			AfterVars:  formatContext(t.AfterCtx),
		}
	}
	return result
}
