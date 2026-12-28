//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8093 github.com/syumai/phpwasm2go/p135.Fn8093
func Fn8093(*base.Module, int32, int32, int32)

//go:linkname Fn8096 github.com/syumai/phpwasm2go/p55.Fn8096
func Fn8096(*base.Module, int32, int32, int32) int32

//go:linkname Fn9096 github.com/syumai/phpwasm2go/p151.Fn9096
func Fn9096(*base.Module, int32, int32) int32

//go:linkname Fn9102 github.com/syumai/phpwasm2go/p114.Fn9102
func Fn9102(*base.Module, int32, int32, int32) int32

//go:linkname Fn9121 github.com/syumai/phpwasm2go/p151.Fn9121
func Fn9121(*base.Module)

//go:linkname Fn9281 github.com/syumai/phpwasm2go/p117.Fn9281
func Fn9281(*base.Module)

//go:linkname Fn9282 github.com/syumai/phpwasm2go/p126.Fn9282
func Fn9282(*base.Module)

//go:linkname Fn9283 github.com/syumai/phpwasm2go/p146.Fn9283
func Fn9283(*base.Module)

//go:linkname Fn9304 github.com/syumai/phpwasm2go/p150.Fn9304
func Fn9304(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9479 github.com/syumai/phpwasm2go/p144.Fn9479
func Fn9479(*base.Module, int32)

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p150.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p143.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9594 github.com/syumai/phpwasm2go/p151.Fn9594
func Fn9594(*base.Module, int32, int32)

//go:linkname Fn9691 github.com/syumai/phpwasm2go/p102.Fn9691
func Fn9691(*base.Module, int32) int32

//go:linkname Fn9692 github.com/syumai/phpwasm2go/p56.Fn9692
func Fn9692(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9693 github.com/syumai/phpwasm2go/p110.Fn9693
func Fn9693(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9713 github.com/syumai/phpwasm2go/p142.Fn9713
func Fn9713(*base.Module, int32, int32)

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9963 github.com/syumai/phpwasm2go/p143.Fn9963
func Fn9963(*base.Module, int32, int32, int32)

//go:linkname Fn10120 github.com/syumai/phpwasm2go/p146.Fn10120
func Fn10120(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10121 github.com/syumai/phpwasm2go/p147.Fn10121
func Fn10121(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p151.Fn10122
func Fn10122(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p82.Fn10123
func Fn10123(*base.Module, int32) int32

//go:linkname Fn10125 github.com/syumai/phpwasm2go/p147.Fn10125
func Fn10125(*base.Module, int32, int32, float64, int32)

//go:linkname Fn11351 github.com/syumai/phpwasm2go/p123.Fn11351
func Fn11351(*base.Module, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11448 github.com/syumai/phpwasm2go/p139.Fn11448
func Fn11448(*base.Module, int32)

//go:linkname Fn11451 github.com/syumai/phpwasm2go/p87.Fn11451
func Fn11451(*base.Module, int32)

//go:linkname Fn11476 github.com/syumai/phpwasm2go/p111.Fn11476
func Fn11476(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11502 github.com/syumai/phpwasm2go/p87.Fn11502
func Fn11502(*base.Module, int32, int32)

//go:linkname Fn11522 github.com/syumai/phpwasm2go/p151.Fn11522
func Fn11522(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11586 github.com/syumai/phpwasm2go/p136.Fn11586
func Fn11586(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11596 github.com/syumai/phpwasm2go/p141.Fn11596
func Fn11596(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11608 github.com/syumai/phpwasm2go/p110.Fn11608
func Fn11608(*base.Module, int32, int32, int32)

//go:linkname Fn11618 github.com/syumai/phpwasm2go/p147.Fn11618
func Fn11618(*base.Module, int32, int32) int32

//go:linkname Fn11725 github.com/syumai/phpwasm2go/p143.Fn11725
func Fn11725(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11729 github.com/syumai/phpwasm2go/p150.Fn11729
func Fn11729(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11730 github.com/syumai/phpwasm2go/p144.Fn11730
func Fn11730(*base.Module, int32, int32)

//go:linkname Fn11732 github.com/syumai/phpwasm2go/p145.Fn11732
func Fn11732(*base.Module, int32)

//go:linkname Fn11733 github.com/syumai/phpwasm2go/p150.Fn11733
func Fn11733(*base.Module, int32, int32)

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p102.Fn11856
func Fn11856(*base.Module, int32, int32) int32

//go:linkname Fn11893 github.com/syumai/phpwasm2go/p144.Fn11893
func Fn11893(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11983 github.com/syumai/phpwasm2go/p143.Fn11983
func Fn11983(*base.Module, int32, int32, int32)

//go:linkname Fn11992 github.com/syumai/phpwasm2go/p150.Fn11992
func Fn11992(*base.Module, int32)

//go:linkname Fn12003 github.com/syumai/phpwasm2go/p103.Fn12003
func Fn12003(*base.Module, int32, int32, int32) int32

//go:linkname Fn12043 github.com/syumai/phpwasm2go/p150.Fn12043
func Fn12043(*base.Module)

//go:linkname Fn12047 github.com/syumai/phpwasm2go/p129.Fn12047
func Fn12047(*base.Module, int32, int32) int32

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p137.Fn12083
func Fn12083(*base.Module, int32, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p100.Fn13921
func Fn13921(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p31.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13930 github.com/syumai/phpwasm2go/p13.Fn13930
func Fn13930(*base.Module) int32

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p146.Fn13932
func Fn13932(*base.Module, int32)

//go:linkname Fn13933 github.com/syumai/phpwasm2go/p118.Fn13933
func Fn13933(*base.Module, int32, int64) int32

//go:linkname Fn13936 github.com/syumai/phpwasm2go/p148.Fn13936
func Fn13936(*base.Module, int32) int64

//go:linkname Fn13937 github.com/syumai/phpwasm2go/p13.Fn13937
func Fn13937(*base.Module, int32) float64

//go:linkname Fn13938 github.com/syumai/phpwasm2go/p13.Fn13938
func Fn13938(*base.Module, int32, int32) int32

//go:linkname Fn13941 github.com/syumai/phpwasm2go/p129.Fn13941
func Fn13941(*base.Module, int32)

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p136.Fn13947
func Fn13947(*base.Module, int32, int32)

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p13.Fn13948
func Fn13948(*base.Module, int32) int32

//go:linkname Fn13951 github.com/syumai/phpwasm2go/p145.Fn13951
func Fn13951(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13952 github.com/syumai/phpwasm2go/p70.Fn13952
func Fn13952(*base.Module, int32, int32)

//go:linkname Fn13976 github.com/syumai/phpwasm2go/p66.Fn13976
func Fn13976(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13977 github.com/syumai/phpwasm2go/p126.Fn13977
func Fn13977(*base.Module, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32) int32

//go:linkname Fn13986 github.com/syumai/phpwasm2go/p130.Fn13986
func Fn13986(*base.Module, int32, int32, int32)

//go:linkname Fn13987 github.com/syumai/phpwasm2go/p150.Fn13987
func Fn13987(*base.Module, int32, int64)

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p80.Fn13988
func Fn13988(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p148.Fn13989
func Fn13989(*base.Module, int32)

//go:linkname Fn14001 github.com/syumai/phpwasm2go/p130.Fn14001
func Fn14001(*base.Module, int32)

//go:linkname Fn14004 github.com/syumai/phpwasm2go/p57.Fn14004
func Fn14004(*base.Module, int32, int32) int32

//go:linkname Fn14005 github.com/syumai/phpwasm2go/p54.Fn14005
func Fn14005(*base.Module, int32, int32, int32) int32

//go:linkname Fn14006 github.com/syumai/phpwasm2go/p111.Fn14006
func Fn14006(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14007 github.com/syumai/phpwasm2go/p132.Fn14007
func Fn14007(*base.Module, int32, int32) int32

//go:linkname Fn14010 github.com/syumai/phpwasm2go/p136.Fn14010
func Fn14010(*base.Module, int32, int32, int32) int32

//go:linkname Fn14011 github.com/syumai/phpwasm2go/p116.Fn14011
func Fn14011(*base.Module, int32)

//go:linkname Fn14012 github.com/syumai/phpwasm2go/p79.Fn14012
func Fn14012(*base.Module, int32) int32

//go:linkname Fn14013 github.com/syumai/phpwasm2go/p87.Fn14013
func Fn14013(*base.Module, int32) int32

//go:linkname Fn14014 github.com/syumai/phpwasm2go/p65.Fn14014
func Fn14014(*base.Module, int32) int32

//go:linkname Fn14019 github.com/syumai/phpwasm2go/p81.Fn14019
func Fn14019(*base.Module, int32)

//go:linkname Fn14020 github.com/syumai/phpwasm2go/p130.Fn14020
func Fn14020(*base.Module, int32)

//go:linkname Fn14022 github.com/syumai/phpwasm2go/p145.Fn14022
func Fn14022(*base.Module, int32) int32

//go:linkname Fn14031 github.com/syumai/phpwasm2go/p138.Fn14031
func Fn14031(*base.Module, int32, int32, int32) int32

//go:linkname Fn14032 github.com/syumai/phpwasm2go/p90.Fn14032
func Fn14032(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14034 github.com/syumai/phpwasm2go/p124.Fn14034
func Fn14034(*base.Module, int32) int32

//go:linkname Fn14036 github.com/syumai/phpwasm2go/p111.Fn14036
func Fn14036(*base.Module, int32, int32, int32) int32

//go:linkname Fn14038 github.com/syumai/phpwasm2go/p108.Fn14038
func Fn14038(*base.Module, int32, int32)

//go:linkname Fn14039 github.com/syumai/phpwasm2go/p132.Fn14039
func Fn14039(*base.Module, int32)

//go:linkname Fn14040 github.com/syumai/phpwasm2go/p96.Fn14040
func Fn14040(*base.Module, int32)

//go:linkname Fn14044 github.com/syumai/phpwasm2go/p39.Fn14044
func Fn14044(*base.Module, int32) int32

//go:linkname Fn14045 github.com/syumai/phpwasm2go/p130.Fn14045
func Fn14045(*base.Module, int32)

//go:linkname Fn14047 github.com/syumai/phpwasm2go/p143.Fn14047
func Fn14047(*base.Module, int32) int32

//go:linkname Fn14048 github.com/syumai/phpwasm2go/p147.Fn14048
func Fn14048(*base.Module, int32) int32

//go:linkname Fn14056 github.com/syumai/phpwasm2go/p135.Fn14056
func Fn14056(*base.Module, int32) int32

//go:linkname Fn14061 github.com/syumai/phpwasm2go/p13.Fn14061
func Fn14061(*base.Module, int32, int32) int32

//go:linkname Fn14072 github.com/syumai/phpwasm2go/p147.Fn14072
func Fn14072(*base.Module, int32, int32) int32

//go:linkname Fn14074 github.com/syumai/phpwasm2go/p52.Fn14074
func Fn14074(*base.Module, int32) int32

//go:linkname Fn14075 github.com/syumai/phpwasm2go/p140.Fn14075
func Fn14075(*base.Module, int32, int32) int32

//go:linkname Fn14076 github.com/syumai/phpwasm2go/p146.Fn14076
func Fn14076(*base.Module, int32)

//go:linkname Fn14077 github.com/syumai/phpwasm2go/p129.Fn14077
func Fn14077(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14102 github.com/syumai/phpwasm2go/p121.Fn14102
func Fn14102(*base.Module, int32, int32)

//go:linkname Fn14104 github.com/syumai/phpwasm2go/p99.Fn14104
func Fn14104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p150.Fn14108
func Fn14108(*base.Module, int32, int32, int32) int32

//go:linkname Fn14117 github.com/syumai/phpwasm2go/p61.Fn14117
func Fn14117(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14118 github.com/syumai/phpwasm2go/p52.Fn14118
func Fn14118(*base.Module, int32, int32, int32) int32

//go:linkname Fn14120 github.com/syumai/phpwasm2go/p50.Fn14120
func Fn14120(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p36.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14123 github.com/syumai/phpwasm2go/p13.Fn14123
func Fn14123(*base.Module, int32, int64) int32

//go:linkname Fn14133 github.com/syumai/phpwasm2go/p64.Fn14133
func Fn14133(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14141 github.com/syumai/phpwasm2go/p125.Fn14141
func Fn14141(*base.Module, int32, int32, int32)

//go:linkname Fn14162 github.com/syumai/phpwasm2go/p64.Fn14162
func Fn14162(*base.Module, int32, int32, int32) int32

//go:linkname Fn14178 github.com/syumai/phpwasm2go/p76.Fn14178
func Fn14178(*base.Module, int32, int32, int32) int32

//go:linkname Fn14179 github.com/syumai/phpwasm2go/p124.Fn14179
func Fn14179(*base.Module, int32, int32)

//go:linkname Fn14185 github.com/syumai/phpwasm2go/p136.Fn14185
func Fn14185(*base.Module, int32, int32)

//go:linkname Fn14224 github.com/syumai/phpwasm2go/p67.Fn14224
func Fn14224(*base.Module, int32) int32

//go:linkname Fn14229 github.com/syumai/phpwasm2go/p102.Fn14229
func Fn14229(*base.Module, int32)

//go:linkname Fn14230 github.com/syumai/phpwasm2go/p142.Fn14230
func Fn14230(*base.Module, int32, int32, int32) int32

//go:linkname Fn14251 github.com/syumai/phpwasm2go/p115.Fn14251
func Fn14251(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14252 github.com/syumai/phpwasm2go/p47.Fn14252
func Fn14252(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14253 github.com/syumai/phpwasm2go/p147.Fn14253
func Fn14253(*base.Module, int32)

//go:linkname Fn14254 github.com/syumai/phpwasm2go/p52.Fn14254
func Fn14254(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14261 github.com/syumai/phpwasm2go/p107.Fn14261
func Fn14261(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14264 github.com/syumai/phpwasm2go/p144.Fn14264
func Fn14264(*base.Module, int32)

//go:linkname Fn14267 github.com/syumai/phpwasm2go/p132.Fn14267
func Fn14267(*base.Module, int32) int32

//go:linkname Fn14268 github.com/syumai/phpwasm2go/p76.Fn14268
func Fn14268(*base.Module, int32, int32)

//go:linkname Fn14269 github.com/syumai/phpwasm2go/p125.Fn14269
func Fn14269(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14270 github.com/syumai/phpwasm2go/p149.Fn14270
func Fn14270(*base.Module, int32) int32

//go:linkname Fn14271 github.com/syumai/phpwasm2go/p98.Fn14271
func Fn14271(*base.Module, int32, int32) int32

//go:linkname Fn14272 github.com/syumai/phpwasm2go/p116.Fn14272
func Fn14272(*base.Module, int32, int32)

//go:linkname Fn14274 github.com/syumai/phpwasm2go/p84.Fn14274
func Fn14274(*base.Module, int32, int32)

//go:linkname Fn14275 github.com/syumai/phpwasm2go/p111.Fn14275
func Fn14275(*base.Module, int32)

//go:linkname Fn14277 github.com/syumai/phpwasm2go/p87.Fn14277
func Fn14277(*base.Module, int32, int32, int32) int32

//go:linkname Fn14278 github.com/syumai/phpwasm2go/p130.Fn14278
func Fn14278(*base.Module, int32, int32, int32) int32

//go:linkname Fn14279 github.com/syumai/phpwasm2go/p116.Fn14279
func Fn14279(*base.Module, int32, int32) int32

//go:linkname Fn14282 github.com/syumai/phpwasm2go/p142.Fn14282
func Fn14282(*base.Module, int32, int32, int32) int32

//go:linkname Fn14284 github.com/syumai/phpwasm2go/p140.Fn14284
func Fn14284(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14285 github.com/syumai/phpwasm2go/p150.Fn14285
func Fn14285(*base.Module, int32)

//go:linkname Fn14286 github.com/syumai/phpwasm2go/p146.Fn14286
func Fn14286(*base.Module, int32, int32, int32)

//go:linkname Fn14287 github.com/syumai/phpwasm2go/p129.Fn14287
func Fn14287(*base.Module, int32) int32

//go:linkname Fn14288 github.com/syumai/phpwasm2go/p121.Fn14288
func Fn14288(*base.Module, int32, int32, int32)

//go:linkname Fn14289 github.com/syumai/phpwasm2go/p98.Fn14289
func Fn14289(*base.Module, int32, int32, int32) int32

//go:linkname Fn14290 github.com/syumai/phpwasm2go/p94.Fn14290
func Fn14290(*base.Module, int32, int32, int32) int32

//go:linkname Fn14291 github.com/syumai/phpwasm2go/p143.Fn14291
func Fn14291(*base.Module, int32) int32

//go:linkname Fn14292 github.com/syumai/phpwasm2go/p145.Fn14292
func Fn14292(*base.Module, int32) int32

//go:linkname Fn14294 github.com/syumai/phpwasm2go/p106.Fn14294
func Fn14294(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14296 github.com/syumai/phpwasm2go/p133.Fn14296
func Fn14296(*base.Module, int32) int32

//go:linkname Fn14297 github.com/syumai/phpwasm2go/p123.Fn14297
func Fn14297(*base.Module, int32, int64)

//go:linkname Fn14298 github.com/syumai/phpwasm2go/p74.Fn14298
func Fn14298(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14299 github.com/syumai/phpwasm2go/p70.Fn14299
func Fn14299(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14300 github.com/syumai/phpwasm2go/p121.Fn14300
func Fn14300(*base.Module, int32, int32, int32)

//go:linkname Fn14301 github.com/syumai/phpwasm2go/p54.Fn14301
func Fn14301(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn14302 github.com/syumai/phpwasm2go/p31.Fn14302
func Fn14302(*base.Module, int32, int32)

//go:linkname Fn14303 github.com/syumai/phpwasm2go/p108.Fn14303
func Fn14303(*base.Module, int32, int32)

//go:linkname Fn14304 github.com/syumai/phpwasm2go/p91.Fn14304
func Fn14304(*base.Module, int32, int32) int32

//go:linkname Fn14306 github.com/syumai/phpwasm2go/p72.Fn14306
func Fn14306(*base.Module, int32, int32, int32) int32

//go:linkname Fn14307 github.com/syumai/phpwasm2go/p137.Fn14307
func Fn14307(*base.Module, int32, int32, int32) int32

//go:linkname Fn14308 github.com/syumai/phpwasm2go/p54.Fn14308
func Fn14308(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14309 github.com/syumai/phpwasm2go/p58.Fn14309
func Fn14309(*base.Module, int32, int32, int32) int32

//go:linkname Fn14310 github.com/syumai/phpwasm2go/p63.Fn14310
func Fn14310(*base.Module, int32, int32) int32

//go:linkname Fn14311 github.com/syumai/phpwasm2go/p75.Fn14311
func Fn14311(*base.Module, int32) int32

//go:linkname Fn14312 github.com/syumai/phpwasm2go/p43.Fn14312
func Fn14312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14313 github.com/syumai/phpwasm2go/p98.Fn14313
func Fn14313(*base.Module, int32) int32

//go:linkname Fn14314 github.com/syumai/phpwasm2go/p62.Fn14314
func Fn14314(*base.Module, int32, int32) int32

//go:linkname Fn14315 github.com/syumai/phpwasm2go/p93.Fn14315
func Fn14315(*base.Module, int32) int32

//go:linkname Fn14316 github.com/syumai/phpwasm2go/p93.Fn14316
func Fn14316(*base.Module, int32, int32) int32

//go:linkname Fn14317 github.com/syumai/phpwasm2go/p119.Fn14317
func Fn14317(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14318 github.com/syumai/phpwasm2go/p112.Fn14318
func Fn14318(*base.Module, int32, int32, int32) int32

//go:linkname Fn14319 github.com/syumai/phpwasm2go/p109.Fn14319
func Fn14319(*base.Module, int32, int32) int32

//go:linkname Fn14321 github.com/syumai/phpwasm2go/p137.Fn14321
func Fn14321(*base.Module, int32, int32) int32

//go:linkname Fn14322 github.com/syumai/phpwasm2go/p120.Fn14322
func Fn14322(*base.Module, int32, int32, int32)

//go:linkname Fn14325 github.com/syumai/phpwasm2go/p52.Fn14325
func Fn14325(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn14326 github.com/syumai/phpwasm2go/p126.Fn14326
func Fn14326(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14327 github.com/syumai/phpwasm2go/p123.Fn14327
func Fn14327(*base.Module, int32) int32

//go:linkname Fn14329 github.com/syumai/phpwasm2go/p149.Fn14329
func Fn14329(*base.Module, int32) int64

//go:linkname Fn14330 github.com/syumai/phpwasm2go/p119.Fn14330
func Fn14330(*base.Module, int32, int32) int32

//go:linkname Fn14331 github.com/syumai/phpwasm2go/p31.Fn14331
func Fn14331(*base.Module, int32, int32)

//go:linkname Fn14348 github.com/syumai/phpwasm2go/p68.Fn14348
func Fn14348(*base.Module, int32, int32, int32) int32

//go:linkname Fn14349 github.com/syumai/phpwasm2go/p127.Fn14349
func Fn14349(*base.Module, int32, int32, int32)

//go:linkname Fn14355 github.com/syumai/phpwasm2go/p144.Fn14355
func Fn14355(*base.Module, int32, int32) int32

//go:linkname Fn14356 github.com/syumai/phpwasm2go/p145.Fn14356
func Fn14356(*base.Module, int32, int32, int32)

//go:linkname Fn14357 github.com/syumai/phpwasm2go/p130.Fn14357
func Fn14357(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14358 github.com/syumai/phpwasm2go/p103.Fn14358
func Fn14358(*base.Module, int32, int32, int32) int32

//go:linkname Fn14360 github.com/syumai/phpwasm2go/p150.Fn14360
func Fn14360(*base.Module, int32) int32

//go:linkname Fn26062 github.com/syumai/phpwasm2go/p104.Fn26062
func Fn26062(*base.Module, int32, int32)

//go:linkname Fn26071 github.com/syumai/phpwasm2go/p98.Fn26071
func Fn26071(*base.Module, int32) int32

//go:linkname Fn26089 github.com/syumai/phpwasm2go/p150.Fn26089
func Fn26089(*base.Module, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int32) int32

//go:linkname Fn26093 github.com/syumai/phpwasm2go/p151.Fn26093
func Fn26093(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn26095 github.com/syumai/phpwasm2go/p150.Fn26095
func Fn26095(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26099 github.com/syumai/phpwasm2go/p128.Fn26099
func Fn26099(*base.Module, int32, int32, int32) int32

//go:linkname Fn26106 github.com/syumai/phpwasm2go/p93.Fn26106
func Fn26106(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p151.Fn26107
func Fn26107(*base.Module)

//go:linkname Fn26157 github.com/syumai/phpwasm2go/p149.Fn26157
func Fn26157(*base.Module) int32

//go:linkname Fn26172 github.com/syumai/phpwasm2go/p149.Fn26172
func Fn26172(*base.Module, int32) int32

//go:linkname Fn26175 github.com/syumai/phpwasm2go/p79.Fn26175
func Fn26175(*base.Module, int32, int32) int32

//go:linkname Fn26218 github.com/syumai/phpwasm2go/p123.Fn26218
func Fn26218(*base.Module, int32, int32) int32

//go:linkname Fn26228 github.com/syumai/phpwasm2go/p144.Fn26228
func Fn26228(*base.Module, int32) int32

//go:linkname Fn26240 github.com/syumai/phpwasm2go/p138.Fn26240
func Fn26240(*base.Module, int32, int32, int32)

//go:linkname Fn26248 github.com/syumai/phpwasm2go/p130.Fn26248
func Fn26248(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26266 github.com/syumai/phpwasm2go/p89.Fn26266
func Fn26266(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p151.Fn26269
func Fn26269(*base.Module, int32, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p151.Fn26271
func Fn26271(*base.Module, int32, int32)

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p120.Fn26272
func Fn26272(*base.Module, int32, int32, int32) int32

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

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p135.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p149.Fn26282
func Fn26282(*base.Module, int32) int32

//go:linkname Fn26284 github.com/syumai/phpwasm2go/p149.Fn26284
func Fn26284(*base.Module, int32, int32, int32)

//go:linkname Fn26285 github.com/syumai/phpwasm2go/p111.Fn26285
func Fn26285(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26288 github.com/syumai/phpwasm2go/p143.Fn26288
func Fn26288(*base.Module, int32, int32, int32) int32

//go:linkname Fn26290 github.com/syumai/phpwasm2go/p150.Fn26290
func Fn26290(*base.Module, int32, int32) int32

//go:linkname Fn26294 github.com/syumai/phpwasm2go/p134.Fn26294
func Fn26294(*base.Module, int32, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26302 github.com/syumai/phpwasm2go/p80.Fn26302
func Fn26302(*base.Module, int32, int32) int32

//go:linkname Fn26303 github.com/syumai/phpwasm2go/p67.Fn26303
func Fn26303(*base.Module, int32, int32)

//go:linkname Fn26524 github.com/syumai/phpwasm2go/p145.Fn26524
func Fn26524(*base.Module, int32, int32, int32) int32
