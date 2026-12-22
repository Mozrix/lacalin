package migrations

import (
	"context"

	"go.laravel.com/db"
)

// sessionUserIDUUID stores each session's user ID as a UUID. The framework's
// default sessions table creates user_id as bigint, while this application's
// users are keyed by UUID, so the database session driver could not record who
// a session belongs to and every login failed with SQLSTATE 22P02.
func sessionUserIDUUID(ctx context.Context) error {
	dataType, err := db.SelectOne[string](ctx,
		"select data_type from information_schema.columns where table_name = ? and column_name = ?",
		"sessions", "user_id",
	)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if dataType == "uuid" {
		return nil
	}

	_, err = db.Exec(ctx, "alter table sessions alter column user_id type uuid using user_id::text::uuid")

	return err
}
