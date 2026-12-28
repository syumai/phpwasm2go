//go:build !arm64 && !amd64

package p9

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p142.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p99.Fn1406
func Fn1406(*base.Module, int32, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p138.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p137.Fn1413
func Fn1413(*base.Module, int32, int32) int32

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn10131 github.com/syumai/phpwasm2go/p146.Fn10131
func Fn10131(*base.Module, int32) int32

//go:linkname Fn10205 github.com/syumai/phpwasm2go/p150.Fn10205
func Fn10205(*base.Module, int32, int32) int32

//go:linkname Fn11588 github.com/syumai/phpwasm2go/p147.Fn11588
func Fn11588(*base.Module, int32)

//go:linkname Fn11589 github.com/syumai/phpwasm2go/p145.Fn11589
func Fn11589(*base.Module, int32)

//go:linkname Fn11590 github.com/syumai/phpwasm2go/p107.Fn11590
func Fn11590(*base.Module, int32, int32, int32)

//go:linkname Fn11591 github.com/syumai/phpwasm2go/p125.Fn11591
func Fn11591(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11592 github.com/syumai/phpwasm2go/p109.Fn11592
func Fn11592(*base.Module, int32, int32, int32)

//go:linkname Fn11593 github.com/syumai/phpwasm2go/p100.Fn11593
func Fn11593(*base.Module, int32, int32, int32) int32

//go:linkname Fn11594 github.com/syumai/phpwasm2go/p135.Fn11594
func Fn11594(*base.Module, int32)

//go:linkname Fn11595 github.com/syumai/phpwasm2go/p147.Fn11595
func Fn11595(*base.Module, int32, int32)

//go:linkname Fn11601 github.com/syumai/phpwasm2go/p150.Fn11601
func Fn11601(*base.Module, int32)

//go:linkname Fn11602 github.com/syumai/phpwasm2go/p140.Fn11602
func Fn11602(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11849 github.com/syumai/phpwasm2go/p87.Fn11849
func Fn11849(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11861 github.com/syumai/phpwasm2go/p83.Fn11861
func Fn11861(*base.Module, int32)

//go:linkname Fn11977 github.com/syumai/phpwasm2go/p150.Fn11977
func Fn11977(*base.Module, int32) int32

//go:linkname Fn11978 github.com/syumai/phpwasm2go/p151.Fn11978
func Fn11978(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12040 github.com/syumai/phpwasm2go/p139.Fn12040
func Fn12040(*base.Module, int32)

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p100.Fn13921
func Fn13921(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p31.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13924 github.com/syumai/phpwasm2go/p109.Fn13924
func Fn13924(*base.Module, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p31.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p115.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p136.Fn13947
func Fn13947(*base.Module, int32, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14002 github.com/syumai/phpwasm2go/p116.Fn14002
func Fn14002(*base.Module, int32) int32

//go:linkname Fn14043 github.com/syumai/phpwasm2go/p133.Fn14043
func Fn14043(*base.Module, int32)

//go:linkname Fn14072 github.com/syumai/phpwasm2go/p147.Fn14072
func Fn14072(*base.Module, int32, int32) int32

//go:linkname Fn14082 github.com/syumai/phpwasm2go/p148.Fn14082
func Fn14082(*base.Module, int32, int64) int32

//go:linkname Fn14106 github.com/syumai/phpwasm2go/p48.Fn14106
func Fn14106(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p150.Fn14108
func Fn14108(*base.Module, int32, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p129.Fn14111
func Fn14111(*base.Module, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p140.Fn14112
func Fn14112(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14113 github.com/syumai/phpwasm2go/p115.Fn14113
func Fn14113(*base.Module, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p118.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p72.Fn14115
func Fn14115(*base.Module, int32, int32)

//go:linkname Fn14117 github.com/syumai/phpwasm2go/p61.Fn14117
func Fn14117(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14118 github.com/syumai/phpwasm2go/p52.Fn14118
func Fn14118(*base.Module, int32, int32, int32) int32

//go:linkname Fn14119 github.com/syumai/phpwasm2go/p115.Fn14119
func Fn14119(*base.Module, int32, int32, int32)

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p144.Fn14124
func Fn14124(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14128 github.com/syumai/phpwasm2go/p77.Fn14128
func Fn14128(*base.Module, int32, int32, int32)

//go:linkname Fn14130 github.com/syumai/phpwasm2go/p31.Fn14130
func Fn14130(*base.Module, int32, int32)

//go:linkname Fn14145 github.com/syumai/phpwasm2go/p132.Fn14145
func Fn14145(*base.Module, int32, int64, int32) int32

//go:linkname Fn14146 github.com/syumai/phpwasm2go/p118.Fn14146
func Fn14146(*base.Module, int32, int32, int32)

//go:linkname Fn14149 github.com/syumai/phpwasm2go/p63.Fn14149
func Fn14149(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14162 github.com/syumai/phpwasm2go/p64.Fn14162
func Fn14162(*base.Module, int32, int32, int32) int32

//go:linkname Fn14173 github.com/syumai/phpwasm2go/p92.Fn14173
func Fn14173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14361 github.com/syumai/phpwasm2go/p31.Fn14361
func Fn14361(*base.Module, int32, int32)

//go:linkname Fn14362 github.com/syumai/phpwasm2go/p31.Fn14362
func Fn14362(*base.Module, int32, int32, int32)

//go:linkname Fn14363 github.com/syumai/phpwasm2go/p31.Fn14363
func Fn14363(*base.Module, int32, int32)

//go:linkname Fn14397 github.com/syumai/phpwasm2go/p144.Fn14397
func Fn14397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14401 github.com/syumai/phpwasm2go/p69.Fn14401
func Fn14401(*base.Module, int32, int32) int32

//go:linkname Fn14404 github.com/syumai/phpwasm2go/p131.Fn14404
func Fn14404(*base.Module, int32) int32

//go:linkname Fn14462 github.com/syumai/phpwasm2go/p111.Fn14462
func Fn14462(*base.Module, int32, int32)

//go:linkname Fn14463 github.com/syumai/phpwasm2go/p68.Fn14463
func Fn14463(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14465 github.com/syumai/phpwasm2go/p109.Fn14465
func Fn14465(*base.Module, int32, int32, int32)

//go:linkname Fn14466 github.com/syumai/phpwasm2go/p58.Fn14466
func Fn14466(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14467 github.com/syumai/phpwasm2go/p32.Fn14467
func Fn14467(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14468 github.com/syumai/phpwasm2go/p55.Fn14468
func Fn14468(*base.Module, int32, int32, int32)

//go:linkname Fn14469 github.com/syumai/phpwasm2go/p90.Fn14469
func Fn14469(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14470 github.com/syumai/phpwasm2go/p127.Fn14470
func Fn14470(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p123.Fn14471
func Fn14471(*base.Module, int32, int32, int32) int32

//go:linkname Fn14473 github.com/syumai/phpwasm2go/p93.Fn14473
func Fn14473(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14474 github.com/syumai/phpwasm2go/p33.Fn14474
func Fn14474(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14475 github.com/syumai/phpwasm2go/p122.Fn14475
func Fn14475(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14476 github.com/syumai/phpwasm2go/p67.Fn14476
func Fn14476(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14477 github.com/syumai/phpwasm2go/p85.Fn14477
func Fn14477(*base.Module, int32, int32, int32)

//go:linkname Fn14478 github.com/syumai/phpwasm2go/p40.Fn14478
func Fn14478(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14479 github.com/syumai/phpwasm2go/p10.Fn14479
func Fn14479(*base.Module, int32, int32, int32) int32

//go:linkname Fn14480 github.com/syumai/phpwasm2go/p150.Fn14480
func Fn14480(*base.Module, int32, int32, int32) int32

//go:linkname Fn14481 github.com/syumai/phpwasm2go/p131.Fn14481
func Fn14481(*base.Module, int32, int32)

//go:linkname Fn14482 github.com/syumai/phpwasm2go/p105.Fn14482
func Fn14482(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14483 github.com/syumai/phpwasm2go/p96.Fn14483
func Fn14483(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14484 github.com/syumai/phpwasm2go/p145.Fn14484
func Fn14484(*base.Module, int32, int32, int32) int32

//go:linkname Fn14485 github.com/syumai/phpwasm2go/p130.Fn14485
func Fn14485(*base.Module, int32, int32, int32)

//go:linkname Fn14487 github.com/syumai/phpwasm2go/p128.Fn14487
func Fn14487(*base.Module, int32, int32, int32)

//go:linkname Fn14488 github.com/syumai/phpwasm2go/p94.Fn14488
func Fn14488(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p119.Fn14489
func Fn14489(*base.Module, int32, int32, int32)

//go:linkname Fn14490 github.com/syumai/phpwasm2go/p136.Fn14490
func Fn14490(*base.Module, int32, int32) int32

//go:linkname Fn14491 github.com/syumai/phpwasm2go/p92.Fn14491
func Fn14491(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14492 github.com/syumai/phpwasm2go/p147.Fn14492
func Fn14492(*base.Module, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p48.Fn14493
func Fn14493(*base.Module, int32, int32, int32)

//go:linkname Fn14494 github.com/syumai/phpwasm2go/p88.Fn14494
func Fn14494(*base.Module, int32, int32)

//go:linkname Fn14495 github.com/syumai/phpwasm2go/p125.Fn14495
func Fn14495(*base.Module, int32, int32, int32) int32

//go:linkname Fn14496 github.com/syumai/phpwasm2go/p23.Fn14496
func Fn14496(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14497 github.com/syumai/phpwasm2go/p105.Fn14497
func Fn14497(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14498 github.com/syumai/phpwasm2go/p24.Fn14498
func Fn14498(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14499 github.com/syumai/phpwasm2go/p112.Fn14499
func Fn14499(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14500 github.com/syumai/phpwasm2go/p95.Fn14500
func Fn14500(*base.Module, int32, int32, int32) int32

//go:linkname Fn14501 github.com/syumai/phpwasm2go/p124.Fn14501
func Fn14501(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14502 github.com/syumai/phpwasm2go/p143.Fn14502
func Fn14502(*base.Module, int32, int32) int32

//go:linkname Fn14503 github.com/syumai/phpwasm2go/p146.Fn14503
func Fn14503(*base.Module, int32, int32, int32)

//go:linkname Fn14504 github.com/syumai/phpwasm2go/p134.Fn14504
func Fn14504(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14505 github.com/syumai/phpwasm2go/p126.Fn14505
func Fn14505(*base.Module, int32, int32, int32)

//go:linkname Fn14506 github.com/syumai/phpwasm2go/p146.Fn14506
func Fn14506(*base.Module, int32, int32, int32)

//go:linkname Fn14507 github.com/syumai/phpwasm2go/p134.Fn14507
func Fn14507(*base.Module, int32, int32, int32) int32

//go:linkname Fn14508 github.com/syumai/phpwasm2go/p111.Fn14508
func Fn14508(*base.Module, int32, int32, int32) int32

//go:linkname Fn14509 github.com/syumai/phpwasm2go/p148.Fn14509
func Fn14509(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14510 github.com/syumai/phpwasm2go/p112.Fn14510
func Fn14510(*base.Module, int32, int32)

//go:linkname Fn14513 github.com/syumai/phpwasm2go/p148.Fn14513
func Fn14513(*base.Module, int32, int32, int32)

//go:linkname Fn14514 github.com/syumai/phpwasm2go/p137.Fn14514
func Fn14514(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14515 github.com/syumai/phpwasm2go/p94.Fn14515
func Fn14515(*base.Module, int32, int32, int32)

//go:linkname Fn14516 github.com/syumai/phpwasm2go/p8.Fn14516
func Fn14516(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14517 github.com/syumai/phpwasm2go/p69.Fn14517
func Fn14517(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14518 github.com/syumai/phpwasm2go/p62.Fn14518
func Fn14518(*base.Module, int32, int32, int32)

//go:linkname Fn14519 github.com/syumai/phpwasm2go/p64.Fn14519
func Fn14519(*base.Module, int32, int32, int32)

//go:linkname Fn14520 github.com/syumai/phpwasm2go/p92.Fn14520
func Fn14520(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14521 github.com/syumai/phpwasm2go/p87.Fn14521
func Fn14521(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14522 github.com/syumai/phpwasm2go/p73.Fn14522
func Fn14522(*base.Module, int32, int32)

//go:linkname Fn14523 github.com/syumai/phpwasm2go/p79.Fn14523
func Fn14523(*base.Module, int32, int32, int32) int32

//go:linkname Fn14524 github.com/syumai/phpwasm2go/p109.Fn14524
func Fn14524(*base.Module, int32, int32, int32)

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p141.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14526 github.com/syumai/phpwasm2go/p108.Fn14526
func Fn14526(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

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

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p100.Fn14532
func Fn14532(*base.Module, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p92.Fn14533
func Fn14533(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14534 github.com/syumai/phpwasm2go/p146.Fn14534
func Fn14534(*base.Module, int32, int32, int32)

//go:linkname Fn14535 github.com/syumai/phpwasm2go/p146.Fn14535
func Fn14535(*base.Module, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p145.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p148.Fn14537
func Fn14537(*base.Module, int32, int32)

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p135.Fn14538
func Fn14538(*base.Module, int32)

//go:linkname Fn14539 github.com/syumai/phpwasm2go/p107.Fn14539
func Fn14539(*base.Module, int32, int32, int32) int32

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p119.Fn14547
func Fn14547(*base.Module, int32, int32, int32)

//go:linkname Fn14548 github.com/syumai/phpwasm2go/p143.Fn14548
func Fn14548(*base.Module, int32, int32)

//go:linkname Fn14549 github.com/syumai/phpwasm2go/p117.Fn14549
func Fn14549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p15.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14554 github.com/syumai/phpwasm2go/p114.Fn14554
func Fn14554(*base.Module, int32, int32) int32

//go:linkname Fn14559 github.com/syumai/phpwasm2go/p133.Fn14559
func Fn14559(*base.Module, int32, int32)

//go:linkname Fn14562 github.com/syumai/phpwasm2go/p131.Fn14562
func Fn14562(*base.Module, int32, int32, int32)

//go:linkname Fn14563 github.com/syumai/phpwasm2go/p76.Fn14563
func Fn14563(*base.Module, int32, int32) int32

//go:linkname Fn14564 github.com/syumai/phpwasm2go/p118.Fn14564
func Fn14564(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14566 github.com/syumai/phpwasm2go/p89.Fn14566
func Fn14566(*base.Module, int32, int32)

//go:linkname Fn14567 github.com/syumai/phpwasm2go/p120.Fn14567
func Fn14567(*base.Module, int32, int32, int32)

//go:linkname Fn14568 github.com/syumai/phpwasm2go/p15.Fn14568
func Fn14568(*base.Module, int32, int32, int32) int32

//go:linkname Fn14569 github.com/syumai/phpwasm2go/p15.Fn14569
func Fn14569(*base.Module, int32, int32, int32) int32

//go:linkname Fn14572 github.com/syumai/phpwasm2go/p106.Fn14572
func Fn14572(*base.Module, int32, int32, int32) int32

//go:linkname Fn14584 github.com/syumai/phpwasm2go/p120.Fn14584
func Fn14584(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14607 github.com/syumai/phpwasm2go/p101.Fn14607
func Fn14607(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14631 github.com/syumai/phpwasm2go/p103.Fn14631
func Fn14631(*base.Module, int32) int32

//go:linkname Fn14632 github.com/syumai/phpwasm2go/p144.Fn14632
func Fn14632(*base.Module, int32, int32)

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p82.Fn14638
func Fn14638(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14673 github.com/syumai/phpwasm2go/p141.Fn14673
func Fn14673(*base.Module, int32, int32, int32)

//go:linkname Fn14680 github.com/syumai/phpwasm2go/p93.Fn14680
func Fn14680(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14681 github.com/syumai/phpwasm2go/p15.Fn14681
func Fn14681(*base.Module, int32, int32, int32) int32

//go:linkname Fn14685 github.com/syumai/phpwasm2go/p105.Fn14685
func Fn14685(*base.Module, int32, int32, int32) int32

//go:linkname Fn14686 github.com/syumai/phpwasm2go/p107.Fn14686
func Fn14686(*base.Module, int32, int32) int32

//go:linkname Fn14687 github.com/syumai/phpwasm2go/p138.Fn14687
func Fn14687(*base.Module, int32, int32, int32)

//go:linkname Fn14688 github.com/syumai/phpwasm2go/p142.Fn14688
func Fn14688(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14689 github.com/syumai/phpwasm2go/p118.Fn14689
func Fn14689(*base.Module, int32, int32, int32) int32

//go:linkname Fn14690 github.com/syumai/phpwasm2go/p125.Fn14690
func Fn14690(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14691 github.com/syumai/phpwasm2go/p148.Fn14691
func Fn14691(*base.Module, int32, int32, int32)

//go:linkname Fn14693 github.com/syumai/phpwasm2go/p102.Fn14693
func Fn14693(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
