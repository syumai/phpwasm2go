//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn110 github.com/syumai/phpwasm2go/p135.Fn110
func Fn110(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn123 github.com/syumai/phpwasm2go/p85.Fn123
func Fn123(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p142.Fn783
func Fn783(*base.Module, int32, int32, int32) int32

//go:linkname Fn785 github.com/syumai/phpwasm2go/p137.Fn785
func Fn785(*base.Module, int32, int32, int32)

//go:linkname Fn786 github.com/syumai/phpwasm2go/p143.Fn786
func Fn786(*base.Module, int32) int32

//go:linkname Fn794 github.com/syumai/phpwasm2go/p57.Fn794
func Fn794(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn807 github.com/syumai/phpwasm2go/p96.Fn807
func Fn807(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2141 github.com/syumai/phpwasm2go/p56.Fn2141
func Fn2141(*base.Module, int32, int32, int32) int32

//go:linkname Fn2148 github.com/syumai/phpwasm2go/p120.Fn2148
func Fn2148(*base.Module, int32, int32, int32) int32

//go:linkname Fn3203 github.com/syumai/phpwasm2go/p134.Fn3203
func Fn3203(*base.Module, int32, int32) int32

//go:linkname Fn4433 github.com/syumai/phpwasm2go/p52.Fn4433
func Fn4433(*base.Module, int32) int32

//go:linkname Fn4441 github.com/syumai/phpwasm2go/p137.Fn4441
func Fn4441(*base.Module, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4630 github.com/syumai/phpwasm2go/p134.Fn4630
func Fn4630(*base.Module, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17171 github.com/syumai/phpwasm2go/p49.Fn17171
func Fn17171(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17335 github.com/syumai/phpwasm2go/p138.Fn17335
func Fn17335(*base.Module, int32)

//go:linkname Fn17644 github.com/syumai/phpwasm2go/p126.Fn17644
func Fn17644(*base.Module, int32) int32

//go:linkname Fn17648 github.com/syumai/phpwasm2go/p119.Fn17648
func Fn17648(*base.Module, int32, int32, int32) int32

//go:linkname Fn17655 github.com/syumai/phpwasm2go/p137.Fn17655
func Fn17655(*base.Module, int32, int32, int32) int32

//go:linkname Fn17659 github.com/syumai/phpwasm2go/p98.Fn17659
func Fn17659(*base.Module, int32, int32) int32

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p138.Fn17664
func Fn17664(*base.Module, int32)

//go:linkname Fn17671 github.com/syumai/phpwasm2go/p103.Fn17671
func Fn17671(*base.Module, int32) int32

//go:linkname Fn17679 github.com/syumai/phpwasm2go/p128.Fn17679
func Fn17679(*base.Module, int32, int32) int32

//go:linkname Fn17702 github.com/syumai/phpwasm2go/p105.Fn17702
func Fn17702(*base.Module, int32, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p126.Fn17710
func Fn17710(*base.Module, int32) int32

//go:linkname Fn24184 github.com/syumai/phpwasm2go/p131.Fn24184
func Fn24184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
