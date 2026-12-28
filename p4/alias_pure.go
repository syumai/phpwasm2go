//go:build !arm64 && !amd64

package p4

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn593 github.com/syumai/phpwasm2go/p112.Fn593
func Fn593(*base.Module, int32, int32, int32) int32

//go:linkname Fn594 github.com/syumai/phpwasm2go/p127.Fn594
func Fn594(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p149.Fn602
func Fn602(*base.Module, int32, int64)

//go:linkname Fn612 github.com/syumai/phpwasm2go/p151.Fn612
func Fn612(*base.Module, int32)

//go:linkname Fn670 github.com/syumai/phpwasm2go/p150.Fn670
func Fn670(*base.Module, int32)

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9545 github.com/syumai/phpwasm2go/p139.Fn9545
func Fn9545(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9577 github.com/syumai/phpwasm2go/p144.Fn9577
func Fn9577(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p142.Fn9661
func Fn9661(*base.Module, int32, int32, int32)

//go:linkname Fn9666 github.com/syumai/phpwasm2go/p134.Fn9666
func Fn9666(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9667 github.com/syumai/phpwasm2go/p143.Fn9667
func Fn9667(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9749 github.com/syumai/phpwasm2go/p143.Fn9749
func Fn9749(*base.Module, int32) int32

//go:linkname Fn10153 github.com/syumai/phpwasm2go/p144.Fn10153
func Fn10153(*base.Module)

//go:linkname Fn10155 github.com/syumai/phpwasm2go/p139.Fn10155
func Fn10155(*base.Module, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p97.Fn11482
func Fn11482(*base.Module, int32, int32) int32

//go:linkname Fn11669 github.com/syumai/phpwasm2go/p109.Fn11669
func Fn11669(*base.Module, int32)

//go:linkname Fn11685 github.com/syumai/phpwasm2go/p149.Fn11685
func Fn11685(*base.Module) int32

//go:linkname Fn11686 github.com/syumai/phpwasm2go/p109.Fn11686
func Fn11686(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11688 github.com/syumai/phpwasm2go/p150.Fn11688
func Fn11688(*base.Module, int32)

//go:linkname Fn11689 github.com/syumai/phpwasm2go/p147.Fn11689
func Fn11689(*base.Module, int32)

//go:linkname Fn11690 github.com/syumai/phpwasm2go/p62.Fn11690
func Fn11690(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11691 github.com/syumai/phpwasm2go/p140.Fn11691
func Fn11691(*base.Module, int32) int32

//go:linkname Fn11692 github.com/syumai/phpwasm2go/p131.Fn11692
func Fn11692(*base.Module, int32)

//go:linkname Fn11959 github.com/syumai/phpwasm2go/p13.Fn11959
func Fn11959(*base.Module)

//go:linkname Fn11972 github.com/syumai/phpwasm2go/p150.Fn11972
func Fn11972(*base.Module, int32, int32)

//go:linkname Fn11974 github.com/syumai/phpwasm2go/p150.Fn11974
func Fn11974(*base.Module, int32) int32

//go:linkname Fn11975 github.com/syumai/phpwasm2go/p151.Fn11975
func Fn11975(*base.Module, int32)

//go:linkname Fn12008 github.com/syumai/phpwasm2go/p35.Fn12008
func Fn12008(*base.Module, int32, int32) float64

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12085 github.com/syumai/phpwasm2go/p103.Fn12085
func Fn12085(*base.Module, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn26165 github.com/syumai/phpwasm2go/p151.Fn26165
func Fn26165(*base.Module, int32) int32

//go:linkname Fn26267 github.com/syumai/phpwasm2go/p151.Fn26267
func Fn26267(*base.Module, int32, int32, int32) int32
