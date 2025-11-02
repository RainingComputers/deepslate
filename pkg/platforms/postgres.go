package platforms

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dupher "github.com/RainingComputers/dupher/pkg"
)

//go:embed migrations/postgres/*.sql
var fs embed.FS

type Postgres struct {
	pool     *pgxpool.Pool
	addr     string
	interval uint
	limit    uint
}

func NewPostgres(
	dburl string,
	addr string,
	interval uint,
	limit uint,
) (dupher.Platform, error) {
	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		return Postgres{}, &dupher.PlatformError{
			Message: "error connecting to database",
			Err:     err,
		}
	}

	err = migrations(dburl)
	if err != nil {
		return Postgres{}, err
	}

	return Postgres{pool: pool, addr: addr, interval: interval, limit: limit}, nil
}

func migrations(dburl string) error {
	u, err := url.Parse(dburl)
	if err != nil {
		return &dupher.PlatformError{Message: "error parsing database URL", Err: err}
	}

	db := dbmate.New(u)
	db.FS = fs
	db.MigrationsDir = []string{"migrations/postgres"}

	err = db.CreateAndMigrate()
	if err != nil {
		return &dupher.PlatformError{Message: "error running migrations", Err: err}
	}

	return nil
}

func (p Postgres) Allocate() (uint, dupher.Context, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, dupher.Context{}, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var id uint
	err = conn.QueryRow(context.Background(), `SELECT nextval('isolate_id_seq')`).
		Scan(&id)
	if err != nil {
		return 0, dupher.Context{}, &dupher.PlatformError{
			Message: "error generating new isolate ID",
			Err:     err,
		}
	}

	ctx := dupher.NewContext()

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
	eventsSer, err := json.Marshal(events)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error marshaling events",
			Err:     err,
		}
	}

	return eventsSer, nil
}

func serCtx(ctx dupher.Context) ([]byte, error) {
	ctxSer, err := json.Marshal(ctx)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: "error marshaling context",
			Err:     err,
		}
	}

	return ctxSer, nil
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
		log.Printf("[postgres] Create: error marshaling context for isolate %s: %v", name, err)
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
				$1, $2, $3, $4, $5, $6::TEXT[], $7::JSONB, $8::isolate_status, $9::TEXT,
				array_make_bool($6::TEXT[]),
				array_make_bool($6::TEXT[]),
				array_make_int($6::TEXT[]),
				$10::JSONB
			WHERE
				$5 >= 0
				AND (
					($8::TEXT IN ('done', 'error') AND array_length($6::TEXT[], 1) IS NULL AND $7::JSONB = '[]'::JSONB) OR
					($8::TEXT = 'awaiting')
				)
				AND (
					($8::TEXT IN ('awaiting', 'done') AND $9::TEXT = '') OR
					($8::TEXT = 'error')
				)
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
			events = $6::JSONB,
			status = $7::isolate_status,
			error = $8::TEXT,
			subscribed = array_make_bool($5::TEXT[]),
			lock = array_make_bool($5::TEXT[]),
			attempt = array_make_int($5::TEXT[]),
			context = $9::JSONB,
			updated_at = NOW()
		WHERE id = $1
			AND tick = $2
			AND $3 > $2
			AND status = 'awaiting'
			AND $7::TEXT IN ('awaiting', 'done', 'error')
			AND (
				($7::TEXT IN ('done', 'error') AND array_length(await, 1) IS NULL AND events = '[]'::JSONB) OR
				($7::TEXT = 'awaiting')
			)
			AND (
				($7::TEXT IN ('awaiting', 'done') AND $8 = '') OR
				($7::TEXT = 'error')
			)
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

func (p Postgres) Read(id uint) (int, int, string, dupher.Context, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var pc, tick int
	var program string
	var ctxSer []byte
	err = conn.QueryRow(context.Background(), `
		SELECT pc, tick, program, context
		FROM isolates
		WHERE id = $1
	`, id).Scan(&pc, &tick, &program, &ctxSer)
	if err != nil {
		return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
			Message: fmt.Sprintf("error reading isolate %d", id),
			Err:     err,
		}
	}

	var ctx dupher.Context
	err = json.Unmarshal(ctxSer, &ctx)
	if err != nil {
		return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
			Message: fmt.Sprintf("error unmarshaling context for isolate %d", id),
			Err:     err,
		}
	}
	if ctx.Vars == nil {
		ctx.Vars = make(map[string]any)
	}

	return pc, tick, program, ctx, nil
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

	var ctx dupher.Context
	err = json.Unmarshal(ctxSer, &ctx)
	if err != nil {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("error unmarshaling context for isolate %s", name),
			Err:     err,
		}
	}
	if ctx.Vars == nil {
		ctx.Vars = make(map[string]any)
	}

	value, exists := ctx.Vars[var_]
	if !exists {
		return nil, &dupher.PlatformError{
			Message: fmt.Sprintf("variable %s not found in isolate %s", var_, name),
		}
	}

	return value, nil
}

func unmarshalEvents(data []byte) ([]dupher.Event, error) {
	var eventsSer []json.RawMessage
	if err := json.Unmarshal(data, &eventsSer); err != nil {
		return nil, err
	}

	events := make([]dupher.Event, 0, len(eventsSer))

	for _, raw := range eventsSer {
		var typeCheck map[string]any
		if err := json.Unmarshal(raw, &typeCheck); err != nil {
			return nil, err
		}

		if _, hasExpire := typeCheck["expire"]; hasExpire {
			var timerEvent dupher.TimerEvent
			if err := json.Unmarshal(raw, &timerEvent); err != nil {
				return nil, err
			}

			events = append(events, timerEvent)
		} else if _, hasData := typeCheck["data"]; hasData {
			var httpRequestEvent dupher.HttpRequestEvent
			if err := json.Unmarshal(raw, &httpRequestEvent); err != nil {
				return nil, err
			}

			events = append(events, httpRequestEvent)
		} else {
			var httpListenEvent dupher.HttpListenEvent
			if err := json.Unmarshal(raw, &httpListenEvent); err != nil {
				return nil, err
			}

			events = append(events, httpListenEvent)
		}
	}

	return events, nil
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
	target uint
	index  uint
}

func match(rows pgx.Rows, key string) ([]targetMatch, error) {
	matches := []targetMatch{}

	for rows.Next() {
		var isolateID uint
		var eventsSer []byte
		var subscribed []bool
		var locks []bool

		if err := rows.Scan(&isolateID, &eventsSer, &subscribed, &locks); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		events, err := unmarshalEvents(eventsSer)
		if err != nil {
			log.Printf(
				"error unmarshaling events array for isolate %d: %v",
				isolateID,
				err,
			)
			continue
		}

		for idx, event := range events {
			if isSubscribed(event, key, idx, subscribed, locks) {
				matches = append(
					matches,
					targetMatch{target: isolateID, index: uint(idx)},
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
		SELECT id, events, subscribed, lock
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

	return match(rows, key)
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

	requestURL := r.URL.Path
	if r.URL.RawQuery != "" {
		requestURL = requestURL + "?" + r.URL.RawQuery
	}

	matches, err := p.target(requestURL)
	if err != nil {
		log.Printf("target error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	for _, match := range matches {
		notify := dupher.HttpListenEventNotify{
			Targ:     match.target,
			Idx:      match.index,
			Response: response,
		}
		ack := func(err error) {
			if err != nil {
				log.Printf("worker error: %v", err)
			}
		}

		platformCh <- dupher.PlatformNotification{Ack: ack, Notify: notify}
	}

	w.WriteHeader(http.StatusOK)
}

type pollUpdate struct {
	id  uint
	idx int
}

func subscribe(updates []pollUpdate, conn *pgxpool.Conn) {
	for _, update := range updates {
		_, err := conn.Exec(context.Background(), `
			UPDATE isolates
			SET subscribed[$2] = TRUE, lock[$2] = FALSE
			WHERE id = $1
		`, update.id, update.idx+1)
		if err != nil {
			log.Printf(
				"error activating event for isolate %d index %d: %v",
				update.id,
				update.idx,
				err,
			)
		}
	}
}

func poll(rows pgx.Rows, conn *pgxpool.Conn) {
	updates := []pollUpdate{}

	for rows.Next() {
		var id uint
		var eventsSer []byte
		var locks []bool
		if err := rows.Scan(&id, &eventsSer, &locks); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		events, err := unmarshalEvents(eventsSer)
		if err != nil {
			log.Printf("error unmarshaling events array for isolate %d: %v", id, err)
			continue
		}

		for idx, lock := range locks {
			if lock && idx < len(events) {
				updates = append(updates, pollUpdate{id: id, idx: idx})
			}
		}
	}

	if err := rows.Err(); err != nil {
		log.Printf("error iterating isolate rows: %v", err)
		return
	}

	subscribe(updates, conn)
}

func poller(p Postgres, shutdownCtx context.Context) {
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
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			)
			RETURNING id, events, lock
		`, p.limit)
		if err != nil {
			log.Printf("error claiming isolates: %v", err)
			return
		}
		defer rows.Close()

		poll(rows, conn)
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

	for range parallelism {
		go poller(p, shutdownCtx)
	}

	go server(httpServer, platformCh, shutdownCtx)

	return platformCh, nil
}
