package storage

import (
	"context"

	"paylinks/internal/domain"
	"github.com/google/uuid"
)

func CreateAccount(ctx context.Context, db *DB, a *domain.Account) error {
	_, err := db.Exec(ctx, `INSERT INTO accounts(id,name,currency) VALUES($1,$2,$3)`, a.ID, a.Name, a.Currency)
	return err
}

func GetBalance(ctx context.Context, db *DB, accountID uuid.UUID) (int64, string, error) {
	var bal int64
	var cur string
	err := db.QueryRow(ctx, `SELECT COALESCE(SUM(amount),0), (SELECT currency FROM accounts WHERE id=$1) FROM entries WHERE account_id=$1`, accountID).Scan(&bal, &cur)
	return bal, cur, err
}
