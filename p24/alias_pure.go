//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1469 github.com/syumai/phpwasm2go/p151.Fn1469
func Fn1469(*base.Module, int32)

//go:linkname Fn2035 github.com/syumai/phpwasm2go/p148.Fn2035
func Fn2035(*base.Module, int32) int32

//go:linkname Fn2073 github.com/syumai/phpwasm2go/p152.Fn2073
func Fn2073(*base.Module) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p150.Fn2074
func Fn2074(*base.Module, int32)

//go:linkname Fn2077 github.com/syumai/phpwasm2go/p152.Fn2077
func Fn2077(*base.Module) int32

//go:linkname Fn2082 github.com/syumai/phpwasm2go/p142.Fn2082
func Fn2082(*base.Module, int32)

//go:linkname Fn2101 github.com/syumai/phpwasm2go/p140.Fn2101
func Fn2101(*base.Module, int32, int32)

//go:linkname Fn2102 github.com/syumai/phpwasm2go/p139.Fn2102
func Fn2102(*base.Module, int32, int32) int64

//go:linkname Fn2103 github.com/syumai/phpwasm2go/p138.Fn2103
func Fn2103(*base.Module, int32, int32) int64

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9570 github.com/syumai/phpwasm2go/p140.Fn9570
func Fn9570(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9607 github.com/syumai/phpwasm2go/p142.Fn9607
func Fn9607(*base.Module, int32, int32)

//go:linkname Fn9609 github.com/syumai/phpwasm2go/p5.Fn9609
func Fn9609(*base.Module, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p109.Fn9660
func Fn9660(*base.Module, int32, int32) int32

//go:linkname Fn9683 github.com/syumai/phpwasm2go/p108.Fn9683
func Fn9683(*base.Module, int32, int32, int32) int32

//go:linkname Fn9744 github.com/syumai/phpwasm2go/p148.Fn9744
func Fn9744(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9775 github.com/syumai/phpwasm2go/p140.Fn9775
func Fn9775(*base.Module, int32, int32) int32

//go:linkname Fn9913 github.com/syumai/phpwasm2go/p148.Fn9913
func Fn9913(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9925 github.com/syumai/phpwasm2go/p150.Fn9925
func Fn9925(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10132 github.com/syumai/phpwasm2go/p89.Fn10132
func Fn10132(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10133 github.com/syumai/phpwasm2go/p102.Fn10133
func Fn10133(*base.Module, int32, int32, int32) int32

//go:linkname Fn10209 github.com/syumai/phpwasm2go/p131.Fn10209
func Fn10209(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn10228 github.com/syumai/phpwasm2go/p129.Fn10228
func Fn10228(*base.Module, int32) int32

//go:linkname Fn10229 github.com/syumai/phpwasm2go/p132.Fn10229
func Fn10229(*base.Module, int32, int32)

//go:linkname Fn10238 github.com/syumai/phpwasm2go/p149.Fn10238
func Fn10238(*base.Module, int32)

//go:linkname Fn10256 github.com/syumai/phpwasm2go/p144.Fn10256
func Fn10256(*base.Module, int32, int32) int32

//go:linkname Fn10257 github.com/syumai/phpwasm2go/p151.Fn10257
func Fn10257(*base.Module, int32)

//go:linkname Fn10258 github.com/syumai/phpwasm2go/p135.Fn10258
func Fn10258(*base.Module, int32, int32) int32

//go:linkname Fn10259 github.com/syumai/phpwasm2go/p151.Fn10259
func Fn10259(*base.Module, int32)

//go:linkname Fn10260 github.com/syumai/phpwasm2go/p151.Fn10260
func Fn10260(*base.Module, int32, int32)

//go:linkname Fn10261 github.com/syumai/phpwasm2go/p148.Fn10261
func Fn10261(*base.Module, int32)

//go:linkname Fn10265 github.com/syumai/phpwasm2go/p151.Fn10265
func Fn10265(*base.Module, int32, int32)

//go:linkname Fn10266 github.com/syumai/phpwasm2go/p151.Fn10266
func Fn10266(*base.Module, int32)

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p151.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10268 github.com/syumai/phpwasm2go/p103.Fn10268
func Fn10268(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10269 github.com/syumai/phpwasm2go/p102.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10283 github.com/syumai/phpwasm2go/p126.Fn10283
func Fn10283(*base.Module, int32) int32

//go:linkname Fn10284 github.com/syumai/phpwasm2go/p126.Fn10284
func Fn10284(*base.Module, int32, int32) int32

//go:linkname Fn10292 github.com/syumai/phpwasm2go/p92.Fn10292
func Fn10292(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p145.Fn11434
func Fn11434(*base.Module, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p138.Fn11440
func Fn11440(*base.Module, int32) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11474 github.com/syumai/phpwasm2go/p110.Fn11474
func Fn11474(*base.Module, int32, int32) int32

//go:linkname Fn11484 github.com/syumai/phpwasm2go/p104.Fn11484
func Fn11484(*base.Module, int32, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p97.Fn11485
func Fn11485(*base.Module, int32, int32) int32

//go:linkname Fn11489 github.com/syumai/phpwasm2go/p100.Fn11489
func Fn11489(*base.Module, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11527 github.com/syumai/phpwasm2go/p121.Fn11527
func Fn11527(*base.Module, int32) int32

//go:linkname Fn11528 github.com/syumai/phpwasm2go/p105.Fn11528
func Fn11528(*base.Module, int32, int32) int32

//go:linkname Fn11749 github.com/syumai/phpwasm2go/p119.Fn11749
func Fn11749(*base.Module, int32) int32

//go:linkname Fn11791 github.com/syumai/phpwasm2go/p143.Fn11791
func Fn11791(*base.Module, int32, int32, int32)

//go:linkname Fn11792 github.com/syumai/phpwasm2go/p148.Fn11792
func Fn11792(*base.Module, int32)

//go:linkname Fn11805 github.com/syumai/phpwasm2go/p150.Fn11805
func Fn11805(*base.Module, int32, int32) int32

//go:linkname Fn11808 github.com/syumai/phpwasm2go/p128.Fn11808
func Fn11808(*base.Module, int32)

//go:linkname Fn11810 github.com/syumai/phpwasm2go/p145.Fn11810
func Fn11810(*base.Module, int32, int32)

//go:linkname Fn11816 github.com/syumai/phpwasm2go/p143.Fn11816
func Fn11816(*base.Module, int32) int32

//go:linkname Fn11849 github.com/syumai/phpwasm2go/p87.Fn11849
func Fn11849(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p102.Fn11856
func Fn11856(*base.Module, int32, int32) int32

//go:linkname Fn11859 github.com/syumai/phpwasm2go/p149.Fn11859
func Fn11859(*base.Module, int32)

//go:linkname Fn11864 github.com/syumai/phpwasm2go/p149.Fn11864
func Fn11864(*base.Module, int32) int32

//go:linkname Fn11868 github.com/syumai/phpwasm2go/p127.Fn11868
func Fn11868(*base.Module, int32) float64

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p124.Fn11869
func Fn11869(*base.Module, int32) int32

//go:linkname Fn11870 github.com/syumai/phpwasm2go/p80.Fn11870
func Fn11870(*base.Module, int32, int32, int32) int32

//go:linkname Fn11875 github.com/syumai/phpwasm2go/p83.Fn11875
func Fn11875(*base.Module, int32, int32, int32) int32

//go:linkname Fn11883 github.com/syumai/phpwasm2go/p134.Fn11883
func Fn11883(*base.Module, int32) int32

//go:linkname Fn11912 github.com/syumai/phpwasm2go/p150.Fn11912
func Fn11912(*base.Module, int32, int32, int32) int32

//go:linkname Fn11913 github.com/syumai/phpwasm2go/p150.Fn11913
func Fn11913(*base.Module, int32, int32, int32) int32

//go:linkname Fn11936 github.com/syumai/phpwasm2go/p35.Fn11936
func Fn11936(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12040 github.com/syumai/phpwasm2go/p139.Fn12040
func Fn12040(*base.Module, int32)

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12107 github.com/syumai/phpwasm2go/p148.Fn12107
func Fn12107(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn13312 github.com/syumai/phpwasm2go/p142.Fn13312
func Fn13312(*base.Module, int32, int32)

//go:linkname Fn13328 github.com/syumai/phpwasm2go/p147.Fn13328
func Fn13328(*base.Module, int32, int32) int32

//go:linkname Fn13329 github.com/syumai/phpwasm2go/p147.Fn13329
func Fn13329(*base.Module, int32, int32) int32

//go:linkname Fn13407 github.com/syumai/phpwasm2go/p87.Fn13407
func Fn13407(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13416 github.com/syumai/phpwasm2go/p124.Fn13416
func Fn13416(*base.Module, int32)

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p31.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p115.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13951 github.com/syumai/phpwasm2go/p145.Fn13951
func Fn13951(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13977 github.com/syumai/phpwasm2go/p126.Fn13977
func Fn13977(*base.Module, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14002 github.com/syumai/phpwasm2go/p116.Fn14002
func Fn14002(*base.Module, int32) int32

//go:linkname Fn14012 github.com/syumai/phpwasm2go/p79.Fn14012
func Fn14012(*base.Module, int32) int32

//go:linkname Fn14013 github.com/syumai/phpwasm2go/p87.Fn14013
func Fn14013(*base.Module, int32) int32

//go:linkname Fn14014 github.com/syumai/phpwasm2go/p65.Fn14014
func Fn14014(*base.Module, int32) int32

//go:linkname Fn14106 github.com/syumai/phpwasm2go/p48.Fn14106
func Fn14106(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p129.Fn14111
func Fn14111(*base.Module, int32) int32

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p140.Fn14127
func Fn14127(*base.Module, int32, int32, int32)

//go:linkname Fn14130 github.com/syumai/phpwasm2go/p31.Fn14130
func Fn14130(*base.Module, int32, int32)

//go:linkname Fn14243 github.com/syumai/phpwasm2go/p115.Fn14243
func Fn14243(*base.Module, int32, int32) int32

//go:linkname Fn14252 github.com/syumai/phpwasm2go/p47.Fn14252
func Fn14252(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14259 github.com/syumai/phpwasm2go/p112.Fn14259
func Fn14259(*base.Module, int32, int32)

//go:linkname Fn14261 github.com/syumai/phpwasm2go/p107.Fn14261
func Fn14261(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14263 github.com/syumai/phpwasm2go/p136.Fn14263
func Fn14263(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14337 github.com/syumai/phpwasm2go/p125.Fn14337
func Fn14337(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14340 github.com/syumai/phpwasm2go/p101.Fn14340
func Fn14340(*base.Module, int32) int32

//go:linkname Fn14342 github.com/syumai/phpwasm2go/p123.Fn14342
func Fn14342(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14344 github.com/syumai/phpwasm2go/p76.Fn14344
func Fn14344(*base.Module, int32, int32) int32

//go:linkname Fn14346 github.com/syumai/phpwasm2go/p85.Fn14346
func Fn14346(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14348 github.com/syumai/phpwasm2go/p68.Fn14348
func Fn14348(*base.Module, int32, int32, int32) int32

//go:linkname Fn14361 github.com/syumai/phpwasm2go/p31.Fn14361
func Fn14361(*base.Module, int32, int32)

//go:linkname Fn14362 github.com/syumai/phpwasm2go/p31.Fn14362
func Fn14362(*base.Module, int32, int32, int32)

//go:linkname Fn14379 github.com/syumai/phpwasm2go/p136.Fn14379
func Fn14379(*base.Module, int32, int32, int32)

//go:linkname Fn14380 github.com/syumai/phpwasm2go/p76.Fn14380
func Fn14380(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14381 github.com/syumai/phpwasm2go/p148.Fn14381
func Fn14381(*base.Module, int32, int32) int32

//go:linkname Fn14382 github.com/syumai/phpwasm2go/p112.Fn14382
func Fn14382(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14383 github.com/syumai/phpwasm2go/p115.Fn14383
func Fn14383(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14397 github.com/syumai/phpwasm2go/p144.Fn14397
func Fn14397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14462 github.com/syumai/phpwasm2go/p111.Fn14462
func Fn14462(*base.Module, int32, int32)

//go:linkname Fn14479 github.com/syumai/phpwasm2go/p10.Fn14479
func Fn14479(*base.Module, int32, int32, int32) int32

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p149.Fn14527
func Fn14527(*base.Module, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p128.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p118.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p130.Fn14530
func Fn14530(*base.Module, int32, int32, int32)

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p144.Fn14531
func Fn14531(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14535 github.com/syumai/phpwasm2go/p146.Fn14535
func Fn14535(*base.Module, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p145.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p148.Fn14537
func Fn14537(*base.Module, int32, int32)

//go:linkname Fn14540 github.com/syumai/phpwasm2go/p120.Fn14540
func Fn14540(*base.Module, int32, int32) int32

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p129.Fn14541
func Fn14541(*base.Module, int32, int32) int32

//go:linkname Fn14544 github.com/syumai/phpwasm2go/p144.Fn14544
func Fn14544(*base.Module, int32, int32)

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p88.Fn14545
func Fn14545(*base.Module, int32, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p146.Fn14546
func Fn14546(*base.Module, int32, int32)

//go:linkname Fn14563 github.com/syumai/phpwasm2go/p76.Fn14563
func Fn14563(*base.Module, int32, int32) int32

//go:linkname Fn14594 github.com/syumai/phpwasm2go/p145.Fn14594
func Fn14594(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14599 github.com/syumai/phpwasm2go/p148.Fn14599
func Fn14599(*base.Module, int32, int32)

//go:linkname Fn14615 github.com/syumai/phpwasm2go/p149.Fn14615
func Fn14615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14633 github.com/syumai/phpwasm2go/p103.Fn14633
func Fn14633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14635 github.com/syumai/phpwasm2go/p118.Fn14635
func Fn14635(*base.Module, int32, int32, int32) int32

//go:linkname Fn14637 github.com/syumai/phpwasm2go/p127.Fn14637
func Fn14637(*base.Module, int32, int32)

//go:linkname Fn14639 github.com/syumai/phpwasm2go/p105.Fn14639
func Fn14639(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14641 github.com/syumai/phpwasm2go/p109.Fn14641
func Fn14641(*base.Module, int32, int32)

//go:linkname Fn14643 github.com/syumai/phpwasm2go/p105.Fn14643
func Fn14643(*base.Module, int32)

//go:linkname Fn14644 github.com/syumai/phpwasm2go/p134.Fn14644
func Fn14644(*base.Module, int32, int32, int32)

//go:linkname Fn14651 github.com/syumai/phpwasm2go/p82.Fn14651
func Fn14651(*base.Module, int32, int32, int32)

//go:linkname Fn14652 github.com/syumai/phpwasm2go/p102.Fn14652
func Fn14652(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14653 github.com/syumai/phpwasm2go/p25.Fn14653
func Fn14653(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14654 github.com/syumai/phpwasm2go/p49.Fn14654
func Fn14654(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14656 github.com/syumai/phpwasm2go/p98.Fn14656
func Fn14656(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14658 github.com/syumai/phpwasm2go/p126.Fn14658
func Fn14658(*base.Module, int32, int32, int32) int32

//go:linkname Fn14659 github.com/syumai/phpwasm2go/p140.Fn14659
func Fn14659(*base.Module, int32, int32, int32) int32

//go:linkname Fn14660 github.com/syumai/phpwasm2go/p137.Fn14660
func Fn14660(*base.Module, int32, int32, int32)

//go:linkname Fn14661 github.com/syumai/phpwasm2go/p22.Fn14661
func Fn14661(*base.Module, int32, int32, int32) int32

//go:linkname Fn14662 github.com/syumai/phpwasm2go/p144.Fn14662
func Fn14662(*base.Module, int32, int32, int32)

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p65.Fn14711
func Fn14711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14742 github.com/syumai/phpwasm2go/p133.Fn14742
func Fn14742(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14840 github.com/syumai/phpwasm2go/p130.Fn14840
func Fn14840(*base.Module, int32, int32, int32)

//go:linkname Fn14842 github.com/syumai/phpwasm2go/p122.Fn14842
func Fn14842(*base.Module, int32, int32) int32

//go:linkname Fn20738 github.com/syumai/phpwasm2go/p141.Fn20738
func Fn20738(*base.Module, int32, int32) int32

//go:linkname Fn20882 github.com/syumai/phpwasm2go/p58.Fn20882
func Fn20882(*base.Module, int32, int32) int32

//go:linkname Fn20887 github.com/syumai/phpwasm2go/p93.Fn20887
func Fn20887(*base.Module, int32, int32)

//go:linkname Fn20888 github.com/syumai/phpwasm2go/p99.Fn20888
func Fn20888(*base.Module, int32, int32)

//go:linkname Fn20904 github.com/syumai/phpwasm2go/p75.Fn20904
func Fn20904(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p138.Fn21880
func Fn21880(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p151.Fn21969
func Fn21969(*base.Module, int32) int32

//go:linkname Fn21980 github.com/syumai/phpwasm2go/p123.Fn21980
func Fn21980(*base.Module, int32, int32) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn21986 github.com/syumai/phpwasm2go/p5.Fn21986
func Fn21986(*base.Module, int32) int32

//go:linkname Fn21990 github.com/syumai/phpwasm2go/p149.Fn21990
func Fn21990(*base.Module, int32, int32) int32

//go:linkname Fn22468 github.com/syumai/phpwasm2go/p126.Fn22468
func Fn22468(*base.Module, int32, int32) int32

//go:linkname Fn22549 github.com/syumai/phpwasm2go/p140.Fn22549
func Fn22549(*base.Module, int32, int32)

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p134.Fn23011
func Fn23011(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23038 github.com/syumai/phpwasm2go/p135.Fn23038
func Fn23038(*base.Module, int32, int32) int32

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p143.Fn23060
func Fn23060(*base.Module, int32, int32)

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23590 github.com/syumai/phpwasm2go/p130.Fn23590
func Fn23590(*base.Module, int32, int32, int32) int32

//go:linkname Fn24080 github.com/syumai/phpwasm2go/p150.Fn24080
func Fn24080(*base.Module, int32, int32) int32

//go:linkname Fn24081 github.com/syumai/phpwasm2go/p99.Fn24081
func Fn24081(*base.Module, int32, int32) int32

//go:linkname Fn24087 github.com/syumai/phpwasm2go/p139.Fn24087
func Fn24087(*base.Module, int32, int32)

//go:linkname Fn24089 github.com/syumai/phpwasm2go/p142.Fn24089
func Fn24089(*base.Module, int32) int32

//go:linkname Fn24229 github.com/syumai/phpwasm2go/p135.Fn24229
func Fn24229(*base.Module, int32)

//go:linkname Fn24282 github.com/syumai/phpwasm2go/p135.Fn24282
func Fn24282(*base.Module, int32, int32, int32)

//go:linkname Fn24400 github.com/syumai/phpwasm2go/p144.Fn24400
func Fn24400(*base.Module, int32, int32)

//go:linkname Fn24402 github.com/syumai/phpwasm2go/p148.Fn24402
func Fn24402(*base.Module, int32, int32)

//go:linkname Fn24403 github.com/syumai/phpwasm2go/p150.Fn24403
func Fn24403(*base.Module, int32)

//go:linkname Fn24480 github.com/syumai/phpwasm2go/p105.Fn24480
func Fn24480(*base.Module, int32, int32, int32)

//go:linkname Fn24501 github.com/syumai/phpwasm2go/p33.Fn24501
func Fn24501(*base.Module, int32)

//go:linkname Fn24503 github.com/syumai/phpwasm2go/p66.Fn24503
func Fn24503(*base.Module, int32, int32, int32)

//go:linkname Fn24509 github.com/syumai/phpwasm2go/p138.Fn24509
func Fn24509(*base.Module, int32, int32)

//go:linkname Fn24511 github.com/syumai/phpwasm2go/p149.Fn24511
func Fn24511(*base.Module, int32)

//go:linkname Fn24512 github.com/syumai/phpwasm2go/p148.Fn24512
func Fn24512(*base.Module, int32, int32)

//go:linkname Fn24515 github.com/syumai/phpwasm2go/p141.Fn24515
func Fn24515(*base.Module, int32, int32)

//go:linkname Fn24518 github.com/syumai/phpwasm2go/p150.Fn24518
func Fn24518(*base.Module, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p128.Fn24543
func Fn24543(*base.Module, int32, int32, int32)

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p90.Fn24546
func Fn24546(*base.Module, int32)

//go:linkname Fn24695 github.com/syumai/phpwasm2go/p92.Fn24695
func Fn24695(*base.Module, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32
