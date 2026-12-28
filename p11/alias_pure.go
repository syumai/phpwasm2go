//go:build !arm64 && !amd64

package p11

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn6192 github.com/syumai/phpwasm2go/p107.Fn6192
func Fn6192(*base.Module, int32)

//go:linkname Fn6193 github.com/syumai/phpwasm2go/p141.Fn6193
func Fn6193(*base.Module, int32)

//go:linkname Fn6208 github.com/syumai/phpwasm2go/p143.Fn6208
func Fn6208(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6213 github.com/syumai/phpwasm2go/p124.Fn6213
func Fn6213(*base.Module)

//go:linkname Fn6274 github.com/syumai/phpwasm2go/p147.Fn6274
func Fn6274(*base.Module, int32) int32

//go:linkname Fn6285 github.com/syumai/phpwasm2go/p133.Fn6285
func Fn6285(*base.Module, int32, int32, int32)

//go:linkname Fn6289 github.com/syumai/phpwasm2go/p71.Fn6289
func Fn6289(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9304 github.com/syumai/phpwasm2go/p150.Fn9304
func Fn9304(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9342 github.com/syumai/phpwasm2go/p126.Fn9342
func Fn9342(*base.Module, int32, int32, int32) int32

//go:linkname Fn9348 github.com/syumai/phpwasm2go/p147.Fn9348
func Fn9348(*base.Module, int32, int32)

//go:linkname Fn9349 github.com/syumai/phpwasm2go/p101.Fn9349
func Fn9349(*base.Module, int32) int32

//go:linkname Fn9350 github.com/syumai/phpwasm2go/p143.Fn9350
func Fn9350(*base.Module, int32)

//go:linkname Fn9377 github.com/syumai/phpwasm2go/p139.Fn9377
func Fn9377(*base.Module, int32) int32

//go:linkname Fn9428 github.com/syumai/phpwasm2go/p85.Fn9428
func Fn9428(*base.Module, int32, int32) int32

//go:linkname Fn9434 github.com/syumai/phpwasm2go/p117.Fn9434
func Fn9434(*base.Module, int32, int32, int32) int32

//go:linkname Fn9436 github.com/syumai/phpwasm2go/p146.Fn9436
func Fn9436(*base.Module, int32) int32

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p144.Fn9438
func Fn9438(*base.Module, int32, int32, int32) int32

//go:linkname Fn9440 github.com/syumai/phpwasm2go/p149.Fn9440
func Fn9440(*base.Module, int32) int32

//go:linkname Fn9447 github.com/syumai/phpwasm2go/p101.Fn9447
func Fn9447(*base.Module, int32, int32, int32) int32

//go:linkname Fn9453 github.com/syumai/phpwasm2go/p78.Fn9453
func Fn9453(*base.Module, int32, int32) int32

//go:linkname Fn9454 github.com/syumai/phpwasm2go/p108.Fn9454
func Fn9454(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9534 github.com/syumai/phpwasm2go/p150.Fn9534
func Fn9534(*base.Module)

//go:linkname Fn9557 github.com/syumai/phpwasm2go/p138.Fn9557
func Fn9557(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9577 github.com/syumai/phpwasm2go/p141.Fn9577
func Fn9577(*base.Module, int32, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p143.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9603 github.com/syumai/phpwasm2go/p143.Fn9603
func Fn9603(*base.Module, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p141.Fn9663
func Fn9663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p115.Fn11475
func Fn11475(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11493 github.com/syumai/phpwasm2go/p104.Fn11493
func Fn11493(*base.Module, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p96.Fn11497
func Fn11497(*base.Module, int32)

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p123.Fn11997
func Fn11997(*base.Module, int32, int32) int32

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p31.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14002 github.com/syumai/phpwasm2go/p116.Fn14002
func Fn14002(*base.Module, int32) int32

//go:linkname Fn14072 github.com/syumai/phpwasm2go/p147.Fn14072
func Fn14072(*base.Module, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p140.Fn14112
func Fn14112(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p118.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p144.Fn14124
func Fn14124(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p140.Fn14127
func Fn14127(*base.Module, int32, int32, int32)

//go:linkname Fn14128 github.com/syumai/phpwasm2go/p77.Fn14128
func Fn14128(*base.Module, int32, int32, int32)

//go:linkname Fn14147 github.com/syumai/phpwasm2go/p141.Fn14147
func Fn14147(*base.Module, int32, int32) int32

//go:linkname Fn14148 github.com/syumai/phpwasm2go/p91.Fn14148
func Fn14148(*base.Module, int32, int32) int32

//go:linkname Fn14185 github.com/syumai/phpwasm2go/p136.Fn14185
func Fn14185(*base.Module, int32, int32)

//go:linkname Fn14265 github.com/syumai/phpwasm2go/p137.Fn14265
func Fn14265(*base.Module, int32, int32)

//go:linkname Fn14397 github.com/syumai/phpwasm2go/p144.Fn14397
func Fn14397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14470 github.com/syumai/phpwasm2go/p127.Fn14470
func Fn14470(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14507 github.com/syumai/phpwasm2go/p134.Fn14507
func Fn14507(*base.Module, int32, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p128.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p118.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p130.Fn14530
func Fn14530(*base.Module, int32, int32, int32)

//go:linkname Fn14535 github.com/syumai/phpwasm2go/p146.Fn14535
func Fn14535(*base.Module, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p145.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p146.Fn14546
func Fn14546(*base.Module, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p15.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14572 github.com/syumai/phpwasm2go/p106.Fn14572
func Fn14572(*base.Module, int32, int32, int32) int32

//go:linkname Fn14594 github.com/syumai/phpwasm2go/p145.Fn14594
func Fn14594(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14599 github.com/syumai/phpwasm2go/p148.Fn14599
func Fn14599(*base.Module, int32, int32)

//go:linkname Fn14608 github.com/syumai/phpwasm2go/p30.Fn14608
func Fn14608(*base.Module, int32)

//go:linkname Fn14612 github.com/syumai/phpwasm2go/p66.Fn14612
func Fn14612(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14615 github.com/syumai/phpwasm2go/p149.Fn14615
func Fn14615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14622 github.com/syumai/phpwasm2go/p141.Fn14622
func Fn14622(*base.Module, int32, int32, int32)

//go:linkname Fn14627 github.com/syumai/phpwasm2go/p115.Fn14627
func Fn14627(*base.Module, int32, int32, int32) int32

//go:linkname Fn14631 github.com/syumai/phpwasm2go/p103.Fn14631
func Fn14631(*base.Module, int32) int32

//go:linkname Fn14637 github.com/syumai/phpwasm2go/p127.Fn14637
func Fn14637(*base.Module, int32, int32)

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p82.Fn14638
func Fn14638(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14640 github.com/syumai/phpwasm2go/p120.Fn14640
func Fn14640(*base.Module, int32, int32) int32

//go:linkname Fn14676 github.com/syumai/phpwasm2go/p131.Fn14676
func Fn14676(*base.Module, int32, int32, int32)

//go:linkname Fn14678 github.com/syumai/phpwasm2go/p86.Fn14678
func Fn14678(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14703 github.com/syumai/phpwasm2go/p121.Fn14703
func Fn14703(*base.Module, int32, int32, int32) int32

//go:linkname Fn14724 github.com/syumai/phpwasm2go/p39.Fn14724
func Fn14724(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14761 github.com/syumai/phpwasm2go/p139.Fn14761
func Fn14761(*base.Module, int32, int32, int32)

//go:linkname Fn14762 github.com/syumai/phpwasm2go/p104.Fn14762
func Fn14762(*base.Module, int32, int32, int32) int32

//go:linkname Fn14763 github.com/syumai/phpwasm2go/p22.Fn14763
func Fn14763(*base.Module, int32, int32, int32)

//go:linkname Fn14765 github.com/syumai/phpwasm2go/p60.Fn14765
func Fn14765(*base.Module, int32) int32

//go:linkname Fn14766 github.com/syumai/phpwasm2go/p151.Fn14766
func Fn14766(*base.Module, int32) int32

//go:linkname Fn14767 github.com/syumai/phpwasm2go/p54.Fn14767
func Fn14767(*base.Module, int32, int64, int64) int32

//go:linkname Fn14768 github.com/syumai/phpwasm2go/p50.Fn14768
func Fn14768(*base.Module, int32, int64) int32

//go:linkname Fn14769 github.com/syumai/phpwasm2go/p64.Fn14769
func Fn14769(*base.Module, int32, int64, int64) int32

//go:linkname Fn14770 github.com/syumai/phpwasm2go/p130.Fn14770
func Fn14770(*base.Module, int32, int32)

//go:linkname Fn14771 github.com/syumai/phpwasm2go/p42.Fn14771
func Fn14771(*base.Module, int32, int32)

//go:linkname Fn14772 github.com/syumai/phpwasm2go/p107.Fn14772
func Fn14772(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14773 github.com/syumai/phpwasm2go/p101.Fn14773
func Fn14773(*base.Module, int32, int32)

//go:linkname Fn14783 github.com/syumai/phpwasm2go/p62.Fn14783
func Fn14783(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14793 github.com/syumai/phpwasm2go/p99.Fn14793
func Fn14793(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14795 github.com/syumai/phpwasm2go/p47.Fn14795
func Fn14795(*base.Module, int32, int32) int64

//go:linkname Fn14798 github.com/syumai/phpwasm2go/p126.Fn14798
func Fn14798(*base.Module, int32, int32, int32) int32

//go:linkname Fn14799 github.com/syumai/phpwasm2go/p99.Fn14799
func Fn14799(*base.Module, int32, int32, int32)

//go:linkname Fn14800 github.com/syumai/phpwasm2go/p47.Fn14800
func Fn14800(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14801 github.com/syumai/phpwasm2go/p129.Fn14801
func Fn14801(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14803 github.com/syumai/phpwasm2go/p71.Fn14803
func Fn14803(*base.Module, int32, int32, int32, int32, int64)

//go:linkname Fn14804 github.com/syumai/phpwasm2go/p67.Fn14804
func Fn14804(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14806 github.com/syumai/phpwasm2go/p141.Fn14806
func Fn14806(*base.Module, int32, int32, int32)

//go:linkname Fn24171 github.com/syumai/phpwasm2go/p51.Fn24171
func Fn24171(*base.Module, int32, int32) float64

//go:linkname Fn24175 github.com/syumai/phpwasm2go/p76.Fn24175
func Fn24175(*base.Module, int32, int32, int32, int32, int32, float64, int32) float64

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26144 github.com/syumai/phpwasm2go/p110.Fn26144
func Fn26144(*base.Module, int64, int32) int32

//go:linkname Fn26145 github.com/syumai/phpwasm2go/p148.Fn26145
func Fn26145(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26149 github.com/syumai/phpwasm2go/p108.Fn26149
func Fn26149(*base.Module, int32) int64

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p120.Fn26272
func Fn26272(*base.Module, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p72.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
