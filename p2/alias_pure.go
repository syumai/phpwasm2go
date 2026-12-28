//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn12165 github.com/syumai/phpwasm2go/p111.Fn12165
func Fn12165(*base.Module, int32, int32, int32) int32

//go:linkname Fn12166 github.com/syumai/phpwasm2go/p71.Fn12166
func Fn12166(*base.Module, int32, int32, int32, int32, int32) int32
