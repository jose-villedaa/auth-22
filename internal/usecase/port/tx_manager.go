package port

import "context"

// TxFunc is a function that runs inside a database transaction.
type TxFunc func(ctx context.Context) error

// TxManager is a manager for database transactions.
type TxManager interface {
	// WithinTx runs a function inside a database transaction.
	WithinTx(ctx context.Context, fn TxFunc) error
}
