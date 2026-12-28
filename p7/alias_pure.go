//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2147 github.com/syumai/phpwasm2go/p147.Fn2147
func Fn2147(*base.Module, int32, int32)

//go:linkname Fn3202 github.com/syumai/phpwasm2go/p144.Fn3202
func Fn3202(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3204 github.com/syumai/phpwasm2go/p149.Fn3204
func Fn3204(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9572 github.com/syumai/phpwasm2go/p62.Fn9572
func Fn9572(*base.Module, int32, int32) int32

//go:linkname Fn9704 github.com/syumai/phpwasm2go/p150.Fn9704
func Fn9704(*base.Module, int32, int32, int32) int32

//go:linkname Fn9706 github.com/syumai/phpwasm2go/p145.Fn9706
func Fn9706(*base.Module, int32, int32, int32)

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p152.Fn9708
func Fn9708(*base.Module, int32) int32

//go:linkname Fn9709 github.com/syumai/phpwasm2go/p118.Fn9709
func Fn9709(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9716 github.com/syumai/phpwasm2go/p61.Fn9716
func Fn9716(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/phpwasm2go/p101.Fn9729
func Fn9729(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10117 github.com/syumai/phpwasm2go/p146.Fn10117
func Fn10117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10139 github.com/syumai/phpwasm2go/p126.Fn10139
func Fn10139(*base.Module, int32, int32, int32) int32

//go:linkname Fn10141 github.com/syumai/phpwasm2go/p105.Fn10141
func Fn10141(*base.Module, int32, int32, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11504 github.com/syumai/phpwasm2go/p72.Fn11504
func Fn11504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p151.Fn20720
func Fn20720(*base.Module, int32, int32)

//go:linkname Fn20725 github.com/syumai/phpwasm2go/p124.Fn20725
func Fn20725(*base.Module, int32, int32) int32

//go:linkname Fn20735 github.com/syumai/phpwasm2go/p141.Fn20735
func Fn20735(*base.Module, int32, int32) int32

//go:linkname Fn20765 github.com/syumai/phpwasm2go/p149.Fn20765
func Fn20765(*base.Module, int32, int32, int32) int32

//go:linkname Fn20776 github.com/syumai/phpwasm2go/p138.Fn20776
func Fn20776(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21143 github.com/syumai/phpwasm2go/p149.Fn21143
func Fn21143(*base.Module, int32, int32) int32

//go:linkname Fn21144 github.com/syumai/phpwasm2go/p106.Fn21144
func Fn21144(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21145 github.com/syumai/phpwasm2go/p88.Fn21145
func Fn21145(*base.Module, int32, int32, int32)

//go:linkname Fn21146 github.com/syumai/phpwasm2go/p88.Fn21146
func Fn21146(*base.Module, int32, int32, int32)

//go:linkname Fn21147 github.com/syumai/phpwasm2go/p94.Fn21147
func Fn21147(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21148 github.com/syumai/phpwasm2go/p58.Fn21148
func Fn21148(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21149 github.com/syumai/phpwasm2go/p87.Fn21149
func Fn21149(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21153 github.com/syumai/phpwasm2go/p131.Fn21153
func Fn21153(*base.Module, int32, int32, int32) int32

//go:linkname Fn21154 github.com/syumai/phpwasm2go/p47.Fn21154
func Fn21154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21157 github.com/syumai/phpwasm2go/p142.Fn21157
func Fn21157(*base.Module, int32, int32) int32

//go:linkname Fn21158 github.com/syumai/phpwasm2go/p139.Fn21158
func Fn21158(*base.Module, int32, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26456 github.com/syumai/phpwasm2go/p146.Fn26456
func Fn26456(*base.Module, int32, int32, int32)
