//go:build allure

package uiux

import (
	"net/http"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует UI/UX smoke-проверки для Allure-отчёта.
// Suite groups the UI/UX smoke checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги UI/UX категории.
// BeforeEach prepares labels and tags for the UI/UX category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "UIUX")
}

// TestLandingPageShowsClearPrimaryNavigationAndCTA проверяет первичную навигацию и CTA в Allure.
// TestLandingPageShowsClearPrimaryNavigationAndCTA verifies primary navigation and CTA in Allure.
func (s *Suite) TestLandingPageShowsClearPrimaryNavigationAndCTA(t provider.T) {
	t.Title("Landing page shows clear primary navigation and CTA")
	t.Description("Checks the main navigation entries, language switch, and primary CTA on the landing page.")
	t.Tags("navigation", "cta")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)
	t.Require().Equal(http.StatusOK, response.StatusCode)
	testsupport.AssertTextContainsAll(
		t.Require(),
		smoke.DocumentText(response.Document),
		"Tarjeta de Crédito",
		"App",
		"Seguridad",
		"FAQ",
		"Obtener tarjeta",
		"English",
	)
	t.Require().GreaterOrEqual(response.Document.Find("a[href]").Length(), 15)
}

// TestCorePagesPreserveSupportFooterConsistency проверяет консистентность footer и контактов поддержки в Allure.
// TestCorePagesPreserveSupportFooterConsistency verifies footer and support-contact consistency in Allure.
func (s *Suite) TestCorePagesPreserveSupportFooterConsistency(t provider.T) {
	t.Title("Core pages preserve a consistent support footer")
	t.Description("Checks the support phones, email, and legal footer across the key public pages.")
	t.Tags("footer", "support")

	paths := []string{"/es", "/es/app", "/es/faq", "/es/legal"}
	for _, path := range paths {
		path := path
		t.WithNewStep("Validate footer on "+path, func(ctx provider.StepCtx) {
			response := smoke.FetchPage(t, s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			ctx.WithNewParameters("path", path, "status", response.StatusCode)
			ctx.Require().Equal(http.StatusOK, response.StatusCode)
			s.AssertSupportFooter(ctx.Require(), response)
		})
	}
}

// TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance проверяет trust-сигналы страницы безопасности в Allure.
// TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance verifies the security-page trust signals in Allure.
func (s *Suite) TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance(t provider.T) {
	t.Title("Security page exposes trust signals and emergency guidance")
	t.Description("Checks the public security page for trust indicators, fraud support, and emergency scenarios.")
	t.Tags("security", "trust")

	response := smoke.FetchPage(t, s.Runtime.Client, s.URL("/es/security"), s.Runtime.Cfg.UserAgent)
	t.Require().Equal(http.StatusOK, response.StatusCode)
	testsupport.AssertTextContainsAll(
		t.Require(),
		smoke.DocumentText(response.Document),
		"Tu seguridad es nuestra prioridad",
		"Certificado Mastercard",
		"24/7 prevención de fraude",
		"Pérdida o robo de tu tarjeta",
		"Transacción no reconocida",
	)
}

// TestAllureUIUXSuite запускает UI/UX Allure suite.
// TestAllureUIUXSuite runs the UI/UX Allure suite.
func TestAllureUIUXSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
