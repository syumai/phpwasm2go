//go:build !amd64 && (!arm64 || go1.27)

package p3

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn305 github.com/syumai/phpwasm2go/p31.Fn305
func Fn305(*base.Module, int32, int32) float64

//go:linkname Fn411 github.com/syumai/phpwasm2go/p138.Fn411
func Fn411(*base.Module, int32)

//go:linkname Fn431 github.com/syumai/phpwasm2go/p138.Fn431
func Fn431(*base.Module, int32, int32)

//go:linkname Fn433 github.com/syumai/phpwasm2go/p137.Fn433
func Fn433(*base.Module, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p138.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn522 github.com/syumai/phpwasm2go/p132.Fn522
func Fn522(*base.Module)

//go:linkname Fn524 github.com/syumai/phpwasm2go/p63.Fn524
func Fn524(*base.Module, int32, int32, int32) int32

//go:linkname Fn545 github.com/syumai/phpwasm2go/p132.Fn545
func Fn545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn550 github.com/syumai/phpwasm2go/p137.Fn550
func Fn550(*base.Module)

//go:linkname Fn595 github.com/syumai/phpwasm2go/p130.Fn595
func Fn595(*base.Module, int32) int32

//go:linkname Fn657 github.com/syumai/phpwasm2go/p100.Fn657
func Fn657(*base.Module, int32)

//go:linkname Fn673 github.com/syumai/phpwasm2go/p137.Fn673
func Fn673(*base.Module) int32

//go:linkname Fn674 github.com/syumai/phpwasm2go/p100.Fn674
func Fn674(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn676 github.com/syumai/phpwasm2go/p137.Fn676
func Fn676(*base.Module, int32)

//go:linkname Fn677 github.com/syumai/phpwasm2go/p135.Fn677
func Fn677(*base.Module, int32)

//go:linkname Fn678 github.com/syumai/phpwasm2go/p57.Fn678
func Fn678(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn679 github.com/syumai/phpwasm2go/p128.Fn679
func Fn679(*base.Module, int32) int32

//go:linkname Fn680 github.com/syumai/phpwasm2go/p120.Fn680
func Fn680(*base.Module, int32)

//go:linkname Fn696 github.com/syumai/phpwasm2go/p86.Fn696
func Fn696(*base.Module, int32, int32, int32)

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4754 github.com/syumai/phpwasm2go/p74.Fn4754
func Fn4754(*base.Module, int32, int32) int32

//go:linkname Fn4785 github.com/syumai/phpwasm2go/p105.Fn4785
func Fn4785(*base.Module, int32, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5004 github.com/syumai/phpwasm2go/p127.Fn5004
func Fn5004(*base.Module) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5036 github.com/syumai/phpwasm2go/p132.Fn5036
func Fn5036(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p132.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn23599 github.com/syumai/phpwasm2go/p138.Fn23599
func Fn23599(*base.Module, int32) int32

//go:linkname Fn23697 github.com/syumai/phpwasm2go/p25.Fn23697
func Fn23697(*base.Module, int32, int32, int32) int32
