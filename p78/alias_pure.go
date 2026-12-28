//go:build !arm64 && !amd64

package p78

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn500 github.com/syumai/phpwasm2go/p146.Fn500
func Fn500(*base.Module, int32, int32) int32

//go:linkname Fn595 github.com/syumai/phpwasm2go/p152.Fn595
func Fn595(*base.Module, int32)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p142.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p99.Fn1406
func Fn1406(*base.Module, int32, int32, int32)

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p151.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p138.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p137.Fn1413
func Fn1413(*base.Module, int32, int32) int32

//go:linkname Fn1417 github.com/syumai/phpwasm2go/p142.Fn1417
func Fn1417(*base.Module, int32, int32)

//go:linkname Fn1421 github.com/syumai/phpwasm2go/p149.Fn1421
func Fn1421(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1832 github.com/syumai/phpwasm2go/p150.Fn1832
func Fn1832(*base.Module, int32)

//go:linkname Fn2133 github.com/syumai/phpwasm2go/p151.Fn2133
func Fn2133(*base.Module, int32, int32, int32)

//go:linkname Fn2137 github.com/syumai/phpwasm2go/p152.Fn2137
func Fn2137(*base.Module, int32) int32

//go:linkname Fn2634 github.com/syumai/phpwasm2go/p149.Fn2634
func Fn2634(*base.Module, int32) int32

//go:linkname Fn2636 github.com/syumai/phpwasm2go/p55.Fn2636
func Fn2636(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2645 github.com/syumai/phpwasm2go/p151.Fn2645
func Fn2645(*base.Module, int32, int32) int32

//go:linkname Fn2646 github.com/syumai/phpwasm2go/p148.Fn2646
func Fn2646(*base.Module, int32)

//go:linkname Fn2653 github.com/syumai/phpwasm2go/p136.Fn2653
func Fn2653(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2659 github.com/syumai/phpwasm2go/p136.Fn2659
func Fn2659(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2670 github.com/syumai/phpwasm2go/p145.Fn2670
func Fn2670(*base.Module, int32, int32) int32

//go:linkname Fn2685 github.com/syumai/phpwasm2go/p146.Fn2685
func Fn2685(*base.Module, int32, int32, int32)

//go:linkname Fn2686 github.com/syumai/phpwasm2go/p150.Fn2686
func Fn2686(*base.Module, int32, int32)

//go:linkname Fn2959 github.com/syumai/phpwasm2go/p144.Fn2959
func Fn2959(*base.Module, int32, int32) int32

//go:linkname Fn3009 github.com/syumai/phpwasm2go/p143.Fn3009
func Fn3009(*base.Module, int32, int32)

//go:linkname Fn3013 github.com/syumai/phpwasm2go/p130.Fn3013
func Fn3013(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3183 github.com/syumai/phpwasm2go/p103.Fn3183
func Fn3183(*base.Module, int32, int32, int32)

//go:linkname Fn3232 github.com/syumai/phpwasm2go/p150.Fn3232
func Fn3232(*base.Module, int32, int32)

//go:linkname Fn3234 github.com/syumai/phpwasm2go/p149.Fn3234
func Fn3234(*base.Module, int32, int32, int32)

//go:linkname Fn4262 github.com/syumai/phpwasm2go/p136.Fn4262
func Fn4262(*base.Module, int32, int32, int32) int32

//go:linkname Fn4266 github.com/syumai/phpwasm2go/p150.Fn4266
func Fn4266(*base.Module, int32)

//go:linkname Fn4272 github.com/syumai/phpwasm2go/p151.Fn4272
func Fn4272(*base.Module, int32, int32)

//go:linkname Fn4278 github.com/syumai/phpwasm2go/p150.Fn4278
func Fn4278(*base.Module) int32

//go:linkname Fn4320 github.com/syumai/phpwasm2go/p140.Fn4320
func Fn4320(*base.Module, int32, int32)

//go:linkname Fn4461 github.com/syumai/phpwasm2go/p94.Fn4461
func Fn4461(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4550 github.com/syumai/phpwasm2go/p141.Fn4550
func Fn4550(*base.Module, int32, int32) int32

//go:linkname Fn6201 github.com/syumai/phpwasm2go/p151.Fn6201
func Fn6201(*base.Module, int32, int32) int32

//go:linkname Fn6218 github.com/syumai/phpwasm2go/p151.Fn6218
func Fn6218(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6243 github.com/syumai/phpwasm2go/p91.Fn6243
func Fn6243(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6273 github.com/syumai/phpwasm2go/p70.Fn6273
func Fn6273(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6276 github.com/syumai/phpwasm2go/p73.Fn6276
func Fn6276(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6534 github.com/syumai/phpwasm2go/p132.Fn6534
func Fn6534(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8362 github.com/syumai/phpwasm2go/p121.Fn8362
func Fn8362(*base.Module, int32)

//go:linkname Fn8811 github.com/syumai/phpwasm2go/p149.Fn8811
func Fn8811(*base.Module, int32, int32) int32

//go:linkname Fn8812 github.com/syumai/phpwasm2go/p140.Fn8812
func Fn8812(*base.Module, int32, int32) int32

//go:linkname Fn8813 github.com/syumai/phpwasm2go/p113.Fn8813
func Fn8813(*base.Module, int32, int32, int32) int32

//go:linkname Fn8814 github.com/syumai/phpwasm2go/p138.Fn8814
func Fn8814(*base.Module, int32, int32)

//go:linkname Fn8815 github.com/syumai/phpwasm2go/p145.Fn8815
func Fn8815(*base.Module, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9158 github.com/syumai/phpwasm2go/p113.Fn9158
func Fn9158(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9159 github.com/syumai/phpwasm2go/p147.Fn9159
func Fn9159(*base.Module, int32, int32, int32) int32

//go:linkname Fn9160 github.com/syumai/phpwasm2go/p145.Fn9160
func Fn9160(*base.Module, int32, int32, int32) int32

//go:linkname Fn9413 github.com/syumai/phpwasm2go/p145.Fn9413
func Fn9413(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9414 github.com/syumai/phpwasm2go/p120.Fn9414
func Fn9414(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9434 github.com/syumai/phpwasm2go/p117.Fn9434
func Fn9434(*base.Module, int32, int32, int32) int32

//go:linkname Fn9436 github.com/syumai/phpwasm2go/p146.Fn9436
func Fn9436(*base.Module, int32) int32

//go:linkname Fn9441 github.com/syumai/phpwasm2go/p146.Fn9441
func Fn9441(*base.Module, int32, int32) int32

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9559 github.com/syumai/phpwasm2go/p138.Fn9559
func Fn9559(*base.Module) int32

//go:linkname Fn9570 github.com/syumai/phpwasm2go/p140.Fn9570
func Fn9570(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p62.Fn9575
func Fn9575(*base.Module, int32, int32) int32

//go:linkname Fn9577 github.com/syumai/phpwasm2go/p141.Fn9577
func Fn9577(*base.Module, int32, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9586 github.com/syumai/phpwasm2go/p133.Fn9586
func Fn9586(*base.Module, int32) int32

//go:linkname Fn9590 github.com/syumai/phpwasm2go/p148.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9609 github.com/syumai/phpwasm2go/p5.Fn9609
func Fn9609(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32) int32

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p151.Fn9651
func Fn9651(*base.Module, int32, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p141.Fn9663
func Fn9663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p142.Fn9664
func Fn9664(*base.Module, int32, int32, int32)

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p141.Fn9665
func Fn9665(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9667 github.com/syumai/phpwasm2go/p140.Fn9667
func Fn9667(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9668 github.com/syumai/phpwasm2go/p133.Fn9668
func Fn9668(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9669 github.com/syumai/phpwasm2go/p134.Fn9669
func Fn9669(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9707 github.com/syumai/phpwasm2go/p150.Fn9707
func Fn9707(*base.Module, int32, int32, int32) int32

//go:linkname Fn9714 github.com/syumai/phpwasm2go/p113.Fn9714
func Fn9714(*base.Module, int32, int32) int32

//go:linkname Fn9718 github.com/syumai/phpwasm2go/p126.Fn9718
func Fn9718(*base.Module, int32, int32)

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10120 github.com/syumai/phpwasm2go/p146.Fn10120
func Fn10120(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10122 github.com/syumai/phpwasm2go/p151.Fn10122
func Fn10122(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10158 github.com/syumai/phpwasm2go/p130.Fn10158
func Fn10158(*base.Module, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10196 github.com/syumai/phpwasm2go/p150.Fn10196
func Fn10196(*base.Module) int32

//go:linkname Fn10209 github.com/syumai/phpwasm2go/p131.Fn10209
func Fn10209(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn10249 github.com/syumai/phpwasm2go/p141.Fn10249
func Fn10249(*base.Module)

//go:linkname Fn10255 github.com/syumai/phpwasm2go/p151.Fn10255
func Fn10255(*base.Module)

//go:linkname Fn10263 github.com/syumai/phpwasm2go/p151.Fn10263
func Fn10263(*base.Module)

//go:linkname Fn10265 github.com/syumai/phpwasm2go/p151.Fn10265
func Fn10265(*base.Module, int32, int32)

//go:linkname Fn10266 github.com/syumai/phpwasm2go/p151.Fn10266
func Fn10266(*base.Module, int32)

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p151.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10269 github.com/syumai/phpwasm2go/p102.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10270 github.com/syumai/phpwasm2go/p128.Fn10270
func Fn10270(*base.Module, int32) int32

//go:linkname Fn10273 github.com/syumai/phpwasm2go/p147.Fn10273
func Fn10273(*base.Module, int32, int32)

//go:linkname Fn10276 github.com/syumai/phpwasm2go/p123.Fn10276
func Fn10276(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10461 github.com/syumai/phpwasm2go/p144.Fn10461
func Fn10461(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10463 github.com/syumai/phpwasm2go/p151.Fn10463
func Fn10463(*base.Module)

//go:linkname Fn10468 github.com/syumai/phpwasm2go/p126.Fn10468
func Fn10468(*base.Module, int32, int32, int32) int32

//go:linkname Fn10472 github.com/syumai/phpwasm2go/p151.Fn10472
func Fn10472(*base.Module)

//go:linkname Fn10491 github.com/syumai/phpwasm2go/p132.Fn10491
func Fn10491(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10492 github.com/syumai/phpwasm2go/p109.Fn10492
func Fn10492(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11354 github.com/syumai/phpwasm2go/p121.Fn11354
func Fn11354(*base.Module, int32, int32, int32) int32

//go:linkname Fn11380 github.com/syumai/phpwasm2go/p99.Fn11380
func Fn11380(*base.Module, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11474 github.com/syumai/phpwasm2go/p110.Fn11474
func Fn11474(*base.Module, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p115.Fn11475
func Fn11475(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p97.Fn11485
func Fn11485(*base.Module, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p97.Fn11487
func Fn11487(*base.Module, int32, int32, int32) int32

//go:linkname Fn11489 github.com/syumai/phpwasm2go/p100.Fn11489
func Fn11489(*base.Module, int32, int32) int32

//go:linkname Fn11495 github.com/syumai/phpwasm2go/p88.Fn11495
func Fn11495(*base.Module, int32, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11606 github.com/syumai/phpwasm2go/p151.Fn11606
func Fn11606(*base.Module)

//go:linkname Fn11706 github.com/syumai/phpwasm2go/p55.Fn11706
func Fn11706(*base.Module, int32) int32

//go:linkname Fn11719 github.com/syumai/phpwasm2go/p134.Fn11719
func Fn11719(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11748 github.com/syumai/phpwasm2go/p121.Fn11748
func Fn11748(*base.Module, int32) int32

//go:linkname Fn11808 github.com/syumai/phpwasm2go/p128.Fn11808
func Fn11808(*base.Module, int32)

//go:linkname Fn11849 github.com/syumai/phpwasm2go/p87.Fn11849
func Fn11849(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p102.Fn11856
func Fn11856(*base.Module, int32, int32) int32

//go:linkname Fn11864 github.com/syumai/phpwasm2go/p149.Fn11864
func Fn11864(*base.Module, int32) int32

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p124.Fn11865
func Fn11865(*base.Module, int32) int32

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p124.Fn11869
func Fn11869(*base.Module, int32) int32

//go:linkname Fn11883 github.com/syumai/phpwasm2go/p134.Fn11883
func Fn11883(*base.Module, int32) int32

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn12113 github.com/syumai/phpwasm2go/p151.Fn12113
func Fn12113(*base.Module, int32, int32)

//go:linkname Fn12114 github.com/syumai/phpwasm2go/p147.Fn12114
func Fn12114(*base.Module, int32, int32)

//go:linkname Fn12115 github.com/syumai/phpwasm2go/p151.Fn12115
func Fn12115(*base.Module, int32, int32)

//go:linkname Fn12137 github.com/syumai/phpwasm2go/p148.Fn12137
func Fn12137(*base.Module, int32, int32) int32

//go:linkname Fn12343 github.com/syumai/phpwasm2go/p131.Fn12343
func Fn12343(*base.Module, int32, int32) int32

//go:linkname Fn12346 github.com/syumai/phpwasm2go/p12.Fn12346
func Fn12346(*base.Module, int32, int32) int32

//go:linkname Fn12436 github.com/syumai/phpwasm2go/p128.Fn12436
func Fn12436(*base.Module, int32, int32) int32

//go:linkname Fn12447 github.com/syumai/phpwasm2go/p132.Fn12447
func Fn12447(*base.Module, int32)

//go:linkname Fn12448 github.com/syumai/phpwasm2go/p129.Fn12448
func Fn12448(*base.Module, int32, int32) int32

//go:linkname Fn12589 github.com/syumai/phpwasm2go/p129.Fn12589
func Fn12589(*base.Module, int32) int32

//go:linkname Fn13312 github.com/syumai/phpwasm2go/p142.Fn13312
func Fn13312(*base.Module, int32, int32)

//go:linkname Fn13314 github.com/syumai/phpwasm2go/p150.Fn13314
func Fn13314(*base.Module, int32, int32)

//go:linkname Fn13321 github.com/syumai/phpwasm2go/p151.Fn13321
func Fn13321(*base.Module, int32, int32)

//go:linkname Fn13322 github.com/syumai/phpwasm2go/p146.Fn13322
func Fn13322(*base.Module, int32, int32)

//go:linkname Fn13323 github.com/syumai/phpwasm2go/p142.Fn13323
func Fn13323(*base.Module, int32, int32)

//go:linkname Fn13327 github.com/syumai/phpwasm2go/p149.Fn13327
func Fn13327(*base.Module, int32, int32)

//go:linkname Fn13330 github.com/syumai/phpwasm2go/p150.Fn13330
func Fn13330(*base.Module, int32, int32) int32

//go:linkname Fn13331 github.com/syumai/phpwasm2go/p136.Fn13331
func Fn13331(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13332 github.com/syumai/phpwasm2go/p148.Fn13332
func Fn13332(*base.Module, int32, int32) int32

//go:linkname Fn13334 github.com/syumai/phpwasm2go/p150.Fn13334
func Fn13334(*base.Module, int32, int32, int32)

//go:linkname Fn13341 github.com/syumai/phpwasm2go/p123.Fn13341
func Fn13341(*base.Module, int32, int32, int32) int32

//go:linkname Fn13882 github.com/syumai/phpwasm2go/p151.Fn13882
func Fn13882(*base.Module, int32, int32, int32) int32

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14015 github.com/syumai/phpwasm2go/p59.Fn14015
func Fn14015(*base.Module, int32, int32, int32) int32

//go:linkname Fn14022 github.com/syumai/phpwasm2go/p145.Fn14022
func Fn14022(*base.Module, int32) int32

//go:linkname Fn14026 github.com/syumai/phpwasm2go/p67.Fn14026
func Fn14026(*base.Module, int32, int32, int32) int32

//go:linkname Fn14031 github.com/syumai/phpwasm2go/p138.Fn14031
func Fn14031(*base.Module, int32, int32, int32) int32

//go:linkname Fn14032 github.com/syumai/phpwasm2go/p90.Fn14032
func Fn14032(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14033 github.com/syumai/phpwasm2go/p61.Fn14033
func Fn14033(*base.Module, int32, int32) int32

//go:linkname Fn14058 github.com/syumai/phpwasm2go/p126.Fn14058
func Fn14058(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14081 github.com/syumai/phpwasm2go/p140.Fn14081
func Fn14081(*base.Module, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14148 github.com/syumai/phpwasm2go/p91.Fn14148
func Fn14148(*base.Module, int32, int32) int32

//go:linkname Fn14280 github.com/syumai/phpwasm2go/p127.Fn14280
func Fn14280(*base.Module, int32, int32, int64) int32

//go:linkname Fn14426 github.com/syumai/phpwasm2go/p149.Fn14426
func Fn14426(*base.Module, int32, int32, int32)

//go:linkname Fn14455 github.com/syumai/phpwasm2go/p99.Fn14455
func Fn14455(*base.Module, int32, int32, int32)

//go:linkname Fn14458 github.com/syumai/phpwasm2go/p120.Fn14458
func Fn14458(*base.Module, int32)

//go:linkname Fn14562 github.com/syumai/phpwasm2go/p131.Fn14562
func Fn14562(*base.Module, int32, int32, int32)

//go:linkname Fn14629 github.com/syumai/phpwasm2go/p105.Fn14629
func Fn14629(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14631 github.com/syumai/phpwasm2go/p103.Fn14631
func Fn14631(*base.Module, int32) int32

//go:linkname Fn14753 github.com/syumai/phpwasm2go/p118.Fn14753
func Fn14753(*base.Module, int32) int32

//go:linkname Fn14754 github.com/syumai/phpwasm2go/p115.Fn14754
func Fn14754(*base.Module, int32, int32) int32

//go:linkname Fn15081 github.com/syumai/phpwasm2go/p150.Fn15081
func Fn15081(*base.Module, int32, int32, int32)

//go:linkname Fn15117 github.com/syumai/phpwasm2go/p151.Fn15117
func Fn15117(*base.Module, int32, int32, int32) int32

//go:linkname Fn15166 github.com/syumai/phpwasm2go/p151.Fn15166
func Fn15166(*base.Module, int32, int32, int32) int32

//go:linkname Fn15169 github.com/syumai/phpwasm2go/p143.Fn15169
func Fn15169(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15247 github.com/syumai/phpwasm2go/p150.Fn15247
func Fn15247(*base.Module, int32)

//go:linkname Fn15250 github.com/syumai/phpwasm2go/p150.Fn15250
func Fn15250(*base.Module, int32, int32, int32) int32

//go:linkname Fn15284 github.com/syumai/phpwasm2go/p148.Fn15284
func Fn15284(*base.Module, int32) int32

//go:linkname Fn15288 github.com/syumai/phpwasm2go/p118.Fn15288
func Fn15288(*base.Module, int32)

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p130.Fn15289
func Fn15289(*base.Module, int32)

//go:linkname Fn15291 github.com/syumai/phpwasm2go/p94.Fn15291
func Fn15291(*base.Module, int32) int32

//go:linkname Fn15301 github.com/syumai/phpwasm2go/p75.Fn15301
func Fn15301(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15309 github.com/syumai/phpwasm2go/p143.Fn15309
func Fn15309(*base.Module, int32)

//go:linkname Fn15311 github.com/syumai/phpwasm2go/p144.Fn15311
func Fn15311(*base.Module, int32)

//go:linkname Fn15313 github.com/syumai/phpwasm2go/p128.Fn15313
func Fn15313(*base.Module, int32) int32

//go:linkname Fn15314 github.com/syumai/phpwasm2go/p143.Fn15314
func Fn15314(*base.Module, int32, int32) int32

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p150.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15328 github.com/syumai/phpwasm2go/p138.Fn15328
func Fn15328(*base.Module, int32, int32) int32

//go:linkname Fn15353 github.com/syumai/phpwasm2go/p109.Fn15353
func Fn15353(*base.Module, int32, int32, int32) int32

//go:linkname Fn15354 github.com/syumai/phpwasm2go/p144.Fn15354
func Fn15354(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15365 github.com/syumai/phpwasm2go/p141.Fn15365
func Fn15365(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15382 github.com/syumai/phpwasm2go/p151.Fn15382
func Fn15382(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15388 github.com/syumai/phpwasm2go/p148.Fn15388
func Fn15388(*base.Module, int32, int32, int32) int32

//go:linkname Fn15673 github.com/syumai/phpwasm2go/p128.Fn15673
func Fn15673(*base.Module, int32, int32) int32

//go:linkname Fn15674 github.com/syumai/phpwasm2go/p87.Fn15674
func Fn15674(*base.Module, int32) int32

//go:linkname Fn15675 github.com/syumai/phpwasm2go/p122.Fn15675
func Fn15675(*base.Module, int32, int32) int32

//go:linkname Fn15676 github.com/syumai/phpwasm2go/p150.Fn15676
func Fn15676(*base.Module, int32, int32, int32) int32

//go:linkname Fn15685 github.com/syumai/phpwasm2go/p144.Fn15685
func Fn15685(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16125 github.com/syumai/phpwasm2go/p112.Fn16125
func Fn16125(*base.Module, int32, int32) int32

//go:linkname Fn16137 github.com/syumai/phpwasm2go/p146.Fn16137
func Fn16137(*base.Module, int32)

//go:linkname Fn16139 github.com/syumai/phpwasm2go/p151.Fn16139
func Fn16139(*base.Module, int32) int32

//go:linkname Fn16142 github.com/syumai/phpwasm2go/p144.Fn16142
func Fn16142(*base.Module, int32, int32, int32) int32

//go:linkname Fn16143 github.com/syumai/phpwasm2go/p111.Fn16143
func Fn16143(*base.Module, int32, int32, int32)

//go:linkname Fn16182 github.com/syumai/phpwasm2go/p27.Fn16182
func Fn16182(*base.Module)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module, int32, int32, int32)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16326 github.com/syumai/phpwasm2go/p151.Fn16326
func Fn16326(*base.Module, int32)

//go:linkname Fn16422 github.com/syumai/phpwasm2go/p149.Fn16422
func Fn16422(*base.Module, int32, int32) int32

//go:linkname Fn16427 github.com/syumai/phpwasm2go/p108.Fn16427
func Fn16427(*base.Module, int32, int32)

//go:linkname Fn16428 github.com/syumai/phpwasm2go/p141.Fn16428
func Fn16428(*base.Module, int32, int32) int32

//go:linkname Fn16429 github.com/syumai/phpwasm2go/p148.Fn16429
func Fn16429(*base.Module, int32)

//go:linkname Fn16455 github.com/syumai/phpwasm2go/p149.Fn16455
func Fn16455(*base.Module, int32)

//go:linkname Fn16481 github.com/syumai/phpwasm2go/p150.Fn16481
func Fn16481(*base.Module, int32, int32, int32) int32

//go:linkname Fn16521 github.com/syumai/phpwasm2go/p116.Fn16521
func Fn16521(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16525 github.com/syumai/phpwasm2go/p138.Fn16525
func Fn16525(*base.Module, int32) int32

//go:linkname Fn16526 github.com/syumai/phpwasm2go/p141.Fn16526
func Fn16526(*base.Module, int32) int32

//go:linkname Fn16528 github.com/syumai/phpwasm2go/p151.Fn16528
func Fn16528(*base.Module, int32, int32, int32) int32

//go:linkname Fn16529 github.com/syumai/phpwasm2go/p151.Fn16529
func Fn16529(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/phpwasm2go/p150.Fn16531
func Fn16531(*base.Module, int32, int32) int32

//go:linkname Fn16722 github.com/syumai/phpwasm2go/p52.Fn16722
func Fn16722(*base.Module, int32, int32) int32

//go:linkname Fn16798 github.com/syumai/phpwasm2go/p126.Fn16798
func Fn16798(*base.Module, int32, int32) int32

//go:linkname Fn16818 github.com/syumai/phpwasm2go/p128.Fn16818
func Fn16818(*base.Module, int32, int32) int32

//go:linkname Fn16819 github.com/syumai/phpwasm2go/p86.Fn16819
func Fn16819(*base.Module, int32) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p149.Fn17010
func Fn17010(*base.Module, int32, int32, int32)

//go:linkname Fn17012 github.com/syumai/phpwasm2go/p148.Fn17012
func Fn17012(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p150.Fn17013
func Fn17013(*base.Module, int32, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p148.Fn17093
func Fn17093(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17176 github.com/syumai/phpwasm2go/p148.Fn17176
func Fn17176(*base.Module, int32, int32, int32)

//go:linkname Fn17270 github.com/syumai/phpwasm2go/p126.Fn17270
func Fn17270(*base.Module, int32) int32

//go:linkname Fn17273 github.com/syumai/phpwasm2go/p151.Fn17273
func Fn17273(*base.Module, int32) int32

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p90.Fn17279
func Fn17279(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p128.Fn17280
func Fn17280(*base.Module, int32) int32

//go:linkname Fn17292 github.com/syumai/phpwasm2go/p129.Fn17292
func Fn17292(*base.Module, int32, int32, int32) int32

//go:linkname Fn17402 github.com/syumai/phpwasm2go/p152.Fn17402
func Fn17402(*base.Module, int32) int32

//go:linkname Fn17705 github.com/syumai/phpwasm2go/p150.Fn17705
func Fn17705(*base.Module, int32) int32

//go:linkname Fn17707 github.com/syumai/phpwasm2go/p27.Fn17707
func Fn17707(*base.Module, int32, int32, int32) int32

//go:linkname Fn17713 github.com/syumai/phpwasm2go/p27.Fn17713
func Fn17713(*base.Module, int32, int32) int32

//go:linkname Fn17716 github.com/syumai/phpwasm2go/p144.Fn17716
func Fn17716(*base.Module, int32, int32)

//go:linkname Fn17717 github.com/syumai/phpwasm2go/p151.Fn17717
func Fn17717(*base.Module, int32) int32

//go:linkname Fn17720 github.com/syumai/phpwasm2go/p148.Fn17720
func Fn17720(*base.Module, int32)

//go:linkname Fn17755 github.com/syumai/phpwasm2go/p134.Fn17755
func Fn17755(*base.Module, int32, int32) int32

//go:linkname Fn17891 github.com/syumai/phpwasm2go/p115.Fn17891
func Fn17891(*base.Module, int32, int32, int32) int32

//go:linkname Fn17972 github.com/syumai/phpwasm2go/p97.Fn17972
func Fn17972(*base.Module, int32, int32) int32

//go:linkname Fn18861 github.com/syumai/phpwasm2go/p79.Fn18861
func Fn18861(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19543 github.com/syumai/phpwasm2go/p93.Fn19543
func Fn19543(*base.Module, int32, int32) int32

//go:linkname Fn20068 github.com/syumai/phpwasm2go/p118.Fn20068
func Fn20068(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20069 github.com/syumai/phpwasm2go/p136.Fn20069
func Fn20069(*base.Module, int32, int32, int32)

//go:linkname Fn20458 github.com/syumai/phpwasm2go/p95.Fn20458
func Fn20458(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20459 github.com/syumai/phpwasm2go/p132.Fn20459
func Fn20459(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21928 github.com/syumai/phpwasm2go/p143.Fn21928
func Fn21928(*base.Module, int32) int32

//go:linkname Fn21964 github.com/syumai/phpwasm2go/p121.Fn21964
func Fn21964(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21968 github.com/syumai/phpwasm2go/p110.Fn21968
func Fn21968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn21988 github.com/syumai/phpwasm2go/p5.Fn21988
func Fn21988(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22002 github.com/syumai/phpwasm2go/p5.Fn22002
func Fn22002(*base.Module, int32, int32)

//go:linkname Fn22023 github.com/syumai/phpwasm2go/p123.Fn22023
func Fn22023(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22120 github.com/syumai/phpwasm2go/p128.Fn22120
func Fn22120(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22131 github.com/syumai/phpwasm2go/p139.Fn22131
func Fn22131(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22139 github.com/syumai/phpwasm2go/p51.Fn22139
func Fn22139(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22162 github.com/syumai/phpwasm2go/p150.Fn22162
func Fn22162(*base.Module, float64) int32

//go:linkname Fn22312 github.com/syumai/phpwasm2go/p150.Fn22312
func Fn22312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22313 github.com/syumai/phpwasm2go/p148.Fn22313
func Fn22313(*base.Module, int32) int32

//go:linkname Fn22315 github.com/syumai/phpwasm2go/p145.Fn22315
func Fn22315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22740 github.com/syumai/phpwasm2go/p137.Fn22740
func Fn22740(*base.Module, int32, int32) int32

//go:linkname Fn22769 github.com/syumai/phpwasm2go/p148.Fn22769
func Fn22769(*base.Module, int32)

//go:linkname Fn22779 github.com/syumai/phpwasm2go/p134.Fn22779
func Fn22779(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22791 github.com/syumai/phpwasm2go/p151.Fn22791
func Fn22791(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22907 github.com/syumai/phpwasm2go/p133.Fn22907
func Fn22907(*base.Module, int32) int32

//go:linkname Fn22916 github.com/syumai/phpwasm2go/p152.Fn22916
func Fn22916(*base.Module, int32) int32

//go:linkname Fn22917 github.com/syumai/phpwasm2go/p151.Fn22917
func Fn22917(*base.Module, int32, int32) int32

//go:linkname Fn22918 github.com/syumai/phpwasm2go/p151.Fn22918
func Fn22918(*base.Module, int32, int32) int32

//go:linkname Fn22920 github.com/syumai/phpwasm2go/p135.Fn22920
func Fn22920(*base.Module, int32, int32) int32

//go:linkname Fn22950 github.com/syumai/phpwasm2go/p133.Fn22950
func Fn22950(*base.Module, int32) int32

//go:linkname Fn22980 github.com/syumai/phpwasm2go/p134.Fn22980
func Fn22980(*base.Module, int32, int32, int32) int32

//go:linkname Fn22982 github.com/syumai/phpwasm2go/p142.Fn22982
func Fn22982(*base.Module, int32, int32, int32)

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p103.Fn23003
func Fn23003(*base.Module, int32, int32, int32) int32

//go:linkname Fn23009 github.com/syumai/phpwasm2go/p150.Fn23009
func Fn23009(*base.Module, int32, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p76.Fn23018
func Fn23018(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23027 github.com/syumai/phpwasm2go/p151.Fn23027
func Fn23027(*base.Module, int32, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p137.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23051 github.com/syumai/phpwasm2go/p102.Fn23051
func Fn23051(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23059 github.com/syumai/phpwasm2go/p145.Fn23059
func Fn23059(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p143.Fn23060
func Fn23060(*base.Module, int32, int32)

//go:linkname Fn23138 github.com/syumai/phpwasm2go/p140.Fn23138
func Fn23138(*base.Module, int32)

//go:linkname Fn23148 github.com/syumai/phpwasm2go/p132.Fn23148
func Fn23148(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23153 github.com/syumai/phpwasm2go/p129.Fn23153
func Fn23153(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23163 github.com/syumai/phpwasm2go/p5.Fn23163
func Fn23163(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23176 github.com/syumai/phpwasm2go/p5.Fn23176
func Fn23176(*base.Module, int32, int32, int32) int32

//go:linkname Fn23218 github.com/syumai/phpwasm2go/p113.Fn23218
func Fn23218(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23226 github.com/syumai/phpwasm2go/p150.Fn23226
func Fn23226(*base.Module, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23382 github.com/syumai/phpwasm2go/p149.Fn23382
func Fn23382(*base.Module, int32, int32) int32

//go:linkname Fn23436 github.com/syumai/phpwasm2go/p139.Fn23436
func Fn23436(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23454 github.com/syumai/phpwasm2go/p138.Fn23454
func Fn23454(*base.Module, int32, int32, int32) int32

//go:linkname Fn23650 github.com/syumai/phpwasm2go/p138.Fn23650
func Fn23650(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23651 github.com/syumai/phpwasm2go/p148.Fn23651
func Fn23651(*base.Module, int32)

//go:linkname Fn23778 github.com/syumai/phpwasm2go/p135.Fn23778
func Fn23778(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn23910 github.com/syumai/phpwasm2go/p142.Fn23910
func Fn23910(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23911 github.com/syumai/phpwasm2go/p140.Fn23911
func Fn23911(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23912 github.com/syumai/phpwasm2go/p139.Fn23912
func Fn23912(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn24595 github.com/syumai/phpwasm2go/p99.Fn24595
func Fn24595(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24631 github.com/syumai/phpwasm2go/p130.Fn24631
func Fn24631(*base.Module, int32, int32) int32

//go:linkname Fn24660 github.com/syumai/phpwasm2go/p151.Fn24660
func Fn24660(*base.Module, int32, int32, int32) int32

//go:linkname Fn24665 github.com/syumai/phpwasm2go/p151.Fn24665
func Fn24665(*base.Module, int32, int32) int32

//go:linkname Fn24668 github.com/syumai/phpwasm2go/p151.Fn24668
func Fn24668(*base.Module, int32, int32) int32

//go:linkname Fn24671 github.com/syumai/phpwasm2go/p151.Fn24671
func Fn24671(*base.Module, int32, int32, int32) int32

//go:linkname Fn26072 github.com/syumai/phpwasm2go/p130.Fn26072
func Fn26072(*base.Module, int32, int32, int32) int32

//go:linkname Fn26073 github.com/syumai/phpwasm2go/p71.Fn26073
func Fn26073(*base.Module, int32, int32, int32) int32

//go:linkname Fn26078 github.com/syumai/phpwasm2go/p145.Fn26078
func Fn26078(*base.Module, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26126 github.com/syumai/phpwasm2go/p144.Fn26126
func Fn26126(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26127 github.com/syumai/phpwasm2go/p144.Fn26127
func Fn26127(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26473 github.com/syumai/phpwasm2go/p138.Fn26473
func Fn26473(*base.Module, int32, int32) int32

//go:linkname Fn26561 github.com/syumai/phpwasm2go/p141.Fn26561
func Fn26561(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
