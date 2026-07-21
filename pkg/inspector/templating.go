package inspector

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html/template"
	"strconv"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

//go:embed templates/* vendor/*
var content embed.FS

type navData struct {
	Title    string
	Version  string
	Platform string
}

type traceData struct {
	ID            uint
	ArrivalUTC    string
	Key           string
	BeforePC      int
	AfterPC       int
	BeforeLine    int
	AfterLine     int
	BeforeProgram string
	AfterProgram  string
	BeforeVars    map[string]string
	AfterVars     map[string]string
	BeforeSource  template.HTML
	AfterSource   template.HTML
	UpdatedUTC    string
}

type isolatesPageData struct {
	navData
	Summary    platforms.WorkersSummary
	Isolates   []platforms.IsolateState
	Limit      uint
	HasPrev    bool
	HasNext    bool
	PrevAfter  uint
	NextBefore uint
	PrevBefore uint
}

type frameData struct {
	PaneID     string
	TabID      string
	VarsID     string
	PaneClass  string
	VarsClass  string
	Program    string
	HasSource  bool
	SourceHTML template.HTML
	Variables  map[string]string
}

type inspectPageData struct {
	navData
	Isolate   platforms.IsolateState
	IsolateID uint
	Traces    []traceData
	Frames    []frameData
}

type errorPageData struct {
	navData
	Status  int
	Message string
}

type variablesFragmentData struct {
	Frames []frameData
}

type statusFragmentData struct {
	Isolate platforms.IsolateState
}

type tracesFragmentData struct {
	Traces []traceData
}

type sourceFragmentData struct {
	IsolateID uint
	Frames    []frameData
}

type statsFragmentData struct {
	Summary platforms.WorkersSummary
}

type isolatesTableFragmentData struct {
	Isolates   []platforms.IsolateState
	Limit      uint
	HasPrev    bool
	HasNext    bool
	PrevAfter  uint
	NextBefore uint
	PrevBefore uint
}

func hasSource(isolate platforms.IsolateState) []bool {
	flags := make([]bool, len(isolate.Source))

	for i, source := range isolate.Source {
		flags[i] = source != ""
	}

	return flags
}

func buildFrames(isolate platforms.IsolateState, dark bool) []frameData {
	frames := make([]frameData, len(isolate.Source))
	flags := hasSource(isolate)

	for i, source := range isolate.Source {
		paneClass := "source-tab-pane"
		varsClass := "frame-vars"

		if i == len(isolate.Source)-1 {
			paneClass += " source-tab-pane-default"
			varsClass += " frame-vars-default"
		}

		key := fmt.Sprintf("%d-%d", isolate.ID, i)

		frames[i] = frameData{
			PaneID:    "frame-" + key,
			TabID:     "source-tab-" + key,
			VarsID:    "vars-" + key,
			PaneClass: paneClass,
			VarsClass: varsClass,
			Program:   isolate.Program[i],
			HasSource: flags[i],
			SourceHTML: syntaxHighlightCodeHTML(
				source, isolate.Lang, isolate.Line[i], dark,
			),
			Variables: fmtContext(isolate.Context[i]),
		}
	}

	return frames
}

func isSpawn(key string) bool {
	return strings.HasPrefix(key, "spawn-")
}

func hash(v any) string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%v", v)
	return strconv.FormatUint(uint64(h.Sum32()), 36)
}

func fmtLine(line int) string {
	if line == 0 {
		return "END"
	}

	return strconv.Itoa(line)
}

func fmtStack(programs []string) string {
	return strings.Join(programs, " › ")
}

func fmtTick(ticks []int) string {
	parts := make([]string, len(ticks))
	for i, tick := range ticks {
		parts[i] = strconv.Itoa(tick)
	}

	return strings.Join(parts, ".")
}

func fmtContext(ctxBytes []byte) map[string]string {
	if len(ctxBytes) == 0 {
		return nil
	}

	ctx, err := platforms.DeserCtxJSON(ctxBytes)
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

func fmtAwait(events []byte) []string {
	if len(events) == 0 {
		return []string{}
	}

	parsed, err := platforms.DeserEventsJSON(events)
	if err != nil {
		return []string{}
	}

	result := make([]string, len(parsed))
	for i, e := range parsed {
		result[i] = e.Key()
	}

	return result
}

func fmtTraces(traces []platforms.Trace, lang string, dark bool) []traceData {
	result := make([]traceData, len(traces))

	for i, t := range traces {
		result[i] = traceData{
			ID:            t.ID,
			ArrivalUTC:    time.UnixMilli(t.Arrival).UTC().Format(time.RFC3339),
			Key:           t.Key,
			BeforePC:      t.BeforePC,
			AfterPC:       t.AfterPC,
			BeforeLine:    t.LineBefore,
			AfterLine:     t.LineAfter,
			BeforeProgram: t.BeforeProgram,
			AfterProgram:  t.AfterProgram,
			UpdatedUTC:    time.UnixMilli(t.Updated).UTC().Format(time.RFC3339),
			BeforeVars:    fmtContext(t.BeforeCtx),
			AfterVars:     fmtContext(t.AfterCtx),
		}

		if t.BeforeSource != "" {
			result[i].BeforeSource = syntaxHighlightCodeHTML(
				t.BeforeSource,
				lang,
				t.LineBefore,
				dark,
			)
		}

		if t.AfterSource != "" {
			result[i].AfterSource = syntaxHighlightCodeHTML(
				t.AfterSource,
				lang,
				t.LineAfter,
				dark,
			)
		}
	}

	return result
}
