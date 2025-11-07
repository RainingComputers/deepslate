package platforms

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	dupher "github.com/RainingComputers/dupher/pkg"
)

type HandleFunc func(id string)

type PostgresTimers struct {
	pool      *pgxpool.Pool
	frequency uint
	limit     uint
}

func (t PostgresTimers) Create(id string, expire uint) error {
	conn, err := t.pool.Acquire(context.Background())
	if err != nil {
		return &dupher.PlatformError{
			Message: "error acquiring connection from pool",
			Err:     err,
		}
	}
	defer conn.Release()

	_, err = conn.Exec(context.Background(), `
		INSERT INTO timers (id, expire, fired)
		VALUES ($1, $2, false)
	`, id, expire)
	if err != nil {
		return &dupher.PlatformError{
			Message: "error creating timer",
			Err:     err,
		}
	}

	return nil
}

func pollTimers(t PostgresTimers, handler HandleFunc, shutdownCtx context.Context) {
	main := func() {
		conn, err := t.pool.Acquire(context.Background())
		if err != nil {
			log.Printf("error acquiring connection for timer poller, retrying: %v", err)
			return
		}
		defer conn.Release()

		currentTime := time.Now().UnixMilli()

		rows, err := conn.Query(context.Background(), `
			UPDATE timers
			SET fired = true
			WHERE id IN (
				SELECT id FROM timers
				WHERE fired = false
					AND expire <= $1
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id
		`, currentTime, t.limit)
		if err != nil {
			log.Printf("error claiming timers: %v", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				log.Printf("error scanning timer row: %v", err)
				continue
			}

			handler(id)
		}

		if err := rows.Err(); err != nil {
			log.Printf("error iterating timer rows: %v", err)
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("timer poller goroutine shutting down")
			return
		default:
		}

		main()

		time.Sleep(time.Duration(t.frequency) * time.Millisecond)
	}
}

func (t PostgresTimers) Listen(
	parallelism uint,
	shutdownCtx context.Context,
	handler HandleFunc,
) {
	for range parallelism {
		go pollTimers(t, handler, shutdownCtx)
	}
}
