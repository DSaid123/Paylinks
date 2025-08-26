package storage

import (
	"context"
	"errors"

	"paylinks/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func InsertTransaction(ctx context.Context, db *DB, t *domain.Transaction) error {
	return db.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO transactions(id, description) VALUES($1,$2)`, t.ID, t.Description); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for _, e := range t.Entries {
			batch.Queue(`INSERT INTO entries(tx_id, account_id, amount, currency) VALUES($1,$2,$3,$4)`, t.ID, e.AccountID, e.Amount, e.Currency)
		}
		br := tx.SendBatch(ctx, batch)
		defer br.Close()
		if _, err := br.Exec(); err != nil {
			return err
		}
		for range t.Entries[1:] {
			if _, err := br.Exec(); err != nil {
				return err
			}
		}
		return nil
	})
}

func EnsureIdempotency(ctx context.Context, db *DB, key string, txID uuid.UUID) (uuid.UUID, error) {
	var existing uuid.UUID
	err := db.QueryRow(ctx, `SELECT tx_id FROM idempotency_keys WHERE key=$1`, key).Scan(&existing)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	_, err = db.Exec(ctx, `INSERT INTO idempotency_keys(key, tx_id) VALUES($1,$2)`, key, txID)
	if err != nil {
		err2 := db.QueryRow(ctx, `SELECT tx_id FROM idempotency_keys WHERE key=$1`, key).Scan(&existing)
		if err2 == nil {
			return existing, nil
		}
		return uuid.Nil, err
	}
	return txID, nil
}

func GetTransaction(ctx context.Context, db *DB, id uuid.UUID) (*domain.Transaction, error) {
	var t domain.Transaction
	t.ID = id
	rows, err := db.Query(ctx, `SELECT account_id, amount, currency FROM entries WHERE tx_id=$1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(&e.AccountID, &e.Amount, &e.Currency); err != nil {
			return nil, err
		}
		t.Entries = append(t.Entries, e)
	}
	return &t, nil
}
