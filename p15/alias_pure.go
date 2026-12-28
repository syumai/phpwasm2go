//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn108 github.com/syumai/phpwasm2go/p135.Fn108
func Fn108(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn121 github.com/syumai/phpwasm2go/p85.Fn121
func Fn121(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn781 github.com/syumai/phpwasm2go/p142.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p137.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p45.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p96.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2139 github.com/syumai/phpwasm2go/p56.Fn2139
func Fn2139(*base.Module, int32, int32, int32) int32

//go:linkname Fn2146 github.com/syumai/phpwasm2go/p120.Fn2146
func Fn2146(*base.Module, int32, int32, int32) int32

//go:linkname Fn3201 github.com/syumai/phpwasm2go/p134.Fn3201
func Fn3201(*base.Module, int32, int32) int32

//go:linkname Fn4431 github.com/syumai/phpwasm2go/p52.Fn4431
func Fn4431(*base.Module, int32) int32

//go:linkname Fn4439 github.com/syumai/phpwasm2go/p137.Fn4439
func Fn4439(*base.Module, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4628 github.com/syumai/phpwasm2go/p134.Fn4628
func Fn4628(*base.Module, int32, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17169 github.com/syumai/phpwasm2go/p49.Fn17169
func Fn17169(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32)

//go:linkname Fn17642 github.com/syumai/phpwasm2go/p126.Fn17642
func Fn17642(*base.Module, int32) int32

//go:linkname Fn17646 github.com/syumai/phpwasm2go/p119.Fn17646
func Fn17646(*base.Module, int32, int32, int32) int32

//go:linkname Fn17653 github.com/syumai/phpwasm2go/p137.Fn17653
func Fn17653(*base.Module, int32, int32, int32) int32

//go:linkname Fn17657 github.com/syumai/phpwasm2go/p98.Fn17657
func Fn17657(*base.Module, int32, int32) int32

//go:linkname Fn17662 github.com/syumai/phpwasm2go/p138.Fn17662
func Fn17662(*base.Module, int32)

//go:linkname Fn17669 github.com/syumai/phpwasm2go/p103.Fn17669
func Fn17669(*base.Module, int32) int32

//go:linkname Fn17677 github.com/syumai/phpwasm2go/p128.Fn17677
func Fn17677(*base.Module, int32, int32) int32

//go:linkname Fn17700 github.com/syumai/phpwasm2go/p105.Fn17700
func Fn17700(*base.Module, int32, int32) int32

//go:linkname Fn17708 github.com/syumai/phpwasm2go/p126.Fn17708
func Fn17708(*base.Module, int32) int32

//go:linkname Fn24182 github.com/syumai/phpwasm2go/p131.Fn24182
func Fn24182(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
