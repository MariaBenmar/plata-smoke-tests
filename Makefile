GO ?= go
ALLURE_RESULTS_DIR ?= allure-results
ALLURE_REPORT_DIR ?= allure-report
ALLURE_OUTPUT_PATH ?= $(CURDIR)

.PHONY: test test-business-sanity test-critical-business-flow test-functional-smoke test-footer-click-audit test-footer test-uiux test-performance test-negative test-allure allure-report allure-open allure-clean fmt tidy

test:
	$(GO) test ./... -v

test-business-sanity:
	$(GO) test ./tests/business_sanity -v

test-critical-business-flow:
	$(GO) test ./tests/critical_business_flow -v

test-functional-smoke:
	$(GO) test ./tests/functional_smoke -v

test-footer-click-audit:
	$(GO) test ./tests/footer_click_audit -v

test-footer:
	$(GO) test ./tests/functional_smoke -run 'TestFunctionalSmokeSuite/(TestCorePagesExposeRequiredFooterElements|TestFooterPhoneAndEmailLinksArePresentAndActionable)' -v
	$(GO) test ./tests/footer_click_audit -v

test-uiux:
	$(GO) test ./tests/uiux -v

test-performance:
	$(GO) test ./tests/performance -v

test-negative:
	$(GO) test ./tests/negative -v

test-allure:
	ALLURE_OUTPUT_FOLDER=$(ALLURE_RESULTS_DIR) ALLURE_OUTPUT_PATH=$(ALLURE_OUTPUT_PATH) $(GO) test -tags=allure ./alluretests/... -v

allure-report:
	allure generate $(ALLURE_RESULTS_DIR) --clean -o $(ALLURE_REPORT_DIR)

allure-open:
	allure open $(ALLURE_REPORT_DIR)

allure-clean:
	rm -rf $(ALLURE_RESULTS_DIR) $(ALLURE_REPORT_DIR)

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy
