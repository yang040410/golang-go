package logmonitor

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var combinedLogPattern = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "([^"]*)" (\d{3}) \S+ "([^"]*)" "([^"]*)"`)

// LogEntry contains the fields the monitor needs from an Nginx combined log line.
type LogEntry struct {
	IP         string
	Timestamp  time.Time
	Method     string
	Path       string
	Protocol   string
	StatusCode int
	UserAgent  string
	Raw        string
}

// ParseCombinedLogLine parses the standard Nginx combined log format:
// $remote_addr - $remote_user [$time_local] "$request" $status $body_bytes_sent "$http_referer" "$http_user_agent"
func ParseCombinedLogLine(line string) (LogEntry, error) {
	matches := combinedLogPattern.FindStringSubmatch(line)
	if matches == nil {
		return LogEntry{}, fmt.Errorf("line does not match Nginx combined log format")
	}

	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[2])
	if err != nil {
		return LogEntry{}, fmt.Errorf("parse timestamp: %w", err)
	}

	statusCode, err := strconv.Atoi(matches[4])
	if err != nil {
		return LogEntry{}, fmt.Errorf("parse status code: %w", err)
	}

	method, path, protocol := parseRequest(matches[3])

	return LogEntry{
		IP:         matches[1],
		Timestamp:  timestamp,
		Method:     method,
		Path:       path,
		Protocol:   protocol,
		StatusCode: statusCode,
		UserAgent:  matches[6],
		Raw:        line,
	}, nil
}

func parseRequest(request string) (method string, path string, protocol string) {
	parts := strings.Fields(request)
	if len(parts) > 0 {
		method = parts[0]
	}
	if len(parts) > 1 {
		path = parts[1]
	}
	if len(parts) > 2 {
		protocol = parts[2]
	}
	return method, path, protocol
}

// IsServerError reports whether the log entry contains an HTTP 5xx status code.
func (entry LogEntry) IsServerError() bool {
	return entry.StatusCode >= http.StatusInternalServerError && entry.StatusCode <= 599
}
