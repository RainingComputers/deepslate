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
) (Postgres, error) {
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

	err = db.CreateAndMigrate()
	if err != nil {
		return &dupher.PlatformError{Message: "error running migrations", Err: err}
	}

	return nil
}

func (p Postgres) allocate() (uint, dupher.Context, error) {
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

func (p Postgres) create(
	pc int,
	tick int,
	events []dupher.Event,
	isolate_err error,
	name string,
	allocid uint,
) (uint, bool, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	eventsSer, err := json.Marshal(events)
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: "error marshaling events",
			Err:     err,
		}
	}

	await := keys(events)

	var id uint
	var exists bool
	err = conn.QueryRow(context.Background(), `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, pc, tick, await, events, status, error, subscribed, lock, attempt, context)
			SELECT
				$1, $2, $3, $4, $5, $6, $7, $8,
				array_make_bool(array_length($5, 1)),
				array_make_bool(array_length($5, 1)),
				array_make_int(array_length($5, 1)),
				NULL
			WHERE
				$4 >= 0
				AND (
					($7 IN ('done', 'error') AND $5 IS NULL AND $6 IS NULL) OR
					($7 = 'awaiting')
				)
				AND (
					($7 IN ('awaiting', 'done') AND $8 IS NULL) OR
					($7 = 'error')
				)
			ON CONFLICT (name) DO NOTHING
			RETURNING id, true AS is_new
		)
		SELECT id, is_new FROM insert_attempt
		UNION ALL
		SELECT id, false AS is_new FROM isolates
		WHERE name = $2 AND NOT EXISTS (SELECT 1 FROM insert_attempt)
	`, allocid, name, pc, tick, await, eventsSer, status(events, isolate_err), isolate_err).Scan(&id, &exists)
	if err != nil {
		return 0, false, &dupher.PlatformError{
			Message: fmt.Sprintf("error creating isolate %d", allocid),
			Err:     err,
		}
	}

	return id, exists, nil
}

func (p Postgres) update(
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

	eventsSer, err := json.Marshal(events)
	if err != nil {
		return &dupher.PlatformError{
			Message: "error marshaling events",
			Err:     err,
		}
	}

	await := keys(events)

	ctxSer, err := json.Marshal(ctx)
	if err != nil {
		return &dupher.PlatformError{
			Message: "error marshaling context",
			Err:     err,
		}
	}

	err = conn.QueryRow(context.Background(), `
		UPDATE isolates
		SET
			pc = $4,
			tick = $3,
			await = $5,
			events = $6,
			status = $7,
			error = $8,
			subscribed = array_make_bool(array_length($5, 1)),
			lock = array_make_bool(array_length($5, 1)),
			attempt = array_make_int(array_length($5, 1)),
			context = $9,
			updated_at = NOW()
		WHERE id = $1
			AND tick = $2
			AND $3 > $2
			AND status = 'awaiting'
			AND $7 IN ('awaiting', 'done', 'error')
			AND (
				($7 IN ('done', 'error') AND $5 IS NULL AND $6 IS NULL) OR
				($7 = 'awaiting')
			)
			AND (
				($7 IN ('awaiting', 'done') AND $8 IS NULL) OR
				($7 = 'error')
			)
			AND false = ANY(lock)
		RETURNING id, name, pc, tick, status;
	`, id, curr_tick, next_tick, pc, await, eventsSer, status(events, isolate_err), isolate_err, ctxSer).Scan()
	if err != nil {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("error updating isolate %d", id),
			Err:     err,
		}
	}

	return nil
}

func (p Postgres) read(id uint) (int, int, string, dupher.Context, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var pc, tick int
	var name string
	var ctxSer []byte
	err = conn.QueryRow(context.Background(), `
		SELECT pc, tick, name, context
		FROM isolates
		WHERE id = $1
	`, id).Scan(&pc, &tick, &name, &ctxSer)
	if err != nil {
		return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
			Message: fmt.Sprintf("error reading isolate %d", id),
			Err:     err,
		}
	}

	var ctx dupher.Context
	if ctxSer != nil {
		err = json.Unmarshal(ctxSer, &ctx)
		if err != nil {
			return 0, 0, "", dupher.Context{}, &dupher.PlatformError{
				Message: fmt.Sprintf("error unmarshaling context for isolate %d", id),
				Err:     err,
			}
		}
	} else {
		ctx = dupher.Context{Vars: make(map[string]any)}
	}

	return pc, tick, name, ctx, nil
}

func (p Postgres) get(name string, var_ string) (any, error) {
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
	if ctxSer != nil {
		err = json.Unmarshal(ctxSer, &ctx)
		if err != nil {
			return nil, &dupher.PlatformError{
				Message: fmt.Sprintf("error unmarshaling context for isolate %s", name),
				Err:     err,
			}
		}
	} else {
		ctx = dupher.Context{Vars: make(map[string]any)}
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

type TargetMatch struct {
	target uint
	index  uint
}

func match(rows pgx.Rows, key string) ([]TargetMatch, error) {
	matches := []TargetMatch{}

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
					TargetMatch{target: isolateID, index: uint(idx)},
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

func (p Postgres) target(key string) ([]TargetMatch, error) {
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

func poll(rows pgx.Rows, conn *pgxpool.Conn) {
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
				log.Printf("event %d: %s", idx, events[idx].Key())

				_, err := conn.Exec(context.Background(), `
					UPDATE isolates
					SET lock[$2] = FALSE
					WHERE id = $1
				`, id, idx+1)
				if err != nil {
					log.Printf(
						"error resetting lock for isolate %d index %d: %v",
						id,
						idx,
						err,
					)

				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		log.Printf("error iterating isolate rows: %v", err)
	}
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

func (p Postgres) listen(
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
