//go:build !arm64 && !amd64

package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2340 github.com/syumai/phpwasm2go/p70.Fn2340
func Fn2340(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2341 github.com/syumai/phpwasm2go/p48.Fn2341
func Fn2341(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2343 github.com/syumai/phpwasm2go/p50.Fn2343
func Fn2343(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2344 github.com/syumai/phpwasm2go/p51.Fn2344
func Fn2344(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2349 github.com/syumai/phpwasm2go/p146.Fn2349
func Fn2349(*base.Module, int32)

//go:linkname Fn2350 github.com/syumai/phpwasm2go/p46.Fn2350
func Fn2350(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2351 github.com/syumai/phpwasm2go/p86.Fn2351
func Fn2351(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2357 github.com/syumai/phpwasm2go/p91.Fn2357
func Fn2357(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2360 github.com/syumai/phpwasm2go/p21.Fn2360
func Fn2360(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2361 github.com/syumai/phpwasm2go/p119.Fn2361
func Fn2361(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2362 github.com/syumai/phpwasm2go/p114.Fn2362
func Fn2362(*base.Module, int32, int32, int32) int32

//go:linkname Fn2363 github.com/syumai/phpwasm2go/p107.Fn2363
func Fn2363(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2364 github.com/syumai/phpwasm2go/p52.Fn2364
func Fn2364(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2369 github.com/syumai/phpwasm2go/p125.Fn2369
func Fn2369(*base.Module, int32, int32) int32

//go:linkname Fn7688 github.com/syumai/phpwasm2go/p122.Fn7688
func Fn7688(*base.Module, int32, int32, int32) int32

//go:linkname Fn8114 github.com/syumai/phpwasm2go/p147.Fn8114
func Fn8114(*base.Module, int32, int32) int32

//go:linkname Fn9335 github.com/syumai/phpwasm2go/p143.Fn9335
func Fn9335(*base.Module, int32, int32) int32

//go:linkname Fn9458 github.com/syumai/phpwasm2go/p141.Fn9458
func Fn9458(*base.Module, int32, int32) int32

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p150.Fn9708
func Fn9708(*base.Module, int32, int32, int32) int32

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p145.Fn9710
func Fn9710(*base.Module, int32, int32, int32)

//go:linkname Fn9712 github.com/syumai/phpwasm2go/p152.Fn9712
func Fn9712(*base.Module, int32) int32

//go:linkname Fn9720 github.com/syumai/phpwasm2go/p61.Fn9720
func Fn9720(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p101.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9971 github.com/syumai/phpwasm2go/p7.Fn9971
func Fn9971(*base.Module) int32

//go:linkname Fn10121 github.com/syumai/phpwasm2go/p146.Fn10121
func Fn10121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p151.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10126 github.com/syumai/phpwasm2go/p147.Fn10126
func Fn10126(*base.Module, int32, int32, float64, int32)

//go:linkname Fn10143 github.com/syumai/phpwasm2go/p126.Fn10143
func Fn10143(*base.Module, int32, int32, int32) int32

//go:linkname Fn10145 github.com/syumai/phpwasm2go/p105.Fn10145
func Fn10145(*base.Module, int32, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11609 github.com/syumai/phpwasm2go/p110.Fn11609
func Fn11609(*base.Module, int32, int32, int32)

//go:linkname Fn11619 github.com/syumai/phpwasm2go/p147.Fn11619
func Fn11619(*base.Module, int32, int32) int32

//go:linkname Fn11726 github.com/syumai/phpwasm2go/p143.Fn11726
func Fn11726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12222 github.com/syumai/phpwasm2go/p127.Fn12222
func Fn12222(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p134.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12780 github.com/syumai/phpwasm2go/p127.Fn12780
func Fn12780(*base.Module, int32, int32, int32) int32

//go:linkname Fn12781 github.com/syumai/phpwasm2go/p126.Fn12781
func Fn12781(*base.Module, int32)

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p151.Fn12782
func Fn12782(*base.Module, int32, int32, int32) int32

//go:linkname Fn12786 github.com/syumai/phpwasm2go/p129.Fn12786
func Fn12786(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12870 github.com/syumai/phpwasm2go/p106.Fn12870
func Fn12870(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12873 github.com/syumai/phpwasm2go/p126.Fn12873
func Fn12873(*base.Module, int32)

//go:linkname Fn12876 github.com/syumai/phpwasm2go/p99.Fn12876
func Fn12876(*base.Module, int32, int32) int32

//go:linkname Fn12878 github.com/syumai/phpwasm2go/p138.Fn12878
func Fn12878(*base.Module, int32, int32) int32

//go:linkname Fn12879 github.com/syumai/phpwasm2go/p134.Fn12879
func Fn12879(*base.Module, int32, int32)

//go:linkname Fn12880 github.com/syumai/phpwasm2go/p136.Fn12880
func Fn12880(*base.Module, int32)

//go:linkname Fn12881 github.com/syumai/phpwasm2go/p127.Fn12881
func Fn12881(*base.Module, int32, int32)

//go:linkname Fn12885 github.com/syumai/phpwasm2go/p117.Fn12885
func Fn12885(*base.Module, int32, int32, int32) int32

//go:linkname Fn12886 github.com/syumai/phpwasm2go/p129.Fn12886
func Fn12886(*base.Module, int32, int32) int32

//go:linkname Fn12887 github.com/syumai/phpwasm2go/p137.Fn12887
func Fn12887(*base.Module, int32, int32)

//go:linkname Fn12905 github.com/syumai/phpwasm2go/p105.Fn12905
func Fn12905(*base.Module, int32, int32, int32) int32

//go:linkname Fn12906 github.com/syumai/phpwasm2go/p102.Fn12906
func Fn12906(*base.Module, int32, int32) int32

//go:linkname Fn12908 github.com/syumai/phpwasm2go/p55.Fn12908
func Fn12908(*base.Module, int32, int32) int32

//go:linkname Fn12909 github.com/syumai/phpwasm2go/p55.Fn12909
func Fn12909(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12910 github.com/syumai/phpwasm2go/p113.Fn12910
func Fn12910(*base.Module, int32, int32) int32

//go:linkname Fn20774 github.com/syumai/phpwasm2go/p146.Fn20774
func Fn20774(*base.Module, int32, int32) int32

//go:linkname Fn20780 github.com/syumai/phpwasm2go/p138.Fn20780
func Fn20780(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21440 github.com/syumai/phpwasm2go/p121.Fn21440
func Fn21440(*base.Module, int32, int32)

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
