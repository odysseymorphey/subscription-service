package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upAddQuestionsTable, downAddQuestionsTable)
}

func upAddQuestionsTable(ctx context.Context, tx *sql.Tx) error {
	const questionsQuery = `
		create table if not exists subscriptions
		(
			id bigserial primary key,
			service_name varchar(64),
			price int,
			user_id uuid,
			start_date varchar(64),
			end_date varchar(64)
		);
	`

	_, err := tx.ExecContext(ctx, questionsQuery)
	if err != nil {
		return err
	}

	return nil
}

func downAddQuestionsTable(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "DROP TABLE subscriptions;")
	if err != nil {
		return err
	}

	return nil
}
