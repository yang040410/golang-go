package logmonitor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTailerFollowsAppendsAndTruncation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.log")
	if err := os.WriteFile(path, []byte("existing line\n"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	tailer := NewTailer(path, 10*time.Millisecond, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := make(chan string, 3)
	errs := make(chan error, 1)
	go func() {
		errs <- tailer.Follow(ctx, func(line string) {
			lines <- line
		})
	}()

	time.Sleep(50 * time.Millisecond)
	appendLine(t, path, "first new line\n")
	assertNextLine(t, lines, "first new line")

	if err := os.WriteFile(path, []byte("after truncation\n"), 0644); err != nil {
		t.Fatalf("WriteFile() truncated error = %v", err)
	}
	assertNextLine(t, lines, "after truncation")

	cancel()
	select {
	case err := <-errs:
		if err != context.Canceled {
			t.Fatalf("Follow() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Follow() did not stop after context cancellation")
	}
}

func appendLine(t *testing.T, path string, line string) {
	t.Helper()

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer file.Close()

	if _, err := file.WriteString(line); err != nil {
		t.Fatalf("WriteString() error = %v", err)
	}
}

func assertNextLine(t *testing.T, lines <-chan string, want string) {
	t.Helper()

	select {
	case got := <-lines:
		if got != want {
			t.Fatalf("line = %q, want %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for line %q", want)
	}
}
