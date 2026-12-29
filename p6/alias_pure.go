//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8094 github.com/syumai/phpwasm2go/p135.Fn8094
func Fn8094(*base.Module, int32, int32, int32)

//go:linkname Fn8097 github.com/syumai/phpwasm2go/p55.Fn8097
func Fn8097(*base.Module, int32, int32, int32) int32

//go:linkname Fn9097 github.com/syumai/phpwasm2go/p151.Fn9097
func Fn9097(*base.Module, int32, int32) int32

//go:linkname Fn9103 github.com/syumai/phpwasm2go/p114.Fn9103
func Fn9103(*base.Module, int32, int32, int32) int32

//go:linkname Fn9122 github.com/syumai/phpwasm2go/p151.Fn9122
func Fn9122(*base.Module)

//go:linkname Fn9282 github.com/syumai/phpwasm2go/p117.Fn9282
func Fn9282(*base.Module)

//go:linkname Fn9283 github.com/syumai/phpwasm2go/p126.Fn9283
func Fn9283(*base.Module)

//go:linkname Fn9284 github.com/syumai/phpwasm2go/p146.Fn9284
func Fn9284(*base.Module)

//go:linkname Fn9305 github.com/syumai/phpwasm2go/p150.Fn9305
func Fn9305(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9480 github.com/syumai/phpwasm2go/p144.Fn9480
func Fn9480(*base.Module, int32)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p150.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p145.Fn9584
func Fn9584(*base.Module, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9586 github.com/syumai/phpwasm2go/p143.Fn9586
func Fn9586(*base.Module, int32, int32) int32

//go:linkname Fn9595 github.com/syumai/phpwasm2go/p151.Fn9595
func Fn9595(*base.Module, int32, int32)

//go:linkname Fn9692 github.com/syumai/phpwasm2go/p102.Fn9692
func Fn9692(*base.Module, int32) int32

//go:linkname Fn9693 github.com/syumai/phpwasm2go/p56.Fn9693
func Fn9693(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9694 github.com/syumai/phpwasm2go/p110.Fn9694
func Fn9694(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9714 github.com/syumai/phpwasm2go/p142.Fn9714
func Fn9714(*base.Module, int32, int32)

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9964 github.com/syumai/phpwasm2go/p143.Fn9964
func Fn9964(*base.Module, int32, int32, int32)

//go:linkname Fn10121 github.com/syumai/phpwasm2go/p146.Fn10121
func Fn10121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p147.Fn10122
func Fn10122(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p151.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10124 github.com/syumai/phpwasm2go/p82.Fn10124
func Fn10124(*base.Module, int32) int32

//go:linkname Fn10126 github.com/syumai/phpwasm2go/p147.Fn10126
func Fn10126(*base.Module, int32, int32, float64, int32)

//go:linkname Fn11352 github.com/syumai/phpwasm2go/p123.Fn11352
func Fn11352(*base.Module, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11449 github.com/syumai/phpwasm2go/p139.Fn11449
func Fn11449(*base.Module, int32)

//go:linkname Fn11452 github.com/syumai/phpwasm2go/p87.Fn11452
func Fn11452(*base.Module, int32)

//go:linkname Fn11477 github.com/syumai/phpwasm2go/p111.Fn11477
func Fn11477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11503 github.com/syumai/phpwasm2go/p87.Fn11503
func Fn11503(*base.Module, int32, int32)

//go:linkname Fn11523 github.com/syumai/phpwasm2go/p151.Fn11523
func Fn11523(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11587 github.com/syumai/phpwasm2go/p137.Fn11587
func Fn11587(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11597 github.com/syumai/phpwasm2go/p141.Fn11597
func Fn11597(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11609 github.com/syumai/phpwasm2go/p110.Fn11609
func Fn11609(*base.Module, int32, int32, int32)

//go:linkname Fn11619 github.com/syumai/phpwasm2go/p147.Fn11619
func Fn11619(*base.Module, int32, int32) int32

//go:linkname Fn11726 github.com/syumai/phpwasm2go/p143.Fn11726
func Fn11726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11730 github.com/syumai/phpwasm2go/p150.Fn11730
func Fn11730(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11731 github.com/syumai/phpwasm2go/p144.Fn11731
func Fn11731(*base.Module, int32, int32)

//go:linkname Fn11733 github.com/syumai/phpwasm2go/p145.Fn11733
func Fn11733(*base.Module, int32)

//go:linkname Fn11734 github.com/syumai/phpwasm2go/p150.Fn11734
func Fn11734(*base.Module, int32, int32)

//go:linkname Fn11857 github.com/syumai/phpwasm2go/p102.Fn11857
func Fn11857(*base.Module, int32, int32) int32

//go:linkname Fn11894 github.com/syumai/phpwasm2go/p144.Fn11894
func Fn11894(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11984 github.com/syumai/phpwasm2go/p143.Fn11984
func Fn11984(*base.Module, int32, int32, int32)

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32)

//go:linkname Fn12004 github.com/syumai/phpwasm2go/p103.Fn12004
func Fn12004(*base.Module, int32, int32, int32) int32

//go:linkname Fn12044 github.com/syumai/phpwasm2go/p150.Fn12044
func Fn12044(*base.Module)

//go:linkname Fn12048 github.com/syumai/phpwasm2go/p129.Fn12048
func Fn12048(*base.Module, int32, int32) int32

//go:linkname Fn12084 github.com/syumai/phpwasm2go/p137.Fn12084
func Fn12084(*base.Module, int32, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p100.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p13.Fn13931
func Fn13931(*base.Module) int32

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13933 github.com/syumai/phpwasm2go/p146.Fn13933
func Fn13933(*base.Module, int32)

//go:linkname Fn13934 github.com/syumai/phpwasm2go/p118.Fn13934
func Fn13934(*base.Module, int32, int64) int32

//go:linkname Fn13937 github.com/syumai/phpwasm2go/p148.Fn13937
func Fn13937(*base.Module, int32) int64

//go:linkname Fn13938 github.com/syumai/phpwasm2go/p13.Fn13938
func Fn13938(*base.Module, int32) float64

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p13.Fn13939
func Fn13939(*base.Module, int32, int32) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p129.Fn13942
func Fn13942(*base.Module, int32)

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p13.Fn13947
func Fn13947(*base.Module, int32, int32, int64) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p136.Fn13948
func Fn13948(*base.Module, int32, int32)

//go:linkname Fn13949 github.com/syumai/phpwasm2go/p13.Fn13949
func Fn13949(*base.Module, int32) int32

//go:linkname Fn13952 github.com/syumai/phpwasm2go/p145.Fn13952
func Fn13952(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13953 github.com/syumai/phpwasm2go/p70.Fn13953
func Fn13953(*base.Module, int32, int32)

//go:linkname Fn13977 github.com/syumai/phpwasm2go/p66.Fn13977
func Fn13977(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p126.Fn13978
func Fn13978(*base.Module, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn13986 github.com/syumai/phpwasm2go/p13.Fn13986
func Fn13986(*base.Module, int32, int32, int32) int32

//go:linkname Fn13987 github.com/syumai/phpwasm2go/p130.Fn13987
func Fn13987(*base.Module, int32, int32, int32)

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p150.Fn13988
func Fn13988(*base.Module, int32, int64)

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p80.Fn13989
func Fn13989(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn13990 github.com/syumai/phpwasm2go/p148.Fn13990
func Fn13990(*base.Module, int32)

//go:linkname Fn14002 github.com/syumai/phpwasm2go/p130.Fn14002
func Fn14002(*base.Module, int32)

//go:linkname Fn14005 github.com/syumai/phpwasm2go/p57.Fn14005
func Fn14005(*base.Module, int32, int32) int32

//go:linkname Fn14006 github.com/syumai/phpwasm2go/p54.Fn14006
func Fn14006(*base.Module, int32, int32, int32) int32

//go:linkname Fn14007 github.com/syumai/phpwasm2go/p111.Fn14007
func Fn14007(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14008 github.com/syumai/phpwasm2go/p132.Fn14008
func Fn14008(*base.Module, int32, int32) int32

//go:linkname Fn14011 github.com/syumai/phpwasm2go/p136.Fn14011
func Fn14011(*base.Module, int32, int32, int32) int32

//go:linkname Fn14012 github.com/syumai/phpwasm2go/p116.Fn14012
func Fn14012(*base.Module, int32)

//go:linkname Fn14013 github.com/syumai/phpwasm2go/p79.Fn14013
func Fn14013(*base.Module, int32) int32

//go:linkname Fn14014 github.com/syumai/phpwasm2go/p87.Fn14014
func Fn14014(*base.Module, int32) int32

//go:linkname Fn14015 github.com/syumai/phpwasm2go/p65.Fn14015
func Fn14015(*base.Module, int32) int32

//go:linkname Fn14020 github.com/syumai/phpwasm2go/p81.Fn14020
func Fn14020(*base.Module, int32)

//go:linkname Fn14021 github.com/syumai/phpwasm2go/p130.Fn14021
func Fn14021(*base.Module, int32)

//go:linkname Fn14023 github.com/syumai/phpwasm2go/p145.Fn14023
func Fn14023(*base.Module, int32) int32

//go:linkname Fn14032 github.com/syumai/phpwasm2go/p138.Fn14032
func Fn14032(*base.Module, int32, int32, int32) int32

//go:linkname Fn14033 github.com/syumai/phpwasm2go/p90.Fn14033
func Fn14033(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14035 github.com/syumai/phpwasm2go/p124.Fn14035
func Fn14035(*base.Module, int32) int32

//go:linkname Fn14037 github.com/syumai/phpwasm2go/p111.Fn14037
func Fn14037(*base.Module, int32, int32, int32) int32

//go:linkname Fn14039 github.com/syumai/phpwasm2go/p108.Fn14039
func Fn14039(*base.Module, int32, int32)

//go:linkname Fn14040 github.com/syumai/phpwasm2go/p132.Fn14040
func Fn14040(*base.Module, int32)

//go:linkname Fn14041 github.com/syumai/phpwasm2go/p96.Fn14041
func Fn14041(*base.Module, int32)

//go:linkname Fn14045 github.com/syumai/phpwasm2go/p39.Fn14045
func Fn14045(*base.Module, int32) int32

//go:linkname Fn14046 github.com/syumai/phpwasm2go/p130.Fn14046
func Fn14046(*base.Module, int32)

//go:linkname Fn14048 github.com/syumai/phpwasm2go/p143.Fn14048
func Fn14048(*base.Module, int32) int32

//go:linkname Fn14049 github.com/syumai/phpwasm2go/p147.Fn14049
func Fn14049(*base.Module, int32) int32

//go:linkname Fn14057 github.com/syumai/phpwasm2go/p135.Fn14057
func Fn14057(*base.Module, int32) int32

//go:linkname Fn14062 github.com/syumai/phpwasm2go/p13.Fn14062
func Fn14062(*base.Module, int32, int32) int32

//go:linkname Fn14073 github.com/syumai/phpwasm2go/p147.Fn14073
func Fn14073(*base.Module, int32, int32) int32

//go:linkname Fn14075 github.com/syumai/phpwasm2go/p52.Fn14075
func Fn14075(*base.Module, int32) int32

//go:linkname Fn14076 github.com/syumai/phpwasm2go/p140.Fn14076
func Fn14076(*base.Module, int32, int32) int32

//go:linkname Fn14077 github.com/syumai/phpwasm2go/p146.Fn14077
func Fn14077(*base.Module, int32)

//go:linkname Fn14078 github.com/syumai/phpwasm2go/p129.Fn14078
func Fn14078(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14103 github.com/syumai/phpwasm2go/p122.Fn14103
func Fn14103(*base.Module, int32, int32)

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p99.Fn14105
func Fn14105(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p150.Fn14109
func Fn14109(*base.Module, int32, int32, int32) int32

//go:linkname Fn14118 github.com/syumai/phpwasm2go/p61.Fn14118
func Fn14118(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14119 github.com/syumai/phpwasm2go/p53.Fn14119
func Fn14119(*base.Module, int32, int32, int32) int32

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p50.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14122 github.com/syumai/phpwasm2go/p36.Fn14122
func Fn14122(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p13.Fn14124
func Fn14124(*base.Module, int32, int64) int32

//go:linkname Fn14134 github.com/syumai/phpwasm2go/p64.Fn14134
func Fn14134(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14142 github.com/syumai/phpwasm2go/p125.Fn14142
func Fn14142(*base.Module, int32, int32, int32)

//go:linkname Fn14163 github.com/syumai/phpwasm2go/p64.Fn14163
func Fn14163(*base.Module, int32, int32, int32) int32

//go:linkname Fn14179 github.com/syumai/phpwasm2go/p76.Fn14179
func Fn14179(*base.Module, int32, int32, int32) int32

//go:linkname Fn14180 github.com/syumai/phpwasm2go/p124.Fn14180
func Fn14180(*base.Module, int32, int32)

//go:linkname Fn14186 github.com/syumai/phpwasm2go/p136.Fn14186
func Fn14186(*base.Module, int32, int32)

//go:linkname Fn14225 github.com/syumai/phpwasm2go/p67.Fn14225
func Fn14225(*base.Module, int32) int32

//go:linkname Fn14230 github.com/syumai/phpwasm2go/p102.Fn14230
func Fn14230(*base.Module, int32)

//go:linkname Fn14231 github.com/syumai/phpwasm2go/p142.Fn14231
func Fn14231(*base.Module, int32, int32, int32) int32

//go:linkname Fn14252 github.com/syumai/phpwasm2go/p115.Fn14252
func Fn14252(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14253 github.com/syumai/phpwasm2go/p47.Fn14253
func Fn14253(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14254 github.com/syumai/phpwasm2go/p147.Fn14254
func Fn14254(*base.Module, int32)

//go:linkname Fn14255 github.com/syumai/phpwasm2go/p52.Fn14255
func Fn14255(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14262 github.com/syumai/phpwasm2go/p107.Fn14262
func Fn14262(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14265 github.com/syumai/phpwasm2go/p144.Fn14265
func Fn14265(*base.Module, int32)

//go:linkname Fn14268 github.com/syumai/phpwasm2go/p132.Fn14268
func Fn14268(*base.Module, int32) int32

//go:linkname Fn14269 github.com/syumai/phpwasm2go/p76.Fn14269
func Fn14269(*base.Module, int32, int32)

//go:linkname Fn14270 github.com/syumai/phpwasm2go/p125.Fn14270
func Fn14270(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14271 github.com/syumai/phpwasm2go/p149.Fn14271
func Fn14271(*base.Module, int32) int32

//go:linkname Fn14272 github.com/syumai/phpwasm2go/p98.Fn14272
func Fn14272(*base.Module, int32, int32) int32

//go:linkname Fn14273 github.com/syumai/phpwasm2go/p116.Fn14273
func Fn14273(*base.Module, int32, int32)

//go:linkname Fn14275 github.com/syumai/phpwasm2go/p84.Fn14275
func Fn14275(*base.Module, int32, int32)

//go:linkname Fn14276 github.com/syumai/phpwasm2go/p111.Fn14276
func Fn14276(*base.Module, int32)

//go:linkname Fn14278 github.com/syumai/phpwasm2go/p87.Fn14278
func Fn14278(*base.Module, int32, int32, int32) int32

//go:linkname Fn14279 github.com/syumai/phpwasm2go/p130.Fn14279
func Fn14279(*base.Module, int32, int32, int32) int32

//go:linkname Fn14280 github.com/syumai/phpwasm2go/p116.Fn14280
func Fn14280(*base.Module, int32, int32) int32

//go:linkname Fn14283 github.com/syumai/phpwasm2go/p142.Fn14283
func Fn14283(*base.Module, int32, int32, int32) int32

//go:linkname Fn14285 github.com/syumai/phpwasm2go/p140.Fn14285
func Fn14285(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14286 github.com/syumai/phpwasm2go/p150.Fn14286
func Fn14286(*base.Module, int32)

//go:linkname Fn14287 github.com/syumai/phpwasm2go/p146.Fn14287
func Fn14287(*base.Module, int32, int32, int32)

//go:linkname Fn14288 github.com/syumai/phpwasm2go/p129.Fn14288
func Fn14288(*base.Module, int32) int32

//go:linkname Fn14289 github.com/syumai/phpwasm2go/p121.Fn14289
func Fn14289(*base.Module, int32, int32, int32)

//go:linkname Fn14290 github.com/syumai/phpwasm2go/p98.Fn14290
func Fn14290(*base.Module, int32, int32, int32) int32

//go:linkname Fn14291 github.com/syumai/phpwasm2go/p94.Fn14291
func Fn14291(*base.Module, int32, int32, int32) int32

//go:linkname Fn14292 github.com/syumai/phpwasm2go/p143.Fn14292
func Fn14292(*base.Module, int32) int32

//go:linkname Fn14293 github.com/syumai/phpwasm2go/p145.Fn14293
func Fn14293(*base.Module, int32) int32

//go:linkname Fn14295 github.com/syumai/phpwasm2go/p106.Fn14295
func Fn14295(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14297 github.com/syumai/phpwasm2go/p133.Fn14297
func Fn14297(*base.Module, int32) int32

//go:linkname Fn14298 github.com/syumai/phpwasm2go/p123.Fn14298
func Fn14298(*base.Module, int32, int64)

//go:linkname Fn14299 github.com/syumai/phpwasm2go/p74.Fn14299
func Fn14299(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14300 github.com/syumai/phpwasm2go/p70.Fn14300
func Fn14300(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14301 github.com/syumai/phpwasm2go/p121.Fn14301
func Fn14301(*base.Module, int32, int32, int32)

//go:linkname Fn14302 github.com/syumai/phpwasm2go/p54.Fn14302
func Fn14302(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn14303 github.com/syumai/phpwasm2go/p31.Fn14303
func Fn14303(*base.Module, int32, int32)

//go:linkname Fn14304 github.com/syumai/phpwasm2go/p108.Fn14304
func Fn14304(*base.Module, int32, int32)

//go:linkname Fn14305 github.com/syumai/phpwasm2go/p91.Fn14305
func Fn14305(*base.Module, int32, int32) int32

//go:linkname Fn14307 github.com/syumai/phpwasm2go/p72.Fn14307
func Fn14307(*base.Module, int32, int32, int32) int32

//go:linkname Fn14308 github.com/syumai/phpwasm2go/p137.Fn14308
func Fn14308(*base.Module, int32, int32, int32) int32

//go:linkname Fn14309 github.com/syumai/phpwasm2go/p54.Fn14309
func Fn14309(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14310 github.com/syumai/phpwasm2go/p58.Fn14310
func Fn14310(*base.Module, int32, int32, int32) int32

//go:linkname Fn14311 github.com/syumai/phpwasm2go/p63.Fn14311
func Fn14311(*base.Module, int32, int32) int32

//go:linkname Fn14312 github.com/syumai/phpwasm2go/p75.Fn14312
func Fn14312(*base.Module, int32) int32

//go:linkname Fn14313 github.com/syumai/phpwasm2go/p43.Fn14313
func Fn14313(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14314 github.com/syumai/phpwasm2go/p98.Fn14314
func Fn14314(*base.Module, int32) int32

//go:linkname Fn14315 github.com/syumai/phpwasm2go/p62.Fn14315
func Fn14315(*base.Module, int32, int32) int32

//go:linkname Fn14316 github.com/syumai/phpwasm2go/p93.Fn14316
func Fn14316(*base.Module, int32) int32

//go:linkname Fn14317 github.com/syumai/phpwasm2go/p93.Fn14317
func Fn14317(*base.Module, int32, int32) int32

//go:linkname Fn14318 github.com/syumai/phpwasm2go/p119.Fn14318
func Fn14318(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14319 github.com/syumai/phpwasm2go/p112.Fn14319
func Fn14319(*base.Module, int32, int32, int32) int32

//go:linkname Fn14320 github.com/syumai/phpwasm2go/p109.Fn14320
func Fn14320(*base.Module, int32, int32) int32

//go:linkname Fn14322 github.com/syumai/phpwasm2go/p137.Fn14322
func Fn14322(*base.Module, int32, int32) int32

//go:linkname Fn14323 github.com/syumai/phpwasm2go/p120.Fn14323
func Fn14323(*base.Module, int32, int32, int32)

//go:linkname Fn14326 github.com/syumai/phpwasm2go/p52.Fn14326
func Fn14326(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn14327 github.com/syumai/phpwasm2go/p126.Fn14327
func Fn14327(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14328 github.com/syumai/phpwasm2go/p123.Fn14328
func Fn14328(*base.Module, int32) int32

//go:linkname Fn14330 github.com/syumai/phpwasm2go/p149.Fn14330
func Fn14330(*base.Module, int32) int64

//go:linkname Fn14331 github.com/syumai/phpwasm2go/p119.Fn14331
func Fn14331(*base.Module, int32, int32) int32

//go:linkname Fn14332 github.com/syumai/phpwasm2go/p31.Fn14332
func Fn14332(*base.Module, int32, int32)

//go:linkname Fn14349 github.com/syumai/phpwasm2go/p68.Fn14349
func Fn14349(*base.Module, int32, int32, int32) int32

//go:linkname Fn14350 github.com/syumai/phpwasm2go/p127.Fn14350
func Fn14350(*base.Module, int32, int32, int32)

//go:linkname Fn14356 github.com/syumai/phpwasm2go/p144.Fn14356
func Fn14356(*base.Module, int32, int32) int32

//go:linkname Fn14357 github.com/syumai/phpwasm2go/p145.Fn14357
func Fn14357(*base.Module, int32, int32, int32)

//go:linkname Fn14358 github.com/syumai/phpwasm2go/p130.Fn14358
func Fn14358(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14359 github.com/syumai/phpwasm2go/p103.Fn14359
func Fn14359(*base.Module, int32, int32, int32) int32

//go:linkname Fn14361 github.com/syumai/phpwasm2go/p150.Fn14361
func Fn14361(*base.Module, int32) int32

//go:linkname Fn26063 github.com/syumai/phpwasm2go/p104.Fn26063
func Fn26063(*base.Module, int32, int32)

//go:linkname Fn26072 github.com/syumai/phpwasm2go/p98.Fn26072
func Fn26072(*base.Module, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p150.Fn26090
func Fn26090(*base.Module, int32) int32

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int64, int32) int32

//go:linkname Fn26092 github.com/syumai/phpwasm2go/p151.Fn26092
func Fn26092(*base.Module, int32, int32) int32

//go:linkname Fn26094 github.com/syumai/phpwasm2go/p151.Fn26094
func Fn26094(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn26096 github.com/syumai/phpwasm2go/p150.Fn26096
func Fn26096(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26100 github.com/syumai/phpwasm2go/p128.Fn26100
func Fn26100(*base.Module, int32, int32, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p93.Fn26107
func Fn26107(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26108 github.com/syumai/phpwasm2go/p151.Fn26108
func Fn26108(*base.Module)

//go:linkname Fn26158 github.com/syumai/phpwasm2go/p149.Fn26158
func Fn26158(*base.Module) int32

//go:linkname Fn26173 github.com/syumai/phpwasm2go/p149.Fn26173
func Fn26173(*base.Module, int32) int32

//go:linkname Fn26176 github.com/syumai/phpwasm2go/p79.Fn26176
func Fn26176(*base.Module, int32, int32) int32

//go:linkname Fn26219 github.com/syumai/phpwasm2go/p123.Fn26219
func Fn26219(*base.Module, int32, int32) int32

//go:linkname Fn26229 github.com/syumai/phpwasm2go/p144.Fn26229
func Fn26229(*base.Module, int32) int32

//go:linkname Fn26241 github.com/syumai/phpwasm2go/p150.Fn26241
func Fn26241(*base.Module, int32, int32, int32)

//go:linkname Fn26249 github.com/syumai/phpwasm2go/p130.Fn26249
func Fn26249(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26267 github.com/syumai/phpwasm2go/p89.Fn26267
func Fn26267(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p151.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p151.Fn26272
func Fn26272(*base.Module, int32, int32)

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p120.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p149.Fn26275
func Fn26275(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p120.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p135.Fn26282
func Fn26282(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p149.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26285 github.com/syumai/phpwasm2go/p149.Fn26285
func Fn26285(*base.Module, int32, int32, int32)

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p111.Fn26286
func Fn26286(*base.Module, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26289 github.com/syumai/phpwasm2go/p143.Fn26289
func Fn26289(*base.Module, int32, int32, int32) int32

//go:linkname Fn26291 github.com/syumai/phpwasm2go/p142.Fn26291
func Fn26291(*base.Module, int32, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p134.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p33.Fn26300
func Fn26300(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26303 github.com/syumai/phpwasm2go/p80.Fn26303
func Fn26303(*base.Module, int32, int32) int32

//go:linkname Fn26304 github.com/syumai/phpwasm2go/p67.Fn26304
func Fn26304(*base.Module, int32, int32)

//go:linkname Fn26525 github.com/syumai/phpwasm2go/p145.Fn26525
func Fn26525(*base.Module, int32, int32, int32) int32
