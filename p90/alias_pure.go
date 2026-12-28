//go:build !arm64 && !amd64

package p90

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1402 github.com/syumai/phpwasm2go/p142.Fn1402
func Fn1402(*base.Module, int32, int32, int32) int32

//go:linkname Fn1403 github.com/syumai/phpwasm2go/p99.Fn1403
func Fn1403(*base.Module, int32, int32, int32)

//go:linkname Fn1404 github.com/syumai/phpwasm2go/p147.Fn1404
func Fn1404(*base.Module, int32, int32)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p151.Fn1405
func Fn1405(*base.Module, int32, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p138.Fn1406
func Fn1406(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p145.Fn1409
func Fn1409(*base.Module, int32, int32) int32

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p146.Fn1413
func Fn1413(*base.Module, int32, float64)

//go:linkname Fn2196 github.com/syumai/phpwasm2go/p144.Fn2196
func Fn2196(*base.Module)

//go:linkname Fn2250 github.com/syumai/phpwasm2go/p144.Fn2250
func Fn2250(*base.Module, int32, int32, int32) int32

//go:linkname Fn2251 github.com/syumai/phpwasm2go/p146.Fn2251
func Fn2251(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2287 github.com/syumai/phpwasm2go/p65.Fn2287
func Fn2287(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2304 github.com/syumai/phpwasm2go/p149.Fn2304
func Fn2304(*base.Module, int32) int32

//go:linkname Fn2305 github.com/syumai/phpwasm2go/p150.Fn2305
func Fn2305(*base.Module, int32) int32

//go:linkname Fn2306 github.com/syumai/phpwasm2go/p151.Fn2306
func Fn2306(*base.Module, int32)

//go:linkname Fn2683 github.com/syumai/phpwasm2go/p150.Fn2683
func Fn2683(*base.Module, int32, int32)

//go:linkname Fn2696 github.com/syumai/phpwasm2go/p150.Fn2696
func Fn2696(*base.Module, int32, int32) int32

//go:linkname Fn2973 github.com/syumai/phpwasm2go/p144.Fn2973
func Fn2973(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2974 github.com/syumai/phpwasm2go/p135.Fn2974
func Fn2974(*base.Module, int32, int32) int32

//go:linkname Fn3857 github.com/syumai/phpwasm2go/p148.Fn3857
func Fn3857(*base.Module, int32, int32)

//go:linkname Fn3860 github.com/syumai/phpwasm2go/p114.Fn3860
func Fn3860(*base.Module, int32, int32) int32

//go:linkname Fn3862 github.com/syumai/phpwasm2go/p137.Fn3862
func Fn3862(*base.Module, int32)

//go:linkname Fn3869 github.com/syumai/phpwasm2go/p135.Fn3869
func Fn3869(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3874 github.com/syumai/phpwasm2go/p69.Fn3874
func Fn3874(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4257 github.com/syumai/phpwasm2go/p130.Fn4257
func Fn4257(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4263 github.com/syumai/phpwasm2go/p150.Fn4263
func Fn4263(*base.Module, int32)

//go:linkname Fn4269 github.com/syumai/phpwasm2go/p151.Fn4269
func Fn4269(*base.Module, int32, int32)

//go:linkname Fn4271 github.com/syumai/phpwasm2go/p151.Fn4271
func Fn4271(*base.Module, int32, int32)

//go:linkname Fn4275 github.com/syumai/phpwasm2go/p150.Fn4275
func Fn4275(*base.Module) int32

//go:linkname Fn4440 github.com/syumai/phpwasm2go/p52.Fn4440
func Fn4440(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5524 github.com/syumai/phpwasm2go/p151.Fn5524
func Fn5524(*base.Module, int32) int32

//go:linkname Fn5927 github.com/syumai/phpwasm2go/p103.Fn5927
func Fn5927(*base.Module, int32, int32)

//go:linkname Fn5935 github.com/syumai/phpwasm2go/p146.Fn5935
func Fn5935(*base.Module, int32, int32, int32) int32

//go:linkname Fn5936 github.com/syumai/phpwasm2go/p134.Fn5936
func Fn5936(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5959 github.com/syumai/phpwasm2go/p124.Fn5959
func Fn5959(*base.Module, int32) int32

//go:linkname Fn5988 github.com/syumai/phpwasm2go/p72.Fn5988
func Fn5988(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6198 github.com/syumai/phpwasm2go/p151.Fn6198
func Fn6198(*base.Module, int32, int32) int32

//go:linkname Fn6199 github.com/syumai/phpwasm2go/p22.Fn6199
func Fn6199(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6275 github.com/syumai/phpwasm2go/p107.Fn6275
func Fn6275(*base.Module, int32) int32

//go:linkname Fn7164 github.com/syumai/phpwasm2go/p148.Fn7164
func Fn7164(*base.Module, int32, int32) int32

//go:linkname Fn7366 github.com/syumai/phpwasm2go/p135.Fn7366
func Fn7366(*base.Module, int32, int32, int32) int32

//go:linkname Fn7769 github.com/syumai/phpwasm2go/p146.Fn7769
func Fn7769(*base.Module, int32, int32) int32

//go:linkname Fn7773 github.com/syumai/phpwasm2go/p70.Fn7773
func Fn7773(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7774 github.com/syumai/phpwasm2go/p149.Fn7774
func Fn7774(*base.Module) int32

//go:linkname Fn7914 github.com/syumai/phpwasm2go/p54.Fn7914
func Fn7914(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8208 github.com/syumai/phpwasm2go/p127.Fn8208
func Fn8208(*base.Module, int32, int32, int32)

//go:linkname Fn8571 github.com/syumai/phpwasm2go/p140.Fn8571
func Fn8571(*base.Module, int32, int32) int32

//go:linkname Fn8573 github.com/syumai/phpwasm2go/p82.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8575 github.com/syumai/phpwasm2go/p151.Fn8575
func Fn8575(*base.Module) int32

//go:linkname Fn8583 github.com/syumai/phpwasm2go/p142.Fn8583
func Fn8583(*base.Module, int32, int32, int32) int32

//go:linkname Fn8584 github.com/syumai/phpwasm2go/p139.Fn8584
func Fn8584(*base.Module, int32, int32, int32) int32

//go:linkname Fn8585 github.com/syumai/phpwasm2go/p136.Fn8585
func Fn8585(*base.Module, int32, int32, int32) int32

//go:linkname Fn8586 github.com/syumai/phpwasm2go/p143.Fn8586
func Fn8586(*base.Module, int32, int32, int32) int32

//go:linkname Fn8587 github.com/syumai/phpwasm2go/p142.Fn8587
func Fn8587(*base.Module, int32, int32, int32) int32

//go:linkname Fn8588 github.com/syumai/phpwasm2go/p142.Fn8588
func Fn8588(*base.Module, int32, int32, int32) int32

//go:linkname Fn8615 github.com/syumai/phpwasm2go/p150.Fn8615
func Fn8615(*base.Module, int32) int32

//go:linkname Fn8619 github.com/syumai/phpwasm2go/p143.Fn8619
func Fn8619(*base.Module, int32, int32, int32) int32

//go:linkname Fn8630 github.com/syumai/phpwasm2go/p149.Fn8630
func Fn8630(*base.Module, int32, int32, int32) int32

//go:linkname Fn8745 github.com/syumai/phpwasm2go/p143.Fn8745
func Fn8745(*base.Module, int32) int32

//go:linkname Fn8766 github.com/syumai/phpwasm2go/p111.Fn8766
func Fn8766(*base.Module, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9374 github.com/syumai/phpwasm2go/p139.Fn9374
func Fn9374(*base.Module, int32) int32

//go:linkname Fn9402 github.com/syumai/phpwasm2go/p132.Fn9402
func Fn9402(*base.Module)

//go:linkname Fn9405 github.com/syumai/phpwasm2go/p144.Fn9405
func Fn9405(*base.Module, int32)

//go:linkname Fn9409 github.com/syumai/phpwasm2go/p146.Fn9409
func Fn9409(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9425 github.com/syumai/phpwasm2go/p85.Fn9425
func Fn9425(*base.Module, int32, int32) int32

//go:linkname Fn9440 github.com/syumai/phpwasm2go/p66.Fn9440
func Fn9440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9450 github.com/syumai/phpwasm2go/p78.Fn9450
func Fn9450(*base.Module, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9546 github.com/syumai/phpwasm2go/p139.Fn9546
func Fn9546(*base.Module) int32

//go:linkname Fn9547 github.com/syumai/phpwasm2go/p139.Fn9547
func Fn9547(*base.Module) int32

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9555 github.com/syumai/phpwasm2go/p138.Fn9555
func Fn9555(*base.Module) int32

//go:linkname Fn9556 github.com/syumai/phpwasm2go/p138.Fn9556
func Fn9556(*base.Module) int32

//go:linkname Fn9567 github.com/syumai/phpwasm2go/p140.Fn9567
func Fn9567(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9606 github.com/syumai/phpwasm2go/p5.Fn9606
func Fn9606(*base.Module, int32) int32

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

//go:linkname Fn9623 github.com/syumai/phpwasm2go/p151.Fn9623
func Fn9623(*base.Module, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9633 github.com/syumai/phpwasm2go/p149.Fn9633
func Fn9633(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p146.Fn9638
func Fn9638(*base.Module, int32, int32) float64

//go:linkname Fn9641 github.com/syumai/phpwasm2go/p148.Fn9641
func Fn9641(*base.Module, int32, int32) int32

//go:linkname Fn9642 github.com/syumai/phpwasm2go/p145.Fn9642
func Fn9642(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9643 github.com/syumai/phpwasm2go/p151.Fn9643
func Fn9643(*base.Module, int32, int32, int32) int32

//go:linkname Fn9648 github.com/syumai/phpwasm2go/p151.Fn9648
func Fn9648(*base.Module, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p93.Fn9650
func Fn9650(*base.Module, int32) int32

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p111.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9653 github.com/syumai/phpwasm2go/p62.Fn9653
func Fn9653(*base.Module, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p109.Fn9657
func Fn9657(*base.Module, int32, int32) int32

//go:linkname Fn9658 github.com/syumai/phpwasm2go/p93.Fn9658
func Fn9658(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p140.Fn9664
func Fn9664(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9670 github.com/syumai/phpwasm2go/p149.Fn9670
func Fn9670(*base.Module, int32, int32, float64)

//go:linkname Fn9724 github.com/syumai/phpwasm2go/p148.Fn9724
func Fn9724(*base.Module, int32, int32)

//go:linkname Fn9951 github.com/syumai/phpwasm2go/p132.Fn9951
func Fn9951(*base.Module, int32, int32, int32) int32

//go:linkname Fn9952 github.com/syumai/phpwasm2go/p129.Fn9952
func Fn9952(*base.Module, int32, int32) int32

//go:linkname Fn9953 github.com/syumai/phpwasm2go/p133.Fn9953
func Fn9953(*base.Module, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10155 github.com/syumai/phpwasm2go/p139.Fn10155
func Fn10155(*base.Module, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10193 github.com/syumai/phpwasm2go/p150.Fn10193
func Fn10193(*base.Module) int32

//go:linkname Fn10200 github.com/syumai/phpwasm2go/p147.Fn10200
func Fn10200(*base.Module) int32

//go:linkname Fn10204 github.com/syumai/phpwasm2go/p41.Fn10204
func Fn10204(*base.Module, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p131.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10234 github.com/syumai/phpwasm2go/p151.Fn10234
func Fn10234(*base.Module, int32)

//go:linkname Fn10235 github.com/syumai/phpwasm2go/p149.Fn10235
func Fn10235(*base.Module, int32)

//go:linkname Fn10236 github.com/syumai/phpwasm2go/p136.Fn10236
func Fn10236(*base.Module, int32, int32)

//go:linkname Fn10247 github.com/syumai/phpwasm2go/p133.Fn10247
func Fn10247(*base.Module, int32)

//go:linkname Fn10250 github.com/syumai/phpwasm2go/p135.Fn10250
func Fn10250(*base.Module, int32, int32)

//go:linkname Fn10252 github.com/syumai/phpwasm2go/p151.Fn10252
func Fn10252(*base.Module)

//go:linkname Fn10260 github.com/syumai/phpwasm2go/p151.Fn10260
func Fn10260(*base.Module)

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p128.Fn10267
func Fn10267(*base.Module, int32) int32

//go:linkname Fn10270 github.com/syumai/phpwasm2go/p147.Fn10270
func Fn10270(*base.Module, int32, int32)

//go:linkname Fn10279 github.com/syumai/phpwasm2go/p147.Fn10279
func Fn10279(*base.Module, int32)

//go:linkname Fn10287 github.com/syumai/phpwasm2go/p149.Fn10287
func Fn10287(*base.Module, int32)

//go:linkname Fn10293 github.com/syumai/phpwasm2go/p134.Fn10293
func Fn10293(*base.Module, int32, int32) int32

//go:linkname Fn10458 github.com/syumai/phpwasm2go/p144.Fn10458
func Fn10458(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10460 github.com/syumai/phpwasm2go/p151.Fn10460
func Fn10460(*base.Module)

//go:linkname Fn10469 github.com/syumai/phpwasm2go/p151.Fn10469
func Fn10469(*base.Module)

//go:linkname Fn11377 github.com/syumai/phpwasm2go/p99.Fn11377
func Fn11377(*base.Module, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p138.Fn11437
func Fn11437(*base.Module, int32) int32

//go:linkname Fn11443 github.com/syumai/phpwasm2go/p145.Fn11443
func Fn11443(*base.Module, int32)

//go:linkname Fn11445 github.com/syumai/phpwasm2go/p139.Fn11445
func Fn11445(*base.Module, int32)

//go:linkname Fn11462 github.com/syumai/phpwasm2go/p34.Fn11462
func Fn11462(*base.Module, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p114.Fn11466
func Fn11466(*base.Module, int32, int32, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p119.Fn11471
func Fn11471(*base.Module, int32, int32) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p97.Fn11482
func Fn11482(*base.Module, int32, int32) int32

//go:linkname Fn11483 github.com/syumai/phpwasm2go/p108.Fn11483
func Fn11483(*base.Module, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p93.Fn11496
func Fn11496(*base.Module, int32)

//go:linkname Fn11716 github.com/syumai/phpwasm2go/p134.Fn11716
func Fn11716(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11754 github.com/syumai/phpwasm2go/p146.Fn11754
func Fn11754(*base.Module, int32, int32) int32

//go:linkname Fn11756 github.com/syumai/phpwasm2go/p124.Fn11756
func Fn11756(*base.Module, int32, int32, int32) int32

//go:linkname Fn11782 github.com/syumai/phpwasm2go/p147.Fn11782
func Fn11782(*base.Module, int32, int32) int32

//go:linkname Fn11805 github.com/syumai/phpwasm2go/p128.Fn11805
func Fn11805(*base.Module, int32)

//go:linkname Fn11858 github.com/syumai/phpwasm2go/p83.Fn11858
func Fn11858(*base.Module, int32)

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p127.Fn11865
func Fn11865(*base.Module, int32) float64

//go:linkname Fn11897 github.com/syumai/phpwasm2go/p81.Fn11897
func Fn11897(*base.Module, int32, int32) int32

//go:linkname Fn11915 github.com/syumai/phpwasm2go/p150.Fn11915
func Fn11915(*base.Module, int32, int32, int32) int32

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12006 github.com/syumai/phpwasm2go/p144.Fn12006
func Fn12006(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12034 github.com/syumai/phpwasm2go/p143.Fn12034
func Fn12034(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p139.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12110 github.com/syumai/phpwasm2go/p151.Fn12110
func Fn12110(*base.Module, int32, int32)

//go:linkname Fn12155 github.com/syumai/phpwasm2go/p150.Fn12155
func Fn12155(*base.Module, int32, int32, int32) int32

//go:linkname Fn12250 github.com/syumai/phpwasm2go/p127.Fn12250
func Fn12250(*base.Module, int32, int32, int32) int32

//go:linkname Fn12285 github.com/syumai/phpwasm2go/p134.Fn12285
func Fn12285(*base.Module, int32, int32) int32

//go:linkname Fn12319 github.com/syumai/phpwasm2go/p149.Fn12319
func Fn12319(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12322 github.com/syumai/phpwasm2go/p139.Fn12322
func Fn12322(*base.Module, int32, int32, int32)

//go:linkname Fn12324 github.com/syumai/phpwasm2go/p129.Fn12324
func Fn12324(*base.Module, int32) int32

//go:linkname Fn12393 github.com/syumai/phpwasm2go/p139.Fn12393
func Fn12393(*base.Module, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p146.Fn12616
func Fn12616(*base.Module, int32) int32

//go:linkname Fn12630 github.com/syumai/phpwasm2go/p134.Fn12630
func Fn12630(*base.Module, int32, int32) int32

//go:linkname Fn12929 github.com/syumai/phpwasm2go/p144.Fn12929
func Fn12929(*base.Module, int32, int32, int32)

//go:linkname Fn12931 github.com/syumai/phpwasm2go/p136.Fn12931
func Fn12931(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p100.Fn12932
func Fn12932(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12934 github.com/syumai/phpwasm2go/p125.Fn12934
func Fn12934(*base.Module, int32, int32) int32

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p99.Fn12937
func Fn12937(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p86.Fn12941
func Fn12941(*base.Module, int32, int32, int32)

//go:linkname Fn12976 github.com/syumai/phpwasm2go/p140.Fn12976
func Fn12976(*base.Module, int32, int32, int32) int32

//go:linkname Fn13065 github.com/syumai/phpwasm2go/p137.Fn13065
func Fn13065(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13092 github.com/syumai/phpwasm2go/p100.Fn13092
func Fn13092(*base.Module, int32) int32

//go:linkname Fn13176 github.com/syumai/phpwasm2go/p128.Fn13176
func Fn13176(*base.Module, int32, int32)

//go:linkname Fn13186 github.com/syumai/phpwasm2go/p144.Fn13186
func Fn13186(*base.Module, int32) int32

//go:linkname Fn13194 github.com/syumai/phpwasm2go/p143.Fn13194
func Fn13194(*base.Module, int32) int32

//go:linkname Fn13891 github.com/syumai/phpwasm2go/p119.Fn13891
func Fn13891(*base.Module, int32) int32

//go:linkname Fn13892 github.com/syumai/phpwasm2go/p125.Fn13892
func Fn13892(*base.Module, int32, int32) int32

//go:linkname Fn13909 github.com/syumai/phpwasm2go/p136.Fn13909
func Fn13909(*base.Module, int32, int32, int32)

//go:linkname Fn13912 github.com/syumai/phpwasm2go/p125.Fn13912
func Fn13912(*base.Module, int32) int32

//go:linkname Fn13913 github.com/syumai/phpwasm2go/p109.Fn13913
func Fn13913(*base.Module, int32) int32

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p13.Fn13917
func Fn13917(*base.Module, int32, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p13.Fn13927
func Fn13927(*base.Module) int32

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13930 github.com/syumai/phpwasm2go/p118.Fn13930
func Fn13930(*base.Module, int32, int64) int32

//go:linkname Fn13935 github.com/syumai/phpwasm2go/p13.Fn13935
func Fn13935(*base.Module, int32, int32) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p136.Fn13947
func Fn13947(*base.Module, int32, int32) int32

//go:linkname Fn13953 github.com/syumai/phpwasm2go/p121.Fn13953
func Fn13953(*base.Module, int32, int32) int32

//go:linkname Fn13974 github.com/syumai/phpwasm2go/p126.Fn13974
func Fn13974(*base.Module, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p150.Fn13984
func Fn13984(*base.Module, int32, int64)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p80.Fn13985
func Fn13985(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14047 github.com/syumai/phpwasm2go/p151.Fn14047
func Fn14047(*base.Module, int32, int32) int32

//go:linkname Fn14057 github.com/syumai/phpwasm2go/p134.Fn14057
func Fn14057(*base.Module, int32)

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14136 github.com/syumai/phpwasm2go/p51.Fn14136
func Fn14136(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14227 github.com/syumai/phpwasm2go/p142.Fn14227
func Fn14227(*base.Module, int32, int32, int32) int32

//go:linkname Fn14248 github.com/syumai/phpwasm2go/p115.Fn14248
func Fn14248(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14249 github.com/syumai/phpwasm2go/p47.Fn14249
func Fn14249(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14250 github.com/syumai/phpwasm2go/p147.Fn14250
func Fn14250(*base.Module, int32)

//go:linkname Fn14251 github.com/syumai/phpwasm2go/p52.Fn14251
func Fn14251(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14539 github.com/syumai/phpwasm2go/p132.Fn14539
func Fn14539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p15.Fn14547
func Fn14547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14676 github.com/syumai/phpwasm2go/p78.Fn14676
func Fn14676(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15038 github.com/syumai/phpwasm2go/p142.Fn15038
func Fn15038(*base.Module, int32)

//go:linkname Fn15059 github.com/syumai/phpwasm2go/p144.Fn15059
func Fn15059(*base.Module, int32, int32, int32)

//go:linkname Fn15061 github.com/syumai/phpwasm2go/p137.Fn15061
func Fn15061(*base.Module, int32, int32, int32) int32

//go:linkname Fn15073 github.com/syumai/phpwasm2go/p146.Fn15073
func Fn15073(*base.Module, int32, int32) int32

//go:linkname Fn15077 github.com/syumai/phpwasm2go/p148.Fn15077
func Fn15077(*base.Module, int32)

//go:linkname Fn15079 github.com/syumai/phpwasm2go/p150.Fn15079
func Fn15079(*base.Module, int32) int32

//go:linkname Fn15103 github.com/syumai/phpwasm2go/p44.Fn15103
func Fn15103(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15124 github.com/syumai/phpwasm2go/p148.Fn15124
func Fn15124(*base.Module, int32) int32

//go:linkname Fn15147 github.com/syumai/phpwasm2go/p151.Fn15147
func Fn15147(*base.Module, int32, int32, int32) int32

//go:linkname Fn15165 github.com/syumai/phpwasm2go/p151.Fn15165
func Fn15165(*base.Module, int32)

//go:linkname Fn15216 github.com/syumai/phpwasm2go/p127.Fn15216
func Fn15216(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15232 github.com/syumai/phpwasm2go/p110.Fn15232
func Fn15232(*base.Module, int32, int32) int32

//go:linkname Fn15247 github.com/syumai/phpwasm2go/p150.Fn15247
func Fn15247(*base.Module, int32, int32, int32) int32

//go:linkname Fn15253 github.com/syumai/phpwasm2go/p144.Fn15253
func Fn15253(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15277 github.com/syumai/phpwasm2go/p115.Fn15277
func Fn15277(*base.Module, int32) int32

//go:linkname Fn15281 github.com/syumai/phpwasm2go/p148.Fn15281
func Fn15281(*base.Module, int32) int32

//go:linkname Fn15285 github.com/syumai/phpwasm2go/p118.Fn15285
func Fn15285(*base.Module, int32)

//go:linkname Fn15286 github.com/syumai/phpwasm2go/p130.Fn15286
func Fn15286(*base.Module, int32)

//go:linkname Fn15288 github.com/syumai/phpwasm2go/p94.Fn15288
func Fn15288(*base.Module, int32) int32

//go:linkname Fn15298 github.com/syumai/phpwasm2go/p75.Fn15298
func Fn15298(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15300 github.com/syumai/phpwasm2go/p44.Fn15300
func Fn15300(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15305 github.com/syumai/phpwasm2go/p124.Fn15305
func Fn15305(*base.Module, int32) int32

//go:linkname Fn15306 github.com/syumai/phpwasm2go/p143.Fn15306
func Fn15306(*base.Module, int32)

//go:linkname Fn15308 github.com/syumai/phpwasm2go/p144.Fn15308
func Fn15308(*base.Module, int32)

//go:linkname Fn15312 github.com/syumai/phpwasm2go/p150.Fn15312
func Fn15312(*base.Module, int32, int32) int32

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p148.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15347 github.com/syumai/phpwasm2go/p109.Fn15347
func Fn15347(*base.Module, int32, int32, int32) int32

//go:linkname Fn15350 github.com/syumai/phpwasm2go/p109.Fn15350
func Fn15350(*base.Module, int32, int32, int32) int32

//go:linkname Fn15374 github.com/syumai/phpwasm2go/p126.Fn15374
func Fn15374(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15385 github.com/syumai/phpwasm2go/p148.Fn15385
func Fn15385(*base.Module, int32, int32, int32) int32

//go:linkname Fn15395 github.com/syumai/phpwasm2go/p107.Fn15395
func Fn15395(*base.Module, int32, int32) int32

//go:linkname Fn15396 github.com/syumai/phpwasm2go/p107.Fn15396
func Fn15396(*base.Module, int32, int32) int32

//go:linkname Fn15476 github.com/syumai/phpwasm2go/p146.Fn15476
func Fn15476(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn15477 github.com/syumai/phpwasm2go/p150.Fn15477
func Fn15477(*base.Module, int32, int32) int32

//go:linkname Fn15480 github.com/syumai/phpwasm2go/p73.Fn15480
func Fn15480(*base.Module, int32, int32) int32

//go:linkname Fn15662 github.com/syumai/phpwasm2go/p131.Fn15662
func Fn15662(*base.Module, int32, int32, int32) int32

//go:linkname Fn15663 github.com/syumai/phpwasm2go/p102.Fn15663
func Fn15663(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16119 github.com/syumai/phpwasm2go/p143.Fn16119
func Fn16119(*base.Module, int32, int32, int32) int32

//go:linkname Fn16143 github.com/syumai/phpwasm2go/p148.Fn16143
func Fn16143(*base.Module, int32)

//go:linkname Fn16155 github.com/syumai/phpwasm2go/p57.Fn16155
func Fn16155(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16177 github.com/syumai/phpwasm2go/p107.Fn16177
func Fn16177(*base.Module, int32, int32)

//go:linkname Fn16179 github.com/syumai/phpwasm2go/p27.Fn16179
func Fn16179(*base.Module)

//go:linkname Fn16180 github.com/syumai/phpwasm2go/p27.Fn16180
func Fn16180(*base.Module, int32, int32, int32)

//go:linkname Fn16181 github.com/syumai/phpwasm2go/p27.Fn16181
func Fn16181(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p148.Fn16183
func Fn16183(*base.Module) int32

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p121.Fn16184
func Fn16184(*base.Module) int32

//go:linkname Fn16186 github.com/syumai/phpwasm2go/p144.Fn16186
func Fn16186(*base.Module) int32

//go:linkname Fn16203 github.com/syumai/phpwasm2go/p147.Fn16203
func Fn16203(*base.Module, int32)

//go:linkname Fn16232 github.com/syumai/phpwasm2go/p149.Fn16232
func Fn16232(*base.Module, int32)

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p151.Fn16236
func Fn16236(*base.Module) int32

//go:linkname Fn16237 github.com/syumai/phpwasm2go/p150.Fn16237
func Fn16237(*base.Module, int32)

//go:linkname Fn16254 github.com/syumai/phpwasm2go/p150.Fn16254
func Fn16254(*base.Module, int32, int32, int32) int32

//go:linkname Fn16293 github.com/syumai/phpwasm2go/p35.Fn16293
func Fn16293(*base.Module, int32, int32, int32)

//go:linkname Fn16323 github.com/syumai/phpwasm2go/p151.Fn16323
func Fn16323(*base.Module, int32)

//go:linkname Fn16357 github.com/syumai/phpwasm2go/p149.Fn16357
func Fn16357(*base.Module, int32, int32) int32

//go:linkname Fn16381 github.com/syumai/phpwasm2go/p147.Fn16381
func Fn16381(*base.Module, int32, int32) int32

//go:linkname Fn16382 github.com/syumai/phpwasm2go/p136.Fn16382
func Fn16382(*base.Module, int32, int32) int32

//go:linkname Fn16397 github.com/syumai/phpwasm2go/p147.Fn16397
func Fn16397(*base.Module, int32, int32) int32

//go:linkname Fn16400 github.com/syumai/phpwasm2go/p149.Fn16400
func Fn16400(*base.Module, int32) int32

//go:linkname Fn16457 github.com/syumai/phpwasm2go/p147.Fn16457
func Fn16457(*base.Module, int32)

//go:linkname Fn16474 github.com/syumai/phpwasm2go/p147.Fn16474
func Fn16474(*base.Module, int32)

//go:linkname Fn16513 github.com/syumai/phpwasm2go/p45.Fn16513
func Fn16513(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16518 github.com/syumai/phpwasm2go/p116.Fn16518
func Fn16518(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16623 github.com/syumai/phpwasm2go/p102.Fn16623
func Fn16623(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16625 github.com/syumai/phpwasm2go/p141.Fn16625
func Fn16625(*base.Module) int32

//go:linkname Fn16626 github.com/syumai/phpwasm2go/p151.Fn16626
func Fn16626(*base.Module, int32, int32) int32

//go:linkname Fn16629 github.com/syumai/phpwasm2go/p146.Fn16629
func Fn16629(*base.Module, int32)

//go:linkname Fn16711 github.com/syumai/phpwasm2go/p140.Fn16711
func Fn16711(*base.Module, int32)

//go:linkname Fn16795 github.com/syumai/phpwasm2go/p126.Fn16795
func Fn16795(*base.Module, int32, int32) int32

//go:linkname Fn16800 github.com/syumai/phpwasm2go/p148.Fn16800
func Fn16800(*base.Module, int32) int32

//go:linkname Fn16816 github.com/syumai/phpwasm2go/p86.Fn16816
func Fn16816(*base.Module, int32) int32

//go:linkname Fn16823 github.com/syumai/phpwasm2go/p97.Fn16823
func Fn16823(*base.Module, int32, int32) int32

//go:linkname Fn16830 github.com/syumai/phpwasm2go/p96.Fn16830
func Fn16830(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17003 github.com/syumai/phpwasm2go/p27.Fn17003
func Fn17003(*base.Module, int32, int32, int32) int32

//go:linkname Fn17004 github.com/syumai/phpwasm2go/p27.Fn17004
func Fn17004(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p149.Fn17007
func Fn17007(*base.Module, int32, int32, int32)

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p150.Fn17010
func Fn17010(*base.Module, int32, int32)

//go:linkname Fn17017 github.com/syumai/phpwasm2go/p149.Fn17017
func Fn17017(*base.Module, int32) int32

//go:linkname Fn17020 github.com/syumai/phpwasm2go/p148.Fn17020
func Fn17020(*base.Module, int32, int32) int32

//go:linkname Fn17039 github.com/syumai/phpwasm2go/p146.Fn17039
func Fn17039(*base.Module, int32, int32, int32) int32

//go:linkname Fn17042 github.com/syumai/phpwasm2go/p148.Fn17042
func Fn17042(*base.Module, int32) int32

//go:linkname Fn17047 github.com/syumai/phpwasm2go/p149.Fn17047
func Fn17047(*base.Module, int32)

//go:linkname Fn17129 github.com/syumai/phpwasm2go/p118.Fn17129
func Fn17129(*base.Module, int32)

//go:linkname Fn17132 github.com/syumai/phpwasm2go/p148.Fn17132
func Fn17132(*base.Module, int32) int32

//go:linkname Fn17212 github.com/syumai/phpwasm2go/p124.Fn17212
func Fn17212(*base.Module, int32, int32, int32)

//go:linkname Fn17213 github.com/syumai/phpwasm2go/p77.Fn17213
func Fn17213(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17214 github.com/syumai/phpwasm2go/p83.Fn17214
func Fn17214(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17215 github.com/syumai/phpwasm2go/p86.Fn17215
func Fn17215(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17217 github.com/syumai/phpwasm2go/p96.Fn17217
func Fn17217(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17267 github.com/syumai/phpwasm2go/p126.Fn17267
func Fn17267(*base.Module, int32) int32

//go:linkname Fn17270 github.com/syumai/phpwasm2go/p151.Fn17270
func Fn17270(*base.Module, int32) int32

//go:linkname Fn17277 github.com/syumai/phpwasm2go/p128.Fn17277
func Fn17277(*base.Module, int32) int32

//go:linkname Fn17419 github.com/syumai/phpwasm2go/p106.Fn17419
func Fn17419(*base.Module, int32, int32) int32

//go:linkname Fn17439 github.com/syumai/phpwasm2go/p150.Fn17439
func Fn17439(*base.Module, int32, int32, int32) int32

//go:linkname Fn17442 github.com/syumai/phpwasm2go/p131.Fn17442
func Fn17442(*base.Module, int32, int32) int32

//go:linkname Fn17443 github.com/syumai/phpwasm2go/p139.Fn17443
func Fn17443(*base.Module, int32)

//go:linkname Fn17444 github.com/syumai/phpwasm2go/p146.Fn17444
func Fn17444(*base.Module, int32, int32) int32

//go:linkname Fn17554 github.com/syumai/phpwasm2go/p150.Fn17554
func Fn17554(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17640 github.com/syumai/phpwasm2go/p85.Fn17640
func Fn17640(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17702 github.com/syumai/phpwasm2go/p150.Fn17702
func Fn17702(*base.Module, int32) int32

//go:linkname Fn17713 github.com/syumai/phpwasm2go/p144.Fn17713
func Fn17713(*base.Module, int32, int32)

//go:linkname Fn17763 github.com/syumai/phpwasm2go/p146.Fn17763
func Fn17763(*base.Module, int32, int32) int32

//go:linkname Fn17764 github.com/syumai/phpwasm2go/p150.Fn17764
func Fn17764(*base.Module, int32, int32)

//go:linkname Fn17926 github.com/syumai/phpwasm2go/p54.Fn17926
func Fn17926(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17929 github.com/syumai/phpwasm2go/p151.Fn17929
func Fn17929(*base.Module, int32)

//go:linkname Fn18012 github.com/syumai/phpwasm2go/p81.Fn18012
func Fn18012(*base.Module, int32) int32

//go:linkname Fn18200 github.com/syumai/phpwasm2go/p131.Fn18200
func Fn18200(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19611 github.com/syumai/phpwasm2go/p139.Fn19611
func Fn19611(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19616 github.com/syumai/phpwasm2go/p151.Fn19616
func Fn19616(*base.Module, int32) int32

//go:linkname Fn19617 github.com/syumai/phpwasm2go/p143.Fn19617
func Fn19617(*base.Module, int32) int32

//go:linkname Fn20152 github.com/syumai/phpwasm2go/p132.Fn20152
func Fn20152(*base.Module, int32) int32

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p151.Fn20720
func Fn20720(*base.Module, int32, int32)

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p132.Fn20723
func Fn20723(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20725 github.com/syumai/phpwasm2go/p124.Fn20725
func Fn20725(*base.Module, int32, int32) int32

//go:linkname Fn20776 github.com/syumai/phpwasm2go/p138.Fn20776
func Fn20776(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20792 github.com/syumai/phpwasm2go/p139.Fn20792
func Fn20792(*base.Module, int32, int32) int32

//go:linkname Fn20793 github.com/syumai/phpwasm2go/p148.Fn20793
func Fn20793(*base.Module, int32, int32) int32

//go:linkname Fn20800 github.com/syumai/phpwasm2go/p150.Fn20800
func Fn20800(*base.Module, int32, int32, int32) int32

//go:linkname Fn20801 github.com/syumai/phpwasm2go/p127.Fn20801
func Fn20801(*base.Module, int32, int32) int32

//go:linkname Fn20802 github.com/syumai/phpwasm2go/p148.Fn20802
func Fn20802(*base.Module, int32, int32)

//go:linkname Fn20803 github.com/syumai/phpwasm2go/p149.Fn20803
func Fn20803(*base.Module, int32)

//go:linkname Fn20813 github.com/syumai/phpwasm2go/p103.Fn20813
func Fn20813(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p151.Fn21966
func Fn21966(*base.Module, int32) int32

//go:linkname Fn21968 github.com/syumai/phpwasm2go/p94.Fn21968
func Fn21968(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22546 github.com/syumai/phpwasm2go/p140.Fn22546
func Fn22546(*base.Module, int32, int32)

//go:linkname Fn22549 github.com/syumai/phpwasm2go/p123.Fn22549
func Fn22549(*base.Module, int32)

//go:linkname Fn22577 github.com/syumai/phpwasm2go/p144.Fn22577
func Fn22577(*base.Module, int32)

//go:linkname Fn22579 github.com/syumai/phpwasm2go/p57.Fn22579
func Fn22579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22582 github.com/syumai/phpwasm2go/p119.Fn22582
func Fn22582(*base.Module, int32, int32) int32

//go:linkname Fn22606 github.com/syumai/phpwasm2go/p70.Fn22606
func Fn22606(*base.Module, int32) int32

//go:linkname Fn22766 github.com/syumai/phpwasm2go/p148.Fn22766
func Fn22766(*base.Module, int32)

//go:linkname Fn22767 github.com/syumai/phpwasm2go/p149.Fn22767
func Fn22767(*base.Module, int32, int32) int32

//go:linkname Fn22771 github.com/syumai/phpwasm2go/p144.Fn22771
func Fn22771(*base.Module, int32, int32, int32) int32

//go:linkname Fn22783 github.com/syumai/phpwasm2go/p126.Fn22783
func Fn22783(*base.Module, int32, int32) int32

//go:linkname Fn22785 github.com/syumai/phpwasm2go/p151.Fn22785
func Fn22785(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22804 github.com/syumai/phpwasm2go/p130.Fn22804
func Fn22804(*base.Module, int32, int32, int32)

//go:linkname Fn22810 github.com/syumai/phpwasm2go/p138.Fn22810
func Fn22810(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22821 github.com/syumai/phpwasm2go/p5.Fn22821
func Fn22821(*base.Module, int32, int32) int32

//go:linkname Fn22869 github.com/syumai/phpwasm2go/p140.Fn22869
func Fn22869(*base.Module, int32)

//go:linkname Fn22935 github.com/syumai/phpwasm2go/p133.Fn22935
func Fn22935(*base.Module, int32, int32) int32

//go:linkname Fn22999 github.com/syumai/phpwasm2go/p86.Fn22999
func Fn22999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p76.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23052 github.com/syumai/phpwasm2go/p144.Fn23052
func Fn23052(*base.Module, int32, int32, int32)

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p140.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23277 github.com/syumai/phpwasm2go/p150.Fn23277
func Fn23277(*base.Module, int32, int32, int32)

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p146.Fn23281
func Fn23281(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23282 github.com/syumai/phpwasm2go/p146.Fn23282
func Fn23282(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23286 github.com/syumai/phpwasm2go/p151.Fn23286
func Fn23286(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23288 github.com/syumai/phpwasm2go/p151.Fn23288
func Fn23288(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23310 github.com/syumai/phpwasm2go/p53.Fn23310
func Fn23310(*base.Module, int32, int64, int32) int32

//go:linkname Fn23447 github.com/syumai/phpwasm2go/p144.Fn23447
func Fn23447(*base.Module, int32, int32) float64

//go:linkname Fn23869 github.com/syumai/phpwasm2go/p126.Fn23869
func Fn23869(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23871 github.com/syumai/phpwasm2go/p145.Fn23871
func Fn23871(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24529 github.com/syumai/phpwasm2go/p80.Fn24529
func Fn24529(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25615 github.com/syumai/phpwasm2go/p150.Fn25615
func Fn25615(*base.Module, int32, int32) float64

//go:linkname Fn25636 github.com/syumai/phpwasm2go/p136.Fn25636
func Fn25636(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn25637 github.com/syumai/phpwasm2go/p151.Fn25637
func Fn25637(*base.Module, int32) int32

//go:linkname Fn26031 github.com/syumai/phpwasm2go/p147.Fn26031
func Fn26031(*base.Module, int32) int32

//go:linkname Fn26082 github.com/syumai/phpwasm2go/p146.Fn26082
func Fn26082(*base.Module, int32, int64, int32) int64

//go:linkname Fn26089 github.com/syumai/phpwasm2go/p151.Fn26089
func Fn26089(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26165 github.com/syumai/phpwasm2go/p151.Fn26165
func Fn26165(*base.Module, int32) int32

//go:linkname Fn26167 github.com/syumai/phpwasm2go/p37.Fn26167
func Fn26167(*base.Module, int32, int32) int32

//go:linkname Fn26179 github.com/syumai/phpwasm2go/p40.Fn26179
func Fn26179(*base.Module, float64, int32) int32

//go:linkname Fn26181 github.com/syumai/phpwasm2go/p135.Fn26181
func Fn26181(*base.Module, float64) float64

//go:linkname Fn26204 github.com/syumai/phpwasm2go/p134.Fn26204
func Fn26204(*base.Module, float64) float64

//go:linkname Fn26205 github.com/syumai/phpwasm2go/p115.Fn26205
func Fn26205(*base.Module, float64, float64, int32) float64

//go:linkname Fn26229 github.com/syumai/phpwasm2go/p149.Fn26229
func Fn26229(*base.Module, int32) int32

//go:linkname Fn26230 github.com/syumai/phpwasm2go/p125.Fn26230
func Fn26230(*base.Module, int32, int32, int32) int32

//go:linkname Fn26241 github.com/syumai/phpwasm2go/p139.Fn26241
func Fn26241(*base.Module, int32, int64, int32) int32

//go:linkname Fn26250 github.com/syumai/phpwasm2go/p45.Fn26250
func Fn26250(*base.Module, int32, int32, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p139.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p146.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p33.Fn26295
func Fn26295(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26314 github.com/syumai/phpwasm2go/p143.Fn26314
func Fn26314(*base.Module, int32, int64, int64, int64, int64)
