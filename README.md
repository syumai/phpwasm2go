# phpwasm2go

The PHP 8.6.1 WASI interpreter translated to Go by
[wasm2go](https://github.com/goccy/wasm2go) and [Wasmify](https://github.com/goccy/wasmify).
Use [go-php](https://github.com/syumai/go-php) for the public Go API and
the `gphp` command. The package name here is `wasm2go`.

## Reproducing the translation

[php-wasm](https://github.com/syumai/php-wasm) owns the build recipe. Run
`make generate` there to translate the pinned reactor, then
`make verify-runtime` to compare the generated packages with this sibling
checkout. Use `make sync-runtime` to update the generated files and notices
when preparing a new version. Test the matching bridge in go-php before
publishing. The [input digest](php-wasi.sha256) identifies the reactor.

## License

The [license guide](LICENSE) covers the PHP interpreter, extensions and
packaging. [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) includes component
texts, attributions and distribution guidance. Supply the matching sources
and relinking materials with distributions that require them.
The [WASI release](https://github.com/syumai/php-wasm/releases/tag/php-8.6.1-1)
provides the reactor and its source inputs.
