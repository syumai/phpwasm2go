# phpwasm2go core

PHP 8.6.1 configured with `--disable-all`, translated through Wasmify
and wasm2go. This branch supplies the runtime for `gphp build -purego`.
The PHP engine and mandatory built-ins still originate in C. There is
no generated assembly or optional PHP extension in this module.
The Go compatibility functions live in [go-php](https://github.com/syumai/go-php).

Use the [build recipe](https://github.com/syumai/php-wasm/tree/6797bb3df383e887fb807835db2a611908a99394#php-core-for-gphp--purego)
to regenerate this checkout. Run `make verify-release` to check its file
manifest and `make build` to compile with cgo disabled. This prerelease
has a separate reactor digest and notices from the default distribution.
The manifest checks integrity only. It has no release attestation.

See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
