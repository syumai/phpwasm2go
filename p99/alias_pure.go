//go:build !arm64 && !amd64

package p99

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn40 github.com/syumai/phpwasm2go/p149.Fn40
func Fn40(*base.Module, int32) int64

//go:linkname Fn46 github.com/syumai/phpwasm2go/p145.Fn46
func Fn46(*base.Module, int32, int32) int32

//go:linkname Fn48 github.com/syumai/phpwasm2go/p145.Fn48
func Fn48(*base.Module, int32, int64)

//go:linkname Fn56 github.com/syumai/phpwasm2go/p145.Fn56
func Fn56(*base.Module, int32, int32)

//go:linkname Fn592 github.com/syumai/phpwasm2go/p152.Fn592
func Fn592(*base.Module, int32)

//go:linkname Fn1402 github.com/syumai/phpwasm2go/p142.Fn1402
func Fn1402(*base.Module, int32, int32, int32) int32

//go:linkname Fn1404 github.com/syumai/phpwasm2go/p147.Fn1404
func Fn1404(*base.Module, int32, int32)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p151.Fn1405
func Fn1405(*base.Module, int32, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p138.Fn1406
func Fn1406(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p145.Fn1409
func Fn1409(*base.Module, int32, int32) int32

//go:linkname Fn1450 github.com/syumai/phpwasm2go/p88.Fn1450
func Fn1450(*base.Module, int32, int32, int32)

//go:linkname Fn1461 github.com/syumai/phpwasm2go/p123.Fn1461
func Fn1461(*base.Module, int32, int32) int32

//go:linkname Fn1556 github.com/syumai/phpwasm2go/p140.Fn1556
func Fn1556(*base.Module, int32, int32) int32

//go:linkname Fn1831 github.com/syumai/phpwasm2go/p146.Fn1831
func Fn1831(*base.Module) int32

//go:linkname Fn1842 github.com/syumai/phpwasm2go/p152.Fn1842
func Fn1842(*base.Module, int32, int32, int32) int32

//go:linkname Fn2011 github.com/syumai/phpwasm2go/p140.Fn2011
func Fn2011(*base.Module, int64, int64, int64, int32) int64

//go:linkname Fn2026 github.com/syumai/phpwasm2go/p113.Fn2026
func Fn2026(*base.Module, int32, int32) int32

//go:linkname Fn2070 github.com/syumai/phpwasm2go/p151.Fn2070
func Fn2070(*base.Module) int32

//go:linkname Fn2071 github.com/syumai/phpwasm2go/p150.Fn2071
func Fn2071(*base.Module, int32)

//go:linkname Fn2076 github.com/syumai/phpwasm2go/p145.Fn2076
func Fn2076(*base.Module, int32, int32)

//go:linkname Fn2083 github.com/syumai/phpwasm2go/p143.Fn2083
func Fn2083(*base.Module, int32, int32) int32

//go:linkname Fn2094 github.com/syumai/phpwasm2go/p137.Fn2094
func Fn2094(*base.Module, int32, int64)

//go:linkname Fn2399 github.com/syumai/phpwasm2go/p147.Fn2399
func Fn2399(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3054 github.com/syumai/phpwasm2go/p149.Fn3054
func Fn3054(*base.Module, int32, int32) int32

//go:linkname Fn3063 github.com/syumai/phpwasm2go/p149.Fn3063
func Fn3063(*base.Module, int32, int32) int32

//go:linkname Fn3327 github.com/syumai/phpwasm2go/p141.Fn3327
func Fn3327(*base.Module, int32, int32) int32

//go:linkname Fn3328 github.com/syumai/phpwasm2go/p149.Fn3328
func Fn3328(*base.Module, int32, int32, int32) int32

//go:linkname Fn3352 github.com/syumai/phpwasm2go/p151.Fn3352
func Fn3352(*base.Module, int32, int32, int32)

//go:linkname Fn3525 github.com/syumai/phpwasm2go/p101.Fn3525
func Fn3525(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3566 github.com/syumai/phpwasm2go/p150.Fn3566
func Fn3566(*base.Module, int32, int32)

//go:linkname Fn3696 github.com/syumai/phpwasm2go/p143.Fn3696
func Fn3696(*base.Module, int32, int32, int32) int32

//go:linkname Fn3721 github.com/syumai/phpwasm2go/p144.Fn3721
func Fn3721(*base.Module, int32, int32) int32

//go:linkname Fn5562 github.com/syumai/phpwasm2go/p121.Fn5562
func Fn5562(*base.Module, int32, int32) int32

//go:linkname Fn5565 github.com/syumai/phpwasm2go/p137.Fn5565
func Fn5565(*base.Module, int32, int32) int32

//go:linkname Fn5578 github.com/syumai/phpwasm2go/p132.Fn5578
func Fn5578(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5590 github.com/syumai/phpwasm2go/p141.Fn5590
func Fn5590(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5625 github.com/syumai/phpwasm2go/p53.Fn5625
func Fn5625(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5877 github.com/syumai/phpwasm2go/p116.Fn5877
func Fn5877(*base.Module, int32, int32, int32)

//go:linkname Fn6292 github.com/syumai/phpwasm2go/p148.Fn6292
func Fn6292(*base.Module, int32, int32, int32) int32

//go:linkname Fn6577 github.com/syumai/phpwasm2go/p149.Fn6577
func Fn6577(*base.Module, int32)

//go:linkname Fn8208 github.com/syumai/phpwasm2go/p127.Fn8208
func Fn8208(*base.Module, int32, int32, int32)

//go:linkname Fn8419 github.com/syumai/phpwasm2go/p149.Fn8419
func Fn8419(*base.Module, int32, int32, int32)

//go:linkname Fn8427 github.com/syumai/phpwasm2go/p143.Fn8427
func Fn8427(*base.Module) int32

//go:linkname Fn8428 github.com/syumai/phpwasm2go/p148.Fn8428
func Fn8428(*base.Module, int32)

//go:linkname Fn8905 github.com/syumai/phpwasm2go/p150.Fn8905
func Fn8905(*base.Module, int32) int32

//go:linkname Fn9096 github.com/syumai/phpwasm2go/p152.Fn9096
func Fn9096(*base.Module, int32) int32

//go:linkname Fn9101 github.com/syumai/phpwasm2go/p117.Fn9101
func Fn9101(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9116 github.com/syumai/phpwasm2go/p43.Fn9116
func Fn9116(*base.Module) int32

//go:linkname Fn9128 github.com/syumai/phpwasm2go/p80.Fn9128
func Fn9128(*base.Module)

//go:linkname Fn9157 github.com/syumai/phpwasm2go/p145.Fn9157
func Fn9157(*base.Module, int32, int32, int32) int32

//go:linkname Fn9234 github.com/syumai/phpwasm2go/p138.Fn9234
func Fn9234(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9288 github.com/syumai/phpwasm2go/p126.Fn9288
func Fn9288(*base.Module, int32)

//go:linkname Fn9315 github.com/syumai/phpwasm2go/p148.Fn9315
func Fn9315(*base.Module, int32)

//go:linkname Fn9409 github.com/syumai/phpwasm2go/p146.Fn9409
func Fn9409(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9411 github.com/syumai/phpwasm2go/p120.Fn9411
func Fn9411(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9423 github.com/syumai/phpwasm2go/p131.Fn9423
func Fn9423(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9425 github.com/syumai/phpwasm2go/p85.Fn9425
func Fn9425(*base.Module, int32, int32) int32

//go:linkname Fn9435 github.com/syumai/phpwasm2go/p144.Fn9435
func Fn9435(*base.Module, int32, int32, int32) int32

//go:linkname Fn9443 github.com/syumai/phpwasm2go/p147.Fn9443
func Fn9443(*base.Module, int32, int32, int32)

//go:linkname Fn9465 github.com/syumai/phpwasm2go/p77.Fn9465
func Fn9465(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9497 github.com/syumai/phpwasm2go/p136.Fn9497
func Fn9497(*base.Module, int32, int32, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9546 github.com/syumai/phpwasm2go/p139.Fn9546
func Fn9546(*base.Module) int32

//go:linkname Fn9547 github.com/syumai/phpwasm2go/p139.Fn9547
func Fn9547(*base.Module) int32

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9556 github.com/syumai/phpwasm2go/p138.Fn9556
func Fn9556(*base.Module) int32

//go:linkname Fn9567 github.com/syumai/phpwasm2go/p140.Fn9567
func Fn9567(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p143.Fn9579
func Fn9579(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p149.Fn9584
func Fn9584(*base.Module, int32, int32, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p148.Fn9587
func Fn9587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9606 github.com/syumai/phpwasm2go/p5.Fn9606
func Fn9606(*base.Module, int32) int32

//go:linkname Fn9609 github.com/syumai/phpwasm2go/p143.Fn9609
func Fn9609(*base.Module)

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9616 github.com/syumai/phpwasm2go/p137.Fn9616
func Fn9616(*base.Module, int32, int32, int32)

//go:linkname Fn9617 github.com/syumai/phpwasm2go/p151.Fn9617
func Fn9617(*base.Module, int32, int32, int32)

//go:linkname Fn9618 github.com/syumai/phpwasm2go/p151.Fn9618
func Fn9618(*base.Module, int32, int32, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32, int32) int32

//go:linkname Fn9641 github.com/syumai/phpwasm2go/p148.Fn9641
func Fn9641(*base.Module, int32, int32) int32

//go:linkname Fn9642 github.com/syumai/phpwasm2go/p145.Fn9642
func Fn9642(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9646 github.com/syumai/phpwasm2go/p145.Fn9646
func Fn9646(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9647 github.com/syumai/phpwasm2go/p145.Fn9647
func Fn9647(*base.Module, int32)

//go:linkname Fn9648 github.com/syumai/phpwasm2go/p151.Fn9648
func Fn9648(*base.Module, int32, int32, int32) int32

//go:linkname Fn9658 github.com/syumai/phpwasm2go/p93.Fn9658
func Fn9658(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p141.Fn9660
func Fn9660(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p142.Fn9661
func Fn9661(*base.Module, int32, int32, int32)

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p133.Fn9665
func Fn9665(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9668 github.com/syumai/phpwasm2go/p149.Fn9668
func Fn9668(*base.Module, int32, int32, int32)

//go:linkname Fn9673 github.com/syumai/phpwasm2go/p149.Fn9673
func Fn9673(*base.Module, int32, int32)

//go:linkname Fn9689 github.com/syumai/phpwasm2go/p56.Fn9689
func Fn9689(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9954 github.com/syumai/phpwasm2go/p149.Fn9954
func Fn9954(*base.Module, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10155 github.com/syumai/phpwasm2go/p139.Fn10155
func Fn10155(*base.Module, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10200 github.com/syumai/phpwasm2go/p147.Fn10200
func Fn10200(*base.Module) int32

//go:linkname Fn10208 github.com/syumai/phpwasm2go/p136.Fn10208
func Fn10208(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p151.Fn10211
func Fn10211(*base.Module, int32) int32

//go:linkname Fn10222 github.com/syumai/phpwasm2go/p112.Fn10222
func Fn10222(*base.Module) int32

//go:linkname Fn10234 github.com/syumai/phpwasm2go/p151.Fn10234
func Fn10234(*base.Module, int32)

//go:linkname Fn10236 github.com/syumai/phpwasm2go/p136.Fn10236
func Fn10236(*base.Module, int32, int32)

//go:linkname Fn10269 github.com/syumai/phpwasm2go/p112.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10270 github.com/syumai/phpwasm2go/p147.Fn10270
func Fn10270(*base.Module, int32, int32)

//go:linkname Fn10272 github.com/syumai/phpwasm2go/p80.Fn10272
func Fn10272(*base.Module, int32, int32, int32) int32

//go:linkname Fn10289 github.com/syumai/phpwasm2go/p92.Fn10289
func Fn10289(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10293 github.com/syumai/phpwasm2go/p134.Fn10293
func Fn10293(*base.Module, int32, int32) int32

//go:linkname Fn10520 github.com/syumai/phpwasm2go/p140.Fn10520
func Fn10520(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10539 github.com/syumai/phpwasm2go/p141.Fn10539
func Fn10539(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10540 github.com/syumai/phpwasm2go/p122.Fn10540
func Fn10540(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10551 github.com/syumai/phpwasm2go/p138.Fn10551
func Fn10551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10552 github.com/syumai/phpwasm2go/p139.Fn10552
func Fn10552(*base.Module, int32, int32, int32)

//go:linkname Fn10584 github.com/syumai/phpwasm2go/p147.Fn10584
func Fn10584(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10746 github.com/syumai/phpwasm2go/p114.Fn10746
func Fn10746(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11355 github.com/syumai/phpwasm2go/p138.Fn11355
func Fn11355(*base.Module, int32, int32, int32)

//go:linkname Fn11378 github.com/syumai/phpwasm2go/p140.Fn11378
func Fn11378(*base.Module)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p138.Fn11437
func Fn11437(*base.Module, int32) int32

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p132.Fn11440
func Fn11440(*base.Module, int32, int32) int32

//go:linkname Fn11443 github.com/syumai/phpwasm2go/p145.Fn11443
func Fn11443(*base.Module, int32)

//go:linkname Fn11446 github.com/syumai/phpwasm2go/p134.Fn11446
func Fn11446(*base.Module, int32, int32) int32

//go:linkname Fn11447 github.com/syumai/phpwasm2go/p73.Fn11447
func Fn11447(*base.Module, int32, int32) int32

//go:linkname Fn11458 github.com/syumai/phpwasm2go/p119.Fn11458
func Fn11458(*base.Module, int32, int32) int32

//go:linkname Fn11462 github.com/syumai/phpwasm2go/p34.Fn11462
func Fn11462(*base.Module, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p114.Fn11466
func Fn11466(*base.Module, int32, int32, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p128.Fn11469
func Fn11469(*base.Module, int32, int32) int32

//go:linkname Fn11473 github.com/syumai/phpwasm2go/p111.Fn11473
func Fn11473(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11481 github.com/syumai/phpwasm2go/p104.Fn11481
func Fn11481(*base.Module, int32, int32, int32) int32

//go:linkname Fn11703 github.com/syumai/phpwasm2go/p55.Fn11703
func Fn11703(*base.Module, int32) int32

//go:linkname Fn11708 github.com/syumai/phpwasm2go/p149.Fn11708
func Fn11708(*base.Module, int32)

//go:linkname Fn11713 github.com/syumai/phpwasm2go/p142.Fn11713
func Fn11713(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11754 github.com/syumai/phpwasm2go/p146.Fn11754
func Fn11754(*base.Module, int32, int32) int32

//go:linkname Fn11853 github.com/syumai/phpwasm2go/p102.Fn11853
func Fn11853(*base.Module, int32, int32) int32

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p124.Fn11862
func Fn11862(*base.Module, int32) int32

//go:linkname Fn11866 github.com/syumai/phpwasm2go/p124.Fn11866
func Fn11866(*base.Module, int32) int32

//go:linkname Fn11880 github.com/syumai/phpwasm2go/p134.Fn11880
func Fn11880(*base.Module, int32) int32

//go:linkname Fn11897 github.com/syumai/phpwasm2go/p81.Fn11897
func Fn11897(*base.Module, int32, int32) int32

//go:linkname Fn11914 github.com/syumai/phpwasm2go/p71.Fn11914
func Fn11914(*base.Module, int32)

//go:linkname Fn11916 github.com/syumai/phpwasm2go/p90.Fn11916
func Fn11916(*base.Module, int32)

//go:linkname Fn11928 github.com/syumai/phpwasm2go/p114.Fn11928
func Fn11928(*base.Module, int32, int32) int32

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p138.Fn11966
func Fn11966(*base.Module, int32, int32)

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12104 github.com/syumai/phpwasm2go/p148.Fn12104
func Fn12104(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12110 github.com/syumai/phpwasm2go/p151.Fn12110
func Fn12110(*base.Module, int32, int32)

//go:linkname Fn12155 github.com/syumai/phpwasm2go/p150.Fn12155
func Fn12155(*base.Module, int32, int32, int32) int32

//go:linkname Fn12196 github.com/syumai/phpwasm2go/p107.Fn12196
func Fn12196(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12217 github.com/syumai/phpwasm2go/p118.Fn12217
func Fn12217(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12218 github.com/syumai/phpwasm2go/p127.Fn12218
func Fn12218(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12317 github.com/syumai/phpwasm2go/p141.Fn12317
func Fn12317(*base.Module, int32)

//go:linkname Fn12392 github.com/syumai/phpwasm2go/p140.Fn12392
func Fn12392(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12395 github.com/syumai/phpwasm2go/p143.Fn12395
func Fn12395(*base.Module, int32, int32) int32

//go:linkname Fn12451 github.com/syumai/phpwasm2go/p136.Fn12451
func Fn12451(*base.Module, int32) int32

//go:linkname Fn12529 github.com/syumai/phpwasm2go/p133.Fn12529
func Fn12529(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p146.Fn12616
func Fn12616(*base.Module, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p147.Fn12619
func Fn12619(*base.Module, int32, int32) int32

//go:linkname Fn12630 github.com/syumai/phpwasm2go/p134.Fn12630
func Fn12630(*base.Module, int32, int32) int32

//go:linkname Fn12636 github.com/syumai/phpwasm2go/p128.Fn12636
func Fn12636(*base.Module, int32) int32

//go:linkname Fn12749 github.com/syumai/phpwasm2go/p84.Fn12749
func Fn12749(*base.Module, int32)

//go:linkname Fn12775 github.com/syumai/phpwasm2go/p144.Fn12775
func Fn12775(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12929 github.com/syumai/phpwasm2go/p144.Fn12929
func Fn12929(*base.Module, int32, int32, int32)

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p100.Fn12932
func Fn12932(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p86.Fn12941
func Fn12941(*base.Module, int32, int32, int32)

//go:linkname Fn13166 github.com/syumai/phpwasm2go/p75.Fn13166
func Fn13166(*base.Module, int32, int32) int32

//go:linkname Fn13168 github.com/syumai/phpwasm2go/p95.Fn13168
func Fn13168(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13169 github.com/syumai/phpwasm2go/p103.Fn13169
func Fn13169(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13172 github.com/syumai/phpwasm2go/p120.Fn13172
func Fn13172(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13176 github.com/syumai/phpwasm2go/p128.Fn13176
func Fn13176(*base.Module, int32, int32)

//go:linkname Fn13177 github.com/syumai/phpwasm2go/p89.Fn13177
func Fn13177(*base.Module, int32, int32)

//go:linkname Fn13179 github.com/syumai/phpwasm2go/p93.Fn13179
func Fn13179(*base.Module, int32) float64

//go:linkname Fn13320 github.com/syumai/phpwasm2go/p142.Fn13320
func Fn13320(*base.Module, int32, int32)

//go:linkname Fn13331 github.com/syumai/phpwasm2go/p150.Fn13331
func Fn13331(*base.Module, int32, int32, int32)

//go:linkname Fn13338 github.com/syumai/phpwasm2go/p123.Fn13338
func Fn13338(*base.Module, int32, int32, int32) int32

//go:linkname Fn13879 github.com/syumai/phpwasm2go/p151.Fn13879
func Fn13879(*base.Module, int32, int32, int32) int32

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p13.Fn13917
func Fn13917(*base.Module, int32, int32, int32)

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p74.Fn13920
func Fn13920(*base.Module, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p13.Fn13932
func Fn13932(*base.Module, int32, int32, int32)

//go:linkname Fn13937 github.com/syumai/phpwasm2go/p13.Fn13937
func Fn13937(*base.Module, int32, int32, int32)

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32) int32

//go:linkname Fn13969 github.com/syumai/phpwasm2go/p104.Fn13969
func Fn13969(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13974 github.com/syumai/phpwasm2go/p126.Fn13974
func Fn13974(*base.Module, int32)

//go:linkname Fn13979 github.com/syumai/phpwasm2go/p125.Fn13979
func Fn13979(*base.Module, int32) int32

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p80.Fn13985
func Fn13985(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14042 github.com/syumai/phpwasm2go/p130.Fn14042
func Fn14042(*base.Module, int32)

//go:linkname Fn14057 github.com/syumai/phpwasm2go/p134.Fn14057
func Fn14057(*base.Module, int32)

//go:linkname Fn14064 github.com/syumai/phpwasm2go/p126.Fn14064
func Fn14064(*base.Module, int32, int32, int64, int32, int32)

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p118.Fn14111
func Fn14111(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p144.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14179 github.com/syumai/phpwasm2go/p84.Fn14179
func Fn14179(*base.Module, int32, int32) int32

//go:linkname Fn14254 github.com/syumai/phpwasm2go/p109.Fn14254
func Fn14254(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14345 github.com/syumai/phpwasm2go/p68.Fn14345
func Fn14345(*base.Module, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p69.Fn14398
func Fn14398(*base.Module, int32, int32) int32

//go:linkname Fn14441 github.com/syumai/phpwasm2go/p83.Fn14441
func Fn14441(*base.Module, int32, int32, int32) int32

//go:linkname Fn14448 github.com/syumai/phpwasm2go/p149.Fn14448
func Fn14448(*base.Module, int32, int32)

//go:linkname Fn14455 github.com/syumai/phpwasm2go/p120.Fn14455
func Fn14455(*base.Module, int32)

//go:linkname Fn14456 github.com/syumai/phpwasm2go/p81.Fn14456
func Fn14456(*base.Module, int32, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p130.Fn14527
func Fn14527(*base.Module, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p15.Fn14547
func Fn14547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14626 github.com/syumai/phpwasm2go/p105.Fn14626
func Fn14626(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14759 github.com/syumai/phpwasm2go/p104.Fn14759
func Fn14759(*base.Module, int32, int32, int32) int32

//go:linkname Fn15119 github.com/syumai/phpwasm2go/p150.Fn15119
func Fn15119(*base.Module, int32, int32)

//go:linkname Fn15124 github.com/syumai/phpwasm2go/p148.Fn15124
func Fn15124(*base.Module, int32) int32

//go:linkname Fn15286 github.com/syumai/phpwasm2go/p130.Fn15286
func Fn15286(*base.Module, int32)

//go:linkname Fn15288 github.com/syumai/phpwasm2go/p94.Fn15288
func Fn15288(*base.Module, int32) int32

//go:linkname Fn15305 github.com/syumai/phpwasm2go/p124.Fn15305
func Fn15305(*base.Module, int32) int32

//go:linkname Fn15311 github.com/syumai/phpwasm2go/p143.Fn15311
func Fn15311(*base.Module, int32, int32) int32

//go:linkname Fn15312 github.com/syumai/phpwasm2go/p150.Fn15312
func Fn15312(*base.Module, int32, int32) int32

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p148.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15351 github.com/syumai/phpwasm2go/p144.Fn15351
func Fn15351(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15398 github.com/syumai/phpwasm2go/p151.Fn15398
func Fn15398(*base.Module) int32

//go:linkname Fn15399 github.com/syumai/phpwasm2go/p146.Fn15399
func Fn15399(*base.Module, int32)

//go:linkname Fn15832 github.com/syumai/phpwasm2go/p131.Fn15832
func Fn15832(*base.Module, int32, int32, int32) int32

//go:linkname Fn15907 github.com/syumai/phpwasm2go/p140.Fn15907
func Fn15907(*base.Module, int32, int32) int32

//go:linkname Fn15918 github.com/syumai/phpwasm2go/p144.Fn15918
func Fn15918(*base.Module, int32, int32) int32

//go:linkname Fn15925 github.com/syumai/phpwasm2go/p141.Fn15925
func Fn15925(*base.Module, int32, int32, int32) int32

//go:linkname Fn16000 github.com/syumai/phpwasm2go/p76.Fn16000
func Fn16000(*base.Module, int32, int32, int32)

//go:linkname Fn16045 github.com/syumai/phpwasm2go/p140.Fn16045
func Fn16045(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16046 github.com/syumai/phpwasm2go/p146.Fn16046
func Fn16046(*base.Module, int32)

//go:linkname Fn16047 github.com/syumai/phpwasm2go/p150.Fn16047
func Fn16047(*base.Module, int32) int32

//go:linkname Fn16049 github.com/syumai/phpwasm2go/p136.Fn16049
func Fn16049(*base.Module, int32) int32

//go:linkname Fn16179 github.com/syumai/phpwasm2go/p27.Fn16179
func Fn16179(*base.Module)

//go:linkname Fn16180 github.com/syumai/phpwasm2go/p27.Fn16180
func Fn16180(*base.Module, int32, int32, int32)

//go:linkname Fn16181 github.com/syumai/phpwasm2go/p27.Fn16181
func Fn16181(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16400 github.com/syumai/phpwasm2go/p149.Fn16400
func Fn16400(*base.Module, int32) int32

//go:linkname Fn16552 github.com/syumai/phpwasm2go/p148.Fn16552
func Fn16552(*base.Module, int32) int32

//go:linkname Fn16785 github.com/syumai/phpwasm2go/p134.Fn16785
func Fn16785(*base.Module, int32, int32) int32

//go:linkname Fn17003 github.com/syumai/phpwasm2go/p27.Fn17003
func Fn17003(*base.Module, int32, int32, int32) int32

//go:linkname Fn17004 github.com/syumai/phpwasm2go/p27.Fn17004
func Fn17004(*base.Module, int32, int32, int32) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p150.Fn17010
func Fn17010(*base.Module, int32, int32)

//go:linkname Fn17020 github.com/syumai/phpwasm2go/p148.Fn17020
func Fn17020(*base.Module, int32, int32) int32

//go:linkname Fn17036 github.com/syumai/phpwasm2go/p150.Fn17036
func Fn17036(*base.Module, int32) int32

//go:linkname Fn17038 github.com/syumai/phpwasm2go/p144.Fn17038
func Fn17038(*base.Module, int32, int32, int32) int32

//go:linkname Fn17040 github.com/syumai/phpwasm2go/p147.Fn17040
func Fn17040(*base.Module, int32) int32

//go:linkname Fn17042 github.com/syumai/phpwasm2go/p148.Fn17042
func Fn17042(*base.Module, int32) int32

//go:linkname Fn17043 github.com/syumai/phpwasm2go/p147.Fn17043
func Fn17043(*base.Module, int32) int32

//go:linkname Fn17044 github.com/syumai/phpwasm2go/p122.Fn17044
func Fn17044(*base.Module, int32, int64, int32) int32

//go:linkname Fn17047 github.com/syumai/phpwasm2go/p149.Fn17047
func Fn17047(*base.Module, int32)

//go:linkname Fn17277 github.com/syumai/phpwasm2go/p128.Fn17277
func Fn17277(*base.Module, int32) int32

//go:linkname Fn17457 github.com/syumai/phpwasm2go/p139.Fn17457
func Fn17457(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17462 github.com/syumai/phpwasm2go/p139.Fn17462
func Fn17462(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17552 github.com/syumai/phpwasm2go/p150.Fn17552
func Fn17552(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17554 github.com/syumai/phpwasm2go/p150.Fn17554
func Fn17554(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17622 github.com/syumai/phpwasm2go/p79.Fn17622
func Fn17622(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17623 github.com/syumai/phpwasm2go/p89.Fn17623
func Fn17623(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17634 github.com/syumai/phpwasm2go/p135.Fn17634
func Fn17634(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17638 github.com/syumai/phpwasm2go/p126.Fn17638
func Fn17638(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17641 github.com/syumai/phpwasm2go/p148.Fn17641
func Fn17641(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17655 github.com/syumai/phpwasm2go/p146.Fn17655
func Fn17655(*base.Module, int32, int32, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p27.Fn17710
func Fn17710(*base.Module, int32, int32) int32

//go:linkname Fn17763 github.com/syumai/phpwasm2go/p146.Fn17763
func Fn17763(*base.Module, int32, int32) int32

//go:linkname Fn17764 github.com/syumai/phpwasm2go/p150.Fn17764
func Fn17764(*base.Module, int32, int32)

//go:linkname Fn17781 github.com/syumai/phpwasm2go/p151.Fn17781
func Fn17781(*base.Module, int32)

//go:linkname Fn17783 github.com/syumai/phpwasm2go/p151.Fn17783
func Fn17783(*base.Module, int32)

//go:linkname Fn17803 github.com/syumai/phpwasm2go/p118.Fn17803
func Fn17803(*base.Module, int32, int32, int32) int32

//go:linkname Fn17804 github.com/syumai/phpwasm2go/p123.Fn17804
func Fn17804(*base.Module, int32, int32) int32

//go:linkname Fn17948 github.com/syumai/phpwasm2go/p146.Fn17948
func Fn17948(*base.Module, int32, int32) int32

//go:linkname Fn17970 github.com/syumai/phpwasm2go/p151.Fn17970
func Fn17970(*base.Module, int32, int32) int32

//go:linkname Fn18010 github.com/syumai/phpwasm2go/p120.Fn18010
func Fn18010(*base.Module, int32, int32) int32

//go:linkname Fn18050 github.com/syumai/phpwasm2go/p151.Fn18050
func Fn18050(*base.Module, int32) int32

//go:linkname Fn18112 github.com/syumai/phpwasm2go/p111.Fn18112
func Fn18112(*base.Module, int32, int32, int32) int32

//go:linkname Fn18149 github.com/syumai/phpwasm2go/p148.Fn18149
func Fn18149(*base.Module, int32, int32) int32

//go:linkname Fn20061 github.com/syumai/phpwasm2go/p78.Fn20061
func Fn20061(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20062 github.com/syumai/phpwasm2go/p130.Fn20062
func Fn20062(*base.Module, int32) int32

//go:linkname Fn20063 github.com/syumai/phpwasm2go/p97.Fn20063
func Fn20063(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20363 github.com/syumai/phpwasm2go/p90.Fn20363
func Fn20363(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20737 github.com/syumai/phpwasm2go/p151.Fn20737
func Fn20737(*base.Module, int32, int32)

//go:linkname Fn20770 github.com/syumai/phpwasm2go/p146.Fn20770
func Fn20770(*base.Module, int32, int32) int32

//go:linkname Fn21602 github.com/syumai/phpwasm2go/p149.Fn21602
func Fn21602(*base.Module, int32, int32) int32

//go:linkname Fn21603 github.com/syumai/phpwasm2go/p150.Fn21603
func Fn21603(*base.Module, int32)

//go:linkname Fn21644 github.com/syumai/phpwasm2go/p141.Fn21644
func Fn21644(*base.Module, int32, int32) int32

//go:linkname Fn21807 github.com/syumai/phpwasm2go/p46.Fn21807
func Fn21807(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21875 github.com/syumai/phpwasm2go/p123.Fn21875
func Fn21875(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn21986 github.com/syumai/phpwasm2go/p150.Fn21986
func Fn21986(*base.Module, int32, int32) int32

//go:linkname Fn22117 github.com/syumai/phpwasm2go/p128.Fn22117
func Fn22117(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22129 github.com/syumai/phpwasm2go/p106.Fn22129
func Fn22129(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22148 github.com/syumai/phpwasm2go/p142.Fn22148
func Fn22148(*base.Module, int32, int32) int32

//go:linkname Fn22434 github.com/syumai/phpwasm2go/p53.Fn22434
func Fn22434(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22438 github.com/syumai/phpwasm2go/p151.Fn22438
func Fn22438(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22783 github.com/syumai/phpwasm2go/p126.Fn22783
func Fn22783(*base.Module, int32, int32) int32

//go:linkname Fn22785 github.com/syumai/phpwasm2go/p151.Fn22785
func Fn22785(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22804 github.com/syumai/phpwasm2go/p130.Fn22804
func Fn22804(*base.Module, int32, int32, int32)

//go:linkname Fn22904 github.com/syumai/phpwasm2go/p133.Fn22904
func Fn22904(*base.Module, int32) int32

//go:linkname Fn22999 github.com/syumai/phpwasm2go/p86.Fn22999
func Fn22999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p147.Fn23001
func Fn23001(*base.Module, int32)

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p122.Fn23011
func Fn23011(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p76.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23026 github.com/syumai/phpwasm2go/p137.Fn23026
func Fn23026(*base.Module, int32, int32) int32

//go:linkname Fn23052 github.com/syumai/phpwasm2go/p144.Fn23052
func Fn23052(*base.Module, int32, int32, int32)

//go:linkname Fn23053 github.com/syumai/phpwasm2go/p144.Fn23053
func Fn23053(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23054 github.com/syumai/phpwasm2go/p145.Fn23054
func Fn23054(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p145.Fn23056
func Fn23056(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p140.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23217 github.com/syumai/phpwasm2go/p145.Fn23217
func Fn23217(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23277 github.com/syumai/phpwasm2go/p150.Fn23277
func Fn23277(*base.Module, int32, int32, int32)

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p146.Fn23281
func Fn23281(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23282 github.com/syumai/phpwasm2go/p146.Fn23282
func Fn23282(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23773 github.com/syumai/phpwasm2go/p136.Fn23773
func Fn23773(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24079 github.com/syumai/phpwasm2go/p133.Fn24079
func Fn24079(*base.Module, int32, int32) int32

//go:linkname Fn24174 github.com/syumai/phpwasm2go/p41.Fn24174
func Fn24174(*base.Module, float64, int32, int32, int32, int32, int32)

//go:linkname Fn24338 github.com/syumai/phpwasm2go/p141.Fn24338
func Fn24338(*base.Module, int32, int32, int32)

//go:linkname Fn24339 github.com/syumai/phpwasm2go/p149.Fn24339
func Fn24339(*base.Module, int32, int32)

//go:linkname Fn24340 github.com/syumai/phpwasm2go/p143.Fn24340
func Fn24340(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25387 github.com/syumai/phpwasm2go/p144.Fn25387
func Fn25387(*base.Module, int32) int32

//go:linkname Fn25510 github.com/syumai/phpwasm2go/p142.Fn25510
func Fn25510(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25511 github.com/syumai/phpwasm2go/p132.Fn25511
func Fn25511(*base.Module, int32, int32, int32) int32

//go:linkname Fn25528 github.com/syumai/phpwasm2go/p125.Fn25528
func Fn25528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26026 github.com/syumai/phpwasm2go/p82.Fn26026
func Fn26026(*base.Module, int32, int32, int32)

//go:linkname Fn26075 github.com/syumai/phpwasm2go/p145.Fn26075
func Fn26075(*base.Module, int32) int32

//go:linkname Fn26079 github.com/syumai/phpwasm2go/p147.Fn26079
func Fn26079(*base.Module, int32) int64

//go:linkname Fn26087 github.com/syumai/phpwasm2go/p151.Fn26087
func Fn26087(*base.Module, int32, int64, int32) int32

//go:linkname Fn26104 github.com/syumai/phpwasm2go/p151.Fn26104
func Fn26104(*base.Module)

//go:linkname Fn26118 github.com/syumai/phpwasm2go/p143.Fn26118
func Fn26118(*base.Module, int32, int32) int32

//go:linkname Fn26165 github.com/syumai/phpwasm2go/p151.Fn26165
func Fn26165(*base.Module, int32) int32

//go:linkname Fn26167 github.com/syumai/phpwasm2go/p37.Fn26167
func Fn26167(*base.Module, int32, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p139.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p120.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26284 github.com/syumai/phpwasm2go/p142.Fn26284
func Fn26284(*base.Module, int32, int32, int32) int32

//go:linkname Fn26285 github.com/syumai/phpwasm2go/p143.Fn26285
func Fn26285(*base.Module, int32, int32, int32) int32

//go:linkname Fn26290 github.com/syumai/phpwasm2go/p134.Fn26290
func Fn26290(*base.Module, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26468 github.com/syumai/phpwasm2go/p137.Fn26468
func Fn26468(*base.Module, int32, int32) int32

//go:linkname Fn26521 github.com/syumai/phpwasm2go/p145.Fn26521
func Fn26521(*base.Module, int32, int32, int32) int32
