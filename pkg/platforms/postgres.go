package platforms

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	"github.com/jackc/pgx/v5/pgconn"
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

type PostgresContext struct {
	isolateID uint
	pool      *pgxpool.Pool
	cache     map[string]any
}

func (pc *PostgresContext) SetVar(name string, value any) {
	pc.cache[name] = value

	jsonValue, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("error marshaling value for key %s: %v", name, err))
	}

	conn, err := pc.pool.Acquire(context.Background())
	if err != nil {
		panic(fmt.Sprintf("error acquiring connection from pool: %v", err))
	}
	defer conn.Release()

	_, err = conn.Exec(context.Background(), `
		INSERT INTO isolate_context (isolate_id, key, value)
		VALUES ($1, $2, $3)
		ON CONFLICT (isolate_id, key)
		DO UPDATE SET value = EXCLUDED.value
	`, pc.isolateID, name, jsonValue)
	if err != nil {
		panic(
			fmt.Sprintf(
				"error storing context var %s for isolate %d: %v",
				name,
				pc.isolateID,
				err,
			),
		)
	}
}

func (pc *PostgresContext) GetVar(name string) any {
	if value, exists := pc.cache[name]; exists {
		return value
	}

	conn, err := pc.pool.Acquire(context.Background())
	if err != nil {
		panic(fmt.Sprintf("error acquiring connection from pool: %v", err))
	}
	defer conn.Release()

	var jsonValue []byte
	err = conn.QueryRow(context.Background(), `
		SELECT value
		FROM isolate_context
		WHERE isolate_id = $1 AND key = $2
	`, pc.isolateID, name).Scan(&jsonValue)
	if err != nil {
		panic(
			fmt.Sprintf(
				"error getting context var %s for isolate %d: %v",
				name,
				pc.isolateID,
				err,
			),
		)
	}

	var value any
	err = json.Unmarshal(jsonValue, &value)
	if err != nil {
		panic(fmt.Sprintf("error unmarshaling value for key %s: %v", name, err))
	}

	pc.cache[name] = value

	return value
}

func (pc *PostgresContext) CreateChannel(args ...any) string {
	// TODO: implement channels
	panic("channels are not implemented")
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

func NewPostgres(
	dburl string,
	addr string,
	testing bool,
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

func status(await []dupher.Event, isolate_err error) string {
	if len(await) > 0 {
		return "awaiting"
	}

	if isolate_err != nil {
		return "error"
	}

	return "done"
}

func (p Postgres) create(
	pc int,
	tick int,
	await []dupher.Event,
	done bool,
	isolate_err error,
	name string,
	id uint,
) (bool, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return false, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	err = conn.QueryRow(context.Background(), `
		INSERT INTO isolates
			(id, name, pc, tick, await, status, error, subscribed, subscribing, attempt)
		SELECT
			$1, $2, $3, $4, $5, $6, $7,
			ARRAY_FILL(false, ARRAY[COALESCE(array_length($5, 1), 0)])::BOOLEAN[],
			ARRAY_FILL(false, ARRAY[COALESCE(array_length($5, 1), 0)])::BOOLEAN[],
			ARRAY_FILL(0, ARRAY[COALESCE(array_length($5, 1), 0)])::INT[]
		WHERE
			$4 >= 0
			AND (
				($6 IN ('done', 'error') AND $5 IS NULL) OR
				($6 = 'awaiting')
			)
			AND (
				($6 IN ('awaiting', 'done') AND $7 IS NULL) OR
				($6 = 'error')
			)
		RETURNING id, name, pc, tick, status;
	`, id, name, pc, tick, await, status(await, isolate_err), isolate_err).Scan()

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return true, nil
		}

		return false, &dupher.PlatformError{
			Message: fmt.Sprintf("error creating isolate %d", id),
			Err:     err,
		}
	}

	return false, nil
}

func (p Postgres) update(
	pc int,
	curr_tick int,
	next_tick int,
	await []dupher.Event,
	done bool,
	isolate_err error,
	id uint,
) error {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	err = conn.QueryRow(context.Background(), `
		UPDATE isolates
		SET
			pc = $4,
			tick = $3,
			await = $5,
			status = $6,
			error = $7,
			subscribed = ARRAY_FILL(false, ARRAY[COALESCE(array_length($5, 1), 0)])::BOOLEAN[],
			subscribing = ARRAY_FILL(false, ARRAY[COALESCE(array_length($5, 1), 0)])::BOOLEAN[],
			attempt = ARRAY_FILL(0, ARRAY[COALESCE(array_length($5, 1), 0)])::INT[],
			updated_at = NOW()
		WHERE id = $1
			AND tick = $2
			AND $3 > $2
			AND status = 'awaiting'
			AND $6 IN ('awaiting', 'done', 'error')
			AND (
				($6 IN ('done', 'error') AND $5 IS NULL) OR
				($6 = 'awaiting')
			)
			AND (
				($6 IN ('awaiting', 'done') AND $7 IS NULL) OR
				($6 = 'error')
			)
		RETURNING id, name, pc, tick, status;
	`, id, curr_tick, next_tick, pc, await, status(await, isolate_err), isolate_err).Scan()

	if err != nil {
		return &dupher.PlatformError{
			Message: fmt.Sprintf("error updating isolate %d", id),
			Err:     err,
		}
	}

	return nil
}

func (p Postgres) read(id uint) (int, int, string, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, 0, "", &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	var pc, tick int
	var name string

	err = conn.QueryRow(context.Background(), `
		SELECT pc, tick, name
		FROM isolates
		WHERE id = $1
	`, id).Scan(&pc, &tick, &name)

	if err != nil {
		return 0, 0, "", &dupher.PlatformError{
			Message: fmt.Sprintf("error reading isolate %d", id),
			Err:     err,
		}
	}

	return pc, tick, name, nil
}

func (p Postgres) context(id *uint) (dupher.Context, uint, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return nil, 0, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	if id == nil {
		var newID uint
		err := conn.QueryRow(context.Background(), `
			SELECT nextval('isolate_id_seq')
		`).Scan(&newID)
		if err != nil {
			return nil, 0, &dupher.PlatformError{
				Message: "error generating new isolate ID",
				Err:     err,
			}
		}

		ctx := &PostgresContext{
			isolateID: newID,
			pool:      p.pool,
			cache:     make(map[string]any),
		}

		return ctx, newID, nil
	}

	ctx := &PostgresContext{
		isolateID: *id,
		pool:      p.pool,
		cache:     make(map[string]any),
	}

	rows, err := conn.Query(context.Background(), `
		SELECT key, value
		FROM isolate_context
		WHERE isolate_id = $1
	`, *id)
	if err != nil {
		return nil, *id, &dupher.PlatformError{
			Message: fmt.Sprintf("error loading context for isolate %d", *id),
			Err:     err,
		}
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		var jsonValue []byte

		if err := rows.Scan(&key, &jsonValue); err != nil {
			log.Printf("error scanning context row for isolate %d: %v", *id, err)
			continue
		}

		var value any
		if err := json.Unmarshal(jsonValue, &value); err != nil {
			log.Printf("error unmarshaling context value for key %s: %v", key, err)
			continue
		}

		ctx.cache[key] = value
	}

	if err := rows.Err(); err != nil {
		return nil, *id, &dupher.PlatformError{
			Message: fmt.Sprintf("error iterating context rows for isolate %d", *id),
			Err:     err,
		}
	}

	return ctx, *id, nil
}

func unmarshalEvents(data []byte) ([]dupher.Event, error) {
	var rawEvents []json.RawMessage
	if err := json.Unmarshal(data, &rawEvents); err != nil {
		return nil, err
	}

	events := make([]dupher.Event, 0, len(rawEvents))

	for _, raw := range rawEvents {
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
		} else {
			var httpEvent dupher.HttpEvent
			if err := json.Unmarshal(raw, &httpEvent); err != nil {
				return nil, err
			}
			events = append(events, httpEvent)
		}
	}

	return events, nil
}

func (p Postgres) target(key string) (uint, uint, error) {
	conn, err := p.pool.Acquire(context.Background())
	if err != nil {
		return 0, 0, &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	rows, err := conn.Query(context.Background(), `
		SELECT id, await, subscribed
		FROM isolates
		WHERE status = 'awaiting'
	`)

	if err != nil {
		return 0, 0, &dupher.PlatformError{
			Message: "error querying awaiting isolates",
			Err:     err,
		}
	}
	defer rows.Close()

	for rows.Next() {
		var isolateID uint
		var awaitJSON []byte
		var subscribed []bool

		if err := rows.Scan(&isolateID, &awaitJSON, &subscribed); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		events, err := unmarshalEvents(awaitJSON)
		if err != nil {
			log.Printf(
				"error unmarshaling await array for isolate %d: %v",
				isolateID,
				err,
			)
			continue
		}

		for idx, event := range events {
			if event.Key() == key && idx < len(subscribed) && subscribed[idx] {
				return isolateID, uint(idx), nil
			}
		}
	}

	if err := rows.Err(); err != nil {
		return 0, 0, &dupher.PlatformError{
			Message: "error iterating isolate rows",
			Err:     err,
		}
	}

	return 0, 0, &dupher.PlatformError{
		Message: fmt.Sprintf("no matching event found for URL: %s", key),
		Err:     nil,
	}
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

	target, index, err := p.target(requestURL)
	if err != nil {
		log.Printf("target error: %v", err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	notify := dupher.HttpEventNotify{Targ: target, Idx: index, Response: response}
	ack := func(err error) {
		if err != nil {
			log.Printf("worker error: %v", err)
		}
	}

	platformCh <- dupher.PlatformNotification{Ack: ack, Notify: notify}
	w.WriteHeader(http.StatusOK)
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
				subscribing = (
					SELECT array_agg(
						CASE
							WHEN subscribing[i] = FALSE THEN TRUE
							ELSE subscribing[i]
						END
					)
					FROM generate_subscripts(subscribing, 1) AS i
				),
				attempt = (
					SELECT array_agg(
						CASE
							WHEN subscribing[i] = FALSE THEN attempt[i] + 1
							ELSE attempt[i]
						END
					)
					FROM generate_subscripts(subscribing, 1) AS i
				)
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND false = ANY(subscribing)
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			)
			RETURNING id, await, subscribing
		`, p.limit)
		if err != nil {
			log.Printf("error claiming isolates: %v", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id uint
			var awaitJSON []byte
			var subscribing []bool

			if err := rows.Scan(&id, &awaitJSON, &subscribing); err != nil {
				log.Printf("error scanning isolate row: %v", err)
				continue
			}

			events, err := unmarshalEvents(awaitJSON)
			if err != nil {
				log.Printf("error unmarshaling await array for isolate %d: %v", id, err)
				continue
			}

			for idx, sub := range subscribing {
				if sub && idx < len(events) {
					log.Printf("event %d: %s", idx, events[idx].Key())

					_, err := conn.Exec(context.Background(), `
						UPDATE isolates
						SET subscribing[$2] = FALSE
						WHERE id = $1
					`, id, idx+1)
					if err != nil {
						log.Printf("error resetting subscribing for isolate %d index %d: %v", id, idx, err)
					}
				}
			}
		}

		if err := rows.Err(); err != nil {
			log.Printf("error iterating isolate rows: %v", err)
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

	for range parallelism {
		go poller(p, shutdownCtx)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.request(platformCh, w, r)
	})

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}

	go server(httpServer, platformCh, shutdownCtx)

	return platformCh, nil
}
