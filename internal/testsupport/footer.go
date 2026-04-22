package testsupport

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const (
	// FooterCategoryNavigation помечает обычные навигационные ссылки в верхней строке footer.
	// FooterCategoryNavigation marks the regular navigational links in the upper footer row.
	FooterCategoryNavigation = "navigation"
	// FooterCategoryPhone помечает телефонные контакты footer.
	// FooterCategoryPhone marks the footer phone contacts.
	FooterCategoryPhone = "phone"
	// FooterCategoryEmail помечает email-ссылки или защищённые email-entry footer.
	// FooterCategoryEmail marks footer email links or protected email entries.
	FooterCategoryEmail = "email"
	// FooterCategorySocial помечает ссылки на социальные сети.
	// FooterCategorySocial marks the social-network links.
	FooterCategorySocial = "social"
	// FooterCategoryStore помечает ссылки на магазины приложений.
	// FooterCategoryStore marks the app-store links.
	FooterCategoryStore = "store"
	// FooterCategoryLegal помечает юридические и регуляторные ссылки footer.
	// FooterCategoryLegal marks the legal and regulatory footer links.
	FooterCategoryLegal = "legal"
	// FooterCategoryLanguage помечает переключатель языка.
	// FooterCategoryLanguage marks the language switcher.
	FooterCategoryLanguage = "language"
	// FooterCategoryOther помечает оставшиеся footer-элементы, которые не попали в явные категории.
	// FooterCategoryOther marks the remaining footer elements that do not fit an explicit category.
	FooterCategoryOther = "other"
)

// FooterElement описывает видимый footer-link с метаданными, нужными для валидации и клика.
// FooterElement describes a visible footer link with metadata required for validation and clicks.
type FooterElement struct {
	Order     int     `json:"order"`
	Text      string  `json:"text"`
	Label     string  `json:"label"`
	Href      string  `json:"href"`
	RawHref   string  `json:"rawHref"`
	Target    string  `json:"target"`
	DocumentY float64 `json:"documentY"`
}

// FooterElementsFromDocument собирает footer-ссылки из HTML-документа для быстрых небраузерных smoke-проверок.
// FooterElementsFromDocument collects footer links from an HTML document for the fast non-browser smoke checks.
func FooterElementsFromDocument(document *goquery.Document) []FooterElement {
	root := document.Find("footer")
	if root.Length() == 0 {
		root = document.Selection
	}

	elements := make([]FooterElement, 0)
	seen := make(map[string]bool)

	root.Find("a[href]").Each(func(_ int, selection *goquery.Selection) {
		element := footerElementFromSelection(selection)
		if strings.TrimSpace(element.Href) == "" {
			return
		}

		key := strings.ToLower(strings.Join([]string{
			strings.TrimSpace(element.Href),
			strings.TrimSpace(element.Target),
			strings.TrimSpace(element.Label),
			strings.TrimSpace(element.Text),
		}, "|"))
		if seen[key] {
			return
		}
		seen[key] = true
		elements = append(elements, element)
	})

	return elements
}

// FooterCorePages возвращает основные публичные страницы, где нужен явный footer smoke coverage.
// FooterCorePages returns the primary public pages that need explicit footer smoke coverage.
func FooterCorePages() []string {
	return []string{"/es", "/es/faq", "/es/app", "/es/security", "/es/legal"}
}

// FooterRequiredCategoriesByPage описывает обязательные footer-категории по ключевым страницам.
// FooterRequiredCategoriesByPage describes the required footer categories for the key pages.
func FooterRequiredCategoriesByPage() map[string][]string {
	return map[string][]string{
		"/es":          {FooterCategoryNavigation, FooterCategoryPhone, FooterCategoryEmail, FooterCategorySocial, FooterCategoryStore, FooterCategoryLegal, FooterCategoryLanguage},
		"/es/faq":      {FooterCategoryNavigation, FooterCategoryPhone, FooterCategoryEmail, FooterCategorySocial, FooterCategoryStore, FooterCategoryLegal, FooterCategoryLanguage},
		"/es/app":      {FooterCategoryNavigation, FooterCategoryPhone, FooterCategoryEmail, FooterCategorySocial, FooterCategoryStore, FooterCategoryLegal, FooterCategoryLanguage},
		"/es/security": {FooterCategoryNavigation, FooterCategoryPhone, FooterCategoryEmail, FooterCategorySocial, FooterCategoryLegal, FooterCategoryLanguage},
		"/es/legal":    {FooterCategoryNavigation, FooterCategoryPhone, FooterCategoryEmail, FooterCategorySocial, FooterCategoryStore, FooterCategoryLegal, FooterCategoryLanguage},
	}
}

// FooterElementName возвращает самое понятное отображаемое имя footer-элемента для логов и шагов.
// FooterElementName returns the most readable display name for a footer element in logs and test steps.
func FooterElementName(element FooterElement) string {
	if strings.TrimSpace(element.Text) != "" {
		return strings.TrimSpace(element.Text)
	}
	if strings.TrimSpace(element.Label) != "" {
		return strings.TrimSpace(element.Label)
	}
	return strings.TrimSpace(element.Href)
}

// FooterElementCategory определяет категорию footer-элемента по href, тексту и label.
// FooterElementCategory determines the footer-element category from the href, text, and label.
func FooterElementCategory(element FooterElement) string {
	lowerHref := strings.ToLower(strings.TrimSpace(element.Href))
	lowerRawHref := strings.ToLower(strings.TrimSpace(element.RawHref))
	lowerText := strings.ToLower(strings.TrimSpace(element.Text))
	lowerLabel := strings.ToLower(strings.TrimSpace(element.Label))
	joinedText := strings.Join([]string{lowerText, lowerLabel}, " ")

	switch {
	case strings.HasPrefix(lowerHref, "tel:"):
		return FooterCategoryPhone
	case strings.HasPrefix(lowerHref, "mailto:") || strings.Contains(lowerHref, "/cdn-cgi/l/email-protection") || strings.Contains(joinedText, "@"):
		return FooterCategoryEmail
	case footerHostMatches(lowerHref, "apps.apple.com", "play.google.com", "appgallery.huawei.com"):
		return FooterCategoryStore
	case footerHostMatches(lowerHref, "instagram.com", "x.com", "twitter.com", "facebook.com", "tiktok.com", "youtube.com", "linkedin.com"):
		return FooterCategorySocial
	case strings.Contains(joinedText, "english") || strings.HasSuffix(lowerRawHref, "/en") || strings.Contains(lowerHref, "/en"):
		return FooterCategoryLanguage
	case footerLooksLegal(lowerHref, lowerText, lowerLabel):
		return FooterCategoryLegal
	case strings.HasPrefix(lowerHref, "http://") || strings.HasPrefix(lowerHref, "https://") || strings.HasPrefix(lowerHref, "/"):
		return FooterCategoryNavigation
	default:
		return FooterCategoryOther
	}
}

// FooterElementsByCategory группирует footer-элементы по функциональным категориям.
// FooterElementsByCategory groups footer elements by their functional categories.
func FooterElementsByCategory(elements []FooterElement) map[string][]FooterElement {
	grouped := make(map[string][]FooterElement)
	for _, element := range elements {
		category := FooterElementCategory(element)
		grouped[category] = append(grouped[category], element)
	}
	return grouped
}

// FooterExpectedSocialHosts возвращает обязательные домены соцсетей для footer smoke coverage.
// FooterExpectedSocialHosts returns the required social-network domains for footer smoke coverage.
func FooterExpectedSocialHosts() []string {
	return []string{
		"instagram.com",
		"x.com",
		"facebook.com",
		"tiktok.com",
		"youtube.com",
		"linkedin.com",
	}
}

// FooterExpectedStoreHosts возвращает обязательные домены app-store ссылок в footer.
// FooterExpectedStoreHosts returns the required app-store domains used by the footer.
func FooterExpectedStoreHosts() []string {
	return []string{
		"apps.apple.com",
		"play.google.com",
		"appgallery.huawei.com",
	}
}

// FooterElementHost возвращает hostname footer-ссылки или пустую строку, если URL не распарсился.
// FooterElementHost returns the hostname of a footer link or an empty string when the URL cannot be parsed.
func FooterElementHost(element FooterElement) string {
	parsed, err := url.Parse(element.Href)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Host)
}

// FooterHostMatchesExpected проверяет, совпадает ли реальный host footer-ссылки с ожидаемым доменом или его поддоменом.
// FooterHostMatchesExpected validates that the real footer-link host matches the expected domain or one of its subdomains.
func FooterHostMatchesExpected(actualHost, expectedHost string) bool {
	actualHost = strings.ToLower(strings.TrimSpace(actualHost))
	expectedHost = strings.ToLower(strings.TrimSpace(expectedHost))
	if actualHost == "" || expectedHost == "" {
		return false
	}
	return actualHost == expectedHost || strings.HasSuffix(actualHost, "."+expectedHost)
}

// FooterEmailIsActionable проверяет, что email footer-ссылка использует mailto или защитный email gateway.
// FooterEmailIsActionable validates that the footer email uses either mailto or a protected email gateway.
func FooterEmailIsActionable(element FooterElement) bool {
	lowerHref := strings.ToLower(strings.TrimSpace(element.Href))
	return strings.HasPrefix(lowerHref, "mailto:") || strings.Contains(lowerHref, "/cdn-cgi/l/email-protection")
}

// FooterContactEntries собирает телефонные и email footer-ссылки из HTML-документа без browser-зависимостей.
// FooterContactEntries collects footer phone and email links from an HTML document without browser dependencies.
func FooterContactEntries(document *goquery.Document) (phones []FooterElement, emails []FooterElement) {
	root := document.Find("footer")
	if root.Length() == 0 {
		root = document.Selection
	}

	seenPhones := make(map[string]bool)
	seenEmails := make(map[string]bool)

	root.Find("a[href]").Each(func(_ int, selection *goquery.Selection) {
		element := footerElementFromSelection(selection)
		switch FooterElementCategory(element) {
		case FooterCategoryPhone:
			key := strings.ToLower(strings.TrimSpace(element.Href))
			if key != "" && !seenPhones[key] {
				seenPhones[key] = true
				phones = append(phones, element)
			}
		case FooterCategoryEmail:
			key := strings.ToLower(strings.TrimSpace(element.Href))
			if key != "" && !seenEmails[key] {
				seenEmails[key] = true
				emails = append(emails, element)
			}
		}
	})

	return phones, emails
}

// FooterMetadataLooksValid проверяет базовую корректность href и target у footer-ссылки.
// FooterMetadataLooksValid validates the basic href and target metadata of a footer link.
func FooterMetadataLooksValid(element FooterElement) bool {
	target := strings.TrimSpace(element.Target)
	return strings.TrimSpace(element.Href) != "" && (target == "" || target == "_blank" || target == "_self")
}

// footerHostMatches помогает распознать известные домены footer-ссылок.
// footerHostMatches helps recognize known footer-link domains.
func footerHostMatches(rawURL string, hosts ...string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Host)
	for _, expected := range hosts {
		if strings.Contains(host, expected) {
			return true
		}
	}
	return false
}

// footerLooksLegal определяет юридические и регуляторные ссылки по тексту и href.
// footerLooksLegal identifies legal and regulatory links from the text and href.
func footerLooksLegal(lowerHref, lowerText, lowerLabel string) bool {
	joined := strings.Join([]string{lowerText, lowerLabel, lowerHref}, " ")
	keywords := []string{
		"términos",
		"terminos",
		"costos",
		"comisiones",
		"contratos",
		"formularios",
		"productos básicos",
		"productos basicos",
		"documentos legales",
		"une",
		"ipab",
		"condusef",
		"privacidad",
		"prime.platacard.mx",
	}
	for _, keyword := range keywords {
		if strings.Contains(joined, keyword) {
			return true
		}
	}
	return false
}

// footerElementFromSelection извлекает базовые footer-метаданные из DOM selection.
// footerElementFromSelection extracts the basic footer metadata from a DOM selection.
func footerElementFromSelection(selection *goquery.Selection) FooterElement {
	href, _ := selection.Attr("href")
	target, _ := selection.Attr("target")
	label, _ := selection.Attr("aria-label")
	if strings.TrimSpace(label) == "" {
		label, _ = selection.Attr("title")
	}
	if strings.TrimSpace(label) == "" {
		label = selectionAccessibleLabel(selection)
	}

	return FooterElement{
		Text:    strings.TrimSpace(selection.Text()),
		Label:   strings.TrimSpace(label),
		Href:    strings.TrimSpace(href),
		RawHref: strings.TrimSpace(href),
		Target:  strings.TrimSpace(target),
	}
}

// selectionAccessibleLabel пытается получить читаемую подпись ссылки из вложенных alt/title элементов.
// selectionAccessibleLabel attempts to derive a readable link label from nested alt/title elements.
func selectionAccessibleLabel(selection *goquery.Selection) string {
	candidates := make([]string, 0)

	selection.Find("img[alt]").Each(func(_ int, image *goquery.Selection) {
		if alt, exists := image.Attr("alt"); exists && strings.TrimSpace(alt) != "" {
			candidates = append(candidates, strings.TrimSpace(alt))
		}
	})
	selection.Find("svg title").Each(func(_ int, title *goquery.Selection) {
		if text := strings.TrimSpace(title.Text()); text != "" {
			candidates = append(candidates, text)
		}
	})

	for _, candidate := range candidates {
		if candidate != "" {
			return candidate
		}
	}

	return ""
}
