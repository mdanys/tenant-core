package repository

import (
	"context"
	"database/sql"
)

type txContextKey string

const sqlTxContextKey txContextKey = "sql_tx"

type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type SQLTxManager struct {
	db *sql.DB
}

func NewSQLTxManager(db *sql.DB) *SQLTxManager {
	return &SQLTxManager{db: db}
}

func (m *SQLTxManager) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}

	txCtx := context.WithValue(ctx, sqlTxContextKey, tx)
	if err := fn(txCtx); err != nil {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil {
			return rollbackErr
		}
		return err
	}

	return tx.Commit()
}

type baseRepo struct {
	db *sql.DB
}

func (r baseRepo) querier(ctx context.Context) dbtx {
	if tx, ok := ctx.Value(sqlTxContextKey).(*sql.Tx); ok {
		return tx
	}
	return r.db
}
