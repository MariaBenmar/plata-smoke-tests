package smoke

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/require"
)

// NewBrowserContext создаёт headless browser context для кликовых и валидационных smoke-тестов.
// NewBrowserContext creates a headless browser context for click and validation smoke tests.
func NewBrowserContext(tb testing.TB, cfg Config) (context.Context, context.CancelFunc) {
	return NewBrowserContextWithTimeout(tb, cfg, cfg.BrowserTimeout)
}

// NewBrowserContextWithTimeout создаёт headless browser context с явно заданным timeout.
// NewBrowserContextWithTimeout creates a headless browser context with an explicit timeout.
func NewBrowserContextWithTimeout(tb testing.TB, cfg Config, timeout time.Duration) (context.Context, context.CancelFunc) {
	tb.Helper()

	browserPath := ResolveBrowserPath(cfg.BrowserPath)
	require.NotEmpty(tb, browserPath, "no Chrome/Chromium binary found; set CHROME_BIN if needed")

	allocatorOptions := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(browserPath),
		chromedp.Flag("headless", cfg.BrowserHeadless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("hide-scrollbars", false),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("disable-background-networking", false),
		chromedp.Flag("enable-automation", true),
		chromedp.WindowSize(cfg.ViewportWidth, cfg.ViewportHeight),
	)

	allocatorContext, allocatorCancel := chromedp.NewExecAllocator(context.Background(), allocatorOptions...)
	browserContext, browserCancel := chromedp.NewContext(allocatorContext)
	timeoutContext, timeoutCancel := context.WithTimeout(browserContext, timeout)

	cancel := func() {
		timeoutCancel()
		browserCancel()
		allocatorCancel()
	}

	return timeoutContext, cancel
}

// ResolveBrowserPath находит установленный Chrome/Chromium через env, PATH или типовые системные пути.
// ResolveBrowserPath finds an installed Chrome/Chromium binary via env, PATH, or common system paths.
func ResolveBrowserPath(preferredPath string) string {
	candidates := []string{
		preferredPath,
		os.Getenv("BROWSER_BIN"),
		"google-chrome",
		"chromium",
		"chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
	}

	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		if resolvedPath, err := exec.LookPath(candidate); err == nil {
			return resolvedPath
		}
	}

	return ""
}

// WaitForTrueExpression ждёт, пока JavaScript-выражение не начнёт возвращать true, и падает по таймауту.
// WaitForTrueExpression waits until a JavaScript expression evaluates to true and fails on timeout.
func WaitForTrueExpression(expression string, timeout time.Duration) chromedp.ActionFunc {
	return func(ctx context.Context) error {
		deadline := time.Now().Add(timeout)

		for {
			var ok bool
			err := chromedp.Evaluate(expression, &ok).Do(ctx)
			if err == nil && ok {
				return nil
			}
			if time.Now().After(deadline) {
				if err != nil {
					return fmt.Errorf("expression %q failed: %w", expression, err)
				}
				return fmt.Errorf("expression %q was not satisfied within %s", expression, timeout)
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
}

// NavigateWithoutWaiting запускает навигацию без ожидания полного window.load, чтобы тесты не зависели от тяжёлых медиа-ресурсов.
// NavigateWithoutWaiting starts a navigation without waiting for the full window.load event so tests do not depend on heavy media resources.
func NavigateWithoutWaiting(rawURL string) chromedp.ActionFunc {
	return func(ctx context.Context) error {
		_, _, errorText, err := page.Navigate(rawURL).Do(ctx)
		if err != nil {
			return err
		}
		if errorText != "" {
			return fmt.Errorf("page navigation error: %s", errorText)
		}

		return nil
	}
}
