package testsupport

import (
	"context"
	"time"

	"plata-smoke-tests/internal/smoke"

	"github.com/stretchr/testify/suite"
)

// TestifyBaseSuite хранит общий framework-слой для обычных smoke-suite на testify.
// TestifyBaseSuite stores the shared framework layer for regular testify-based smoke suites.
type TestifyBaseSuite struct {
	suite.Suite
	Runtime Runtime
}

// SetupBaseSuite инициализирует общий runtime для suite перед запуском smoke-тестов.
// SetupBaseSuite initializes the shared suite runtime before the smoke tests run.
func (s *TestifyBaseSuite) SetupBaseSuite() {
	s.Runtime = NewRuntime()
}

// URL строит абсолютный URL относительно базового адреса окружения.
// URL builds an absolute URL relative to the environment base address.
func (s *TestifyBaseSuite) URL(path string) string {
	return s.Runtime.URL(path)
}

// NewBrowserContext создаёт browser context для интерактивных smoke-сценариев.
// NewBrowserContext creates a browser context for interactive smoke scenarios.
func (s *TestifyBaseSuite) NewBrowserContext() (context.Context, context.CancelFunc) {
	return s.Runtime.NewBrowserContext(s.T())
}

// NewBrowserContextWithTimeout создаёт browser context с override timeout для длинных интерактивных проверок.
// NewBrowserContextWithTimeout creates a browser context with a timeout override for longer interactive checks.
func (s *TestifyBaseSuite) NewBrowserContextWithTimeout(timeout time.Duration) (context.Context, context.CancelFunc) {
	return s.Runtime.NewBrowserContextWithTimeout(s.T(), timeout)
}

// AssertSupportFooter проверяет единый footer с контактами поддержки на ключевых страницах.
// AssertSupportFooter verifies the shared support footer on the key public pages.
func (s *TestifyBaseSuite) AssertSupportFooter(response smoke.Response) {
	smoke.TextContainsAll(s.T(), smoke.DocumentText(response.Document), SupportFooterSnippets()...)
}
