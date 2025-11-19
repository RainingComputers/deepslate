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

func fetchOneUintBool(
	pool *pgxpool.Pool,
	query string,
	args ...any,
) (uint, bool, error) {
	type uintBoolPair struct {
		id     uint
		exists bool
	}

	result, err := withPool(pool, func(conn *pgxpool.Conn) (uintBoolPair, error) {
		var id uint
		var exists bool

		err := conn.QueryRow(context.Background(), query, args...).Scan(&id, &exists)
		if err != nil {
			return uintBoolPair{}, err
		}

		return uintBoolPair{id: id, exists: exists}, nil
	})

	return result.id, result.exists, err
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

func fetchManyStruct[T any](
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

func fetchManyString(pool *pgxpool.Pool, query string, args ...any) ([]string, error) {
	return withPool(pool, func(conn *pgxpool.Conn) ([]string, error) {
		rows, err := conn.Query(context.Background(), query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var results []string
		for rows.Next() {
			var result string
			if err := rows.Scan(&result); err != nil {
				return nil, err
			}
			results = append(results, result)
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}

		return results, nil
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
