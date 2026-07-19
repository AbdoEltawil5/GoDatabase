package outbox

import (
	"database/sql"

	"godb/github.com/models"
)

func Insert(tx *sql.Tx, event *models.OutboxEvent) error {

	query := `INSERT INTO outbox_events (id, event_type, payload, status, attempts, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := tx.Exec(
		query,
		event.Id,
		event.EventType,
		event.Payload,
		event.Status,
		event.Attempts,
		event.CreatedAt,
	)

	return err
}
