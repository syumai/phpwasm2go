//go:build !arm64 && !amd64

package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2336 github.com/syumai/phpwasm2go/p70.Fn2336
func Fn2336(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2337 github.com/syumai/phpwasm2go/p48.Fn2337
func Fn2337(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2339 github.com/syumai/phpwasm2go/p50.Fn2339
func Fn2339(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2340 github.com/syumai/phpwasm2go/p51.Fn2340
func Fn2340(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2345 github.com/syumai/phpwasm2go/p146.Fn2345
func Fn2345(*base.Module, int32)

//go:linkname Fn2346 github.com/syumai/phpwasm2go/p46.Fn2346
func Fn2346(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2347 github.com/syumai/phpwasm2go/p86.Fn2347
func Fn2347(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2353 github.com/syumai/phpwasm2go/p91.Fn2353
func Fn2353(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2356 github.com/syumai/phpwasm2go/p21.Fn2356
func Fn2356(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2357 github.com/syumai/phpwasm2go/p119.Fn2357
func Fn2357(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2358 github.com/syumai/phpwasm2go/p114.Fn2358
func Fn2358(*base.Module, int32, int32, int32) int32

//go:linkname Fn2359 github.com/syumai/phpwasm2go/p107.Fn2359
func Fn2359(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2360 github.com/syumai/phpwasm2go/p52.Fn2360
func Fn2360(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2365 github.com/syumai/phpwasm2go/p125.Fn2365
func Fn2365(*base.Module, int32, int32) int32

//go:linkname Fn7684 github.com/syumai/phpwasm2go/p122.Fn7684
func Fn7684(*base.Module, int32, int32, int32) int32

//go:linkname Fn8110 github.com/syumai/phpwasm2go/p146.Fn8110
func Fn8110(*base.Module, int32, int32) int32

//go:linkname Fn9331 github.com/syumai/phpwasm2go/p143.Fn9331
func Fn9331(*base.Module, int32, int32) int32

//go:linkname Fn9454 github.com/syumai/phpwasm2go/p141.Fn9454
func Fn9454(*base.Module, int32, int32) int32

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9704 github.com/syumai/phpwasm2go/p150.Fn9704
func Fn9704(*base.Module, int32, int32, int32) int32

//go:linkname Fn9706 github.com/syumai/phpwasm2go/p145.Fn9706
func Fn9706(*base.Module, int32, int32, int32)

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p152.Fn9708
func Fn9708(*base.Module, int32) int32

//go:linkname Fn9716 github.com/syumai/phpwasm2go/p61.Fn9716
func Fn9716(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/phpwasm2go/p101.Fn9729
func Fn9729(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9967 github.com/syumai/phpwasm2go/p7.Fn9967
func Fn9967(*base.Module) int32

//go:linkname Fn10117 github.com/syumai/phpwasm2go/p146.Fn10117
func Fn10117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10119 github.com/syumai/phpwasm2go/p151.Fn10119
func Fn10119(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p147.Fn10122
func Fn10122(*base.Module, int32, int32, float64, int32)

//go:linkname Fn10139 github.com/syumai/phpwasm2go/p126.Fn10139
func Fn10139(*base.Module, int32, int32, int32) int32

//go:linkname Fn10141 github.com/syumai/phpwasm2go/p105.Fn10141
func Fn10141(*base.Module, int32, int32, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11605 github.com/syumai/phpwasm2go/p110.Fn11605
func Fn11605(*base.Module, int32, int32, int32)

//go:linkname Fn11615 github.com/syumai/phpwasm2go/p147.Fn11615
func Fn11615(*base.Module, int32, int32) int32

//go:linkname Fn11722 github.com/syumai/phpwasm2go/p143.Fn11722
func Fn11722(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12196 github.com/syumai/phpwasm2go/p107.Fn12196
func Fn12196(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12218 github.com/syumai/phpwasm2go/p127.Fn12218
func Fn12218(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p146.Fn12616
func Fn12616(*base.Module, int32) int32

//go:linkname Fn12630 github.com/syumai/phpwasm2go/p134.Fn12630
func Fn12630(*base.Module, int32, int32) int32

//go:linkname Fn12776 github.com/syumai/phpwasm2go/p127.Fn12776
func Fn12776(*base.Module, int32, int32, int32) int32

//go:linkname Fn12777 github.com/syumai/phpwasm2go/p126.Fn12777
func Fn12777(*base.Module, int32)

//go:linkname Fn12778 github.com/syumai/phpwasm2go/p151.Fn12778
func Fn12778(*base.Module, int32, int32, int32) int32

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p129.Fn12782
func Fn12782(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12866 github.com/syumai/phpwasm2go/p106.Fn12866
func Fn12866(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12869 github.com/syumai/phpwasm2go/p126.Fn12869
func Fn12869(*base.Module, int32)

//go:linkname Fn12872 github.com/syumai/phpwasm2go/p99.Fn12872
func Fn12872(*base.Module, int32, int32) int32

//go:linkname Fn12874 github.com/syumai/phpwasm2go/p138.Fn12874
func Fn12874(*base.Module, int32, int32) int32

//go:linkname Fn12875 github.com/syumai/phpwasm2go/p134.Fn12875
func Fn12875(*base.Module, int32, int32)

//go:linkname Fn12876 github.com/syumai/phpwasm2go/p136.Fn12876
func Fn12876(*base.Module, int32)

//go:linkname Fn12877 github.com/syumai/phpwasm2go/p127.Fn12877
func Fn12877(*base.Module, int32, int32)

//go:linkname Fn12881 github.com/syumai/phpwasm2go/p117.Fn12881
func Fn12881(*base.Module, int32, int32, int32) int32

//go:linkname Fn12882 github.com/syumai/phpwasm2go/p129.Fn12882
func Fn12882(*base.Module, int32, int32) int32

//go:linkname Fn12883 github.com/syumai/phpwasm2go/p137.Fn12883
func Fn12883(*base.Module, int32, int32)

//go:linkname Fn12901 github.com/syumai/phpwasm2go/p105.Fn12901
func Fn12901(*base.Module, int32, int32, int32) int32

//go:linkname Fn12902 github.com/syumai/phpwasm2go/p102.Fn12902
func Fn12902(*base.Module, int32, int32) int32

//go:linkname Fn12904 github.com/syumai/phpwasm2go/p55.Fn12904
func Fn12904(*base.Module, int32, int32) int32

//go:linkname Fn12905 github.com/syumai/phpwasm2go/p55.Fn12905
func Fn12905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12906 github.com/syumai/phpwasm2go/p113.Fn12906
func Fn12906(*base.Module, int32, int32) int32

//go:linkname Fn20770 github.com/syumai/phpwasm2go/p146.Fn20770
func Fn20770(*base.Module, int32, int32) int32

//go:linkname Fn20776 github.com/syumai/phpwasm2go/p138.Fn20776
func Fn20776(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21436 github.com/syumai/phpwasm2go/p121.Fn21436
func Fn21436(*base.Module, int32, int32)

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
