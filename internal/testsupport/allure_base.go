//go:build allure

package testsupport

import (
	"context"
	"strings"
	"time"

	"plata-smoke-tests/internal/smoke"

	"github.com/chromedp/chromedp"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	alluresuite "github.com/ozontech/allure-go/pkg/framework/suite"
)

// AllureBaseSuite хранит общий framework-слой для Allure smoke-suite.
// AllureBaseSuite stores the shared framework layer for Allure smoke suites.
type AllureBaseSuite struct {
	alluresuite.Suite
	Runtime Runtime
}

// Prepare инициализирует общий runtime для Allure suite перед первым использованием.
// Prepare initializes the shared runtime for the Allure suite before first use.
func (s *AllureBaseSuite) Prepare() {
	if s.Runtime.Client != nil {
		return
	}

	s.Runtime = NewRuntime()
}

// URL строит абсолютный URL относительно базового адреса окружения.
// URL builds an absolute URL relative to the environment base address.
func (s *AllureBaseSuite) URL(path string) string {
	s.Prepare()
	return s.Runtime.URL(path)
}

// NewBrowserContext создаёт browser context для кликовых и валидационных Allure-тестов.
// NewBrowserContext creates a browser context for click and validation Allure tests.
func (s *AllureBaseSuite) NewBrowserContext(t provider.T) (context.Context, context.CancelFunc) {
	s.Prepare()
	return s.Runtime.NewBrowserContext(t)
}

// NewBrowserContextWithTimeout создаёт browser context с override timeout для длинных интерактивных Allure-проверок.
// NewBrowserContextWithTimeout creates a browser context with a timeout override for longer interactive Allure checks.
func (s *AllureBaseSuite) NewBrowserContextWithTimeout(t provider.T, timeout time.Duration) (context.Context, context.CancelFunc) {
	s.Prepare()
	return s.Runtime.NewBrowserContextWithTimeout(t, timeout)
}

// SetCategoryMetadata выставляет базовые labels и теги для выбранной Allure-категории.
// SetCategoryMetadata sets the base labels and tags for the selected Allure category.
func (s *AllureBaseSuite) SetCategoryMetadata(t provider.T, category string) {
	s.Prepare()
	t.AddParentSuite("Banco Plata Smoke")
	t.AddSuiteLabel(category)
	t.Tag("smoke")
	t.Tag(strings.ToLower(category))
	t.Layer("web")
}

// AssertTextContainsAll проверяет несколько стабильных текстовых фрагментов в нормализованном тексте.
// AssertTextContainsAll validates several stable text fragments in normalized text.
func AssertTextContainsAll(asserts provider.Asserts, actual string, expected ...string) {
	normalizedActual := strings.ToLower(smoke.NormalizeWhitespace(actual))
	for _, item := range expected {
		asserts.Contains(normalizedActual, strings.ToLower(smoke.NormalizeWhitespace(item)))
	}
}

// AssertSupportFooter проверяет единый footer с контактами поддержки на ключевых страницах.
// AssertSupportFooter verifies the shared support footer on the key public pages.
func (s *AllureBaseSuite) AssertSupportFooter(asserts provider.Asserts, response smoke.Response) {
	AssertTextContainsAll(asserts, smoke.DocumentText(response.Document), SupportFooterSnippets()...)
}

// CollectVisibleObtenerTarjetaButtons собирает все видимые CTA Obtener tarjeta на лендинге.
// CollectVisibleObtenerTarjetaButtons collects all visible Obtener tarjeta CTAs on the landing page.
func (s *AllureBaseSuite) CollectVisibleObtenerTarjetaButtons(t provider.T) []BrowserCTA {
	t.Helper()
	s.Prepare()

	ctx, cancel := s.NewBrowserContext(t)
	defer cancel()

	var ctas []BrowserCTA
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL("/es")),
		WaitForVisibleObtenerTarjetaCTA(),
		chromedp.Evaluate(VisibleObtenerTarjetaButtonsJS, &ctas),
	)
	t.Require().NoError(err)

	return ctas
}
