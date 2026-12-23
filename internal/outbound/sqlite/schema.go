package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed schema.sql
var schema string

//go:embed upgrade_11.sql
var upgradeTo11 string

const schemaVersion = 11

func (s *Store) prepareSchema(ctx context.Context) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		switch version {
		case schemaVersion:
			return nil
		case 0:
			return apply(ctx, tx, schema)
		case 10:
			return apply(ctx, tx, upgradeTo11)
		}
		return fmt.Errorf("the database has schema version %d and this program needs %d", version, schemaVersion)
	})
}

func apply(ctx context.Context, tx *sql.Tx, script string) error {
	_, err := tx.ExecContext(ctx, script+fmt.Sprintf("PRAGMA user_version = %d;", schemaVersion))
	return err
}
