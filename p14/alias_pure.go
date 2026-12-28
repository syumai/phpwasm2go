//go:build !arm64 && !amd64

package p14

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn108 github.com/syumai/phpwasm2go/p135.Fn108
func Fn108(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn282 github.com/syumai/phpwasm2go/p119.Fn282
func Fn282(*base.Module, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p100.Fn284
func Fn284(*base.Module, int32, int32, int32)

//go:linkname Fn332 github.com/syumai/phpwasm2go/p104.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn342 github.com/syumai/phpwasm2go/p139.Fn342
func Fn342(*base.Module, int32, int32) int32

//go:linkname Fn417 github.com/syumai/phpwasm2go/p138.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p142.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn422 github.com/syumai/phpwasm2go/p139.Fn422
func Fn422(*base.Module, int32, int32, float64, int32)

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

//go:linkname Fn1395 github.com/syumai/phpwasm2go/p135.Fn1395
func Fn1395(*base.Module, int32, int32) int32

//go:linkname Fn1949 github.com/syumai/phpwasm2go/p116.Fn1949
func Fn1949(*base.Module, int32, int32, int32) int32

//go:linkname Fn2105 github.com/syumai/phpwasm2go/p139.Fn2105
func Fn2105(*base.Module, int32, int32) int32

//go:linkname Fn3201 github.com/syumai/phpwasm2go/p134.Fn3201
func Fn3201(*base.Module, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5098 github.com/syumai/phpwasm2go/p120.Fn5098
func Fn5098(*base.Module, int32, int32, int32) int32

//go:linkname Fn5099 github.com/syumai/phpwasm2go/p119.Fn5099
func Fn5099(*base.Module, int32)

//go:linkname Fn5100 github.com/syumai/phpwasm2go/p143.Fn5100
func Fn5100(*base.Module, int32, int32, int32) int32

//go:linkname Fn5104 github.com/syumai/phpwasm2go/p122.Fn5104
func Fn5104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5157 github.com/syumai/phpwasm2go/p120.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5756 github.com/syumai/phpwasm2go/p101.Fn5756
func Fn5756(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5759 github.com/syumai/phpwasm2go/p120.Fn5759
func Fn5759(*base.Module, int32)

//go:linkname Fn5762 github.com/syumai/phpwasm2go/p94.Fn5762
func Fn5762(*base.Module, int32, int32) int32

//go:linkname Fn5764 github.com/syumai/phpwasm2go/p131.Fn5764
func Fn5764(*base.Module, int32, int32) int32

//go:linkname Fn5765 github.com/syumai/phpwasm2go/p126.Fn5765
func Fn5765(*base.Module, int32, int32)

//go:linkname Fn5766 github.com/syumai/phpwasm2go/p128.Fn5766
func Fn5766(*base.Module, int32)

//go:linkname Fn5767 github.com/syumai/phpwasm2go/p120.Fn5767
func Fn5767(*base.Module, int32, int32)

//go:linkname Fn5771 github.com/syumai/phpwasm2go/p111.Fn5771
func Fn5771(*base.Module, int32, int32, int32) int32

//go:linkname Fn5772 github.com/syumai/phpwasm2go/p122.Fn5772
func Fn5772(*base.Module, int32, int32) int32

//go:linkname Fn5773 github.com/syumai/phpwasm2go/p130.Fn5773
func Fn5773(*base.Module, int32, int32)

//go:linkname Fn5791 github.com/syumai/phpwasm2go/p100.Fn5791
func Fn5791(*base.Module, int32, int32, int32) int32

//go:linkname Fn5792 github.com/syumai/phpwasm2go/p96.Fn5792
func Fn5792(*base.Module, int32, int32) int32

//go:linkname Fn5794 github.com/syumai/phpwasm2go/p40.Fn5794
func Fn5794(*base.Module, int32, int32) int32

//go:linkname Fn5795 github.com/syumai/phpwasm2go/p40.Fn5795
func Fn5795(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5796 github.com/syumai/phpwasm2go/p107.Fn5796
func Fn5796(*base.Module, int32, int32) int32

//go:linkname Fn12126 github.com/syumai/phpwasm2go/p66.Fn12126
func Fn12126(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12127 github.com/syumai/phpwasm2go/p45.Fn12127
func Fn12127(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12129 github.com/syumai/phpwasm2go/p48.Fn12129
func Fn12129(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12130 github.com/syumai/phpwasm2go/p48.Fn12130
func Fn12130(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12135 github.com/syumai/phpwasm2go/p138.Fn12135
func Fn12135(*base.Module, int32)

//go:linkname Fn12136 github.com/syumai/phpwasm2go/p43.Fn12136
func Fn12136(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12137 github.com/syumai/phpwasm2go/p81.Fn12137
func Fn12137(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12143 github.com/syumai/phpwasm2go/p86.Fn12143
func Fn12143(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12146 github.com/syumai/phpwasm2go/p18.Fn12146
func Fn12146(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12147 github.com/syumai/phpwasm2go/p112.Fn12147
func Fn12147(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12148 github.com/syumai/phpwasm2go/p108.Fn12148
func Fn12148(*base.Module, int32, int32, int32) int32

//go:linkname Fn12149 github.com/syumai/phpwasm2go/p101.Fn12149
func Fn12149(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12150 github.com/syumai/phpwasm2go/p49.Fn12150
func Fn12150(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12155 github.com/syumai/phpwasm2go/p119.Fn12155
func Fn12155(*base.Module, int32, int32) int32

//go:linkname Fn14960 github.com/syumai/phpwasm2go/p138.Fn14960
func Fn14960(*base.Module, int32, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p130.Fn14966
func Fn14966(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15112 github.com/syumai/phpwasm2go/p114.Fn15112
func Fn15112(*base.Module, int32, int32)

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
