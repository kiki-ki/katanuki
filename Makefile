.DEFAULT_GOAL := help

DICT := internal/morph/unidic
DICT_PIN := internal/morph/unidic-requirements.txt
DICT_VERSION := $(shell sed -n 's/^unidic-lite==\([^ ]*\).*/\1/p' $(DICT_PIN))
DICT_SHA256 := $(shell sed -n 's/.*sha256:\([0-9a-f]*\).*/\1/p' $(DICT_PIN))
DICT_SOURCE := bin/unidic-lite-$(DICT_VERSION)
BASE := origin/main
CORPUS_COMMIT := 78a6cd19166cf703ffea32d4a9920de7d3eae994
CORPUS := bin/corpus-$(CORPUS_COMMIT)
DOCUMENTS := $(CORPUS)/content/ja
TOOLS := -modfile=tools/go.mod
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: dict
dict: $(DICT)/sys.dic ## download the dictionary that go:embed needs

$(DICT)/sys.dic: $(DICT_PIN) $(wildcard internal/morph/build/*.go internal/morph/column/*.go)
	@mkdir -p $(DICT) bin
	curl --proto '=https' -fsSL -o $(DICT_SOURCE).tar.gz https://files.pythonhosted.org/packages/source/u/unidic-lite/unidic-lite-$(DICT_VERSION).tar.gz
	echo "$(DICT_SHA256)  $(DICT_SOURCE).tar.gz" | shasum -a 256 -c
	tar -xzf $(DICT_SOURCE).tar.gz -C bin
	go run ./internal/morph/build $(DICT_SOURCE)/unidic_lite/dicdir $(DICT)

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

.PHONY: fuzz
fuzz: $(DICT)/sys.dic ## check random text for 30 seconds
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
	install -m 644 $(DICT)/COPYING bin/licenses/unidic-COPYING
	install -m 644 $(DICT)/BSD bin/licenses/unidic-BSD

.PHONY: help
help: ## list commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-20s %s\n", $$1, $$2}'
