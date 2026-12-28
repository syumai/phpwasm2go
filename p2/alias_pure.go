//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn12168 github.com/syumai/phpwasm2go/p115.Fn12168
func Fn12168(*base.Module, int32, int32, int32) int32

//go:linkname Fn12169 github.com/syumai/phpwasm2go/p73.Fn12169
func Fn12169(*base.Module, int32, int32, int32, int32, int32) int32
