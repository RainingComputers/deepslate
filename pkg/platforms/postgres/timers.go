package postgres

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

func expire(t PostgresTimers) ([]string, error) {
	conn, err := t.pool.Acquire(context.Background())
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	currentTime := time.Now().UnixMilli()

	rows, err := conn.Query(context.Background(), `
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
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			log.Printf("error scanning timer row: %v", err)
			continue
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

func timers(t PostgresTimers, handler HandleFunc, shutdownCtx context.Context) {
	main := func() {
		ids, err := expire(t)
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
