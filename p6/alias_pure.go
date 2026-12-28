//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn282 github.com/syumai/phpwasm2go/p119.Fn282
func Fn282(*base.Module, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p100.Fn284
func Fn284(*base.Module, int32, int32, int32)

//go:linkname Fn417 github.com/syumai/phpwasm2go/p138.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn781 github.com/syumai/phpwasm2go/p142.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p137.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p45.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn785 github.com/syumai/phpwasm2go/p111.Fn785
func Fn785(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p96.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p113.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4626 github.com/syumai/phpwasm2go/p68.Fn4626
func Fn4626(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn6231 github.com/syumai/phpwasm2go/p139.Fn6231
func Fn6231(*base.Module, int32, int32)

//go:linkname Fn14682 github.com/syumai/phpwasm2go/p137.Fn14682
func Fn14682(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14684 github.com/syumai/phpwasm2go/p141.Fn14684
func Fn14684(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p143.Fn14910
func Fn14910(*base.Module, int32, int32)

//go:linkname Fn14915 github.com/syumai/phpwasm2go/p118.Fn14915
func Fn14915(*base.Module, int32, int32) int32

//go:linkname Fn14925 github.com/syumai/phpwasm2go/p133.Fn14925
func Fn14925(*base.Module, int32, int32) int32

//go:linkname Fn14955 github.com/syumai/phpwasm2go/p140.Fn14955
func Fn14955(*base.Module, int32, int32, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p130.Fn14966
func Fn14966(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15494 github.com/syumai/phpwasm2go/p141.Fn15494
func Fn15494(*base.Module, int32, int32) int32

//go:linkname Fn15495 github.com/syumai/phpwasm2go/p100.Fn15495
func Fn15495(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15496 github.com/syumai/phpwasm2go/p83.Fn15496
func Fn15496(*base.Module, int32, int32, int32)

//go:linkname Fn15497 github.com/syumai/phpwasm2go/p83.Fn15497
func Fn15497(*base.Module, int32, int32, int32)

//go:linkname Fn15498 github.com/syumai/phpwasm2go/p90.Fn15498
func Fn15498(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15499 github.com/syumai/phpwasm2go/p54.Fn15499
func Fn15499(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15500 github.com/syumai/phpwasm2go/p83.Fn15500
func Fn15500(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15504 github.com/syumai/phpwasm2go/p124.Fn15504
func Fn15504(*base.Module, int32, int32, int32) int32

//go:linkname Fn15505 github.com/syumai/phpwasm2go/p44.Fn15505
func Fn15505(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15508 github.com/syumai/phpwasm2go/p134.Fn15508
func Fn15508(*base.Module, int32, int32) int32

//go:linkname Fn15509 github.com/syumai/phpwasm2go/p132.Fn15509
func Fn15509(*base.Module, int32, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24691 github.com/syumai/phpwasm2go/p138.Fn24691
func Fn24691(*base.Module, int32, int32, int32)
