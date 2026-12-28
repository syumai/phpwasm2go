//go:build !arm64 && !amd64

package p32

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3402 github.com/syumai/phpwasm2go/p151.Fn3402
func Fn3402(*base.Module, int32)

//go:linkname Fn3417 github.com/syumai/phpwasm2go/p87.Fn3417
func Fn3417(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3419 github.com/syumai/phpwasm2go/p87.Fn3419
func Fn3419(*base.Module, int32, int32, int32) int32

//go:linkname Fn3420 github.com/syumai/phpwasm2go/p149.Fn3420
func Fn3420(*base.Module, int32, int32, int32)

//go:linkname Fn3427 github.com/syumai/phpwasm2go/p141.Fn3427
func Fn3427(*base.Module, int32, int32) int32

//go:linkname Fn3444 github.com/syumai/phpwasm2go/p146.Fn3444
func Fn3444(*base.Module, int32, int32) int32

//go:linkname Fn3468 github.com/syumai/phpwasm2go/p60.Fn3468
func Fn3468(*base.Module, int32)

//go:linkname Fn3493 github.com/syumai/phpwasm2go/p96.Fn3493
func Fn3493(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3495 github.com/syumai/phpwasm2go/p45.Fn3495
func Fn3495(*base.Module, int32, int32) int32

//go:linkname Fn3496 github.com/syumai/phpwasm2go/p124.Fn3496
func Fn3496(*base.Module, int32, int32, int32) int32

//go:linkname Fn3497 github.com/syumai/phpwasm2go/p151.Fn3497
func Fn3497(*base.Module, int32, int32) int32

//go:linkname Fn3498 github.com/syumai/phpwasm2go/p57.Fn3498
func Fn3498(*base.Module, int32, int32) int32

//go:linkname Fn3499 github.com/syumai/phpwasm2go/p93.Fn3499
func Fn3499(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3500 github.com/syumai/phpwasm2go/p96.Fn3500
func Fn3500(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3501 github.com/syumai/phpwasm2go/p146.Fn3501
func Fn3501(*base.Module, int32, int32)

//go:linkname Fn3503 github.com/syumai/phpwasm2go/p123.Fn3503
func Fn3503(*base.Module, int32, int32, int32, int64, int64) int32

//go:linkname Fn3504 github.com/syumai/phpwasm2go/p144.Fn3504
func Fn3504(*base.Module, int32, int32) int32

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9225 github.com/syumai/phpwasm2go/p139.Fn9225
func Fn9225(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9258 github.com/syumai/phpwasm2go/p132.Fn9258
func Fn9258(*base.Module, int32) int32

//go:linkname Fn9259 github.com/syumai/phpwasm2go/p150.Fn9259
func Fn9259(*base.Module, int32) int32

//go:linkname Fn9261 github.com/syumai/phpwasm2go/p132.Fn9261
func Fn9261(*base.Module, int32, int32, int32) int32

//go:linkname Fn9262 github.com/syumai/phpwasm2go/p151.Fn9262
func Fn9262(*base.Module, int32, int32) int32

//go:linkname Fn9263 github.com/syumai/phpwasm2go/p150.Fn9263
func Fn9263(*base.Module, int32) int32

//go:linkname Fn9264 github.com/syumai/phpwasm2go/p150.Fn9264
func Fn9264(*base.Module, int32, int32, int32) int32

//go:linkname Fn9265 github.com/syumai/phpwasm2go/p150.Fn9265
func Fn9265(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9301 github.com/syumai/phpwasm2go/p150.Fn9301
func Fn9301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9545 github.com/syumai/phpwasm2go/p139.Fn9545
func Fn9545(*base.Module) int32

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p143.Fn9579
func Fn9579(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p145.Fn9580
func Fn9580(*base.Module, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p148.Fn9587
func Fn9587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p117.Fn11465
func Fn11465(*base.Module, int32, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p96.Fn11494
func Fn11494(*base.Module, int32)

//go:linkname Fn11611 github.com/syumai/phpwasm2go/p148.Fn11611
func Fn11611(*base.Module, int32, int32) int32

//go:linkname Fn11727 github.com/syumai/phpwasm2go/p144.Fn11727
func Fn11727(*base.Module, int32, int32)

//go:linkname Fn11729 github.com/syumai/phpwasm2go/p145.Fn11729
func Fn11729(*base.Module, int32)

//go:linkname Fn11732 github.com/syumai/phpwasm2go/p150.Fn11732
func Fn11732(*base.Module, int32, int32) int32

//go:linkname Fn11734 github.com/syumai/phpwasm2go/p149.Fn11734
func Fn11734(*base.Module, int32, int32) int32

//go:linkname Fn11740 github.com/syumai/phpwasm2go/p34.Fn11740
func Fn11740(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11741 github.com/syumai/phpwasm2go/p150.Fn11741
func Fn11741(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11742 github.com/syumai/phpwasm2go/p151.Fn11742
func Fn11742(*base.Module) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p138.Fn11966
func Fn11966(*base.Module, int32, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12196 github.com/syumai/phpwasm2go/p107.Fn12196
func Fn12196(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12211 github.com/syumai/phpwasm2go/p109.Fn12211
func Fn12211(*base.Module, int32) int32

//go:linkname Fn12213 github.com/syumai/phpwasm2go/p132.Fn12213
func Fn12213(*base.Module, int32, int32)

//go:linkname Fn12220 github.com/syumai/phpwasm2go/p150.Fn12220
func Fn12220(*base.Module, int32, int32, int32) int32

//go:linkname Fn12223 github.com/syumai/phpwasm2go/p119.Fn12223
func Fn12223(*base.Module, int32, int32) int32

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p151.Fn12230
func Fn12230(*base.Module, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p151.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12442 github.com/syumai/phpwasm2go/p116.Fn12442
func Fn12442(*base.Module, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p146.Fn12616
func Fn12616(*base.Module, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p147.Fn12619
func Fn12619(*base.Module, int32, int32) int32

//go:linkname Fn12630 github.com/syumai/phpwasm2go/p134.Fn12630
func Fn12630(*base.Module, int32, int32) int32

//go:linkname Fn12776 github.com/syumai/phpwasm2go/p127.Fn12776
func Fn12776(*base.Module, int32, int32, int32) int32

//go:linkname Fn12778 github.com/syumai/phpwasm2go/p151.Fn12778
func Fn12778(*base.Module, int32, int32, int32) int32

//go:linkname Fn12793 github.com/syumai/phpwasm2go/p121.Fn12793
func Fn12793(*base.Module, int32) int32

//go:linkname Fn12798 github.com/syumai/phpwasm2go/p145.Fn12798
func Fn12798(*base.Module) int32

//go:linkname Fn12802 github.com/syumai/phpwasm2go/p151.Fn12802
func Fn12802(*base.Module, int32)

//go:linkname Fn12817 github.com/syumai/phpwasm2go/p149.Fn12817
func Fn12817(*base.Module, int32) int32

//go:linkname Fn12926 github.com/syumai/phpwasm2go/p97.Fn12926
func Fn12926(*base.Module, int32, int32)

//go:linkname Fn12929 github.com/syumai/phpwasm2go/p144.Fn12929
func Fn12929(*base.Module, int32, int32, int32)

//go:linkname Fn12930 github.com/syumai/phpwasm2go/p57.Fn12930
func Fn12930(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12931 github.com/syumai/phpwasm2go/p136.Fn12931
func Fn12931(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p100.Fn12932
func Fn12932(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p144.Fn12936
func Fn12936(*base.Module, int32, int32) int32

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p86.Fn12941
func Fn12941(*base.Module, int32, int32, int32)

//go:linkname Fn12949 github.com/syumai/phpwasm2go/p148.Fn12949
func Fn12949(*base.Module) int32

//go:linkname Fn12957 github.com/syumai/phpwasm2go/p136.Fn12957
func Fn12957(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12971 github.com/syumai/phpwasm2go/p126.Fn12971
func Fn12971(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12973 github.com/syumai/phpwasm2go/p138.Fn12973
func Fn12973(*base.Module, int32, int32) int32

//go:linkname Fn12974 github.com/syumai/phpwasm2go/p86.Fn12974
func Fn12974(*base.Module, int32, int32) int32

//go:linkname Fn12975 github.com/syumai/phpwasm2go/p128.Fn12975
func Fn12975(*base.Module, int32, int32)

//go:linkname Fn12976 github.com/syumai/phpwasm2go/p140.Fn12976
func Fn12976(*base.Module, int32, int32, int32) int32

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p130.Fn12977
func Fn12977(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p143.Fn12980
func Fn12980(*base.Module, int32, int32, int32) int32

//go:linkname Fn12981 github.com/syumai/phpwasm2go/p139.Fn12981
func Fn12981(*base.Module, int32, int32) int32

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p137.Fn12982
func Fn12982(*base.Module, int32, int32) int32

//go:linkname Fn12983 github.com/syumai/phpwasm2go/p125.Fn12983
func Fn12983(*base.Module, int32, int32) int32

//go:linkname Fn12984 github.com/syumai/phpwasm2go/p49.Fn12984
func Fn12984(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p126.Fn12985
func Fn12985(*base.Module, int32, int32) int32

//go:linkname Fn12986 github.com/syumai/phpwasm2go/p134.Fn12986
func Fn12986(*base.Module, int32, int32, int32) int32

//go:linkname Fn12987 github.com/syumai/phpwasm2go/p18.Fn12987
func Fn12987(*base.Module, int32, int32) int32

//go:linkname Fn12988 github.com/syumai/phpwasm2go/p18.Fn12988
func Fn12988(*base.Module, int32, int32) int32

//go:linkname Fn12989 github.com/syumai/phpwasm2go/p57.Fn12989
func Fn12989(*base.Module, int32, int32)

//go:linkname Fn12991 github.com/syumai/phpwasm2go/p148.Fn12991
func Fn12991(*base.Module, int32)

//go:linkname Fn13057 github.com/syumai/phpwasm2go/p144.Fn13057
func Fn13057(*base.Module, int32, int32, int32) int32

//go:linkname Fn13061 github.com/syumai/phpwasm2go/p125.Fn13061
func Fn13061(*base.Module, int32, int32) int32

//go:linkname Fn13062 github.com/syumai/phpwasm2go/p18.Fn13062
func Fn13062(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13063 github.com/syumai/phpwasm2go/p141.Fn13063
func Fn13063(*base.Module, int32) int32

//go:linkname Fn13066 github.com/syumai/phpwasm2go/p43.Fn13066
func Fn13066(*base.Module, int32, int32) int32

//go:linkname Fn13078 github.com/syumai/phpwasm2go/p95.Fn13078
func Fn13078(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13081 github.com/syumai/phpwasm2go/p148.Fn13081
func Fn13081(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13082 github.com/syumai/phpwasm2go/p45.Fn13082
func Fn13082(*base.Module, int32, int32) int32

//go:linkname Fn13083 github.com/syumai/phpwasm2go/p113.Fn13083
func Fn13083(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13084 github.com/syumai/phpwasm2go/p132.Fn13084
func Fn13084(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13092 github.com/syumai/phpwasm2go/p100.Fn13092
func Fn13092(*base.Module, int32) int32

//go:linkname Fn13096 github.com/syumai/phpwasm2go/p140.Fn13096
func Fn13096(*base.Module, int32)

//go:linkname Fn13919 github.com/syumai/phpwasm2go/p31.Fn13919
func Fn13919(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13944 github.com/syumai/phpwasm2go/p136.Fn13944
func Fn13944(*base.Module, int32, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p150.Fn14105
func Fn14105(*base.Module, int32, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p129.Fn14108
func Fn14108(*base.Module, int32) int32

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p31.Fn14127
func Fn14127(*base.Module, int32, int32)

//go:linkname Fn14159 github.com/syumai/phpwasm2go/p64.Fn14159
func Fn14159(*base.Module, int32, int32, int32) int32

//go:linkname Fn14394 github.com/syumai/phpwasm2go/p144.Fn14394
func Fn14394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14395 github.com/syumai/phpwasm2go/p144.Fn14395
func Fn14395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p33.Fn14471
func Fn14471(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14476 github.com/syumai/phpwasm2go/p10.Fn14476
func Fn14476(*base.Module, int32, int32, int32) int32

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p147.Fn14489
func Fn14489(*base.Module, int32, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p145.Fn14533
func Fn14533(*base.Module, int32, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p107.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p120.Fn14537
func Fn14537(*base.Module, int32, int32) int32

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p129.Fn14538
func Fn14538(*base.Module, int32, int32) int32

//go:linkname Fn14539 github.com/syumai/phpwasm2go/p132.Fn14539
func Fn14539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14540 github.com/syumai/phpwasm2go/p128.Fn14540
func Fn14540(*base.Module, int32, int32, int32) int32

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p144.Fn14541
func Fn14541(*base.Module, int32, int32)

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p88.Fn14542
func Fn14542(*base.Module, int32, int32, int32)

//go:linkname Fn14543 github.com/syumai/phpwasm2go/p146.Fn14543
func Fn14543(*base.Module, int32, int32)

//go:linkname Fn14544 github.com/syumai/phpwasm2go/p119.Fn14544
func Fn14544(*base.Module, int32, int32, int32)

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p143.Fn14545
func Fn14545(*base.Module, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p117.Fn14546
func Fn14546(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14729 github.com/syumai/phpwasm2go/p128.Fn14729
func Fn14729(*base.Module, int32, int32, int32) int32

//go:linkname Fn15997 github.com/syumai/phpwasm2go/p137.Fn15997
func Fn15997(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15999 github.com/syumai/phpwasm2go/p79.Fn15999
func Fn15999(*base.Module, int32, int32, int32)

//go:linkname Fn16000 github.com/syumai/phpwasm2go/p76.Fn16000
func Fn16000(*base.Module, int32, int32, int32)

//go:linkname Fn16001 github.com/syumai/phpwasm2go/p63.Fn16001
func Fn16001(*base.Module, int32, int32)

//go:linkname Fn16002 github.com/syumai/phpwasm2go/p99.Fn16002
func Fn16002(*base.Module, int32, int32)

//go:linkname Fn16003 github.com/syumai/phpwasm2go/p100.Fn16003
func Fn16003(*base.Module, int32, int32)

//go:linkname Fn16008 github.com/syumai/phpwasm2go/p79.Fn16008
func Fn16008(*base.Module, int32, int32, int32)

//go:linkname Fn16232 github.com/syumai/phpwasm2go/p149.Fn16232
func Fn16232(*base.Module, int32)

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p151.Fn16236
func Fn16236(*base.Module) int32

//go:linkname Fn16237 github.com/syumai/phpwasm2go/p150.Fn16237
func Fn16237(*base.Module, int32)

//go:linkname Fn16244 github.com/syumai/phpwasm2go/p84.Fn16244
func Fn16244(*base.Module, int32, int32, int32) int32

//go:linkname Fn16246 github.com/syumai/phpwasm2go/p124.Fn16246
func Fn16246(*base.Module, int32, int32, int32) int32

//go:linkname Fn16254 github.com/syumai/phpwasm2go/p150.Fn16254
func Fn16254(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21993 github.com/syumai/phpwasm2go/p144.Fn21993
func Fn21993(*base.Module, int32, int32, int32) int32

//go:linkname Fn22032 github.com/syumai/phpwasm2go/p134.Fn22032
func Fn22032(*base.Module, int32, int32) int32

//go:linkname Fn22599 github.com/syumai/phpwasm2go/p100.Fn22599
func Fn22599(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22706 github.com/syumai/phpwasm2go/p134.Fn22706
func Fn22706(*base.Module, int32, int32) int32

//go:linkname Fn22783 github.com/syumai/phpwasm2go/p126.Fn22783
func Fn22783(*base.Module, int32, int32) int32

//go:linkname Fn23010 github.com/syumai/phpwasm2go/p133.Fn23010
func Fn23010(*base.Module, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23032 github.com/syumai/phpwasm2go/p128.Fn23032
func Fn23032(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23050 github.com/syumai/phpwasm2go/p135.Fn23050
func Fn23050(*base.Module, int32) int32

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23442 github.com/syumai/phpwasm2go/p149.Fn23442
func Fn23442(*base.Module, int32, int32)

//go:linkname Fn23451 github.com/syumai/phpwasm2go/p138.Fn23451
func Fn23451(*base.Module, int32, int32, int32) int32

//go:linkname Fn23453 github.com/syumai/phpwasm2go/p118.Fn23453
func Fn23453(*base.Module, int32, int32, int32)

//go:linkname Fn23833 github.com/syumai/phpwasm2go/p148.Fn23833
func Fn23833(*base.Module, int32) int32

//go:linkname Fn23840 github.com/syumai/phpwasm2go/p150.Fn23840
func Fn23840(*base.Module, int32) int32

//go:linkname Fn23847 github.com/syumai/phpwasm2go/p150.Fn23847
func Fn23847(*base.Module, int32, int32)

//go:linkname Fn24999 github.com/syumai/phpwasm2go/p147.Fn24999
func Fn24999(*base.Module, int32, int32) int32

//go:linkname Fn25272 github.com/syumai/phpwasm2go/p151.Fn25272
func Fn25272(*base.Module, int32, int32) int32

//go:linkname Fn25310 github.com/syumai/phpwasm2go/p148.Fn25310
func Fn25310(*base.Module, int32, int32) int32

//go:linkname Fn25315 github.com/syumai/phpwasm2go/p134.Fn25315
func Fn25315(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25316 github.com/syumai/phpwasm2go/p123.Fn25316
func Fn25316(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25317 github.com/syumai/phpwasm2go/p116.Fn25317
func Fn25317(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25318 github.com/syumai/phpwasm2go/p136.Fn25318
func Fn25318(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25319 github.com/syumai/phpwasm2go/p140.Fn25319
func Fn25319(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25321 github.com/syumai/phpwasm2go/p126.Fn25321
func Fn25321(*base.Module, int32, int32, int32) int32

//go:linkname Fn25420 github.com/syumai/phpwasm2go/p150.Fn25420
func Fn25420(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26086 github.com/syumai/phpwasm2go/p150.Fn26086
func Fn26086(*base.Module, int32) int32

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26100 github.com/syumai/phpwasm2go/p149.Fn26100
func Fn26100(*base.Module, int32, int32) int32

//go:linkname Fn26103 github.com/syumai/phpwasm2go/p93.Fn26103
func Fn26103(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26165 github.com/syumai/phpwasm2go/p151.Fn26165
func Fn26165(*base.Module, int32) int32

//go:linkname Fn26237 github.com/syumai/phpwasm2go/p150.Fn26237
func Fn26237(*base.Module, int32, int32, int32)

//go:linkname Fn26245 github.com/syumai/phpwasm2go/p130.Fn26245
func Fn26245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26264 github.com/syumai/phpwasm2go/p145.Fn26264
func Fn26264(*base.Module, int32, int32, int32) int64

//go:linkname Fn26265 github.com/syumai/phpwasm2go/p144.Fn26265
func Fn26265(*base.Module, int32, int32) int64

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p143.Fn26272
func Fn26272(*base.Module, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p120.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p146.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p135.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26291 github.com/syumai/phpwasm2go/p72.Fn26291
func Fn26291(*base.Module, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26469 github.com/syumai/phpwasm2go/p138.Fn26469
func Fn26469(*base.Module, int32, int32) int32
