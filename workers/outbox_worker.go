package workers

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/lib/pq"

	"godb/github.com/db"
	"godb/github.com/whatsapp"
)

var WaClient *whatsapp.Client

type OutboxWorker struct {
	PollInterval time.Duration
	BatchSize    int
}

func NewOutboxWorker() *OutboxWorker {
	return &OutboxWorker{
		PollInterval: 2 * time.Second,
		BatchSize:    10,
	}
}

func (w *OutboxWorker) Run(ctx context.Context) {

	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				log.Println("outbox worker: batch error:", err)
			}
		}
	}
}

type claimedOutboxEvent struct {
	Id        string
	EventType string
	Payload   []byte
}

func (w *OutboxWorker) processBatch(ctx context.Context) error {

	tx, err := db.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, event_type, payload
		FROM outbox_events
		WHERE status = 'pending' AND event_type = 'FirstConversation'
		ORDER BY created_at
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`, w.BatchSize)
	if err != nil {
		return err
	}

	var events []claimedOutboxEvent
	for rows.Next() {
		var e claimedOutboxEvent
		if err := rows.Scan(&e.Id, &e.EventType, &e.Payload); err != nil {
			rows.Close()
			return err
		}
		events = append(events, e)
	}
	rows.Close()

	if len(events) == 0 {
		return tx.Commit()
	}

	ids := make([]string, len(events))
	for i, e := range events {
		ids[i] = e.Id
	}

	if _, err := tx.ExecContext(ctx, `UPDATE outbox_events SET status = 'processing' WHERE id = ANY($1::uuid[])`, pq.Array(ids)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	for _, e := range events {
		w.handle(ctx, e)
	}

	return nil
}

func (w *OutboxWorker) handle(ctx context.Context, e claimedOutboxEvent) {

	if err := publish(e); err != nil {
		db.Db.ExecContext(ctx, `UPDATE outbox_events SET status = 'pending', attempts = attempts + 1, last_error = $1 WHERE id = $2`, err.Error(), e.Id)
		return
	}

	db.Db.ExecContext(ctx, `UPDATE outbox_events SET status = 'published', published_at = now() WHERE id = $1`, e.Id)
}

func publish(e claimedOutboxEvent) error {

	switch e.EventType {
	case "FirstConversation":
		return publishFirstConversation(e)
	default:
		log.Println("publishing outbox event:", e.EventType, "payload:", string(e.Payload))
		return nil
	}
}

type firstConversationPayload struct {
	WaId           string `json:"wa_id"`
	ConversationId string `json:"conversation_id"`
}

func publishFirstConversation(e claimedOutboxEvent) error {

	var data firstConversationPayload
	if err := json.Unmarshal(e.Payload, &data); err != nil {
		return err
	}

	rows, err := db.Db.Query(`
		SELECT id, message_ar
		FROM faq_nodes
		WHERE parent_id IS NULL AND is_active = true
		ORDER BY display_order
		LIMIT 10
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var listRows []whatsapp.ListRow
	for rows.Next() {
		var id, messageAr string
		if err := rows.Scan(&id, &messageAr); err != nil {
			return err
		}
		listRows = append(listRows, whatsapp.ListRow{Id: id, Title: messageAr})
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if len(listRows) == 0 {
		log.Println("no root faq_nodes found, skipping first conversation message for", data.WaId)
		return nil
	}

	return WaClient.SendListMessage(data.WaId, "ازاي نقدر نساعدك؟", "اختار", "الأقسام", listRows)
}
