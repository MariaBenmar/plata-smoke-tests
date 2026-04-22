//go:build allure

package criticalbusinessflow

import (
	"fmt"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует критичные business flow-проверки для Allure-отчёта.
// Suite groups the critical business flow checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги категории critical_business_flow.
// BeforeEach prepares labels and tags for the critical_business_flow category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "critical_business_flow")
}

// TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage проверяет каждый видимый CTA Obtener tarjeta в Allure.
// TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage validates every visible Obtener tarjeta CTA in Allure.
func (s *Suite) TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage(t provider.T) {
	t.Title("Every visible Obtener tarjeta CTA opens the application")
	t.Description("Checks that each visible Obtener tarjeta CTA on the landing page opens the credit-card application flow.")
	t.Tags("critical-business-flow", "browser", "cta", "application")

	initialCTAs := s.CollectVisibleObtenerTarjetaButtons(t)
	t.Require().NotEmpty(initialCTAs)
	t.WithNewParameters("visibleCTA", len(initialCTAs))

	for index := range initialCTAs {
		index := index
		t.WithNewStep(fmt.Sprintf("Click visible CTA #%d", index+1), func(ctx provider.StepCtx) {
			browserContext, cancel := s.NewBrowserContext(t)
			defer cancel()

			var ctas []testsupport.BrowserCTA
			var currentURL string
			clickScript := fmt.Sprintf(`(() => {
				const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
				const isVisible = (element) => {
					const style = window.getComputedStyle(element);
					const rect = element.getBoundingClientRect();
					return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
				};
				const ctas = [...document.querySelectorAll('a, button')]
					.filter((element) => isVisible(element) && normalize(element.innerText || element.textContent) === 'Obtener tarjeta');
				const target = ctas[%d];
				if (!target) {
					return false;
				}
				target.scrollIntoView({block: 'center'});
				target.click();
				return true;
			})()`, index)

			var clicked bool
			err := chromedp.Run(
				browserContext,
				smoke.NavigateWithoutWaiting(s.URL("/es")),
				testsupport.WaitForVisibleObtenerTarjetaCTA(),
				chromedp.Evaluate(testsupport.VisibleObtenerTarjetaButtonsJS, &ctas),
			)
			ctx.Require().NoError(err)
			ctx.Require().Greater(len(ctas), index)
			ctx.Require().Contains(ctas[index].Href, "/es/card/credit")

			err = chromedp.Run(browserContext, chromedp.Evaluate(clickScript, &clicked))
			ctx.Require().NoError(err)
			ctx.Require().True(clicked)

			err = chromedp.Run(
				browserContext,
				smoke.WaitForTrueExpression(`window.location.pathname === "/es/card/credit"`, s.Runtime.Cfg.BrowserTimeout),
				chromedp.Location(&currentURL),
			)
			ctx.WithNewParameters("landingHref", ctas[index].Href, "currentURL", currentURL)
			ctx.Require().NoError(err)
			ctx.Require().Contains(currentURL, "/es/card/credit")
		})
	}
}

// TestAllureCriticalBusinessFlowSuite запускает critical business flow Allure suite.
// TestAllureCriticalBusinessFlowSuite runs the critical business flow Allure suite.
func TestAllureCriticalBusinessFlowSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
