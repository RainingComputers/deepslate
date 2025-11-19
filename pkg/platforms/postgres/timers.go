package postgres

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

type HandleFunc func(id string)

type PostgresTimers struct {
	pool      *pgxpool.Pool
	frequency uint
	limit     uint
}

func (t PostgresTimers) Create(id string, expire uint) error {
	_, err := update(t.pool, `
		INSERT INTO timers (id, expire, fired)
		VALUES ($1, $2, false)
	`, id, expire)
	if err != nil {
		return &platforms.PlatformError{
			Message: "error creating timer",
			Err:     err,
		}
	}
	return nil
}

func timers(t PostgresTimers, handler HandleFunc, shutdownCtx context.Context) {
	main := func() {
		currentTime := time.Now().UnixMilli()

		ids, err := fetchManyString(t.pool, `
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
	`, currentTime, t.limit)
		if err != nil {
			log.Printf("error expiring timers: %v", err)
			return
		}

		for _, id := range ids {
			handler(id)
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
