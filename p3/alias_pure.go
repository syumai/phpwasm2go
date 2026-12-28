//go:build !amd64 && (!arm64 || go1.27)

package p3

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn305 github.com/syumai/phpwasm2go/p32.Fn305
func Fn305(*base.Module, int32, int32) float64

//go:linkname Fn411 github.com/syumai/phpwasm2go/p132.Fn411
func Fn411(*base.Module, int32)

//go:linkname Fn431 github.com/syumai/phpwasm2go/p142.Fn431
func Fn431(*base.Module, int32, int32)

//go:linkname Fn433 github.com/syumai/phpwasm2go/p142.Fn433
func Fn433(*base.Module, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p143.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn522 github.com/syumai/phpwasm2go/p136.Fn522
func Fn522(*base.Module)

//go:linkname Fn524 github.com/syumai/phpwasm2go/p131.Fn524
func Fn524(*base.Module, int32, int32, int32) int32

//go:linkname Fn545 github.com/syumai/phpwasm2go/p137.Fn545
func Fn545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn550 github.com/syumai/phpwasm2go/p142.Fn550
func Fn550(*base.Module)

//go:linkname Fn595 github.com/syumai/phpwasm2go/p135.Fn595
func Fn595(*base.Module, int32) int32

//go:linkname Fn657 github.com/syumai/phpwasm2go/p103.Fn657
func Fn657(*base.Module, int32)

//go:linkname Fn673 github.com/syumai/phpwasm2go/p141.Fn673
func Fn673(*base.Module) int32

//go:linkname Fn674 github.com/syumai/phpwasm2go/p103.Fn674
func Fn674(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn676 github.com/syumai/phpwasm2go/p142.Fn676
func Fn676(*base.Module, int32)

//go:linkname Fn677 github.com/syumai/phpwasm2go/p139.Fn677
func Fn677(*base.Module, int32)

//go:linkname Fn678 github.com/syumai/phpwasm2go/p58.Fn678
func Fn678(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn679 github.com/syumai/phpwasm2go/p132.Fn679
func Fn679(*base.Module, int32) int32

//go:linkname Fn680 github.com/syumai/phpwasm2go/p124.Fn680
func Fn680(*base.Module, int32)

//go:linkname Fn696 github.com/syumai/phpwasm2go/p130.Fn696
func Fn696(*base.Module, int32, int32, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4756 github.com/syumai/phpwasm2go/p76.Fn4756
func Fn4756(*base.Module, int32, int32) int32

//go:linkname Fn4787 github.com/syumai/phpwasm2go/p108.Fn4787
func Fn4787(*base.Module, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p131.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5038 github.com/syumai/phpwasm2go/p136.Fn5038
func Fn5038(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn24439 github.com/syumai/phpwasm2go/p142.Fn24439
func Fn24439(*base.Module, int32) int32

//go:linkname Fn24537 github.com/syumai/phpwasm2go/p25.Fn24537
func Fn24537(*base.Module, int32, int32, int32) int32
