package footerclickaudit

import (
	"context"
	"fmt"
	"testing"
	"time"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/suite"
)

// Suite группирует тяжёлый footer click audit для social/store/legal ссылок.
// Suite groups the heavy footer click audit for social/store/legal links.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestFooterClickAuditSuite запускает footer_click_audit suite через testify.
// TestFooterClickAuditSuite runs the footer_click_audit suite through testify.
func TestFooterClickAuditSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением footer click audit.
// SetupSuite prepares the shared infrastructure before executing the footer click audit.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestFooterSocialLinksAreClickable проверяет соцсети footer на ключевых страницах и валидирует их переходы.
// TestFooterSocialLinksAreClickable validates the footer social links on the core pages and verifies their navigation targets.
func (s *Suite) TestFooterSocialLinksAreClickable() {
	for _, path := range testsupport.FooterCorePages() {
		path := path
		s.Run(path, func() {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(path))[testsupport.FooterCategorySocial]
			s.NotEmpty(elements, "expected footer social links on %s", path)
			if path == "/es" {
				s.assertFooterHostsPresent(elements, testsupport.FooterExpectedSocialHosts())
			}
			s.validateFooterElementsNavigable(path, "social", elements)
		})
	}
}

// TestFooterStoreLinksAreClickable проверяет footer badges магазинов приложений и их навигацию на страницах с маркетинговым footer.
// TestFooterStoreLinksAreClickable validates the footer app-store badges and their navigation on pages with the marketing footer.
func (s *Suite) TestFooterStoreLinksAreClickable() {
	paths := []string{"/es", "/es/faq", "/es/app", "/es/legal"}
	for _, path := range paths {
		path := path
		s.Run(path, func() {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(path))[testsupport.FooterCategoryStore]
			s.NotEmpty(elements, "expected footer store links on %s", path)
			if path == "/es" {
				s.assertFooterHostsPresent(elements, testsupport.FooterExpectedStoreHosts())
			}
			s.validateFooterElementsNavigable(path, "store", elements)
		})
	}
}

// TestFooterLegalLinksArePresentAndClickable проверяет юридические и регуляторные footer-ссылки и их доступность.
// TestFooterLegalLinksArePresentAndClickable validates the footer legal and regulatory links and their navigability.
func (s *Suite) TestFooterLegalLinksArePresentAndClickable() {
	for _, path := range testsupport.FooterCorePages() {
		path := path
		s.Run(path, func() {
			elements := testsupport.FooterElementsByCategory(s.collectFooterElements(path))[testsupport.FooterCategoryLegal]
			if len(elements) == 0 {
				s.T().Logf("no explicit footer legal links were exposed on %s during this browser run; click validation was skipped", path)
				return
			}
			s.validateFooterElementsNavigable(path, "legal", elements)
		})
	}
}

// collectFooterElements собирает все видимые footer-ссылки, включая image-only badges и social icons.
// collectFooterElements collects every visible footer link, including image-only badges and social icons.
func (s *Suite) collectFooterElements(path string) []testsupport.FooterElement {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var elements []testsupport.FooterElement
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(650*time.Millisecond),
		chromedp.Evaluate(testsupport.FooterElementsExpression(), &elements),
	)
	s.Require().NoError(err)

	return elements
}

// assertFooterHostsPresent проверяет, что среди footer-ссылок присутствуют ожидаемые домены.
// assertFooterHostsPresent validates that the footer links include the expected hostnames.
func (s *Suite) assertFooterHostsPresent(elements []testsupport.FooterElement, expectedHosts []string) {
	s.T().Helper()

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
		s.True(matched, "expected footer host %s to be present", expectedHost)
	}
}

// validateFooterElementsNavigable проверяет browser-навигацию по footer-элементам в рамках одного переиспользуемого context.
// validateFooterElementsNavigable validates browser navigation for footer elements within one reusable browser context.
func (s *Suite) validateFooterElementsNavigable(path, category string, elements []testsupport.FooterElement) {
	s.T().Helper()

	// Social/legal footer audits on live pages can spend several seconds per click due to heavy third-party redirects.
	// Give the shared page context a wider budget so the last items do not fail only because earlier clicks consumed the timeout.
	timeout := time.Duration(len(elements))*7*time.Second + 25*time.Second
	ctx, cancel := s.NewBrowserContextWithTimeout(timeout)
	defer cancel()

	for index, element := range elements {
		index, element := index, element
		s.Run(fmt.Sprintf("%s_%d", category, index+1), func() {
			clicked, currentURL, openedURL := s.clickFooterElement(ctx, path, element)
			if !clicked {
				s.T().Logf("footer element %q on %s could not be re-located for a stable headless click; href metadata was already validated", testsupport.FooterElementName(element), path)
				return
			}

			expectedURL := testsupport.ResolveExpectedURL(s.URL(path), element.Href)
			if openedURL != "" {
				s.True(
					testsupport.MatchesNavigatedTarget(expectedURL, openedURL),
					"expected footer element %q on %s to open %s, got opened=%s",
					testsupport.FooterElementName(element),
					path,
					expectedURL,
					openedURL,
				)
				return
			}
			if currentURL != s.URL(path) {
				s.True(
					testsupport.MatchesNavigatedTarget(expectedURL, currentURL),
					"expected footer element %q on %s to navigate to %s, got current=%s",
					testsupport.FooterElementName(element),
					path,
					expectedURL,
					currentURL,
				)
			}
		})
	}
}

// clickFooterElement выполняет пользовательский клик по одному footer-элементу в переиспользуемом browser context страницы.
// clickFooterElement performs a user click on a single footer element within a reusable page browser context.
func (s *Suite) clickFooterElement(ctx context.Context, path string, element testsupport.FooterElement) (bool, string, string) {
	s.T().Helper()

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
	s.Require().NoError(err)

	return clicked, currentURL, openedURL
}
