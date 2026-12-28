# phpwasm2go with PECL

PHP 8.6.1 compiled for WASI and translated to Go with Wasmify and
wasm2go. This prerelease supplies the optional `-pecl` profile for
[go-php](https://github.com/syumai/go-php). It includes the standard
extension set plus igbinary 3.2.17RC1, msgpack 3.0.1, ds 2.0.0, redis
6.4.0, brotli 0.21.1 and timezonedb 2026.6. Redis support covers offline
operations only.

The [build recipe](https://github.com/syumai/php-wasm/tree/main/pecl)
links the original PECL C sources with PHP before translation. Make
changes in php-wasm and regenerate this checkout with
`python3 runtime.py sync --pecl PATH`. Run `make verify-release` here
to compare the generated files to the checksum manifest, then
`make build` to compile with cgo disabled. The default release
attestation does not cover this separate translation.

See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES)
for component terms, extension archive hashes and attributions.
Keep the source and relinking materials described in the
[distribution guide](https://github.com/syumai/go-php/blob/main/DISTRIBUTION.md).

Known limitations include failures on large integers and Wasm traps in
three msgpack tests. See the [upstream test results](https://github.com/syumai/php-wasm/tree/main/pecl#upstream-results) before use.
