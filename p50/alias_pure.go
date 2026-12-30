//go:build !arm64 && !amd64

package p50

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn89 github.com/syumai/phpwasm2go/p137.Fn89
func Fn89(*base.Module, int32)

//go:linkname Fn339 github.com/syumai/phpwasm2go/p134.Fn339
func Fn339(*base.Module, int32, int32)

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn700 github.com/syumai/phpwasm2go/p143.Fn700
func Fn700(*base.Module, int32, int32, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn717 github.com/syumai/phpwasm2go/p140.Fn717
func Fn717(*base.Module, int32, int32, int32) int32

//go:linkname Fn867 github.com/syumai/phpwasm2go/p109.Fn867
func Fn867(*base.Module, int32, int32) int32

//go:linkname Fn874 github.com/syumai/phpwasm2go/p111.Fn874
func Fn874(*base.Module, int32, int32) int32

//go:linkname Fn875 github.com/syumai/phpwasm2go/p110.Fn875
func Fn875(*base.Module, int32, int32, int32, int32)

//go:linkname Fn928 github.com/syumai/phpwasm2go/p82.Fn928
func Fn928(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1385 github.com/syumai/phpwasm2go/p140.Fn1385
func Fn1385(*base.Module, int32)

//go:linkname Fn1386 github.com/syumai/phpwasm2go/p135.Fn1386
func Fn1386(*base.Module, int32, int32)

//go:linkname Fn1387 github.com/syumai/phpwasm2go/p128.Fn1387
func Fn1387(*base.Module, int32, int32, int32)

//go:linkname Fn1655 github.com/syumai/phpwasm2go/p99.Fn1655
func Fn1655(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1656 github.com/syumai/phpwasm2go/p70.Fn1656
func Fn1656(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3113 github.com/syumai/phpwasm2go/p113.Fn3113
func Fn3113(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3174 github.com/syumai/phpwasm2go/p81.Fn3174
func Fn3174(*base.Module, int32, int32) int32

//go:linkname Fn3214 github.com/syumai/phpwasm2go/p73.Fn3214
func Fn3214(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4449 github.com/syumai/phpwasm2go/p117.Fn4449
func Fn4449(*base.Module, int32, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4529 github.com/syumai/phpwasm2go/p143.Fn4529
func Fn4529(*base.Module, int32, int32)

//go:linkname Fn4553 github.com/syumai/phpwasm2go/p136.Fn4553
func Fn4553(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p123.Fn4554
func Fn4554(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4567 github.com/syumai/phpwasm2go/p143.Fn4567
func Fn4567(*base.Module, int32)

//go:linkname Fn4569 github.com/syumai/phpwasm2go/p137.Fn4569
func Fn4569(*base.Module, int32)

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4605 github.com/syumai/phpwasm2go/p99.Fn4605
func Fn4605(*base.Module, int32, int32, int32) int32

//go:linkname Fn4607 github.com/syumai/phpwasm2go/p102.Fn4607
func Fn4607(*base.Module, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p91.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4685 github.com/syumai/phpwasm2go/p93.Fn4685
func Fn4685(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4721 github.com/syumai/phpwasm2go/p121.Fn4721
func Fn4721(*base.Module, int32) int32

//go:linkname Fn4722 github.com/syumai/phpwasm2go/p131.Fn4722
func Fn4722(*base.Module, float64) int32

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4823 github.com/syumai/phpwasm2go/p119.Fn4823
func Fn4823(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5007 github.com/syumai/phpwasm2go/p131.Fn5007
func Fn5007(*base.Module) int32

//go:linkname Fn5011 github.com/syumai/phpwasm2go/p131.Fn5011
func Fn5011(*base.Module) int32

//go:linkname Fn5022 github.com/syumai/phpwasm2go/p131.Fn5022
func Fn5022(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p58.Fn5035
func Fn5035(*base.Module, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p137.Fn5043
func Fn5043(*base.Module, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p136.Fn5044
func Fn5044(*base.Module, int32, int32) int32

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p128.Fn5067
func Fn5067(*base.Module, int32, int32, int32) int32

//go:linkname Fn5077 github.com/syumai/phpwasm2go/p139.Fn5077
func Fn5077(*base.Module, int32, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5203 github.com/syumai/phpwasm2go/p62.Fn5203
func Fn5203(*base.Module, int32, int32) int32

//go:linkname Fn5204 github.com/syumai/phpwasm2go/p125.Fn5204
func Fn5204(*base.Module, int32)

//go:linkname Fn5212 github.com/syumai/phpwasm2go/p111.Fn5212
func Fn5212(*base.Module, int32, int32) int32

//go:linkname Fn5217 github.com/syumai/phpwasm2go/p38.Fn5217
func Fn5217(*base.Module, int32) int32

//go:linkname Fn6424 github.com/syumai/phpwasm2go/p142.Fn6424
func Fn6424(*base.Module, int32, int32)

//go:linkname Fn6431 github.com/syumai/phpwasm2go/p129.Fn6431
func Fn6431(*base.Module, int32, int32, int32) int32

//go:linkname Fn6434 github.com/syumai/phpwasm2go/p140.Fn6434
func Fn6434(*base.Module, int32)

//go:linkname Fn6435 github.com/syumai/phpwasm2go/p142.Fn6435
func Fn6435(*base.Module, int32, int32, int32)

//go:linkname Fn6436 github.com/syumai/phpwasm2go/p142.Fn6436
func Fn6436(*base.Module, int32) int32

//go:linkname Fn6564 github.com/syumai/phpwasm2go/p95.Fn6564
func Fn6564(*base.Module, int32, int32, int32) int32

//go:linkname Fn6604 github.com/syumai/phpwasm2go/p140.Fn6604
func Fn6604(*base.Module, int32) int32

//go:linkname Fn6629 github.com/syumai/phpwasm2go/p143.Fn6629
func Fn6629(*base.Module, int32)

//go:linkname Fn6637 github.com/syumai/phpwasm2go/p98.Fn6637
func Fn6637(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6664 github.com/syumai/phpwasm2go/p116.Fn6664
func Fn6664(*base.Module, int32, int32) int32

//go:linkname Fn6670 github.com/syumai/phpwasm2go/p136.Fn6670
func Fn6670(*base.Module, int32, int32, int32)

//go:linkname Fn6680 github.com/syumai/phpwasm2go/p98.Fn6680
func Fn6680(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6682 github.com/syumai/phpwasm2go/p104.Fn6682
func Fn6682(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6916 github.com/syumai/phpwasm2go/p108.Fn6916
func Fn6916(*base.Module, int32, int32, int32) int32

//go:linkname Fn6920 github.com/syumai/phpwasm2go/p69.Fn6920
func Fn6920(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8068 github.com/syumai/phpwasm2go/p141.Fn8068
func Fn8068(*base.Module, int32)

//go:linkname Fn8069 github.com/syumai/phpwasm2go/p140.Fn8069
func Fn8069(*base.Module, int32)

//go:linkname Fn8071 github.com/syumai/phpwasm2go/p131.Fn8071
func Fn8071(*base.Module, int32) int32

//go:linkname Fn8072 github.com/syumai/phpwasm2go/p133.Fn8072
func Fn8072(*base.Module, int32, int32) int32

//go:linkname Fn8084 github.com/syumai/phpwasm2go/p129.Fn8084
func Fn8084(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8085 github.com/syumai/phpwasm2go/p136.Fn8085
func Fn8085(*base.Module, int32, int32) int32

//go:linkname Fn8090 github.com/syumai/phpwasm2go/p126.Fn8090
func Fn8090(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8091 github.com/syumai/phpwasm2go/p129.Fn8091
func Fn8091(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8092 github.com/syumai/phpwasm2go/p134.Fn8092
func Fn8092(*base.Module, int32, int32, int32) int32

//go:linkname Fn8451 github.com/syumai/phpwasm2go/p143.Fn8451
func Fn8451(*base.Module) int32

//go:linkname Fn8452 github.com/syumai/phpwasm2go/p142.Fn8452
func Fn8452(*base.Module, int32)

//go:linkname Fn8453 github.com/syumai/phpwasm2go/p143.Fn8453
func Fn8453(*base.Module, int32, int32, int32) int32

//go:linkname Fn8459 github.com/syumai/phpwasm2go/p79.Fn8459
func Fn8459(*base.Module, int32, int32, int32) int32

//go:linkname Fn8464 github.com/syumai/phpwasm2go/p128.Fn8464
func Fn8464(*base.Module, int32, int32, int32) int32

//go:linkname Fn10047 github.com/syumai/phpwasm2go/p135.Fn10047
func Fn10047(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10050 github.com/syumai/phpwasm2go/p114.Fn10050
func Fn10050(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10054 github.com/syumai/phpwasm2go/p118.Fn10054
func Fn10054(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10058 github.com/syumai/phpwasm2go/p118.Fn10058
func Fn10058(*base.Module, int32, int32, int32)

//go:linkname Fn10132 github.com/syumai/phpwasm2go/p128.Fn10132
func Fn10132(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10133 github.com/syumai/phpwasm2go/p111.Fn10133
func Fn10133(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11755 github.com/syumai/phpwasm2go/p25.Fn11755
func Fn11755(*base.Module)

//go:linkname Fn11756 github.com/syumai/phpwasm2go/p25.Fn11756
func Fn11756(*base.Module, int32, int32, int32)

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p25.Fn11757
func Fn11757(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11759 github.com/syumai/phpwasm2go/p25.Fn11759
func Fn11759(*base.Module, int32, int32, int32) int32

//go:linkname Fn11763 github.com/syumai/phpwasm2go/p141.Fn11763
func Fn11763(*base.Module, int32, int32, int32)

//go:linkname Fn11765 github.com/syumai/phpwasm2go/p140.Fn11765
func Fn11765(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12258 github.com/syumai/phpwasm2go/p66.Fn12258
func Fn12258(*base.Module, int32, int32)

//go:linkname Fn12283 github.com/syumai/phpwasm2go/p120.Fn12283
func Fn12283(*base.Module, int32)

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p142.Fn12414
func Fn12414(*base.Module, int32, int32, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p132.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p86.Fn12454
func Fn12454(*base.Module, int32, int32) int32

//go:linkname Fn12468 github.com/syumai/phpwasm2go/p60.Fn12468
func Fn12468(*base.Module, int32, int32, int32) int32

//go:linkname Fn12568 github.com/syumai/phpwasm2go/p100.Fn12568
func Fn12568(*base.Module, int32) int32

//go:linkname Fn12605 github.com/syumai/phpwasm2go/p66.Fn12605
func Fn12605(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12606 github.com/syumai/phpwasm2go/p114.Fn12606
func Fn12606(*base.Module, int32, int32, int32)

//go:linkname Fn12646 github.com/syumai/phpwasm2go/p95.Fn12646
func Fn12646(*base.Module, int32) int32

//go:linkname Fn12700 github.com/syumai/phpwasm2go/p127.Fn12700
func Fn12700(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p121.Fn12834
func Fn12834(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p123.Fn12836
func Fn12836(*base.Module, int32, int32, int32)

//go:linkname Fn12913 github.com/syumai/phpwasm2go/p95.Fn12913
func Fn12913(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12918 github.com/syumai/phpwasm2go/p62.Fn12918
func Fn12918(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p124.Fn12982
func Fn12982(*base.Module, int32, int32, int32)

//go:linkname Fn13087 github.com/syumai/phpwasm2go/p78.Fn13087
func Fn13087(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14908 github.com/syumai/phpwasm2go/p136.Fn14908
func Fn14908(*base.Module, int32, int32, int32)

//go:linkname Fn14909 github.com/syumai/phpwasm2go/p44.Fn14909
func Fn14909(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p139.Fn14910
func Fn14910(*base.Module, int32, int32, int32) int32

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14967 github.com/syumai/phpwasm2go/p143.Fn14967
func Fn14967(*base.Module, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14969 github.com/syumai/phpwasm2go/p110.Fn14969
func Fn14969(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15032 github.com/syumai/phpwasm2go/p84.Fn15032
func Fn15032(*base.Module, int32, int32)

//go:linkname Fn15033 github.com/syumai/phpwasm2go/p117.Fn15033
func Fn15033(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p135.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16525 github.com/syumai/phpwasm2go/p133.Fn16525
func Fn16525(*base.Module, int32, int32) int32

//go:linkname Fn16532 github.com/syumai/phpwasm2go/p141.Fn16532
func Fn16532(*base.Module, int32, int32) int32

//go:linkname Fn16533 github.com/syumai/phpwasm2go/p141.Fn16533
func Fn16533(*base.Module, int32)

//go:linkname Fn16645 github.com/syumai/phpwasm2go/p113.Fn16645
func Fn16645(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16707 github.com/syumai/phpwasm2go/p65.Fn16707
func Fn16707(*base.Module, int32, int32, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17130 github.com/syumai/phpwasm2go/p128.Fn17130
func Fn17130(*base.Module, int32, int32) int32

//go:linkname Fn17177 github.com/syumai/phpwasm2go/p139.Fn17177
func Fn17177(*base.Module, int32)

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17190 github.com/syumai/phpwasm2go/p130.Fn17190
func Fn17190(*base.Module, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17206 github.com/syumai/phpwasm2go/p142.Fn17206
func Fn17206(*base.Module, int32, int32, int32) int32

//go:linkname Fn17211 github.com/syumai/phpwasm2go/p128.Fn17211
func Fn17211(*base.Module, int32, int32) int32

//go:linkname Fn17232 github.com/syumai/phpwasm2go/p137.Fn17232
func Fn17232(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p128.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17523 github.com/syumai/phpwasm2go/p140.Fn17523
func Fn17523(*base.Module) int32

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17527 github.com/syumai/phpwasm2go/p4.Fn17527
func Fn17527(*base.Module, int32) int32

//go:linkname Fn17529 github.com/syumai/phpwasm2go/p4.Fn17529
func Fn17529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p141.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17532 github.com/syumai/phpwasm2go/p123.Fn17532
func Fn17532(*base.Module, int32, int32) int32

//go:linkname Fn17544 github.com/syumai/phpwasm2go/p4.Fn17544
func Fn17544(*base.Module, int32, int32)

//go:linkname Fn17546 github.com/syumai/phpwasm2go/p121.Fn17546
func Fn17546(*base.Module, int32) int32

//go:linkname Fn17659 github.com/syumai/phpwasm2go/p98.Fn17659
func Fn17659(*base.Module, int32, int32) int32

//go:linkname Fn17700 github.com/syumai/phpwasm2go/p137.Fn17700
func Fn17700(*base.Module, int32, int32)

//go:linkname Fn17852 github.com/syumai/phpwasm2go/p143.Fn17852
func Fn17852(*base.Module, int32) int32

//go:linkname Fn17855 github.com/syumai/phpwasm2go/p130.Fn17855
func Fn17855(*base.Module, int32) int32

//go:linkname Fn18191 github.com/syumai/phpwasm2go/p123.Fn18191
func Fn18191(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18197 github.com/syumai/phpwasm2go/p142.Fn18197
func Fn18197(*base.Module, int32)

//go:linkname Fn18203 github.com/syumai/phpwasm2go/p142.Fn18203
func Fn18203(*base.Module, int32, int32)

//go:linkname Fn18204 github.com/syumai/phpwasm2go/p142.Fn18204
func Fn18204(*base.Module, int32, int32, int32)

//go:linkname Fn18283 github.com/syumai/phpwasm2go/p107.Fn18283
func Fn18283(*base.Module, int32, int32, int32) int32

//go:linkname Fn18458 github.com/syumai/phpwasm2go/p142.Fn18458
func Fn18458(*base.Module, int32) int32

//go:linkname Fn18468 github.com/syumai/phpwasm2go/p76.Fn18468
func Fn18468(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18516 github.com/syumai/phpwasm2go/p95.Fn18516
func Fn18516(*base.Module, int32, int32, int32) int32

//go:linkname Fn18522 github.com/syumai/phpwasm2go/p132.Fn18522
func Fn18522(*base.Module, int32, int32, int32)

//go:linkname Fn18547 github.com/syumai/phpwasm2go/p110.Fn18547
func Fn18547(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19113 github.com/syumai/phpwasm2go/p106.Fn19113
func Fn19113(*base.Module, int32, int32, int32)

//go:linkname Fn19114 github.com/syumai/phpwasm2go/p83.Fn19114
func Fn19114(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19251 github.com/syumai/phpwasm2go/p119.Fn19251
func Fn19251(*base.Module, int32, int32) int32

//go:linkname Fn19254 github.com/syumai/phpwasm2go/p138.Fn19254
func Fn19254(*base.Module, int32)

//go:linkname Fn19304 github.com/syumai/phpwasm2go/p98.Fn19304
func Fn19304(*base.Module, int32, int32)

//go:linkname Fn19961 github.com/syumai/phpwasm2go/p135.Fn19961
func Fn19961(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19987 github.com/syumai/phpwasm2go/p133.Fn19987
func Fn19987(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19989 github.com/syumai/phpwasm2go/p55.Fn19989
func Fn19989(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20513 github.com/syumai/phpwasm2go/p128.Fn20513
func Fn20513(*base.Module, int32) int32

//go:linkname Fn20773 github.com/syumai/phpwasm2go/p109.Fn20773
func Fn20773(*base.Module, int32, int32, int32) int32

//go:linkname Fn20877 github.com/syumai/phpwasm2go/p123.Fn20877
func Fn20877(*base.Module, int32, int32) int32

//go:linkname Fn20956 github.com/syumai/phpwasm2go/p91.Fn20956
func Fn20956(*base.Module, int32, int32, int32)

//go:linkname Fn20959 github.com/syumai/phpwasm2go/p110.Fn20959
func Fn20959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21029 github.com/syumai/phpwasm2go/p142.Fn21029
func Fn21029(*base.Module, int32, int32, int32) int32

//go:linkname Fn21156 github.com/syumai/phpwasm2go/p88.Fn21156
func Fn21156(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21251 github.com/syumai/phpwasm2go/p132.Fn21251
func Fn21251(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21252 github.com/syumai/phpwasm2go/p111.Fn21252
func Fn21252(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21859 github.com/syumai/phpwasm2go/p142.Fn21859
func Fn21859(*base.Module) int32

//go:linkname Fn21860 github.com/syumai/phpwasm2go/p139.Fn21860
func Fn21860(*base.Module, int32) int32

//go:linkname Fn21898 github.com/syumai/phpwasm2go/p133.Fn21898
func Fn21898(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22262 github.com/syumai/phpwasm2go/p94.Fn22262
func Fn22262(*base.Module, int32, int32, int32)

//go:linkname Fn24281 github.com/syumai/phpwasm2go/p35.Fn24281
func Fn24281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24344 github.com/syumai/phpwasm2go/p142.Fn24344
func Fn24344(*base.Module, int32, int32)

//go:linkname Fn24442 github.com/syumai/phpwasm2go/p137.Fn24442
func Fn24442(*base.Module, int32) int32

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24555 github.com/syumai/phpwasm2go/p105.Fn24555
func Fn24555(*base.Module, int32, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24560 github.com/syumai/phpwasm2go/p142.Fn24560
func Fn24560(*base.Module, int32, int32) int32

//go:linkname Fn24564 github.com/syumai/phpwasm2go/p68.Fn24564
func Fn24564(*base.Module, int32, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
