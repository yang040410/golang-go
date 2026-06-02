package logmonitor

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultLogPath       = "/var/log/nginx/access.log"
	defaultAlertLimit    = 5
	defaultAlertWindow   = time.Minute
	defaultAlertCooldown = 10 * time.Second
	defaultPollInterval  = time.Second
)

// Config contains the runtime settings for the Nginx log monitor.
type Config struct {
	LogPath           string
	DiscordWebhookURL string
	AlertLimit        int
	AlertWindow       time.Duration
	AlertCooldown     time.Duration
	PollInterval      time.Duration
}

// LoadConfig reads configuration from an optional .env file and the process
// environment. Process environment values take precedence over the .env file.
func LoadConfig(envFilePath string) (Config, error) {
	values := map[string]string{}

	if envFilePath != "" {
		fileValues, err := loadEnvFile(envFilePath)
		if err != nil {
			return Config{}, err
		}
		for key, value := range fileValues {
			values[key] = value
		}
	}

	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if ok {
			values[key] = value
		}
	}

	config := Config{
		LogPath:           getString(values, "NGINX_LOG_PATH", defaultLogPath),
		DiscordWebhookURL: strings.TrimSpace(values["DISCORD_WEBHOOK_URL"]),
		AlertLimit:        getInt(values, "ALERT_LIMIT_PER_WINDOW", defaultAlertLimit),
		AlertWindow:       getSeconds(values, "ALERT_WINDOW_SECONDS", defaultAlertWindow),
		AlertCooldown:     getSeconds(values, "ALERT_COOLDOWN_SECONDS", defaultAlertCooldown),
		PollInterval:      getSeconds(values, "POLL_INTERVAL_SECONDS", defaultPollInterval),
	}

	if config.DiscordWebhookURL == "" {
		return Config{}, errors.New("DISCORD_WEBHOOK_URL is required")
	}
	if config.AlertLimit < 1 {
		return Config{}, errors.New("ALERT_LIMIT_PER_WINDOW must be greater than zero")
	}
	if config.AlertWindow <= 0 {
		return Config{}, errors.New("ALERT_WINDOW_SECONDS must be greater than zero")
	}
	if config.AlertCooldown < 0 {
		return Config{}, errors.New("ALERT_COOLDOWN_SECONDS cannot be negative")
	}
	if config.PollInterval <= 0 {
		return Config{}, errors.New("POLL_INTERVAL_SECONDS must be greater than zero")
	}

	return config, nil
}

func loadEnvFile(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("read .env: %w", err)
	}
	defer file.Close()

	values := map[string]string{}
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("invalid .env line %d: expected KEY=VALUE", lineNumber)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			return nil, fmt.Errorf("invalid .env line %d: key cannot be empty", lineNumber)
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan .env: %w", err)
	}

	return values, nil
}

func getString(values map[string]string, key, fallback string) string {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return fallback
	}
	return value
}

func getInt(values map[string]string, key string, fallback int) int {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getSeconds(values map[string]string, key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return time.Duration(parsed) * time.Second
}
