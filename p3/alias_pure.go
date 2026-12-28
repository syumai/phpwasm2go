//go:build !arm64 && !amd64

package p3

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2378 github.com/syumai/phpwasm2go/p121.Fn2378
func Fn2378(*base.Module, int32, int32, int32) int32

//go:linkname Fn2379 github.com/syumai/phpwasm2go/p77.Fn2379
func Fn2379(*base.Module, int32, int32, int32, int32, int32) int32
