//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8090 github.com/syumai/phpwasm2go/p135.Fn8090
func Fn8090(*base.Module, int32, int32, int32)

//go:linkname Fn8093 github.com/syumai/phpwasm2go/p55.Fn8093
func Fn8093(*base.Module, int32, int32, int32) int32

//go:linkname Fn9093 github.com/syumai/phpwasm2go/p151.Fn9093
func Fn9093(*base.Module, int32, int32) int32

//go:linkname Fn9099 github.com/syumai/phpwasm2go/p114.Fn9099
func Fn9099(*base.Module, int32, int32, int32) int32

//go:linkname Fn9118 github.com/syumai/phpwasm2go/p151.Fn9118
func Fn9118(*base.Module)

//go:linkname Fn9278 github.com/syumai/phpwasm2go/p117.Fn9278
func Fn9278(*base.Module)

//go:linkname Fn9279 github.com/syumai/phpwasm2go/p126.Fn9279
func Fn9279(*base.Module)

//go:linkname Fn9280 github.com/syumai/phpwasm2go/p146.Fn9280
func Fn9280(*base.Module)

//go:linkname Fn9301 github.com/syumai/phpwasm2go/p150.Fn9301
func Fn9301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9476 github.com/syumai/phpwasm2go/p144.Fn9476
func Fn9476(*base.Module, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9578 github.com/syumai/phpwasm2go/p150.Fn9578
func Fn9578(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p145.Fn9580
func Fn9580(*base.Module, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9591 github.com/syumai/phpwasm2go/p151.Fn9591
func Fn9591(*base.Module, int32, int32)

//go:linkname Fn9688 github.com/syumai/phpwasm2go/p102.Fn9688
func Fn9688(*base.Module, int32) int32

//go:linkname Fn9689 github.com/syumai/phpwasm2go/p56.Fn9689
func Fn9689(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9690 github.com/syumai/phpwasm2go/p110.Fn9690
func Fn9690(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p142.Fn9710
func Fn9710(*base.Module, int32, int32)

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p143.Fn9960
func Fn9960(*base.Module, int32, int32, int32)

//go:linkname Fn10117 github.com/syumai/phpwasm2go/p146.Fn10117
func Fn10117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10118 github.com/syumai/phpwasm2go/p147.Fn10118
func Fn10118(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10119 github.com/syumai/phpwasm2go/p151.Fn10119
func Fn10119(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10120 github.com/syumai/phpwasm2go/p82.Fn10120
func Fn10120(*base.Module, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p147.Fn10122
func Fn10122(*base.Module, int32, int32, float64, int32)

//go:linkname Fn11348 github.com/syumai/phpwasm2go/p123.Fn11348
func Fn11348(*base.Module, int32, int32) int32

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11445 github.com/syumai/phpwasm2go/p139.Fn11445
func Fn11445(*base.Module, int32)

//go:linkname Fn11448 github.com/syumai/phpwasm2go/p87.Fn11448
func Fn11448(*base.Module, int32)

//go:linkname Fn11473 github.com/syumai/phpwasm2go/p111.Fn11473
func Fn11473(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p87.Fn11499
func Fn11499(*base.Module, int32, int32)

//go:linkname Fn11519 github.com/syumai/phpwasm2go/p151.Fn11519
func Fn11519(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11583 github.com/syumai/phpwasm2go/p136.Fn11583
func Fn11583(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11593 github.com/syumai/phpwasm2go/p141.Fn11593
func Fn11593(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11605 github.com/syumai/phpwasm2go/p110.Fn11605
func Fn11605(*base.Module, int32, int32, int32)

//go:linkname Fn11615 github.com/syumai/phpwasm2go/p147.Fn11615
func Fn11615(*base.Module, int32, int32) int32

//go:linkname Fn11722 github.com/syumai/phpwasm2go/p143.Fn11722
func Fn11722(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11726 github.com/syumai/phpwasm2go/p150.Fn11726
func Fn11726(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11727 github.com/syumai/phpwasm2go/p144.Fn11727
func Fn11727(*base.Module, int32, int32)

//go:linkname Fn11729 github.com/syumai/phpwasm2go/p145.Fn11729
func Fn11729(*base.Module, int32)

//go:linkname Fn11730 github.com/syumai/phpwasm2go/p150.Fn11730
func Fn11730(*base.Module, int32, int32)

//go:linkname Fn11853 github.com/syumai/phpwasm2go/p102.Fn11853
func Fn11853(*base.Module, int32, int32) int32

//go:linkname Fn11890 github.com/syumai/phpwasm2go/p144.Fn11890
func Fn11890(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11980 github.com/syumai/phpwasm2go/p143.Fn11980
func Fn11980(*base.Module, int32, int32, int32)

//go:linkname Fn11989 github.com/syumai/phpwasm2go/p150.Fn11989
func Fn11989(*base.Module, int32)

//go:linkname Fn12000 github.com/syumai/phpwasm2go/p103.Fn12000
func Fn12000(*base.Module, int32, int32, int32) int32

//go:linkname Fn12040 github.com/syumai/phpwasm2go/p150.Fn12040
func Fn12040(*base.Module)

//go:linkname Fn12044 github.com/syumai/phpwasm2go/p129.Fn12044
func Fn12044(*base.Module, int32, int32) int32

//go:linkname Fn12080 github.com/syumai/phpwasm2go/p137.Fn12080
func Fn12080(*base.Module, int32, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p13.Fn13917
func Fn13917(*base.Module, int32, int32, int32)

//go:linkname Fn13918 github.com/syumai/phpwasm2go/p100.Fn13918
func Fn13918(*base.Module, int32, int32)

//go:linkname Fn13919 github.com/syumai/phpwasm2go/p31.Fn13919
func Fn13919(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p13.Fn13927
func Fn13927(*base.Module) int32

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13929 github.com/syumai/phpwasm2go/p146.Fn13929
func Fn13929(*base.Module, int32)

//go:linkname Fn13930 github.com/syumai/phpwasm2go/p118.Fn13930
func Fn13930(*base.Module, int32, int64) int32

//go:linkname Fn13933 github.com/syumai/phpwasm2go/p148.Fn13933
func Fn13933(*base.Module, int32) int64

//go:linkname Fn13934 github.com/syumai/phpwasm2go/p13.Fn13934
func Fn13934(*base.Module, int32) float64

//go:linkname Fn13935 github.com/syumai/phpwasm2go/p13.Fn13935
func Fn13935(*base.Module, int32, int32) int32

//go:linkname Fn13938 github.com/syumai/phpwasm2go/p129.Fn13938
func Fn13938(*base.Module, int32)

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13943 github.com/syumai/phpwasm2go/p13.Fn13943
func Fn13943(*base.Module, int32, int32, int64) int32

//go:linkname Fn13944 github.com/syumai/phpwasm2go/p136.Fn13944
func Fn13944(*base.Module, int32, int32)

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p145.Fn13948
func Fn13948(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13949 github.com/syumai/phpwasm2go/p70.Fn13949
func Fn13949(*base.Module, int32, int32)

//go:linkname Fn13973 github.com/syumai/phpwasm2go/p66.Fn13973
func Fn13973(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13974 github.com/syumai/phpwasm2go/p126.Fn13974
func Fn13974(*base.Module, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13982 github.com/syumai/phpwasm2go/p13.Fn13982
func Fn13982(*base.Module, int32, int32, int32) int32

//go:linkname Fn13983 github.com/syumai/phpwasm2go/p130.Fn13983
func Fn13983(*base.Module, int32, int32, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p150.Fn13984
func Fn13984(*base.Module, int32, int64)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p80.Fn13985
func Fn13985(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn13986 github.com/syumai/phpwasm2go/p148.Fn13986
func Fn13986(*base.Module, int32)

//go:linkname Fn13998 github.com/syumai/phpwasm2go/p130.Fn13998
func Fn13998(*base.Module, int32)

//go:linkname Fn14001 github.com/syumai/phpwasm2go/p57.Fn14001
func Fn14001(*base.Module, int32, int32) int32

//go:linkname Fn14002 github.com/syumai/phpwasm2go/p54.Fn14002
func Fn14002(*base.Module, int32, int32, int32) int32

//go:linkname Fn14003 github.com/syumai/phpwasm2go/p111.Fn14003
func Fn14003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14004 github.com/syumai/phpwasm2go/p132.Fn14004
func Fn14004(*base.Module, int32, int32) int32

//go:linkname Fn14007 github.com/syumai/phpwasm2go/p136.Fn14007
func Fn14007(*base.Module, int32, int32, int32) int32

//go:linkname Fn14008 github.com/syumai/phpwasm2go/p116.Fn14008
func Fn14008(*base.Module, int32)

//go:linkname Fn14009 github.com/syumai/phpwasm2go/p79.Fn14009
func Fn14009(*base.Module, int32) int32

//go:linkname Fn14010 github.com/syumai/phpwasm2go/p87.Fn14010
func Fn14010(*base.Module, int32) int32

//go:linkname Fn14011 github.com/syumai/phpwasm2go/p65.Fn14011
func Fn14011(*base.Module, int32) int32

//go:linkname Fn14016 github.com/syumai/phpwasm2go/p81.Fn14016
func Fn14016(*base.Module, int32)

//go:linkname Fn14017 github.com/syumai/phpwasm2go/p130.Fn14017
func Fn14017(*base.Module, int32)

//go:linkname Fn14019 github.com/syumai/phpwasm2go/p145.Fn14019
func Fn14019(*base.Module, int32) int32

//go:linkname Fn14028 github.com/syumai/phpwasm2go/p138.Fn14028
func Fn14028(*base.Module, int32, int32, int32) int32

//go:linkname Fn14029 github.com/syumai/phpwasm2go/p90.Fn14029
func Fn14029(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14031 github.com/syumai/phpwasm2go/p124.Fn14031
func Fn14031(*base.Module, int32) int32

//go:linkname Fn14033 github.com/syumai/phpwasm2go/p111.Fn14033
func Fn14033(*base.Module, int32, int32, int32) int32

//go:linkname Fn14035 github.com/syumai/phpwasm2go/p108.Fn14035
func Fn14035(*base.Module, int32, int32)

//go:linkname Fn14036 github.com/syumai/phpwasm2go/p132.Fn14036
func Fn14036(*base.Module, int32)

//go:linkname Fn14037 github.com/syumai/phpwasm2go/p96.Fn14037
func Fn14037(*base.Module, int32)

//go:linkname Fn14041 github.com/syumai/phpwasm2go/p39.Fn14041
func Fn14041(*base.Module, int32) int32

//go:linkname Fn14042 github.com/syumai/phpwasm2go/p130.Fn14042
func Fn14042(*base.Module, int32)

//go:linkname Fn14044 github.com/syumai/phpwasm2go/p143.Fn14044
func Fn14044(*base.Module, int32) int32

//go:linkname Fn14045 github.com/syumai/phpwasm2go/p147.Fn14045
func Fn14045(*base.Module, int32) int32

//go:linkname Fn14053 github.com/syumai/phpwasm2go/p135.Fn14053
func Fn14053(*base.Module, int32) int32

//go:linkname Fn14058 github.com/syumai/phpwasm2go/p13.Fn14058
func Fn14058(*base.Module, int32, int32) int32

//go:linkname Fn14069 github.com/syumai/phpwasm2go/p147.Fn14069
func Fn14069(*base.Module, int32, int32) int32

//go:linkname Fn14071 github.com/syumai/phpwasm2go/p52.Fn14071
func Fn14071(*base.Module, int32) int32

//go:linkname Fn14072 github.com/syumai/phpwasm2go/p140.Fn14072
func Fn14072(*base.Module, int32, int32) int32

//go:linkname Fn14073 github.com/syumai/phpwasm2go/p146.Fn14073
func Fn14073(*base.Module, int32)

//go:linkname Fn14074 github.com/syumai/phpwasm2go/p129.Fn14074
func Fn14074(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14099 github.com/syumai/phpwasm2go/p121.Fn14099
func Fn14099(*base.Module, int32, int32)

//go:linkname Fn14101 github.com/syumai/phpwasm2go/p99.Fn14101
func Fn14101(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p150.Fn14105
func Fn14105(*base.Module, int32, int32, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p61.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p52.Fn14115
func Fn14115(*base.Module, int32, int32, int32) int32

//go:linkname Fn14117 github.com/syumai/phpwasm2go/p50.Fn14117
func Fn14117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14118 github.com/syumai/phpwasm2go/p36.Fn14118
func Fn14118(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14120 github.com/syumai/phpwasm2go/p13.Fn14120
func Fn14120(*base.Module, int32, int64) int32

//go:linkname Fn14130 github.com/syumai/phpwasm2go/p64.Fn14130
func Fn14130(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14138 github.com/syumai/phpwasm2go/p125.Fn14138
func Fn14138(*base.Module, int32, int32, int32)

//go:linkname Fn14159 github.com/syumai/phpwasm2go/p64.Fn14159
func Fn14159(*base.Module, int32, int32, int32) int32

//go:linkname Fn14175 github.com/syumai/phpwasm2go/p76.Fn14175
func Fn14175(*base.Module, int32, int32, int32) int32

//go:linkname Fn14176 github.com/syumai/phpwasm2go/p124.Fn14176
func Fn14176(*base.Module, int32, int32)

//go:linkname Fn14182 github.com/syumai/phpwasm2go/p136.Fn14182
func Fn14182(*base.Module, int32, int32)

//go:linkname Fn14221 github.com/syumai/phpwasm2go/p67.Fn14221
func Fn14221(*base.Module, int32) int32

//go:linkname Fn14226 github.com/syumai/phpwasm2go/p102.Fn14226
func Fn14226(*base.Module, int32)

//go:linkname Fn14227 github.com/syumai/phpwasm2go/p142.Fn14227
func Fn14227(*base.Module, int32, int32, int32) int32

//go:linkname Fn14248 github.com/syumai/phpwasm2go/p115.Fn14248
func Fn14248(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14249 github.com/syumai/phpwasm2go/p47.Fn14249
func Fn14249(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14250 github.com/syumai/phpwasm2go/p147.Fn14250
func Fn14250(*base.Module, int32)

//go:linkname Fn14251 github.com/syumai/phpwasm2go/p52.Fn14251
func Fn14251(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14258 github.com/syumai/phpwasm2go/p107.Fn14258
func Fn14258(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14261 github.com/syumai/phpwasm2go/p144.Fn14261
func Fn14261(*base.Module, int32)

//go:linkname Fn14264 github.com/syumai/phpwasm2go/p132.Fn14264
func Fn14264(*base.Module, int32) int32

//go:linkname Fn14265 github.com/syumai/phpwasm2go/p76.Fn14265
func Fn14265(*base.Module, int32, int32)

//go:linkname Fn14266 github.com/syumai/phpwasm2go/p125.Fn14266
func Fn14266(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14267 github.com/syumai/phpwasm2go/p149.Fn14267
func Fn14267(*base.Module, int32) int32

//go:linkname Fn14268 github.com/syumai/phpwasm2go/p98.Fn14268
func Fn14268(*base.Module, int32, int32) int32

//go:linkname Fn14269 github.com/syumai/phpwasm2go/p116.Fn14269
func Fn14269(*base.Module, int32, int32)

//go:linkname Fn14271 github.com/syumai/phpwasm2go/p84.Fn14271
func Fn14271(*base.Module, int32, int32)

//go:linkname Fn14272 github.com/syumai/phpwasm2go/p111.Fn14272
func Fn14272(*base.Module, int32)

//go:linkname Fn14274 github.com/syumai/phpwasm2go/p87.Fn14274
func Fn14274(*base.Module, int32, int32, int32) int32

//go:linkname Fn14275 github.com/syumai/phpwasm2go/p130.Fn14275
func Fn14275(*base.Module, int32, int32, int32) int32

//go:linkname Fn14276 github.com/syumai/phpwasm2go/p116.Fn14276
func Fn14276(*base.Module, int32, int32) int32

//go:linkname Fn14279 github.com/syumai/phpwasm2go/p142.Fn14279
func Fn14279(*base.Module, int32, int32, int32) int32

//go:linkname Fn14281 github.com/syumai/phpwasm2go/p140.Fn14281
func Fn14281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14282 github.com/syumai/phpwasm2go/p150.Fn14282
func Fn14282(*base.Module, int32)

//go:linkname Fn14283 github.com/syumai/phpwasm2go/p146.Fn14283
func Fn14283(*base.Module, int32, int32, int32)

//go:linkname Fn14284 github.com/syumai/phpwasm2go/p129.Fn14284
func Fn14284(*base.Module, int32) int32

//go:linkname Fn14285 github.com/syumai/phpwasm2go/p121.Fn14285
func Fn14285(*base.Module, int32, int32, int32)

//go:linkname Fn14286 github.com/syumai/phpwasm2go/p98.Fn14286
func Fn14286(*base.Module, int32, int32, int32) int32

//go:linkname Fn14287 github.com/syumai/phpwasm2go/p94.Fn14287
func Fn14287(*base.Module, int32, int32, int32) int32

//go:linkname Fn14288 github.com/syumai/phpwasm2go/p143.Fn14288
func Fn14288(*base.Module, int32) int32

//go:linkname Fn14289 github.com/syumai/phpwasm2go/p145.Fn14289
func Fn14289(*base.Module, int32) int32

//go:linkname Fn14291 github.com/syumai/phpwasm2go/p106.Fn14291
func Fn14291(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14293 github.com/syumai/phpwasm2go/p133.Fn14293
func Fn14293(*base.Module, int32) int32

//go:linkname Fn14294 github.com/syumai/phpwasm2go/p123.Fn14294
func Fn14294(*base.Module, int32, int64)

//go:linkname Fn14295 github.com/syumai/phpwasm2go/p74.Fn14295
func Fn14295(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14296 github.com/syumai/phpwasm2go/p70.Fn14296
func Fn14296(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14297 github.com/syumai/phpwasm2go/p121.Fn14297
func Fn14297(*base.Module, int32, int32, int32)

//go:linkname Fn14298 github.com/syumai/phpwasm2go/p54.Fn14298
func Fn14298(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn14299 github.com/syumai/phpwasm2go/p31.Fn14299
func Fn14299(*base.Module, int32, int32)

//go:linkname Fn14300 github.com/syumai/phpwasm2go/p108.Fn14300
func Fn14300(*base.Module, int32, int32)

//go:linkname Fn14301 github.com/syumai/phpwasm2go/p91.Fn14301
func Fn14301(*base.Module, int32, int32) int32

//go:linkname Fn14303 github.com/syumai/phpwasm2go/p72.Fn14303
func Fn14303(*base.Module, int32, int32, int32) int32

//go:linkname Fn14304 github.com/syumai/phpwasm2go/p137.Fn14304
func Fn14304(*base.Module, int32, int32, int32) int32

//go:linkname Fn14305 github.com/syumai/phpwasm2go/p54.Fn14305
func Fn14305(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14306 github.com/syumai/phpwasm2go/p58.Fn14306
func Fn14306(*base.Module, int32, int32, int32) int32

//go:linkname Fn14307 github.com/syumai/phpwasm2go/p63.Fn14307
func Fn14307(*base.Module, int32, int32) int32

//go:linkname Fn14308 github.com/syumai/phpwasm2go/p75.Fn14308
func Fn14308(*base.Module, int32) int32

//go:linkname Fn14309 github.com/syumai/phpwasm2go/p43.Fn14309
func Fn14309(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14310 github.com/syumai/phpwasm2go/p98.Fn14310
func Fn14310(*base.Module, int32) int32

//go:linkname Fn14311 github.com/syumai/phpwasm2go/p62.Fn14311
func Fn14311(*base.Module, int32, int32) int32

//go:linkname Fn14312 github.com/syumai/phpwasm2go/p93.Fn14312
func Fn14312(*base.Module, int32) int32

//go:linkname Fn14313 github.com/syumai/phpwasm2go/p93.Fn14313
func Fn14313(*base.Module, int32, int32) int32

//go:linkname Fn14314 github.com/syumai/phpwasm2go/p119.Fn14314
func Fn14314(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14315 github.com/syumai/phpwasm2go/p112.Fn14315
func Fn14315(*base.Module, int32, int32, int32) int32

//go:linkname Fn14316 github.com/syumai/phpwasm2go/p109.Fn14316
func Fn14316(*base.Module, int32, int32) int32

//go:linkname Fn14318 github.com/syumai/phpwasm2go/p137.Fn14318
func Fn14318(*base.Module, int32, int32) int32

//go:linkname Fn14319 github.com/syumai/phpwasm2go/p120.Fn14319
func Fn14319(*base.Module, int32, int32, int32)

//go:linkname Fn14322 github.com/syumai/phpwasm2go/p52.Fn14322
func Fn14322(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn14323 github.com/syumai/phpwasm2go/p126.Fn14323
func Fn14323(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14324 github.com/syumai/phpwasm2go/p123.Fn14324
func Fn14324(*base.Module, int32) int32

//go:linkname Fn14326 github.com/syumai/phpwasm2go/p149.Fn14326
func Fn14326(*base.Module, int32) int64

//go:linkname Fn14327 github.com/syumai/phpwasm2go/p119.Fn14327
func Fn14327(*base.Module, int32, int32) int32

//go:linkname Fn14328 github.com/syumai/phpwasm2go/p31.Fn14328
func Fn14328(*base.Module, int32, int32)

//go:linkname Fn14345 github.com/syumai/phpwasm2go/p68.Fn14345
func Fn14345(*base.Module, int32, int32, int32) int32

//go:linkname Fn14346 github.com/syumai/phpwasm2go/p127.Fn14346
func Fn14346(*base.Module, int32, int32, int32)

//go:linkname Fn14352 github.com/syumai/phpwasm2go/p144.Fn14352
func Fn14352(*base.Module, int32, int32) int32

//go:linkname Fn14353 github.com/syumai/phpwasm2go/p145.Fn14353
func Fn14353(*base.Module, int32, int32, int32)

//go:linkname Fn14354 github.com/syumai/phpwasm2go/p130.Fn14354
func Fn14354(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14355 github.com/syumai/phpwasm2go/p103.Fn14355
func Fn14355(*base.Module, int32, int32, int32) int32

//go:linkname Fn14357 github.com/syumai/phpwasm2go/p150.Fn14357
func Fn14357(*base.Module, int32) int32

//go:linkname Fn26059 github.com/syumai/phpwasm2go/p104.Fn26059
func Fn26059(*base.Module, int32, int32)

//go:linkname Fn26068 github.com/syumai/phpwasm2go/p98.Fn26068
func Fn26068(*base.Module, int32) int32

//go:linkname Fn26086 github.com/syumai/phpwasm2go/p150.Fn26086
func Fn26086(*base.Module, int32) int32

//go:linkname Fn26087 github.com/syumai/phpwasm2go/p151.Fn26087
func Fn26087(*base.Module, int32, int64, int32) int32

//go:linkname Fn26088 github.com/syumai/phpwasm2go/p151.Fn26088
func Fn26088(*base.Module, int32, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p151.Fn26090
func Fn26090(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn26092 github.com/syumai/phpwasm2go/p150.Fn26092
func Fn26092(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26096 github.com/syumai/phpwasm2go/p128.Fn26096
func Fn26096(*base.Module, int32, int32, int32) int32

//go:linkname Fn26103 github.com/syumai/phpwasm2go/p93.Fn26103
func Fn26103(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26104 github.com/syumai/phpwasm2go/p151.Fn26104
func Fn26104(*base.Module)

//go:linkname Fn26154 github.com/syumai/phpwasm2go/p149.Fn26154
func Fn26154(*base.Module) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p149.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26172 github.com/syumai/phpwasm2go/p79.Fn26172
func Fn26172(*base.Module, int32, int32) int32

//go:linkname Fn26215 github.com/syumai/phpwasm2go/p123.Fn26215
func Fn26215(*base.Module, int32, int32) int32

//go:linkname Fn26225 github.com/syumai/phpwasm2go/p144.Fn26225
func Fn26225(*base.Module, int32) int32

//go:linkname Fn26237 github.com/syumai/phpwasm2go/p150.Fn26237
func Fn26237(*base.Module, int32, int32, int32)

//go:linkname Fn26245 github.com/syumai/phpwasm2go/p130.Fn26245
func Fn26245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26263 github.com/syumai/phpwasm2go/p89.Fn26263
func Fn26263(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26266 github.com/syumai/phpwasm2go/p151.Fn26266
func Fn26266(*base.Module, int32, int32, int32) int32

//go:linkname Fn26268 github.com/syumai/phpwasm2go/p151.Fn26268
func Fn26268(*base.Module, int32, int32)

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p120.Fn26269
func Fn26269(*base.Module, int32, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p139.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p150.Fn26274
func Fn26274(*base.Module, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p120.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p146.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26277 github.com/syumai/phpwasm2go/p120.Fn26277
func Fn26277(*base.Module, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p135.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p149.Fn26279
func Fn26279(*base.Module, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p149.Fn26281
func Fn26281(*base.Module, int32, int32, int32)

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p111.Fn26282
func Fn26282(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26285 github.com/syumai/phpwasm2go/p143.Fn26285
func Fn26285(*base.Module, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p141.Fn26287
func Fn26287(*base.Module, int32, int32) int32

//go:linkname Fn26290 github.com/syumai/phpwasm2go/p134.Fn26290
func Fn26290(*base.Module, int32, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p33.Fn26295
func Fn26295(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26298 github.com/syumai/phpwasm2go/p80.Fn26298
func Fn26298(*base.Module, int32, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p67.Fn26299
func Fn26299(*base.Module, int32, int32)

//go:linkname Fn26521 github.com/syumai/phpwasm2go/p145.Fn26521
func Fn26521(*base.Module, int32, int32, int32) int32
