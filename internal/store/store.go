package store

import (
    "context"
    "database/sql"
    "fmt"
    _ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDB(conn string) (*sql.DB, error) {
    db, err := sql.Open("pgx", conn)
    if err != nil {
        return nil, fmt.Errorf("open db: %w", err)
    }
    if err = db.PingContext(context.Background()); err != nil {
        return nil, fmt.Errorf("ping db: %w", err)
    }
    return db, nil
}
