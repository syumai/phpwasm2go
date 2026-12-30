# phpwasm2go

Pure Go sources for the PHP 8.6.1 interpreter in `php-wasi.wasm`.
[php-wasm](https://github.com/syumai/php-wasm) builds PHP from C with
[Wasmify](https://github.com/goccy/wasmify) and generates this module with
[wasm2go](https://github.com/goccy/wasm2go). [go-php](https://github.com/syumai/go-php)
imports it to run PHP without cgo, a PHP installation or a Wasm runtime.

The Go and assembly files, compressed memory image and license notices
come from the [signed php-wasm v0.3.1 release](https://github.com/syumai/php-wasm/releases/tag/v0.3.1).
The WASI startup request accepts base64 upload bodies in field 1. PHP
creates the files and owns their SAPI registrations. Rebuild with
`make go sync-runtime verify-runtime` in a sibling php-wasm checkout.
Make runtime changes in php-wasm and
regenerate the bundle. The module layout and update process follow
[perlwasm2go](https://github.com/goccy/perlwasm2go).

## Updating to a new php-wasm release

```sh
make bundle PHP_WASM_VERSION=v0.3.1
make build
```

Use a clean checkout with Go 1.25+, curl, tar, shasum and a recent GitHub CLI.
Set the default version in [Makefile](Makefile) to the same tag before committing.
The [release workflow](https://github.com/syumai/php-wasm/blob/main/.github/workflows/release.yml)
generates the translation from the pinned reactor. The command checks
the release attestations before extracting `php_wasm2go.tar.gz` into this module.

- `make verify-release` compares the files against [php_wasm2go.sha256](php_wasm2go.sha256)
  and checks for extra Go, assembly or memory files.
- `make verify-attestation` verifies the manifest against the GitHub
  provenance bundle from the release. The expected repository, signer
  workflow and tag are pinned in the Makefile. A signed manifest binds
  all of its file digests to the same build.
- `make verify` runs both checks. CI verifies the tree before building
  every package on pushes to main and pull requests.

The [reactor digest](php-wasi.sha256) identifies the Wasm input.
The service bridge `php_wasm2go.go` goes into go-php as `internal/php.go`.

## License

The translated PHP and Zend code retains the BSD 3-Clause terms in
[LICENSE](LICENSE). The bundled libraries retain their individual licenses.
[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) contains attribution, license
texts and distribution guidance, including the terms for GNU MP, GNU libiconv, libmbfl
and libbcmath. Supply the applicable sources and relinking materials
when distributing the runtime. The [WASI release](https://github.com/syumai/php-wasm/releases/tag/php-8.6.1-3)
includes the reactor and source inputs.
