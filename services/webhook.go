package services

import (
	"godb/github.com/db"
	"godb/github.com/models"
)

func CreateWebhookEvent(payload []byte) error {

	webhookEvent := models.NewIncomingWebhook(payload)

	query := `INSERT INTO webhook_events (payload, received_at, status, attempts)
	          VALUES ($1, $2, $3, $4) RETURNING id`

	return db.Db.QueryRow(
		query,
		webhookEvent.Payload,
		webhookEvent.ReceivedAt,
		webhookEvent.Status,
		webhookEvent.Attempts,
	).Scan(&webhookEvent.Id)
}
