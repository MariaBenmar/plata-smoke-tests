package smoke

import (
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/require"
)

// Response хранит ключевые данные HTTP-ответа, нужные для smoke-проверок.
// Response stores the important HTTP response data required by the smoke checks.
type Response struct {
	RequestURL string
	FinalURL   string
	StatusCode int
	Headers    http.Header
	Duration   time.Duration
	TTFB       time.Duration
	Body       []byte
	Document   *goquery.Document
}

// NewClient создаёт HTTP-клиент со стандартным следованием редиректам.
// NewClient creates an HTTP client that follows redirects by default.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
	}
}

// NewNoRedirectClient создаёт HTTP-клиент, который возвращает первый редирект как есть.
// NewNoRedirectClient creates an HTTP client that returns the first redirect response as-is.
func NewNoRedirectClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// FetchPage выполняет GET-запрос и возвращает разобранный HTML-документ вместе с метриками ответа.
// FetchPage performs a GET request and returns the parsed HTML document together with response metrics.
func FetchPage(tb testing.TB, client *http.Client, rawURL, userAgent string) Response {
	return DoRequest(tb, client, http.MethodGet, rawURL, nil, userAgent)
}

// DoRequest выполняет произвольный HTTP-запрос и собирает статус, тело, TTFB и DOM.
// DoRequest executes an arbitrary HTTP request and collects status, body, TTFB, and DOM data.
func DoRequest(tb testing.TB, client *http.Client, method, rawURL string, body io.Reader, userAgent string) Response {
	tb.Helper()

	request := NewRequest(tb, method, rawURL, body, userAgent)

	var firstByteAt time.Time
	trace := &httptrace.ClientTrace{
		GotFirstResponseByte: func() {
			firstByteAt = time.Now()
		},
	}
	request = request.WithContext(httptrace.WithClientTrace(request.Context(), trace))

	startedAt := time.Now()
	response, err := client.Do(request)
	require.NoError(tb, err)
	defer response.Body.Close()

	payload, err := io.ReadAll(response.Body)
	require.NoError(tb, err)

	totalDuration := time.Since(startedAt)
	ttfb := totalDuration
	if !firstByteAt.IsZero() {
		ttfb = firstByteAt.Sub(startedAt)
	}

	return Response{
		RequestURL: rawURL,
		FinalURL:   response.Request.URL.String(),
		StatusCode: response.StatusCode,
		Headers:    response.Header.Clone(),
		Duration:   totalDuration,
		TTFB:       ttfb,
		Body:       payload,
		Document:   MustDocument(tb, payload),
	}
}

// NewRequest создаёт запрос с разумными заголовками для публичного веб-сайта.
// NewRequest builds a request with sensible headers for a public website.
func NewRequest(tb testing.TB, method, rawURL string, body io.Reader, userAgent string) *http.Request {
	tb.Helper()

	request, err := http.NewRequest(method, rawURL, body)
	require.NoError(tb, err)

	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	request.Header.Set("Accept-Language", "es-MX,es;q=0.9,en;q=0.8")

	return request
}

// MustDocument преобразует HTML в goquery-документ и завершает тест при ошибке парсинга.
// MustDocument converts HTML into a goquery document and fails the test when parsing fails.
func MustDocument(tb testing.TB, body []byte) *goquery.Document {
	tb.Helper()

	document, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	require.NoError(tb, err)

	return document
}
