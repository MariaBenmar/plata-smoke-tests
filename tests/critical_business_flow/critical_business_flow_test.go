package criticalbusinessflow

import (
	"fmt"
	"testing"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/suite"
)

// Suite группирует browser-based проверки критичных бизнес-переходов.
// Suite groups the browser-based checks for critical business flows.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestCriticalBusinessFlowSuite запускает critical business flow-группу через testify suite.
// TestCriticalBusinessFlowSuite runs the critical business flow group through a testify suite.
func TestCriticalBusinessFlowSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением critical business flow-тестов.
// SetupSuite prepares the shared infrastructure before executing the critical business flow tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage проверяет кликом каждую видимую CTA-кнопку Obtener tarjeta на лендинге.
// TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage clicks every visible Obtener tarjeta CTA on the landing page.
func (s *Suite) TestAllVisibleObtenerTarjetaButtonsNavigateToCreditPage() {
	initialCTAs := s.collectVisibleObtenerTarjetaButtons()
	s.NotEmpty(initialCTAs, "expected at least one visible 'Obtener tarjeta' CTA on the homepage")

	for index := range initialCTAs {
		index := index
		s.Run(fmt.Sprintf("cta_%d", index+1), func() {
			ctx, cancel := s.NewBrowserContext()
			defer cancel()

			var ctas []testsupport.BrowserCTA
			var currentURL string

			err := chromedp.Run(ctx,
				smoke.NavigateWithoutWaiting(s.URL("/es")),
				chromedp.WaitReady("body", chromedp.ByQuery),
				testsupport.WaitForVisibleObtenerTarjetaCTA(),
				chromedp.Evaluate(testsupport.VisibleObtenerTarjetaButtonsJS, &ctas),
			)
			s.Require().NoError(err)
			s.Require().Greater(len(ctas), index)
			s.Contains(ctas[index].Href, "/es/card/credit")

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
			err = chromedp.Run(ctx, chromedp.Evaluate(clickScript, &clicked))
			s.Require().NoError(err)
			s.True(clicked)

			err = chromedp.Run(ctx,
				smoke.WaitForTrueExpression(`window.location.pathname === "/es/card/credit"`, s.Runtime.Cfg.BrowserTimeout),
				chromedp.Location(&currentURL),
			)
			s.Require().NoError(err)
			s.Contains(currentURL, "/es/card/credit")
		})
	}
}

// collectVisibleObtenerTarjetaButtons собирает все видимые CTA Obtener tarjeta на лендинге для дальнейшего клика.
// collectVisibleObtenerTarjetaButtons collects all visible Obtener tarjeta CTAs on the landing page for further clicking.
func (s *Suite) collectVisibleObtenerTarjetaButtons() []testsupport.BrowserCTA {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var ctas []testsupport.BrowserCTA
	err := chromedp.Run(ctx,
		smoke.NavigateWithoutWaiting(s.URL("/es")),
		chromedp.WaitReady("body", chromedp.ByQuery),
		testsupport.WaitForVisibleObtenerTarjetaCTA(),
		chromedp.Evaluate(testsupport.VisibleObtenerTarjetaButtonsJS, &ctas),
	)
	s.Require().NoError(err)

	return ctas
}
