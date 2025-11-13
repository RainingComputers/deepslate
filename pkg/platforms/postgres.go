package platforms

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dupher "github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms/migrations/postgres"
)

type Postgres struct {
	pool     *pgxpool.Pool
	addr     string
	interval uint
	limit    uint
	timerRes uint
}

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

	err = postgres.RunMigrations(dburl)
	if err != nil {
		return Postgres{}, err
	}

	return Postgres{
		pool:     pool,
		addr:     addr,
		interval: interval,
		limit:    limit,
		timerRes: timerRes,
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

func status(await []dupher.Event, isolate_err error) string {
	if len(await) > 0 {
		return "awaiting"
	}

	if isolate_err != nil {
		return "error"
	}

	return "done"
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

	var id uint
	var exists bool
	err = conn.QueryRow(context.Background(), `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, program, pc, tick, await, events, status, error, subscribed, lock, attempt, context)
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
	`, allocid, name, program, pc, tick, await, eventsSer, status(events, isolate_err), errSer, ctxSer).Scan(&id, &exists)
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: fmt.Sprintf("error creating isolate %d", allocid),
			Err:     err,
		}
	}

	return id, exists, nil
}

func (p Postgres) Update(
	pc int,
	curr_tick int,
	next_tick int,
	events []dupher.Event,
	isolate_err error,
	id uint,
	ctx dupher.Context,
) error {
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

	err = conn.QueryRow(context.Background(), `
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
			AND $3 > $2
			AND status = 'awaiting'
			AND false = ANY(lock)
		RETURNING id;
	`, id, curr_tick, next_tick, pc, await, eventsSer, status(events, isolate_err), errSer, ctxSer).Scan(&id)
	if err != nil {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("error updating isolate %d", id),
			Err:     err,
		}
	}

	return nil
}

func (p Postgres) Get(name string, var_ string) (any, error) {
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

func isSubscribed(
	event dupher.Event,
	key string,
	idx int,
	subscribed []bool,
	locks []bool,
) bool {
	return event.Key() == key &&
		idx < len(subscribed) &&
		subscribed[idx] &&
		idx < len(locks) &&
		!locks[idx]
}

type targetMatch struct {
	target  uint
	index   uint
	pc      int
	tick    int
	program string
	ctx     dupher.Context
}

func match(rows pgx.Rows, key string, pool *pgxpool.Pool) ([]targetMatch, error) {
	matches := []targetMatch{}

	for rows.Next() {
		var isolateID uint
		var eventsSer []byte
		var subscribed []bool
		var locks []bool
		var pc, tick int
		var program string
		var ctxSer []byte

		if err := rows.Scan(&isolateID, &eventsSer, &subscribed, &locks, &pc, &tick, &program, &ctxSer); err != nil {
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
			log.Printf(
				"error decoding events array for isolate %d: %v",
				isolateID,
				err,
			)
			continue
		}

		for idx, event := range events {
			if isSubscribed(event, key, idx, subscribed, locks) {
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
	}

	if err := rows.Err(); err != nil {
		return nil, &dupher.PlatformError{
			Message: "error iterating isolate rows",
			Err:     err,
		}
	}

	return matches, nil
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
		SELECT id, events, subscribed, lock, pc, tick, program, context
		FROM isolates
		WHERE status = 'awaiting'
			AND $1 = ANY(await)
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
		}
	}

	wg.Wait()
}

func (p Postgres) request(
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
			Response: response,
			Err:      "",
		}
	})

	w.WriteHeader(http.StatusOK)
}

func (p Postgres) timer(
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
		}
	})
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

func createTimer(
	event dupher.TimerEvent,
	timers PostgresTimers,
) (bool, dupher.EventNotify) {
	err := timers.Create(event.Id, uint(event.Expire))
	if err != nil {
		log.Printf("error creating timer for isolate %d index %d: %v", err)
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
		log.Printf("error creating http request for isolate %d index %d: %v", err)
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
		Response: response,
		Err:      errMsg,
	}
}

func subscribe(
	updates []pollUpdate,
	conn *pgxpool.Conn,
	timers PostgresTimers,
	platformCh chan dupher.PlatformNotification,
) {
	for _, update := range updates {
		subscribed := true
		lock := false
		var eventNotify dupher.EventNotify

		if timerEvent, ok := update.event.(dupher.TimerEvent); ok {
			subscribed, eventNotify = createTimer(
				timerEvent,

				timers,
			)
		}

		if httpRequestEvent, ok := update.event.(dupher.HttpRequestEvent); ok {
			subscribed, eventNotify = makeRequest(httpRequestEvent, update.id, update.idx)
		}

		_, err := conn.Exec(context.Background(), `
			UPDATE isolates
			SET subscribed[$2] = $3, lock[$2] = $4
			WHERE id = $1
		`, update.id, update.idx+1, subscribed, lock)
		if err != nil {
			log.Printf(
				"error activating event for isolate %d index %d: %v",
				update.id,
				update.idx,
				err,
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
			}
		}
	}
}

func isAcquired(
	events []dupher.Event,
	idx int,
	subscribed []bool,
	acquired []int,
) bool {
	if idx >= len(events) || idx >= len(subscribed) || subscribed[idx] {
		return false
	}

	return slices.Contains(acquired, idx)
}

func poll(
	rows pgx.Rows,
	conn *pgxpool.Conn,
	timers PostgresTimers,
	platformCh chan dupher.PlatformNotification,
	pool *pgxpool.Pool,
) {
	updates := []pollUpdate{}

	for rows.Next() {
		var id uint
		var eventsSer []byte
		var subscribed []bool
		var lock []bool
		var pc, tick int
		var program string
		var ctxSer []byte
		var acquired []int
		if err := rows.Scan(&id, &eventsSer, &subscribed, &lock, &pc, &tick, &program, &ctxSer, &acquired); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		ctx, err := deserCtx(ctxSer, pool)
		if err != nil {
			log.Printf("error deserializing context for isolate %d: %v", id, err)
			continue
		}

		events, err := deserEvents(eventsSer)
		if err != nil {
			log.Printf("error deserializing events for isolate %d: %v", id, err)
			continue
		}

		for _, idx := range acquired {
			if isAcquired(events, idx, subscribed, acquired) {
				updates = append(
					updates,
					pollUpdate{
						id:      id,
						idx:     idx,
						event:   events[idx],
						pc:      pc,
						tick:    tick,
						program: program,
						ctx:     ctx,
					},
				)
			}
		}
	}

	if err := rows.Err(); err != nil {
		log.Printf("error iterating isolate rows: %v", err)
		return
	}

	subscribe(updates, conn, timers, platformCh)
}

func poller(
	p Postgres,
	shutdownCtx context.Context,
	timers PostgresTimers,
	platformCh chan dupher.PlatformNotification,
) {
	main := func() {
		conn, err := p.pool.Acquire(context.Background())
		if err != nil {
			log.Printf("error acquiring connection for poller, retrying: %v", err)
			return
		}
		defer conn.Release()

		rows, err := conn.Query(context.Background(), `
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
			RETURNING NEW.id, NEW.events, NEW.subscribed, NEW.lock, NEW.pc, NEW.tick, NEW.program, NEW.context,
				(
					SELECT array_agg(i - 1)
					FROM generate_subscripts(OLD.lock, 1) AS i
					WHERE OLD.lock[i] = FALSE
				) AS acquired_indices
		`, p.limit)
		if err != nil {
			log.Printf("error claiming isolates: %v", err)
			return
		}
		defer rows.Close()

		poll(rows, conn, timers, platformCh, p.pool)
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

func (p Postgres) Listen(
	parallelism uint,
	shutdownCtx context.Context,
) (chan dupher.PlatformNotification, error) {
	platformCh := make(chan dupher.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.request(platformCh, w, r)
	})

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}

	timers := PostgresTimers{p.pool, p.limit, p.timerRes}

	timers.Listen(parallelism, shutdownCtx, func(id string) { p.timer(platformCh, id) })

	for range parallelism {
		go poller(p, shutdownCtx, timers, platformCh)
	}

	go server(httpServer, platformCh, shutdownCtx)

	return platformCh, nil
}

func init() {
	gob.Register(dupher.HttpRequestEvent{})
	gob.Register(dupher.HttpListenEvent{})
	gob.Register(dupher.TimerEvent{})
	gob.Register(&json.UnmarshalTypeError{})
	gob.Register(&json.SyntaxError{})
}
