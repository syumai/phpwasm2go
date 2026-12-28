//go:build !arm64 && !amd64

package p22

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn6203 github.com/syumai/phpwasm2go/p146.Fn6203
func Fn6203(*base.Module, int32)

//go:linkname Fn6221 github.com/syumai/phpwasm2go/p124.Fn6221
func Fn6221(*base.Module, int32, int32, int32) int32

//go:linkname Fn6257 github.com/syumai/phpwasm2go/p129.Fn6257
func Fn6257(*base.Module, int32, int32, int32) int32

//go:linkname Fn6260 github.com/syumai/phpwasm2go/p71.Fn6260
func Fn6260(*base.Module, int32, int32) int32

//go:linkname Fn6264 github.com/syumai/phpwasm2go/p136.Fn6264
func Fn6264(*base.Module, int32, int32) int32

//go:linkname Fn6269 github.com/syumai/phpwasm2go/p141.Fn6269
func Fn6269(*base.Module, int32, int32, int32) int32

//go:linkname Fn6273 github.com/syumai/phpwasm2go/p70.Fn6273
func Fn6273(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6285 github.com/syumai/phpwasm2go/p133.Fn6285
func Fn6285(*base.Module, int32, int32, int32)

//go:linkname Fn6287 github.com/syumai/phpwasm2go/p144.Fn6287
func Fn6287(*base.Module, int32, int32, int32) int32

//go:linkname Fn6291 github.com/syumai/phpwasm2go/p74.Fn6291
func Fn6291(*base.Module, int32, int32, int32) int32

//go:linkname Fn6293 github.com/syumai/phpwasm2go/p46.Fn6293
func Fn6293(*base.Module, int32, int32) int32

//go:linkname Fn7694 github.com/syumai/phpwasm2go/p145.Fn7694
func Fn7694(*base.Module, int32, int32, int32) int32

//go:linkname Fn7952 github.com/syumai/phpwasm2go/p145.Fn7952
func Fn7952(*base.Module, int32, int32)

//go:linkname Fn8407 github.com/syumai/phpwasm2go/p135.Fn8407
func Fn8407(*base.Module, int32) int32

//go:linkname Fn8412 github.com/syumai/phpwasm2go/p152.Fn8412
func Fn8412(*base.Module, int32) int32

//go:linkname Fn8413 github.com/syumai/phpwasm2go/p149.Fn8413
func Fn8413(*base.Module, int32, int32)

//go:linkname Fn8414 github.com/syumai/phpwasm2go/p130.Fn8414
func Fn8414(*base.Module, int32, int32) int32

//go:linkname Fn8415 github.com/syumai/phpwasm2go/p113.Fn8415
func Fn8415(*base.Module, int32, int32) int32

//go:linkname Fn8422 github.com/syumai/phpwasm2go/p149.Fn8422
func Fn8422(*base.Module, int32, int32, int32)

//go:linkname Fn8430 github.com/syumai/phpwasm2go/p143.Fn8430
func Fn8430(*base.Module) int32

//go:linkname Fn8431 github.com/syumai/phpwasm2go/p148.Fn8431
func Fn8431(*base.Module, int32)

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9342 github.com/syumai/phpwasm2go/p126.Fn9342
func Fn9342(*base.Module, int32, int32, int32) int32

//go:linkname Fn9345 github.com/syumai/phpwasm2go/p149.Fn9345
func Fn9345(*base.Module, int32)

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

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p144.Fn9438
func Fn9438(*base.Module, int32, int32, int32) int32

//go:linkname Fn9445 github.com/syumai/phpwasm2go/p152.Fn9445
func Fn9445(*base.Module, int32) int32

//go:linkname Fn9447 github.com/syumai/phpwasm2go/p101.Fn9447
func Fn9447(*base.Module, int32, int32, int32) int32

//go:linkname Fn9454 github.com/syumai/phpwasm2go/p108.Fn9454
func Fn9454(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9468 github.com/syumai/phpwasm2go/p77.Fn9468
func Fn9468(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p147.Fn9521
func Fn9521(*base.Module, int32, int32, int32)

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9557 github.com/syumai/phpwasm2go/p138.Fn9557
func Fn9557(*base.Module) int32

//go:linkname Fn9566 github.com/syumai/phpwasm2go/p98.Fn9566
func Fn9566(*base.Module, int32) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p150.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9586 github.com/syumai/phpwasm2go/p133.Fn9586
func Fn9586(*base.Module, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32, int32, int32) int32

//go:linkname Fn9589 github.com/syumai/phpwasm2go/p149.Fn9589
func Fn9589(*base.Module, int32, int32, int32) int32

//go:linkname Fn9653 github.com/syumai/phpwasm2go/p93.Fn9653
func Fn9653(*base.Module, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p109.Fn9660
func Fn9660(*base.Module, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p141.Fn9663
func Fn9663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9707 github.com/syumai/phpwasm2go/p150.Fn9707
func Fn9707(*base.Module, int32, int32, int32) int32

//go:linkname Fn9709 github.com/syumai/phpwasm2go/p145.Fn9709
func Fn9709(*base.Module, int32, int32, int32)

//go:linkname Fn9719 github.com/syumai/phpwasm2go/p61.Fn9719
func Fn9719(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p101.Fn9732
func Fn9732(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10205 github.com/syumai/phpwasm2go/p150.Fn10205
func Fn10205(*base.Module, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p144.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10213 github.com/syumai/phpwasm2go/p84.Fn10213
func Fn10213(*base.Module, int32, int32, int32) int32

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn10274 github.com/syumai/phpwasm2go/p140.Fn10274
func Fn10274(*base.Module, int32, int32)

//go:linkname Fn10279 github.com/syumai/phpwasm2go/p151.Fn10279
func Fn10279(*base.Module, int32, int32, int32) int32

//go:linkname Fn10280 github.com/syumai/phpwasm2go/p134.Fn10280
func Fn10280(*base.Module, int32, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p136.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11445 github.com/syumai/phpwasm2go/p122.Fn11445
func Fn11445(*base.Module, int32, int32, int32) int32

//go:linkname Fn11451 github.com/syumai/phpwasm2go/p87.Fn11451
func Fn11451(*base.Module, int32)

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11474 github.com/syumai/phpwasm2go/p110.Fn11474
func Fn11474(*base.Module, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p115.Fn11475
func Fn11475(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11476 github.com/syumai/phpwasm2go/p111.Fn11476
func Fn11476(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p97.Fn11487
func Fn11487(*base.Module, int32, int32, int32) int32

//go:linkname Fn11489 github.com/syumai/phpwasm2go/p100.Fn11489
func Fn11489(*base.Module, int32, int32) int32

//go:linkname Fn11493 github.com/syumai/phpwasm2go/p104.Fn11493
func Fn11493(*base.Module, int32, int32) int32

//go:linkname Fn11495 github.com/syumai/phpwasm2go/p88.Fn11495
func Fn11495(*base.Module, int32, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p94.Fn11496
func Fn11496(*base.Module, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p97.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11502 github.com/syumai/phpwasm2go/p87.Fn11502
func Fn11502(*base.Module, int32, int32)

//go:linkname Fn11503 github.com/syumai/phpwasm2go/p87.Fn11503
func Fn11503(*base.Module, int32, int32, int32)

//go:linkname Fn11509 github.com/syumai/phpwasm2go/p115.Fn11509
func Fn11509(*base.Module, int32, int32) int32

//go:linkname Fn11701 github.com/syumai/phpwasm2go/p147.Fn11701
func Fn11701(*base.Module, int32) int32

//go:linkname Fn11725 github.com/syumai/phpwasm2go/p143.Fn11725
func Fn11725(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p145.Fn11809
func Fn11809(*base.Module, int32, int32) int32

//go:linkname Fn11861 github.com/syumai/phpwasm2go/p83.Fn11861
func Fn11861(*base.Module, int32)

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12007 github.com/syumai/phpwasm2go/p149.Fn12007
func Fn12007(*base.Module, int32, int32) int32

//go:linkname Fn12011 github.com/syumai/phpwasm2go/p35.Fn12011
func Fn12011(*base.Module, int32, int32) float64

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12040 github.com/syumai/phpwasm2go/p139.Fn12040
func Fn12040(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p31.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p148.Fn13989
func Fn13989(*base.Module, int32)

//go:linkname Fn13999 github.com/syumai/phpwasm2go/p120.Fn13999
func Fn13999(*base.Module, int32) int32

//go:linkname Fn14043 github.com/syumai/phpwasm2go/p133.Fn14043
func Fn14043(*base.Module, int32)

//go:linkname Fn14048 github.com/syumai/phpwasm2go/p147.Fn14048
func Fn14048(*base.Module, int32) int32

//go:linkname Fn14056 github.com/syumai/phpwasm2go/p135.Fn14056
func Fn14056(*base.Module, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p118.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14123 github.com/syumai/phpwasm2go/p13.Fn14123
func Fn14123(*base.Module, int32, int64) int32

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p144.Fn14124
func Fn14124(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14130 github.com/syumai/phpwasm2go/p31.Fn14130
func Fn14130(*base.Module, int32, int32)

//go:linkname Fn14147 github.com/syumai/phpwasm2go/p141.Fn14147
func Fn14147(*base.Module, int32, int32) int32

//go:linkname Fn14148 github.com/syumai/phpwasm2go/p91.Fn14148
func Fn14148(*base.Module, int32, int32) int32

//go:linkname Fn14160 github.com/syumai/phpwasm2go/p71.Fn14160
func Fn14160(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14182 github.com/syumai/phpwasm2go/p84.Fn14182
func Fn14182(*base.Module, int32, int32) int32

//go:linkname Fn14397 github.com/syumai/phpwasm2go/p144.Fn14397
func Fn14397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14470 github.com/syumai/phpwasm2go/p127.Fn14470
func Fn14470(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14492 github.com/syumai/phpwasm2go/p147.Fn14492
func Fn14492(*base.Module, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p128.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p130.Fn14530
func Fn14530(*base.Module, int32, int32, int32)

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p145.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p15.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14561 github.com/syumai/phpwasm2go/p136.Fn14561
func Fn14561(*base.Module, int32, int32, int32) int32

//go:linkname Fn14587 github.com/syumai/phpwasm2go/p130.Fn14587
func Fn14587(*base.Module, int32, int32, int32) int32

//go:linkname Fn14599 github.com/syumai/phpwasm2go/p148.Fn14599
func Fn14599(*base.Module, int32, int32)

//go:linkname Fn14607 github.com/syumai/phpwasm2go/p101.Fn14607
func Fn14607(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14612 github.com/syumai/phpwasm2go/p66.Fn14612
func Fn14612(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14631 github.com/syumai/phpwasm2go/p103.Fn14631
func Fn14631(*base.Module, int32) int32

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p82.Fn14638
func Fn14638(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14657 github.com/syumai/phpwasm2go/p125.Fn14657
func Fn14657(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14673 github.com/syumai/phpwasm2go/p141.Fn14673
func Fn14673(*base.Module, int32, int32, int32)

//go:linkname Fn14676 github.com/syumai/phpwasm2go/p131.Fn14676
func Fn14676(*base.Module, int32, int32, int32)

//go:linkname Fn14698 github.com/syumai/phpwasm2go/p99.Fn14698
func Fn14698(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14699 github.com/syumai/phpwasm2go/p99.Fn14699
func Fn14699(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14701 github.com/syumai/phpwasm2go/p138.Fn14701
func Fn14701(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14702 github.com/syumai/phpwasm2go/p61.Fn14702
func Fn14702(*base.Module, int32, int32) int32

//go:linkname Fn14703 github.com/syumai/phpwasm2go/p121.Fn14703
func Fn14703(*base.Module, int32, int32, int32) int32

//go:linkname Fn14704 github.com/syumai/phpwasm2go/p128.Fn14704
func Fn14704(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14705 github.com/syumai/phpwasm2go/p98.Fn14705
func Fn14705(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14706 github.com/syumai/phpwasm2go/p102.Fn14706
func Fn14706(*base.Module, int32, int32, int32) int32

//go:linkname Fn14707 github.com/syumai/phpwasm2go/p145.Fn14707
func Fn14707(*base.Module, int32, int32, int32)

//go:linkname Fn14708 github.com/syumai/phpwasm2go/p37.Fn14708
func Fn14708(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14709 github.com/syumai/phpwasm2go/p93.Fn14709
func Fn14709(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14710 github.com/syumai/phpwasm2go/p120.Fn14710
func Fn14710(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p65.Fn14711
func Fn14711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14713 github.com/syumai/phpwasm2go/p139.Fn14713
func Fn14713(*base.Module, int32) int32

//go:linkname Fn14714 github.com/syumai/phpwasm2go/p105.Fn14714
func Fn14714(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14715 github.com/syumai/phpwasm2go/p127.Fn14715
func Fn14715(*base.Module, int32, int32) int32

//go:linkname Fn14743 github.com/syumai/phpwasm2go/p127.Fn14743
func Fn14743(*base.Module, int32, int32, int32) int32

//go:linkname Fn14761 github.com/syumai/phpwasm2go/p139.Fn14761
func Fn14761(*base.Module, int32, int32, int32)

//go:linkname Fn14762 github.com/syumai/phpwasm2go/p104.Fn14762
func Fn14762(*base.Module, int32, int32, int32) int32

//go:linkname Fn14795 github.com/syumai/phpwasm2go/p47.Fn14795
func Fn14795(*base.Module, int32, int32) int64

//go:linkname Fn14809 github.com/syumai/phpwasm2go/p47.Fn14809
func Fn14809(*base.Module, int32, int32) int64

//go:linkname Fn14810 github.com/syumai/phpwasm2go/p120.Fn14810
func Fn14810(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn24848 github.com/syumai/phpwasm2go/p85.Fn24848
func Fn24848(*base.Module, int32, int32) int64

//go:linkname Fn25175 github.com/syumai/phpwasm2go/p145.Fn25175
func Fn25175(*base.Module, int32, int32)

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26272 github.com/syumai/phpwasm2go/p120.Fn26272
func Fn26272(*base.Module, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
