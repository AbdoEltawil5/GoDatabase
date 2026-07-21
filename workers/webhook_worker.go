package workers

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/lib/pq"

	"godb/github.com/db"
	"godb/github.com/models"
	"godb/github.com/redis"
	"godb/github.com/services/outbox"
)

type WebhookWorker struct {
	PollInterval time.Duration
	BatchSize    int
}

func NewWebhookWorker() *WebhookWorker {
	return &WebhookWorker{
		PollInterval: 2 * time.Second,
		BatchSize:    10,
	}
}

func (w *WebhookWorker) Run(ctx context.Context) {

	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				log.Println("webhook worker: batch error:", err)
			}
		}
	}
}

type claimedEvent struct {
	Id      int64
	Payload []byte
}

func (w *WebhookWorker) processBatch(ctx context.Context) error {

	tx, err := db.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, payload
		FROM webhook_events
		WHERE status = 'pending'
		ORDER BY received_at
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`, w.BatchSize)
	if err != nil {
		return err
	}

	var events []claimedEvent
	for rows.Next() {
		var e claimedEvent
		if err := rows.Scan(&e.Id, &e.Payload); err != nil {
			rows.Close()
			return err
		}
		events = append(events, e)
	}
	rows.Close()

	if len(events) == 0 {
		return tx.Commit()
	}

	ids := make([]int64, len(events))
	for i, e := range events {
		ids[i] = e.Id
	}

	if _, err := tx.ExecContext(ctx, `UPDATE webhook_events SET status = 'processing' WHERE id = ANY($1)`, pq.Array(ids)); err != nil {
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

func (w *WebhookWorker) handle(ctx context.Context, e claimedEvent) {

	if err := processPayload(e.Payload); err != nil {
		db.Db.ExecContext(ctx, `UPDATE webhook_events SET status = 'pending', attempts = attempts + 1, last_error = $1 WHERE id = $2`, err.Error(), e.Id)
		return
	}

	db.Db.ExecContext(ctx, `UPDATE webhook_events SET status = 'done', processed_at = now() WHERE id = $1`, e.Id)
}

type WhatsAppWebhookPayload struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

type Entry struct {
	Id      string   `json:"id"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Value Value  `json:"value"`
	Field string `json:"field"`
}

type Value struct {
	MessagingProduct string    `json:"messaging_product"`
	Contacts         []Contact `json:"contacts"`
	Messages         []Message `json:"messages"`
}

type Contact struct {
	WaId    string `json:"wa_id"`
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
}

type Message struct {
	From      string `json:"from"`
	Id        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Text      *struct {
		Body string `json:"body"`
	} `json:"text,omitempty"`
}

func processPayload(payload []byte) error {

	var webhookPayload WhatsAppWebhookPayload

	if err := json.Unmarshal(payload, &webhookPayload); err != nil {
		return err
	}

	var waIds []string

	for _, entry := range webhookPayload.Entry {
		for _, change := range entry.Changes {
			for _, contact := range change.Value.Contacts {
				waIds = append(waIds, contact.WaId)
				log.Println("contact phone:", contact.WaId, "name:", contact.Profile.Name)
			}
			for _, msg := range change.Value.Messages {
				log.Println("from:", msg.From, "type:", msg.Type)
			}
		}
	}

	log.Println("processed webhook payload, wa_ids:", waIds)

	if len(waIds) == 0 {
		return nil
	}

	conversationId := "conversation:" + waIds[0]

	wasSet, err := redis.Rdb.SetNX(context.Background(), "users:"+waIds[0], conversationId, 0).Result()
	if err != nil {
		return err
	}

	if wasSet {
		log.Println("new conversation created for user:", waIds[0], "conversation id:", conversationId)

		if err := raiseFirstConversationEvent(waIds[0], conversationId); err != nil {
			return err
		}

	} else {
		conversationId, err = redis.Rdb.Get(context.Background(), "users:"+waIds[0]).Result()
		if err != nil {
			return err
		}
		log.Println("conversation already exists for user:", waIds[0], "conversation id:", conversationId)
	}

	return nil
}

func raiseFirstConversationEvent(waId string, conversationId string) error {

	payload, err := json.Marshal(map[string]string{
		"wa_id":           waId,
		"conversation_id": conversationId,
	})
	if err != nil {
		return err
	}

	event := models.NewOutboxEvent("FirstConversation", payload)

	tx, err := db.Db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := outbox.Insert(tx, event); err != nil {
		return err
	}

	return tx.Commit()
}
