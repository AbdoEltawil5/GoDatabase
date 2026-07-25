package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"godb/github.com/config"
	"godb/github.com/controllers"
	"godb/github.com/db"
	"godb/github.com/redis"
	"godb/github.com/services/faq"
	"godb/github.com/whatsapp"
	"godb/github.com/workers"
)

/*

Data model — Conversation, Message, Attachment struct+migration; fix FaqNode.ParentId type mismatch, add leaf/resolution field.
WhatsApp inbound webhook — receive raw message payload (text/list-reply/attachment).
Conversation attribution — find-or-create conversation by phone, handle stale resume.
Decision Tree engine — advance/resolve/escalate logic off FaqNode tree.
List message send — push current step's options back to customer (max 10, list-message only per Business Rule).
Free-text re-prompt — non-matching input → re-show list, never guess intent.
Resolution/escalation flagging — mark resolved + final message, or flag-for-human (flag only, no CRM action — out of scope).
Attachment storage — receive/store regardless of outcome; failure logs, doesn't block turn.
Conversation persistence — full history + outcome, every conversation.
Concurrency guard — rapid multi-message from same customer must not corrupt conversation state/ordering.

*/

func main() {

	config, err := config.Load()

	if err != nil {
		panic(err)
	}

	err = db.Init(&config.Database)

	if err != nil {
		panic(err)
	}

	err = redis.Init(&config.Redis)

	if err != nil {
		panic(err)
	}

	if err := faq.CacheFaqTree(context.Background()); err != nil {
		panic(err)
	}

	workers.WaClient = whatsapp.NewClient(&config.WhatsApp)

	go workers.NewWebhookWorker().Run(context.Background())
	go workers.NewOutboxWorker().Run(context.Background())

	router := gin.Default()
	router.POST("/webhook", controllers.WebhookHandler)

	if err := router.Run(":8000"); err != nil {
		panic(err)
	}
}
