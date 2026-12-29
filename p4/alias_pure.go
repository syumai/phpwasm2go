//go:build !arm64 && !amd64

package p4

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn597 github.com/syumai/phpwasm2go/p112.Fn597
func Fn597(*base.Module, int32, int32, int32) int32

//go:linkname Fn598 github.com/syumai/phpwasm2go/p127.Fn598
func Fn598(*base.Module, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p149.Fn606
func Fn606(*base.Module, int32, int64)

//go:linkname Fn616 github.com/syumai/phpwasm2go/p152.Fn616
func Fn616(*base.Module, int32)

//go:linkname Fn674 github.com/syumai/phpwasm2go/p150.Fn674
func Fn674(*base.Module, int32)

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p142.Fn9665
func Fn9665(*base.Module, int32, int32, int32)

//go:linkname Fn9670 github.com/syumai/phpwasm2go/p134.Fn9670
func Fn9670(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9671 github.com/syumai/phpwasm2go/p143.Fn9671
func Fn9671(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9753 github.com/syumai/phpwasm2go/p143.Fn9753
func Fn9753(*base.Module, int32) int32

//go:linkname Fn10157 github.com/syumai/phpwasm2go/p144.Fn10157
func Fn10157(*base.Module)

//go:linkname Fn10159 github.com/syumai/phpwasm2go/p118.Fn10159
func Fn10159(*base.Module, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p97.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11673 github.com/syumai/phpwasm2go/p109.Fn11673
func Fn11673(*base.Module, int32)

//go:linkname Fn11689 github.com/syumai/phpwasm2go/p149.Fn11689
func Fn11689(*base.Module) int32

//go:linkname Fn11690 github.com/syumai/phpwasm2go/p109.Fn11690
func Fn11690(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11692 github.com/syumai/phpwasm2go/p150.Fn11692
func Fn11692(*base.Module, int32)

//go:linkname Fn11693 github.com/syumai/phpwasm2go/p147.Fn11693
func Fn11693(*base.Module, int32)

//go:linkname Fn11694 github.com/syumai/phpwasm2go/p62.Fn11694
func Fn11694(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11695 github.com/syumai/phpwasm2go/p140.Fn11695
func Fn11695(*base.Module, int32) int32

//go:linkname Fn11696 github.com/syumai/phpwasm2go/p131.Fn11696
func Fn11696(*base.Module, int32)

//go:linkname Fn11963 github.com/syumai/phpwasm2go/p13.Fn11963
func Fn11963(*base.Module)

//go:linkname Fn11976 github.com/syumai/phpwasm2go/p150.Fn11976
func Fn11976(*base.Module, int32, int32)

//go:linkname Fn11978 github.com/syumai/phpwasm2go/p150.Fn11978
func Fn11978(*base.Module, int32) int32

//go:linkname Fn11979 github.com/syumai/phpwasm2go/p151.Fn11979
func Fn11979(*base.Module, int32)

//go:linkname Fn12012 github.com/syumai/phpwasm2go/p35.Fn12012
func Fn12012(*base.Module, int32, int32) float64

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12089 github.com/syumai/phpwasm2go/p103.Fn12089
func Fn12089(*base.Module, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p151.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32
