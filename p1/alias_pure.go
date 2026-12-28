//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9707 github.com/syumai/phpwasm2go/p150.Fn9707
func Fn9707(*base.Module, int32, int32, int32) int32

//go:linkname Fn9709 github.com/syumai/phpwasm2go/p145.Fn9709
func Fn9709(*base.Module, int32, int32, int32)

//go:linkname Fn9719 github.com/syumai/phpwasm2go/p61.Fn9719
func Fn9719(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p101.Fn9732
func Fn9732(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10120 github.com/syumai/phpwasm2go/p146.Fn10120
func Fn10120(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p151.Fn10122
func Fn10122(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11608 github.com/syumai/phpwasm2go/p110.Fn11608
func Fn11608(*base.Module, int32, int32, int32)

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
