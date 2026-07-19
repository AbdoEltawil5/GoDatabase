package webhook

import (
	"godb/github.com/db"
	"godb/github.com/models"
	"godb/github.com/services/outbox"
)

const EventTypeWhatsAppWebhookReceived = "WhatsAppWebhookReceived"

func CreateWebhookEvent(payload []byte) error {

	webhookEvent := models.NewIncomingWebhook(payload)
	outboxEvent := models.NewOutboxEvent(EventTypeWhatsAppWebhookReceived, payload)

	tx, err := db.Db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	insertWebhookQuery := `INSERT INTO webhook_events (payload, received_at, status, attempts)
	                       VALUES ($1, $2, $3, $4) RETURNING id`

	err = tx.QueryRow(
		insertWebhookQuery,
		webhookEvent.Payload,
		webhookEvent.ReceivedAt,
		webhookEvent.Status,
		webhookEvent.Attempts,
	).Scan(&webhookEvent.Id)
	if err != nil {
		return err
	}

	if err := outbox.Insert(tx, outboxEvent); err != nil {
		return err
	}

	return tx.Commit()
}
