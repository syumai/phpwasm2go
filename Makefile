SHA256SUMS := php_wasm2go.sha256
.PHONY: verify-release build

verify-release:
	@set -eu; \
	shasum -a 256 -c $(SHA256SUMS) >/dev/null; \
	files=$$(mktemp); trap 'rm "$$files"' EXIT; \
	find . -name .git -prune -o \( -name '*.go' -o -name '*.s' -o -name 'data.bin*' \) -print | sed 's|^\./||' | LC_ALL=C sort > "$$files"; \
	awk '$$2 ~ /\.(go|s)$$|^data\.bin/ {print $$2}' $(SHA256SUMS) | LC_ALL=C sort | diff -u "$$files" -; \
	echo "Verified $$(wc -l < $(SHA256SUMS)) files"

build:
	CGO_ENABLED=0 go build ./...
