//go:build allure

package businesssanity

import (
	"net/http"
	"strings"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует business sanity-проверки для Allure-отчёта.
// Suite groups the business sanity checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги категории business_sanity.
// BeforeEach prepares labels and tags for the business_sanity category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "business_sanity")
}

// TestHomePageHighlightsCreditCardOffer проверяет базовый оффер лендинга и основные CTA в Allure.
// TestHomePageHighlightsCreditCardOffer verifies the landing-page offer and core CTAs in Allure.
func (s *Suite) TestHomePageHighlightsCreditCardOffer(t provider.T) {
	t.Title("Landing page highlights the credit-card offer")
	t.Description("Checks the Spanish landing page for the core Banco Plata credit-card offer and the main CTA signals.")
	t.Tags("business-sanity", "landing", "offer", "cta")

	var response smoke.Response
	t.WithNewStep("Open /es landing page", func(ctx provider.StepCtx) {
		response = smoke.FetchPage(t, s.Runtime.Client, s.URL("/es"), s.Runtime.Cfg.UserAgent)
		ctx.WithNewParameters("status", response.StatusCode, "finalURL", response.FinalURL)
		ctx.Require().Equal(http.StatusOK, response.StatusCode)
	})

	t.WithNewStep("Validate core credit-card marketing content", func(ctx provider.StepCtx) {
		testsupport.AssertTextContainsAll(
			ctx.Require(),
			smoke.DocumentText(response.Document),
			"Banco Plata",
			"Tarjeta de crédito",
			"Obtener tarjeta",
			"cashback",
			"Meses sin intereses",
		)

		linkIndex := strings.Join(smoke.LinkTargets(response.Document), "\n")
		ctx.Require().Contains(linkIndex, "/es/faq")
		ctx.Require().Contains(linkIndex, "/es/app")
		ctx.Require().Contains(linkIndex, "/es/security")
	})
}

// TestFAQPageContainsAcquisitionAndSupportInformation проверяет FAQ о заявке и поддержке в Allure.
// TestFAQPageContainsAcquisitionAndSupportInformation verifies FAQ acquisition and support content in Allure.
func (s *Suite) TestFAQPageContainsAcquisitionAndSupportInformation(t provider.T) {
	t.Title("FAQ page contains acquisition and support information")
	t.Description("Validates that the FAQ exposes the application prerequisites and the support channel details.")
	t.Tags("business-sanity", "faq", "support")

	var response smoke.Response
	t.WithNewStep("Open FAQ page", func(ctx provider.StepCtx) {
		response = smoke.FetchPage(t, s.Runtime.Client, s.URL("/es/faq"), s.Runtime.Cfg.UserAgent)
		ctx.WithNewParameters("status", response.StatusCode, "finalURL", response.FinalURL)
		ctx.Require().Equal(http.StatusOK, response.StatusCode)
	})

	t.WithNewStep("Validate FAQ acquisition prerequisites", func(ctx provider.StepCtx) {
		testsupport.AssertTextContainsAll(
			ctx.Require(),
			smoke.DocumentText(response.Document),
			"Preguntas frecuentes",
			"RFC",
			"INE",
			"24 horas",
			"+52 55 9990 8880",
		)
	})
}

// TestLegalPagePublishesKeyDisclosureDocuments проверяет публикацию юридических документов в Allure.
// TestLegalPagePublishesKeyDisclosureDocuments verifies legal disclosure availability in Allure.
func (s *Suite) TestLegalPagePublishesKeyDisclosureDocuments(t provider.T) {
	t.Title("Legal page exposes key disclosure documents")
	t.Description("Validates the presence of legal documents and a healthy amount of public legal links.")
	t.Tags("business-sanity", "legal", "disclosure")

	var response smoke.Response
	t.WithNewStep("Open legal page", func(ctx provider.StepCtx) {
		response = smoke.FetchPage(t, s.Runtime.Client, s.URL("/es/legal"), s.Runtime.Cfg.UserAgent)
		ctx.WithNewParameters("status", response.StatusCode, "finalURL", response.FinalURL)
		ctx.Require().Equal(http.StatusOK, response.StatusCode)
	})

	t.WithNewStep("Validate legal disclosures", func(ctx provider.StepCtx) {
		testsupport.AssertTextContainsAll(
			ctx.Require(),
			smoke.DocumentText(response.Document),
			"Documentos legales",
			"Plata Crédito Contrato",
			"Términos y condiciones",
			"Contratos y formularios",
		)
		ctx.Require().GreaterOrEqual(response.Document.Find("a[href]").Length(), 25)
	})
}

// TestAllureBusinessSanitySuite запускает business sanity Allure suite.
// TestAllureBusinessSanitySuite runs the business sanity Allure suite.
func TestAllureBusinessSanitySuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
