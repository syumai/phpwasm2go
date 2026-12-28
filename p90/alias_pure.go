//go:build !arm64 && !amd64

package p90

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p142.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p99.Fn1406
func Fn1406(*base.Module, int32, int32, int32)

//go:linkname Fn1407 github.com/syumai/phpwasm2go/p147.Fn1407
func Fn1407(*base.Module, int32, int32)

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p151.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p138.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1412 github.com/syumai/phpwasm2go/p146.Fn1412
func Fn1412(*base.Module, int32, int32) int32

//go:linkname Fn1416 github.com/syumai/phpwasm2go/p146.Fn1416
func Fn1416(*base.Module, int32, float64)

//go:linkname Fn2199 github.com/syumai/phpwasm2go/p144.Fn2199
func Fn2199(*base.Module)

//go:linkname Fn2253 github.com/syumai/phpwasm2go/p144.Fn2253
func Fn2253(*base.Module, int32, int32, int32) int32

//go:linkname Fn2254 github.com/syumai/phpwasm2go/p146.Fn2254
func Fn2254(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2290 github.com/syumai/phpwasm2go/p65.Fn2290
func Fn2290(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2307 github.com/syumai/phpwasm2go/p149.Fn2307
func Fn2307(*base.Module, int32) int32

//go:linkname Fn2308 github.com/syumai/phpwasm2go/p150.Fn2308
func Fn2308(*base.Module, int32) int32

//go:linkname Fn2309 github.com/syumai/phpwasm2go/p151.Fn2309
func Fn2309(*base.Module, int32)

//go:linkname Fn2686 github.com/syumai/phpwasm2go/p150.Fn2686
func Fn2686(*base.Module, int32, int32)

//go:linkname Fn2699 github.com/syumai/phpwasm2go/p150.Fn2699
func Fn2699(*base.Module, int32, int32) int32

//go:linkname Fn2976 github.com/syumai/phpwasm2go/p144.Fn2976
func Fn2976(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2977 github.com/syumai/phpwasm2go/p135.Fn2977
func Fn2977(*base.Module, int32, int32) int32

//go:linkname Fn3860 github.com/syumai/phpwasm2go/p148.Fn3860
func Fn3860(*base.Module, int32, int32)

//go:linkname Fn3863 github.com/syumai/phpwasm2go/p114.Fn3863
func Fn3863(*base.Module, int32, int32) int32

//go:linkname Fn3865 github.com/syumai/phpwasm2go/p137.Fn3865
func Fn3865(*base.Module, int32)

//go:linkname Fn3872 github.com/syumai/phpwasm2go/p135.Fn3872
func Fn3872(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3877 github.com/syumai/phpwasm2go/p69.Fn3877
func Fn3877(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4260 github.com/syumai/phpwasm2go/p130.Fn4260
func Fn4260(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4266 github.com/syumai/phpwasm2go/p150.Fn4266
func Fn4266(*base.Module, int32)

//go:linkname Fn4272 github.com/syumai/phpwasm2go/p151.Fn4272
func Fn4272(*base.Module, int32, int32)

//go:linkname Fn4274 github.com/syumai/phpwasm2go/p151.Fn4274
func Fn4274(*base.Module, int32, int32)

//go:linkname Fn4278 github.com/syumai/phpwasm2go/p150.Fn4278
func Fn4278(*base.Module) int32

//go:linkname Fn4443 github.com/syumai/phpwasm2go/p52.Fn4443
func Fn4443(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5527 github.com/syumai/phpwasm2go/p151.Fn5527
func Fn5527(*base.Module, int32) int32

//go:linkname Fn5930 github.com/syumai/phpwasm2go/p103.Fn5930
func Fn5930(*base.Module, int32, int32)

//go:linkname Fn5938 github.com/syumai/phpwasm2go/p146.Fn5938
func Fn5938(*base.Module, int32, int32, int32) int32

//go:linkname Fn5939 github.com/syumai/phpwasm2go/p135.Fn5939
func Fn5939(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5962 github.com/syumai/phpwasm2go/p124.Fn5962
func Fn5962(*base.Module, int32) int32

//go:linkname Fn5991 github.com/syumai/phpwasm2go/p72.Fn5991
func Fn5991(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6201 github.com/syumai/phpwasm2go/p151.Fn6201
func Fn6201(*base.Module, int32, int32) int32

//go:linkname Fn6202 github.com/syumai/phpwasm2go/p22.Fn6202
func Fn6202(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6278 github.com/syumai/phpwasm2go/p107.Fn6278
func Fn6278(*base.Module, int32) int32

//go:linkname Fn7167 github.com/syumai/phpwasm2go/p148.Fn7167
func Fn7167(*base.Module, int32, int32) int32

//go:linkname Fn7369 github.com/syumai/phpwasm2go/p135.Fn7369
func Fn7369(*base.Module, int32, int32, int32) int32

//go:linkname Fn7772 github.com/syumai/phpwasm2go/p146.Fn7772
func Fn7772(*base.Module, int32, int32) int32

//go:linkname Fn7776 github.com/syumai/phpwasm2go/p70.Fn7776
func Fn7776(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7777 github.com/syumai/phpwasm2go/p149.Fn7777
func Fn7777(*base.Module) int32

//go:linkname Fn7917 github.com/syumai/phpwasm2go/p54.Fn7917
func Fn7917(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8211 github.com/syumai/phpwasm2go/p127.Fn8211
func Fn8211(*base.Module, int32, int32, int32)

//go:linkname Fn8574 github.com/syumai/phpwasm2go/p140.Fn8574
func Fn8574(*base.Module, int32, int32) int32

//go:linkname Fn8576 github.com/syumai/phpwasm2go/p82.Fn8576
func Fn8576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8578 github.com/syumai/phpwasm2go/p151.Fn8578
func Fn8578(*base.Module) int32

//go:linkname Fn8586 github.com/syumai/phpwasm2go/p142.Fn8586
func Fn8586(*base.Module, int32, int32, int32) int32

//go:linkname Fn8587 github.com/syumai/phpwasm2go/p139.Fn8587
func Fn8587(*base.Module, int32, int32, int32) int32

//go:linkname Fn8588 github.com/syumai/phpwasm2go/p136.Fn8588
func Fn8588(*base.Module, int32, int32, int32) int32

//go:linkname Fn8589 github.com/syumai/phpwasm2go/p143.Fn8589
func Fn8589(*base.Module, int32, int32, int32) int32

//go:linkname Fn8590 github.com/syumai/phpwasm2go/p142.Fn8590
func Fn8590(*base.Module, int32, int32, int32) int32

//go:linkname Fn8591 github.com/syumai/phpwasm2go/p142.Fn8591
func Fn8591(*base.Module, int32, int32, int32) int32

//go:linkname Fn8618 github.com/syumai/phpwasm2go/p150.Fn8618
func Fn8618(*base.Module, int32) int32

//go:linkname Fn8622 github.com/syumai/phpwasm2go/p143.Fn8622
func Fn8622(*base.Module, int32, int32, int32) int32

//go:linkname Fn8633 github.com/syumai/phpwasm2go/p149.Fn8633
func Fn8633(*base.Module, int32, int32, int32) int32

//go:linkname Fn8748 github.com/syumai/phpwasm2go/p143.Fn8748
func Fn8748(*base.Module, int32) int32

//go:linkname Fn8769 github.com/syumai/phpwasm2go/p111.Fn8769
func Fn8769(*base.Module, int32)

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9377 github.com/syumai/phpwasm2go/p139.Fn9377
func Fn9377(*base.Module, int32) int32

//go:linkname Fn9405 github.com/syumai/phpwasm2go/p132.Fn9405
func Fn9405(*base.Module)

//go:linkname Fn9408 github.com/syumai/phpwasm2go/p144.Fn9408
func Fn9408(*base.Module, int32)

//go:linkname Fn9412 github.com/syumai/phpwasm2go/p146.Fn9412
func Fn9412(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9428 github.com/syumai/phpwasm2go/p85.Fn9428
func Fn9428(*base.Module, int32, int32) int32

//go:linkname Fn9443 github.com/syumai/phpwasm2go/p66.Fn9443
func Fn9443(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9453 github.com/syumai/phpwasm2go/p78.Fn9453
func Fn9453(*base.Module, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9558 github.com/syumai/phpwasm2go/p138.Fn9558
func Fn9558(*base.Module) int32

//go:linkname Fn9559 github.com/syumai/phpwasm2go/p138.Fn9559
func Fn9559(*base.Module) int32

//go:linkname Fn9570 github.com/syumai/phpwasm2go/p140.Fn9570
func Fn9570(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9609 github.com/syumai/phpwasm2go/p5.Fn9609
func Fn9609(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9619 github.com/syumai/phpwasm2go/p137.Fn9619
func Fn9619(*base.Module, int32, int32, int32)

//go:linkname Fn9620 github.com/syumai/phpwasm2go/p151.Fn9620
func Fn9620(*base.Module, int32, int32, int32)

//go:linkname Fn9621 github.com/syumai/phpwasm2go/p151.Fn9621
func Fn9621(*base.Module, int32, int32, int32)

//go:linkname Fn9626 github.com/syumai/phpwasm2go/p151.Fn9626
func Fn9626(*base.Module, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9636 github.com/syumai/phpwasm2go/p149.Fn9636
func Fn9636(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn9641 github.com/syumai/phpwasm2go/p146.Fn9641
func Fn9641(*base.Module, int32, int32) float64

//go:linkname Fn9644 github.com/syumai/phpwasm2go/p148.Fn9644
func Fn9644(*base.Module, int32, int32) int32

//go:linkname Fn9645 github.com/syumai/phpwasm2go/p145.Fn9645
func Fn9645(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9646 github.com/syumai/phpwasm2go/p151.Fn9646
func Fn9646(*base.Module, int32, int32, int32) int32

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p151.Fn9651
func Fn9651(*base.Module, int32, int32, int32) int32

//go:linkname Fn9653 github.com/syumai/phpwasm2go/p93.Fn9653
func Fn9653(*base.Module, int32) int32

//go:linkname Fn9655 github.com/syumai/phpwasm2go/p111.Fn9655
func Fn9655(*base.Module, int32, int32, int32) int32

//go:linkname Fn9656 github.com/syumai/phpwasm2go/p62.Fn9656
func Fn9656(*base.Module, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p109.Fn9660
func Fn9660(*base.Module, int32, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p93.Fn9661
func Fn9661(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9667 github.com/syumai/phpwasm2go/p140.Fn9667
func Fn9667(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9673 github.com/syumai/phpwasm2go/p149.Fn9673
func Fn9673(*base.Module, int32, int32, float64)

//go:linkname Fn9727 github.com/syumai/phpwasm2go/p148.Fn9727
func Fn9727(*base.Module, int32, int32)

//go:linkname Fn9954 github.com/syumai/phpwasm2go/p132.Fn9954
func Fn9954(*base.Module, int32, int32, int32) int32

//go:linkname Fn9955 github.com/syumai/phpwasm2go/p129.Fn9955
func Fn9955(*base.Module, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p133.Fn9956
func Fn9956(*base.Module, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9969 github.com/syumai/phpwasm2go/p142.Fn9969
func Fn9969(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10007 github.com/syumai/phpwasm2go/p28.Fn10007
func Fn10007(*base.Module, int32, int32)

//go:linkname Fn10009 github.com/syumai/phpwasm2go/p132.Fn10009
func Fn10009(*base.Module, int32, int32, int32) int32

//go:linkname Fn10014 github.com/syumai/phpwasm2go/p143.Fn10014
func Fn10014(*base.Module, int32)

//go:linkname Fn10016 github.com/syumai/phpwasm2go/p133.Fn10016
func Fn10016(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10021 github.com/syumai/phpwasm2go/p150.Fn10021
func Fn10021(*base.Module, int32)

//go:linkname Fn10022 github.com/syumai/phpwasm2go/p28.Fn10022
func Fn10022(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10024 github.com/syumai/phpwasm2go/p142.Fn10024
func Fn10024(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10026 github.com/syumai/phpwasm2go/p150.Fn10026
func Fn10026(*base.Module, int32) int32

//go:linkname Fn10027 github.com/syumai/phpwasm2go/p150.Fn10027
func Fn10027(*base.Module, int32) int32

//go:linkname Fn10038 github.com/syumai/phpwasm2go/p144.Fn10038
func Fn10038(*base.Module, int32) int32

//go:linkname Fn10040 github.com/syumai/phpwasm2go/p93.Fn10040
func Fn10040(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10047 github.com/syumai/phpwasm2go/p151.Fn10047
func Fn10047(*base.Module, int32) int32

//go:linkname Fn10076 github.com/syumai/phpwasm2go/p95.Fn10076
func Fn10076(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10077 github.com/syumai/phpwasm2go/p140.Fn10077
func Fn10077(*base.Module, int32) int32

//go:linkname Fn10078 github.com/syumai/phpwasm2go/p115.Fn10078
func Fn10078(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10079 github.com/syumai/phpwasm2go/p114.Fn10079
func Fn10079(*base.Module, int32, int32, int32)

//go:linkname Fn10080 github.com/syumai/phpwasm2go/p29.Fn10080
func Fn10080(*base.Module, int32, int32, int32) int32

//go:linkname Fn10081 github.com/syumai/phpwasm2go/p146.Fn10081
func Fn10081(*base.Module, int32) int32

//go:linkname Fn10158 github.com/syumai/phpwasm2go/p130.Fn10158
func Fn10158(*base.Module, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10196 github.com/syumai/phpwasm2go/p150.Fn10196
func Fn10196(*base.Module) int32

//go:linkname Fn10203 github.com/syumai/phpwasm2go/p147.Fn10203
func Fn10203(*base.Module) int32

//go:linkname Fn10207 github.com/syumai/phpwasm2go/p41.Fn10207
func Fn10207(*base.Module, int32, int32) int32

//go:linkname Fn10209 github.com/syumai/phpwasm2go/p131.Fn10209
func Fn10209(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10237 github.com/syumai/phpwasm2go/p151.Fn10237
func Fn10237(*base.Module, int32)

//go:linkname Fn10238 github.com/syumai/phpwasm2go/p149.Fn10238
func Fn10238(*base.Module, int32)

//go:linkname Fn10239 github.com/syumai/phpwasm2go/p136.Fn10239
func Fn10239(*base.Module, int32, int32)

//go:linkname Fn10250 github.com/syumai/phpwasm2go/p133.Fn10250
func Fn10250(*base.Module, int32)

//go:linkname Fn10253 github.com/syumai/phpwasm2go/p135.Fn10253
func Fn10253(*base.Module, int32, int32)

//go:linkname Fn10255 github.com/syumai/phpwasm2go/p151.Fn10255
func Fn10255(*base.Module)

//go:linkname Fn10263 github.com/syumai/phpwasm2go/p151.Fn10263
func Fn10263(*base.Module)

//go:linkname Fn10270 github.com/syumai/phpwasm2go/p128.Fn10270
func Fn10270(*base.Module, int32) int32

//go:linkname Fn10273 github.com/syumai/phpwasm2go/p147.Fn10273
func Fn10273(*base.Module, int32, int32)

//go:linkname Fn10282 github.com/syumai/phpwasm2go/p147.Fn10282
func Fn10282(*base.Module, int32)

//go:linkname Fn10290 github.com/syumai/phpwasm2go/p149.Fn10290
func Fn10290(*base.Module, int32)

//go:linkname Fn10296 github.com/syumai/phpwasm2go/p134.Fn10296
func Fn10296(*base.Module, int32, int32) int32

//go:linkname Fn10461 github.com/syumai/phpwasm2go/p144.Fn10461
func Fn10461(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10463 github.com/syumai/phpwasm2go/p151.Fn10463
func Fn10463(*base.Module)

//go:linkname Fn10472 github.com/syumai/phpwasm2go/p151.Fn10472
func Fn10472(*base.Module)

//go:linkname Fn11380 github.com/syumai/phpwasm2go/p99.Fn11380
func Fn11380(*base.Module, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p138.Fn11440
func Fn11440(*base.Module, int32) int32

//go:linkname Fn11446 github.com/syumai/phpwasm2go/p145.Fn11446
func Fn11446(*base.Module, int32)

//go:linkname Fn11448 github.com/syumai/phpwasm2go/p139.Fn11448
func Fn11448(*base.Module, int32)

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11474 github.com/syumai/phpwasm2go/p110.Fn11474
func Fn11474(*base.Module, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p97.Fn11485
func Fn11485(*base.Module, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p108.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11719 github.com/syumai/phpwasm2go/p134.Fn11719
func Fn11719(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p146.Fn11757
func Fn11757(*base.Module, int32, int32) int32

//go:linkname Fn11759 github.com/syumai/phpwasm2go/p124.Fn11759
func Fn11759(*base.Module, int32, int32, int32) int32

//go:linkname Fn11785 github.com/syumai/phpwasm2go/p147.Fn11785
func Fn11785(*base.Module, int32, int32) int32

//go:linkname Fn11808 github.com/syumai/phpwasm2go/p128.Fn11808
func Fn11808(*base.Module, int32)

//go:linkname Fn11861 github.com/syumai/phpwasm2go/p83.Fn11861
func Fn11861(*base.Module, int32)

//go:linkname Fn11868 github.com/syumai/phpwasm2go/p127.Fn11868
func Fn11868(*base.Module, int32) float64

//go:linkname Fn11900 github.com/syumai/phpwasm2go/p81.Fn11900
func Fn11900(*base.Module, int32, int32) int32

//go:linkname Fn11918 github.com/syumai/phpwasm2go/p150.Fn11918
func Fn11918(*base.Module, int32, int32, int32) int32

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12009 github.com/syumai/phpwasm2go/p144.Fn12009
func Fn12009(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p143.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12040 github.com/syumai/phpwasm2go/p139.Fn12040
func Fn12040(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12107 github.com/syumai/phpwasm2go/p148.Fn12107
func Fn12107(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn12113 github.com/syumai/phpwasm2go/p151.Fn12113
func Fn12113(*base.Module, int32, int32)

//go:linkname Fn12158 github.com/syumai/phpwasm2go/p150.Fn12158
func Fn12158(*base.Module, int32, int32, int32) int32

//go:linkname Fn12253 github.com/syumai/phpwasm2go/p127.Fn12253
func Fn12253(*base.Module, int32, int32, int32) int32

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p134.Fn12288
func Fn12288(*base.Module, int32, int32) int32

//go:linkname Fn12322 github.com/syumai/phpwasm2go/p149.Fn12322
func Fn12322(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12325 github.com/syumai/phpwasm2go/p139.Fn12325
func Fn12325(*base.Module, int32, int32, int32)

//go:linkname Fn12327 github.com/syumai/phpwasm2go/p129.Fn12327
func Fn12327(*base.Module, int32) int32

//go:linkname Fn12396 github.com/syumai/phpwasm2go/p139.Fn12396
func Fn12396(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p134.Fn12633
func Fn12633(*base.Module, int32, int32) int32

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p144.Fn12932
func Fn12932(*base.Module, int32, int32, int32)

//go:linkname Fn12934 github.com/syumai/phpwasm2go/p136.Fn12934
func Fn12934(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p100.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p125.Fn12937
func Fn12937(*base.Module, int32, int32) int32

//go:linkname Fn12940 github.com/syumai/phpwasm2go/p99.Fn12940
func Fn12940(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p86.Fn12944
func Fn12944(*base.Module, int32, int32, int32)

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p140.Fn12979
func Fn12979(*base.Module, int32, int32, int32) int32

//go:linkname Fn13068 github.com/syumai/phpwasm2go/p137.Fn13068
func Fn13068(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13095 github.com/syumai/phpwasm2go/p100.Fn13095
func Fn13095(*base.Module, int32) int32

//go:linkname Fn13179 github.com/syumai/phpwasm2go/p128.Fn13179
func Fn13179(*base.Module, int32, int32)

//go:linkname Fn13189 github.com/syumai/phpwasm2go/p144.Fn13189
func Fn13189(*base.Module, int32) int32

//go:linkname Fn13197 github.com/syumai/phpwasm2go/p143.Fn13197
func Fn13197(*base.Module, int32) int32

//go:linkname Fn13894 github.com/syumai/phpwasm2go/p119.Fn13894
func Fn13894(*base.Module, int32) int32

//go:linkname Fn13895 github.com/syumai/phpwasm2go/p125.Fn13895
func Fn13895(*base.Module, int32, int32) int32

//go:linkname Fn13912 github.com/syumai/phpwasm2go/p136.Fn13912
func Fn13912(*base.Module, int32, int32, int32)

//go:linkname Fn13915 github.com/syumai/phpwasm2go/p125.Fn13915
func Fn13915(*base.Module, int32) int32

//go:linkname Fn13916 github.com/syumai/phpwasm2go/p109.Fn13916
func Fn13916(*base.Module, int32) int32

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p31.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13930 github.com/syumai/phpwasm2go/p13.Fn13930
func Fn13930(*base.Module) int32

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13933 github.com/syumai/phpwasm2go/p118.Fn13933
func Fn13933(*base.Module, int32, int64) int32

//go:linkname Fn13938 github.com/syumai/phpwasm2go/p13.Fn13938
func Fn13938(*base.Module, int32, int32) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13950 github.com/syumai/phpwasm2go/p136.Fn13950
func Fn13950(*base.Module, int32, int32) int32

//go:linkname Fn13956 github.com/syumai/phpwasm2go/p121.Fn13956
func Fn13956(*base.Module, int32, int32) int32

//go:linkname Fn13977 github.com/syumai/phpwasm2go/p126.Fn13977
func Fn13977(*base.Module, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn13987 github.com/syumai/phpwasm2go/p150.Fn13987
func Fn13987(*base.Module, int32, int64)

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p80.Fn13988
func Fn13988(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14050 github.com/syumai/phpwasm2go/p151.Fn14050
func Fn14050(*base.Module, int32, int32) int32

//go:linkname Fn14060 github.com/syumai/phpwasm2go/p134.Fn14060
func Fn14060(*base.Module, int32)

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14139 github.com/syumai/phpwasm2go/p51.Fn14139
func Fn14139(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14230 github.com/syumai/phpwasm2go/p142.Fn14230
func Fn14230(*base.Module, int32, int32, int32) int32

//go:linkname Fn14251 github.com/syumai/phpwasm2go/p115.Fn14251
func Fn14251(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14252 github.com/syumai/phpwasm2go/p47.Fn14252
func Fn14252(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14253 github.com/syumai/phpwasm2go/p147.Fn14253
func Fn14253(*base.Module, int32)

//go:linkname Fn14254 github.com/syumai/phpwasm2go/p52.Fn14254
func Fn14254(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p132.Fn14542
func Fn14542(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p15.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14679 github.com/syumai/phpwasm2go/p78.Fn14679
func Fn14679(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15041 github.com/syumai/phpwasm2go/p142.Fn15041
func Fn15041(*base.Module, int32)

//go:linkname Fn15062 github.com/syumai/phpwasm2go/p144.Fn15062
func Fn15062(*base.Module, int32, int32, int32)

//go:linkname Fn15064 github.com/syumai/phpwasm2go/p137.Fn15064
func Fn15064(*base.Module, int32, int32, int32) int32

//go:linkname Fn15076 github.com/syumai/phpwasm2go/p146.Fn15076
func Fn15076(*base.Module, int32, int32) int32

//go:linkname Fn15080 github.com/syumai/phpwasm2go/p148.Fn15080
func Fn15080(*base.Module, int32)

//go:linkname Fn15082 github.com/syumai/phpwasm2go/p150.Fn15082
func Fn15082(*base.Module, int32) int32

//go:linkname Fn15106 github.com/syumai/phpwasm2go/p44.Fn15106
func Fn15106(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15127 github.com/syumai/phpwasm2go/p148.Fn15127
func Fn15127(*base.Module, int32) int32

//go:linkname Fn15150 github.com/syumai/phpwasm2go/p151.Fn15150
func Fn15150(*base.Module, int32, int32, int32) int32

//go:linkname Fn15168 github.com/syumai/phpwasm2go/p151.Fn15168
func Fn15168(*base.Module, int32)

//go:linkname Fn15219 github.com/syumai/phpwasm2go/p127.Fn15219
func Fn15219(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15235 github.com/syumai/phpwasm2go/p110.Fn15235
func Fn15235(*base.Module, int32, int32) int32

//go:linkname Fn15250 github.com/syumai/phpwasm2go/p150.Fn15250
func Fn15250(*base.Module, int32, int32, int32) int32

//go:linkname Fn15256 github.com/syumai/phpwasm2go/p144.Fn15256
func Fn15256(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15280 github.com/syumai/phpwasm2go/p115.Fn15280
func Fn15280(*base.Module, int32) int32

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

//go:linkname Fn15303 github.com/syumai/phpwasm2go/p44.Fn15303
func Fn15303(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15308 github.com/syumai/phpwasm2go/p124.Fn15308
func Fn15308(*base.Module, int32) int32

//go:linkname Fn15309 github.com/syumai/phpwasm2go/p143.Fn15309
func Fn15309(*base.Module, int32)

//go:linkname Fn15311 github.com/syumai/phpwasm2go/p144.Fn15311
func Fn15311(*base.Module, int32)

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p150.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15318 github.com/syumai/phpwasm2go/p148.Fn15318
func Fn15318(*base.Module, int32, int32) int32

//go:linkname Fn15350 github.com/syumai/phpwasm2go/p109.Fn15350
func Fn15350(*base.Module, int32, int32, int32) int32

//go:linkname Fn15353 github.com/syumai/phpwasm2go/p109.Fn15353
func Fn15353(*base.Module, int32, int32, int32) int32

//go:linkname Fn15377 github.com/syumai/phpwasm2go/p126.Fn15377
func Fn15377(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15388 github.com/syumai/phpwasm2go/p148.Fn15388
func Fn15388(*base.Module, int32, int32, int32) int32

//go:linkname Fn15398 github.com/syumai/phpwasm2go/p107.Fn15398
func Fn15398(*base.Module, int32, int32) int32

//go:linkname Fn15399 github.com/syumai/phpwasm2go/p107.Fn15399
func Fn15399(*base.Module, int32, int32) int32

//go:linkname Fn15479 github.com/syumai/phpwasm2go/p146.Fn15479
func Fn15479(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn15480 github.com/syumai/phpwasm2go/p151.Fn15480
func Fn15480(*base.Module, int32, int32) int32

//go:linkname Fn15483 github.com/syumai/phpwasm2go/p73.Fn15483
func Fn15483(*base.Module, int32, int32) int32

//go:linkname Fn15665 github.com/syumai/phpwasm2go/p132.Fn15665
func Fn15665(*base.Module, int32, int32, int32) int32

//go:linkname Fn15666 github.com/syumai/phpwasm2go/p102.Fn15666
func Fn15666(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16122 github.com/syumai/phpwasm2go/p143.Fn16122
func Fn16122(*base.Module, int32, int32, int32) int32

//go:linkname Fn16146 github.com/syumai/phpwasm2go/p148.Fn16146
func Fn16146(*base.Module, int32)

//go:linkname Fn16158 github.com/syumai/phpwasm2go/p57.Fn16158
func Fn16158(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16180 github.com/syumai/phpwasm2go/p107.Fn16180
func Fn16180(*base.Module, int32, int32)

//go:linkname Fn16182 github.com/syumai/phpwasm2go/p27.Fn16182
func Fn16182(*base.Module)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module, int32, int32, int32)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16186 github.com/syumai/phpwasm2go/p148.Fn16186
func Fn16186(*base.Module) int32

//go:linkname Fn16187 github.com/syumai/phpwasm2go/p121.Fn16187
func Fn16187(*base.Module) int32

//go:linkname Fn16189 github.com/syumai/phpwasm2go/p144.Fn16189
func Fn16189(*base.Module) int32

//go:linkname Fn16206 github.com/syumai/phpwasm2go/p147.Fn16206
func Fn16206(*base.Module, int32)

//go:linkname Fn16235 github.com/syumai/phpwasm2go/p149.Fn16235
func Fn16235(*base.Module, int32)

//go:linkname Fn16239 github.com/syumai/phpwasm2go/p151.Fn16239
func Fn16239(*base.Module) int32

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p150.Fn16240
func Fn16240(*base.Module, int32)

//go:linkname Fn16257 github.com/syumai/phpwasm2go/p150.Fn16257
func Fn16257(*base.Module, int32, int32, int32) int32

//go:linkname Fn16296 github.com/syumai/phpwasm2go/p35.Fn16296
func Fn16296(*base.Module, int32, int32, int32)

//go:linkname Fn16326 github.com/syumai/phpwasm2go/p151.Fn16326
func Fn16326(*base.Module, int32)

//go:linkname Fn16360 github.com/syumai/phpwasm2go/p149.Fn16360
func Fn16360(*base.Module, int32, int32) int32

//go:linkname Fn16384 github.com/syumai/phpwasm2go/p147.Fn16384
func Fn16384(*base.Module, int32, int32) int32

//go:linkname Fn16385 github.com/syumai/phpwasm2go/p136.Fn16385
func Fn16385(*base.Module, int32, int32) int32

//go:linkname Fn16400 github.com/syumai/phpwasm2go/p147.Fn16400
func Fn16400(*base.Module, int32, int32) int32

//go:linkname Fn16403 github.com/syumai/phpwasm2go/p149.Fn16403
func Fn16403(*base.Module, int32) int32

//go:linkname Fn16460 github.com/syumai/phpwasm2go/p147.Fn16460
func Fn16460(*base.Module, int32)

//go:linkname Fn16477 github.com/syumai/phpwasm2go/p147.Fn16477
func Fn16477(*base.Module, int32)

//go:linkname Fn16516 github.com/syumai/phpwasm2go/p45.Fn16516
func Fn16516(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16521 github.com/syumai/phpwasm2go/p116.Fn16521
func Fn16521(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16626 github.com/syumai/phpwasm2go/p102.Fn16626
func Fn16626(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16628 github.com/syumai/phpwasm2go/p141.Fn16628
func Fn16628(*base.Module) int32

//go:linkname Fn16629 github.com/syumai/phpwasm2go/p151.Fn16629
func Fn16629(*base.Module, int32, int32) int32

//go:linkname Fn16632 github.com/syumai/phpwasm2go/p146.Fn16632
func Fn16632(*base.Module, int32)

//go:linkname Fn16714 github.com/syumai/phpwasm2go/p140.Fn16714
func Fn16714(*base.Module, int32)

//go:linkname Fn16798 github.com/syumai/phpwasm2go/p126.Fn16798
func Fn16798(*base.Module, int32, int32) int32

//go:linkname Fn16803 github.com/syumai/phpwasm2go/p148.Fn16803
func Fn16803(*base.Module, int32) int32

//go:linkname Fn16819 github.com/syumai/phpwasm2go/p86.Fn16819
func Fn16819(*base.Module, int32) int32

//go:linkname Fn16826 github.com/syumai/phpwasm2go/p97.Fn16826
func Fn16826(*base.Module, int32, int32) int32

//go:linkname Fn16833 github.com/syumai/phpwasm2go/p96.Fn16833
func Fn16833(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p149.Fn17010
func Fn17010(*base.Module, int32, int32, int32)

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p150.Fn17013
func Fn17013(*base.Module, int32, int32)

//go:linkname Fn17020 github.com/syumai/phpwasm2go/p149.Fn17020
func Fn17020(*base.Module, int32) int32

//go:linkname Fn17023 github.com/syumai/phpwasm2go/p148.Fn17023
func Fn17023(*base.Module, int32, int32) int32

//go:linkname Fn17042 github.com/syumai/phpwasm2go/p146.Fn17042
func Fn17042(*base.Module, int32, int32, int32) int32

//go:linkname Fn17045 github.com/syumai/phpwasm2go/p148.Fn17045
func Fn17045(*base.Module, int32) int32

//go:linkname Fn17050 github.com/syumai/phpwasm2go/p149.Fn17050
func Fn17050(*base.Module, int32)

//go:linkname Fn17132 github.com/syumai/phpwasm2go/p118.Fn17132
func Fn17132(*base.Module, int32)

//go:linkname Fn17135 github.com/syumai/phpwasm2go/p148.Fn17135
func Fn17135(*base.Module, int32) int32

//go:linkname Fn17215 github.com/syumai/phpwasm2go/p124.Fn17215
func Fn17215(*base.Module, int32, int32, int32)

//go:linkname Fn17216 github.com/syumai/phpwasm2go/p77.Fn17216
func Fn17216(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17217 github.com/syumai/phpwasm2go/p83.Fn17217
func Fn17217(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17218 github.com/syumai/phpwasm2go/p86.Fn17218
func Fn17218(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17220 github.com/syumai/phpwasm2go/p96.Fn17220
func Fn17220(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17270 github.com/syumai/phpwasm2go/p126.Fn17270
func Fn17270(*base.Module, int32) int32

//go:linkname Fn17273 github.com/syumai/phpwasm2go/p151.Fn17273
func Fn17273(*base.Module, int32) int32

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p128.Fn17280
func Fn17280(*base.Module, int32) int32

//go:linkname Fn17422 github.com/syumai/phpwasm2go/p106.Fn17422
func Fn17422(*base.Module, int32, int32) int32

//go:linkname Fn17442 github.com/syumai/phpwasm2go/p150.Fn17442
func Fn17442(*base.Module, int32, int32, int32) int32

//go:linkname Fn17445 github.com/syumai/phpwasm2go/p131.Fn17445
func Fn17445(*base.Module, int32, int32) int32

//go:linkname Fn17446 github.com/syumai/phpwasm2go/p139.Fn17446
func Fn17446(*base.Module, int32)

//go:linkname Fn17447 github.com/syumai/phpwasm2go/p146.Fn17447
func Fn17447(*base.Module, int32, int32) int32

//go:linkname Fn17557 github.com/syumai/phpwasm2go/p151.Fn17557
func Fn17557(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17643 github.com/syumai/phpwasm2go/p85.Fn17643
func Fn17643(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17705 github.com/syumai/phpwasm2go/p150.Fn17705
func Fn17705(*base.Module, int32) int32

//go:linkname Fn17716 github.com/syumai/phpwasm2go/p144.Fn17716
func Fn17716(*base.Module, int32, int32)

//go:linkname Fn17766 github.com/syumai/phpwasm2go/p146.Fn17766
func Fn17766(*base.Module, int32, int32) int32

//go:linkname Fn17767 github.com/syumai/phpwasm2go/p150.Fn17767
func Fn17767(*base.Module, int32, int32)

//go:linkname Fn17929 github.com/syumai/phpwasm2go/p54.Fn17929
func Fn17929(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17932 github.com/syumai/phpwasm2go/p151.Fn17932
func Fn17932(*base.Module, int32)

//go:linkname Fn18015 github.com/syumai/phpwasm2go/p81.Fn18015
func Fn18015(*base.Module, int32) int32

//go:linkname Fn18203 github.com/syumai/phpwasm2go/p131.Fn18203
func Fn18203(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19614 github.com/syumai/phpwasm2go/p139.Fn19614
func Fn19614(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19619 github.com/syumai/phpwasm2go/p151.Fn19619
func Fn19619(*base.Module, int32) int32

//go:linkname Fn19620 github.com/syumai/phpwasm2go/p143.Fn19620
func Fn19620(*base.Module, int32) int32

//go:linkname Fn20155 github.com/syumai/phpwasm2go/p132.Fn20155
func Fn20155(*base.Module, int32) int32

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p151.Fn20723
func Fn20723(*base.Module, int32, int32)

//go:linkname Fn20726 github.com/syumai/phpwasm2go/p132.Fn20726
func Fn20726(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20728 github.com/syumai/phpwasm2go/p124.Fn20728
func Fn20728(*base.Module, int32, int32) int32

//go:linkname Fn20779 github.com/syumai/phpwasm2go/p138.Fn20779
func Fn20779(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20795 github.com/syumai/phpwasm2go/p139.Fn20795
func Fn20795(*base.Module, int32, int32) int32

//go:linkname Fn20796 github.com/syumai/phpwasm2go/p148.Fn20796
func Fn20796(*base.Module, int32, int32) int32

//go:linkname Fn20803 github.com/syumai/phpwasm2go/p150.Fn20803
func Fn20803(*base.Module, int32, int32, int32) int32

//go:linkname Fn20804 github.com/syumai/phpwasm2go/p127.Fn20804
func Fn20804(*base.Module, int32, int32) int32

//go:linkname Fn20805 github.com/syumai/phpwasm2go/p148.Fn20805
func Fn20805(*base.Module, int32, int32)

//go:linkname Fn20806 github.com/syumai/phpwasm2go/p149.Fn20806
func Fn20806(*base.Module, int32)

//go:linkname Fn20816 github.com/syumai/phpwasm2go/p103.Fn20816
func Fn20816(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p151.Fn21969
func Fn21969(*base.Module, int32) int32

//go:linkname Fn21971 github.com/syumai/phpwasm2go/p94.Fn21971
func Fn21971(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22549 github.com/syumai/phpwasm2go/p140.Fn22549
func Fn22549(*base.Module, int32, int32)

//go:linkname Fn22552 github.com/syumai/phpwasm2go/p123.Fn22552
func Fn22552(*base.Module, int32)

//go:linkname Fn22580 github.com/syumai/phpwasm2go/p144.Fn22580
func Fn22580(*base.Module, int32)

//go:linkname Fn22582 github.com/syumai/phpwasm2go/p57.Fn22582
func Fn22582(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22585 github.com/syumai/phpwasm2go/p119.Fn22585
func Fn22585(*base.Module, int32, int32) int32

//go:linkname Fn22609 github.com/syumai/phpwasm2go/p70.Fn22609
func Fn22609(*base.Module, int32) int32

//go:linkname Fn22769 github.com/syumai/phpwasm2go/p148.Fn22769
func Fn22769(*base.Module, int32)

//go:linkname Fn22770 github.com/syumai/phpwasm2go/p149.Fn22770
func Fn22770(*base.Module, int32, int32) int32

//go:linkname Fn22774 github.com/syumai/phpwasm2go/p144.Fn22774
func Fn22774(*base.Module, int32, int32, int32) int32

//go:linkname Fn22786 github.com/syumai/phpwasm2go/p126.Fn22786
func Fn22786(*base.Module, int32, int32) int32

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p151.Fn22788
func Fn22788(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22807 github.com/syumai/phpwasm2go/p130.Fn22807
func Fn22807(*base.Module, int32, int32, int32)

//go:linkname Fn22813 github.com/syumai/phpwasm2go/p138.Fn22813
func Fn22813(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22824 github.com/syumai/phpwasm2go/p5.Fn22824
func Fn22824(*base.Module, int32, int32) int32

//go:linkname Fn22872 github.com/syumai/phpwasm2go/p140.Fn22872
func Fn22872(*base.Module, int32)

//go:linkname Fn22938 github.com/syumai/phpwasm2go/p133.Fn22938
func Fn22938(*base.Module, int32, int32) int32

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p76.Fn23018
func Fn23018(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23055 github.com/syumai/phpwasm2go/p144.Fn23055
func Fn23055(*base.Module, int32, int32, int32)

//go:linkname Fn23161 github.com/syumai/phpwasm2go/p140.Fn23161
func Fn23161(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23280 github.com/syumai/phpwasm2go/p150.Fn23280
func Fn23280(*base.Module, int32, int32, int32)

//go:linkname Fn23284 github.com/syumai/phpwasm2go/p146.Fn23284
func Fn23284(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23285 github.com/syumai/phpwasm2go/p146.Fn23285
func Fn23285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23289 github.com/syumai/phpwasm2go/p151.Fn23289
func Fn23289(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23291 github.com/syumai/phpwasm2go/p151.Fn23291
func Fn23291(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23313 github.com/syumai/phpwasm2go/p53.Fn23313
func Fn23313(*base.Module, int32, int64, int32) int32

//go:linkname Fn23450 github.com/syumai/phpwasm2go/p144.Fn23450
func Fn23450(*base.Module, int32, int32) float64

//go:linkname Fn23872 github.com/syumai/phpwasm2go/p126.Fn23872
func Fn23872(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23874 github.com/syumai/phpwasm2go/p145.Fn23874
func Fn23874(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24532 github.com/syumai/phpwasm2go/p80.Fn24532
func Fn24532(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25618 github.com/syumai/phpwasm2go/p150.Fn25618
func Fn25618(*base.Module, int32, int32) float64

//go:linkname Fn25639 github.com/syumai/phpwasm2go/p136.Fn25639
func Fn25639(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn25640 github.com/syumai/phpwasm2go/p151.Fn25640
func Fn25640(*base.Module, int32) int32

//go:linkname Fn26034 github.com/syumai/phpwasm2go/p147.Fn26034
func Fn26034(*base.Module, int32) int32

//go:linkname Fn26085 github.com/syumai/phpwasm2go/p146.Fn26085
func Fn26085(*base.Module, int32, int64, int32) int64

//go:linkname Fn26092 github.com/syumai/phpwasm2go/p151.Fn26092
func Fn26092(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26168 github.com/syumai/phpwasm2go/p151.Fn26168
func Fn26168(*base.Module, int32) int32

//go:linkname Fn26170 github.com/syumai/phpwasm2go/p37.Fn26170
func Fn26170(*base.Module, int32, int32) int32

//go:linkname Fn26182 github.com/syumai/phpwasm2go/p40.Fn26182
func Fn26182(*base.Module, float64, int32) int32

//go:linkname Fn26184 github.com/syumai/phpwasm2go/p135.Fn26184
func Fn26184(*base.Module, float64) float64

//go:linkname Fn26207 github.com/syumai/phpwasm2go/p134.Fn26207
func Fn26207(*base.Module, float64) float64

//go:linkname Fn26208 github.com/syumai/phpwasm2go/p115.Fn26208
func Fn26208(*base.Module, float64, float64, int32) float64

//go:linkname Fn26232 github.com/syumai/phpwasm2go/p149.Fn26232
func Fn26232(*base.Module, int32) int32

//go:linkname Fn26233 github.com/syumai/phpwasm2go/p125.Fn26233
func Fn26233(*base.Module, int32, int32, int32) int32

//go:linkname Fn26244 github.com/syumai/phpwasm2go/p139.Fn26244
func Fn26244(*base.Module, int32, int64, int32) int32

//go:linkname Fn26253 github.com/syumai/phpwasm2go/p45.Fn26253
func Fn26253(*base.Module, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p146.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26318 github.com/syumai/phpwasm2go/p143.Fn26318
func Fn26318(*base.Module, int32, int64, int64, int64, int64)
