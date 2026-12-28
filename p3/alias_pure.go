//go:build !arm64 && !amd64

package p3

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2381 github.com/syumai/phpwasm2go/p121.Fn2381
func Fn2381(*base.Module, int32, int32, int32) int32

//go:linkname Fn2382 github.com/syumai/phpwasm2go/p77.Fn2382
func Fn2382(*base.Module, int32, int32, int32, int32, int32) int32
