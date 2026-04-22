package testsupport

import (
	"context"
	"net/http"
	"testing"
	"time"

	"plata-smoke-tests/internal/smoke"
)

// Runtime хранит общий runtime-контекст smoke-набора: конфиг и HTTP-клиенты.
// Runtime stores the shared smoke-suite runtime context: config and HTTP clients.
type Runtime struct {
	Cfg              smoke.Config
	Client           *http.Client
	NoRedirectClient *http.Client
}

// NewRuntime поднимает общий runtime-контекст для suite'ов обычных и Allure smoke-тестов.
// NewRuntime builds the shared runtime context for regular and Allure smoke suites.
func NewRuntime() Runtime {
	cfg := smoke.LoadConfig()

	return Runtime{
		Cfg:              cfg,
		Client:           smoke.NewClient(cfg.Timeout),
		NoRedirectClient: smoke.NewNoRedirectClient(cfg.Timeout),
	}
}

// URL строит абсолютный URL относительно базового адреса окружения.
// URL builds an absolute URL relative to the environment base address.
func (r Runtime) URL(path string) string {
	return smoke.BuildURL(r.Cfg.BaseURL, path)
}

// NewBrowserContext создаёт browser context для интерактивных smoke-сценариев.
// NewBrowserContext creates a browser context for interactive smoke scenarios.
func (r Runtime) NewBrowserContext(tb testing.TB) (context.Context, context.CancelFunc) {
	return smoke.NewBrowserContext(tb, r.Cfg)
}

// NewBrowserContextWithTimeout создаёт browser context с override по timeout для тяжёлых кликовых сценариев.
// NewBrowserContextWithTimeout creates a browser context with a timeout override for heavier click scenarios.
func (r Runtime) NewBrowserContextWithTimeout(tb testing.TB, timeout time.Duration) (context.Context, context.CancelFunc) {
	return smoke.NewBrowserContextWithTimeout(tb, r.Cfg, timeout)
}

// SupportFooterSnippets возвращает стабильные текстовые фрагменты footer-блока поддержки.
// SupportFooterSnippets returns the stable support-footer text fragments.
func SupportFooterSnippets() []string {
	return []string{
		"Banco Plata, S.A.",
		"+52 55 9990 8880",
		"+52 55 2579 0079",
		"[email protected]",
		"Copyright",
	}
}
