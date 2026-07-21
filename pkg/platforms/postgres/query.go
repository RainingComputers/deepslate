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

func fetchOneByteSliceArray(
	pool *pgxpool.Pool, query string, args ...any,
) ([][]byte, error) {
	return withPool(pool, func(conn *pgxpool.Conn) ([][]byte, error) {
		var result [][]byte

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

func withTxn[T any](pool *pgxpool.Pool, fn func(pgx.Tx) (T, error)) (T, pgx.Tx, error) {
	pgTxn, err := pool.Begin(context.Background())
	if err != nil {
		var zero T
		return zero, nil, err
	}

	result, err := fn(pgTxn)
	if err != nil {
		pgTxn.Rollback(context.Background())
		var zero T
		return zero, nil, err
	}

	return result, pgTxn, nil
}

func updateAndFetchOneTxn[T any](
	pool *pgxpool.Pool,
	query string,
	rowFunc func(pgx.CollectableRow) (T, error),
	args ...any,
) (T, pgx.Tx, error) {
	return withTxn(pool, func(tx pgx.Tx) (T, error) {
		rows, err := tx.Query(context.Background(), query, args...)
		if err != nil {
			var zero T
			return zero, err
		}
		defer rows.Close()

		return pgx.CollectOneRow(rows, rowFunc)
	})
}

func updateWithTxn(pgTxn pgx.Tx, query string, args ...any) error {
	_, err := pgTxn.Exec(context.Background(), query, args...)
	return err
}

func updateAndFetchOneWithTxn[T any](
	pgTxn pgx.Tx,
	query string,
	rowFunc func(pgx.CollectableRow) (T, error),
	args ...any,
) (T, error) {
	rows, err := pgTxn.Query(context.Background(), query, args...)
	if err != nil {
		var zero T
		return zero, err
	}
	defer rows.Close()

	return pgx.CollectOneRow(rows, rowFunc)
}
