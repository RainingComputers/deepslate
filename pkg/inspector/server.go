package inspector

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func SpawnInspector(platform platforms.Platform, addr string) context.CancelFunc {
	tmpl := loadTemplates()
	platformName, version := platform.InspectorVersion()

	mux := http.NewServeMux()

	mux.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		handleStatic(w, r)
	})
	mux.HandleFunc("/isolate/name/", func(w http.ResponseWriter, r *http.Request) {
		handleInspectPageByName(tmpl, platform, platformName, version, w, r)
	})
	mux.HandleFunc("/isolate/", func(w http.ResponseWriter, r *http.Request) {
		handleInspectPage(tmpl, platform, platformName, version, w, r)
	})
	mux.HandleFunc(
		"/fragments/isolate/variables/",
		func(w http.ResponseWriter, r *http.Request) {
			handleVariablesFragment(tmpl, platform, w, r)
		},
	)
	mux.HandleFunc(
		"/fragments/isolate/status/",
		func(w http.ResponseWriter, r *http.Request) {
			handleStatusFragment(tmpl, platform, w, r)
		},
	)
	mux.HandleFunc(
		"/fragments/isolate/traces/",
		func(w http.ResponseWriter, r *http.Request) {
			handleTracesFragment(tmpl, platform, w, r)
		},
	)
	mux.HandleFunc(
		"/fragments/isolate/source/",
		func(w http.ResponseWriter, r *http.Request) {
			handleSourceFragment(tmpl, platform, w, r)
		},
	)
	mux.HandleFunc("/fragments/stats", func(w http.ResponseWriter, r *http.Request) {
		handleStatsFragment(tmpl, platform, w, r)
	})
	mux.HandleFunc("/fragments/isolates", func(w http.ResponseWriter, r *http.Request) {
		handleIsolatesTableFragment(tmpl, platform, w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleIsolatesPage(tmpl, platform, platformName, version, w, r)
	})

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	shutdownCtx, shutdown := context.WithCancel(context.Background())

	go serve(server, shutdownCtx)

	return shutdown
}

func loadTemplates() *template.Template {
	return template.Must(
		template.New("").Funcs(template.FuncMap{
			"hash":        hash,
			"fmtLine":     fmtLine,
			"formatAwait": formatAwait,
			"isSpawn":     isSpawn,
		}).ParseFS(content, "templates/*.html"),
	)
}

func serve(server *http.Server, shutdownCtx context.Context) {
	log.Printf("inspector: starting http server on %s", server.Addr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("inspector: http server error: %v", err)
	}

	<-shutdownCtx.Done()

	log.Println("inspector: http server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("inspector: unable to shutdown http server: %v", err)
	}
}

func handleStatic(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/static/")

	data, err := content.ReadFile("vendor/" + path)
	if err != nil {
		data, err = content.ReadFile("templates/" + path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}

	if strings.HasSuffix(path, ".css") {
		w.Header().Set("Content-Type", "text/css")
	} else if strings.HasSuffix(path, ".js") {
		w.Header().Set("Content-Type", "application/javascript")
	} else if strings.HasSuffix(path, ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml")
	}

	w.Write(data)
}

func handleIsolatesPage(
	tmpl *template.Template,
	platform platforms.Platform,
	platformName string,
	version string,
	w http.ResponseWriter,
	r *http.Request,
) {
	beforeStr := r.URL.Query().Get("before")
	afterStr := r.URL.Query().Get("after")
	limitStr := r.URL.Query().Get("limit")

	var before uint = 0
	var after uint = 0
	var limit uint = 16

	if beforeStr != "" {
		parsed, err := strconv.ParseUint(beforeStr, 10, 64)
		if err != nil {
			writeHTMLError(
				tmpl,
				w,
				platformName,
				version,
				http.StatusBadRequest,
				"invalid before parameter",
			)
			return
		}

		before = uint(parsed)
	}

	if afterStr != "" {
		parsed, err := strconv.ParseUint(afterStr, 10, 64)
		if err != nil {
			writeHTMLError(
				tmpl,
				w,
				platformName,
				version,
				http.StatusBadRequest,
				"invalid after parameter",
			)
			return
		}

		after = uint(parsed)
	}

	if limitStr != "" {
		parsed, err := strconv.ParseUint(limitStr, 10, 64)
		if err != nil {
			writeHTMLError(
				tmpl,
				w,
				platformName,
				version,
				http.StatusBadRequest,
				"invalid limit parameter",
			)
			return
		}

		limit = uint(parsed)
	}

	summary, err := platform.InspectorSummary()
	if err != nil {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	list, err := platform.InspectorList(before, after, limit)
	if err != nil {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	data := isolatesPageData{
		navData: navData{
			Title:    "Isolates",
			Version:  version,
			Platform: platformName,
		},
		Summary:    summary,
		Isolates:   list.Isolates,
		Limit:      limit,
		HasPrev:    list.HasPrev,
		HasNext:    list.HasNext,
		PrevAfter:  list.PrevAfter,
		NextBefore: list.NextBefore,
		PrevBefore: list.PrevBefore,
	}

	writeHTML(tmpl, w, "isolates", data)
}

func handleInspectPage(
	tmpl *template.Template,
	platform platforms.Platform,
	platformName string,
	version string,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/isolate/")

	id, err := strconv.ParseUint(path, 10, 64)
	if err != nil {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusBadRequest,
			"invalid isolate id",
		)
		return
	}

	isolate, err := platform.InspectorGet(uint(id))
	if err != nil {
		status := http.StatusInternalServerError

		var notExistErr *platforms.PlatformIsolateDoesNotExistError
		if errors.As(err, &notExistErr) {
			status = http.StatusNotFound
		}

		writeHTMLError(tmpl, w, platformName, version, status, err.Error())
		return
	}

	traces, err := platform.InspectorTraces(uint(id))
	if err != nil {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	dark := dark(r)
	hasSource := isolate.Source != ""

	var sourceHTML template.HTML
	if hasSource {
		sourceHTML = syntaxHighlightCodeHTML(
			isolate.Source,
			isolate.Lang,
			isolate.Line,
			dark,
		)
	}

	data := inspectPageData{
		navData: navData{
			Title:    "Inspect #" + path,
			Version:  version,
			Platform: platformName,
		},
		Isolate:    isolate,
		Variables:  formatContext(isolate.Context),
		Traces:     formatTraces(traces, isolate.Lang, dark),
		SourceHTML: sourceHTML,
		HasSource:  hasSource,
	}

	writeHTML(tmpl, w, "inspect", data)
}

func handleInspectPageByName(
	tmpl *template.Template,
	platform platforms.Platform,
	platformName string,
	version string,
	w http.ResponseWriter,
	r *http.Request,
) {
	name := strings.TrimPrefix(r.URL.Path, "/isolate/name/")

	if name == "" {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusBadRequest,
			"invalid isolate name",
		)
		return
	}

	isolate, err := platform.InspectorGetByName(name)
	if err != nil {
		status := http.StatusInternalServerError

		var notExistErr *platforms.PlatformIsolateDoesNotExistError
		if errors.As(err, &notExistErr) {
			status = http.StatusNotFound
		}

		writeHTMLError(tmpl, w, platformName, version, status, err.Error())
		return
	}

	traces, err := platform.InspectorTraces(isolate.ID)
	if err != nil {
		writeHTMLError(
			tmpl,
			w,
			platformName,
			version,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	dark := dark(r)
	hasSource := isolate.Source != ""

	var sourceHTML template.HTML
	if hasSource {
		sourceHTML = syntaxHighlightCodeHTML(
			isolate.Source,
			isolate.Lang,
			isolate.Line,
			dark,
		)
	}

	data := inspectPageData{
		navData: navData{
			Title:    "Inspect #" + strconv.FormatUint(uint64(isolate.ID), 10),
			Version:  version,
			Platform: platformName,
		},
		Isolate:    isolate,
		Variables:  formatContext(isolate.Context),
		Traces:     formatTraces(traces, isolate.Lang, dark),
		SourceHTML: sourceHTML,
		HasSource:  hasSource,
	}

	writeHTML(tmpl, w, "inspect", data)
}

func handleVariablesFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/fragments/isolate/variables/")

	id, err := strconv.ParseUint(path, 10, 64)
	if err != nil {
		http.Error(w, "invalid isolate id", http.StatusBadRequest)
		return
	}

	isolate, err := platform.InspectorGet(uint(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	data := variablesFragmentData{
		Variables: formatContext(isolate.Context),
	}

	writeHTML(tmpl, w, "variables", data)
}

func handleStatusFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/fragments/isolate/status/")

	id, err := strconv.ParseUint(path, 10, 64)
	if err != nil {
		http.Error(w, "invalid isolate id", http.StatusBadRequest)
		return
	}

	isolate, err := platform.InspectorGet(uint(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	data := statusFragmentData{
		Isolate: isolate,
	}

	writeHTML(tmpl, w, "status", data)
}

func handleTracesFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/fragments/isolate/traces/")

	id, err := strconv.ParseUint(path, 10, 64)
	if err != nil {
		http.Error(w, "invalid isolate id", http.StatusBadRequest)
		return
	}

	isolate, err := platform.InspectorGet(uint(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	traces, err := platform.InspectorTraces(uint(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	data := tracesFragmentData{
		Traces:    formatTraces(traces, isolate.Lang, dark(r)),
		HasSource: isolate.Source != "",
	}

	writeHTML(tmpl, w, "traces", data)
}

func handleSourceFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/fragments/isolate/source/")

	id, err := strconv.ParseUint(path, 10, 64)
	if err != nil {
		http.Error(w, "invalid isolate id", http.StatusBadRequest)
		return
	}

	isolate, err := platform.InspectorGet(uint(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	hasSource := isolate.Source != ""
	var sourceHTML template.HTML
	if hasSource {
		sourceHTML = syntaxHighlightCodeHTML(
			isolate.Source,
			isolate.Lang,
			isolate.Line,
			dark(r),
		)
	}

	data := sourceFragmentData{
		SourceHTML: sourceHTML,
		HasSource:  hasSource,
	}

	writeHTML(tmpl, w, "source", data)
}

func handleStatsFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	_ *http.Request,
) {
	summary, err := platform.InspectorSummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := statsFragmentData{
		Summary: summary,
	}

	writeHTML(tmpl, w, "stats", data)
}

func handleIsolatesTableFragment(
	tmpl *template.Template,
	platform platforms.Platform,
	w http.ResponseWriter,
	r *http.Request,
) {
	beforeStr := r.URL.Query().Get("before")
	afterStr := r.URL.Query().Get("after")
	limitStr := r.URL.Query().Get("limit")

	var before uint = 0
	var after uint = 0
	var limit uint = 16

	if beforeStr != "" {
		parsed, err := strconv.ParseUint(beforeStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid before parameter", http.StatusBadRequest)
			return
		}

		before = uint(parsed)
	}

	if afterStr != "" {
		parsed, err := strconv.ParseUint(afterStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid after parameter", http.StatusBadRequest)
			return
		}

		after = uint(parsed)
	}

	if limitStr != "" {
		parsed, err := strconv.ParseUint(limitStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid limit parameter", http.StatusBadRequest)
			return
		}

		limit = uint(parsed)
	}

	list, err := platform.InspectorList(before, after, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := isolatesTableFragmentData{
		Isolates:   list.Isolates,
		Limit:      limit,
		HasPrev:    list.HasPrev,
		HasNext:    list.HasNext,
		PrevAfter:  list.PrevAfter,
		NextBefore: list.NextBefore,
		PrevBefore: list.PrevBefore,
	}

	writeHTML(tmpl, w, "isolates-table", data)
}

func writeHTML(tmpl *template.Template, w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html")
	tmpl.ExecuteTemplate(w, name, data)
}

func writeHTMLError(
	tmpl *template.Template,
	w http.ResponseWriter,
	platformName string,
	version string,
	status int,
	message string,
) {
	data := errorPageData{
		navData: navData{
			Title:    "Error",
			Version:  version,
			Platform: platformName,
		},
		Status:  status,
		Message: message,
	}

	w.WriteHeader(status)
	writeHTML(tmpl, w, "error", data)
}

func dark(r *http.Request) bool {
	cookie, err := r.Cookie("theme")
	if err != nil {
		return false
	}

	return cookie.Value == "dark"
}
