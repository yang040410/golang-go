package logmonitor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDiscordDispatcherSendsEmbedPayload(t *testing.T) {
	var payload DiscordWebhookPayload
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", request.Method)
		}
		if contentType := request.Header.Get("Content-Type"); contentType != "application/json" {
			t.Fatalf("Content-Type = %q, want application/json", contentType)
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	dispatcher := NewDiscordDispatcher(server.URL, server.Client(), nil)
	entry := LogEntry{
		IP:         "127.0.0.1",
		Timestamp:  time.Date(2023, 10, 10, 13, 55, 36, 0, time.UTC),
		Method:     "POST",
		Path:       "/api/v1/payment",
		StatusCode: 502,
		UserAgent:  "Mozilla/5.0",
		Raw:        `127.0.0.1 - - [10/Oct/2023:13:55:36 +0000] "POST /api/v1/payment HTTP/1.1" 502 150 "-" "Mozilla/5.0"`,
	}

	if err := dispatcher.Dispatch(context.Background(), entry); err != nil {
		t.Fatalf("Dispatch() error = %v", err)
	}

	if len(payload.Embeds) != 1 {
		t.Fatalf("len(payload.Embeds) = %d, want 1", len(payload.Embeds))
	}
	fields := payload.Embeds[0].Fields
	assertField(t, fields, "Status Code", "502 Bad Gateway")
	assertField(t, fields, "Request", "POST /api/v1/payment")
	assertField(t, fields, "Client IP", "127.0.0.1")
	assertField(t, fields, "Timestamp", "2023-10-10T13:55:36Z")
}

func TestDiscordDispatcherReturnsErrorForFailedWebhook(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Error(writer, "rate limited", http.StatusTooManyRequests)
	}))
	defer server.Close()

	dispatcher := NewDiscordDispatcher(server.URL, server.Client(), nil)
	err := dispatcher.Dispatch(context.Background(), LogEntry{StatusCode: 500, Timestamp: time.Now(), Raw: "raw"})
	if err == nil {
		t.Fatal("Dispatch() error = nil, want error")
	}
}

func assertField(t *testing.T, fields []DiscordField, name string, value string) {
	t.Helper()

	for _, field := range fields {
		if field.Name == name {
			if field.Value != value {
				t.Fatalf("field %q = %q, want %q", name, field.Value, value)
			}
			return
		}
	}
	t.Fatalf("field %q not found", name)
}
