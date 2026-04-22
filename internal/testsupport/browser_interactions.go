package testsupport

import (
	"fmt"
	"net/url"
	"strings"
)

const scopedLinksTemplateJS = `(() => {
	const area = %q;
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isHeader = (element, documentY) => !!element.closest('header, nav') || documentY <= 180;
	const isFooter = (element, documentY) => !!element.closest('footer') || documentY >= document.body.scrollHeight - Math.max(window.innerHeight, 500);
	const seen = new Set();

	return [...document.querySelectorAll('a[href]')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const rawHref = (element.getAttribute('href') || '').trim();
			return {
				text: normalize(element.innerText || element.textContent),
				href: rawHref ? (element.href || '') : '',
				target: element.getAttribute('target') || '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				header: isHeader(element, window.scrollY + rect.top),
				footer: isFooter(element, window.scrollY + rect.top),
			};
		})
			.filter((item) => {
				if (!item.visible || !item.href || !item.text) {
					return false;
				}
				return area === 'header' ? item.header : item.footer;
		})
		.filter((item) => {
			const key = [item.text, item.href, item.target].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		})
		.sort((left, right) => left.documentY - right.documentY);
})()`

const clickScopedLinkTemplateJS = `(() => {
	const area = %q;
	const targetText = %q;
	const targetHref = %q;
	const targetWindow = %q;
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isHeader = (element, documentY) => !!element.closest('header, nav') || documentY <= 180;
	const isFooter = (element, documentY) => !!element.closest('footer') || documentY >= document.body.scrollHeight - Math.max(window.innerHeight, 500);
	const seen = new Set();
	const links = [...document.querySelectorAll('a[href]')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const rawHref = (element.getAttribute('href') || '').trim();
			return {
				element,
				text: normalize(element.innerText || element.textContent),
				href: rawHref ? (element.href || '') : '',
				target: element.getAttribute('target') || '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				header: isHeader(element, window.scrollY + rect.top),
				footer: isFooter(element, window.scrollY + rect.top),
			};
		})
			.filter((item) => {
				if (!item.visible || !item.href || !item.text) {
					return false;
				}
				return area === 'header' ? item.header : item.footer;
		})
		.filter((item) => {
			const key = [item.text, item.href, item.target].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		});
	const target = links.find((item) => item.text === targetText && item.href === targetHref && item.target === targetWindow);
	if (!target) {
		return false;
	}
	window.__lastOpenedUrl = '';
	window.open = (url) => {
		window.__lastOpenedUrl = String(url || '');
		return null;
	};
	target.element.scrollIntoView({block: 'center'});
	target.element.click();
	return true;
})()`

const footerElementsJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isFooter = (element, documentY) => !!element.closest('footer') || documentY >= document.body.scrollHeight - Math.max(window.innerHeight, 500);
	const accessibleLabel = (element) => {
		const parts = [
			normalize(element.getAttribute('aria-label') || ''),
			normalize(element.getAttribute('title') || ''),
			normalize(element.innerText || element.textContent || ''),
			...([...element.querySelectorAll('img[alt]')].map((image) => normalize(image.getAttribute('alt') || ''))),
			...([...element.querySelectorAll('svg title')].map((title) => normalize(title.textContent || ''))),
		].filter(Boolean);
		return parts[0] || '';
	};
	const seen = new Set();

	return [...document.querySelectorAll('a[href]')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const rawHref = (element.getAttribute('href') || '').trim();
			return {
				text: normalize(element.innerText || element.textContent),
				label: accessibleLabel(element),
				href: rawHref ? (element.href || '') : '',
				rawHref,
				target: element.getAttribute('target') || '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				footer: isFooter(element, window.scrollY + rect.top),
			};
		})
		.filter((item) => item.footer && item.visible && item.href)
		.filter((item) => {
			const key = [item.href, item.target, item.label, item.text].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		})
		.sort((left, right) => left.documentY - right.documentY)
		.map((item, index) => ({...item, order: index + 1}));
})()`

const clickFooterElementTemplateJS = `(() => {
	const targetOrder = %d;
	const targetText = %q;
	const targetLabel = %q;
	const targetHref = %q;
	const targetWindow = %q;
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isFooter = (element, documentY) => !!element.closest('footer') || documentY >= document.body.scrollHeight - Math.max(window.innerHeight, 500);
	const accessibleLabel = (element) => {
		const parts = [
			normalize(element.getAttribute('aria-label') || ''),
			normalize(element.getAttribute('title') || ''),
			normalize(element.innerText || element.textContent || ''),
			...([...element.querySelectorAll('img[alt]')].map((image) => normalize(image.getAttribute('alt') || ''))),
			...([...element.querySelectorAll('svg title')].map((title) => normalize(title.textContent || ''))),
		].filter(Boolean);
		return parts[0] || '';
	};
	const seen = new Set();
	const candidates = [...document.querySelectorAll('a[href]')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const rawHref = (element.getAttribute('href') || '').trim();
			return {
				element,
				text: normalize(element.innerText || element.textContent),
				label: accessibleLabel(element),
				href: rawHref ? (element.href || '') : '',
				target: element.getAttribute('target') || '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				footer: isFooter(element, window.scrollY + rect.top),
			};
		})
		.filter((item) => item.footer && item.visible && item.href)
		.filter((item) => {
			const key = [item.href, item.target, item.label, item.text].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		})
		.sort((left, right) => left.documentY - right.documentY)
		.map((item, index) => ({...item, order: index + 1}));
	const selected = candidates.find((candidate) =>
		(
			targetOrder > 0 &&
			candidate.order === targetOrder &&
			candidate.href === targetHref &&
			candidate.target === targetWindow
		) ||
		(
			candidate.href === targetHref &&
			candidate.target === targetWindow &&
			((targetLabel && candidate.label === targetLabel) || (targetText && candidate.text === targetText) || (!targetLabel && !targetText))
		)
	);
	if (!selected) {
		return false;
	}
	window.__lastOpenedUrl = '';
	window.open = (url) => {
		window.__lastOpenedUrl = String(url || '');
		return null;
	};
	selected.element.scrollIntoView({block: 'center'});
	selected.element.click();
	return true;
})()`

const actionElementsJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isActionText = (text) => /^(obtener|conoce|solicita|descarga|consulta|aprende|ver|abre|continuar)/i.test(text);
	const seen = new Set();

	return [...document.querySelectorAll('a[href], button')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const anchor = element instanceof HTMLAnchorElement ? element : element.closest('a');
			const rawHref = anchor ? (anchor.getAttribute('href') || '').trim() : '';
			return {
				text: normalize(element.innerText || element.textContent),
				href: rawHref && anchor ? anchor.href : '',
				target: anchor ? (anchor.getAttribute('target') || '') : '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				inLayoutChrome: !!element.closest('header, nav, footer'),
			};
		})
		.filter((item) => item.visible && !item.inLayoutChrome && item.text && isActionText(item.text))
		.filter((item) => {
			const key = [item.text, item.href, item.target].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		})
		.sort((left, right) => left.documentY - right.documentY);
})()`

const clickActionElementTemplateJS = `(() => {
	const targetText = %q;
	const targetHref = %q;
	const targetWindow = %q;
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isActionText = (text) => /^(obtener|conoce|solicita|descarga|consulta|aprende|ver|abre|continuar)/i.test(text);
	const seen = new Set();
	const actions = [...document.querySelectorAll('a[href], button')]
		.map((element) => {
			const rect = element.getBoundingClientRect();
			const anchor = element instanceof HTMLAnchorElement ? element : element.closest('a');
			const rawHref = anchor ? (anchor.getAttribute('href') || '').trim() : '';
			return {
				element,
				text: normalize(element.innerText || element.textContent),
				href: rawHref && anchor ? anchor.href : '',
				target: anchor ? (anchor.getAttribute('target') || '') : '',
				documentY: window.scrollY + rect.top,
				visible: isVisible(element),
				inLayoutChrome: !!element.closest('header, nav, footer'),
			};
		})
		.filter((item) => item.visible && !item.inLayoutChrome && item.text && isActionText(item.text))
		.filter((item) => {
			const key = [item.text, item.href, item.target].join('|');
			if (seen.has(key)) {
				return false;
			}
			seen.add(key);
			return true;
		})
		.sort((left, right) => left.documentY - right.documentY);
	const selected = actions.find((item) => item.text === targetText && item.href === targetHref && item.target === targetWindow);
	if (!selected) {
		return false;
	}
	window.__lastOpenedUrl = '';
	window.open = (url) => {
		window.__lastOpenedUrl = String(url || '');
		return null;
	};
	selected.element.scrollIntoView({block: 'center'});
	selected.element.click();
	return true;
})()`

const faqControlsJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const resolveContent = (control, wrapper) => {
		const controlsId = control.getAttribute('aria-controls');
		if (controlsId) {
			const byId = document.getElementById(controlsId);
			if (byId) {
				return byId;
			}
		}
		return wrapper.querySelector('[data-testid="content"]') || null;
	};
	const isQuestion = (text) => text.startsWith('¿') || text.endsWith('?');
	const controlSelector = 'button, summary, [role="button"], [aria-expanded], h3, h4';
	const candidates = [];
	const seen = new Set();

	for (const element of document.querySelectorAll(controlSelector)) {
		const control = element.closest('button, summary, [role="button"], [aria-expanded]') || element;
		const text = normalize(element.innerText || element.textContent || control.innerText || control.textContent);
		const style = window.getComputedStyle(control);
		const rect = control.getBoundingClientRect();
		if (!text || !isQuestion(text) || !isVisible(control) || !!control.closest('header, nav, footer')) {
			continue;
		}
		const clickable = control.matches('button, summary, [role="button"], [aria-expanded]') || style.cursor === 'pointer' || typeof control.onclick === 'function';
		if (!clickable) {
			continue;
		}
		const wrapper = control.closest('[data-testid^="accordion-"], details, li, section, article, div') || control.parentElement || control;
		const content = resolveContent(control, wrapper);
		const key = text + '|' + rect.top;
		if (seen.has(key)) {
			continue;
		}
		seen.add(key);
		const contentStyle = content ? window.getComputedStyle(content) : null;
		candidates.push({
			text,
			expanded: control.getAttribute('aria-expanded') || '',
			open: control.closest('details') ? control.closest('details').open : false,
			height: wrapper.getBoundingClientRect().height,
			textBytes: normalize(wrapper.innerText || '').length,
			contentHeight: content ? content.getBoundingClientRect().height : 0,
			contentOpacity: contentStyle ? contentStyle.opacity : '',
			contentStyle: content ? (content.getAttribute('style') || '') : '',
			contentTextBytes: content ? normalize(content.innerText || '').length : 0,
			documentY: window.scrollY + rect.top,
		});
	}

	return candidates.sort((left, right) => left.documentY - right.documentY);
})()`

const faqControlStateTemplateJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const resolveContent = (control, wrapper) => {
		const controlsId = control.getAttribute('aria-controls');
		if (controlsId) {
			const byId = document.getElementById(controlsId);
			if (byId) {
				return byId;
			}
		}
		return wrapper.querySelector('[data-testid="content"]') || null;
	};
	const isQuestion = (text) => text.startsWith('¿') || text.endsWith('?');
	const targetControlId = %q;
	const targetText = %q;
	const controlSelector = 'button, summary, [role="button"], [aria-expanded], h3, h4';
	const candidates = [];
	const seen = new Set();

	for (const element of document.querySelectorAll(controlSelector)) {
		const control = element.closest('button, summary, [role="button"], [aria-expanded]') || element;
		const text = normalize(element.innerText || element.textContent || control.innerText || control.textContent);
		const style = window.getComputedStyle(control);
		const rect = control.getBoundingClientRect();
		if (!text || !isQuestion(text) || !isVisible(control) || !!control.closest('header, nav, footer')) {
			continue;
		}
		const clickable = control.matches('button, summary, [role="button"], [aria-expanded]') || style.cursor === 'pointer' || typeof control.onclick === 'function';
		if (!clickable) {
			continue;
		}
		const wrapper = control.closest('[data-testid^="accordion-"], details, li, section, article, div') || control.parentElement || control;
		const key = text + '|' + rect.top;
		if (seen.has(key)) {
			continue;
		}
		seen.add(key);
		const content = resolveContent(control, wrapper);
		candidates.push({
			control,
			wrapper,
			content,
			text,
			controlId: control.getAttribute('aria-controls') || control.id || '',
			documentY: window.scrollY + rect.top,
		});
	}

	candidates.sort((left, right) => left.documentY - right.documentY);
	const selected = candidates.find((candidate) => (targetControlId && candidate.controlId === targetControlId) || candidate.text === targetText);
	if (!selected) {
		return { text: '', controlId: '', expanded: '', open: false, height: 0, textBytes: 0, contentHeight: 0, contentOpacity: '', contentStyle: '', contentTextBytes: 0, documentY: 0 };
	}
	const contentStyle = selected.content ? window.getComputedStyle(selected.content) : null;
	return {
		text: selected.text,
		controlId: selected.controlId,
		expanded: selected.control.getAttribute('aria-expanded') || '',
		open: selected.control.closest('details') ? selected.control.closest('details').open : false,
		height: selected.wrapper.getBoundingClientRect().height,
		textBytes: normalize(selected.wrapper.innerText || '').length,
		contentHeight: selected.content ? selected.content.getBoundingClientRect().height : 0,
		contentOpacity: contentStyle ? contentStyle.opacity : '',
		contentStyle: selected.content ? (selected.content.getAttribute('style') || '') : '',
		contentTextBytes: selected.content ? normalize(selected.content.innerText || '').length : 0,
		documentY: selected.documentY,
	};
})()`

const clickFAQControlTemplateJS = `(() => {
	const normalize = (value) => (value || '').replace(/\s+/g, ' ').trim();
	const isVisible = (element) => {
		const style = window.getComputedStyle(element);
		const rect = element.getBoundingClientRect();
		return style.display !== 'none' && style.visibility !== 'hidden' && style.opacity !== '0' && rect.width > 0 && rect.height > 0;
	};
	const isQuestion = (text) => text.startsWith('¿') || text.endsWith('?');
	const targetControlId = %q;
	const targetText = %q;
	const controlSelector = 'button, summary, [role="button"], [aria-expanded], h3, h4';
	const candidates = [];
	const seen = new Set();

	for (const element of document.querySelectorAll(controlSelector)) {
		const control = element.closest('button, summary, [role="button"], [aria-expanded]') || element;
		const text = normalize(element.innerText || element.textContent || control.innerText || control.textContent);
		const style = window.getComputedStyle(control);
		const rect = control.getBoundingClientRect();
		if (!text || !isQuestion(text) || !isVisible(control) || !!control.closest('header, nav, footer')) {
			continue;
		}
		const clickable = control.matches('button, summary, [role="button"], [aria-expanded]') || style.cursor === 'pointer' || typeof control.onclick === 'function';
		if (!clickable) {
			continue;
		}
		const key = text + '|' + rect.top;
		if (seen.has(key)) {
			continue;
		}
		seen.add(key);
		candidates.push({
			control,
			text,
			controlId: control.getAttribute('aria-controls') || control.id || '',
			documentY: window.scrollY + rect.top,
		});
	}

	candidates.sort((left, right) => left.documentY - right.documentY);
	const selected = candidates.find((candidate) => (targetControlId && candidate.controlId === targetControlId) || candidate.text === targetText);
	if (!selected) {
		return false;
	}
	selected.control.scrollIntoView({block: 'center'});
	selected.control.click();
	return true;
})()`

// ScopedLinksExpression строит JS-выражение для сбора видимых header/footer ссылок.
// ScopedLinksExpression builds a JS expression for collecting visible header/footer links.
func ScopedLinksExpression(area string) string {
	return fmt.Sprintf(scopedLinksTemplateJS, area)
}

// ClickScopedLinkExpression строит JS-выражение для клика по конкретной header/footer ссылке.
// ClickScopedLinkExpression builds a JS expression for clicking a concrete header/footer link.
func ClickScopedLinkExpression(area string, link BrowserLink) string {
	return fmt.Sprintf(clickScopedLinkTemplateJS, area, link.Text, link.Href, link.Target)
}

// ActionElementsExpression строит JS-выражение для сбора CTA и secondary action-элементов.
// ActionElementsExpression builds a JS expression for collecting CTA and secondary action elements.
func ActionElementsExpression() string {
	return actionElementsJS
}

// FooterElementsExpression строит JS-выражение для сбора всех видимых footer-ссылок, включая image-only badges и social icons.
// FooterElementsExpression builds a JS expression for collecting every visible footer link, including image-only badges and social icons.
func FooterElementsExpression() string {
	return footerElementsJS
}

// ClickFooterElementExpression строит JS-выражение для клика по конкретному footer-элементу.
// ClickFooterElementExpression builds a JS expression for clicking a concrete footer element.
func ClickFooterElementExpression(element FooterElement) string {
	return fmt.Sprintf(clickFooterElementTemplateJS, element.Order, element.Text, element.Label, element.Href, element.Target)
}

// ClickActionElementExpression строит JS-выражение для клика по конкретному CTA или secondary action.
// ClickActionElementExpression builds a JS expression for clicking a concrete CTA or secondary action.
func ClickActionElementExpression(action BrowserAction) string {
	return fmt.Sprintf(clickActionElementTemplateJS, action.Text, action.Href, action.Target)
}

// FAQControlsExpression строит JS-выражение для сбора FAQ accordion/dropdown controls.
// FAQControlsExpression builds a JS expression for collecting FAQ accordion/dropdown controls.
func FAQControlsExpression() string {
	return faqControlsJS
}

// FAQControlStateExpression строит JS-выражение для чтения состояния FAQ-control по устойчивым атрибутам.
// FAQControlStateExpression builds a JS expression for reading the FAQ control state by stable attributes.
func FAQControlStateExpression(control FAQControl) string {
	return fmt.Sprintf(faqControlStateTemplateJS, control.ControlID, control.Text)
}

// ClickFAQControlExpression строит JS-выражение для клика по FAQ-control по устойчивым атрибутам.
// ClickFAQControlExpression builds a JS expression for clicking a FAQ control by stable attributes.
func ClickFAQControlExpression(control FAQControl) string {
	return fmt.Sprintf(clickFAQControlTemplateJS, control.ControlID, control.Text)
}

// IsBrowserNavigable определяет, может ли headless browser валидно обработать ссылку как навигацию.
// IsBrowserNavigable reports whether a headless browser can validate the link as a navigation target.
func IsBrowserNavigable(rawURL string) bool {
	return strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") || strings.HasPrefix(rawURL, "/")
}

// ResolveExpectedURL нормализует относительный или абсолютный href в ожидаемый абсолютный URL.
// ResolveExpectedURL normalizes a relative or absolute href into the expected absolute URL.
func ResolveExpectedURL(baseURL, href string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	target, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(target).String()
}

// MatchesNavigatedTarget сравнивает итоговую навигацию с ожидаемой целью с учётом query и hash различий.
// MatchesNavigatedTarget compares the resulting navigation with the expected target while tolerating query and hash differences.
func MatchesNavigatedTarget(expectedURL, actualURL string) bool {
	if expectedURL == "" || actualURL == "" {
		return false
	}
	expected, err := url.Parse(expectedURL)
	if err != nil {
		return strings.Contains(actualURL, expectedURL)
	}
	actual, err := url.Parse(actualURL)
	if err != nil {
		return strings.Contains(actualURL, expected.Path)
	}
	if expected.Scheme != "" && actual.Scheme != "" && expected.Scheme != actual.Scheme {
		return false
	}
	if expected.Host != "" && actual.Host != "" && expected.Host != actual.Host {
		return false
	}
	return actual.Path == expected.Path || strings.HasPrefix(actual.Path, expected.Path) || strings.Contains(actualURL, expected.Path)
}
