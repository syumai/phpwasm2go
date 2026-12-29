//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2014 github.com/syumai/phpwasm2go/p151.Fn2014
func Fn2014(*base.Module, int64, int64, int64) int64

//go:linkname Fn2018 github.com/syumai/phpwasm2go/p148.Fn2018
func Fn2018(*base.Module, int64, int64) int64

//go:linkname Fn2029 github.com/syumai/phpwasm2go/p99.Fn2029
func Fn2029(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2033 github.com/syumai/phpwasm2go/p139.Fn2033
func Fn2033(*base.Module, int32, int32, int32)

//go:linkname Fn2034 github.com/syumai/phpwasm2go/p138.Fn2034
func Fn2034(*base.Module, int32, int32, int32)

//go:linkname Fn2036 github.com/syumai/phpwasm2go/p148.Fn2036
func Fn2036(*base.Module, int32) int32

//go:linkname Fn2037 github.com/syumai/phpwasm2go/p147.Fn2037
func Fn2037(*base.Module, int32) int32

//go:linkname Fn2038 github.com/syumai/phpwasm2go/p151.Fn2038
func Fn2038(*base.Module, int32, int32) int64

//go:linkname Fn2039 github.com/syumai/phpwasm2go/p137.Fn2039
func Fn2039(*base.Module, int32, int32, int32) int64

//go:linkname Fn2040 github.com/syumai/phpwasm2go/p117.Fn2040
func Fn2040(*base.Module, int32, int32, int32) int64

//go:linkname Fn2041 github.com/syumai/phpwasm2go/p132.Fn2041
func Fn2041(*base.Module, int32, int32) int64

//go:linkname Fn2043 github.com/syumai/phpwasm2go/p112.Fn2043
func Fn2043(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn2044 github.com/syumai/phpwasm2go/p134.Fn2044
func Fn2044(*base.Module, int32) int64

//go:linkname Fn2047 github.com/syumai/phpwasm2go/p140.Fn2047
func Fn2047(*base.Module, int32) int32

//go:linkname Fn2048 github.com/syumai/phpwasm2go/p138.Fn2048
func Fn2048(*base.Module, int32) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p152.Fn2074
func Fn2074(*base.Module) int32

//go:linkname Fn2083 github.com/syumai/phpwasm2go/p142.Fn2083
func Fn2083(*base.Module, int32)

//go:linkname Fn2088 github.com/syumai/phpwasm2go/p140.Fn2088
func Fn2088(*base.Module, int32, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn26203 github.com/syumai/phpwasm2go/p73.Fn26203
func Fn26203(*base.Module, float64, float64) float64

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p120.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32
