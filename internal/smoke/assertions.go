package smoke

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/require"
)

// NormalizeWhitespace приводит текст к стабильному виду, убирая лишние пробелы и неразрывные символы.
// NormalizeWhitespace converts text into a stable representation by removing extra whitespace and non-breaking spaces.
func NormalizeWhitespace(value string) string {
	replacer := strings.NewReplacer("\u00a0", " ", "\n", " ", "\r", " ", "\t", " ")
	return strings.Join(strings.Fields(replacer.Replace(value)), " ")
}

// DocumentText возвращает нормализованный текст всего HTML-документа.
// DocumentText returns the normalized text content of the entire HTML document.
func DocumentText(document *goquery.Document) string {
	return NormalizeWhitespace(document.Text())
}

// TextContainsAll проверяет, что нормализованный текст содержит все ожидаемые фрагменты.
// TextContainsAll asserts that normalized text contains every expected fragment.
func TextContainsAll(tb testing.TB, actual string, expected ...string) {
	tb.Helper()

	normalizedActual := strings.ToLower(NormalizeWhitespace(actual))
	for _, item := range expected {
		require.Contains(tb, normalizedActual, strings.ToLower(NormalizeWhitespace(item)))
	}
}

// LinkTargets собирает все href из HTML-документа, чтобы было удобно проверять навигацию.
// LinkTargets collects all href values from an HTML document to simplify navigation checks.
func LinkTargets(document *goquery.Document) []string {
	targets := make([]string, 0)

	document.Find("a[href]").Each(func(_ int, selection *goquery.Selection) {
		href, exists := selection.Attr("href")
		if exists {
			targets = append(targets, href)
		}
	})

	return targets
}
