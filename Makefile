.DEFAULT_GOAL := help

DICT := internal/morph/ipadic
DICT_URL := https://files.pythonhosted.org/packages/e7/4e/c459f94d62a0bef89f866857bc51b9105aff236b83928618315b41a26b7b/ipadic-1.0.0.tar.gz
DICT_SHA256 := f5923d31eca6131acaaf18ed28d8998665b1347b640d3a6476f64650e9a71c07
TOOLS := -modfile=tools/go.mod
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: dict
dict: $(DICT)/sys.dic ## download the dictionary that go:embed needs

$(DICT)/sys.dic:
	@mkdir -p $(DICT) bin
	curl --proto '=https' -fsSL -o bin/ipadic.tar.gz $(DICT_URL)
	echo "$(DICT_SHA256)  bin/ipadic.tar.gz" | shasum -a 256 -c
	tar -xzf bin/ipadic.tar.gz -C $(DICT) --strip-components 3 ipadic-1.0.0/ipadic/dicdir
	touch $@

.PHONY: build
build: $(DICT)/sys.dic ## build the binary
	CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$(VERSION)" -o bin/katanuki ./cmd/katanuki

.PHONY: test
test: $(DICT)/sys.dic ## run all tests
	go vet ./...
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go test -race ./internal/cli

.PHONY: bench
bench: $(DICT)/sys.dic ## run the benchmarks
	@go test -run '^$$' -bench . -benchmem -cpu 1 ./...

.PHONY: lint
lint: $(DICT)/sys.dic ## run linter and vulnerability check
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
licenses: $(DICT)/sys.dic ## collect the licenses to distribute with the binary
	mkdir -p bin/licenses
	go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/katanuki | sort -u | while read -r module dir; do \
		for file in "$$dir"/LICENSE "$$dir"/NOTICE "$$dir"/licenses/*.txt; do \
			[ ! -f "$$file" ] || install -m 644 "$$file" "bin/licenses/$$(echo "$$module" | tr / -)-$$(basename "$$file")" || exit 1; \
		done; \
	done
	install -m 644 "$$(go env GOROOT)/LICENSE" bin/licenses/go-LICENSE
	install -m 644 $(DICT)/COPYING bin/licenses/ipadic-COPYING

.PHONY: help
help: ## list commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-20s %s\n", $$1, $$2}'
