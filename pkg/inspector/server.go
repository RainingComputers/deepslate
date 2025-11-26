package inspector

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func SpawnInspector(
	platform platforms.PlatformInspector,
	addr string,
	shutdownCtx context.Context,
) {
	tmpl := template.Must(template.ParseFS(content, "templates/*.html"))
	platformName, version := platform.InspectorVersion()

	mux := http.NewServeMux()

	mux.HandleFunc("/console/static/", func(w http.ResponseWriter, r *http.Request) {
		handleStatic(w, r)
	})

	mux.HandleFunc("/console/isolate/", func(w http.ResponseWriter, r *http.Request) {
		handleInspectPage(tmpl, platform, platformName, version, w, r)
	})

	mux.HandleFunc("/console/isolate", func(w http.ResponseWriter, r *http.Request) {
		handleIsolatesPage(tmpl, platform, platformName, version, w, r)
	})

	mux.HandleFunc("/console", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/console/isolate", http.StatusFound)
	})

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go serve(server, shutdownCtx)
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
	path := strings.TrimPrefix(r.URL.Path, "/console/static/")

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
	platform platforms.PlatformInspector,
	platformName string,
	version string,
	w http.ResponseWriter,
	r *http.Request,
) {
	lastStr := r.URL.Query().Get("last")
	limitStr := r.URL.Query().Get("limit")

	var last uint = 0
	var limit uint = 16

	if lastStr != "" {
		parsed, _ := strconv.ParseUint(lastStr, 10, 64)
		last = uint(parsed)
	}

	if limitStr != "" {
		parsed, _ := strconv.ParseUint(limitStr, 10, 64)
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

	isolates, err := platform.InspectorList(last, limit+1)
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

	hasNext := len(isolates) > int(limit)
	if hasNext {
		isolates = isolates[:limit]
	}

	var nextLast uint = 0
	if len(isolates) > 0 {
		nextLast = isolates[len(isolates)-1].ID
	}

	data := isolatesPageData{
		consoleData: consoleData{
			Title:    "Isolates",
			Version:  version,
			Platform: platformName,
		},
		Summary:  summary,
		Isolates: isolates,
		LastId:   nextLast,
		Limit:    limit,
		HasPrev:  last > 0,
		HasNext:  hasNext,
		PrevLast: 0,
		NextLast: nextLast,
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.ExecuteTemplate(w, "isolates", data)
}

func handleInspectPage(
	tmpl *template.Template,
	platform platforms.PlatformInspector,
	platformName string,
	version string,
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/console/isolate/")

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

	data := inspectPageData{
		consoleData: consoleData{
			Title:    "Inspect #" + path,
			Version:  version,
			Platform: platformName,
		},
		Isolate:   isolate,
		Variables: formatContext(isolate.Context),
		Traces:    formatTraces(traces),
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.ExecuteTemplate(w, "inspect", data)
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
		consoleData: consoleData{
			Title:    "Error",
			Version:  version,
			Platform: platformName,
		},
		Status:  status,
		Message: message,
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	tmpl.ExecuteTemplate(w, "error", data)
}
