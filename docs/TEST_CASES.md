# Smoke Test Cases

## business_sanity

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| F-01 | Landing offer is visible | `/es` | Есть бренд Banco Plata, оффер по кредитной карте, CTA `Obtener tarjeta`, cashback и блок месяцев без процентов |
| F-02 | FAQ answers acquisition basics | `/es/faq` | Есть `Preguntas frecuentes`, требования `RFC` и `INE`, а также каналы поддержки 24/7 |
| F-03 | Legal disclosures are public | `/es/legal` | Доступны юридические документы, T&C и блок формуляров |

## UI/UX

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| U-01 | Primary navigation is clear | `/es` | Есть разделы `Tarjeta de Crédito`, `App`, `Seguridad`, `FAQ`, CTA и переключатель языка |
| U-02 | Footer is consistent | `/es`, `/es/app`, `/es/faq`, `/es/legal` | На всех страницах отображаются телефоны, email и юридический footer |
| U-03 | Security page builds trust | `/es/security` | Есть trust-сигналы, антифрод блоки и экстренные сценарии |

## critical_business_flow

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| CBF-01 | Every visible Obtener tarjeta CTA opens the application | `/es` | Каждый видимый CTA `Obtener tarjeta` кликом переводит на `/es/card/credit` |

## functional_smoke

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| FS-01 | Header links stay navigable | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | Все видимые ссылки в header открывают корректную навигацию |
| FS-02 | FAQ interactive controls respond to click | `/es/faq` | Все видимые FAQ accordion/dropdown controls меняют состояние после пользовательского клика |
| FS-03 | CTA and secondary actions stay navigable | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | Видимые CTA и secondary action-элементы сохраняют рабочую навигацию |
| FS-04 | Required footer categories are present | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | На странице есть обязательные footer-группы: navigation, phone, email, legal, language и, где требуется, social/store |
| FS-05 | Footer contact links stay actionable | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | В footer есть как минимум 2 `tel:` ссылки и email entry с рабочим href |

## footer_click_audit

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| FCA-01 | Footer social links stay clickable | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | Соцсети в footer остаются видимыми и открывают корректные social targets |
| FCA-02 | Footer store links stay clickable | `/es`, `/es/faq`, `/es/app`, `/es/legal` | App Store, Google Play и Huawei AppGallery badges в footer открывают корректные store targets |
| FCA-03 | Footer legal links stay clickable | `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal` | Юридические и регуляторные footer-ссылки присутствуют и остаются навигируемыми |

## Performance

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| P-01 | Landing response fits budget | `/es` | Страница отвечает `200`, total duration не выше бюджета, TTFB не выше бюджета |
| P-02 | Core pages stay responsive | `/es/*` | Ключевые страницы укладываются в общий smoke SLA |
| P-03 | HTML payload stays reasonable | `/es` | HTML лендинга не пустой и не превышает допустимый размер |

## Negative

| ID | Test | Page | Check |
| --- | --- | --- | --- |
| N-01 | Unknown route fails correctly | `/es/qa-smoke-non-existent-page` | Возвращается клиентская ошибка, а не успешная страница |
| N-02 | Plain HTTP is redirected | `http://bancoplata.mx` | Есть редирект на HTTPS |
| N-03 | Malformed path fails safely | `/es/faq%00` | Битый URL приводит к клиентской ошибке и не открывается как валидная страница |
| N-04 | Empty phone is validated | `/es/card/credit` | Пустое поле телефона после клика `Continuar` остаётся на странице и помечается как невалидное |
| N-05 | Short phone is validated | `/es/card/credit` | Слишком короткий номер телефона не пропускается дальше и помечается как невалидный |

## Suggested CI flow

1. Выполнять `go mod tidy`.
2. Выполнять `make test`.
3. Публиковать отчёт `go test` в job logs.
4. При нестабильности performance-блок запускать его отдельным шагом с тюнингом budget env-переменных.
