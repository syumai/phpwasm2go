//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn12170 github.com/syumai/phpwasm2go/p115.Fn12170
func Fn12170(*base.Module, int32, int32, int32) int32

//go:linkname Fn12171 github.com/syumai/phpwasm2go/p73.Fn12171
func Fn12171(*base.Module, int32, int32, int32, int32, int32) int32
