package db_postgres

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"
)

type Transaction struct {
	db *sqlx.DB
}

func (t *Transaction) Wrap(ctx context.Context, sqlFn func(context.Context) error) error {
	tx, err := t.db.Begin()
	if err != nil {
		return fmt.Errorf("cant create transaction: %w", err)
	}

	ctx = context.WithValue(ctx, "tx", tx)

	if err = sqlFn(ctx); err != nil {
		_ = tx.Rollback() //rollback all sql commands
		return fmt.Errorf("error from wrapped tx: %w", err)
	}

	return tx.Commit()
}

type TransactionParams struct {
	Db *sqlx.DB
}

func NewTransaction(params TransactionParams) *Transaction {
	return &Transaction{
		db: params.Db,
	}
}
