package controllers

import (
	"github.com/gin-gonic/gin"
	"godb/github.com/services/webhook"
	"io"
	"log"
	"net/http"
)

func WebhookHandler(context *gin.Context) {

	log.Println("WebhookHandler called")

	log.Println("Request Headers:", context.Request.Header)

	log.Println("Request Body:", context.Request.Body)

	body, err := io.ReadAll(context.Request.Body)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	if err := webhook.CreateWebhookEvent(body); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to store webhook event"})
		return
	}


	context.Status(http.StatusOK)
}
