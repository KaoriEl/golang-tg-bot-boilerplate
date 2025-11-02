GOLANGCI_LINT_VERSION := "v2.2.2"

init:
	go mod tidy

run:
	go run ./cmd/main.go

install-lint-deps:
	(which golangci-lint > /dev/null) || curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin $(GOLANGCI_LINT_VERSION)

lint: install-lint-deps
	golangci-lint run ./...

lint-fix: install-lint-deps
	golangci-lint run ./... --fix

test:
	go test -v -race -cover ./...

.PHONY: init run generate lint lint-fix install-lint-deps