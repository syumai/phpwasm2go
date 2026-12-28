package wasm2go

import (
	"embed"
	"io/fs"
)

//go:embed LICENSE THIRD_PARTY_NOTICES php-wasi.sha256
var distributionFiles embed.FS

// DistributionFiles returns notices and the digest of the translated reactor.
func DistributionFiles() fs.FS { return distributionFiles }
