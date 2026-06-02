package logmonitor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

const discordErrorColor = 15158332

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type DiscordDispatcher struct {
	webhookURL string
	client     HTTPDoer
	logger     *log.Logger
}

type DiscordWebhookPayload struct {
	Embeds []DiscordEmbed `json:"embeds"`
}

type DiscordEmbed struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Color       int            `json:"color"`
	Fields      []DiscordField `json:"fields"`
}

type DiscordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

func NewDiscordDispatcher(webhookURL string, client HTTPDoer, logger *log.Logger) *DiscordDispatcher {
	if client == nil {
		client = http.DefaultClient
	}
	return &DiscordDispatcher{
		webhookURL: webhookURL,
		client:     client,
		logger:     logger,
	}
}

func (dispatcher *DiscordDispatcher) Dispatch(ctx context.Context, entry LogEntry) error {
	payload := BuildDiscordPayload(entry)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode discord payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, dispatcher.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create discord request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "nginx-log-monitor/1.0")

	response, err := dispatcher.client.Do(request)
	if err != nil {
		return fmt.Errorf("send discord webhook: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return fmt.Errorf("discord webhook returned %s: %s", response.Status, string(responseBody))
	}

	return nil
}

func BuildDiscordPayload(entry LogEntry) DiscordWebhookPayload {
	status := strconv.Itoa(entry.StatusCode)
	if text := http.StatusText(entry.StatusCode); text != "" {
		status += " " + text
	}

	methodAndPath := stringsWithFallback(entry.Method+" "+entry.Path, entry.Raw)

	return DiscordWebhookPayload{
		Embeds: []DiscordEmbed{
			{
				Title:       "Nginx 5xx error detected",
				Description: "A server error was observed in the Nginx access log.",
				Color:       discordErrorColor,
				Fields: []DiscordField{
					{Name: "Status Code", Value: status, Inline: true},
					{Name: "Request", Value: methodAndPath, Inline: true},
					{Name: "Client IP", Value: stringsWithFallback(entry.IP, "unknown"), Inline: true},
					{Name: "Timestamp", Value: entry.Timestamp.Format(time.RFC3339), Inline: true},
					{Name: "User Agent", Value: stringsWithFallback(entry.UserAgent, "unknown"), Inline: false},
					{Name: "Raw Log", Value: trimForDiscord(entry.Raw), Inline: false},
				},
			},
		},
	}
}

func stringsWithFallback(value string, fallback string) string {
	if value == "" || value == " " {
		return fallback
	}
	return value
}

func trimForDiscord(value string) string {
	const limit = 1000
	if len(value) <= limit {
		return value
	}
	return value[:limit-3] + "..."
}
