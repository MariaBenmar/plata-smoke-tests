//go:build allure

package footerclickaudit

import (
	"context"
	"fmt"
	"testing"
	"time"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует тяжёлый Allure footer click audit для social/store/legal ссылок.
// Suite groups the heavy Allure footer click audit for social/store/legal links.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги категории footer_click_audit.
// BeforeEach prepares the labels and tags for the footer_click_audit category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "footer_click_audit")
}

// TestFooterSocialLinksAreClickable проверяет соцсети footer и их переходы в Allure.
// TestFooterSocialLinksAreClickable validates the footer social links and their navigation in Allure.
func (s *Suite) TestFooterSocialLinksAreClickable(t provider.T) {
	t.Title("Footer social links stay clickable")
	t.Description("Checks that the footer social links remain visible and navigate to the expected social destinations.")
	t.Tags("footer", "click-audit", "social", "click")

	for _, path := range testsupport.FooterCorePages() {
		path := path
		t.WithNewStep("Validate social footer links on "+path, func(ctx provider.StepCtx) {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(t, path))[testsupport.FooterCategorySocial]
			ctx.Require().NotEmpty(elements)
			if path == "/es" {
				s.assertFooterHostsPresent(ctx, elements, testsupport.FooterExpectedSocialHosts())
			}
			s.validateFooterElementsNavigable(t, path, "social", elements)
		})
	}
}

// TestFooterStoreLinksAreClickable проверяет footer badges магазинов приложений и их навигацию в Allure.
// TestFooterStoreLinksAreClickable validates the footer app-store badges and their navigation in Allure.
func (s *Suite) TestFooterStoreLinksAreClickable(t provider.T) {
	t.Title("Footer store links stay clickable")
	t.Description("Checks that the footer app-store badges remain visible and navigate to the expected store destinations.")
	t.Tags("footer", "click-audit", "store", "click")

	paths := []string{"/es", "/es/faq", "/es/app", "/es/legal"}
	for _, path := range paths {
		path := path
		t.WithNewStep("Validate store footer links on "+path, func(ctx provider.StepCtx) {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(t, path))[testsupport.FooterCategoryStore]
			ctx.Require().NotEmpty(elements)
			if path == "/es" {
				s.assertFooterHostsPresent(ctx, elements, testsupport.FooterExpectedStoreHosts())
			}
			s.validateFooterElementsNavigable(t, path, "store", elements)
		})
	}
}

// TestFooterLegalLinksArePresentAndClickable проверяет юридические и регуляторные footer-ссылки и их переходы в Allure.
// TestFooterLegalLinksArePresentAndClickable validates the footer legal and regulatory links and their navigation in Allure.
func (s *Suite) TestFooterLegalLinksArePresentAndClickable(t provider.T) {
	t.Title("Footer legal links stay present and clickable")
	t.Description("Checks that the footer legal and regulatory links stay visible and navigable across the key public pages.")
	t.Tags("footer", "click-audit", "legal", "click")

	for _, path := range testsupport.FooterCorePages() {
		path := path
		t.WithNewStep("Validate legal footer links on "+path, func(ctx provider.StepCtx) {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(t, path))[testsupport.FooterCategoryLegal]
			if len(elements) == 0 {
				return
			}
			s.validateFooterElementsNavigable(t, path, "legal", elements)
		})
	}
}

// collectFooterElements собирает все видимые footer-ссылки, включая image-only badges и social icons, для Allure.
// collectFooterElements collects every visible footer link, including image-only badges and social icons, for Allure.
func (s *Suite) collectFooterElements(t provider.T, path string) []testsupport.FooterElement {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
	defer cancel()

	var elements []testsupport.FooterElement
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(650*time.Millisecond),
		chromedp.Evaluate(testsupport.FooterElementsExpression(), &elements),
	)
	t.Require().NoError(err)

	return elements
}

// assertFooterHostsPresent проверяет, что среди footer-ссылок присутствуют ожидаемые домены, в Allure run.
// assertFooterHostsPresent validates that the footer links include the expected hostnames in the Allure run.
func (s *Suite) assertFooterHostsPresent(t provider.StepCtx, elements []testsupport.FooterElement, expectedHosts []string) {
	hosts := make(map[string]bool)
	for _, element := range elements {
		hosts[testsupport.FooterElementHost(element)] = true
	}
	for _, expectedHost := range expectedHosts {
		matched := false
		for actualHost := range hosts {
			if testsupport.FooterHostMatchesExpected(actualHost, expectedHost) {
				matched = true
				break
			}
		}
		t.Require().True(matched, "expected footer host %s to be present", expectedHost)
	}
}

// validateFooterElementsNavigable проверяет browser-навигацию по footer-элементам в рамках одного reusable context для Allure.
// validateFooterElementsNavigable validates browser navigation for footer elements within one reusable context for Allure.
func (s *Suite) validateFooterElementsNavigable(t provider.T, path, category string, elements []testsupport.FooterElement) {
	t.Helper()

	timeout := time.Duration(len(elements))*4*time.Second + 15*time.Second
	ctx, cancel := s.NewBrowserContextWithTimeout(t, timeout)
	defer cancel()

	for index, element := range elements {
		index, element := index, element
		t.WithNewStep(fmt.Sprintf("%s #%d", category, index+1), func(ctxStep provider.StepCtx) {
			clicked, currentURL, openedURL := s.clickFooterElement(t, ctx, path, element)
			if !clicked {
				return
			}

			expectedURL := testsupport.ResolveExpectedURL(s.URL(path), element.Href)
			if openedURL != "" {
				ctxStep.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, openedURL))
				return
			}
			if currentURL != s.URL(path) {
				ctxStep.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, currentURL))
			}
		})
	}
}

// clickFooterElement выполняет пользовательский клик по одному footer-элементу в переиспользуемом browser context для Allure.
// clickFooterElement performs a user click on a single footer element within a reusable browser context for Allure.
func (s *Suite) clickFooterElement(t provider.T, ctx context.Context, path string, element testsupport.FooterElement) (bool, string, string) {
	t.Helper()

	var clicked bool
	var currentURL string
	var openedURL string
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(650*time.Millisecond),
		chromedp.Evaluate(testsupport.ClickFooterElementExpression(element), &clicked),
		chromedp.Sleep(250*time.Millisecond),
		chromedp.Location(&currentURL),
		chromedp.Evaluate(`window.__lastOpenedUrl || ''`, &openedURL),
	)
	t.Require().NoError(err)

	return clicked, currentURL, openedURL
}

// TestAllureFooterClickAuditSuite запускает Allure suite footer_click_audit.
// TestAllureFooterClickAuditSuite runs the footer_click_audit Allure suite.
func TestAllureFooterClickAuditSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
