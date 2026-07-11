package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jose-villedaa/auth-22/internal/sqlcgen"
	"github.com/jose-villedaa/auth-22/internal/usecase/port"
)

type txKey struct{}

// TxManager implements port.TxManager. It stores the active pgx.Tx on the
// context so repositories can join the same transaction without the use
// case knowing about pgx.
type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

var _ port.TxManager = (*TxManager)(nil)

func (m *TxManager) WithinTx(ctx context.Context, fn port.TxFunc) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		// Already inside a transaction — reuse it (nested calls compose).
		return fn(ctx)
	}

	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // commit path returns; rollback is no-op after commit

	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// QueriesFrom returns a Queries bound to the transaction in ctx if one
// exists, otherwise the pool-backed base queries.
func QueriesFrom(ctx context.Context, base *sqlcgen.Queries) *sqlcgen.Queries {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return base.WithTx(tx)
	}
	return base
}
