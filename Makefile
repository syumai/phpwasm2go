PHP_WASM_REPO     ?= syumai/php-wasm
PHP_WASM_VERSION  ?= v0.1.1
PHP_WASM_WORKFLOW ?= $(PHP_WASM_REPO)/.github/workflows/release.yml

TARBALL     := php_wasm2go.tar.gz
SHA256SUMS  := php_wasm2go.sha256
PROVENANCE  := php_wasm2go.sigstore.json
RELEASE_URL := https://github.com/$(PHP_WASM_REPO)/releases/download/$(PHP_WASM_VERSION)
FETCH       := curl -fsSL --retry 3 --proto '=https' --tlsv1.2
VERIFY      := GH_TOKEN= GITHUB_TOKEN= gh attestation verify --repo $(PHP_WASM_REPO) --signer-workflow $(PHP_WASM_WORKFLOW) --source-ref refs/tags/$(PHP_WASM_VERSION)

.PHONY: bundle download verify verify-release verify-attestation build

# Authenticate both release assets before extracting any files.
bundle: download
	$(MAKE) verify

download:
	@set -eu; \
	tmp=$$(mktemp -d); trap 'rm -r "$$tmp"' EXIT; \
	for asset in $(TARBALL) $(SHA256SUMS) $(PROVENANCE); do \
		$(FETCH) -o "$$tmp/$$asset" "$(RELEASE_URL)/$$asset"; \
	done; \
	for asset in $(TARBALL) $(SHA256SUMS); do \
		$(VERIFY) --bundle "$$tmp/$(PROVENANCE)" "$$tmp/$$asset"; \
	done; \
	mkdir "$$tmp/tree"; tar xzf "$$tmp/$(TARBALL)" -C "$$tmp/tree"; \
	(cd "$$tmp/tree" && shasum -a 256 -c "../$(SHA256SUMS)" >/dev/null); \
	cp -R "$$tmp/tree/." .; cp "$$tmp/$(SHA256SUMS)" .

verify: verify-attestation verify-release

# A signed manifest authenticates every checked digest in a single gh invocation.
verify-attestation:
	@set -eu; \
	tmp=$$(mktemp -d); bundle=$$tmp/$(PROVENANCE); trap 'rm -r "$$tmp"' EXIT; \
	$(FETCH) -o "$$bundle" "$(RELEASE_URL)/$(PROVENANCE)"; \
	$(VERIFY) --bundle "$$bundle" $(SHA256SUMS)

verify-release:
	@set -eu; \
	shasum -a 256 -c $(SHA256SUMS) >/dev/null; \
	files=$$(mktemp); trap 'rm "$$files"' EXIT; \
	find . -name .git -prune -o \( -name '*.go' -o -name '*.s' -o -name 'data.bin*' \) -print | sed 's|^\./||' | LC_ALL=C sort > "$$files"; \
	awk '$$2 ~ /\.(go|s)$$|^data\.bin/ {print $$2}' $(SHA256SUMS) | LC_ALL=C sort | diff -u "$$files" -; \
	echo "Verified $$(wc -l < $(SHA256SUMS)) files"

build:
	CGO_ENABLED=0 go build ./...
