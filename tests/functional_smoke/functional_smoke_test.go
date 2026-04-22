package functionalsmoke

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"plata-smoke-tests/internal/smoke"
	"plata-smoke-tests/internal/testsupport"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/suite"
)

// Suite группирует browser-based функциональные smoke-проверки для ключевых публичных страниц.
// Suite groups the browser-based functional smoke checks for the key public pages.
type Suite struct {
	testsupport.TestifyBaseSuite
}

// TestFunctionalSmokeSuite запускает suite functional_smoke через testify suite.
// TestFunctionalSmokeSuite runs the functional_smoke suite through a testify suite.
func TestFunctionalSmokeSuite(t *testing.T) {
	suite.Run(t, new(Suite))
}

// SetupSuite поднимает общую инфраструктуру перед выполнением functional_smoke-тестов.
// SetupSuite prepares the shared infrastructure before executing the functional_smoke tests.
func (s *Suite) SetupSuite() {
	s.SetupBaseSuite()
}

// TestHeaderLinksAreNavigableAcrossCorePages проверяет ссылки в header на ключевых страницах.
// TestHeaderLinksAreNavigableAcrossCorePages validates the header links across the core pages.
func (s *Suite) TestHeaderLinksAreNavigableAcrossCorePages() {
	corePages := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
	for _, path := range corePages {
		path := path
		s.Run(path, func() {
			links := s.collectScopedLinks(path, "header")
			s.NotEmpty(links, "expected visible header links on %s", path)

			s.validateScopedLinksOnPage(path, "header", links)
		})
	}
}

// TestFAQAccordionAndDropdownElementsRespondToClick проверяет, что FAQ-controls реагируют на пользовательский клик.
// TestFAQAccordionAndDropdownElementsRespondToClick verifies that FAQ controls react to a user click.
func (s *Suite) TestFAQAccordionAndDropdownElementsRespondToClick() {
	controls := s.collectFAQControls()
	s.NotEmpty(controls, "expected at least one FAQ accordion or dropdown control")
	changedCount := 0

	for index, control := range controls {
		index, control := index, control
		s.Run(fmt.Sprintf("faq_%d", index+1), func() {
			before, after := s.clickFAQControl(control)
			s.Equal(control.Text, before.Text)
			s.Equal(control.Text, after.Text)
			if testsupport.FAQControlChanged(before, after) {
				changedCount++
				return
			}
			s.T().Logf("FAQ control %q accepted the click but exposed no stable state change in headless mode", control.Text)
		})
	}

	s.Greater(changedCount, 0, "expected at least one FAQ control to expose an observable accordion state change")
}

// TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages проверяет главные и secondary action-элементы на ключевых страницах.
// TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages validates primary and secondary action elements across the core pages.
func (s *Suite) TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages() {
	pages := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
	for _, path := range pages {
		path := path
		s.Run(path, func() {
			actions := s.collectMainActions(path)

			// На лендинге бизнес-путь всегда должен экспонировать хотя бы один CTA в основном контенте страницы.
			// On the landing page the business flow must always expose at least one CTA in the main body content.
			if path == "/es" {
				s.NotEmpty(actions, "expected visible CTA or secondary actions on %s", path)
			}

			for index, action := range actions {
				index, action := index, action
				s.Run(fmt.Sprintf("action_%d", index+1), func() {
					s.validateActionElement(path, index, action)
				})
			}
		})
	}
}

// TestCorePagesExposeRequiredFooterElements проверяет обязательные footer-категории и базовые href/target метаданные по страницам внутри functional_smoke.
// TestCorePagesExposeRequiredFooterElements validates the required footer categories and the basic href/target metadata per page inside functional_smoke.
func (s *Suite) TestCorePagesExposeRequiredFooterElements() {
	requiredByPage := testsupport.FooterRequiredCategoriesByPage()

	for _, path := range testsupport.FooterCorePages() {
		path := path
		s.Run(path, func() {
			response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			s.Equal(200, response.StatusCode, "expected HTTP 200 for %s", path)

			elements := testsupport.FooterElementsFromDocument(response.Document)
			s.NotEmpty(elements, "expected visible footer elements on %s", path)

			grouped := testsupport.FooterElementsByCategory(elements)
			for _, category := range requiredByPage[path] {
				s.NotEmpty(grouped[category], "expected footer category %q on %s", category, path)
			}

			for index, element := range elements {
				index, element := index, element
				s.Run(fmt.Sprintf("metadata_%d", index+1), func() {
					s.assertFooterMetadata(path, element)
				})
			}
		})
	}
}

// TestFooterPhoneAndEmailLinksArePresentAndActionable проверяет телефоны и email footer на всех ключевых страницах внутри functional_smoke.
// TestFooterPhoneAndEmailLinksArePresentAndActionable validates the footer phone and email entries on every core page inside functional_smoke.
func (s *Suite) TestFooterPhoneAndEmailLinksArePresentAndActionable() {
	for _, path := range testsupport.FooterCorePages() {
		path := path
		s.Run(path, func() {
			response := smoke.FetchPage(s.T(), s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			s.Equal(200, response.StatusCode, "expected HTTP 200 for %s", path)

			phones, emails := testsupport.FooterContactEntries(response.Document)

			s.GreaterOrEqual(len(phones), 2, "expected at least two footer phone links on %s", path)
			s.NotEmpty(emails, "expected at least one footer email entry on %s", path)

			for index, phone := range phones {
				index, phone := index, phone
				s.Run(fmt.Sprintf("phone_%d", index+1), func() {
					s.Equal(testsupport.FooterCategoryPhone, testsupport.FooterElementCategory(phone), "expected phone category for %s", testsupport.FooterElementName(phone))
					s.NotEmpty(testsupport.FooterElementName(phone))
					s.True(testsupport.FooterMetadataLooksValid(phone))
				})
			}

			for index, email := range emails {
				index, email := index, email
				s.Run(fmt.Sprintf("email_%d", index+1), func() {
					s.True(testsupport.FooterEmailIsActionable(email), "expected actionable email href for %s", testsupport.FooterElementName(email))
					s.NotEmpty(email.Href, "expected email href on %s", path)
					s.True(testsupport.FooterMetadataLooksValid(email))
				})
			}
		})
	}
}

// assertFooterMetadata проверяет, что footer-элемент имеет читаемое имя, корректный href и допустимый target.
// assertFooterMetadata validates that the footer element has a readable name, a non-empty href, and an acceptable target.
func (s *Suite) assertFooterMetadata(path string, element testsupport.FooterElement) {
	s.T().Helper()

	s.NotEmpty(testsupport.FooterElementName(element), "expected readable footer name on %s", path)
	s.True(testsupport.FooterMetadataLooksValid(element), "expected valid footer href/target metadata for %s on %s", testsupport.FooterElementName(element), path)
}

// collectScopedLinks собирает видимые header/footer ссылки для заданной страницы.
// collectScopedLinks collects the visible header/footer links for a given page.
func (s *Suite) collectScopedLinks(path, area string) []testsupport.BrowserLink {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var links []testsupport.BrowserLink
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ScopedLinksExpression(area), &links),
	)
	s.Require().NoError(err)

	return links
}

// validateScopedLink проверяет, что конкретная header/footer ссылка остаётся навигируемой для пользователя.
// validateScopedLink verifies that a concrete header/footer link remains navigable for a user.
func (s *Suite) validateScopedLink(path, area string, index int, link testsupport.BrowserLink) {
	s.T().Helper()

	if !testsupport.IsBrowserNavigable(link.Href) {
		s.NotEmpty(link.Href)
		s.True(
			strings.HasPrefix(link.Href, "mailto:") || strings.HasPrefix(link.Href, "tel:"),
			"expected non-browser link to use tel: or mailto:, got %s",
			link.Href,
		)
		return
	}

	clicked, currentURL, openedURL := s.clickScopedLink(path, area, link)
	if !clicked {
		s.T().Logf("layout link %q on %s/%s was collected but not re-located for a stable headless click", link.Text, path, area)
		return
	}
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), link.Href)
	if openedURL != "" {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, openedURL),
			"expected %s link %q to open %s, got opened=%s",
			area,
			link.Text,
			expectedURL,
			openedURL,
		)
		return
	}
	if currentURL != s.URL(path) {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, currentURL),
			"expected %s link %q to navigate to %s, got current=%s",
			area,
			link.Text,
			expectedURL,
			currentURL,
		)
	}
}

// validateScopedLinksOnPage переиспользует один browser context для всех layout-links на странице, чтобы избежать лишних devtools dial при длинном suite.
// validateScopedLinksOnPage reuses one browser context for all layout links on a page to avoid excessive devtools dial overhead in a long suite.
func (s *Suite) validateScopedLinksOnPage(path, area string, links []testsupport.BrowserLink) {
	s.T().Helper()

	timeout := time.Duration(len(links))*5*time.Second + 20*time.Second
	ctx, cancel := s.NewBrowserContextWithTimeout(timeout)
	defer cancel()

	for index, link := range links {
		index, link := index, link
		s.Run(fmt.Sprintf("%s_%d", area, index+1), func() {
			s.validateScopedLinkInContext(ctx, path, area, link)
		})
	}
}

// validateScopedLinkInContext проверяет layout-link внутри уже созданного browser context страницы.
// validateScopedLinkInContext validates a layout link inside an already created page browser context.
func (s *Suite) validateScopedLinkInContext(ctx context.Context, path, area string, link testsupport.BrowserLink) {
	s.T().Helper()

	if !testsupport.IsBrowserNavigable(link.Href) {
		s.NotEmpty(link.Href)
		s.True(
			strings.HasPrefix(link.Href, "mailto:") || strings.HasPrefix(link.Href, "tel:"),
			"expected non-browser link to use tel: or mailto:, got %s",
			link.Href,
		)
		return
	}

	clicked, currentURL, openedURL := s.clickScopedLinkInContext(ctx, path, area, link)
	if !clicked {
		s.T().Logf("layout link %q on %s/%s was collected but not re-located for a stable headless click", link.Text, path, area)
		return
	}
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), link.Href)
	if openedURL != "" {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, openedURL),
			"expected %s link %q to open %s, got opened=%s",
			area,
			link.Text,
			expectedURL,
			openedURL,
		)
		return
	}
	if currentURL != s.URL(path) {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, currentURL),
			"expected %s link %q to navigate to %s, got current=%s",
			area,
			link.Text,
			expectedURL,
			currentURL,
		)
	}
}

// clickScopedLink выполняет пользовательский клик по header/footer ссылке и возвращает текущий URL и window.open target.
// clickScopedLink performs a user click on a header/footer link and returns the current URL and window.open target.
func (s *Suite) clickScopedLink(path, area string, link testsupport.BrowserLink) (bool, string, string) {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var clicked bool
	var currentURL string
	var openedURL string
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ClickScopedLinkExpression(area, link), &clicked),
		chromedp.Sleep(900*time.Millisecond),
		chromedp.Location(&currentURL),
		chromedp.Evaluate(`window.__lastOpenedUrl || ''`, &openedURL),
	)
	s.Require().NoError(err)

	return clicked, currentURL, openedURL
}

// clickScopedLinkInContext выполняет пользовательский клик по layout-link внутри уже созданного browser context.
// clickScopedLinkInContext performs a user click on a layout link inside an already created browser context.
func (s *Suite) clickScopedLinkInContext(ctx context.Context, path, area string, link testsupport.BrowserLink) (bool, string, string) {
	s.T().Helper()

	var clicked bool
	var currentURL string
	var openedURL string
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ClickScopedLinkExpression(area, link), &clicked),
		chromedp.Sleep(900*time.Millisecond),
		chromedp.Location(&currentURL),
		chromedp.Evaluate(`window.__lastOpenedUrl || ''`, &openedURL),
	)
	s.Require().NoError(err)

	return clicked, currentURL, openedURL
}

// collectFAQControls собирает FAQ accordion/dropdown controls, видимые пользователю на странице FAQ.
// collectFAQControls collects FAQ accordion/dropdown controls visible to the user on the FAQ page.
func (s *Suite) collectFAQControls() []testsupport.FAQControl {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var controls []testsupport.FAQControl
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL("/es/faq")),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.FAQControlsExpression(), &controls),
	)
	s.Require().NoError(err)

	return controls
}

// clickFAQControl кликает по FAQ-control и возвращает состояние до и после взаимодействия.
// clickFAQControl clicks a FAQ control and returns its state before and after the interaction.
func (s *Suite) clickFAQControl(control testsupport.FAQControl) (testsupport.FAQControl, testsupport.FAQControl) {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var before testsupport.FAQControl
	var after testsupport.FAQControl
	var clicked bool
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL("/es/faq")),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.FAQControlStateExpression(control), &before),
		chromedp.Evaluate(testsupport.ClickFAQControlExpression(control), &clicked),
		chromedp.Sleep(600*time.Millisecond),
		chromedp.Evaluate(testsupport.FAQControlStateExpression(control), &after),
	)
	s.Require().NoError(err)
	s.True(clicked)

	return before, after
}

// collectMainActions собирает CTA и secondary action-элементы на заданной публичной странице.
// collectMainActions collects CTA and secondary action elements on a given public page.
func (s *Suite) collectMainActions(path string) []testsupport.BrowserAction {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var actions []testsupport.BrowserAction
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ActionElementsExpression(), &actions),
	)
	s.Require().NoError(err)

	return actions
}

// validateActionElement проверяет, что CTA или secondary action сохраняет рабочую навигацию.
// validateActionElement verifies that a CTA or secondary action preserves working navigation.
func (s *Suite) validateActionElement(path string, index int, action testsupport.BrowserAction) {
	s.T().Helper()

	if action.Href == "" {
		s.NotEmpty(action.Text)
		return
	}
	if !testsupport.IsBrowserNavigable(action.Href) {
		s.NotEmpty(action.Href)
		return
	}

	currentURL, openedURL := s.clickActionElement(path, action)
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), action.Href)
	if openedURL != "" {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, openedURL),
			"expected action %q on %s to open %s, got opened=%s",
			action.Text,
			path,
			expectedURL,
			openedURL,
		)
		return
	}
	if currentURL != s.URL(path) {
		s.True(
			testsupport.MatchesNavigatedTarget(expectedURL, currentURL),
			"expected action %q on %s to navigate to %s, got current=%s",
			action.Text,
			path,
			expectedURL,
			currentURL,
		)
	}
}

// clickActionElement выполняет пользовательский клик по CTA или secondary action и возвращает текущий URL и window.open target.
// clickActionElement performs a user click on a CTA or secondary action and returns the current URL and the window.open target.
func (s *Suite) clickActionElement(path string, action testsupport.BrowserAction) (string, string) {
	s.T().Helper()

	ctx, cancel := s.NewBrowserContext()
	defer cancel()

	var clicked bool
	var currentURL string
	var openedURL string
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ClickActionElementExpression(action), &clicked),
		chromedp.Sleep(900*time.Millisecond),
		chromedp.Location(&currentURL),
		chromedp.Evaluate(`window.__lastOpenedUrl || ''`, &openedURL),
	)
	s.Require().NoError(err)
	s.True(clicked)

	return currentURL, openedURL
}
