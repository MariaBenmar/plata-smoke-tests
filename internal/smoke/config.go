package smoke

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config хранит параметры запуска smoke-набора для Banco Plata.
// Config stores runtime settings for the Banco Plata smoke suite.
type Config struct {
	BaseURL         string
	Timeout         time.Duration
	TotalBudget     time.Duration
	TTFBBudget      time.Duration
	MaxHTMLBytes    int
	UserAgent       string
	BrowserPath     string
	BrowserTimeout  time.Duration
	BrowserHeadless bool
	ViewportWidth   int
	ViewportHeight  int
}

// LoadConfig загружает конфигурацию из переменных окружения и подставляет безопасные значения по умолчанию.
// LoadConfig loads configuration from environment variables and falls back to safe defaults.
func LoadConfig() Config {
	return Config{
		BaseURL:         readStringEnv("BASE_URL", "https://bancoplata.mx"),
		Timeout:         readDurationEnv("HTTP_TIMEOUT", 15*time.Second),
		TotalBudget:     readDurationEnv("PERF_TOTAL_BUDGET", 8*time.Second),
		TTFBBudget:      readDurationEnv("PERF_TTFB_BUDGET", 4*time.Second),
		MaxHTMLBytes:    readIntEnv("MAX_HTML_BYTES", 3_000_000),
		UserAgent:       readStringEnv("SMOKE_USER_AGENT", "plata-smoke-tests/1.0"),
		BrowserPath:     readStringEnv("CHROME_BIN", ""),
		BrowserTimeout:  readDurationEnv("BROWSER_TIMEOUT", 45*time.Second),
		BrowserHeadless: readBoolEnv("BROWSER_HEADLESS", true),
		ViewportWidth:   readIntEnv("BROWSER_VIEWPORT_WIDTH", 1440),
		ViewportHeight:  readIntEnv("BROWSER_VIEWPORT_HEIGHT", 2200),
	}
}

// BuildURL аккуратно собирает абсолютный URL из базового адреса и относительного пути.
// BuildURL safely combines a base URL with a relative path into an absolute URL.
func BuildURL(baseURL, path string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return baseURL + path
}

// readDurationEnv читает duration из окружения и возвращает fallback при пустом или некорректном значении.
// readDurationEnv reads a duration from the environment and returns a fallback when it is empty or invalid.
func readDurationEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}

	return value
}

// readIntEnv читает целое число из окружения и возвращает fallback при ошибке парсинга.
// readIntEnv reads an integer from the environment and returns the fallback on parse errors.
func readIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}

	return value
}

// readStringEnv возвращает строку из окружения или значение по умолчанию, если переменная не задана.
// readStringEnv returns a string from the environment or the default value when the variable is unset.
func readStringEnv(key, fallback string) string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	return raw
}

// readBoolEnv читает булево значение из окружения и возвращает fallback при пустом или некорректном значении.
// readBoolEnv reads a boolean value from the environment and returns the fallback when it is empty or invalid.
func readBoolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if raw == "" {
		return fallback
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}

	return value
}
