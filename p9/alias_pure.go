//go:build !arm64 && !amd64

package p9

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p142.Fn1406
func Fn1406(*base.Module, int32, int32, int32) int32

//go:linkname Fn1407 github.com/syumai/phpwasm2go/p99.Fn1407
func Fn1407(*base.Module, int32, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p138.Fn1410
func Fn1410(*base.Module, int32, int32)

//go:linkname Fn1414 github.com/syumai/phpwasm2go/p137.Fn1414
func Fn1414(*base.Module, int32, int32) int32

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn10132 github.com/syumai/phpwasm2go/p146.Fn10132
func Fn10132(*base.Module, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p150.Fn10206
func Fn10206(*base.Module, int32, int32) int32

//go:linkname Fn11589 github.com/syumai/phpwasm2go/p147.Fn11589
func Fn11589(*base.Module, int32)

//go:linkname Fn11590 github.com/syumai/phpwasm2go/p145.Fn11590
func Fn11590(*base.Module, int32)

//go:linkname Fn11591 github.com/syumai/phpwasm2go/p107.Fn11591
func Fn11591(*base.Module, int32, int32, int32)

//go:linkname Fn11592 github.com/syumai/phpwasm2go/p125.Fn11592
func Fn11592(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11593 github.com/syumai/phpwasm2go/p109.Fn11593
func Fn11593(*base.Module, int32, int32, int32)

//go:linkname Fn11594 github.com/syumai/phpwasm2go/p100.Fn11594
func Fn11594(*base.Module, int32, int32, int32) int32

//go:linkname Fn11595 github.com/syumai/phpwasm2go/p135.Fn11595
func Fn11595(*base.Module, int32)

//go:linkname Fn11596 github.com/syumai/phpwasm2go/p147.Fn11596
func Fn11596(*base.Module, int32, int32)

//go:linkname Fn11602 github.com/syumai/phpwasm2go/p150.Fn11602
func Fn11602(*base.Module, int32)

//go:linkname Fn11603 github.com/syumai/phpwasm2go/p140.Fn11603
func Fn11603(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11850 github.com/syumai/phpwasm2go/p87.Fn11850
func Fn11850(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p83.Fn11862
func Fn11862(*base.Module, int32)

//go:linkname Fn11978 github.com/syumai/phpwasm2go/p150.Fn11978
func Fn11978(*base.Module, int32) int32

//go:linkname Fn11979 github.com/syumai/phpwasm2go/p151.Fn11979
func Fn11979(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12041 github.com/syumai/phpwasm2go/p139.Fn12041
func Fn12041(*base.Module, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p100.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p109.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p115.Fn13928
func Fn13928(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p13.Fn13947
func Fn13947(*base.Module, int32, int32, int64) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p136.Fn13948
func Fn13948(*base.Module, int32, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn14003 github.com/syumai/phpwasm2go/p116.Fn14003
func Fn14003(*base.Module, int32) int32

//go:linkname Fn14044 github.com/syumai/phpwasm2go/p133.Fn14044
func Fn14044(*base.Module, int32)

//go:linkname Fn14073 github.com/syumai/phpwasm2go/p147.Fn14073
func Fn14073(*base.Module, int32, int32) int32

//go:linkname Fn14083 github.com/syumai/phpwasm2go/p148.Fn14083
func Fn14083(*base.Module, int32, int64) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p48.Fn14107
func Fn14107(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p150.Fn14109
func Fn14109(*base.Module, int32, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p129.Fn14112
func Fn14112(*base.Module, int32) int32

//go:linkname Fn14113 github.com/syumai/phpwasm2go/p140.Fn14113
func Fn14113(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p115.Fn14114
func Fn14114(*base.Module, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p118.Fn14115
func Fn14115(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14116 github.com/syumai/phpwasm2go/p72.Fn14116
func Fn14116(*base.Module, int32, int32)

//go:linkname Fn14118 github.com/syumai/phpwasm2go/p61.Fn14118
func Fn14118(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14119 github.com/syumai/phpwasm2go/p53.Fn14119
func Fn14119(*base.Module, int32, int32, int32) int32

//go:linkname Fn14120 github.com/syumai/phpwasm2go/p115.Fn14120
func Fn14120(*base.Module, int32, int32, int32)

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14126 github.com/syumai/phpwasm2go/p144.Fn14126
func Fn14126(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14129 github.com/syumai/phpwasm2go/p77.Fn14129
func Fn14129(*base.Module, int32, int32, int32)

//go:linkname Fn14131 github.com/syumai/phpwasm2go/p31.Fn14131
func Fn14131(*base.Module, int32, int32)

//go:linkname Fn14146 github.com/syumai/phpwasm2go/p132.Fn14146
func Fn14146(*base.Module, int32, int64, int32) int32

//go:linkname Fn14147 github.com/syumai/phpwasm2go/p118.Fn14147
func Fn14147(*base.Module, int32, int32, int32)

//go:linkname Fn14150 github.com/syumai/phpwasm2go/p63.Fn14150
func Fn14150(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14163 github.com/syumai/phpwasm2go/p64.Fn14163
func Fn14163(*base.Module, int32, int32, int32) int32

//go:linkname Fn14174 github.com/syumai/phpwasm2go/p92.Fn14174
func Fn14174(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14362 github.com/syumai/phpwasm2go/p31.Fn14362
func Fn14362(*base.Module, int32, int32)

//go:linkname Fn14363 github.com/syumai/phpwasm2go/p31.Fn14363
func Fn14363(*base.Module, int32, int32, int32)

//go:linkname Fn14364 github.com/syumai/phpwasm2go/p31.Fn14364
func Fn14364(*base.Module, int32, int32)

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14399 github.com/syumai/phpwasm2go/p144.Fn14399
func Fn14399(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14402 github.com/syumai/phpwasm2go/p69.Fn14402
func Fn14402(*base.Module, int32, int32) int32

//go:linkname Fn14405 github.com/syumai/phpwasm2go/p131.Fn14405
func Fn14405(*base.Module, int32) int32

//go:linkname Fn14463 github.com/syumai/phpwasm2go/p111.Fn14463
func Fn14463(*base.Module, int32, int32)

//go:linkname Fn14464 github.com/syumai/phpwasm2go/p68.Fn14464
func Fn14464(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14466 github.com/syumai/phpwasm2go/p109.Fn14466
func Fn14466(*base.Module, int32, int32, int32)

//go:linkname Fn14467 github.com/syumai/phpwasm2go/p58.Fn14467
func Fn14467(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14468 github.com/syumai/phpwasm2go/p32.Fn14468
func Fn14468(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14469 github.com/syumai/phpwasm2go/p55.Fn14469
func Fn14469(*base.Module, int32, int32, int32)

//go:linkname Fn14470 github.com/syumai/phpwasm2go/p90.Fn14470
func Fn14470(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p127.Fn14471
func Fn14471(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14472 github.com/syumai/phpwasm2go/p123.Fn14472
func Fn14472(*base.Module, int32, int32, int32) int32

//go:linkname Fn14474 github.com/syumai/phpwasm2go/p93.Fn14474
func Fn14474(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14475 github.com/syumai/phpwasm2go/p33.Fn14475
func Fn14475(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14476 github.com/syumai/phpwasm2go/p122.Fn14476
func Fn14476(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14477 github.com/syumai/phpwasm2go/p67.Fn14477
func Fn14477(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14478 github.com/syumai/phpwasm2go/p85.Fn14478
func Fn14478(*base.Module, int32, int32, int32)

//go:linkname Fn14479 github.com/syumai/phpwasm2go/p40.Fn14479
func Fn14479(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14480 github.com/syumai/phpwasm2go/p10.Fn14480
func Fn14480(*base.Module, int32, int32, int32) int32

//go:linkname Fn14481 github.com/syumai/phpwasm2go/p150.Fn14481
func Fn14481(*base.Module, int32, int32, int32) int32

//go:linkname Fn14482 github.com/syumai/phpwasm2go/p131.Fn14482
func Fn14482(*base.Module, int32, int32)

//go:linkname Fn14483 github.com/syumai/phpwasm2go/p105.Fn14483
func Fn14483(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14484 github.com/syumai/phpwasm2go/p96.Fn14484
func Fn14484(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14485 github.com/syumai/phpwasm2go/p145.Fn14485
func Fn14485(*base.Module, int32, int32, int32) int32

//go:linkname Fn14486 github.com/syumai/phpwasm2go/p130.Fn14486
func Fn14486(*base.Module, int32, int32, int32)

//go:linkname Fn14488 github.com/syumai/phpwasm2go/p128.Fn14488
func Fn14488(*base.Module, int32, int32, int32)

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p94.Fn14489
func Fn14489(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14490 github.com/syumai/phpwasm2go/p119.Fn14490
func Fn14490(*base.Module, int32, int32, int32)

//go:linkname Fn14491 github.com/syumai/phpwasm2go/p136.Fn14491
func Fn14491(*base.Module, int32, int32) int32

//go:linkname Fn14492 github.com/syumai/phpwasm2go/p92.Fn14492
func Fn14492(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p147.Fn14493
func Fn14493(*base.Module, int32, int32) int32

//go:linkname Fn14494 github.com/syumai/phpwasm2go/p48.Fn14494
func Fn14494(*base.Module, int32, int32, int32)

//go:linkname Fn14495 github.com/syumai/phpwasm2go/p88.Fn14495
func Fn14495(*base.Module, int32, int32)

//go:linkname Fn14496 github.com/syumai/phpwasm2go/p125.Fn14496
func Fn14496(*base.Module, int32, int32, int32) int32

//go:linkname Fn14497 github.com/syumai/phpwasm2go/p23.Fn14497
func Fn14497(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14498 github.com/syumai/phpwasm2go/p105.Fn14498
func Fn14498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14499 github.com/syumai/phpwasm2go/p24.Fn14499
func Fn14499(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14500 github.com/syumai/phpwasm2go/p112.Fn14500
func Fn14500(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14501 github.com/syumai/phpwasm2go/p95.Fn14501
func Fn14501(*base.Module, int32, int32, int32) int32

//go:linkname Fn14502 github.com/syumai/phpwasm2go/p124.Fn14502
func Fn14502(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14503 github.com/syumai/phpwasm2go/p143.Fn14503
func Fn14503(*base.Module, int32, int32) int32

//go:linkname Fn14504 github.com/syumai/phpwasm2go/p146.Fn14504
func Fn14504(*base.Module, int32, int32, int32)

//go:linkname Fn14505 github.com/syumai/phpwasm2go/p134.Fn14505
func Fn14505(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14506 github.com/syumai/phpwasm2go/p126.Fn14506
func Fn14506(*base.Module, int32, int32, int32)

//go:linkname Fn14507 github.com/syumai/phpwasm2go/p146.Fn14507
func Fn14507(*base.Module, int32, int32, int32)

//go:linkname Fn14508 github.com/syumai/phpwasm2go/p134.Fn14508
func Fn14508(*base.Module, int32, int32, int32) int32

//go:linkname Fn14509 github.com/syumai/phpwasm2go/p111.Fn14509
func Fn14509(*base.Module, int32, int32, int32) int32

//go:linkname Fn14510 github.com/syumai/phpwasm2go/p148.Fn14510
func Fn14510(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14511 github.com/syumai/phpwasm2go/p112.Fn14511
func Fn14511(*base.Module, int32, int32)

//go:linkname Fn14514 github.com/syumai/phpwasm2go/p148.Fn14514
func Fn14514(*base.Module, int32, int32, int32)

//go:linkname Fn14515 github.com/syumai/phpwasm2go/p137.Fn14515
func Fn14515(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14516 github.com/syumai/phpwasm2go/p94.Fn14516
func Fn14516(*base.Module, int32, int32, int32)

//go:linkname Fn14517 github.com/syumai/phpwasm2go/p8.Fn14517
func Fn14517(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14518 github.com/syumai/phpwasm2go/p69.Fn14518
func Fn14518(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14519 github.com/syumai/phpwasm2go/p62.Fn14519
func Fn14519(*base.Module, int32, int32, int32)

//go:linkname Fn14520 github.com/syumai/phpwasm2go/p64.Fn14520
func Fn14520(*base.Module, int32, int32, int32)

//go:linkname Fn14521 github.com/syumai/phpwasm2go/p92.Fn14521
func Fn14521(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14522 github.com/syumai/phpwasm2go/p87.Fn14522
func Fn14522(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14523 github.com/syumai/phpwasm2go/p73.Fn14523
func Fn14523(*base.Module, int32, int32)

//go:linkname Fn14524 github.com/syumai/phpwasm2go/p79.Fn14524
func Fn14524(*base.Module, int32, int32, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p109.Fn14525
func Fn14525(*base.Module, int32, int32, int32)

//go:linkname Fn14526 github.com/syumai/phpwasm2go/p141.Fn14526
func Fn14526(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p108.Fn14527
func Fn14527(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p149.Fn14528
func Fn14528(*base.Module, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p118.Fn14530
func Fn14530(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p144.Fn14532
func Fn14532(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p100.Fn14533
func Fn14533(*base.Module, int32, int32) int32

//go:linkname Fn14534 github.com/syumai/phpwasm2go/p92.Fn14534
func Fn14534(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14535 github.com/syumai/phpwasm2go/p146.Fn14535
func Fn14535(*base.Module, int32, int32, int32)

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p146.Fn14536
func Fn14536(*base.Module, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p145.Fn14537
func Fn14537(*base.Module, int32, int32, int32) int32

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p148.Fn14538
func Fn14538(*base.Module, int32, int32)

//go:linkname Fn14539 github.com/syumai/phpwasm2go/p135.Fn14539
func Fn14539(*base.Module, int32)

//go:linkname Fn14540 github.com/syumai/phpwasm2go/p107.Fn14540
func Fn14540(*base.Module, int32, int32, int32) int32

//go:linkname Fn14548 github.com/syumai/phpwasm2go/p119.Fn14548
func Fn14548(*base.Module, int32, int32, int32)

//go:linkname Fn14549 github.com/syumai/phpwasm2go/p143.Fn14549
func Fn14549(*base.Module, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p117.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14555 github.com/syumai/phpwasm2go/p114.Fn14555
func Fn14555(*base.Module, int32, int32) int32

//go:linkname Fn14560 github.com/syumai/phpwasm2go/p133.Fn14560
func Fn14560(*base.Module, int32, int32)

//go:linkname Fn14563 github.com/syumai/phpwasm2go/p131.Fn14563
func Fn14563(*base.Module, int32, int32, int32)

//go:linkname Fn14564 github.com/syumai/phpwasm2go/p76.Fn14564
func Fn14564(*base.Module, int32, int32) int32

//go:linkname Fn14565 github.com/syumai/phpwasm2go/p118.Fn14565
func Fn14565(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14567 github.com/syumai/phpwasm2go/p89.Fn14567
func Fn14567(*base.Module, int32, int32)

//go:linkname Fn14568 github.com/syumai/phpwasm2go/p120.Fn14568
func Fn14568(*base.Module, int32, int32, int32)

//go:linkname Fn14569 github.com/syumai/phpwasm2go/p15.Fn14569
func Fn14569(*base.Module, int32, int32, int32) int32

//go:linkname Fn14570 github.com/syumai/phpwasm2go/p15.Fn14570
func Fn14570(*base.Module, int32, int32, int32) int32

//go:linkname Fn14573 github.com/syumai/phpwasm2go/p106.Fn14573
func Fn14573(*base.Module, int32, int32, int32) int32

//go:linkname Fn14585 github.com/syumai/phpwasm2go/p120.Fn14585
func Fn14585(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14608 github.com/syumai/phpwasm2go/p101.Fn14608
func Fn14608(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14632 github.com/syumai/phpwasm2go/p103.Fn14632
func Fn14632(*base.Module, int32) int32

//go:linkname Fn14633 github.com/syumai/phpwasm2go/p144.Fn14633
func Fn14633(*base.Module, int32, int32)

//go:linkname Fn14639 github.com/syumai/phpwasm2go/p82.Fn14639
func Fn14639(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14674 github.com/syumai/phpwasm2go/p141.Fn14674
func Fn14674(*base.Module, int32, int32, int32)

//go:linkname Fn14681 github.com/syumai/phpwasm2go/p93.Fn14681
func Fn14681(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14682 github.com/syumai/phpwasm2go/p15.Fn14682
func Fn14682(*base.Module, int32, int32, int32) int32

//go:linkname Fn14686 github.com/syumai/phpwasm2go/p105.Fn14686
func Fn14686(*base.Module, int32, int32, int32) int32

//go:linkname Fn14687 github.com/syumai/phpwasm2go/p107.Fn14687
func Fn14687(*base.Module, int32, int32) int32

//go:linkname Fn14688 github.com/syumai/phpwasm2go/p138.Fn14688
func Fn14688(*base.Module, int32, int32, int32)

//go:linkname Fn14689 github.com/syumai/phpwasm2go/p142.Fn14689
func Fn14689(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14690 github.com/syumai/phpwasm2go/p118.Fn14690
func Fn14690(*base.Module, int32, int32, int32) int32

//go:linkname Fn14691 github.com/syumai/phpwasm2go/p125.Fn14691
func Fn14691(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14692 github.com/syumai/phpwasm2go/p148.Fn14692
func Fn14692(*base.Module, int32, int32, int32)

//go:linkname Fn14694 github.com/syumai/phpwasm2go/p102.Fn14694
func Fn14694(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p33.Fn26300
func Fn26300(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
