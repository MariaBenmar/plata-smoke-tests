//go:build allure

package negative

import (
	"net/url"
	"strings"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует негативные smoke-проверки для Allure-отчёта.
// Suite groups the negative smoke checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги negative категории.
// BeforeEach prepares labels and tags for the negative category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "Negative")
}

// TestCreditApplicationEmptyPhoneShowsValidation проверяет валидацию пустого телефона в Allure.
// TestCreditApplicationEmptyPhoneShowsValidation verifies empty-phone validation in Allure.
func (s *Suite) TestCreditApplicationEmptyPhoneShowsValidation(t provider.T) {
	t.Title("Empty phone number is validated on the credit application form")
	t.Description("Checks that the first credit-application step marks an empty phone field as invalid after Continue.")
	t.Tags("browser", "validation", "phone")

	browserContext, cancel := s.NewBrowserContext(t)
	defer cancel()

	var state testsupport.PhoneValidationState
	err := chromedp.Run(
		browserContext,
		chromedp.Navigate(s.URL("/es/card/credit")),
		chromedp.WaitVisible(`input[type="tel"], input[inputmode="tel"]`, chromedp.ByQuery),
		chromedp.Click(`button[aria-label="continue"]`, chromedp.ByQuery),
		smoke.WaitForTrueExpression(`(() => {
			const input = document.querySelector('input[type="tel"], input[inputmode="tel"]');
			return !!input && input.getAttribute('aria-invalid') === 'true';
		})()`, s.Runtime.Cfg.BrowserTimeout),
		chromedp.Evaluate(testsupport.PhoneValidationStateJS, &state),
	)
	t.Require().NoError(err)
	t.WithNewParameters("pathname", state.Pathname, "ariaInvalid", state.AriaInvalid, "invalidCount", state.InvalidCount)
	t.Require().Contains(state.Pathname, "/es/card/credit")
	t.Require().Equal("true", state.AriaInvalid)
	t.Require().True(state.InvalidCount > 0 || strings.Contains(strings.ToLower(state.ClassName), "invalid"))
}

// TestCreditApplicationShortPhoneShowsValidation проверяет валидацию короткого телефона в Allure.
// TestCreditApplicationShortPhoneShowsValidation verifies short-phone validation in Allure.
func (s *Suite) TestCreditApplicationShortPhoneShowsValidation(t provider.T) {
	t.Title("Short phone number is validated on the credit application form")
	t.Description("Checks that the first credit-application step rejects a too-short phone number after Continue.")
	t.Tags("browser", "validation", "phone")

	browserContext, cancel := s.NewBrowserContext(t)
	defer cancel()

	var state testsupport.PhoneValidationState
	err := chromedp.Run(
		browserContext,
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
	t.Require().NoError(err)
	t.WithNewParameters("pathname", state.Pathname, "value", state.Value, "ariaInvalid", state.AriaInvalid)
	t.Require().Contains(state.Pathname, "/es/card/credit")
	t.Require().Equal("true", state.AriaInvalid)
	t.Require().Contains(strings.NewReplacer("+", "", " ", "").Replace(state.Value), "12345")
}

// TestUnknownRouteReturnsClientError проверяет корректную обработку неизвестного маршрута в Allure.
// TestUnknownRouteReturnsClientError verifies unknown-route handling in Allure.
func (s *Suite) TestUnknownRouteReturnsClientError(t provider.T) {
	t.Title("Unknown route returns a client error")
	t.Description("Checks that a non-existent route is not masked as a successful public page.")
	t.Tags("routing", "404")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es/qa-smoke-non-existent-page"), s.Runtime.Cfg.UserAgent)
	t.WithNewParameters("status", response.StatusCode)
	t.Require().GreaterOrEqual(response.StatusCode, 400)
	t.Require().Less(response.StatusCode, 500)
}

// TestPlainHTTPRedirectsToHTTPS проверяет forced HTTPS redirect в Allure.
// TestPlainHTTPRedirectsToHTTPS verifies the forced HTTPS redirect in Allure.
func (s *Suite) TestPlainHTTPRedirectsToHTTPS(t provider.T) {
	t.Title("Plain HTTP redirects to HTTPS")
	t.Description("Checks that the public site does not stay on insecure HTTP.")
	t.Tags("protocol", "https")

	parsedURL, err := url.Parse(s.Runtime.Cfg.BaseURL)
	t.Require().NoError(err)

	httpURL := "http://" + parsedURL.Host
	response := smoke.FetchPage(t, s.Runtime.NoRedirectClient, httpURL, s.Runtime.Cfg.UserAgent)
	t.WithNewParameters("status", response.StatusCode, "location", response.Headers.Get("Location"))
	t.Require().GreaterOrEqual(response.StatusCode, 300)
	t.Require().Less(response.StatusCode, 400)
	t.Require().Contains(response.Headers.Get("Location"), "https://")
}

// TestMalformedPathReturnsClientError проверяет безопасную обработку malformed path в Allure.
// TestMalformedPathReturnsClientError verifies safe malformed-path handling in Allure.
func (s *Suite) TestMalformedPathReturnsClientError(t provider.T) {
	t.Title("Malformed path returns a client error")
	t.Description("Checks that an invalid encoded path is rejected instead of being rendered as a valid page.")
	t.Tags("routing", "malformed-path")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es/faq%00"), s.Runtime.Cfg.UserAgent)
	t.WithNewParameters("status", response.StatusCode, "finalURL", response.FinalURL)
	t.Require().GreaterOrEqual(response.StatusCode, 400)
	t.Require().Less(response.StatusCode, 500)
}

// TestAllureNegativeSuite запускает negative Allure suite.
// TestAllureNegativeSuite runs the negative Allure suite.
func TestAllureNegativeSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
