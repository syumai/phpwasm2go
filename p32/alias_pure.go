//go:build !arm64 && !amd64

package p32

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3406 github.com/syumai/phpwasm2go/p151.Fn3406
func Fn3406(*base.Module, int32)

//go:linkname Fn3421 github.com/syumai/phpwasm2go/p87.Fn3421
func Fn3421(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3423 github.com/syumai/phpwasm2go/p87.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int32

//go:linkname Fn3424 github.com/syumai/phpwasm2go/p149.Fn3424
func Fn3424(*base.Module, int32, int32, int32)

//go:linkname Fn3431 github.com/syumai/phpwasm2go/p141.Fn3431
func Fn3431(*base.Module, int32, int32) int32

//go:linkname Fn3448 github.com/syumai/phpwasm2go/p146.Fn3448
func Fn3448(*base.Module, int32, int32) int32

//go:linkname Fn3472 github.com/syumai/phpwasm2go/p60.Fn3472
func Fn3472(*base.Module, int32)

//go:linkname Fn3497 github.com/syumai/phpwasm2go/p96.Fn3497
func Fn3497(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3499 github.com/syumai/phpwasm2go/p45.Fn3499
func Fn3499(*base.Module, int32, int32) int32

//go:linkname Fn3500 github.com/syumai/phpwasm2go/p124.Fn3500
func Fn3500(*base.Module, int32, int32, int32) int32

//go:linkname Fn3501 github.com/syumai/phpwasm2go/p151.Fn3501
func Fn3501(*base.Module, int32, int32) int32

//go:linkname Fn3502 github.com/syumai/phpwasm2go/p57.Fn3502
func Fn3502(*base.Module, int32, int32) int32

//go:linkname Fn3503 github.com/syumai/phpwasm2go/p93.Fn3503
func Fn3503(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3504 github.com/syumai/phpwasm2go/p96.Fn3504
func Fn3504(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3505 github.com/syumai/phpwasm2go/p146.Fn3505
func Fn3505(*base.Module, int32, int32)

//go:linkname Fn3507 github.com/syumai/phpwasm2go/p123.Fn3507
func Fn3507(*base.Module, int32, int32, int32, int64, int64) int32

//go:linkname Fn3508 github.com/syumai/phpwasm2go/p144.Fn3508
func Fn3508(*base.Module, int32, int32) int32

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9229 github.com/syumai/phpwasm2go/p139.Fn9229
func Fn9229(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9262 github.com/syumai/phpwasm2go/p132.Fn9262
func Fn9262(*base.Module, int32) int32

//go:linkname Fn9263 github.com/syumai/phpwasm2go/p150.Fn9263
func Fn9263(*base.Module, int32) int32

//go:linkname Fn9265 github.com/syumai/phpwasm2go/p132.Fn9265
func Fn9265(*base.Module, int32, int32, int32) int32

//go:linkname Fn9266 github.com/syumai/phpwasm2go/p151.Fn9266
func Fn9266(*base.Module, int32, int32) int32

//go:linkname Fn9267 github.com/syumai/phpwasm2go/p150.Fn9267
func Fn9267(*base.Module, int32) int32

//go:linkname Fn9268 github.com/syumai/phpwasm2go/p150.Fn9268
func Fn9268(*base.Module, int32, int32, int32) int32

//go:linkname Fn9269 github.com/syumai/phpwasm2go/p150.Fn9269
func Fn9269(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9305 github.com/syumai/phpwasm2go/p150.Fn9305
func Fn9305(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9553 github.com/syumai/phpwasm2go/p139.Fn9553
func Fn9553(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p143.Fn9583
func Fn9583(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p145.Fn9584
func Fn9584(*base.Module, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9591 github.com/syumai/phpwasm2go/p148.Fn9591
func Fn9591(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p117.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11498 github.com/syumai/phpwasm2go/p96.Fn11498
func Fn11498(*base.Module, int32)

//go:linkname Fn11615 github.com/syumai/phpwasm2go/p148.Fn11615
func Fn11615(*base.Module, int32, int32) int32

//go:linkname Fn11731 github.com/syumai/phpwasm2go/p144.Fn11731
func Fn11731(*base.Module, int32, int32)

//go:linkname Fn11733 github.com/syumai/phpwasm2go/p145.Fn11733
func Fn11733(*base.Module, int32)

//go:linkname Fn11736 github.com/syumai/phpwasm2go/p150.Fn11736
func Fn11736(*base.Module, int32, int32) int32

//go:linkname Fn11738 github.com/syumai/phpwasm2go/p149.Fn11738
func Fn11738(*base.Module, int32, int32) int32

//go:linkname Fn11744 github.com/syumai/phpwasm2go/p34.Fn11744
func Fn11744(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11745 github.com/syumai/phpwasm2go/p150.Fn11745
func Fn11745(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11746 github.com/syumai/phpwasm2go/p151.Fn11746
func Fn11746(*base.Module) int32

//go:linkname Fn11970 github.com/syumai/phpwasm2go/p138.Fn11970
func Fn11970(*base.Module, int32, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12215 github.com/syumai/phpwasm2go/p109.Fn12215
func Fn12215(*base.Module, int32) int32

//go:linkname Fn12217 github.com/syumai/phpwasm2go/p132.Fn12217
func Fn12217(*base.Module, int32, int32)

//go:linkname Fn12224 github.com/syumai/phpwasm2go/p150.Fn12224
func Fn12224(*base.Module, int32, int32, int32) int32

//go:linkname Fn12227 github.com/syumai/phpwasm2go/p119.Fn12227
func Fn12227(*base.Module, int32, int32) int32

//go:linkname Fn12234 github.com/syumai/phpwasm2go/p151.Fn12234
func Fn12234(*base.Module, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p151.Fn12418
func Fn12418(*base.Module, int32, int32) int32

//go:linkname Fn12446 github.com/syumai/phpwasm2go/p116.Fn12446
func Fn12446(*base.Module, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p147.Fn12623
func Fn12623(*base.Module, int32, int32) int32

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p134.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12780 github.com/syumai/phpwasm2go/p127.Fn12780
func Fn12780(*base.Module, int32, int32, int32) int32

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p151.Fn12782
func Fn12782(*base.Module, int32, int32, int32) int32

//go:linkname Fn12797 github.com/syumai/phpwasm2go/p121.Fn12797
func Fn12797(*base.Module, int32) int32

//go:linkname Fn12802 github.com/syumai/phpwasm2go/p145.Fn12802
func Fn12802(*base.Module) int32

//go:linkname Fn12806 github.com/syumai/phpwasm2go/p151.Fn12806
func Fn12806(*base.Module, int32)

//go:linkname Fn12821 github.com/syumai/phpwasm2go/p149.Fn12821
func Fn12821(*base.Module, int32) int32

//go:linkname Fn12930 github.com/syumai/phpwasm2go/p97.Fn12930
func Fn12930(*base.Module, int32, int32)

//go:linkname Fn12933 github.com/syumai/phpwasm2go/p144.Fn12933
func Fn12933(*base.Module, int32, int32, int32)

//go:linkname Fn12934 github.com/syumai/phpwasm2go/p57.Fn12934
func Fn12934(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p136.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p100.Fn12936
func Fn12936(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12940 github.com/syumai/phpwasm2go/p144.Fn12940
func Fn12940(*base.Module, int32, int32) int32

//go:linkname Fn12945 github.com/syumai/phpwasm2go/p86.Fn12945
func Fn12945(*base.Module, int32, int32, int32)

//go:linkname Fn12953 github.com/syumai/phpwasm2go/p148.Fn12953
func Fn12953(*base.Module) int32

//go:linkname Fn12961 github.com/syumai/phpwasm2go/p136.Fn12961
func Fn12961(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12975 github.com/syumai/phpwasm2go/p126.Fn12975
func Fn12975(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p138.Fn12977
func Fn12977(*base.Module, int32, int32) int32

//go:linkname Fn12978 github.com/syumai/phpwasm2go/p86.Fn12978
func Fn12978(*base.Module, int32, int32) int32

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p128.Fn12979
func Fn12979(*base.Module, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p140.Fn12980
func Fn12980(*base.Module, int32, int32, int32) int32

//go:linkname Fn12981 github.com/syumai/phpwasm2go/p130.Fn12981
func Fn12981(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12984 github.com/syumai/phpwasm2go/p143.Fn12984
func Fn12984(*base.Module, int32, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p139.Fn12985
func Fn12985(*base.Module, int32, int32) int32

//go:linkname Fn12986 github.com/syumai/phpwasm2go/p137.Fn12986
func Fn12986(*base.Module, int32, int32) int32

//go:linkname Fn12987 github.com/syumai/phpwasm2go/p125.Fn12987
func Fn12987(*base.Module, int32, int32) int32

//go:linkname Fn12988 github.com/syumai/phpwasm2go/p49.Fn12988
func Fn12988(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12989 github.com/syumai/phpwasm2go/p126.Fn12989
func Fn12989(*base.Module, int32, int32) int32

//go:linkname Fn12990 github.com/syumai/phpwasm2go/p134.Fn12990
func Fn12990(*base.Module, int32, int32, int32) int32

//go:linkname Fn12991 github.com/syumai/phpwasm2go/p18.Fn12991
func Fn12991(*base.Module, int32, int32) int32

//go:linkname Fn12992 github.com/syumai/phpwasm2go/p18.Fn12992
func Fn12992(*base.Module, int32, int32) int32

//go:linkname Fn12993 github.com/syumai/phpwasm2go/p57.Fn12993
func Fn12993(*base.Module, int32, int32)

//go:linkname Fn12995 github.com/syumai/phpwasm2go/p148.Fn12995
func Fn12995(*base.Module, int32)

//go:linkname Fn13061 github.com/syumai/phpwasm2go/p144.Fn13061
func Fn13061(*base.Module, int32, int32, int32) int32

//go:linkname Fn13065 github.com/syumai/phpwasm2go/p125.Fn13065
func Fn13065(*base.Module, int32, int32) int32

//go:linkname Fn13066 github.com/syumai/phpwasm2go/p18.Fn13066
func Fn13066(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13067 github.com/syumai/phpwasm2go/p141.Fn13067
func Fn13067(*base.Module, int32) int32

//go:linkname Fn13070 github.com/syumai/phpwasm2go/p43.Fn13070
func Fn13070(*base.Module, int32, int32) int32

//go:linkname Fn13082 github.com/syumai/phpwasm2go/p95.Fn13082
func Fn13082(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13085 github.com/syumai/phpwasm2go/p148.Fn13085
func Fn13085(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13086 github.com/syumai/phpwasm2go/p45.Fn13086
func Fn13086(*base.Module, int32, int32) int32

//go:linkname Fn13087 github.com/syumai/phpwasm2go/p114.Fn13087
func Fn13087(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13088 github.com/syumai/phpwasm2go/p132.Fn13088
func Fn13088(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13096 github.com/syumai/phpwasm2go/p100.Fn13096
func Fn13096(*base.Module, int32) int32

//go:linkname Fn13100 github.com/syumai/phpwasm2go/p140.Fn13100
func Fn13100(*base.Module, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p136.Fn13948
func Fn13948(*base.Module, int32, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p150.Fn14109
func Fn14109(*base.Module, int32, int32, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p129.Fn14112
func Fn14112(*base.Module, int32) int32

//go:linkname Fn14131 github.com/syumai/phpwasm2go/p31.Fn14131
func Fn14131(*base.Module, int32, int32)

//go:linkname Fn14163 github.com/syumai/phpwasm2go/p64.Fn14163
func Fn14163(*base.Module, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14399 github.com/syumai/phpwasm2go/p144.Fn14399
func Fn14399(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14475 github.com/syumai/phpwasm2go/p33.Fn14475
func Fn14475(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14480 github.com/syumai/phpwasm2go/p10.Fn14480
func Fn14480(*base.Module, int32, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p147.Fn14493
func Fn14493(*base.Module, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p145.Fn14537
func Fn14537(*base.Module, int32, int32, int32) int32

//go:linkname Fn14540 github.com/syumai/phpwasm2go/p107.Fn14540
func Fn14540(*base.Module, int32, int32, int32) int32

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p120.Fn14541
func Fn14541(*base.Module, int32, int32) int32

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p129.Fn14542
func Fn14542(*base.Module, int32, int32) int32

//go:linkname Fn14543 github.com/syumai/phpwasm2go/p132.Fn14543
func Fn14543(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14544 github.com/syumai/phpwasm2go/p128.Fn14544
func Fn14544(*base.Module, int32, int32, int32) int32

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p144.Fn14545
func Fn14545(*base.Module, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p88.Fn14546
func Fn14546(*base.Module, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p146.Fn14547
func Fn14547(*base.Module, int32, int32)

//go:linkname Fn14548 github.com/syumai/phpwasm2go/p119.Fn14548
func Fn14548(*base.Module, int32, int32, int32)

//go:linkname Fn14549 github.com/syumai/phpwasm2go/p143.Fn14549
func Fn14549(*base.Module, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p117.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14733 github.com/syumai/phpwasm2go/p128.Fn14733
func Fn14733(*base.Module, int32, int32, int32) int32

//go:linkname Fn16001 github.com/syumai/phpwasm2go/p137.Fn16001
func Fn16001(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16003 github.com/syumai/phpwasm2go/p79.Fn16003
func Fn16003(*base.Module, int32, int32, int32)

//go:linkname Fn16004 github.com/syumai/phpwasm2go/p76.Fn16004
func Fn16004(*base.Module, int32, int32, int32)

//go:linkname Fn16005 github.com/syumai/phpwasm2go/p63.Fn16005
func Fn16005(*base.Module, int32, int32)

//go:linkname Fn16006 github.com/syumai/phpwasm2go/p99.Fn16006
func Fn16006(*base.Module, int32, int32)

//go:linkname Fn16007 github.com/syumai/phpwasm2go/p100.Fn16007
func Fn16007(*base.Module, int32, int32)

//go:linkname Fn16012 github.com/syumai/phpwasm2go/p79.Fn16012
func Fn16012(*base.Module, int32, int32, int32)

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p149.Fn16236
func Fn16236(*base.Module, int32)

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p151.Fn16240
func Fn16240(*base.Module) int32

//go:linkname Fn16241 github.com/syumai/phpwasm2go/p150.Fn16241
func Fn16241(*base.Module, int32)

//go:linkname Fn16248 github.com/syumai/phpwasm2go/p84.Fn16248
func Fn16248(*base.Module, int32, int32, int32) int32

//go:linkname Fn16250 github.com/syumai/phpwasm2go/p124.Fn16250
func Fn16250(*base.Module, int32, int32, int32) int32

//go:linkname Fn16258 github.com/syumai/phpwasm2go/p150.Fn16258
func Fn16258(*base.Module, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21997 github.com/syumai/phpwasm2go/p144.Fn21997
func Fn21997(*base.Module, int32, int32, int32) int32

//go:linkname Fn22036 github.com/syumai/phpwasm2go/p134.Fn22036
func Fn22036(*base.Module, int32, int32) int32

//go:linkname Fn22603 github.com/syumai/phpwasm2go/p100.Fn22603
func Fn22603(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22710 github.com/syumai/phpwasm2go/p134.Fn22710
func Fn22710(*base.Module, int32, int32) int32

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p133.Fn23014
func Fn23014(*base.Module, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23036 github.com/syumai/phpwasm2go/p128.Fn23036
func Fn23036(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23054 github.com/syumai/phpwasm2go/p135.Fn23054
func Fn23054(*base.Module, int32) int32

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23446 github.com/syumai/phpwasm2go/p149.Fn23446
func Fn23446(*base.Module, int32, int32)

//go:linkname Fn23455 github.com/syumai/phpwasm2go/p138.Fn23455
func Fn23455(*base.Module, int32, int32, int32) int32

//go:linkname Fn23457 github.com/syumai/phpwasm2go/p118.Fn23457
func Fn23457(*base.Module, int32, int32, int32)

//go:linkname Fn23837 github.com/syumai/phpwasm2go/p148.Fn23837
func Fn23837(*base.Module, int32) int32

//go:linkname Fn23844 github.com/syumai/phpwasm2go/p150.Fn23844
func Fn23844(*base.Module, int32) int32

//go:linkname Fn23851 github.com/syumai/phpwasm2go/p151.Fn23851
func Fn23851(*base.Module, int32, int32)

//go:linkname Fn25003 github.com/syumai/phpwasm2go/p147.Fn25003
func Fn25003(*base.Module, int32, int32) int32

//go:linkname Fn25276 github.com/syumai/phpwasm2go/p151.Fn25276
func Fn25276(*base.Module, int32, int32) int32

//go:linkname Fn25314 github.com/syumai/phpwasm2go/p148.Fn25314
func Fn25314(*base.Module, int32, int32) int32

//go:linkname Fn25319 github.com/syumai/phpwasm2go/p134.Fn25319
func Fn25319(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25320 github.com/syumai/phpwasm2go/p123.Fn25320
func Fn25320(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25321 github.com/syumai/phpwasm2go/p116.Fn25321
func Fn25321(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25322 github.com/syumai/phpwasm2go/p136.Fn25322
func Fn25322(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn25323 github.com/syumai/phpwasm2go/p140.Fn25323
func Fn25323(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25325 github.com/syumai/phpwasm2go/p126.Fn25325
func Fn25325(*base.Module, int32, int32, int32) int32

//go:linkname Fn25424 github.com/syumai/phpwasm2go/p150.Fn25424
func Fn25424(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p150.Fn26090
func Fn26090(*base.Module, int32) int32

//go:linkname Fn26095 github.com/syumai/phpwasm2go/p151.Fn26095
func Fn26095(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26104 github.com/syumai/phpwasm2go/p149.Fn26104
func Fn26104(*base.Module, int32, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p93.Fn26107
func Fn26107(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26241 github.com/syumai/phpwasm2go/p150.Fn26241
func Fn26241(*base.Module, int32, int32, int32)

//go:linkname Fn26249 github.com/syumai/phpwasm2go/p130.Fn26249
func Fn26249(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26268 github.com/syumai/phpwasm2go/p145.Fn26268
func Fn26268(*base.Module, int32, int32, int32) int64

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p144.Fn26269
func Fn26269(*base.Module, int32, int32) int64

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p143.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p135.Fn26282
func Fn26282(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p72.Fn26296
func Fn26296(*base.Module, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26474 github.com/syumai/phpwasm2go/p138.Fn26474
func Fn26474(*base.Module, int32, int32) int32
