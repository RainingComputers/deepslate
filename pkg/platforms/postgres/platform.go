package postgres

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dupher "github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms/postgres/migrations"
)

type PostgresContext struct {
	Vars map[string]any
	pool *pgxpool.Pool
}

func (pc *PostgresContext) SetVar(name string, value any) {
	pc.Vars[name] = value
}

func (pc *PostgresContext) GetVar(name string) any {
	return pc.Vars[name]
}

func (pc *PostgresContext) CreateChannel(args ...any) string {
	panic("channels are not implemented")
}

func (pc *PostgresContext) GenKey() string {
	conn, err := pc.pool.Acquire(context.Background())
	if err != nil {
		panic(&dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		})
	}
	defer conn.Release()

	var id uint
	err = conn.QueryRow(context.Background(), `SELECT nextval('get_key_seq')`).Scan(&id)
	if err != nil {
		panic(&dupher.PlatformError{
			Message: "error generating key from sequence",
			Err:     err,
		})
	}

	return fmt.Sprintf("%d", id)
}

func (pc *PostgresContext) MillisNow() int64 {
	return time.Now().UnixMilli()
}

type Postgres struct {
	pool     *pgxpool.Pool
	addr     string
	interval uint
	limit    uint
	timerRes uint
	traceCh  chan dupher.Trace
}

func NewPostgres(
	dburl string,
	addr string,
	interval uint,
	limit uint,
	timerRes uint,
) (dupher.Platform, error) {
	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		return Postgres{}, &dupher.PlatformError{
			Message: "error connecting to database",
			Err:     err,
		}
	}

	err = migrations.RunMigrations(dburl)
	if err != nil {
		return Postgres{}, err
	}

	return Postgres{
		pool:     pool,
		addr:     addr,
		interval: interval,
		limit:    limit,
		timerRes: timerRes,
		traceCh:  make(chan dupher.Trace, 1000),
	}, nil
}

func (p Postgres) Allocate() (uint, dupher.Context, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, nil, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var id uint
	err = conn.QueryRow(context.Background(), `SELECT nextval('isolate_id_seq')`).
		Scan(&id)
	if err != nil {
		return 0, nil, &dupher.PlatformError{
			Message: "error generating new isolate ID",
			Err:     err,
		}
	}

	ctx := &PostgresContext{Vars: make(map[string]any), pool: p.pool}

	return id, ctx, nil
}

func (p Postgres) Create(
	pc int,
	tick int,
	events []dupher.Event,
	isolate_err error,
	name string,
	program string,
	allocid uint,
	ctx dupher.Context,
) (uint, bool, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	await := keys(events)

	eventsSer, err := serEvents(events)
	if err != nil {
		return 0, false, err
	}

	ctxSer, err := serCtx(ctx)
	if err != nil {
		return 0, false, err
	}

	errSer := serErr(isolate_err)

	status, _ := getStatus(events, isolate_err)

	var id uint
	var exists bool
	err = conn.QueryRow(context.Background(), `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, program, pc, tick, await, events, status,
				error, subscribed, lock, attempt, context)
			SELECT
				$1, $2, $3, $4, $5, $6::TEXT[], $7::BYTEA, $8::isolate_status, $9::TEXT,
				array_make_bool($6::TEXT[]),
				array_make_bool($6::TEXT[]),
				array_make_int($6::TEXT[]),
				$10::BYTEA
			ON CONFLICT (name) DO NOTHING
			RETURNING id, false AS exists
		)
		SELECT id, exists FROM insert_attempt
		UNION ALL
		SELECT id, true AS exists FROM isolates
		WHERE name = $2 AND NOT EXISTS (SELECT 1 FROM insert_attempt)
	`, allocid, name, program, pc, tick, await, eventsSer,
		status, errSer, ctxSer).Scan(&id, &exists)
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: fmt.Sprintf("error creating isolate %d", allocid),
			Err:     err,
		}
	}

	return id, exists, nil
}

func (p Postgres) Update(
	notification dupher.PlatformNotification,
	pc int,
	next_tick int,
	events []dupher.Event,
	isolate_err error,
	ctx dupher.Context,
) error {
	id := notification.ID
	curr_tick := notification.Tick

	if next_tick <= curr_tick {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("invalid tick progression for isolate %d", id),
		}
	}

	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	await := keys(events)

	eventsSer, err := serEvents(events)
	if err != nil {
		return err
	}

	ctxSer, err := serCtx(ctx)
	if err != nil {
		return err
	}

	errSer := serErr(isolate_err)

	status, terminated := getStatus(events, isolate_err)

	result, err := conn.Exec(context.Background(), `
		UPDATE isolates
		SET
			pc = $4,
			tick = $3,
			await = $5::TEXT[],
			events = $6::BYTEA,
			status = $7::isolate_status,
			error = $8::TEXT,
			subscribed = array_make_bool($5::TEXT[]),
			lock = array_make_bool($5::TEXT[]),
			attempt = array_make_int($5::TEXT[]),
			context = $9::BYTEA,
			updated_at = NOW()
		WHERE id = $1
			AND tick = $2
			AND status = 'awaiting'
			AND false = ANY(lock)
	`, id, curr_tick, next_tick, pc, await, eventsSer,
		status, errSer, ctxSer)
	if err != nil {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("error updating isolate %d", id),
			Err:     err,
		}
	}

	if result.RowsAffected() == 0 {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("optimistic lock failed for isolate %d", id),
		}
	}

	emitTrace(p.traceCh, id, pc, terminated, notification)

	return nil
}

func emitTrace(
	traceCh chan dupher.Trace,
	id uint,
	pc int,
	terminated bool,
	notification dupher.PlatformNotification,
) {
	key := ""

	if notification.Notify != nil {
		key = notification.Notify.Key()
	}

	select {
	case traceCh <- dupher.Trace{
		Isolate:    uint64(id),
		Key:        key,
		PC:         pc,
		Arrival:    notification.Arrival,
		Terminated: terminated,
	}:
	default:
		log.Printf("trace channel full, dropping trace for isolate %d", id)
	}
}

func (p Postgres) GetVar(name string, var_ string) (any, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var ctxSer []byte
	err = conn.QueryRow(context.Background(), `
		SELECT context
		FROM isolates
		WHERE name = $1
	`, name).Scan(&ctxSer)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("error reading isolate %s", name),
			Err:     err,
		}
	}

	ctx, err := deserCtx(ctxSer, p.pool)
	if err != nil {
		return nil, err
	}

	value := ctx.GetVar(var_)
	if value == nil {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("variable %s not found in isolate %s", var_, name),
		}
	}

	return value, nil
}

func (p Postgres) GetTrace(name string) ([]dupher.Trace, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	rows, err := conn.Query(context.Background(), `
		SELECT t.isolate, t.key, t.pc, t.arrival, t.updated, t.terminated
		FROM traces t
		JOIN isolates i ON t.isolate = i.id
		WHERE i.name = $1
		ORDER BY t.updated
	`, name)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("error reading traces for isolate %s", name),
			Err:     err,
		}
	}
	defer rows.Close()

	var traces []dupher.Trace
	for rows.Next() {
		var trace dupher.Trace
		err := rows.Scan(
			&trace.Isolate,
			&trace.Key,
			&trace.PC,
			&trace.Arrival,
			&trace.Updated,
			&trace.Terminated,
		)
		if err != nil {
			return nil, &dupher.PlatformError{
				Message: fmt.Sprintf("error scanning trace row for isolate %s", name),
				Err:     err,
			}
		}
		traces = append(traces, trace)
	}

	if err := rows.Err(); err != nil {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("error iterating traces for isolate %s", name),
			Err:     err,
		}
	}

	return traces, nil
}

func (p Postgres) Listen(
	parallelism uint,
	shutdownCtx context.Context,
) (chan dupher.PlatformNotification, error) {
	platformCh := make(chan dupher.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.receiveRequest(platformCh, w, r)
	})

	timerHandler := func(id string) { p.handleTimer(platformCh, id) }

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}

	timersStore := PostgresTimers{p.pool, p.limit, p.timerRes}

	for range parallelism {
		go poller(p, shutdownCtx, timersStore, platformCh)
	}

	go server(httpServer, platformCh, shutdownCtx)

	for range parallelism {
		go timers(timersStore, timerHandler, shutdownCtx)
	}

	for range parallelism {
		go tracer(p.pool, p.traceCh, shutdownCtx)
	}

	return platformCh, nil
}

type pollUpdate struct {
	id      uint
	idx     int
	event   dupher.Event
	pc      int
	tick    int
	program string
	ctx     dupher.Context
}

func poller(
	p Postgres,
	shutdownCtx context.Context,
	timers PostgresTimers,
	platformCh chan dupher.PlatformNotification,
) {
	main := func() {
		updates, err := poll(p)
		if err != nil {
			log.Printf("error polling isolates: %v", err)
			return
		}

		for _, update := range updates {
			subscribe(update, p.pool, timers, platformCh)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("poller goroutine shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.interval) * time.Millisecond)
	}
}

func poll(p Postgres) ([]pollUpdate, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(context.Background(), `
		WITH updated AS (
			UPDATE isolates
			SET
				lock = (
					SELECT array_agg(
						CASE
							WHEN lock[i] = FALSE THEN TRUE
							ELSE lock[i]
						END
					)
					FROM generate_subscripts(lock, 1) AS i
				),
				attempt = (
					SELECT array_agg(
						CASE
							WHEN lock[i] = FALSE THEN attempt[i] + 1
							ELSE attempt[i]
						END
					)
					FROM generate_subscripts(lock, 1) AS i
				)
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND false = ANY(lock)
					AND false = ANY(subscribed)
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			)
			RETURNING
			    NEW.id, NEW.events, NEW.subscribed, NEW.pc,
				NEW.tick, NEW.program, NEW.context,
				(
					SELECT array_agg(i)
					FROM generate_subscripts(OLD.lock, 1) AS i
					WHERE OLD.lock[i] = FALSE
				) AS acquired_indices
		)
		SELECT
			updated.id,
			idx - 1 AS idx,
			updated.events,
			updated.pc,
			updated.tick,
			updated.program,
			updated.context
		FROM updated
		CROSS JOIN LATERAL unnest(updated.acquired_indices) AS idx
		WHERE NOT updated.subscribed[idx]
	`, p.limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updates := []pollUpdate{}

	for rows.Next() {
		var isolateID uint
		var idx int
		var eventsSer []byte
		var pc, tick int
		var program string
		var ctxSer []byte

		if err := rows.Scan(&isolateID, &idx, &eventsSer, &pc, &tick,
			&program, &ctxSer); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		ctx, err := deserCtx(ctxSer, p.pool)
		if err != nil {
			log.Printf("error deserializing context for isolate %d: %v",
				isolateID, err)
			continue
		}

		events, err := deserEvents(eventsSer)
		if err != nil {
			log.Printf("error deserializing events for isolate %d: %v",
				isolateID, err)
			continue
		}

		updates = append(updates, pollUpdate{
			id:      isolateID,
			idx:     idx,
			event:   events[idx],
			pc:      pc,
			tick:    tick,
			program: program,
			ctx:     ctx,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return updates, nil
}

func subscribe(
	update pollUpdate,
	pool *pgxpool.Pool,
	timers PostgresTimers,
	platformCh chan dupher.PlatformNotification,
) {
	conn, err := pool.Acquire(context.Background())
	if err != nil {
		log.Printf("error acquiring connection for subscribe: %v", err)
		return
	}
	defer conn.Release()

	subscribed := true
	lock := false
	var eventNotify dupher.EventNotify

	if timerEvent, ok := update.event.(dupher.TimerEvent); ok {
		subscribed, eventNotify = createTimer(
			timerEvent,
			update.id,
			update.idx,
			timers,
		)
	}

	if httpRequestEvent, ok := update.event.(dupher.HttpRequestEvent); ok {
		subscribed, eventNotify = makeRequest(httpRequestEvent, update.id, update.idx)
	}

	result, err := conn.Exec(context.Background(), `
		UPDATE isolates
		SET subscribed[$2] = $3, lock[$2] = $4
		WHERE id = $1
			AND lock[$2] = TRUE
			AND subscribed[$2] = FALSE
	`, update.id, update.idx+1, subscribed, lock)
	if err != nil {
		log.Printf(
			"error activating event for isolate %d index %d: %v",
			update.id,
			update.idx,
			err,
		)
		return
	}

	if result.RowsAffected() == 0 {
		log.Printf(
			"failed to subscribe isolate %d index %d",
			update.id,
			update.idx,
		)
	}

	if eventNotify != nil {
		ack := func(err error) {
			if err != nil {
				log.Printf("worker error: %v", err)
			}
		}

		platformCh <- dupher.PlatformNotification{
			Ack:     ack,
			Notify:  eventNotify,
			ID:      update.id,
			PC:      update.pc,
			Tick:    update.tick,
			Program: update.program,
			Ctx:     update.ctx,
			Arrival: uint64(time.Now().UnixMilli()),
		}
	}
}

func createTimer(
	event dupher.TimerEvent,
	id uint,
	idx int,
	timers PostgresTimers,
) (bool, dupher.EventNotify) {
	err := timers.Create(event.Id, uint(event.Expire))
	if err != nil {
		log.Printf("error creating timer for isolate %d index %d: %v", id, idx, err)
		return false, nil
	}

	return true, nil
}

func makeRequest(
	event dupher.HttpRequestEvent,
	id uint,
	idx int,
) (bool, dupher.EventNotify) {
	req, err := http.NewRequest(event.Method, event.Url, bytes.NewReader(event.Data))
	if err != nil {
		log.Printf(
			"error creating http request for isolate %d index %d: %v",
			id,
			idx,
			err,
		)

		return false, nil
	}

	for key, value := range event.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)

	var response []byte
	var errMsg string

	if err != nil {
		errMsg = err.Error()
	} else {
		defer resp.Body.Close()
		response, err = io.ReadAll(resp.Body)
		if err != nil {
			errMsg = err.Error()
		}
	}

	return true, dupher.HttpListenEventNotify{
		Targ:     id,
		Idx:      uint(idx),
		Url:      event.Url,
		Response: response,
		Err:      errMsg,
	}
}

type targetMatch struct {
	target  uint
	index   uint
	pc      int
	tick    int
	program string
	ctx     dupher.Context
}

func server(
	httpServer *http.Server,
	platformCh chan dupher.PlatformNotification,
	shutdownCtx context.Context,
) {
	go func() {
		log.Printf("starting server on %s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	<-shutdownCtx.Done()

	log.Println("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	} else {
		log.Println("server stopped")
	}

	close(platformCh)
}

func (p Postgres) receiveRequest(
	platformCh chan dupher.PlatformNotification,
	w http.ResponseWriter,
	r *http.Request,
) {
	response, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("request read error: %v", err)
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
		log.Printf("target error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	notify(matches, platformCh, func(match targetMatch) dupher.EventNotify {
		return dupher.HttpListenEventNotify{
			Targ:     match.target,
			Idx:      match.index,
			Url:      key,
			Response: response,
			Err:      "",
		}
	})

	w.WriteHeader(http.StatusOK)
}

func (p Postgres) handleTimer(
	platformCh chan dupher.PlatformNotification,
	id string,
) {
	key := id

	matches, err := p.target(key)
	if err != nil {
		log.Printf("target error: %v", err)
		return
	}

	notify(matches, platformCh, func(match targetMatch) dupher.EventNotify {
		return dupher.TimerEventNotify{
			Targ: match.target,
			Idx:  match.index,
			Id:   id,
		}
	})
}

func (p Postgres) target(key string) ([]targetMatch, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	rows, err := conn.Query(context.Background(), `
		SELECT
			isolates.id,
			idx - 1 AS idx,
			isolates.events,
			isolates.pc,
			isolates.tick,
			isolates.program,
			isolates.context
		FROM isolates
		CROSS JOIN LATERAL generate_subscripts(isolates.subscribed, 1) AS idx
		WHERE status = 'awaiting'
			AND $1 = ANY(await)
			AND isolates.subscribed[idx] = true
			AND isolates.lock[idx] = false
	`, key)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error querying awaiting isolates",
			Err:     err,
		}
	}
	defer rows.Close()

	return match(rows, key, p.pool)
}

func match(rows pgx.Rows, key string, pool *pgxpool.Pool) ([]targetMatch, error) {
	matches := []targetMatch{}

	for rows.Next() {
		var isolateID uint
		var idx int
		var eventsSer []byte
		var pc, tick int
		var program string
		var ctxSer []byte

		if err := rows.Scan(&isolateID, &idx, &eventsSer, &pc, &tick,
			&program, &ctxSer); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		ctx, err := deserCtx(ctxSer, pool)
		if err != nil {
			log.Printf("error deserializing context for isolate %d: %v", isolateID, err)
			continue
		}

		events, err := deserEvents(eventsSer)
		if err != nil {
			log.Printf("error decoding events array for isolate %d: %v", isolateID, err)
			continue
		}

		if idx < len(events) && events[idx].Key() == key {
			matches = append(
				matches,
				targetMatch{
					target:  isolateID,
					index:   uint(idx),
					pc:      pc,
					tick:    tick,
					program: program,
					ctx:     ctx,
				},
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, &dupher.PlatformError{
			Message: "error iterating isolate rows",
			Err:     err,
		}
	}

	return matches, nil
}

func notify(
	matches []targetMatch,
	platformCh chan dupher.PlatformNotification,
	createNotify func(targetMatch) dupher.EventNotify,
) {
	var wg sync.WaitGroup
	wg.Add(len(matches))

	for _, match := range matches {
		notifyEvent := createNotify(match)

		ack := func(err error) {
			defer wg.Done()
			if err != nil {
				log.Printf("worker error: %v", err)
			}
		}

		platformCh <- dupher.PlatformNotification{
			Ack:     ack,
			Notify:  notifyEvent,
			ID:      match.target,
			PC:      match.pc,
			Tick:    match.tick,
			Program: match.program,
			Ctx:     match.ctx,
			Arrival: uint64(time.Now().UnixMilli()),
		}
	}

	wg.Wait()
}

func tracer(
	pool *pgxpool.Pool,
	traceCh chan dupher.Trace,
	shutdownCtx context.Context,
) {
	sendTrace := func(trace dupher.Trace) {
		conn, err := pool.Acquire(context.Background())
		if err != nil {
			log.Printf("error acquiring connection for tracer: %v", err)
			return
		}
		defer conn.Release()

		updated := uint64(time.Now().UnixMilli())
		_, err = conn.Exec(context.Background(), `
			INSERT INTO traces (isolate, key, pc, arrival, updated, terminated)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, trace.Isolate, trace.Key, trace.PC, trace.Arrival, updated, trace.Terminated)

		if err != nil {
			log.Printf("error writing trace for isolate %d: %v", trace.Isolate, err)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("tracer goroutine shutting down")
			return
		case trace := <-traceCh:
			sendTrace(trace)
		}
	}
}

func getStatus(await []dupher.Event, isolate_err error) (string, bool) {
	if len(await) > 0 {
		return "awaiting", false
	}

	if isolate_err != nil {
		return "error", true
	}

	return "done", true
}

func keys(events []dupher.Event) []string {
	keys := make([]string, len(events))
	for i, event := range events {
		keys[i] = event.Key()
	}

	return keys
}

func serEvents(events []dupher.Event) ([]byte, error) {
	if len(events) == 0 {
		return []byte{}, nil
	}

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(events)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error encoding events",
			Err:     err,
		}
	}

	return buf.Bytes(), nil
}

func deserEvents(eventsSer []byte) ([]dupher.Event, error) {
	var events []dupher.Event
	if len(eventsSer) > 0 {
		buf := bytes.NewReader(eventsSer)
		dec := gob.NewDecoder(buf)
		err := dec.Decode(&events)
		if err != nil {
			return nil, &dupher.PlatformError{
				Message: "error decoding events",
				Err:     err,
			}
		}
	}

	if events == nil {
		events = []dupher.Event{}
	}

	return events, nil
}

func serCtx(ctx dupher.Context) ([]byte, error) {
	pgCtx, ok := ctx.(*PostgresContext)
	if !ok {
		return nil, &dupher.PlatformError{
			Message: "context is not a PostgresContext",
		}
	}

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(pgCtx.Vars)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error encoding context",
			Err:     err,
		}
	}

	return buf.Bytes(), nil
}

func deserCtx(ctxSer []byte, pool *pgxpool.Pool) (dupher.Context, error) {
	vars := make(map[string]any)
	if len(ctxSer) > 0 {
		buf := bytes.NewReader(ctxSer)
		dec := gob.NewDecoder(buf)
		err := dec.Decode(&vars)
		if err != nil {
			return nil, &dupher.PlatformError{
				Message: "error decoding context",
				Err:     err,
			}
		}
	}

	return &PostgresContext{Vars: vars, pool: pool}, nil
}

func serErr(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

func init() {
	gob.Register(dupher.HttpRequestEvent{})
	gob.Register(dupher.HttpListenEvent{})
	gob.Register(dupher.TimerEvent{})
	gob.Register(&json.UnmarshalTypeError{})
	gob.Register(&json.SyntaxError{})
}
