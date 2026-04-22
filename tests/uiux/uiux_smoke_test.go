package uiux

import (
	"net/http"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/stretchr/testify/suite"
)

// Suite группирует smoke-проверки интерфейса, навигации и сигналов доверия.
// Suite groups smoke checks for interface quality, navigation, and trust signals.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestUIUXSuite запускает UI/UX smoke-группу через testify suite.
// TestUIUXSuite runs the UI/UX smoke group through a testify suite.
func TestUIUXSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением UI/UX smoke-тестов.
// SetupSuite prepares the shared infrastructure before executing the UI/UX smoke tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestLandingPageShowsClearPrimaryNavigationAndCTA проверяет, что на лендинге есть понятная навигация и главный CTA.
// TestLandingPageShowsClearPrimaryNavigationAndCTA verifies that the landing page has clear primary navigation and a main CTA.
func (s *Suite) TestLandingPageShowsClearPrimaryNavigationAndCTA() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	smoke.TextContainsAll(
		s.T(),
		smoke.DocumentText(response.Document),
		"Tarjeta de Crédito",
		"App",
		"Seguridad",
		"FAQ",
		"Obtener tarjeta",
		"English",
	)
	s.GreaterOrEqual(response.Document.Find("a[href]").Length(), 15)
}

// TestCorePagesPreserveSupportFooterConsistency проверяет, что футер и контакты поддержки единообразны на ключевых страницах.
// TestCorePagesPreserveSupportFooterConsistency verifies that the footer and support contacts stay consistent across core pages.
func (s *Suite) TestCorePagesPreserveSupportFooterConsistency() {
	paths := []string{"/es", "/es/app", "/es/faq", "/es/legal"}

	for _, path := range paths {
		path := path
		s.Run(path, func() {
			response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			s.Equal(http.StatusOK, response.StatusCode)
			s.AssertSupportFooter(response)
		})
	}
}

// TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance проверяет, что страница безопасности показывает trust-сигналы и экстренные сценарии.
// TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance verifies that the security page exposes trust signals and emergency scenarios.
func (s *Suite) TestSecurityPageDisplaysTrustSignalsAndEmergencyGuidance() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es/security"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	smoke.TextContainsAll(
		s.T(),
		smoke.DocumentText(response.Document),
		"Tu seguridad es nuestra prioridad",
		"Certificado Mastercard",
		"24/7 prevención de fraude",
		"Pérdida o robo de tu tarjeta",
		"Transacción no reconocida",
	)
}
