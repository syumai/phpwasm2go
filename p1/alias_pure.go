//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p150.Fn9708
func Fn9708(*base.Module, int32, int32, int32) int32

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p145.Fn9710
func Fn9710(*base.Module, int32, int32, int32)

//go:linkname Fn9720 github.com/syumai/phpwasm2go/p61.Fn9720
func Fn9720(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p101.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10121 github.com/syumai/phpwasm2go/p146.Fn10121
func Fn10121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p151.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11609 github.com/syumai/phpwasm2go/p110.Fn11609
func Fn11609(*base.Module, int32, int32, int32)

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
