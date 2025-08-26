package migrate

import (
	"context"
	"embed"
	"strings"

	"paylinks/internal/storage"
)

//go:embed sql/*.sql
var fs embed.FS

func Up(ctx context.Context, db *storage.DB) error {
	b, err := fs.ReadFile("sql/001_init.sql")
	if err != nil {
		return err
	}
	queries := strings.Split(string(b), "----")
	for _, q := range queries {
		q = strings.TrimSpace(q)
		if q == "" {
			continue
		}
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
