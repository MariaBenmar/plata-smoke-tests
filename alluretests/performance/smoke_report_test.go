//go:build allure

package performance

import (
	"net/http"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует performance smoke-проверки для Allure-отчёта.
// Suite groups the performance smoke checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги performance категории.
// BeforeEach prepares labels and tags for the performance category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "Performance")
}

// TestHomePageLoadsWithinBudget проверяет response-time budget лендинга в Allure.
// TestHomePageLoadsWithinBudget verifies the landing-page response budget in Allure.
func (s *Suite) TestHomePageLoadsWithinBudget(t provider.T) {
	t.Title("Landing page stays within the response budget")
	t.Description("Checks the landing page against the total response-time and TTFB smoke budgets.")
	t.Tags("performance", "budget")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)
	t.WithNewParameters("duration", response.Duration.String(), "ttfb", response.TTFB.String())
	t.Require().Equal(http.StatusOK, response.StatusCode)
	t.Require().LessOrEqual(response.Duration, s.Runtime.Cfg.TotalBudget)
	t.Require().LessOrEqual(response.TTFB, s.Runtime.Cfg.TTFBBudget)
}

// TestCorePagesRespondWithinBudget проверяет SLA основных страниц в Allure.
// TestCorePagesRespondWithinBudget verifies the core-page response SLA in Allure.
func (s *Suite) TestCorePagesRespondWithinBudget(t provider.T) {
	t.Title("Core pages stay within the response SLA")
	t.Description("Checks the main public pages against the smoke response-time budget.")
	t.Tags("performance", "sla")

	paths := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
	for _, path := range paths {
		path := path
		t.WithNewStep("Measure "+path, func(ctx provider.StepCtx) {
			response := smoke.FetchPage(t, s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			ctx.WithNewParameters("path", path, "duration", response.Duration.String())
			ctx.Require().Equal(http.StatusOK, response.StatusCode)
			ctx.Require().LessOrEqual(response.Duration, s.Runtime.Cfg.TotalBudget)
		})
	}
}

// TestLandingPageHTMLSizeStaysReasonable проверяет разумный размер HTML лендинга в Allure.
// TestLandingPageHTMLSizeStaysReasonable verifies a reasonable landing-page HTML size in Allure.
func (s *Suite) TestLandingPageHTMLSizeStaysReasonable(t provider.T) {
	t.Title("Landing page HTML size stays reasonable")
	t.Description("Checks that the landing-page HTML payload is neither empty nor unexpectedly bloated.")
	t.Tags("performance", "payload")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)
	t.WithNewParameters("htmlBytes", len(response.Body), "limit", s.Runtime.Cfg.MaxHTMLBytes)
	t.Require().Equal(http.StatusOK, response.StatusCode)
	t.Require().Greater(len(response.Body), 10_000)
	t.Require().LessOrEqual(len(response.Body), s.Runtime.Cfg.MaxHTMLBytes)
}

// TestAllurePerformanceSuite запускает performance Allure suite.
// TestAllurePerformanceSuite runs the performance Allure suite.
func TestAllurePerformanceSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
