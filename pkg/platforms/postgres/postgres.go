package postgres

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

type Postgres struct {
	pool     *pgxpool.Pool
	addr     string
	interval uint
	timerRes uint
	limit    uint
	traceCh  chan platforms.Trace
}

func NewPostgres(
	dburl string,
	addr string,
	interval uint,
	timerRes uint,
	limit uint,
) (platforms.Platform, error) {
	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		return Postgres{}, &platforms.PlatformError{
			Message: "unable to connect to database",
			Err:     err,
		}
	}

	err = runMigrations(dburl)
	if err != nil {
		return Postgres{}, &platforms.PlatformError{
			Message: "unable to run migrations",
			Err:     err,
		}
	}

	return Postgres{
		pool:     pool,
		addr:     addr,
		interval: interval,
		timerRes: timerRes,
		limit:    limit,
	}, nil
}

func (p Postgres) Allocate() (uint, *platforms.Context, error) {
	id, err := fetchOneUint(p.pool, `SELECT nextval('isolate_id_seq')`)
	if err != nil {
		return 0, nil, &platforms.PlatformError{
			Message: "unable to allocate isolate ID",
			Err:     err,
		}
	}

	ctx := &platforms.Context{Vars: make(map[string]any)}

	return id, ctx, nil
}

func (p Postgres) Create(
	pc int,
	tick int,
	events []platforms.Event,
	isolate_err error,
	name string,
	program string,
	allocid uint,
	ctx *platforms.Context,
) (uint, bool, error) {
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

	id, exists, err := fetchOneUintBool(p.pool, `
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
		status, errSer, ctxSer)
	if err != nil {
		return 0, false, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to create isolate %d", allocid),
			Err:     err,
		}
	}

	return id, exists, nil
}

func (p Postgres) Update(
	notification platforms.PlatformNotification,
	pc int,
	next_tick int,
	events []platforms.Event,
	isolate_err error,
	ctx *platforms.Context,
) error {
	id := notification.ID
	curr_tick := notification.Tick

	if next_tick <= curr_tick {
		return &platforms.PlatformError{
			Message: fmt.Sprintf("tick went backwards for isolate %d", id),
		}
	}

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

	count, err := update(p.pool, `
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
		return &platforms.PlatformError{
			Message: fmt.Sprintf("unable to update isolate %d", id),
			Err:     err,
		}
	}

	if count == 0 {
		return &platforms.PlatformError{
			Message: fmt.Sprintf("update returned zero rows for isolate %d", id),
		}
	}

	emitTrace(p.traceCh, id, pc, terminated, notification)

	return nil
}

func emitTrace(
	traceCh chan platforms.Trace,
	id uint,
	pc int,
	terminated bool,
	notification platforms.PlatformNotification,
) {
	if traceCh == nil {
		log.Printf(
			"platform: trace channel not initialized so dropping trace for isolate %d",
			id,
		)
	}

	select {
	case traceCh <- platforms.Trace{
		Isolate:    uint64(id),
		Key:        notification.Notify.Key(),
		PC:         pc,
		Arrival:    notification.Arrival,
		Terminated: terminated,
	}:
	default:
		log.Printf("platform: trace channel full so dropping trace for isolate %d", id)
	}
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

	ctx, err := deserCtx(ctxSer)
	if err != nil {
		return nil, err
	}

	value := ctx.GetVar(var_)
	if value == nil {
		return nil, &platforms.PlatformVarDoesNotExistError{
			IsolateName: name,
			VarName:     var_,
		}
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
		SELECT isolate, key, pc, arrival, updated, terminated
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

func (p Postgres) Listen(
	parallelism uint,
	shutdownCtx context.Context,
) (chan platforms.PlatformNotification, error) {
	platformCh := make(chan platforms.PlatformNotification, parallelism)

	p.traceCh = make(chan platforms.Trace, parallelism*10)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.receiveRequest(platformCh, w, r)
	})

	timerHandler := func(id string) { p.handleTimer(platformCh, id) }

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}

	for range parallelism {
		go poller(p, shutdownCtx, platformCh)
	}

	go server(httpServer, shutdownCtx)

	for range parallelism {
		go timers(p, timerHandler, shutdownCtx)
	}

	for range parallelism {
		go tracer(p.pool, p.traceCh, shutdownCtx)
	}

	return platformCh, nil
}

type pollUpdateRow struct {
	ID        uint   `db:"id"`
	Idx       int    `db:"idx"`
	EventsSer []byte `db:"events"`
	PC        int    `db:"pc"`
	Tick      int    `db:"tick"`
	Program   string `db:"program"`
	CtxSer    []byte `db:"context"`
}

type pollUpdate struct {
	id      uint
	idx     int
	event   platforms.Event
	pc      int
	tick    int
	program string
	ctx     *platforms.Context
}

func poller(
	p Postgres,
	shutdownCtx context.Context,
	platformCh chan platforms.PlatformNotification,
) {
	main := func() {
		updates, err := poll(p)
		if err != nil {
			return
		}

		for _, update := range updates {
			subscribe(update, p.pool, platformCh)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: poller goroutine shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.interval) * time.Millisecond)
	}
}

func poll(p Postgres) ([]pollUpdate, error) {
	rows, err := fetchMany(p.pool, `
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
	`, pgx.RowToStructByName[pollUpdateRow], p.limit)
	if err != nil {
		log.Printf("platform: unable to poll for events: %v", err)
		return nil, err
	}

	updates := []pollUpdate{}

	for _, row := range rows {
		ctx, err := deserCtx(row.CtxSer)
		if err != nil {
			log.Printf("platform: unable to deserialize context for isolate %d: %v",
				row.ID, err)
			continue
		}

		events, err := deserEvents(row.EventsSer)
		if err != nil {
			log.Printf("platform: unable to deserialize events for isolate %d: %v",
				row.ID, err)
			continue
		}

		updates = append(updates, pollUpdate{
			id:      row.ID,
			idx:     row.Idx,
			event:   events[row.Idx],
			pc:      row.PC,
			tick:    row.Tick,
			program: row.Program,
			ctx:     ctx,
		})
	}

	return updates, nil
}

func subscribe(
	upd pollUpdate,
	pool *pgxpool.Pool,
	platformCh chan platforms.PlatformNotification,
) {
	subscribed := true
	lock := false
	var eventNotify platforms.EventNotify

	if timerEvent, ok := upd.event.(platforms.TimerEvent); ok {
		subscribed, eventNotify = createTimer(
			timerEvent,
			upd.id,
			upd.idx,
			pool,
		)
	}

	if httpRequestEvent, ok := upd.event.(platforms.HttpRequestEvent); ok {
		subscribed, eventNotify = makeRequest(httpRequestEvent, upd.id, upd.idx)
	}

	count, err := update(pool, `
		UPDATE isolates
		SET subscribed[$2] = $3, lock[$2] = $4
		WHERE id = $1
			AND lock[$2] = TRUE
			AND subscribed[$2] = FALSE
	`, upd.id, upd.idx+1, subscribed, lock)
	if err != nil {
		log.Printf(
			"platform: error subscribing event for isolate %d index %d: %v",
			upd.id,
			upd.idx,
			err,
		)
		return
	}

	if count == 0 {
		log.Printf(
			"platform: subscribe returned zero rows for isolate %d event index %d",
			upd.id,
			upd.idx,
		)
	}

	if eventNotify != nil {
		ack := func(err error) {
			if err != nil {
				log.Printf("worker: %v", err)
			}
		}

		platformCh <- platforms.PlatformNotification{
			Ack:     ack,
			Notify:  eventNotify,
			ID:      upd.id,
			PC:      upd.pc,
			Tick:    upd.tick,
			Program: upd.program,
			Arrival: uint64(time.Now().UnixMilli()),
			Ctx:     upd.ctx,
		}
	}
}

func createTimer(
	event platforms.TimerEvent,
	id uint,
	idx int,
	pool *pgxpool.Pool,
) (bool, platforms.EventNotify) {
	_, err := update(pool, `
		INSERT INTO timers (id, expire, fired)
		VALUES ($1, $2, false)
	`, event.Id, event.Expire)

	if err != nil {
		log.Printf(
			"platform: unable to create timer for isolate %d event index %d: %v",
			id,
			idx,
			err,
		)
		return false, nil
	}

	return true, nil
}

func makeRequest(
	event platforms.HttpRequestEvent,
	id uint,
	idx int,
) (bool, platforms.EventNotify) {
	req, err := http.NewRequest(event.Method, event.Url, bytes.NewReader(event.Data))
	if err != nil {
		log.Printf(
			"platform: unable to make request for url %s isolate %d event index %d: %v",
			event.Url,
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

	return true, platforms.HttpListenEventNotify{
		Targ:     id,
		Idx:      uint(idx),
		Url:      event.Url,
		Response: response,
		Err:      errMsg,
	}
}

type targetMatchRow struct {
	Target    uint   `db:"id"`
	Index     int    `db:"idx"`
	EventsSer []byte `db:"events"`
	PC        int    `db:"pc"`
	Tick      int    `db:"tick"`
	Program   string `db:"program"`
	CtxSer    []byte `db:"context"`
}

type targetMatch struct {
	target  uint
	index   uint
	pc      int
	tick    int
	program string
	ctx     *platforms.Context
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

	log.Println("platform: shutting down http server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("platform: unable to shutdown http server: %v", err)
	}
}

func timers(p Postgres, handler func(id string), shutdownCtx context.Context) {
	main := func() {
		currentTime := time.Now().UnixMilli()

		ids, err := fetchMany(p.pool, `
		WITH to_fire AS (
			SELECT id
			FROM timers
			WHERE fired = false
				AND expire <= $1
			FOR UPDATE SKIP LOCKED
			LIMIT $2
		)
		UPDATE timers
		SET fired = true
		FROM to_fire
		WHERE timers.id = to_fire.id
		RETURNING timers.id
	`, pgx.RowTo[string], currentTime, p.limit)
		if err != nil {
			log.Printf("platform: unable to expire timer: %v", err)
			return
		}

		for _, id := range ids {
			handler(id)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: shutting down timers")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(p.timerRes) * time.Millisecond)
	}
}

func (p Postgres) receiveRequest(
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

func (p Postgres) handleTimer(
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
			isolates.tick,
			isolates.program,
			isolates.context
		FROM isolates
		CROSS JOIN LATERAL generate_subscripts(isolates.subscribed, 1) AS idx
		WHERE status = 'awaiting'
			AND $1 = ANY(await)
			AND isolates.subscribed[idx] = true
			AND isolates.lock[idx] = false
	`, pgx.RowToStructByName[targetMatchRow], key)
	if err != nil {
		log.Printf("platform: unable to fetch isolates awaiting on %s", err)
		return nil, err

	}

	matches := []targetMatch{}

	for _, row := range rows {
		ctx, err := deserCtx(row.CtxSer)
		if err != nil {
			log.Printf("platform: unable to deserialize context for isolate %d: %v",
				row.Target, err)
			continue
		}

		events, err := deserEvents(row.EventsSer)
		if err != nil {
			log.Printf("platform: unable to deserialize events for isolate %d: %v",
				row.Target, err)
			continue
		}

		if row.Index < len(events) && events[row.Index].Key() == key {
			matches = append(
				matches,
				targetMatch{
					target:  row.Target,
					index:   uint(row.Index),
					pc:      row.PC,
					tick:    row.Tick,
					program: row.Program,
					ctx:     ctx,
				},
			)
		}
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
	traceCh chan platforms.Trace,
	shutdownCtx context.Context,
) {
	sendTrace := func(trace platforms.Trace) {
		updated := uint64(time.Now().UnixMilli())
		count, err := update(pool, `
			INSERT INTO traces (isolate, key, pc, arrival, updated, terminated)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, trace.Isolate, trace.Key, trace.PC, trace.Arrival, updated, trace.Terminated)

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
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: tracer shutting down")
			return

		case trace := <-traceCh:
			sendTrace(trace)
		}
	}
}

func getStatus(await []platforms.Event, isolate_err error) (string, bool) {
	if len(await) > 0 {
		return "awaiting", false
	}

	if isolate_err != nil {
		return "error", true
	}

	return "done", true
}

func keys(events []platforms.Event) []string {
	keys := make([]string, len(events))
	for i, event := range events {
		keys[i] = event.Key()
	}

	return keys
}

func serEvents(events []platforms.Event) ([]byte, error) {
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

func deserEvents(eventsSer []byte) ([]platforms.Event, error) {
	var events []platforms.Event
	if len(eventsSer) > 0 {
		buf := bytes.NewReader(eventsSer)
		dec := gob.NewDecoder(buf)
		err := dec.Decode(&events)
		if err != nil {
			return nil, &platforms.PlatformError{
				Message: "unable to deserialize events",
				Err:     err,
			}
		}
	}

	if events == nil {
		events = []platforms.Event{}
	}

	return events, nil
}

func serCtx(ctx *platforms.Context) ([]byte, error) {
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

func deserCtx(ctxSer []byte) (*platforms.Context, error) {
	vars := make(map[string]any)
	if len(ctxSer) > 0 {
		buf := bytes.NewReader(ctxSer)
		dec := gob.NewDecoder(buf)
		err := dec.Decode(&vars)
		if err != nil {
			return nil, &platforms.PlatformError{
				Message: "unable to deserialize context",
				Err:     err,
			}
		}
	}

	return &platforms.Context{Vars: vars}, nil
}

func serErr(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

func init() {
	gob.Register(platforms.HttpRequestEvent{})
	gob.Register(platforms.HttpListenEvent{})
	gob.Register(platforms.TimerEvent{})
	gob.Register(&json.UnmarshalTypeError{})
	gob.Register(&json.SyntaxError{})
}
