//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2010 github.com/syumai/phpwasm2go/p151.Fn2010
func Fn2010(*base.Module, int64, int64, int64) int64

//go:linkname Fn2014 github.com/syumai/phpwasm2go/p148.Fn2014
func Fn2014(*base.Module, int64, int64) int64

//go:linkname Fn2025 github.com/syumai/phpwasm2go/p99.Fn2025
func Fn2025(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2029 github.com/syumai/phpwasm2go/p139.Fn2029
func Fn2029(*base.Module, int32, int32, int32)

//go:linkname Fn2030 github.com/syumai/phpwasm2go/p138.Fn2030
func Fn2030(*base.Module, int32, int32, int32)

//go:linkname Fn2032 github.com/syumai/phpwasm2go/p148.Fn2032
func Fn2032(*base.Module, int32) int32

//go:linkname Fn2033 github.com/syumai/phpwasm2go/p147.Fn2033
func Fn2033(*base.Module, int32) int32

//go:linkname Fn2034 github.com/syumai/phpwasm2go/p151.Fn2034
func Fn2034(*base.Module, int32, int32) int64

//go:linkname Fn2035 github.com/syumai/phpwasm2go/p137.Fn2035
func Fn2035(*base.Module, int32, int32, int32) int64

//go:linkname Fn2036 github.com/syumai/phpwasm2go/p117.Fn2036
func Fn2036(*base.Module, int32, int32, int32) int64

//go:linkname Fn2037 github.com/syumai/phpwasm2go/p132.Fn2037
func Fn2037(*base.Module, int32, int32) int64

//go:linkname Fn2039 github.com/syumai/phpwasm2go/p112.Fn2039
func Fn2039(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn2040 github.com/syumai/phpwasm2go/p134.Fn2040
func Fn2040(*base.Module, int32) int64

//go:linkname Fn2043 github.com/syumai/phpwasm2go/p140.Fn2043
func Fn2043(*base.Module, int32) int32

//go:linkname Fn2044 github.com/syumai/phpwasm2go/p138.Fn2044
func Fn2044(*base.Module, int32) int32

//go:linkname Fn2070 github.com/syumai/phpwasm2go/p151.Fn2070
func Fn2070(*base.Module) int32

//go:linkname Fn2079 github.com/syumai/phpwasm2go/p142.Fn2079
func Fn2079(*base.Module, int32)

//go:linkname Fn2084 github.com/syumai/phpwasm2go/p140.Fn2084
func Fn2084(*base.Module, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9545 github.com/syumai/phpwasm2go/p139.Fn9545
func Fn9545(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn26199 github.com/syumai/phpwasm2go/p73.Fn26199
func Fn26199(*base.Module, float64, float64) float64

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p120.Fn26269
func Fn26269(*base.Module, int32, int32, int32) int32
