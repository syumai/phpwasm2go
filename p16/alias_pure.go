//go:build !arm64 && !amd64

package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2339 github.com/syumai/phpwasm2go/p70.Fn2339
func Fn2339(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2340 github.com/syumai/phpwasm2go/p48.Fn2340
func Fn2340(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2342 github.com/syumai/phpwasm2go/p50.Fn2342
func Fn2342(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2343 github.com/syumai/phpwasm2go/p51.Fn2343
func Fn2343(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2348 github.com/syumai/phpwasm2go/p146.Fn2348
func Fn2348(*base.Module, int32)

//go:linkname Fn2349 github.com/syumai/phpwasm2go/p46.Fn2349
func Fn2349(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2350 github.com/syumai/phpwasm2go/p86.Fn2350
func Fn2350(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2356 github.com/syumai/phpwasm2go/p91.Fn2356
func Fn2356(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2359 github.com/syumai/phpwasm2go/p21.Fn2359
func Fn2359(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2360 github.com/syumai/phpwasm2go/p119.Fn2360
func Fn2360(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2361 github.com/syumai/phpwasm2go/p114.Fn2361
func Fn2361(*base.Module, int32, int32, int32) int32

//go:linkname Fn2362 github.com/syumai/phpwasm2go/p107.Fn2362
func Fn2362(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2363 github.com/syumai/phpwasm2go/p52.Fn2363
func Fn2363(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2368 github.com/syumai/phpwasm2go/p125.Fn2368
func Fn2368(*base.Module, int32, int32) int32

//go:linkname Fn7687 github.com/syumai/phpwasm2go/p122.Fn7687
func Fn7687(*base.Module, int32, int32, int32) int32

//go:linkname Fn8113 github.com/syumai/phpwasm2go/p147.Fn8113
func Fn8113(*base.Module, int32, int32) int32

//go:linkname Fn9334 github.com/syumai/phpwasm2go/p143.Fn9334
func Fn9334(*base.Module, int32, int32) int32

//go:linkname Fn9457 github.com/syumai/phpwasm2go/p141.Fn9457
func Fn9457(*base.Module, int32, int32) int32

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9707 github.com/syumai/phpwasm2go/p150.Fn9707
func Fn9707(*base.Module, int32, int32, int32) int32

//go:linkname Fn9709 github.com/syumai/phpwasm2go/p145.Fn9709
func Fn9709(*base.Module, int32, int32, int32)

//go:linkname Fn9711 github.com/syumai/phpwasm2go/p152.Fn9711
func Fn9711(*base.Module, int32) int32

//go:linkname Fn9719 github.com/syumai/phpwasm2go/p61.Fn9719
func Fn9719(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p101.Fn9732
func Fn9732(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9970 github.com/syumai/phpwasm2go/p7.Fn9970
func Fn9970(*base.Module) int32

//go:linkname Fn10120 github.com/syumai/phpwasm2go/p146.Fn10120
func Fn10120(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p151.Fn10122
func Fn10122(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10125 github.com/syumai/phpwasm2go/p147.Fn10125
func Fn10125(*base.Module, int32, int32, float64, int32)

//go:linkname Fn10142 github.com/syumai/phpwasm2go/p126.Fn10142
func Fn10142(*base.Module, int32, int32, int32) int32

//go:linkname Fn10144 github.com/syumai/phpwasm2go/p105.Fn10144
func Fn10144(*base.Module, int32, int32, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11608 github.com/syumai/phpwasm2go/p110.Fn11608
func Fn11608(*base.Module, int32, int32, int32)

//go:linkname Fn11618 github.com/syumai/phpwasm2go/p147.Fn11618
func Fn11618(*base.Module, int32, int32) int32

//go:linkname Fn11725 github.com/syumai/phpwasm2go/p143.Fn11725
func Fn11725(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12199 github.com/syumai/phpwasm2go/p107.Fn12199
func Fn12199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12221 github.com/syumai/phpwasm2go/p127.Fn12221
func Fn12221(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p134.Fn12633
func Fn12633(*base.Module, int32, int32) int32

//go:linkname Fn12779 github.com/syumai/phpwasm2go/p127.Fn12779
func Fn12779(*base.Module, int32, int32, int32) int32

//go:linkname Fn12780 github.com/syumai/phpwasm2go/p126.Fn12780
func Fn12780(*base.Module, int32)

//go:linkname Fn12781 github.com/syumai/phpwasm2go/p151.Fn12781
func Fn12781(*base.Module, int32, int32, int32) int32

//go:linkname Fn12785 github.com/syumai/phpwasm2go/p129.Fn12785
func Fn12785(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12869 github.com/syumai/phpwasm2go/p106.Fn12869
func Fn12869(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12872 github.com/syumai/phpwasm2go/p126.Fn12872
func Fn12872(*base.Module, int32)

//go:linkname Fn12875 github.com/syumai/phpwasm2go/p99.Fn12875
func Fn12875(*base.Module, int32, int32) int32

//go:linkname Fn12877 github.com/syumai/phpwasm2go/p138.Fn12877
func Fn12877(*base.Module, int32, int32) int32

//go:linkname Fn12878 github.com/syumai/phpwasm2go/p134.Fn12878
func Fn12878(*base.Module, int32, int32)

//go:linkname Fn12879 github.com/syumai/phpwasm2go/p136.Fn12879
func Fn12879(*base.Module, int32)

//go:linkname Fn12880 github.com/syumai/phpwasm2go/p127.Fn12880
func Fn12880(*base.Module, int32, int32)

//go:linkname Fn12884 github.com/syumai/phpwasm2go/p117.Fn12884
func Fn12884(*base.Module, int32, int32, int32) int32

//go:linkname Fn12885 github.com/syumai/phpwasm2go/p129.Fn12885
func Fn12885(*base.Module, int32, int32) int32

//go:linkname Fn12886 github.com/syumai/phpwasm2go/p137.Fn12886
func Fn12886(*base.Module, int32, int32)

//go:linkname Fn12904 github.com/syumai/phpwasm2go/p105.Fn12904
func Fn12904(*base.Module, int32, int32, int32) int32

//go:linkname Fn12905 github.com/syumai/phpwasm2go/p102.Fn12905
func Fn12905(*base.Module, int32, int32) int32

//go:linkname Fn12907 github.com/syumai/phpwasm2go/p55.Fn12907
func Fn12907(*base.Module, int32, int32) int32

//go:linkname Fn12908 github.com/syumai/phpwasm2go/p55.Fn12908
func Fn12908(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12909 github.com/syumai/phpwasm2go/p113.Fn12909
func Fn12909(*base.Module, int32, int32) int32

//go:linkname Fn20773 github.com/syumai/phpwasm2go/p146.Fn20773
func Fn20773(*base.Module, int32, int32) int32

//go:linkname Fn20779 github.com/syumai/phpwasm2go/p138.Fn20779
func Fn20779(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21439 github.com/syumai/phpwasm2go/p121.Fn21439
func Fn21439(*base.Module, int32, int32)

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
