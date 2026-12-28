//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9704 github.com/syumai/phpwasm2go/p150.Fn9704
func Fn9704(*base.Module, int32, int32, int32) int32

//go:linkname Fn9706 github.com/syumai/phpwasm2go/p145.Fn9706
func Fn9706(*base.Module, int32, int32, int32)

//go:linkname Fn9716 github.com/syumai/phpwasm2go/p61.Fn9716
func Fn9716(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/phpwasm2go/p101.Fn9729
func Fn9729(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10117 github.com/syumai/phpwasm2go/p146.Fn10117
func Fn10117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10119 github.com/syumai/phpwasm2go/p151.Fn10119
func Fn10119(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11605 github.com/syumai/phpwasm2go/p110.Fn11605
func Fn11605(*base.Module, int32, int32, int32)

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
