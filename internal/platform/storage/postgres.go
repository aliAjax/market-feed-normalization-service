package storage

import (
	"context"
	"database/sql"
	"fmt"
)

type Postgres struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }
func (p *Postgres) Ping(ctx context.Context) error {
	if p.DB == nil {
		return fmt.Errorf("database is not configured")
	}
	return p.DB.PingContext(ctx)
}
