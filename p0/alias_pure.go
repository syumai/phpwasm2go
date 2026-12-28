//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn266 github.com/syumai/phpwasm2go/p41.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn332 github.com/syumai/phpwasm2go/p101.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn417 github.com/syumai/phpwasm2go/p134.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn781 github.com/syumai/phpwasm2go/p137.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p132.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn792 github.com/syumai/phpwasm2go/p55.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p93.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p137.Fn4980
func Fn4980(*base.Module, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)
