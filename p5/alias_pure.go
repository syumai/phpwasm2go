//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8271 github.com/syumai/phpwasm2go/p102.Fn8271
func Fn8271(*base.Module, int32, int32) int32

//go:linkname Fn8283 github.com/syumai/phpwasm2go/p105.Fn8283
func Fn8283(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8288 github.com/syumai/phpwasm2go/p151.Fn8288
func Fn8288(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9744 github.com/syumai/phpwasm2go/p148.Fn9744
func Fn9744(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11805 github.com/syumai/phpwasm2go/p150.Fn11805
func Fn11805(*base.Module, int32, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11967 github.com/syumai/phpwasm2go/p128.Fn11967
func Fn11967(*base.Module, int32, float64, int32, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21869 github.com/syumai/phpwasm2go/p141.Fn21869
func Fn21869(*base.Module, int32, int32)

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p147.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p123.Fn21878
func Fn21878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p138.Fn21880
func Fn21880(*base.Module, int32, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p144.Fn21881
func Fn21881(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p139.Fn21883
func Fn21883(*base.Module, int32, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21934 github.com/syumai/phpwasm2go/p151.Fn21934
func Fn21934(*base.Module, int32) int32

//go:linkname Fn21941 github.com/syumai/phpwasm2go/p149.Fn21941
func Fn21941(*base.Module, int32) int32

//go:linkname Fn21943 github.com/syumai/phpwasm2go/p148.Fn21943
func Fn21943(*base.Module, int32) int32

//go:linkname Fn21945 github.com/syumai/phpwasm2go/p146.Fn21945
func Fn21945(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p151.Fn21969
func Fn21969(*base.Module, int32) int32

//go:linkname Fn21971 github.com/syumai/phpwasm2go/p94.Fn21971
func Fn21971(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21980 github.com/syumai/phpwasm2go/p123.Fn21980
func Fn21980(*base.Module, int32, int32) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn21987 github.com/syumai/phpwasm2go/p143.Fn21987
func Fn21987(*base.Module, int32)

//go:linkname Fn21990 github.com/syumai/phpwasm2go/p149.Fn21990
func Fn21990(*base.Module, int32, int32) int32

//go:linkname Fn21992 github.com/syumai/phpwasm2go/p148.Fn21992
func Fn21992(*base.Module, int32) int32

//go:linkname Fn21996 github.com/syumai/phpwasm2go/p144.Fn21996
func Fn21996(*base.Module, int32, int32, int32) int32

//go:linkname Fn21998 github.com/syumai/phpwasm2go/p74.Fn21998
func Fn21998(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22000 github.com/syumai/phpwasm2go/p120.Fn22000
func Fn22000(*base.Module, int32, int32) int32

//go:linkname Fn22011 github.com/syumai/phpwasm2go/p55.Fn22011
func Fn22011(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22021 github.com/syumai/phpwasm2go/p129.Fn22021
func Fn22021(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22026 github.com/syumai/phpwasm2go/p132.Fn22026
func Fn22026(*base.Module, int32) int32

//go:linkname Fn22028 github.com/syumai/phpwasm2go/p127.Fn22028
func Fn22028(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22029 github.com/syumai/phpwasm2go/p32.Fn22029
func Fn22029(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22037 github.com/syumai/phpwasm2go/p117.Fn22037
func Fn22037(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22039 github.com/syumai/phpwasm2go/p116.Fn22039
func Fn22039(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22040 github.com/syumai/phpwasm2go/p151.Fn22040
func Fn22040(*base.Module, int32)

//go:linkname Fn22041 github.com/syumai/phpwasm2go/p144.Fn22041
func Fn22041(*base.Module, int32, int32) int32

//go:linkname Fn22549 github.com/syumai/phpwasm2go/p140.Fn22549
func Fn22549(*base.Module, int32, int32)

//go:linkname Fn22747 github.com/syumai/phpwasm2go/p149.Fn22747
func Fn22747(*base.Module, int32) int32

//go:linkname Fn22761 github.com/syumai/phpwasm2go/p147.Fn22761
func Fn22761(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22767 github.com/syumai/phpwasm2go/p149.Fn22767
func Fn22767(*base.Module, int32)

//go:linkname Fn22769 github.com/syumai/phpwasm2go/p148.Fn22769
func Fn22769(*base.Module, int32)

//go:linkname Fn22770 github.com/syumai/phpwasm2go/p149.Fn22770
func Fn22770(*base.Module, int32, int32) int32

//go:linkname Fn22774 github.com/syumai/phpwasm2go/p144.Fn22774
func Fn22774(*base.Module, int32, int32, int32) int32

//go:linkname Fn22776 github.com/syumai/phpwasm2go/p151.Fn22776
func Fn22776(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22778 github.com/syumai/phpwasm2go/p95.Fn22778
func Fn22778(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22779 github.com/syumai/phpwasm2go/p134.Fn22779
func Fn22779(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22781 github.com/syumai/phpwasm2go/p135.Fn22781
func Fn22781(*base.Module, int32)

//go:linkname Fn22786 github.com/syumai/phpwasm2go/p126.Fn22786
func Fn22786(*base.Module, int32, int32) int32

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p151.Fn22788
func Fn22788(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22791 github.com/syumai/phpwasm2go/p151.Fn22791
func Fn22791(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22811 github.com/syumai/phpwasm2go/p96.Fn22811
func Fn22811(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22816 github.com/syumai/phpwasm2go/p128.Fn22816
func Fn22816(*base.Module, int32, int32, int32)

//go:linkname Fn22823 github.com/syumai/phpwasm2go/p96.Fn22823
func Fn22823(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22841 github.com/syumai/phpwasm2go/p133.Fn22841
func Fn22841(*base.Module, int32) int32

//go:linkname Fn22842 github.com/syumai/phpwasm2go/p128.Fn22842
func Fn22842(*base.Module, int32, int32, int32) int32

//go:linkname Fn22843 github.com/syumai/phpwasm2go/p134.Fn22843
func Fn22843(*base.Module, int32, int32) int32

//go:linkname Fn22854 github.com/syumai/phpwasm2go/p94.Fn22854
func Fn22854(*base.Module, int32, int32, int32) int32

//go:linkname Fn22855 github.com/syumai/phpwasm2go/p107.Fn22855
func Fn22855(*base.Module, int32, int32, int32) int32

//go:linkname Fn22856 github.com/syumai/phpwasm2go/p131.Fn22856
func Fn22856(*base.Module, int32, int32, int32) int32

//go:linkname Fn22857 github.com/syumai/phpwasm2go/p130.Fn22857
func Fn22857(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22872 github.com/syumai/phpwasm2go/p140.Fn22872
func Fn22872(*base.Module, int32)

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p147.Fn23004
func Fn23004(*base.Module, int32)

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p122.Fn23014
func Fn23014(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23023 github.com/syumai/phpwasm2go/p147.Fn23023
func Fn23023(*base.Module, int32, int32)

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p143.Fn23060
func Fn23060(*base.Module, int32, int32)

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23138 github.com/syumai/phpwasm2go/p140.Fn23138
func Fn23138(*base.Module, int32)

//go:linkname Fn23139 github.com/syumai/phpwasm2go/p115.Fn23139
func Fn23139(*base.Module, int32, int32, int32) int32

//go:linkname Fn23140 github.com/syumai/phpwasm2go/p138.Fn23140
func Fn23140(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p115.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23183 github.com/syumai/phpwasm2go/p108.Fn23183
func Fn23183(*base.Module, int32, int32, int32)

//go:linkname Fn23184 github.com/syumai/phpwasm2go/p143.Fn23184
func Fn23184(*base.Module, int32)

//go:linkname Fn23191 github.com/syumai/phpwasm2go/p129.Fn23191
func Fn23191(*base.Module, int32, int32, int32) int32

//go:linkname Fn23207 github.com/syumai/phpwasm2go/p97.Fn23207
func Fn23207(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23214 github.com/syumai/phpwasm2go/p112.Fn23214
func Fn23214(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23280 github.com/syumai/phpwasm2go/p150.Fn23280
func Fn23280(*base.Module, int32, int32, int32)

//go:linkname Fn23284 github.com/syumai/phpwasm2go/p146.Fn23284
func Fn23284(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23368 github.com/syumai/phpwasm2go/p146.Fn23368
func Fn23368(*base.Module, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p144.Fn23369
func Fn23369(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23371 github.com/syumai/phpwasm2go/p146.Fn23371
func Fn23371(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p143.Fn23372
func Fn23372(*base.Module, int32) int32

//go:linkname Fn23377 github.com/syumai/phpwasm2go/p137.Fn23377
func Fn23377(*base.Module, int32, int32, int32)

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p136.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23380 github.com/syumai/phpwasm2go/p144.Fn23380
func Fn23380(*base.Module, int32, int32, int32)

//go:linkname Fn23381 github.com/syumai/phpwasm2go/p124.Fn23381
func Fn23381(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23383 github.com/syumai/phpwasm2go/p141.Fn23383
func Fn23383(*base.Module, int32, int32)

//go:linkname Fn23386 github.com/syumai/phpwasm2go/p134.Fn23386
func Fn23386(*base.Module, int32, int32) int32

//go:linkname Fn23390 github.com/syumai/phpwasm2go/p147.Fn23390
func Fn23390(*base.Module, int32, int32, int32)

//go:linkname Fn26129 github.com/syumai/phpwasm2go/p141.Fn26129
func Fn26129(*base.Module, int32) int32

//go:linkname Fn26175 github.com/syumai/phpwasm2go/p79.Fn26175
func Fn26175(*base.Module, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26277 github.com/syumai/phpwasm2go/p150.Fn26277
func Fn26277(*base.Module, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p146.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p120.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p72.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26478 github.com/syumai/phpwasm2go/p126.Fn26478
func Fn26478(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26485 github.com/syumai/phpwasm2go/p145.Fn26485
func Fn26485(*base.Module, int32, int32, int32, int32, int32) int32
