package performance

import (
	"net/http"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/stretchr/testify/suite"
)

// Suite группирует лёгкие performance-smoke проверки, подходящие для регулярного прогона.
// Suite groups lightweight performance smoke checks suitable for regular execution.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestPerformanceSuite запускает performance smoke-группу через testify suite.
// TestPerformanceSuite runs the performance smoke group through a testify suite.
func TestPerformanceSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением performance smoke-тестов.
// SetupSuite prepares the shared infrastructure before executing the performance smoke tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestHomePageLoadsWithinBudget проверяет, что главная страница укладывается в бюджеты по времени ответа и TTFB.
// TestHomePageLoadsWithinBudget verifies that the landing page stays within the total response and TTFB budgets.
func (s *Suite) TestHomePageLoadsWithinBudget() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	s.LessOrEqual(response.Duration, s.Runtime.Cfg.TotalBudget)
	s.LessOrEqual(response.TTFB, s.Runtime.Cfg.TTFBBudget)
}

// TestCorePagesRespondWithinBudget проверяет, что основные публичные страницы отвечают в пределах заданного SLA smoke-набора.
// TestCorePagesRespondWithinBudget verifies that the main public pages respond within the smoke suite SLA budget.
func (s *Suite) TestCorePagesRespondWithinBudget() {
	paths := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}

	for _, path := range paths {
		path := path
		s.Run(path, func() {
			response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			s.Equal(http.StatusOK, response.StatusCode)
			s.LessOrEqual(response.Duration, s.Runtime.Cfg.TotalBudget)
		})
	}
}

// TestLandingPageHTMLSizeStaysReasonable проверяет, что HTML лендинга остаётся в разумных пределах и не деградирует до пустого ответа.
// TestLandingPageHTMLSizeStaysReasonable verifies that the landing page HTML stays within a reasonable size and does not degrade to an empty response.
func (s *Suite) TestLandingPageHTMLSizeStaysReasonable() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	s.Greater(len(response.Body), 10_000)
	s.LessOrEqual(len(response.Body), s.Runtime.Cfg.MaxHTMLBytes)
}
