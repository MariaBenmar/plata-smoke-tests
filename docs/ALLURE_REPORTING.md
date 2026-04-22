# Allure Reporting

## Цель

Добавить отдельный отчётный слой для smoke-набора Banco Plata без перегрузки обычного `go test ./...`.

Решение построено на официальном [`ozontech/allure-go`](https://github.com/ozontech/allure-go) framework package и запускается через отдельный build-tag `allure`.

## Что добавлено

- папки `alluretests/<suite>/` с Allure suite'ами для категорий `business_sanity`, `critical_business_flow`, `functional_smoke`, `footer_click_audit`, `UI/UX`, `Performance`, `Negative`;
- `Makefile` targets для raw results и HTML-отчёта;
- `.gitignore` для `allure-results/` и `allure-report/`.

## Как запускать

### 1. Сгенерировать raw Allure results

```bash
make test-allure
```

По умолчанию raw results будут записаны в:

```bash
allure-results/
```

### 2. Построить HTML-отчёт

```bash
make allure-report
```

### 3. Открыть HTML-отчёт

```bash
make allure-open
```

## Полезные переменные

- `ALLURE_RESULTS_DIR` — папка с raw results, по умолчанию `allure-results`
- `ALLURE_REPORT_DIR` — папка с собранным HTML-отчётом, по умолчанию `allure-report`
- `ALLURE_OUTPUT_FOLDER` — внутреннее имя results folder для `allure-go`
- `ALLURE_OUTPUT_PATH` — путь, где `allure-go` создаст results folder

Пример кастомного запуска:

```bash
ALLURE_RESULTS_DIR=artifacts/allure-results \
ALLURE_REPORT_DIR=artifacts/allure-report \
make test-allure
```

## CI-рекомендация

Базовый пайплайн:

1. Выполнить `go mod tidy`.
2. Выполнить `make test-allure`.
3. Сохранить `allure-results/` как job artifact.
4. Выполнить `make allure-report` в publish/job-report шаге.
5. Опубликовать `allure-report/` как HTML artifact или static site.

## Архитектурное решение

- обычные smoke-тесты в `tests/` остались на `testify` и подходят для быстрого локального/CI regression run;
- Allure suite'ы в `alluretests/` повторяют те же сценарии, но обогащают прогон шагами, labels и параметрами для отчёта;
- browser-based сценарии не смешаны с основным run по умолчанию, чтобы не удваивать время базовой проверки.
