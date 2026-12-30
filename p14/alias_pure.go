//go:build !arm64 && !amd64

package p14

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn110 github.com/syumai/phpwasm2go/p135.Fn110
func Fn110(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p119.Fn284
func Fn284(*base.Module, int32, int32, int32) int32

//go:linkname Fn286 github.com/syumai/phpwasm2go/p100.Fn286
func Fn286(*base.Module, int32, int32, int32)

//go:linkname Fn334 github.com/syumai/phpwasm2go/p104.Fn334
func Fn334(*base.Module, int32, int32, int32)

//go:linkname Fn344 github.com/syumai/phpwasm2go/p139.Fn344
func Fn344(*base.Module, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn421 github.com/syumai/phpwasm2go/p142.Fn421
func Fn421(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn424 github.com/syumai/phpwasm2go/p139.Fn424
func Fn424(*base.Module, int32, int32, float64, int32)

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

//go:linkname Fn1397 github.com/syumai/phpwasm2go/p135.Fn1397
func Fn1397(*base.Module, int32, int32) int32

//go:linkname Fn1951 github.com/syumai/phpwasm2go/p116.Fn1951
func Fn1951(*base.Module, int32, int32, int32) int32

//go:linkname Fn2107 github.com/syumai/phpwasm2go/p139.Fn2107
func Fn2107(*base.Module, int32, int32) int32

//go:linkname Fn3203 github.com/syumai/phpwasm2go/p134.Fn3203
func Fn3203(*base.Module, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5100 github.com/syumai/phpwasm2go/p120.Fn5100
func Fn5100(*base.Module, int32, int32, int32) int32

//go:linkname Fn5101 github.com/syumai/phpwasm2go/p119.Fn5101
func Fn5101(*base.Module, int32)

//go:linkname Fn5102 github.com/syumai/phpwasm2go/p143.Fn5102
func Fn5102(*base.Module, int32, int32, int32) int32

//go:linkname Fn5106 github.com/syumai/phpwasm2go/p122.Fn5106
func Fn5106(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5159 github.com/syumai/phpwasm2go/p120.Fn5159
func Fn5159(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5758 github.com/syumai/phpwasm2go/p101.Fn5758
func Fn5758(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5761 github.com/syumai/phpwasm2go/p120.Fn5761
func Fn5761(*base.Module, int32)

//go:linkname Fn5764 github.com/syumai/phpwasm2go/p94.Fn5764
func Fn5764(*base.Module, int32, int32) int32

//go:linkname Fn5766 github.com/syumai/phpwasm2go/p131.Fn5766
func Fn5766(*base.Module, int32, int32) int32

//go:linkname Fn5767 github.com/syumai/phpwasm2go/p126.Fn5767
func Fn5767(*base.Module, int32, int32)

//go:linkname Fn5768 github.com/syumai/phpwasm2go/p128.Fn5768
func Fn5768(*base.Module, int32)

//go:linkname Fn5769 github.com/syumai/phpwasm2go/p120.Fn5769
func Fn5769(*base.Module, int32, int32)

//go:linkname Fn5773 github.com/syumai/phpwasm2go/p111.Fn5773
func Fn5773(*base.Module, int32, int32, int32) int32

//go:linkname Fn5774 github.com/syumai/phpwasm2go/p122.Fn5774
func Fn5774(*base.Module, int32, int32) int32

//go:linkname Fn5775 github.com/syumai/phpwasm2go/p130.Fn5775
func Fn5775(*base.Module, int32, int32)

//go:linkname Fn5793 github.com/syumai/phpwasm2go/p100.Fn5793
func Fn5793(*base.Module, int32, int32, int32) int32

//go:linkname Fn5794 github.com/syumai/phpwasm2go/p96.Fn5794
func Fn5794(*base.Module, int32, int32) int32

//go:linkname Fn5796 github.com/syumai/phpwasm2go/p40.Fn5796
func Fn5796(*base.Module, int32, int32) int32

//go:linkname Fn5797 github.com/syumai/phpwasm2go/p40.Fn5797
func Fn5797(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5798 github.com/syumai/phpwasm2go/p107.Fn5798
func Fn5798(*base.Module, int32, int32) int32

//go:linkname Fn12128 github.com/syumai/phpwasm2go/p66.Fn12128
func Fn12128(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12129 github.com/syumai/phpwasm2go/p45.Fn12129
func Fn12129(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12131 github.com/syumai/phpwasm2go/p48.Fn12131
func Fn12131(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12132 github.com/syumai/phpwasm2go/p48.Fn12132
func Fn12132(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12137 github.com/syumai/phpwasm2go/p138.Fn12137
func Fn12137(*base.Module, int32)

//go:linkname Fn12138 github.com/syumai/phpwasm2go/p43.Fn12138
func Fn12138(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12139 github.com/syumai/phpwasm2go/p81.Fn12139
func Fn12139(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12145 github.com/syumai/phpwasm2go/p86.Fn12145
func Fn12145(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12148 github.com/syumai/phpwasm2go/p18.Fn12148
func Fn12148(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12149 github.com/syumai/phpwasm2go/p112.Fn12149
func Fn12149(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12150 github.com/syumai/phpwasm2go/p108.Fn12150
func Fn12150(*base.Module, int32, int32, int32) int32

//go:linkname Fn12151 github.com/syumai/phpwasm2go/p101.Fn12151
func Fn12151(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12152 github.com/syumai/phpwasm2go/p49.Fn12152
func Fn12152(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12157 github.com/syumai/phpwasm2go/p119.Fn12157
func Fn12157(*base.Module, int32, int32) int32

//go:linkname Fn14962 github.com/syumai/phpwasm2go/p138.Fn14962
func Fn14962(*base.Module, int32, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15114 github.com/syumai/phpwasm2go/p114.Fn15114
func Fn15114(*base.Module, int32, int32)

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
