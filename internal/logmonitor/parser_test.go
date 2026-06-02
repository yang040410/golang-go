package logmonitor

import (
	"testing"
	"time"
)

func TestParseCombinedLogLine(t *testing.T) {
	line := `127.0.0.1 - - [10/Oct/2023:13:55:36 +0000] "POST /api/v1/payment HTTP/1.1" 502 150 "-" "Mozilla/5.0"`

	entry, err := ParseCombinedLogLine(line)
	if err != nil {
		t.Fatalf("ParseCombinedLogLine() error = %v", err)
	}

	if entry.IP != "127.0.0.1" {
		t.Fatalf("IP = %q, want 127.0.0.1", entry.IP)
	}
	if entry.Method != "POST" {
		t.Fatalf("Method = %q, want POST", entry.Method)
	}
	if entry.Path != "/api/v1/payment" {
		t.Fatalf("Path = %q, want /api/v1/payment", entry.Path)
	}
	if entry.Protocol != "HTTP/1.1" {
		t.Fatalf("Protocol = %q, want HTTP/1.1", entry.Protocol)
	}
	if entry.StatusCode != 502 {
		t.Fatalf("StatusCode = %d, want 502", entry.StatusCode)
	}
	if entry.UserAgent != "Mozilla/5.0" {
		t.Fatalf("UserAgent = %q, want Mozilla/5.0", entry.UserAgent)
	}
	if !entry.Timestamp.Equal(time.Date(2023, 10, 10, 13, 55, 36, 0, time.UTC)) {
		t.Fatalf("Timestamp = %s, want 2023-10-10T13:55:36Z", entry.Timestamp)
	}
	if !entry.IsServerError() {
		t.Fatal("IsServerError() = false, want true")
	}
}

func TestParseCombinedLogLineNonServerError(t *testing.T) {
	line := `203.0.113.5 - - [10/Oct/2023:13:55:36 +0000] "GET /health HTTP/1.1" 200 12 "-" "curl/8.0"`

	entry, err := ParseCombinedLogLine(line)
	if err != nil {
		t.Fatalf("ParseCombinedLogLine() error = %v", err)
	}
	if entry.IsServerError() {
		t.Fatal("IsServerError() = true, want false")
	}
}

func TestParseCombinedLogLineMalformed(t *testing.T) {
	if _, err := ParseCombinedLogLine("not an nginx log line"); err == nil {
		t.Fatal("ParseCombinedLogLine() error = nil, want error")
	}
}
