package businesssanity

import (
	"net/http"
	"strings"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/stretchr/testify/suite"
)

// Suite группирует быстрые business sanity-проверки ключевых публичных сценариев без браузера.
// Suite groups the fast business sanity checks for the key public scenarios without a browser.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestBusinessSanitySuite запускает business sanity-группу через testify suite.
// TestBusinessSanitySuite runs the business sanity group through a testify suite.
func TestBusinessSanitySuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением business sanity-тестов.
// SetupSuite prepares the shared infrastructure before executing the business sanity tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestHomePageHighlightsCreditCardOffer проверяет, что лендинг показывает базовое кредитное предложение и ключевые CTA.
// TestHomePageHighlightsCreditCardOffer verifies that the landing page exposes the core credit offer and key CTAs.
func (s *Suite) TestHomePageHighlightsCreditCardOffer() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	smoke.TextContainsAll(
		s.T(),
		smoke.DocumentText(response.Document),
		"Banco Plata",
		"Tarjeta de crédito",
		"Obtener tarjeta",
		"cashback",
		"Meses sin intereses",
	)

	linkIndex := strings.Join(smoke.LinkTargets(response.Document), "\n")
	s.Contains(linkIndex, "/es/faq")
	s.Contains(linkIndex, "/es/app")
	s.Contains(linkIndex, "/es/security")
}

// TestFAQPageContainsAcquisitionAndSupportInformation проверяет, что FAQ закрывает базовые вопросы о заявке и поддержке.
// TestFAQPageContainsAcquisitionAndSupportInformation verifies that the FAQ covers essential acquisition and support questions.
func (s *Suite) TestFAQPageContainsAcquisitionAndSupportInformation() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es/faq"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	smoke.TextContainsAll(
		s.T(),
		smoke.DocumentText(response.Document),
		"Preguntas frecuentes",
		"RFC",
		"INE",
		"24 horas",
		"+52 55 9990 8880",
	)
}

// TestLegalPagePublishesKeyDisclosureDocuments проверяет, что обязательные юридические документы доступны с публичной страницы.
// TestLegalPagePublishesKeyDisclosureDocuments verifies that required legal disclosures are available from the public legal page.
func (s *Suite) TestLegalPagePublishesKeyDisclosureDocuments() {
	response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL("/es/legal"), s.Runtime.Cfg.UserAgent)

	s.Equal(http.StatusOK, response.StatusCode)
	smoke.TextContainsAll(
		s.T(),
		smoke.DocumentText(response.Document),
		"Documentos legales",
		"Plata Crédito Contrato",
		"Términos y condiciones",
		"Contratos y formularios",
	)
	s.GreaterOrEqual(response.Document.Find("a[href]").Length(), 25)
}
