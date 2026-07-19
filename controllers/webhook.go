package controllers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"godb/github.com/services"
	"fmt"
)

func WebhookHandler(context *gin.Context) {

	fmt.Println("WebhookHandler called")
	
	fmt.Println("Request Headers:", context.Request.Header)
	
	fmt.Println("Request Body:", context.Request.Body)

	body, err := io.ReadAll(context.Request.Body)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	if err := services.CreateWebhookEvent(body); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to store webhook event"})
		return
	}

	context.Status(http.StatusOK)
}
