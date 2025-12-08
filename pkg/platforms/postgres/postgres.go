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
	"github.com/vmihailenco/msgpack/v5"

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

type eventsInsertParams struct {
	timerIDs      []string
	timerExpires  []int64
	requestURLs   []string
	requestBodies [][]byte
}

func toEventParam(events []platforms.Event) (eventsInsertParams, error) {
	var result eventsInsertParams

	for _, event := range events {
		switch e := event.(type) {
		case platforms.TimerEvent:
			result.timerIDs = append(result.timerIDs, e.Id)
			result.timerExpires = append(result.timerExpires, int64(e.Expire))

		case platforms.HttpRequestEvent:
			requestSer, err := msgpack.Marshal(e)
			if err != nil {
				return eventsInsertParams{}, err
			}

			result.requestURLs = append(result.requestURLs, e.Url)
			result.requestBodies = append(result.requestBodies, requestSer)
		}
	}

	return result, nil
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
	await := platforms.Keys(events)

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

	eventsParams, err := toEventParam(events)
	if err != nil {
		return 0, false, err
	}

	now := time.Now().UTC().UnixMilli()

	row, err := updateAndFetchOne(p.pool, `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, program, source, lang, pc, line, tick, await, events, status,
				error, context, created_at, updated_at)
			SELECT
				$1, $2, $3, $4, $5, $6, $7, $8, $9::TEXT[], $10::JSONB,
				$11::isolate_status,
				$12::TEXT,
				$13::JSONB, $14, $14
			ON CONFLICT (name) DO NOTHING
			RETURNING id, name, program, source, lang, line, tick, await, status,
				error, context, created_at, false AS exists
		),
		insert_timers AS (
			INSERT INTO timers (id, expire, fired)
			SELECT unnest($15::TEXT[]), unnest($16::BIGINT[]), false
			WHERE EXISTS (SELECT 1 FROM insert_attempt)
		),
		insert_requests AS (
			INSERT INTO requests (url, request, received)
			SELECT unnest($17::TEXT[]), unnest($18::BYTEA[]), false
			WHERE EXISTS (SELECT 1 FROM insert_attempt)
		)
		SELECT id, name, program, source, lang, line, tick, await, status, error,
			context, created_at, exists
		FROM insert_attempt
		UNION ALL
		SELECT id, name, program, source, lang, line, tick, await, status, error,
			context, created_at, true AS exists
		FROM isolates
		WHERE name = $2
	`, pgx.RowToStructByName[isolateStateExistsRow],
		allocid, name, program, source, lang, pc, line, tick,
		await, eventsSer, status, errSer, ctxSer, now,
		eventsParams.timerIDs, eventsParams.timerExpires,
		eventsParams.requestURLs, eventsParams.requestBodies)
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

	await := platforms.Keys(events)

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

	eventParams, err := toEventParam(events)
	if err != nil {
		return err
	}

	now := time.Now().UTC().UnixMilli()

	result, err := updateAndFetchOne(p.pool, `
		WITH update_isolate AS (
			UPDATE isolates
			SET
				pc = $4,
				line = $5,
				tick = $3,
				await = $6::TEXT[],
				events = $7::JSONB,
				status = $8::isolate_status,
				error = $9::TEXT,
				context = $10::JSONB,
				source = $12,
				updated_at = $11
			WHERE id = $1
				AND tick = $2
				AND status = 'awaiting'
			RETURNING id, name, program, source, lang, line, tick, await, status,
				error, context, created_at, OLD.source as before_source,
				OLD.context as before_ctx
		),
		insert_timers AS (
			INSERT INTO timers (id, expire, fired)
			SELECT unnest($13::TEXT[]), unnest($14::BIGINT[]), false
			WHERE EXISTS (SELECT 1 FROM update_isolate)
		),
		insert_requests AS (
			INSERT INTO requests (url, request, received)
			SELECT unnest($15::TEXT[]), unnest($16::BYTEA[]), false
			WHERE EXISTS (SELECT 1 FROM update_isolate)
		)
		SELECT * FROM update_isolate
	`, pgx.RowToStructByName[updateResultRow],
		id, currTick, nextTick, pc, line, await, eventsSer,
		status, errSer, ctxSer, now, source,
		eventParams.timerIDs, eventParams.timerExpires,
		eventParams.requestURLs, eventParams.requestBodies)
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
			(SELECT COUNT(*)::INT FROM traces) AS events,
			(SELECT COUNT(*)::INT FROM timers WHERE fired = false) +
			(SELECT COUNT(*)::INT FROM requests WHERE received = false) AS lag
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
		SELECT id, name, program, source, lang, line, tick, await, status, error, context,
			created_at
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
			SELECT id, name, program, source, lang, line, tick, await, status, error,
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
			p.*,
			EXISTS(SELECT 1 FROM isolates WHERE id > p.id) AS has_prev,
			EXISTS(SELECT 1 FROM isolates WHERE id < p.id) AS has_next,
			COALESCE((SELECT MAX(id) + 1 FROM prev_page), 0) AS prev_before
		FROM page p
		ORDER BY p.id DESC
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
	timerHandler := func(id string) { p.serveTimer(platformCh, id) }
	responseHandler := func(url string, response []byte, responseErr string) {
		p.serveResponse(platformCh, url, response, responseErr)
	}

	for range parallelism {
		go timers(p, timerHandler, shutdownCtx)
		go requests(p, responseHandler, shutdownCtx)
		go tracer(p, shutdownCtx)
	}

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}
	go server(httpServer, shutdownCtx)

	return platformCh, nil
}

type targetMatchRow struct {
	Target    uint   `db:"id"`
	Index     int    `db:"idx"`
	EventsSer []byte `db:"events"`
	PC        int    `db:"pc"`
	Line      int    `db:"line"`
	Tick      int    `db:"tick"`
	Program   string `db:"program"`
	CtxSer    []byte `db:"context"`
}

type targetMatch struct {
	target  uint
	index   uint
	pc      int
	line    int
	tick    int
	program string
	ctx     platforms.Context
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

	key := r.URL.Path
	if r.URL.RawQuery != "" {
		key = key + "?" + r.URL.RawQuery
	}

	matches, err := p.target(key)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	notify(matches, platformCh, func(match targetMatch) platforms.EventNotify {
		return platforms.HttpListenEventNotify{
			Targ:     match.target,
			Idx:      match.index,
			Url:      key,
			Response: response,
			Err:      "",
		}
	})

	w.WriteHeader(http.StatusOK)
}

func (p Postgres) serveResponse(
	platformCh chan platforms.PlatformNotification,
	url string,
	response []byte,
	responseErr string,
) {
	key := url

	matches, err := p.target(key)
	if err != nil {
		log.Printf("platform: unable to get matches for response: %v", err)
		return
	}

	notify(matches, platformCh, func(match targetMatch) platforms.EventNotify {
		return platforms.HttpListenEventNotify{
			Targ:     match.target,
			Idx:      match.index,
			Url:      key,
			Response: response,
			Err:      responseErr,
		}
	})
}

func (p Postgres) serveTimer(
	platformCh chan platforms.PlatformNotification,
	id string,
) {
	key := id

	matches, err := p.target(key)
	if err != nil {
		log.Printf("platform: unable to get matches for expiring timer: %v", err)
		return
	}

	notify(matches, platformCh, func(match targetMatch) platforms.EventNotify {
		return platforms.TimerEventNotify{
			Targ: match.target,
			Idx:  match.index,
			Id:   id,
		}
	})
}

func (p Postgres) target(key string) ([]targetMatch, error) {
	rows, err := fetchMany(p.pool, `
		SELECT
			isolates.id,
			idx - 1 AS idx,
			isolates.events,
			isolates.pc,
			isolates.line,
			isolates.tick,
			isolates.program,
			isolates.context
		FROM isolates
		CROSS JOIN LATERAL generate_subscripts(isolates.await, 1) AS idx
		WHERE status = 'awaiting'
			AND $1 = ANY(await)
			AND isolates.await[idx] = $1
	`, pgx.RowToStructByName[targetMatchRow], key)
	if err != nil {
		log.Printf("platform: unable to fetch isolates awaiting on %s: %v", key, err)
		return nil, err
	}

	matches := []targetMatch{}

	ctxMemo := make(map[uint]platforms.Context)

	for _, row := range rows {
		ctx, err := withMemo(ctxMemo, row.Target, func() (platforms.Context, error) {
			return platforms.DeserCtxJSON(row.CtxSer)
		})
		if err != nil {
			log.Printf("platform: unable to deserialize context for isolate %d: %v",
				row.Target, err)
			continue
		}

		matches = append(
			matches,
			targetMatch{
				target:  row.Target,
				index:   uint(row.Index),
				pc:      row.PC,
				line:    row.Line,
				tick:    row.Tick,
				program: row.Program,
				ctx:     ctx,
			},
		)
	}

	return matches, nil
}

func notify(
	matches []targetMatch,
	platformCh chan platforms.PlatformNotification,
	createNotify func(targetMatch) platforms.EventNotify,
) {
	var wg sync.WaitGroup
	wg.Add(len(matches))

	for _, match := range matches {
		notifyEvent := createNotify(match)

		ack := func(err error) {
			defer wg.Done()
			if err != nil {
				log.Printf("worker: %v", err)
			}
		}

		platformCh <- platforms.PlatformNotification{
			Ack:     ack,
			Notify:  notifyEvent,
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

func timers(p *Postgres, handler func(id string), shutdownCtx context.Context) {
	main := func() {
		currentTime := time.Now().UTC().UnixMilli()

		ids, err := fetchMany(p.pool, `
		UPDATE timers
		SET lock = $3
		WHERE id IN (
			SELECT id
			FROM timers
			WHERE fired = false
				AND lock = -1
				AND expire <= $1
			FOR UPDATE SKIP LOCKED
			LIMIT $2
		)
		RETURNING id
	`, pgx.RowTo[string], currentTime, p.limit, p.id)
		if err != nil {
			log.Printf("platform: unable to expire timer: %v", err)
			return
		}

		for _, id := range ids {
			go handleTimer(p.pool, id, handler)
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

func handleTimer(pool *pgxpool.Pool, id string, handler func(id string)) {
	handler(id)

	_, err := pool.Exec(context.Background(), `
		UPDATE timers
		SET lock = -1, fired = true
		WHERE id = $1
	`, id)
	if err != nil {
		log.Printf("platform: unable to release timer lock: %v", err)
	}
}

type requestRow struct {
	ID          int64  `db:"id"`
	Url         string `db:"url"`
	RequestSer  []byte `db:"request"`
	ResponseSer []byte `db:"response"`
}

type pendingResp struct {
	Response []byte
	Err      string
}

func requests(
	p *Postgres,
	handler func(url string, response []byte, responseErr string),
	shutdownCtx context.Context,
) {
	main := func() {
		requests, err := fetchMany(p.pool, `
		UPDATE requests
		SET lock = $2
		WHERE id IN (
			SELECT id
			FROM requests
			WHERE received = false
				AND lock = -1
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		RETURNING id, url, request, response
	`, pgx.RowToStructByName[requestRow], p.limit, p.id)
		if err != nil {
			log.Printf("platform: unable to process request: %v", err)
			return
		}

		for _, req := range requests {
			go handleRequest(p.pool, req, handler)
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
	pool *pgxpool.Pool,
	row requestRow,
	handler func(url string, response []byte, responseErr string),
) {
	var response pendingResp

	if row.ResponseSer != nil {
		err := msgpack.Unmarshal(row.ResponseSer, &response)
		if err != nil {
			log.Printf(
				"platform: unable to deserialize response for request %d: %v",
				row.ID,
				err,
			)
			return
		}
	} else {
		var request platforms.HttpRequestEvent
		err := msgpack.Unmarshal(row.RequestSer, &request)
		if err != nil {
			log.Printf("platform: unable to deserialize request %d: %v", row.ID, err)
			return
		}

		response = makeRequest(request.Url, request.Method, request.Headers, request.Data)

		responseSer, err := msgpack.Marshal(response)
		if err != nil {
			log.Printf(
				"platform: unable to serialize response for request %d: %v",
				row.ID,
				err,
			)
			return
		}

		_, err = update(pool, `
			UPDATE requests
			SET response = $2
			WHERE id = $1
		`, row.ID, responseSer)
		if err != nil {
			log.Printf(
				"platform: unable to store response for request %d: %v",
				row.ID,
				err,
			)
		}
	}

	handler(row.Url, response.Response, response.Err)

	_, err := pool.Exec(context.Background(), `
		UPDATE requests
		SET lock = -1, received = true
		WHERE id = $1
	`, row.ID)
	if err != nil {
		log.Printf("platform: unable to release request lock: %v", err)
	}
}

func makeRequest(
	url string,
	method string,
	headers map[string]string,
	data []byte,
) pendingResp {
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return pendingResp{Err: err.Error()}
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return pendingResp{Err: err.Error()}
	}

	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return pendingResp{Err: err.Error()}
	}

	return pendingResp{Response: response}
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
	timersCount, err := update(pool, `
		UPDATE timers
		SET lock = -1
		WHERE lock = $1
	`, id)
	if err != nil {
		log.Printf("platform: unable to clean timers locks: %v", err)
		return
	}

	requestsCount, err := update(pool, `
		UPDATE requests
		SET lock = -1
		WHERE lock = $1
	`, id)
	if err != nil {
		log.Printf("platform: unable to clean requests locks: %v", err)
		return
	}

	if timersCount > 0 || requestsCount > 0 {
		log.Printf("platform: warning found orphaned locks worker may have crashed")
	}
}
