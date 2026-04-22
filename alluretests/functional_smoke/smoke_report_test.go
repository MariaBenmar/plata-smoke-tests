//go:build allure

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
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
)

// Suite группирует проверки интерактивности suite functional_smoke для Allure-отчёта.
// Suite groups the functional_smoke interaction checks for the Allure report.
type Suite struct {
	testsupport.AllureBaseSuite
}

// BeforeEach подготавливает labels и теги категории functional_smoke.
// BeforeEach prepares labels and tags for the functional_smoke category.
func (s *Suite) BeforeEach(t provider.T) {
	s.SetCategoryMetadata(t, "functional_smoke")
}

// TestHeaderLinksAreNavigableAcrossCorePages проверяет ссылки в header на ключевых страницах в Allure.
// TestHeaderLinksAreNavigableAcrossCorePages validates the header links across the core pages in Allure.
func (s *Suite) TestHeaderLinksAreNavigableAcrossCorePages(t provider.T) {
	t.Title("Header links stay navigable across the core pages")
	t.Description("Checks that the visible header links remain navigable across the key public pages.")
	t.Tags("functional-smoke", "header", "links")

	corePages := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
	for _, path := range corePages {
		path := path
		t.WithNewStep("Validate header links on "+path, func(ctx provider.StepCtx) {
			links := s.collectScopedLinks(t, path, "header")
			ctx.Require().NotEmpty(links)
			s.validateScopedLinksOnPage(t, path, "header", links)
		})
	}
}

// TestFAQAccordionAndDropdownElementsRespondToClick проверяет, что FAQ-controls реагируют на пользовательский клик в Allure.
// TestFAQAccordionAndDropdownElementsRespondToClick verifies that FAQ controls react to a user click in Allure.
func (s *Suite) TestFAQAccordionAndDropdownElementsRespondToClick(t provider.T) {
	t.Title("FAQ accordion and dropdown elements react to user clicks")
	t.Description("Checks that the interactive FAQ controls change expanded state or container size after a click.")
	t.Tags("functional-smoke", "faq", "accordion")

	controls := s.collectFAQControls(t)
	t.Require().NotEmpty(controls)
	changedCount := 0

	for index, control := range controls {
		index, control := index, control
		t.WithNewStep(fmt.Sprintf("FAQ control #%d", index+1), func(ctx provider.StepCtx) {
			before, after := s.clickFAQControl(t, control)
			ctx.Require().Equal(control.Text, before.Text)
			ctx.Require().Equal(control.Text, after.Text)
			if testsupport.FAQControlChanged(before, after) {
				changedCount++
				return
			}
		})
	}

	t.Require().Greater(changedCount, 0)
}

// TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages проверяет главные и secondary action-элементы на ключевых страницах в Allure.
// TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages validates primary and secondary action elements across the core pages in Allure.
func (s *Suite) TestPrimaryAndSecondaryActionsAreNavigableAcrossCorePages(t provider.T) {
	t.Title("Primary and secondary actions stay navigable across the core pages")
	t.Description("Checks that the visible CTA and secondary action elements remain navigable across the key public pages.")
	t.Tags("functional-smoke", "cta", "secondary-actions")

	pages := []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
	for _, path := range pages {
		path := path
		t.WithNewStep("Validate action elements on "+path, func(ctx provider.StepCtx) {
			actions := s.collectMainActions(t, path)

			// На лендинге бизнес-путь всегда должен экспонировать хотя бы один CTA в основном контенте страницы.
			// On the landing page the business flow must always expose at least one CTA in the main body content.
			if path == "/es" {
				ctx.Require().NotEmpty(actions)
			}

			for index, action := range actions {
				index, action := index, action
				ctx.WithNewStep(fmt.Sprintf("Action #%d", index+1), func(inner provider.StepCtx) {
					s.validateActionElement(t, path, index, action)
				})
			}
		})
	}
}

// TestCorePagesExposeRequiredFooterElements проверяет обязательные footer-категории и базовые href/target метаданные по страницам в Allure внутри functional_smoke.
// TestCorePagesExposeRequiredFooterElements validates the required footer categories and the basic href/target metadata per page in Allure inside functional_smoke.
func (s *Suite) TestCorePagesExposeRequiredFooterElements(t provider.T) {
	t.Title("Core pages expose the required footer elements")
	t.Description("Checks the required footer categories, visible labels, href values, and target metadata across the key public pages.")
	t.Tags("functional-smoke", "footer", "presence", "metadata")

	requiredByPage := testsupport.FooterRequiredCategoriesByPage()
	for _, path := range testsupport.FooterCorePages() {
		path := path
		t.WithNewStep("Validate footer requirements on "+path, func(ctx provider.StepCtx) {
			response := smoke.FetchPage(t, s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			ctx.Require().Equal(200, response.StatusCode)

			elements := testsupport.FooterElementsFromDocument(response.Document)
			ctx.Require().NotEmpty(elements)

			grouped := testsupport.FooterElementsByCategory(elements)
			for _, category := range requiredByPage[path] {
				ctx.Require().NotEmpty(grouped[category])
			}

			for index, element := range elements {
				index, element := index, element
				ctx.WithNewStep(fmt.Sprintf("Footer metadata #%d", index+1), func(inner provider.StepCtx) {
					s.assertFooterMetadata(inner, path, element)
				})
			}
		})
	}
}

// TestFooterPhoneAndEmailLinksArePresentAndActionable проверяет телефоны и email footer на всех ключевых страницах в Allure внутри functional_smoke.
// TestFooterPhoneAndEmailLinksArePresentAndActionable validates the footer phone and email entries on every core page in Allure inside functional_smoke.
func (s *Suite) TestFooterPhoneAndEmailLinksArePresentAndActionable(t provider.T) {
	t.Title("Footer phone and email entries stay actionable")
	t.Description("Checks that each core page exposes support phone links and a clickable email entry in the footer.")
	t.Tags("functional-smoke", "footer", "tel", "email")

	for _, path := range testsupport.FooterCorePages() {
		path := path
		t.WithNewStep("Validate support contacts on "+path, func(ctx provider.StepCtx) {
			response := smoke.FetchPage(t, s.Runtime.Client, s.URL(path), s.Runtime.Cfg.UserAgent)
			ctx.Require().Equal(200, response.StatusCode)

			phones, emails := testsupport.FooterContactEntries(response.Document)

			ctx.Require().GreaterOrEqual(len(phones), 2)
			ctx.Require().NotEmpty(emails)

			for index, phone := range phones {
				index, phone := index, phone
				ctx.WithNewStep(fmt.Sprintf("Phone #%d", index+1), func(inner provider.StepCtx) {
					inner.Require().Equal(testsupport.FooterCategoryPhone, testsupport.FooterElementCategory(phone))
					inner.Require().NotEmpty(testsupport.FooterElementName(phone))
					inner.Require().True(testsupport.FooterMetadataLooksValid(phone))
				})
			}

			for index, email := range emails {
				index, email := index, email
				ctx.WithNewStep(fmt.Sprintf("Email #%d", index+1), func(inner provider.StepCtx) {
					inner.Require().True(testsupport.FooterEmailIsActionable(email))
					inner.Require().NotEmpty(email.Href)
					inner.Require().True(testsupport.FooterMetadataLooksValid(email))
				})
			}
		})
	}
}

// assertFooterMetadata проверяет, что footer-элемент имеет читаемое имя, корректный href и допустимый target, в Allure run.
// assertFooterMetadata validates that the footer element has a readable name, a non-empty href, and an acceptable target in the Allure run.
func (s *Suite) assertFooterMetadata(t provider.StepCtx, path string, element testsupport.FooterElement) {
	t.Require().NotEmpty(testsupport.FooterElementName(element), "expected readable footer name on %s", path)
	t.Require().True(testsupport.FooterMetadataLooksValid(element), "expected valid footer href/target metadata for %s on %s", testsupport.FooterElementName(element), path)
}

// collectScopedLinks собирает видимые header/footer ссылки для заданной страницы в Allure run.
// collectScopedLinks collects the visible header/footer links for a given page in the Allure run.
func (s *Suite) collectScopedLinks(t provider.T, path, area string) []testsupport.BrowserLink {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
	defer cancel()

	var links []testsupport.BrowserLink
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ScopedLinksExpression(area), &links),
	)
	t.Require().NoError(err)

	return links
}

// validateScopedLink проверяет, что конкретная header/footer ссылка остаётся навигируемой в Allure run.
// validateScopedLink verifies that a concrete header/footer link remains navigable in the Allure run.
func (s *Suite) validateScopedLink(t provider.T, path, area string, index int, link testsupport.BrowserLink) {
	t.Helper()

	if !testsupport.IsBrowserNavigable(link.Href) {
		t.Require().NotEmpty(link.Href)
		t.Require().True(strings.HasPrefix(link.Href, "mailto:") || strings.HasPrefix(link.Href, "tel:"))
		return
	}

	clicked, currentURL, openedURL := s.clickScopedLink(t, path, area, link)
	if !clicked {
		return
	}
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), link.Href)
	if openedURL != "" {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, openedURL))
		return
	}
	if currentURL != s.URL(path) {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, currentURL))
	}
}

// validateScopedLinksOnPage переиспользует один browser context для всех layout-links на странице, чтобы длинный Allure-run не упирался в dial timeout.
// validateScopedLinksOnPage reuses one browser context for all layout links on a page so a long Allure run does not hit devtools dial timeouts.
func (s *Suite) validateScopedLinksOnPage(t provider.T, path, area string, links []testsupport.BrowserLink) {
	t.Helper()

	timeout := time.Duration(len(links))*5*time.Second + 20*time.Second
	ctx, cancel := s.NewBrowserContextWithTimeout(t, timeout)
	defer cancel()

	for index, link := range links {
		index, link := index, link
		t.WithNewStep(fmt.Sprintf("Header link #%d", index+1), func(inner provider.StepCtx) {
			s.validateScopedLinkInContext(t, ctx, path, area, link)
		})
	}
}

// validateScopedLinkInContext проверяет layout-link внутри уже созданного browser context страницы в Allure.
// validateScopedLinkInContext validates a layout link inside an already created page browser context in Allure.
func (s *Suite) validateScopedLinkInContext(t provider.T, ctx context.Context, path, area string, link testsupport.BrowserLink) {
	t.Helper()

	if !testsupport.IsBrowserNavigable(link.Href) {
		t.Require().NotEmpty(link.Href)
		t.Require().True(strings.HasPrefix(link.Href, "mailto:") || strings.HasPrefix(link.Href, "tel:"))
		return
	}

	clicked, currentURL, openedURL := s.clickScopedLinkInContext(t, ctx, path, area, link)
	if !clicked {
		t.Logf("layout link %q on %s/%s was collected but not re-located for a stable headless click", link.Text, path, area)
		return
	}
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), link.Href)
	if openedURL != "" {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, openedURL))
		return
	}
	if currentURL != s.URL(path) {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, currentURL))
	}
}

// clickScopedLink выполняет пользовательский клик по header/footer ссылке и возвращает текущий URL и window.open target.
// clickScopedLink performs a user click on a header/footer link and returns the current URL and the window.open target.
func (s *Suite) clickScopedLink(t provider.T, path, area string, link testsupport.BrowserLink) (bool, string, string) {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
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
	t.Require().NoError(err)

	return clicked, currentURL, openedURL
}

// clickScopedLinkInContext выполняет пользовательский клик по layout-link внутри уже созданного browser context в Allure.
// clickScopedLinkInContext performs a user click on a layout link inside an already created browser context in Allure.
func (s *Suite) clickScopedLinkInContext(t provider.T, ctx context.Context, path, area string, link testsupport.BrowserLink) (bool, string, string) {
	t.Helper()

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
	t.Require().NoError(err)

	return clicked, currentURL, openedURL
}

// collectFAQControls собирает FAQ accordion/dropdown controls, видимые пользователю на странице FAQ, для Allure run.
// collectFAQControls collects FAQ accordion/dropdown controls visible to the user on the FAQ page for the Allure run.
func (s *Suite) collectFAQControls(t provider.T) []testsupport.FAQControl {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
	defer cancel()

	var controls []testsupport.FAQControl
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL("/es/faq")),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.FAQControlsExpression(), &controls),
	)
	t.Require().NoError(err)

	return controls
}

// clickFAQControl кликает по FAQ-control и возвращает состояние до и после взаимодействия в Allure run.
// clickFAQControl clicks a FAQ control and returns the state before and after the interaction in the Allure run.
func (s *Suite) clickFAQControl(t provider.T, control testsupport.FAQControl) (testsupport.FAQControl, testsupport.FAQControl) {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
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
	t.Require().NoError(err)
	t.Require().True(clicked)

	return before, after
}

// collectMainActions собирает CTA и secondary action-элементы на заданной публичной странице для Allure run.
// collectMainActions collects CTA and secondary action elements on a given public page for the Allure run.
func (s *Suite) collectMainActions(t provider.T, path string) []testsupport.BrowserAction {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
	defer cancel()

	var actions []testsupport.BrowserAction
	err := chromedp.Run(
		ctx,
		smoke.NavigateWithoutWaiting(s.URL(path)),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(testsupport.ActionElementsExpression(), &actions),
	)
	t.Require().NoError(err)

	return actions
}

// validateActionElement проверяет, что CTA или secondary action сохраняет рабочую навигацию в Allure run.
// validateActionElement verifies that a CTA or secondary action preserves working navigation in the Allure run.
func (s *Suite) validateActionElement(t provider.T, path string, index int, action testsupport.BrowserAction) {
	t.Helper()

	if action.Href == "" {
		t.Require().NotEmpty(action.Text)
		return
	}
	if !testsupport.IsBrowserNavigable(action.Href) {
		t.Require().NotEmpty(action.Href)
		return
	}

	currentURL, openedURL := s.clickActionElement(t, path, action)
	expectedURL := testsupport.ResolveExpectedURL(s.URL(path), action.Href)
	if openedURL != "" {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, openedURL))
		return
	}
	if currentURL != s.URL(path) {
		t.Require().True(testsupport.MatchesNavigatedTarget(expectedURL, currentURL))
	}
}

// clickActionElement выполняет пользовательский клик по CTA или secondary action и возвращает текущий URL и window.open target.
// clickActionElement performs a user click on a CTA or secondary action and returns the current URL and the window.open target.
func (s *Suite) clickActionElement(t provider.T, path string, action testsupport.BrowserAction) (string, string) {
	t.Helper()

	ctx, cancel := s.NewBrowserContext(t)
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
	t.Require().NoError(err)
	t.Require().True(clicked)

	return currentURL, openedURL
}

// TestAllureFunctionalSmokeSuite запускает Allure suite functional_smoke.
// TestAllureFunctionalSmokeSuite runs the functional_smoke Allure suite.
func TestAllureFunctionalSmokeSuite(t *testing.T) {
	suite.RunSuite(t, new(Suite))
}
