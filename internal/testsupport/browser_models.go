package testsupport

import (
	"time"

	"plata-smoke-tests/internal/smoke"

	"github.com/chromedp/chromedp"
)

// VisibleObtenerTarjetaButtonsJS собирает все видимые CTA Obtener tarjeta на лендинге.
// VisibleObtenerTarjetaButtonsJS collects all visible Obtener tarjeta CTAs on the landing page.
const VisibleObtenerTarjetaButtonsJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};

	return [...document.querySelectorAll('a, button')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const anchor = element instanceof HTMLAnchorElement ? element : element.closest('a');
			return {
				text: normalize(element.innerText || element.textContent),
				href: anchor ? anchor.href : '',
				centerX: rect.left + rect.width / 2,
				centerY: rect.top + rect.height / 2,
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
			};
		})
		.filter((item) => item.visible && item.text === 'Obtener tarjeta')
		.sort((left, right) => left.documentY - right.documentY);
})()`

// PhoneValidationStateJS возвращает состояние поля телефона после попытки отправки формы.
// PhoneValidationStateJS returns the phone-input state after attempting to submit the form.
const PhoneValidationStateJS = `(() => {
	const input = document.querySelector('input[type="tel"], input[inputmode="tel"]');
	const continueButton = [...document.querySelectorAll('button')]
		.find((element) => (element.innerText || element.textContent || '').replace(/\s+/g, ' ').trim() === 'Continuar');

	return {
		pathname: window.location.pathname,
		value: input ? input.value : '',
		ariaInvalid: input ? (input.getAttribute('aria-invalid') || '') : '',
		className: input ? input.className : '',
		validationMessage: input ? (input.validationMessage || '') : '',
		invalidCount: document.querySelectorAll('[aria-invalid="true"], input:invalid, textarea:invalid, select:invalid').length,
		buttonDisabled: continueButton ? (continueButton.disabled || continueButton.getAttribute('aria-disabled') === 'true') : false,
		bodyText: (document.body.innerText || '').replace(/\s+/g, ' ').trim(),
	};
})()`

// BrowserCTA описывает видимую CTA-кнопку на лендинге и координаты для клика.
// BrowserCTA describes a visible landing-page CTA and the click coordinates.
type BrowserCTA struct {
	Text      string  `json:"text"`
	Href      string  `json:"href"`
	CenterX   float64 `json:"centerX"`
	CenterY   float64 `json:"centerY"`
	DocumentY float64 `json:"documentY"`
}

// BrowserLink описывает видимую ссылку и её базовые атрибуты для browser-навигации.
// BrowserLink describes a visible link and its basic attributes for browser navigation.
type BrowserLink struct {
	Text      string  `json:"text"`
	Href      string  `json:"href"`
	Target    string  `json:"target"`
	DocumentY float64 `json:"documentY"`
}

// BrowserAction описывает видимое action-элемент с текстом и ссылкой на целевое действие.
// BrowserAction describes a visible action element with text and a linked target action.
type BrowserAction struct {
	Text      string  `json:"text"`
	Href      string  `json:"href"`
	Target    string  `json:"target"`
	DocumentY float64 `json:"documentY"`
}

// PhoneValidationState хранит состояние телефонного поля после попытки отправки формы.
// PhoneValidationState stores the phone-field state after trying to submit the form.
type PhoneValidationState struct {
	Pathname          string `json:"pathname"`
	Value             string `json:"value"`
	AriaInvalid       string `json:"ariaInvalid"`
	ClassName         string `json:"className"`
	ValidationMessage string `json:"validationMessage"`
	InvalidCount      int    `json:"invalidCount"`
	ButtonDisabled    bool   `json:"buttonDisabled"`
	BodyText          string `json:"bodyText"`
}

// FAQControl описывает интерактивный FAQ-элемент, который должен реагировать на клик.
// FAQControl describes an interactive FAQ element that is expected to react to a click.
type FAQControl struct {
	Text             string  `json:"text"`
	ControlID        string  `json:"controlId"`
	Expanded         string  `json:"expanded"`
	Open             bool    `json:"open"`
	Height           float64 `json:"height"`
	TextBytes        int     `json:"textBytes"`
	ContentHeight    float64 `json:"contentHeight"`
	ContentOpacity   string  `json:"contentOpacity"`
	ContentStyle     string  `json:"contentStyle"`
	ContentTextBytes int     `json:"contentTextBytes"`
	DocumentY        float64 `json:"documentY"`
}

// FAQControlChanged определяет, изменилось ли состояние FAQ-control после пользовательского клика.
// FAQControlChanged reports whether the FAQ control state changed after a user click.
func FAQControlChanged(before, after FAQControl) bool {
	return before.Expanded != after.Expanded ||
		before.Open != after.Open ||
		before.Height != after.Height ||
		before.TextBytes != after.TextBytes ||
		before.ContentHeight != after.ContentHeight ||
		before.ContentOpacity != after.ContentOpacity ||
		before.ContentStyle != after.ContentStyle ||
		before.ContentTextBytes != after.ContentTextBytes
}

// WaitForVisibleObtenerTarjetaCTA ждёт появления хотя бы одной видимой CTA Obtener tarjeta.
// WaitForVisibleObtenerTarjetaCTA waits until at least one visible Obtener tarjeta CTA is rendered.
func WaitForVisibleObtenerTarjetaCTA() chromedp.Action {
	return smoke.WaitForTrueExpression(
		`(() => [...document.querySelectorAll('a, button')].some((element) => (element.innerText || element.textContent || '').replace(/\s+/g, ' ').trim() === 'Obtener tarjeta'))()`,
		15*time.Second,
	)
}
