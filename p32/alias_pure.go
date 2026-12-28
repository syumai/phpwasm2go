//go:build !arm64 && !amd64

package p32

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3405 github.com/syumai/phpwasm2go/p151.Fn3405
func Fn3405(*base.Module, int32)

//go:linkname Fn3420 github.com/syumai/phpwasm2go/p87.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3422 github.com/syumai/phpwasm2go/p87.Fn3422
func Fn3422(*base.Module, int32, int32, int32) int32

//go:linkname Fn3423 github.com/syumai/phpwasm2go/p149.Fn3423
func Fn3423(*base.Module, int32, int32, int32)

//go:linkname Fn3430 github.com/syumai/phpwasm2go/p141.Fn3430
func Fn3430(*base.Module, int32, int32) int32

//go:linkname Fn3447 github.com/syumai/phpwasm2go/p146.Fn3447
func Fn3447(*base.Module, int32, int32) int32

//go:linkname Fn3471 github.com/syumai/phpwasm2go/p60.Fn3471
func Fn3471(*base.Module, int32)

//go:linkname Fn3496 github.com/syumai/phpwasm2go/p96.Fn3496
func Fn3496(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3498 github.com/syumai/phpwasm2go/p45.Fn3498
func Fn3498(*base.Module, int32, int32) int32

//go:linkname Fn3499 github.com/syumai/phpwasm2go/p124.Fn3499
func Fn3499(*base.Module, int32, int32, int32) int32

//go:linkname Fn3500 github.com/syumai/phpwasm2go/p151.Fn3500
func Fn3500(*base.Module, int32, int32) int32

//go:linkname Fn3501 github.com/syumai/phpwasm2go/p57.Fn3501
func Fn3501(*base.Module, int32, int32) int32

//go:linkname Fn3502 github.com/syumai/phpwasm2go/p93.Fn3502
func Fn3502(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3503 github.com/syumai/phpwasm2go/p96.Fn3503
func Fn3503(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3504 github.com/syumai/phpwasm2go/p146.Fn3504
func Fn3504(*base.Module, int32, int32)

//go:linkname Fn3506 github.com/syumai/phpwasm2go/p123.Fn3506
func Fn3506(*base.Module, int32, int32, int32, int64, int64) int32

//go:linkname Fn3507 github.com/syumai/phpwasm2go/p144.Fn3507
func Fn3507(*base.Module, int32, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9228 github.com/syumai/phpwasm2go/p139.Fn9228
func Fn9228(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9261 github.com/syumai/phpwasm2go/p132.Fn9261
func Fn9261(*base.Module, int32) int32

//go:linkname Fn9262 github.com/syumai/phpwasm2go/p150.Fn9262
func Fn9262(*base.Module, int32) int32

//go:linkname Fn9264 github.com/syumai/phpwasm2go/p132.Fn9264
func Fn9264(*base.Module, int32, int32, int32) int32

//go:linkname Fn9265 github.com/syumai/phpwasm2go/p151.Fn9265
func Fn9265(*base.Module, int32, int32) int32

//go:linkname Fn9266 github.com/syumai/phpwasm2go/p150.Fn9266
func Fn9266(*base.Module, int32) int32

//go:linkname Fn9267 github.com/syumai/phpwasm2go/p150.Fn9267
func Fn9267(*base.Module, int32, int32, int32) int32

//go:linkname Fn9268 github.com/syumai/phpwasm2go/p150.Fn9268
func Fn9268(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9304 github.com/syumai/phpwasm2go/p150.Fn9304
func Fn9304(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9590 github.com/syumai/phpwasm2go/p148.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p96.Fn11497
func Fn11497(*base.Module, int32)

//go:linkname Fn11614 github.com/syumai/phpwasm2go/p148.Fn11614
func Fn11614(*base.Module, int32, int32) int32

//go:linkname Fn11730 github.com/syumai/phpwasm2go/p144.Fn11730
func Fn11730(*base.Module, int32, int32)

//go:linkname Fn11732 github.com/syumai/phpwasm2go/p145.Fn11732
func Fn11732(*base.Module, int32)

//go:linkname Fn11735 github.com/syumai/phpwasm2go/p150.Fn11735
func Fn11735(*base.Module, int32, int32) int32

//go:linkname Fn11737 github.com/syumai/phpwasm2go/p149.Fn11737
func Fn11737(*base.Module, int32, int32) int32

//go:linkname Fn11743 github.com/syumai/phpwasm2go/p34.Fn11743
func Fn11743(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11744 github.com/syumai/phpwasm2go/p150.Fn11744
func Fn11744(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11745 github.com/syumai/phpwasm2go/p151.Fn11745
func Fn11745(*base.Module) int32

//go:linkname Fn11969 github.com/syumai/phpwasm2go/p138.Fn11969
func Fn11969(*base.Module, int32, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12199 github.com/syumai/phpwasm2go/p107.Fn12199
func Fn12199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12214 github.com/syumai/phpwasm2go/p109.Fn12214
func Fn12214(*base.Module, int32) int32

//go:linkname Fn12216 github.com/syumai/phpwasm2go/p132.Fn12216
func Fn12216(*base.Module, int32, int32)

//go:linkname Fn12223 github.com/syumai/phpwasm2go/p150.Fn12223
func Fn12223(*base.Module, int32, int32, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p119.Fn12226
func Fn12226(*base.Module, int32, int32) int32

//go:linkname Fn12233 github.com/syumai/phpwasm2go/p151.Fn12233
func Fn12233(*base.Module, int32) int32

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p151.Fn12417
func Fn12417(*base.Module, int32, int32) int32

//go:linkname Fn12445 github.com/syumai/phpwasm2go/p116.Fn12445
func Fn12445(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p147.Fn12622
func Fn12622(*base.Module, int32, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p134.Fn12633
func Fn12633(*base.Module, int32, int32) int32

//go:linkname Fn12779 github.com/syumai/phpwasm2go/p127.Fn12779
func Fn12779(*base.Module, int32, int32, int32) int32

//go:linkname Fn12781 github.com/syumai/phpwasm2go/p151.Fn12781
func Fn12781(*base.Module, int32, int32, int32) int32

//go:linkname Fn12796 github.com/syumai/phpwasm2go/p121.Fn12796
func Fn12796(*base.Module, int32) int32

//go:linkname Fn12801 github.com/syumai/phpwasm2go/p145.Fn12801
func Fn12801(*base.Module) int32

//go:linkname Fn12805 github.com/syumai/phpwasm2go/p151.Fn12805
func Fn12805(*base.Module, int32)

//go:linkname Fn12820 github.com/syumai/phpwasm2go/p149.Fn12820
func Fn12820(*base.Module, int32) int32

//go:linkname Fn12929 github.com/syumai/phpwasm2go/p97.Fn12929
func Fn12929(*base.Module, int32, int32)

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p144.Fn12932
func Fn12932(*base.Module, int32, int32, int32)

//go:linkname Fn12933 github.com/syumai/phpwasm2go/p57.Fn12933
func Fn12933(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12934 github.com/syumai/phpwasm2go/p136.Fn12934
func Fn12934(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p100.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12939 github.com/syumai/phpwasm2go/p144.Fn12939
func Fn12939(*base.Module, int32, int32) int32

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p86.Fn12944
func Fn12944(*base.Module, int32, int32, int32)

//go:linkname Fn12952 github.com/syumai/phpwasm2go/p148.Fn12952
func Fn12952(*base.Module) int32

//go:linkname Fn12960 github.com/syumai/phpwasm2go/p136.Fn12960
func Fn12960(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12974 github.com/syumai/phpwasm2go/p126.Fn12974
func Fn12974(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12976 github.com/syumai/phpwasm2go/p138.Fn12976
func Fn12976(*base.Module, int32, int32) int32

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p86.Fn12977
func Fn12977(*base.Module, int32, int32) int32

//go:linkname Fn12978 github.com/syumai/phpwasm2go/p128.Fn12978
func Fn12978(*base.Module, int32, int32)

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p140.Fn12979
func Fn12979(*base.Module, int32, int32, int32) int32

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p130.Fn12980
func Fn12980(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12983 github.com/syumai/phpwasm2go/p143.Fn12983
func Fn12983(*base.Module, int32, int32, int32) int32

//go:linkname Fn12984 github.com/syumai/phpwasm2go/p139.Fn12984
func Fn12984(*base.Module, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p137.Fn12985
func Fn12985(*base.Module, int32, int32) int32

//go:linkname Fn12986 github.com/syumai/phpwasm2go/p125.Fn12986
func Fn12986(*base.Module, int32, int32) int32

//go:linkname Fn12987 github.com/syumai/phpwasm2go/p49.Fn12987
func Fn12987(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12988 github.com/syumai/phpwasm2go/p126.Fn12988
func Fn12988(*base.Module, int32, int32) int32

//go:linkname Fn12989 github.com/syumai/phpwasm2go/p134.Fn12989
func Fn12989(*base.Module, int32, int32, int32) int32

//go:linkname Fn12990 github.com/syumai/phpwasm2go/p18.Fn12990
func Fn12990(*base.Module, int32, int32) int32

//go:linkname Fn12991 github.com/syumai/phpwasm2go/p18.Fn12991
func Fn12991(*base.Module, int32, int32) int32

//go:linkname Fn12992 github.com/syumai/phpwasm2go/p57.Fn12992
func Fn12992(*base.Module, int32, int32)

//go:linkname Fn12994 github.com/syumai/phpwasm2go/p148.Fn12994
func Fn12994(*base.Module, int32)

//go:linkname Fn13060 github.com/syumai/phpwasm2go/p144.Fn13060
func Fn13060(*base.Module, int32, int32, int32) int32

//go:linkname Fn13064 github.com/syumai/phpwasm2go/p125.Fn13064
func Fn13064(*base.Module, int32, int32) int32

//go:linkname Fn13065 github.com/syumai/phpwasm2go/p18.Fn13065
func Fn13065(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13066 github.com/syumai/phpwasm2go/p141.Fn13066
func Fn13066(*base.Module, int32) int32

//go:linkname Fn13069 github.com/syumai/phpwasm2go/p39.Fn13069
func Fn13069(*base.Module, int32, int32) int32

//go:linkname Fn13081 github.com/syumai/phpwasm2go/p95.Fn13081
func Fn13081(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13084 github.com/syumai/phpwasm2go/p148.Fn13084
func Fn13084(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13085 github.com/syumai/phpwasm2go/p45.Fn13085
func Fn13085(*base.Module, int32, int32) int32

//go:linkname Fn13086 github.com/syumai/phpwasm2go/p114.Fn13086
func Fn13086(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13087 github.com/syumai/phpwasm2go/p132.Fn13087
func Fn13087(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13095 github.com/syumai/phpwasm2go/p100.Fn13095
func Fn13095(*base.Module, int32) int32

//go:linkname Fn13099 github.com/syumai/phpwasm2go/p140.Fn13099
func Fn13099(*base.Module, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p31.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p136.Fn13947
func Fn13947(*base.Module, int32, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p150.Fn14108
func Fn14108(*base.Module, int32, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p129.Fn14111
func Fn14111(*base.Module, int32) int32

//go:linkname Fn14130 github.com/syumai/phpwasm2go/p31.Fn14130
func Fn14130(*base.Module, int32, int32)

//go:linkname Fn14162 github.com/syumai/phpwasm2go/p64.Fn14162
func Fn14162(*base.Module, int32, int32, int32) int32

//go:linkname Fn14397 github.com/syumai/phpwasm2go/p144.Fn14397
func Fn14397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14474 github.com/syumai/phpwasm2go/p33.Fn14474
func Fn14474(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14479 github.com/syumai/phpwasm2go/p10.Fn14479
func Fn14479(*base.Module, int32, int32, int32) int32

//go:linkname Fn14492 github.com/syumai/phpwasm2go/p147.Fn14492
func Fn14492(*base.Module, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p128.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p145.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14539 github.com/syumai/phpwasm2go/p107.Fn14539
func Fn14539(*base.Module, int32, int32, int32) int32

//go:linkname Fn14540 github.com/syumai/phpwasm2go/p120.Fn14540
func Fn14540(*base.Module, int32, int32) int32

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p129.Fn14541
func Fn14541(*base.Module, int32, int32) int32

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p132.Fn14542
func Fn14542(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14543 github.com/syumai/phpwasm2go/p128.Fn14543
func Fn14543(*base.Module, int32, int32, int32) int32

//go:linkname Fn14544 github.com/syumai/phpwasm2go/p144.Fn14544
func Fn14544(*base.Module, int32, int32)

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p88.Fn14545
func Fn14545(*base.Module, int32, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p146.Fn14546
func Fn14546(*base.Module, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p119.Fn14547
func Fn14547(*base.Module, int32, int32, int32)

//go:linkname Fn14548 github.com/syumai/phpwasm2go/p143.Fn14548
func Fn14548(*base.Module, int32, int32)

//go:linkname Fn14549 github.com/syumai/phpwasm2go/p117.Fn14549
func Fn14549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14732 github.com/syumai/phpwasm2go/p128.Fn14732
func Fn14732(*base.Module, int32, int32, int32) int32

//go:linkname Fn16000 github.com/syumai/phpwasm2go/p137.Fn16000
func Fn16000(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16002 github.com/syumai/phpwasm2go/p79.Fn16002
func Fn16002(*base.Module, int32, int32, int32)

//go:linkname Fn16003 github.com/syumai/phpwasm2go/p76.Fn16003
func Fn16003(*base.Module, int32, int32, int32)

//go:linkname Fn16004 github.com/syumai/phpwasm2go/p63.Fn16004
func Fn16004(*base.Module, int32, int32)

//go:linkname Fn16005 github.com/syumai/phpwasm2go/p99.Fn16005
func Fn16005(*base.Module, int32, int32)

//go:linkname Fn16006 github.com/syumai/phpwasm2go/p100.Fn16006
func Fn16006(*base.Module, int32, int32)

//go:linkname Fn16011 github.com/syumai/phpwasm2go/p79.Fn16011
func Fn16011(*base.Module, int32, int32, int32)

//go:linkname Fn16235 github.com/syumai/phpwasm2go/p149.Fn16235
func Fn16235(*base.Module, int32)

//go:linkname Fn16239 github.com/syumai/phpwasm2go/p151.Fn16239
func Fn16239(*base.Module) int32

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p150.Fn16240
func Fn16240(*base.Module, int32)

//go:linkname Fn16247 github.com/syumai/phpwasm2go/p84.Fn16247
func Fn16247(*base.Module, int32, int32, int32) int32

//go:linkname Fn16249 github.com/syumai/phpwasm2go/p124.Fn16249
func Fn16249(*base.Module, int32, int32, int32) int32

//go:linkname Fn16257 github.com/syumai/phpwasm2go/p150.Fn16257
func Fn16257(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21996 github.com/syumai/phpwasm2go/p144.Fn21996
func Fn21996(*base.Module, int32, int32, int32) int32

//go:linkname Fn22035 github.com/syumai/phpwasm2go/p134.Fn22035
func Fn22035(*base.Module, int32, int32) int32

//go:linkname Fn22602 github.com/syumai/phpwasm2go/p100.Fn22602
func Fn22602(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22709 github.com/syumai/phpwasm2go/p134.Fn22709
func Fn22709(*base.Module, int32, int32) int32

//go:linkname Fn22786 github.com/syumai/phpwasm2go/p126.Fn22786
func Fn22786(*base.Module, int32, int32) int32

//go:linkname Fn23013 github.com/syumai/phpwasm2go/p133.Fn23013
func Fn23013(*base.Module, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23035 github.com/syumai/phpwasm2go/p128.Fn23035
func Fn23035(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23053 github.com/syumai/phpwasm2go/p135.Fn23053
func Fn23053(*base.Module, int32) int32

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23445 github.com/syumai/phpwasm2go/p149.Fn23445
func Fn23445(*base.Module, int32, int32)

//go:linkname Fn23454 github.com/syumai/phpwasm2go/p138.Fn23454
func Fn23454(*base.Module, int32, int32, int32) int32

//go:linkname Fn23456 github.com/syumai/phpwasm2go/p118.Fn23456
func Fn23456(*base.Module, int32, int32, int32)

//go:linkname Fn23836 github.com/syumai/phpwasm2go/p148.Fn23836
func Fn23836(*base.Module, int32) int32

//go:linkname Fn23843 github.com/syumai/phpwasm2go/p150.Fn23843
func Fn23843(*base.Module, int32) int32

//go:linkname Fn23850 github.com/syumai/phpwasm2go/p150.Fn23850
func Fn23850(*base.Module, int32, int32)

//go:linkname Fn25002 github.com/syumai/phpwasm2go/p147.Fn25002
func Fn25002(*base.Module, int32, int32) int32

//go:linkname Fn25275 github.com/syumai/phpwasm2go/p151.Fn25275
func Fn25275(*base.Module, int32, int32) int32

//go:linkname Fn25313 github.com/syumai/phpwasm2go/p148.Fn25313
func Fn25313(*base.Module, int32, int32) int32

//go:linkname Fn25318 github.com/syumai/phpwasm2go/p134.Fn25318
func Fn25318(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25319 github.com/syumai/phpwasm2go/p123.Fn25319
func Fn25319(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25320 github.com/syumai/phpwasm2go/p116.Fn25320
func Fn25320(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25321 github.com/syumai/phpwasm2go/p136.Fn25321
func Fn25321(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25322 github.com/syumai/phpwasm2go/p140.Fn25322
func Fn25322(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25324 github.com/syumai/phpwasm2go/p126.Fn25324
func Fn25324(*base.Module, int32, int32, int32) int32

//go:linkname Fn25423 github.com/syumai/phpwasm2go/p150.Fn25423
func Fn25423(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26089 github.com/syumai/phpwasm2go/p150.Fn26089
func Fn26089(*base.Module, int32) int32

//go:linkname Fn26094 github.com/syumai/phpwasm2go/p151.Fn26094
func Fn26094(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26103 github.com/syumai/phpwasm2go/p149.Fn26103
func Fn26103(*base.Module, int32, int32) int32

//go:linkname Fn26106 github.com/syumai/phpwasm2go/p93.Fn26106
func Fn26106(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26168 github.com/syumai/phpwasm2go/p151.Fn26168
func Fn26168(*base.Module, int32) int32

//go:linkname Fn26240 github.com/syumai/phpwasm2go/p138.Fn26240
func Fn26240(*base.Module, int32, int32, int32)

//go:linkname Fn26248 github.com/syumai/phpwasm2go/p130.Fn26248
func Fn26248(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26267 github.com/syumai/phpwasm2go/p145.Fn26267
func Fn26267(*base.Module, int32, int32, int32) int64

//go:linkname Fn26268 github.com/syumai/phpwasm2go/p144.Fn26268
func Fn26268(*base.Module, int32, int32) int64

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p143.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p146.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p135.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p72.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26473 github.com/syumai/phpwasm2go/p138.Fn26473
func Fn26473(*base.Module, int32, int32) int32
