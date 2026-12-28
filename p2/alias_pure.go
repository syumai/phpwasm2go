//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2013 github.com/syumai/phpwasm2go/p151.Fn2013
func Fn2013(*base.Module, int64, int64, int64) int64

//go:linkname Fn2017 github.com/syumai/phpwasm2go/p148.Fn2017
func Fn2017(*base.Module, int64, int64) int64

//go:linkname Fn2028 github.com/syumai/phpwasm2go/p99.Fn2028
func Fn2028(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2032 github.com/syumai/phpwasm2go/p139.Fn2032
func Fn2032(*base.Module, int32, int32, int32)

//go:linkname Fn2033 github.com/syumai/phpwasm2go/p138.Fn2033
func Fn2033(*base.Module, int32, int32, int32)

//go:linkname Fn2035 github.com/syumai/phpwasm2go/p148.Fn2035
func Fn2035(*base.Module, int32) int32

//go:linkname Fn2036 github.com/syumai/phpwasm2go/p147.Fn2036
func Fn2036(*base.Module, int32) int32

//go:linkname Fn2037 github.com/syumai/phpwasm2go/p151.Fn2037
func Fn2037(*base.Module, int32, int32) int64

//go:linkname Fn2038 github.com/syumai/phpwasm2go/p137.Fn2038
func Fn2038(*base.Module, int32, int32, int32) int64

//go:linkname Fn2039 github.com/syumai/phpwasm2go/p117.Fn2039
func Fn2039(*base.Module, int32, int32, int32) int64

//go:linkname Fn2040 github.com/syumai/phpwasm2go/p132.Fn2040
func Fn2040(*base.Module, int32, int32) int64

//go:linkname Fn2042 github.com/syumai/phpwasm2go/p112.Fn2042
func Fn2042(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn2043 github.com/syumai/phpwasm2go/p134.Fn2043
func Fn2043(*base.Module, int32) int64

//go:linkname Fn2046 github.com/syumai/phpwasm2go/p140.Fn2046
func Fn2046(*base.Module, int32) int32

//go:linkname Fn2047 github.com/syumai/phpwasm2go/p138.Fn2047
func Fn2047(*base.Module, int32) int32

//go:linkname Fn2073 github.com/syumai/phpwasm2go/p152.Fn2073
func Fn2073(*base.Module) int32

//go:linkname Fn2082 github.com/syumai/phpwasm2go/p142.Fn2082
func Fn2082(*base.Module, int32)

//go:linkname Fn2087 github.com/syumai/phpwasm2go/p140.Fn2087
func Fn2087(*base.Module, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn26202 github.com/syumai/phpwasm2go/p73.Fn26202
func Fn26202(*base.Module, float64, float64) float64

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p120.Fn26272
func Fn26272(*base.Module, int32, int32, int32) int32
