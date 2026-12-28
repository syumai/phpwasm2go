//go:build !arm64 && !amd64

package p9

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1402 github.com/syumai/phpwasm2go/p142.Fn1402
func Fn1402(*base.Module, int32, int32, int32) int32

//go:linkname Fn1403 github.com/syumai/phpwasm2go/p99.Fn1403
func Fn1403(*base.Module, int32, int32, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p138.Fn1406
func Fn1406(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p137.Fn1410
func Fn1410(*base.Module, int32, int32) int32

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9546 github.com/syumai/phpwasm2go/p139.Fn9546
func Fn9546(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32, int32) int32

//go:linkname Fn10128 github.com/syumai/phpwasm2go/p146.Fn10128
func Fn10128(*base.Module, int32) int32

//go:linkname Fn10202 github.com/syumai/phpwasm2go/p150.Fn10202
func Fn10202(*base.Module, int32, int32) int32

//go:linkname Fn11585 github.com/syumai/phpwasm2go/p147.Fn11585
func Fn11585(*base.Module, int32)

//go:linkname Fn11586 github.com/syumai/phpwasm2go/p145.Fn11586
func Fn11586(*base.Module, int32)

//go:linkname Fn11587 github.com/syumai/phpwasm2go/p107.Fn11587
func Fn11587(*base.Module, int32, int32, int32)

//go:linkname Fn11588 github.com/syumai/phpwasm2go/p125.Fn11588
func Fn11588(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11589 github.com/syumai/phpwasm2go/p109.Fn11589
func Fn11589(*base.Module, int32, int32, int32)

//go:linkname Fn11590 github.com/syumai/phpwasm2go/p100.Fn11590
func Fn11590(*base.Module, int32, int32, int32) int32

//go:linkname Fn11591 github.com/syumai/phpwasm2go/p135.Fn11591
func Fn11591(*base.Module, int32)

//go:linkname Fn11592 github.com/syumai/phpwasm2go/p147.Fn11592
func Fn11592(*base.Module, int32, int32)

//go:linkname Fn11598 github.com/syumai/phpwasm2go/p150.Fn11598
func Fn11598(*base.Module, int32)

//go:linkname Fn11599 github.com/syumai/phpwasm2go/p140.Fn11599
func Fn11599(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11846 github.com/syumai/phpwasm2go/p87.Fn11846
func Fn11846(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11858 github.com/syumai/phpwasm2go/p83.Fn11858
func Fn11858(*base.Module, int32)

//go:linkname Fn11974 github.com/syumai/phpwasm2go/p150.Fn11974
func Fn11974(*base.Module, int32) int32

//go:linkname Fn11975 github.com/syumai/phpwasm2go/p151.Fn11975
func Fn11975(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p139.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p13.Fn13917
func Fn13917(*base.Module, int32, int32, int32)

//go:linkname Fn13918 github.com/syumai/phpwasm2go/p100.Fn13918
func Fn13918(*base.Module, int32, int32)

//go:linkname Fn13919 github.com/syumai/phpwasm2go/p31.Fn13919
func Fn13919(*base.Module, int32, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p108.Fn13921
func Fn13921(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13924 github.com/syumai/phpwasm2go/p115.Fn13924
func Fn13924(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13943 github.com/syumai/phpwasm2go/p13.Fn13943
func Fn13943(*base.Module, int32, int32, int64) int32

//go:linkname Fn13944 github.com/syumai/phpwasm2go/p136.Fn13944
func Fn13944(*base.Module, int32, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13999 github.com/syumai/phpwasm2go/p116.Fn13999
func Fn13999(*base.Module, int32) int32

//go:linkname Fn14040 github.com/syumai/phpwasm2go/p133.Fn14040
func Fn14040(*base.Module, int32)

//go:linkname Fn14069 github.com/syumai/phpwasm2go/p147.Fn14069
func Fn14069(*base.Module, int32, int32) int32

//go:linkname Fn14079 github.com/syumai/phpwasm2go/p148.Fn14079
func Fn14079(*base.Module, int32, int64) int32

//go:linkname Fn14103 github.com/syumai/phpwasm2go/p48.Fn14103
func Fn14103(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p150.Fn14105
func Fn14105(*base.Module, int32, int32, int32) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p129.Fn14108
func Fn14108(*base.Module, int32) int32

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p140.Fn14109
func Fn14109(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p115.Fn14110
func Fn14110(*base.Module, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p118.Fn14111
func Fn14111(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p72.Fn14112
func Fn14112(*base.Module, int32, int32)

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p61.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p52.Fn14115
func Fn14115(*base.Module, int32, int32, int32) int32

//go:linkname Fn14116 github.com/syumai/phpwasm2go/p115.Fn14116
func Fn14116(*base.Module, int32, int32, int32)

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p144.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14122 github.com/syumai/phpwasm2go/p144.Fn14122
func Fn14122(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p77.Fn14125
func Fn14125(*base.Module, int32, int32, int32)

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p31.Fn14127
func Fn14127(*base.Module, int32, int32)

//go:linkname Fn14142 github.com/syumai/phpwasm2go/p132.Fn14142
func Fn14142(*base.Module, int32, int64, int32) int32

//go:linkname Fn14143 github.com/syumai/phpwasm2go/p118.Fn14143
func Fn14143(*base.Module, int32, int32, int32)

//go:linkname Fn14146 github.com/syumai/phpwasm2go/p63.Fn14146
func Fn14146(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14159 github.com/syumai/phpwasm2go/p64.Fn14159
func Fn14159(*base.Module, int32, int32, int32) int32

//go:linkname Fn14170 github.com/syumai/phpwasm2go/p92.Fn14170
func Fn14170(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14358 github.com/syumai/phpwasm2go/p31.Fn14358
func Fn14358(*base.Module, int32, int32)

//go:linkname Fn14359 github.com/syumai/phpwasm2go/p31.Fn14359
func Fn14359(*base.Module, int32, int32, int32)

//go:linkname Fn14360 github.com/syumai/phpwasm2go/p31.Fn14360
func Fn14360(*base.Module, int32, int32)

//go:linkname Fn14394 github.com/syumai/phpwasm2go/p144.Fn14394
func Fn14394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14395 github.com/syumai/phpwasm2go/p144.Fn14395
func Fn14395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p69.Fn14398
func Fn14398(*base.Module, int32, int32) int32

//go:linkname Fn14401 github.com/syumai/phpwasm2go/p131.Fn14401
func Fn14401(*base.Module, int32) int32

//go:linkname Fn14459 github.com/syumai/phpwasm2go/p111.Fn14459
func Fn14459(*base.Module, int32, int32)

//go:linkname Fn14460 github.com/syumai/phpwasm2go/p68.Fn14460
func Fn14460(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14462 github.com/syumai/phpwasm2go/p109.Fn14462
func Fn14462(*base.Module, int32, int32, int32)

//go:linkname Fn14463 github.com/syumai/phpwasm2go/p40.Fn14463
func Fn14463(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14464 github.com/syumai/phpwasm2go/p32.Fn14464
func Fn14464(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14465 github.com/syumai/phpwasm2go/p55.Fn14465
func Fn14465(*base.Module, int32, int32, int32)

//go:linkname Fn14466 github.com/syumai/phpwasm2go/p90.Fn14466
func Fn14466(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14467 github.com/syumai/phpwasm2go/p127.Fn14467
func Fn14467(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14468 github.com/syumai/phpwasm2go/p123.Fn14468
func Fn14468(*base.Module, int32, int32, int32) int32

//go:linkname Fn14470 github.com/syumai/phpwasm2go/p93.Fn14470
func Fn14470(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p33.Fn14471
func Fn14471(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14472 github.com/syumai/phpwasm2go/p122.Fn14472
func Fn14472(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14473 github.com/syumai/phpwasm2go/p67.Fn14473
func Fn14473(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14474 github.com/syumai/phpwasm2go/p85.Fn14474
func Fn14474(*base.Module, int32, int32, int32)

//go:linkname Fn14475 github.com/syumai/phpwasm2go/p40.Fn14475
func Fn14475(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14476 github.com/syumai/phpwasm2go/p10.Fn14476
func Fn14476(*base.Module, int32, int32, int32) int32

//go:linkname Fn14477 github.com/syumai/phpwasm2go/p150.Fn14477
func Fn14477(*base.Module, int32, int32, int32) int32

//go:linkname Fn14478 github.com/syumai/phpwasm2go/p131.Fn14478
func Fn14478(*base.Module, int32, int32)

//go:linkname Fn14479 github.com/syumai/phpwasm2go/p105.Fn14479
func Fn14479(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14480 github.com/syumai/phpwasm2go/p96.Fn14480
func Fn14480(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14481 github.com/syumai/phpwasm2go/p145.Fn14481
func Fn14481(*base.Module, int32, int32, int32) int32

//go:linkname Fn14482 github.com/syumai/phpwasm2go/p130.Fn14482
func Fn14482(*base.Module, int32, int32, int32)

//go:linkname Fn14484 github.com/syumai/phpwasm2go/p128.Fn14484
func Fn14484(*base.Module, int32, int32, int32)

//go:linkname Fn14485 github.com/syumai/phpwasm2go/p94.Fn14485
func Fn14485(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14486 github.com/syumai/phpwasm2go/p119.Fn14486
func Fn14486(*base.Module, int32, int32, int32)

//go:linkname Fn14487 github.com/syumai/phpwasm2go/p136.Fn14487
func Fn14487(*base.Module, int32, int32) int32

//go:linkname Fn14488 github.com/syumai/phpwasm2go/p92.Fn14488
func Fn14488(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p147.Fn14489
func Fn14489(*base.Module, int32, int32) int32

//go:linkname Fn14490 github.com/syumai/phpwasm2go/p48.Fn14490
func Fn14490(*base.Module, int32, int32, int32)

//go:linkname Fn14491 github.com/syumai/phpwasm2go/p88.Fn14491
func Fn14491(*base.Module, int32, int32)

//go:linkname Fn14492 github.com/syumai/phpwasm2go/p125.Fn14492
func Fn14492(*base.Module, int32, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p23.Fn14493
func Fn14493(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14494 github.com/syumai/phpwasm2go/p105.Fn14494
func Fn14494(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14495 github.com/syumai/phpwasm2go/p24.Fn14495
func Fn14495(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14496 github.com/syumai/phpwasm2go/p112.Fn14496
func Fn14496(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14497 github.com/syumai/phpwasm2go/p95.Fn14497
func Fn14497(*base.Module, int32, int32, int32) int32

//go:linkname Fn14498 github.com/syumai/phpwasm2go/p124.Fn14498
func Fn14498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14499 github.com/syumai/phpwasm2go/p143.Fn14499
func Fn14499(*base.Module, int32, int32) int32

//go:linkname Fn14500 github.com/syumai/phpwasm2go/p146.Fn14500
func Fn14500(*base.Module, int32, int32, int32)

//go:linkname Fn14501 github.com/syumai/phpwasm2go/p134.Fn14501
func Fn14501(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14502 github.com/syumai/phpwasm2go/p126.Fn14502
func Fn14502(*base.Module, int32, int32, int32)

//go:linkname Fn14503 github.com/syumai/phpwasm2go/p146.Fn14503
func Fn14503(*base.Module, int32, int32, int32)

//go:linkname Fn14504 github.com/syumai/phpwasm2go/p134.Fn14504
func Fn14504(*base.Module, int32, int32, int32) int32

//go:linkname Fn14505 github.com/syumai/phpwasm2go/p111.Fn14505
func Fn14505(*base.Module, int32, int32, int32) int32

//go:linkname Fn14506 github.com/syumai/phpwasm2go/p148.Fn14506
func Fn14506(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14507 github.com/syumai/phpwasm2go/p112.Fn14507
func Fn14507(*base.Module, int32, int32)

//go:linkname Fn14510 github.com/syumai/phpwasm2go/p148.Fn14510
func Fn14510(*base.Module, int32, int32, int32)

//go:linkname Fn14511 github.com/syumai/phpwasm2go/p137.Fn14511
func Fn14511(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14512 github.com/syumai/phpwasm2go/p94.Fn14512
func Fn14512(*base.Module, int32, int32, int32)

//go:linkname Fn14513 github.com/syumai/phpwasm2go/p8.Fn14513
func Fn14513(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14514 github.com/syumai/phpwasm2go/p69.Fn14514
func Fn14514(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14515 github.com/syumai/phpwasm2go/p62.Fn14515
func Fn14515(*base.Module, int32, int32, int32)

//go:linkname Fn14516 github.com/syumai/phpwasm2go/p64.Fn14516
func Fn14516(*base.Module, int32, int32, int32)

//go:linkname Fn14517 github.com/syumai/phpwasm2go/p92.Fn14517
func Fn14517(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14518 github.com/syumai/phpwasm2go/p87.Fn14518
func Fn14518(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14519 github.com/syumai/phpwasm2go/p73.Fn14519
func Fn14519(*base.Module, int32, int32)

//go:linkname Fn14520 github.com/syumai/phpwasm2go/p79.Fn14520
func Fn14520(*base.Module, int32, int32, int32) int32

//go:linkname Fn14521 github.com/syumai/phpwasm2go/p109.Fn14521
func Fn14521(*base.Module, int32, int32, int32)

//go:linkname Fn14522 github.com/syumai/phpwasm2go/p141.Fn14522
func Fn14522(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14523 github.com/syumai/phpwasm2go/p108.Fn14523
func Fn14523(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14524 github.com/syumai/phpwasm2go/p149.Fn14524
func Fn14524(*base.Module, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14526 github.com/syumai/phpwasm2go/p118.Fn14526
func Fn14526(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p130.Fn14527
func Fn14527(*base.Module, int32, int32, int32)

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p144.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p100.Fn14529
func Fn14529(*base.Module, int32, int32) int32

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p92.Fn14530
func Fn14530(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p146.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p146.Fn14532
func Fn14532(*base.Module, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p145.Fn14533
func Fn14533(*base.Module, int32, int32, int32) int32

//go:linkname Fn14534 github.com/syumai/phpwasm2go/p148.Fn14534
func Fn14534(*base.Module, int32, int32)

//go:linkname Fn14535 github.com/syumai/phpwasm2go/p135.Fn14535
func Fn14535(*base.Module, int32)

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p107.Fn14536
func Fn14536(*base.Module, int32, int32, int32) int32

//go:linkname Fn14544 github.com/syumai/phpwasm2go/p119.Fn14544
func Fn14544(*base.Module, int32, int32, int32)

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p143.Fn14545
func Fn14545(*base.Module, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p117.Fn14546
func Fn14546(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p15.Fn14547
func Fn14547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p114.Fn14551
func Fn14551(*base.Module, int32, int32) int32

//go:linkname Fn14556 github.com/syumai/phpwasm2go/p133.Fn14556
func Fn14556(*base.Module, int32, int32)

//go:linkname Fn14559 github.com/syumai/phpwasm2go/p131.Fn14559
func Fn14559(*base.Module, int32, int32, int32)

//go:linkname Fn14560 github.com/syumai/phpwasm2go/p76.Fn14560
func Fn14560(*base.Module, int32, int32) int32

//go:linkname Fn14561 github.com/syumai/phpwasm2go/p118.Fn14561
func Fn14561(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14563 github.com/syumai/phpwasm2go/p89.Fn14563
func Fn14563(*base.Module, int32, int32)

//go:linkname Fn14564 github.com/syumai/phpwasm2go/p120.Fn14564
func Fn14564(*base.Module, int32, int32, int32)

//go:linkname Fn14565 github.com/syumai/phpwasm2go/p15.Fn14565
func Fn14565(*base.Module, int32, int32, int32) int32

//go:linkname Fn14566 github.com/syumai/phpwasm2go/p15.Fn14566
func Fn14566(*base.Module, int32, int32, int32) int32

//go:linkname Fn14569 github.com/syumai/phpwasm2go/p106.Fn14569
func Fn14569(*base.Module, int32, int32, int32) int32

//go:linkname Fn14581 github.com/syumai/phpwasm2go/p120.Fn14581
func Fn14581(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14604 github.com/syumai/phpwasm2go/p101.Fn14604
func Fn14604(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14628 github.com/syumai/phpwasm2go/p103.Fn14628
func Fn14628(*base.Module, int32) int32

//go:linkname Fn14629 github.com/syumai/phpwasm2go/p144.Fn14629
func Fn14629(*base.Module, int32, int32)

//go:linkname Fn14635 github.com/syumai/phpwasm2go/p82.Fn14635
func Fn14635(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14670 github.com/syumai/phpwasm2go/p141.Fn14670
func Fn14670(*base.Module, int32, int32, int32)

//go:linkname Fn14677 github.com/syumai/phpwasm2go/p93.Fn14677
func Fn14677(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14678 github.com/syumai/phpwasm2go/p15.Fn14678
func Fn14678(*base.Module, int32, int32, int32) int32

//go:linkname Fn14682 github.com/syumai/phpwasm2go/p105.Fn14682
func Fn14682(*base.Module, int32, int32, int32) int32

//go:linkname Fn14683 github.com/syumai/phpwasm2go/p107.Fn14683
func Fn14683(*base.Module, int32, int32) int32

//go:linkname Fn14684 github.com/syumai/phpwasm2go/p138.Fn14684
func Fn14684(*base.Module, int32, int32, int32)

//go:linkname Fn14685 github.com/syumai/phpwasm2go/p142.Fn14685
func Fn14685(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14686 github.com/syumai/phpwasm2go/p117.Fn14686
func Fn14686(*base.Module, int32, int32, int32) int32

//go:linkname Fn14687 github.com/syumai/phpwasm2go/p125.Fn14687
func Fn14687(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14688 github.com/syumai/phpwasm2go/p148.Fn14688
func Fn14688(*base.Module, int32, int32, int32)

//go:linkname Fn14690 github.com/syumai/phpwasm2go/p102.Fn14690
func Fn14690(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p33.Fn26295
func Fn26295(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
