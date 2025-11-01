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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	dupher "github.com/RainingComputers/dupher/pkg"
)

//go:embed migrations/postgres/*.sql
var fs embed.FS

type Postgres struct {
	dbconn *pgx.Conn
	addr   string
}

type PostgresContext struct {
	isolateID uint
	dbconn    *pgx.Conn
	cache     map[string]any
}

func (pc *PostgresContext) SetVar(name string, value any) {
	pc.cache[name] = value

	jsonValue, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("error marshaling value for key %s: %v", name, err))
	}

	_, err = pc.dbconn.Exec(context.Background(), `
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

	var jsonValue []byte
	err := pc.dbconn.QueryRow(context.Background(), `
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

func NewPostgres(dburl string, addr string, testing bool) (Postgres, error) {
	dbconn, err := pgx.Connect(context.Background(), dburl)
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

	return Postgres{dbconn: dbconn, addr: addr}, nil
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
	err := p.dbconn.QueryRow(context.Background(), `
		INSERT INTO isolates
			(id, name, pc, tick, await, status, error, published)
		SELECT
			$1, $2, $3, $4, $5, $6, $7, FALSE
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
	err := p.dbconn.QueryRow(context.Background(), `
		UPDATE isolates
		SET
			pc = $4,
			tick = $3,
			await = $5,
			status = $6,
			error = $7,
			published = FALSE,
			updated_at = NOW()
		WHERE id = $1
			AND tick = $2
			AND published = TRUE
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
	var pc, tick int
	var name string

	err := p.dbconn.QueryRow(context.Background(), `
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
	if id == nil {
		var newID uint
		err := p.dbconn.QueryRow(context.Background(), `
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
			dbconn:    p.dbconn,
			cache:     make(map[string]any),
		}

		return ctx, newID, nil
	}

	ctx := &PostgresContext{
		isolateID: *id,
		dbconn:    p.dbconn,
		cache:     make(map[string]any),
	}

	rows, err := p.dbconn.Query(context.Background(), `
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

func (p Postgres) target(key string) (uint, uint, error) {
	rows, err := p.dbconn.Query(context.Background(), `
		SELECT id, await
		FROM isolates
		WHERE status = 'awaiting' AND published = FALSE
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

		if err := rows.Scan(&isolateID, &awaitJSON); err != nil {
			log.Printf("error scanning isolate row: %v", err)
			continue
		}

		var events []map[string]any
		if err := json.Unmarshal(awaitJSON, &events); err != nil {
			log.Printf(
				"error unmarshaling await array for isolate %d: %v",
				isolateID,
				err,
			)
			continue
		}

		for idx, event := range events {
			if eventURL, ok := event["url"].(string); ok {
				if eventURL == key {
					return isolateID, uint(idx), nil
				}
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

func (p Postgres) listen(
	parallelism uint,
	shutdownCtx context.Context,
) (chan dupher.PlatformNotification, error) {
	platformCh := make(chan dupher.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.request(platformCh, w, r)
	})

	server := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}

	go func() {
		log.Printf("starting server on %s", p.addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	go func() {
		<-shutdownCtx.Done()

		log.Println("shutting down server")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("server shutdown failed: %v", err)
		} else {
			log.Println("server stopped")
		}

		close(platformCh)
	}()

	return platformCh, nil
}
