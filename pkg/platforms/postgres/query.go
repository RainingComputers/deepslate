package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func withPool[T any](pool *pgxpool.Pool, fn func(*pgxpool.Conn) (T, error)) (T, error) {
	conn, err := pool.Acquire(context.Background())
	if err != nil {
		var zero T
		return zero, err
	}
	defer conn.Release()

	return fn(conn)
}

func fetchOneUint(pool *pgxpool.Pool, query string, args ...any) (uint, error) {
	return withPool(pool, func(conn *pgxpool.Conn) (uint, error) {
		var result uint

		err := conn.QueryRow(context.Background(), query, args...).Scan(&result)
		if err != nil {
			return 0, err
		}

		return result, nil
	})
}

func fetchOneByteSlice(pool *pgxpool.Pool, query string, args ...any) ([]byte, error) {
	return withPool(pool, func(conn *pgxpool.Conn) ([]byte, error) {
		var result []byte

		err := conn.QueryRow(context.Background(), query, args...).Scan(&result)
		if err != nil {
			return nil, err
		}

		return result, nil
	})
}

func fetchOne[T any](
	pool *pgxpool.Pool,
	query string,
	rowFunc func(pgx.CollectableRow) (T, error),
	args ...any,
) (T, error) {
	return withPool(pool, func(conn *pgxpool.Conn) (T, error) {
		rows, err := conn.Query(context.Background(), query, args...)
		if err != nil {
			var zero T
			return zero, err
		}
		defer rows.Close()

		return pgx.CollectOneRow(rows, rowFunc)
	})
}

func fetchMany[T any](
	pool *pgxpool.Pool,
	query string,
	rowFunc func(pgx.CollectableRow) (T, error),
	args ...any,
) ([]T, error) {
	return withPool(pool, func(conn *pgxpool.Conn) ([]T, error) {
		rows, err := conn.Query(context.Background(), query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		return pgx.CollectRows(rows, rowFunc)
	})
}

func update(pool *pgxpool.Pool, query string, args ...any) (int64, error) {
	return withPool(pool, func(conn *pgxpool.Conn) (int64, error) {
		result, err := conn.Exec(context.Background(), query, args...)
		if err != nil {
			return 0, err
		}

		return result.RowsAffected(), nil
	})
}

func updateAndFetchOne[T any](
	pool *pgxpool.Pool,
	query string,
	rowFunc func(pgx.CollectableRow) (T, error),
	args ...any,
) (T, error) {
	return fetchOne(pool, query, rowFunc, args...)
}

func withMemo[K comparable, V any](memo map[K]V, key K, fn func() (V, error)) (V, error) {
	if v, ok := memo[key]; ok {
		return v, nil
	}

	v, err := fn()
	if err != nil {
		return v, err
	}

	memo[key] = v
	return v, nil
}
