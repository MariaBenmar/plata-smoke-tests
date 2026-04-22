# Banco Plata Smoke Tests

Набор smoke-тестов для публичного сайта [bancoplata.mx](https://bancoplata.mx/), написанный на Go и `testify`.

Проект ориентирован на быстрый регрессионный прогон ключевых публичных страниц Banco Plata и разбит на несколько рабочих suite'ов:

- `business_sanity` — базовая бизнес-логика и ключевые публичные бизнес-сигналы без браузера.
- `critical_business_flow` — browser-based проверки самых критичных конверсионных переходов.
- `functional_smoke` — объединённый smoke для browser-интерактивности и footer sanity: header-навигация, FAQ-controls, CTA/secondary actions, footer categories, metadata, телефоны и email.
- `footer_click_audit` — более тяжёлый browser-based audit для кликабельности footer social/store/legal links.
- `UI/UX` — навигация, CTA, контакты поддержки и trust-сигналы.
- `Performance` — лёгкие проверки доступности и времени ответа.
- `Negative` — обработка невалидных маршрутов, методов, протокола HTTP и валидации формы заявки.

## Что внутри

- `internal/smoke` — конфигурация, HTTP-клиенты, DOM-хелперы и общие assertions.
- `internal/testsupport` — общий test framework, runtime и browser DTO для обычных и Allure suite'ов.
- `tests/<suite>` — обычные smoke-suite'ы на `testify`, разложенные по директориям.
- `alluretests/<suite>` — Allure suite'ы, также разложенные по директориям.
- `docs/SMOKE_TEST_STRATEGY.md` — стратегия, scope и допущения.
- `docs/TEST_CASES.md` — матрица smoke-сценариев.
- `docs/ALLURE_REPORTING.md` — запуск и публикация Allure-отчётов.
- `Makefile` — быстрые команды для локального запуска.

## Предварительные требования

- Go `1.22+`
- Google Chrome или Chromium для browser-based тестов
- Allure CLI для генерации HTML-отчёта из raw results
- Доступ в интернет до `https://bancoplata.mx`

## Быстрый старт

```bash
go mod tidy
make test
```

Запуск отдельных групп:

```bash
make test-business-sanity
make test-critical-business-flow
make test-functional-smoke
make test-footer-click-audit
make test-footer
make test-uiux
make test-performance
make test-negative
make test-allure
```

## Переменные окружения

- `BASE_URL` — базовый URL сайта, по умолчанию `https://bancoplata.mx`
- `HTTP_TIMEOUT` — timeout HTTP-клиента, по умолчанию `15s`
- `PERF_TOTAL_BUDGET` — общий бюджет ответа, по умолчанию `8s`
- `PERF_TTFB_BUDGET` — бюджет TTFB, по умолчанию `4s`
- `MAX_HTML_BYTES` — верхняя граница размера HTML, по умолчанию `3000000`
- `SMOKE_USER_AGENT` — кастомный User-Agent
- `CHROME_BIN` — путь до Chrome/Chromium, если браузер не находится автоматически
- `BROWSER_TIMEOUT` — timeout browser-based тестов, по умолчанию `45s`
- `BROWSER_HEADLESS` — запуск браузера в headless режиме, по умолчанию `true`
- `BROWSER_VIEWPORT_WIDTH` — ширина viewport, по умолчанию `1440`
- `BROWSER_VIEWPORT_HEIGHT` — высота viewport, по умолчанию `2200`
- `ALLURE_OUTPUT_FOLDER` — имя папки с raw Allure results, по умолчанию `allure-results`
- `ALLURE_OUTPUT_PATH` — директория, где будет создана папка с raw Allure results

Пример:

```bash
BASE_URL=https://bancoplata.mx PERF_TOTAL_BUDGET=10s make test
```

## Замечания по стабильности

- Smoke-набор построен на публичных страницах `/`, `/es`, `/es/faq`, `/es/app`, `/es/security`, `/es/legal`, `/es/card/credit`.
- Контент сайта был просмотрен и зафиксирован как опорный для сценариев `18 апреля 2026`.
- `critical_business_flow` проверяет все видимые CTA `Obtener tarjeta` на лендинге с переходом на `/es/card/credit`.
- `functional_smoke` объединяет header links, FAQ accordion/dropdown controls, CTA/secondary actions и быстрые footer checks через `make test-functional-smoke`.
- `footer_click_audit` отдельно гоняет длительный click audit по social/store/legal footer-элементам через `make test-footer-click-audit`.
- Browser-based negative сценарии по-прежнему проверяют валидацию телефонной формы на `/es/card/credit`.
- Allure-раннер вынесен в отдельный build-tag `allure`, чтобы основной `go test ./...` оставался быстрым и не дублировал smoke-прогон.
- Performance-пороги сделаны умеренными, чтобы набор подходил для регулярных прогонов и не был слишком хрупким.

## Allure

Raw results:

```bash
make test-allure
```

HTML report:

```bash
make allure-report
make allure-open
```

Подробности и CI-вариант описаны в [docs/ALLURE_REPORTING.md](/Users/mariiabm/Projects/Plata/docs/ALLURE_REPORTING.md).

## Git-ready

В проект добавлены:

- `go.mod`
- `.gitignore`
- `Makefile`
- документация для запуска и сопровождения

После установки Go и зависимостей проект готов к публикации в git-репозиторий.
