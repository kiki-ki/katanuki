.DEFAULT_GOAL := help

BASE := origin/main
CORPUS_COMMIT := 78a6cd19166cf703ffea32d4a9920de7d3eae994
CORPUS := bin/corpus-$(CORPUS_COMMIT)
DOCUMENTS := $(CORPUS)/content/ja
TOOLS := -modfile=tools/go.mod
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build
build: ## build the binary
	CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$(VERSION)" -o bin/katanuki ./cmd/katanuki

.PHONY: test
test: ## run all tests
	go vet ./...
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go test -race ./internal/cli

.PHONY: bench
bench: ## run the benchmarks
	@go test -run '^$$' -bench . -benchmem -cpu 1 ./...

.PHONY: fuzz
fuzz: ## check random text for 30 seconds
	go test ./internal/engine -run '^$$' -fuzz FuzzCheck -fuzztime 30s

$(DOCUMENTS):
	git init -q $(CORPUS)
	git -C $(CORPUS) sparse-checkout set content/ja
	git -C $(CORPUS) fetch -q --depth 1 --filter=blob:none https://github.com/kubernetes/website $(CORPUS_COMMIT)
	git -C $(CORPUS) checkout -q FETCH_HEAD

.PHONY: compare
compare: build $(DOCUMENTS) ## compare findings and fixes on real documents with BASE, a commit
	[ -d bin/base ] || git clone -q --shared --no-checkout . bin/base
	git -C bin/base checkout -q --detach $$(git rev-parse --verify $(BASE)^{commit})
	$(MAKE) -C bin/base build
	@go run ./internal/compare bin/base/bin/katanuki bin/katanuki $(DOCUMENTS) bin/compare
	@git diff --no-index --shortstat bin/compare/base/docs bin/compare/head/docs || true
	@echo "to read the changes: git diff --no-index bin/compare/base bin/compare/head"

.PHONY: lint
lint: ## run linter and vulnerability check
	go tool $(TOOLS) golangci-lint run
	go tool $(TOOLS) govulncheck ./...

.PHONY: tidy
tidy: ## tidy go.mod of the module and of the tools
	go mod tidy
	cd tools && go mod tidy

.PHONY: snapshot
snapshot: ## build the release archives without publishing
	go tool $(TOOLS) goreleaser release --snapshot --clean

.PHONY: goreleaser-version
goreleaser-version: ## print the goreleaser version pinned in tools/go.mod
	@go list $(TOOLS) -m -f '{{.Version}}' github.com/goreleaser/goreleaser/v2

.PHONY: licenses
licenses: ## collect the licenses to distribute with the binary
	mkdir -p bin/licenses
	go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/katanuki | sort -u | while read -r module dir; do \
		for file in "$$dir"/LICENSE "$$dir"/NOTICE "$$dir"/licenses/*.txt; do \
			[ ! -f "$$file" ] || install -m 644 "$$file" "bin/licenses/$$(echo "$$module" | tr / -)-$$(basename "$$file")" || exit 1; \
		done; \
	done
	install -m 644 "$$(go env GOROOT)/LICENSE" bin/licenses/go-LICENSE

.PHONY: help
help: ## list commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-20s %s\n", $$1, $$2}'
