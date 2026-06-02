package logmonitor

import (
	"context"
	"log"
)

type AlertDispatcher interface {
	Dispatch(ctx context.Context, entry LogEntry) error
}

type RateLimiter interface {
	Allow(path string) bool
}

type Monitor struct {
	config     Config
	dispatcher AlertDispatcher
	limiter    RateLimiter
	logger     *log.Logger
}

func NewMonitor(config Config, dispatcher AlertDispatcher, limiter RateLimiter, logger *log.Logger) *Monitor {
	return &Monitor{
		config:     config,
		dispatcher: dispatcher,
		limiter:    limiter,
		logger:     logger,
	}
}

func (monitor *Monitor) Run(ctx context.Context) error {
	tailer := NewTailer(monitor.config.LogPath, monitor.config.PollInterval, monitor.logger)
	return tailer.Follow(ctx, func(line string) {
		entry, err := ParseCombinedLogLine(line)
		if err != nil {
			monitor.logf("skip malformed log line: %v", err)
			return
		}
		if !entry.IsServerError() {
			return
		}
		if !monitor.limiter.Allow(entry.Path) {
			monitor.logf("rate limited alert for path %q", entry.Path)
			return
		}
		if err := monitor.dispatcher.Dispatch(ctx, entry); err != nil {
			monitor.logf("discord dispatch failed: %v", err)
		}
	})
}

func (monitor *Monitor) logf(format string, args ...any) {
	if monitor.logger != nil {
		monitor.logger.Printf(format, args...)
	}
}
