package postgrex

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
)

// Querier supports SQL operations and statement preparation on a database or transaction.
type Querier interface {
	sqlx.ExtContext
	Preparex(query string) (*sqlx.Stmt, error)
}

// RunInTx runs fn in a transaction, committing on success and rolling back on error.
func RunInTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	err = fn(tx)
	if err == nil {
		return tx.Commit()
	}

	rollbackErr := tx.Rollback()
	if rollbackErr != nil {
		return errors.Join(err, rollbackErr)
	}

	return err
}
