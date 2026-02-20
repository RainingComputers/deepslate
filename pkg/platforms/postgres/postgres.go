package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

type Postgres struct {
	id       uint
	pool     *pgxpool.Pool
	addr     string
	interval uint
	timerRes uint
	limit    uint
	traceCh  chan platforms.Trace
}

func NewPostgres(
	id uint,
	dburl string,
	addr string,
	interval uint,
	timerRes uint,
	limit uint,
) (platforms.Platform, error) {
	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to connect to database",
			Err:     err,
		}
	}

	err = runMigrations(dburl)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to run migrations",
			Err:     err,
		}
	}

	return &Postgres{
		id:       id,
		pool:     pool,
		addr:     addr,
		interval: interval,
		timerRes: timerRes,
		limit:    limit,
		traceCh:  make(chan platforms.Trace, 1024),
	}, nil
}

func (p Postgres) Allocate() (uint, platforms.Context, error) {
	id, err := fetchOneUint(p.pool, `SELECT nextval('isolate_id_seq')`)
	if err != nil {
		return 0, platforms.Context{}, &platforms.PlatformError{
			Message: "unable to allocate isolate ID",
			Err:     err,
		}
	}

	ctx := platforms.Context{Vars: make(map[string]any)}

	return id, ctx, nil
}

type isolateStateExistsRow struct {
	platforms.IsolateState
	Exists bool `db:"exists"`
}

func (p Postgres) Spawn(
	pc int,
	line int,
	tick int,
	events []platforms.Event,
	isolateErr error,
	name string,
	program string,
	source string,
	lang string,
	allocid uint,
	ctx platforms.Context,
) (uint, bool, error) {
	eventsSer, err := platforms.SerEventsJSON(events)
	if err != nil {
		return 0, false, err
	}

	ctxSer, err := platforms.SerCtxJSON(ctx)
	if err != nil {
		return 0, false, err
	}

	errSer := platforms.SerErr(isolateErr)

	status, _ := platforms.GetStatus(events, isolateErr)

	now := time.Now().UTC().UnixMilli()

	row, err := updateAndFetchOne(p.pool, `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, program, source, lang, pc, line, tick, events, status,
				error, context, created_at, updated_at)
			SELECT
				$1, $2, $3, $4, $5, $6, $7, $8, $9::JSONB,
				$10::isolate_status,
				$11::TEXT,
				$12::JSONB, $13, $13
			ON CONFLICT (name) DO NOTHING
			RETURNING id, name, program, source, lang, line, tick, events, status,
				error, context, created_at, false AS exists
		)
		SELECT id, name, program, source, lang, line, tick, events, status, error,
			context, created_at, exists
		FROM insert_attempt
		UNION ALL
		SELECT id, name, program, source, lang, line, tick, events, status, error,
			context, created_at, true AS exists
		FROM isolates
		WHERE name = $2
	`, pgx.RowToStructByName[isolateStateExistsRow],
		allocid, name, program, source, lang, pc, line, tick,
		eventsSer, status, errSer, ctxSer, now)
	if err != nil {
		return 0, false, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to spawn isolate %d", allocid),
			Err:     err,
		}
	}

	return row.ID, row.Exists, nil
}

type updateResultRow struct {
	platforms.IsolateState
	BeforeSource string `db:"before_source"`
	BeforeCtx    []byte `db:"before_ctx"`
}

func (p Postgres) Update(
	notification platforms.PlatformNotification,
	pc int,
	line int,
	nextTick int,
	events []platforms.Event,
	isolateErr error,
	source string,
	ctx platforms.Context,
) error {
	id := notification.ID
	currTick := notification.Tick

	if nextTick <= currTick {
		return &platforms.PlatformError{
			Message: fmt.Sprintf("tick went backwards for isolate %d", id),
		}
	}

	eventsSer, err := platforms.SerEventsJSON(events)
	if err != nil {
		return err
	}

	ctxSer, err := platforms.SerCtxJSON(ctx)
	if err != nil {
		return err
	}

	errSer := platforms.SerErr(isolateErr)

	status, terminated := platforms.GetStatus(events, isolateErr)

	now := time.Now().UTC().UnixMilli()

	result, err := updateAndFetchOne(p.pool, `
		UPDATE isolates
		SET
			pc = $4,
			line = $5,
			tick = $3,
			events = $6::JSONB,
			status = $7::isolate_status,
			error = $8::TEXT,
			context = $9::JSONB,
			source = $11,
			lock = -1,
			updated_at = $10
		WHERE id = $1
			AND tick = $2
			AND status = 'awaiting'
		RETURNING id, name, program, source, lang, line, tick, events, status,
			error, context, created_at, OLD.source as before_source,
			OLD.context as before_ctx
	`, pgx.RowToStructByName[updateResultRow],
		id, currTick, nextTick, pc, line, eventsSer,
		status, errSer, ctxSer, now, source)
	if err != nil {
		return &platforms.PlatformError{
			Message: fmt.Sprintf("unable to update isolate %d", id),
			Err:     err,
		}
	}

	emitTrace(
		p.traceCh,
		id,
		terminated,
		now,
		pc,
		line,
		notification,
		result.BeforeSource,
		source,
		result.BeforeCtx,
		ctxSer,
	)

	return nil
}

func (p Postgres) GetVar(name string, var_ string) (any, error) {
	ctxSer, err := fetchOneByteSlice(p.pool, `
		SELECT context
		FROM isolates
		WHERE name = $1
	`, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &platforms.PlatformIsolateDoesNotExistError{
				Name: name,
				Err:  err,
			}
		}

		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to read isolate %s", name),
			Err:     err,
		}
	}

	ctx, err := platforms.DeserCtxJSON(ctxSer)
	if err != nil {
		return nil, err
	}

	value, err := platforms.GetVarNoPanic(ctx, var_)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (p Postgres) GetTrace(name string) ([]platforms.Trace, error) {
	id, err := fetchOneUint(p.pool, `
		SELECT id
		FROM isolates
		WHERE name = $1
	`, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &platforms.PlatformIsolateDoesNotExistError{
				Name: name,
				Err:  err,
			}
		}

		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to check if isolate %s exists", name),
			Err:     err,
		}
	}

	traces, err := fetchMany(p.pool, `
		SELECT id, isolate, key, before_pc, after_pc, line_before, line_after,
			before_source, after_source, before_ctx, after_ctx, arrival, updated,
			terminated
		FROM traces
		WHERE isolate = $1
		ORDER BY updated
	`, pgx.RowToStructByName[platforms.Trace], id)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to fetch trace for isolate %s", name),
			Err:     err,
		}
	}

	return traces, nil
}

func (p Postgres) InspectorVersion() (string, string) {
	return "postgres", "v0.0.1"
}

func (p Postgres) InspectorSummary() (platforms.WorkersSummary, error) {
	row, err := fetchOne(p.pool, `
		SELECT
			COUNT(*)::INT AS total,
			COUNT(*) FILTER (WHERE status = 'awaiting')::INT AS awaiting,
			COUNT(*) FILTER (WHERE status = 'done')::INT AS success,
			COUNT(*) FILTER (WHERE status = 'error')::INT AS error,
			GREATEST(0,
				(SELECT reltuples::INT FROM pg_class WHERE relname = 'traces')
			) AS events
		FROM isolates
	`, pgx.RowToStructByName[platforms.WorkersSummary])
	if err != nil {
		return platforms.WorkersSummary{}, &platforms.PlatformError{
			Message: "unable to get workers summary",
			Err:     err,
		}
	}

	return row, nil
}

func (p Postgres) InspectorGet(id uint) (platforms.IsolateState, error) {
	row, err := fetchOne(p.pool, `
		SELECT id, name, program, source, lang, line, tick, events, status, error,
			context, created_at
		FROM isolates
		WHERE id = $1
	`, pgx.RowToStructByName[platforms.IsolateState], id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return platforms.IsolateState{}, &platforms.PlatformIsolateDoesNotExistError{
				Name: fmt.Sprintf("%d", id),
			}
		}

		return platforms.IsolateState{}, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to get isolate %d", id),
			Err:     err,
		}
	}

	return row, nil
}

func (p Postgres) InspectorTraces(id uint) ([]platforms.Trace, error) {
	traces, err := fetchMany(p.pool, `
		SELECT id, isolate, key, before_pc, after_pc, line_before, line_after,
			before_source, after_source, before_ctx, after_ctx, arrival, updated,
			terminated
		FROM traces
		WHERE isolate = $1
		ORDER BY updated DESC
	`, pgx.RowToStructByName[platforms.Trace], id)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to fetch traces for isolate %d", id),
			Err:     err,
		}
	}

	return traces, nil
}

type isolateListRow struct {
	platforms.IsolateState
	HasPrev    bool `db:"has_prev"`
	HasNext    bool `db:"has_next"`
	PrevBefore uint `db:"prev_before"`
}

func (p Postgres) InspectorList(
	before uint,
	after uint,
	limit uint,
) (platforms.IsolateListResult, error) {
	rows, err := fetchMany(p.pool, `
		WITH page AS (
			SELECT id, name, program, source, lang, line, tick, events, status, error,
				context, created_at
			FROM isolates
			WHERE ($1 = 0 OR id < $1) AND ($2 = 0 OR id > $2)
			ORDER BY id DESC
			LIMIT $3
		),
		prev_page AS (
			SELECT id FROM isolates
			WHERE id > (SELECT MAX(id) FROM page)
			ORDER BY id ASC
			LIMIT $3
		)
		SELECT
			page.*,
			EXISTS(SELECT 1 FROM isolates WHERE id > page.id) AS has_prev,
			EXISTS(SELECT 1 FROM isolates WHERE id < page.id) AS has_next,
			COALESCE((SELECT MAX(id)+1 FROM prev_page), 0) AS prev_before
		FROM page
		ORDER BY page.id DESC
	`, pgx.RowToStructByName[isolateListRow], before, after, limit)

	if err != nil {
		return platforms.IsolateListResult{}, &platforms.PlatformError{
			Message: "unable to list isolates",
			Err:     err,
		}
	}

	if len(rows) == 0 {
		return platforms.IsolateListResult{}, nil
	}

	isolates := make([]platforms.IsolateState, len(rows))
	for i, r := range rows {
		isolates[i] = r.IsolateState
	}

	return platforms.IsolateListResult{
		Isolates:   isolates,
		HasPrev:    rows[0].HasPrev,
		HasNext:    rows[len(rows)-1].HasNext,
		PrevAfter:  rows[0].ID,
		NextBefore: rows[len(rows)-1].ID,
		PrevBefore: rows[0].PrevBefore,
	}, nil
}

func (p *Postgres) Listen(
	parallelism uint,
	shutdownCtx context.Context,
) (chan platforms.PlatformNotification, error) {
	clean(p.pool, p.id)

	platformCh := make(chan platforms.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.serveRequest(platformCh, w, r)
	})

	for range parallelism {
		go timers(p, platformCh, shutdownCtx)
		go checkpoints(p, platformCh, shutdownCtx)
		go requests(p, platformCh, shutdownCtx)
		go tracer(p, shutdownCtx)
	}

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}
	go server(httpServer, shutdownCtx)

	return platformCh, nil
}

type listenRow struct {
	ID      uint   `db:"id"`
	Idx     int    `db:"idx"`
	PC      int    `db:"pc"`
	Line    int    `db:"line"`
	Tick    int    `db:"tick"`
	Program string `db:"program"`
	CtxSer  []byte `db:"context"`
}

func server(
	httpServer *http.Server,
	shutdownCtx context.Context,
) {
	go func() {
		log.Printf("platform: starting http server on %s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("platform: http server error: %v", err)
		}
	}()

	<-shutdownCtx.Done()

	log.Println("platform: http server shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("platform: unable to shutdown http server: %v", err)
	}
}

func (p Postgres) serveRequest(
	platformCh chan platforms.PlatformNotification,
	w http.ResponseWriter,
	r *http.Request,
) {
	response, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("platform: unable to read incoming request: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	url := r.URL.Path
	if r.URL.RawQuery != "" {
		url = url + "?" + r.URL.RawQuery
	}

	rows, err := fetchMany(p.pool, `
		SELECT
		DISTINCT ON (isolates.id)
			isolates.id,
			(event.idx-1)::INT AS idx,
			isolates.pc,
			isolates.line,
			isolates.tick,
			isolates.program,
			isolates.context
		FROM
			isolates,
			jsonb_array_elements(isolates.events)
		WITH ORDINALITY AS event(elem, idx)
		WHERE
			isolates.status = 'awaiting'
			AND isolates.events @> '[{"type":"HttpListenEvent"}]'
			AND event.elem->>'type' = 'HttpListenEvent'
			AND event.elem->>'url' = $1
		ORDER BY
			isolates.id, event.idx
	`, pgx.RowToStructByName[listenRow], url)
	if err != nil {
		log.Printf("platform: unable to fetch isolates awaiting on %s: %v", url, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	for _, row := range rows {
		go handleListen(row, url, response, platformCh)
	}

	w.WriteHeader(http.StatusOK)
}

func handleListen(
	row listenRow,
	url string,
	response []byte,
	platformCh chan platforms.PlatformNotification,
) {
	ctx, err := platforms.DeserCtxJSON(row.CtxSer)
	if err != nil {
		log.Printf(
			"platform: unable to deserialize context for isolate %d: %v",
			row.ID,
			err,
		)
		return
	}

	match := notifyMatch{
		target:  row.ID,
		index:   uint(row.Idx),
		pc:      row.PC,
		line:    row.Line,
		tick:    row.Tick,
		program: row.Program,
		ctx:     ctx,
	}

	notify([]notifyMatch{match}, platformCh, func(m notifyMatch) platforms.EventNotify {
		return platforms.HttpListenEventNotify{
			Targ:     m.target,
			Idx:      m.index,
			Url:      url,
			Response: response,
			Err:      "",
		}
	})
}

type timerRow struct {
	ID      uint   `db:"id"`
	Idx     int    `db:"idx"`
	TimerID string `db:"timer_id"`
	PC      int    `db:"pc"`
	Line    int    `db:"line"`
	Tick    int    `db:"tick"`
	Program string `db:"program"`
	CtxSer  []byte `db:"context"`
}

func timers(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	main := func() {
		currentTime := time.Now().UTC().UnixMilli()

		rows, err := fetchMany(p.pool, `
			WITH candidates AS (
				SELECT
				DISTINCT ON (isolates.id)
					isolates.id,
					(event.idx-1)::INT AS idx,
					event.elem->>'id' AS timer_id,
					isolates.pc,
					isolates.line,
					isolates.tick,
					isolates.program,
					isolates.context
				FROM
					isolates,
					jsonb_array_elements(isolates.events)
				WITH ORDINALITY AS event(elem, idx)
				WHERE
					isolates.status = 'awaiting'
					AND isolates.lock = -1
					AND isolates.events @> '[{"type":"TimerEvent"}]'
					AND event.elem->>'type' = 'TimerEvent'
					AND (event.elem->>'expire')::BIGINT <= $1
				ORDER BY
					isolates.id, event.idx
				LIMIT $3
			),
			locked AS (
				UPDATE isolates
				SET lock = $2
				WHERE id IN (SELECT id FROM candidates)
				RETURNING id
			)
			SELECT * FROM candidates
			WHERE id IN (SELECT id FROM locked)
		`, pgx.RowToStructByName[timerRow], currentTime, p.id, p.limit)
		if err != nil {
			log.Printf("platform: unable to poll timers: %v", err)
			return
		}

		for _, row := range rows {
			go handleTimer(row, platformCh)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: timers shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.timerRes) * time.Millisecond)
	}
}

func handleTimer(
	row timerRow,
	platformCh chan platforms.PlatformNotification,
) {
	ctx, err := platforms.DeserCtxJSON(row.CtxSer)
	if err != nil {
		log.Printf(
			"platform: unable to deserialize context for isolate %d: %v",
			row.ID,
			err,
		)
		return
	}

	match := notifyMatch{
		target:  row.ID,
		index:   uint(row.Idx),
		pc:      row.PC,
		line:    row.Line,
		tick:    row.Tick,
		program: row.Program,
		ctx:     ctx,
	}

	notify([]notifyMatch{match}, platformCh, func(m notifyMatch) platforms.EventNotify {
		return platforms.TimerEventNotify{Targ: m.target, Idx: m.index, Id: row.TimerID}
	})
}

type checkpointRow struct {
	ID           uint   `db:"id"`
	Idx          int    `db:"idx"`
	CheckpointID string `db:"checkpoint_id"`
	PC           int    `db:"pc"`
	Line         int    `db:"line"`
	Tick         int    `db:"tick"`
	Program      string `db:"program"`
	CtxSer       []byte `db:"context"`
}

func checkpoints(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	main := func() {
		rows, err := fetchMany(p.pool, `
			WITH candidates AS (
				SELECT
				DISTINCT ON (isolates.id)
					isolates.id,
					(event.idx-1)::INT AS idx,
					event.elem->>'id' AS checkpoint_id,
					isolates.pc,
					isolates.line,
					isolates.tick,
					isolates.program,
					isolates.context
				FROM
					isolates,
					jsonb_array_elements(isolates.events)
				WITH ORDINALITY AS event(elem, idx)
				WHERE
					isolates.status = 'awaiting'
					AND isolates.lock = -1
					AND isolates.events @> '[{"type":"CheckpointEvent"}]'
					AND event.elem->>'type' = 'CheckpointEvent'
				ORDER BY
					isolates.id, event.idx
				LIMIT $2
			),
			locked AS (
				UPDATE isolates
				SET lock = $1
				WHERE id IN (SELECT id FROM candidates)
				RETURNING id
			)
			SELECT * FROM candidates
			WHERE id IN (SELECT id FROM locked)
		`, pgx.RowToStructByName[checkpointRow], p.id, p.limit)
		if err != nil {
			log.Printf("platform: unable to poll checkpoints: %v", err)
			return
		}

		for _, row := range rows {
			go handleCheckpoint(row, platformCh)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: checkpoints shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.interval) * time.Millisecond)
	}
}

func handleCheckpoint(
	row checkpointRow,
	platformCh chan platforms.PlatformNotification,
) {
	ctx, err := platforms.DeserCtxJSON(row.CtxSer)
	if err != nil {
		log.Printf(
			"platform: unable to deserialize context for isolate %d: %v",
			row.ID,
			err,
		)
		return
	}

	match := notifyMatch{
		target:  row.ID,
		index:   uint(row.Idx),
		pc:      row.PC,
		line:    row.Line,
		tick:    row.Tick,
		program: row.Program,
		ctx:     ctx,
	}

	notify([]notifyMatch{match}, platformCh, func(m notifyMatch) platforms.EventNotify {
		return platforms.CheckpointEventNotify{
			Targ: m.target,
			Idx:  m.index,
			Id:   row.CheckpointID,
		}
	})
}

type requestRow struct {
	ID      uint              `db:"id"`
	Idx     int               `db:"idx"`
	Method  string            `db:"method"`
	Url     string            `db:"url"`
	Headers map[string]string `db:"headers"`
	Data    []byte            `db:"data"`
	PC      int               `db:"pc"`
	Line    int               `db:"line"`
	Tick    int               `db:"tick"`
	Program string            `db:"program"`
	CtxSer  []byte            `db:"context"`
}

func requests(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	main := func() {
		rows, err := fetchMany(p.pool, `
			WITH candidates AS (
				SELECT
				DISTINCT ON (isolates.id)
					isolates.id,
					(event.idx-1)::INT AS idx,
					event.elem->>'method' AS method,
					event.elem->>'url' AS url,
					event.elem->'headers' AS headers,
					event.elem->'data' AS data,
					isolates.pc,
					isolates.line,
					isolates.tick,
					isolates.program,
					isolates.context
				FROM
					isolates,
					jsonb_array_elements(isolates.events)
				WITH ORDINALITY AS event(elem, idx)
				WHERE
					isolates.status = 'awaiting'
					AND isolates.lock = -1
					AND isolates.events @> '[{"type":"HttpRequestEvent"}]'
					AND event.elem->>'type' = 'HttpRequestEvent'
				ORDER BY
					isolates.id, event.idx
				LIMIT $2
			),
			locked AS (
				UPDATE isolates
				SET lock = $1
				WHERE id IN (SELECT id FROM candidates)
				RETURNING id
			)
			SELECT * FROM candidates
			WHERE id IN (SELECT id FROM locked)
		`, pgx.RowToStructByName[requestRow], p.id, p.limit)
		if err != nil {
			log.Printf("platform: unable to poll requests: %v", err)
			return
		}

		for _, row := range rows {
			go handleRequest(row, platformCh)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: requests shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.interval) * time.Millisecond)
	}
}

func handleRequest(
	row requestRow,
	platformCh chan platforms.PlatformNotification,
) {
	ctx, err := platforms.DeserCtxJSON(row.CtxSer)
	if err != nil {
		log.Printf(
			"platform: unable to deserialize context for isolate %d: %v",
			row.ID,
			err,
		)
		return
	}

	response, errStr := makeRequest(row.Url, row.Method, row.Headers, row.Data)

	match := notifyMatch{
		target:  row.ID,
		index:   uint(row.Idx),
		pc:      row.PC,
		line:    row.Line,
		tick:    row.Tick,
		program: row.Program,
		ctx:     ctx,
	}

	notify([]notifyMatch{match}, platformCh, func(m notifyMatch) platforms.EventNotify {
		return platforms.HttpListenEventNotify{
			Targ:     m.target,
			Idx:      m.index,
			Url:      row.Url,
			Response: response,
			Err:      errStr,
		}
	})
}

func makeRequest(
	url string,
	method string,
	headers map[string]string,
	data []byte,
) ([]byte, string) {
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return nil, err.Error()
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return nil, err.Error()
	}

	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err.Error()
	}

	return response, ""
}

type notifyMatch struct {
	target  uint
	index   uint
	pc      int
	line    int
	tick    int
	program string
	ctx     platforms.Context
}

func notify(
	matches []notifyMatch,
	platformCh chan platforms.PlatformNotification,
	createNotify func(notifyMatch) platforms.EventNotify,
) {
	var wg sync.WaitGroup
	wg.Add(len(matches))

	for _, match := range matches {
		cacheEvent := createNotify(match)

		ack := func(err error) {
			defer wg.Done()
			if err != nil {
				log.Printf("worker: %v", err)
			}
		}

		platformCh <- platforms.PlatformNotification{
			Ack:     ack,
			Notify:  cacheEvent,
			ID:      match.target,
			PC:      match.pc,
			Line:    match.line,
			Tick:    match.tick,
			Program: match.program,
			Ctx:     match.ctx,
			Arrival: time.Now().UTC().UnixMilli(),
		}
	}

	wg.Wait()
}

func emitTrace(
	traceCh chan platforms.Trace,
	id uint,
	terminated bool,
	updated int64,
	afterPC int,
	afterLine int,
	notification platforms.PlatformNotification,
	beforeSource string,
	afterSource string,
	beforeCtx []byte,
	afterCtx []byte,
) {
	if traceCh == nil {
		log.Printf(
			"platform: trace channel not initialized so dropping trace for isolate %d",
			id,
		)
		return
	}

	select {
	case traceCh <- platforms.Trace{
		Isolate:      id,
		Key:          notification.Notify.Key(),
		BeforePC:     notification.PC,
		AfterPC:      afterPC,
		LineBefore:   notification.Line,
		LineAfter:    afterLine,
		BeforeSource: beforeSource,
		AfterSource:  afterSource,
		BeforeCtx:    beforeCtx,
		AfterCtx:     afterCtx,
		Arrival:      notification.Arrival,
		Updated:      updated,
		Terminated:   terminated,
	}:
	default:
		log.Printf("platform: trace channel full so dropping trace for isolate %d", id)
	}
}

func tracer(p *Postgres, shutdownCtx context.Context) {
	sendTrace := func(trace platforms.Trace) {
		count, err := update(
			p.pool,
			`
			INSERT INTO traces
			(isolate, key, before_pc, after_pc, line_before, line_after, before_source,
				after_source, before_ctx, after_ctx, arrival, updated, terminated)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			trace.Isolate,
			trace.Key,
			trace.BeforePC,
			trace.AfterPC,
			trace.LineBefore,
			trace.LineAfter,
			trace.BeforeSource,
			trace.AfterSource,
			trace.BeforeCtx,
			trace.AfterCtx,
			trace.Arrival,
			trace.Updated,
			trace.Terminated,
		)
		if err != nil {
			log.Printf(
				"platform: unable to write trace for isolate %d: %v",
				trace.Isolate,
				err,
			)
			return
		}

		if count == 0 {
			log.Printf(
				"platform: writing trace returned zero rows for isolate %d",
				trace.Isolate,
			)
			return
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: tracer shutting down")
			return

		case trace := <-p.traceCh:
			sendTrace(trace)
		}
	}
}

func clean(pool *pgxpool.Pool, id uint) {
	count, err := update(pool, `
		UPDATE isolates
		SET lock = -1
		WHERE lock = $1
	`, id)
	if err != nil {
		log.Printf("platform: unable to clean isolates locks: %v", err)
		return
	}

	if count > 0 {
		log.Printf("platform: warning found orphaned locks worker may have crashed")
	}
}
