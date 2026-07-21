package whatsapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"godb/github.com/config"
)

type Client struct {
	baseURL       string
	phoneNumberId string
	accessToken   string
	httpClient    *http.Client
}

func NewClient(cfg *config.WhatsAppConfig) *Client {
	return &Client{
		baseURL:       cfg.BaseURL,
		phoneNumberId: cfg.PhoneNumberId,
		accessToken:   cfg.AccessToken,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

type ListRow struct {
	Id    string
	Title string
}

type listMessagePayload struct {
	MessagingProduct string          `json:"messaging_product"`
	RecipientType    string          `json:"recipient_type"`
	To               string          `json:"to"`
	Type             string          `json:"type"`
	Interactive      interactiveList `json:"interactive"`
}

type interactiveList struct {
	Type   string     `json:"type"`
	Body   textBody   `json:"body"`
	Action listAction `json:"action"`
}

type textBody struct {
	Text string `json:"text"`
}

type listAction struct {
	Button   string        `json:"button"`
	Sections []listSection `json:"sections"`
}

type listSection struct {
	Title string           `json:"title"`
	Rows  []listRowPayload `json:"rows"`
}

type listRowPayload struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

func (c *Client) SendListMessage(to string, bodyText string, buttonLabel string, sectionTitle string, rows []ListRow) error {

	rowPayloads := make([]listRowPayload, 0, len(rows))
	for _, r := range rows {
		rowPayloads = append(rowPayloads, listRowPayload{Id: r.Id, Title: r.Title})
	}

	payload := listMessagePayload{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "interactive",
		Interactive: interactiveList{
			Type: "list",
			Body: textBody{Text: bodyText},
			Action: listAction{
				Button: buttonLabel,
				Sections: []listSection{
					{Title: sectionTitle, Rows: rowPayloads},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/%s/messages", c.baseURL, c.phoneNumberId)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("whatsapp API returned status %d", resp.StatusCode)
	}

	return nil
}
