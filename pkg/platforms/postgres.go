package platforms

import (
	"context"
	"embed"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	"github.com/jackc/pgx/v5"

	dupher "github.com/RainingComputers/dupher/pkg"
)

//go:embed migrations/postgres/*.sql
var fs embed.FS

type Postgres struct {
	dbconn *pgx.Conn
	addr   string
}

func runMigrations(dburl string) error {
	u, err := url.Parse(dburl)
	if err != nil {
		return err
	}

	db := dbmate.New(u)
	db.FS = fs

	err = db.CreateAndMigrate()
	if err != nil {
		return err
	}

	return nil
}

func NewPostgres(dburl string, addr string) (Postgres, error) {
	// TODO: wrap error as platform error

	dbconn, err := pgx.Connect(context.Background(), dburl)
	if err != nil {
		return Postgres{}, err
	}

	err = runMigrations(dburl)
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
) error {
	// TODO: already exists error, wrap error as platform error

	return p.dbconn.QueryRow(context.Background(), `
		INSERT INTO interpreter_state 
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
	// TODO: handle errors, wrap error as platform error

	return p.dbconn.QueryRow(context.Background(), `
		UPDATE interpreter_state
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
}

func (p Postgres) target(key string) (uint, uint) {
	// TODO: handle errors, wrap error as platform error
	panic("TODO: not implemented")
}

func (p Postgres) listen(
	parallelism uint,
) (chan dupher.PlatformNotification, error) {
	platformCh := make(chan dupher.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response, err := io.ReadAll(r.Body)
		if err != nil {
			log.Println("request read error: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer r.Body.Close()

		target, index := p.target(r.URL.RawPath)
		notify := dupher.HttpEventNotify{Targ: target, Idx: index, Response: response}
		ack := func(err error) { log.Println("worker error: %s", err) }

		platformCh <- dupher.PlatformNotification{Ack: ack, Notify: notify}
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("starting server on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")

	return platformCh, nil
}
