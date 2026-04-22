package negative

import (
	"net/url"
	"strings"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/suite"
)

// Suite группирует негативные smoke-проверки для ошибок маршрутизации, протоколов и валидации.
// Suite groups negative smoke checks for routing errors, protocols, and validation.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestNegativeSuite запускает негативную smoke-группу через testify suite.
// TestNegativeSuite runs the negative smoke group through a testify suite.
func TestNegativeSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением негативных smoke-тестов.
// SetupSuite prepares the shared infrastructure before executing the negative smoke tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestUnknownRouteReturnsClientError проверяет, что несуществующий маршрут не маскируется под успешную страницу.
// TestUnknownRouteReturnsClientError verifies that a non-existent route is not masked as a successful page.
func (s *Suite) TestUnknownRouteReturnsClientError() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es/qa-smoke-non-existent-page"), s.Runtime.Cfg.UserAgent)

	s.GreaterOrEqual(response.StatusCode, 400)
	s.Less(response.StatusCode, 500)
}

// TestPlainHTTPRedirectsToHTTPS проверяет, что сайт не обслуживается по незащищённому HTTP без редиректа на HTTPS.
// TestPlainHTTPRedirectsToHTTPS verifies that the site is not served over plain HTTP without redirecting to HTTPS.
func (s *Suite) TestPlainHTTPRedirectsToHTTPS() {
	parsedURL, err := url.Parse(s.Runtime.Cfg.BaseURL)
	s.Require().NoError(err)

	httpURL := "http://" + parsedURL.Host
	response := smoke.FetchPage(s.T(), s.Runtime.NoRedirectClient, httpURL, s.Runtime.Cfg.UserAgent)

	s.GreaterOrEqual(response.StatusCode, 300)
	s.Less(response.StatusCode, 400)
	s.Contains(response.Headers.Get("Location"), "https://")
}

// TestMalformedPathReturnsClientError проверяет, что битый URL обрабатывается как клиентская ошибка, а не как успешная страница.
// TestMalformedPathReturnsClientError verifies that a malformed URL is handled as a client error instead of a successful page.
func (s *Suite) TestMalformedPathReturnsClientError() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es/faq%00"), s.Runtime.Cfg.UserAgent)

	s.GreaterOrEqual(response.StatusCode, 400)
	s.Less(response.StatusCode, 500)
}

// TestCreditApplicationEmptyPhoneShowsValidation проверяет, что пустой номер телефона не пропускается дальше и помечается как ошибка.
// TestCreditApplicationEmptyPhoneShowsValidation verifies that an empty phone number is blocked and marked as invalid.
func (s *Suite) TestCreditApplicationEmptyPhoneShowsValidation() {
	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var state testsupport.PhoneValidationState
	err := chromedp.Run(ctx,
		chromedp.Navigate(s.URL("/es/card/credit")),
		chromedp.WaitVisible(`input[type="tel"], input[inputmode="tel"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`button`, chromedp.ByQuery),
		chromedp.Click(`button[aria-label="continue"]`, chromedp.ByQuery),
		smoke.WaitForTrueExpression(`(() => {
			const input = document.querySelector('input[type="tel"], input[inputmode="tel"]');
			return !!input && input.getAttribute('aria-invalid') === 'true';
		})()`, s.Runtime.Cfg.BrowserTimeout),
		chromedp.Evaluate(testsupport.PhoneValidationStateJS, &state),
	)
	s.Require().NoError(err)
	s.Contains(state.Pathname, "/es/card/credit")
	s.Equal("true", state.AriaInvalid)
	s.True(state.InvalidCount > 0 || strings.Contains(strings.ToLower(state.ClassName), "invalid"))
}

// TestCreditApplicationShortPhoneShowsValidation проверяет, что слишком короткий номер телефона не принимает форма.
// TestCreditApplicationShortPhoneShowsValidation verifies that a too-short phone number is rejected by the form.
func (s *Suite) TestCreditApplicationShortPhoneShowsValidation() {
	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var state testsupport.PhoneValidationState
	err := chromedp.Run(ctx,
		chromedp.Navigate(s.URL("/es/card/credit")),
		chromedp.WaitVisible(`input[type="tel"], input[inputmode="tel"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[type="tel"], input[inputmode="tel"]`, "12345", chromedp.ByQuery),
		chromedp.Click(`button[aria-label="continue"]`, chromedp.ByQuery),
		smoke.WaitForTrueExpression(`(() => {
			const input = document.querySelector('input[type="tel"], input[inputmode="tel"]');
			return !!input && input.getAttribute('aria-invalid') === 'true';
		})()`, s.Runtime.Cfg.BrowserTimeout),
		chromedp.Evaluate(testsupport.PhoneValidationStateJS, &state),
	)
	s.Require().NoError(err)
	s.Contains(state.Pathname, "/es/card/credit")
	s.Equal("true", state.AriaInvalid)
	s.Contains(strings.NewReplacer("+", "", " ", "").Replace(state.Value), "12345")
}
