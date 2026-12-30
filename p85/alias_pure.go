//go:build !arm64 && !amd64

package p85

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn104 github.com/syumai/phpwasm2go/p127.Fn104
func Fn104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn526 github.com/syumai/phpwasm2go/p131.Fn526
func Fn526(*base.Module, int32, int32, int32) int32

//go:linkname Fn547 github.com/syumai/phpwasm2go/p137.Fn547
func Fn547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn688 github.com/syumai/phpwasm2go/p143.Fn688
func Fn688(*base.Module, int32) int32

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p130.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn699 github.com/syumai/phpwasm2go/p143.Fn699
func Fn699(*base.Module, int32, int32, int32)

//go:linkname Fn700 github.com/syumai/phpwasm2go/p143.Fn700
func Fn700(*base.Module, int32, int32, int32)

//go:linkname Fn705 github.com/syumai/phpwasm2go/p143.Fn705
func Fn705(*base.Module, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p141.Fn715
func Fn715(*base.Module, int32, int32) int32

//go:linkname Fn717 github.com/syumai/phpwasm2go/p140.Fn717
func Fn717(*base.Module, int32, int32, int32) int32

//go:linkname Fn720 github.com/syumai/phpwasm2go/p138.Fn720
func Fn720(*base.Module, int32, int32) float64

//go:linkname Fn723 github.com/syumai/phpwasm2go/p140.Fn723
func Fn723(*base.Module, int32, int32) int32

//go:linkname Fn724 github.com/syumai/phpwasm2go/p137.Fn724
func Fn724(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn725 github.com/syumai/phpwasm2go/p143.Fn725
func Fn725(*base.Module, int32, int32, int32) int32

//go:linkname Fn730 github.com/syumai/phpwasm2go/p143.Fn730
func Fn730(*base.Module, int32, int32, int32) int32

//go:linkname Fn732 github.com/syumai/phpwasm2go/p88.Fn732
func Fn732(*base.Module, int32) int32

//go:linkname Fn734 github.com/syumai/phpwasm2go/p105.Fn734
func Fn734(*base.Module, int32, int32, int32) int32

//go:linkname Fn735 github.com/syumai/phpwasm2go/p59.Fn735
func Fn735(*base.Module, int32) int32

//go:linkname Fn739 github.com/syumai/phpwasm2go/p103.Fn739
func Fn739(*base.Module, int32, int32) int32

//go:linkname Fn740 github.com/syumai/phpwasm2go/p58.Fn740
func Fn740(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn746 github.com/syumai/phpwasm2go/p132.Fn746
func Fn746(*base.Module, int32, int32, int32, int32)

//go:linkname Fn752 github.com/syumai/phpwasm2go/p141.Fn752
func Fn752(*base.Module, int32, int32, float64)

//go:linkname Fn757 github.com/syumai/phpwasm2go/p140.Fn757
func Fn757(*base.Module, int32, int32)

//go:linkname Fn802 github.com/syumai/phpwasm2go/p140.Fn802
func Fn802(*base.Module, int32, int32)

//go:linkname Fn1591 github.com/syumai/phpwasm2go/p119.Fn1591
func Fn1591(*base.Module, int32, int32, int32)

//go:linkname Fn2145 github.com/syumai/phpwasm2go/p113.Fn2145
func Fn2145(*base.Module, int32) int32

//go:linkname Fn2146 github.com/syumai/phpwasm2go/p119.Fn2146
func Fn2146(*base.Module, int32, int32) int32

//go:linkname Fn2280 github.com/syumai/phpwasm2go/p135.Fn2280
func Fn2280(*base.Module, int32) int32

//go:linkname Fn2304 github.com/syumai/phpwasm2go/p105.Fn2304
func Fn2304(*base.Module, int32)

//go:linkname Fn2334 github.com/syumai/phpwasm2go/p133.Fn2334
func Fn2334(*base.Module, int32, int32) int32

//go:linkname Fn2336 github.com/syumai/phpwasm2go/p77.Fn2336
func Fn2336(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2338 github.com/syumai/phpwasm2go/p142.Fn2338
func Fn2338(*base.Module) int32

//go:linkname Fn2346 github.com/syumai/phpwasm2go/p135.Fn2346
func Fn2346(*base.Module, int32, int32, int32) int32

//go:linkname Fn2347 github.com/syumai/phpwasm2go/p131.Fn2347
func Fn2347(*base.Module, int32, int32, int32) int32

//go:linkname Fn2348 github.com/syumai/phpwasm2go/p129.Fn2348
func Fn2348(*base.Module, int32, int32, int32) int32

//go:linkname Fn2349 github.com/syumai/phpwasm2go/p135.Fn2349
func Fn2349(*base.Module, int32, int32, int32) int32

//go:linkname Fn2350 github.com/syumai/phpwasm2go/p135.Fn2350
func Fn2350(*base.Module, int32, int32, int32) int32

//go:linkname Fn2351 github.com/syumai/phpwasm2go/p135.Fn2351
func Fn2351(*base.Module, int32, int32, int32) int32

//go:linkname Fn2379 github.com/syumai/phpwasm2go/p143.Fn2379
func Fn2379(*base.Module, int32) int32

//go:linkname Fn2604 github.com/syumai/phpwasm2go/p142.Fn2604
func Fn2604(*base.Module, int32) int32

//go:linkname Fn2608 github.com/syumai/phpwasm2go/p135.Fn2608
func Fn2608(*base.Module, int32, int32, int32) int32

//go:linkname Fn2619 github.com/syumai/phpwasm2go/p141.Fn2619
func Fn2619(*base.Module, int32, int32, int32) int32

//go:linkname Fn2907 github.com/syumai/phpwasm2go/p50.Fn2907
func Fn2907(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3076 github.com/syumai/phpwasm2go/p131.Fn3076
func Fn3076(*base.Module, int32) int32

//go:linkname Fn3104 github.com/syumai/phpwasm2go/p125.Fn3104
func Fn3104(*base.Module)

//go:linkname Fn3107 github.com/syumai/phpwasm2go/p136.Fn3107
func Fn3107(*base.Module, int32)

//go:linkname Fn3111 github.com/syumai/phpwasm2go/p138.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3156 github.com/syumai/phpwasm2go/p138.Fn3156
func Fn3156(*base.Module, int32, int32) int32

//go:linkname Fn3160 github.com/syumai/phpwasm2go/p66.Fn3160
func Fn3160(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3161 github.com/syumai/phpwasm2go/p141.Fn3161
func Fn3161(*base.Module) int32

//go:linkname Fn3174 github.com/syumai/phpwasm2go/p81.Fn3174
func Fn3174(*base.Module, int32, int32) int32

//go:linkname Fn3189 github.com/syumai/phpwasm2go/p113.Fn3189
func Fn3189(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3199 github.com/syumai/phpwasm2go/p74.Fn3199
func Fn3199(*base.Module, int32, int32) int32

//go:linkname Fn3247 github.com/syumai/phpwasm2go/p141.Fn3247
func Fn3247(*base.Module) int32

//go:linkname Fn3254 github.com/syumai/phpwasm2go/p139.Fn3254
func Fn3254(*base.Module) int32

//go:linkname Fn3258 github.com/syumai/phpwasm2go/p38.Fn3258
func Fn3258(*base.Module, int32, int32) int32

//go:linkname Fn3260 github.com/syumai/phpwasm2go/p113.Fn3260
func Fn3260(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3289 github.com/syumai/phpwasm2go/p143.Fn3289
func Fn3289(*base.Module, int32)

//go:linkname Fn3290 github.com/syumai/phpwasm2go/p141.Fn3290
func Fn3290(*base.Module, int32)

//go:linkname Fn3291 github.com/syumai/phpwasm2go/p128.Fn3291
func Fn3291(*base.Module, int32, int32)

//go:linkname Fn3302 github.com/syumai/phpwasm2go/p126.Fn3302
func Fn3302(*base.Module, int32)

//go:linkname Fn3305 github.com/syumai/phpwasm2go/p128.Fn3305
func Fn3305(*base.Module, int32, int32)

//go:linkname Fn3307 github.com/syumai/phpwasm2go/p143.Fn3307
func Fn3307(*base.Module)

//go:linkname Fn3315 github.com/syumai/phpwasm2go/p143.Fn3315
func Fn3315(*base.Module)

//go:linkname Fn3322 github.com/syumai/phpwasm2go/p121.Fn3322
func Fn3322(*base.Module, int32) int32

//go:linkname Fn3325 github.com/syumai/phpwasm2go/p139.Fn3325
func Fn3325(*base.Module, int32, int32)

//go:linkname Fn3334 github.com/syumai/phpwasm2go/p139.Fn3334
func Fn3334(*base.Module, int32)

//go:linkname Fn3342 github.com/syumai/phpwasm2go/p141.Fn3342
func Fn3342(*base.Module, int32)

//go:linkname Fn3348 github.com/syumai/phpwasm2go/p126.Fn3348
func Fn3348(*base.Module, int32, int32) int32

//go:linkname Fn3513 github.com/syumai/phpwasm2go/p137.Fn3513
func Fn3513(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3515 github.com/syumai/phpwasm2go/p143.Fn3515
func Fn3515(*base.Module)

//go:linkname Fn3524 github.com/syumai/phpwasm2go/p143.Fn3524
func Fn3524(*base.Module)

//go:linkname Fn3575 github.com/syumai/phpwasm2go/p133.Fn3575
func Fn3575(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3582 github.com/syumai/phpwasm2go/p104.Fn3582
func Fn3582(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3583 github.com/syumai/phpwasm2go/p141.Fn3583
func Fn3583(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3586 github.com/syumai/phpwasm2go/p117.Fn3586
func Fn3586(*base.Module, int32, int32, int32) int32

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4447 github.com/syumai/phpwasm2go/p138.Fn4447
func Fn4447(*base.Module, int32, int32) int32

//go:linkname Fn4449 github.com/syumai/phpwasm2go/p117.Fn4449
func Fn4449(*base.Module, int32, int32, int32) int32

//go:linkname Fn4475 github.com/syumai/phpwasm2go/p139.Fn4475
func Fn4475(*base.Module, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p128.Fn4525
func Fn4525(*base.Module, int32, int32, int32)

//go:linkname Fn4527 github.com/syumai/phpwasm2go/p143.Fn4527
func Fn4527(*base.Module, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4553 github.com/syumai/phpwasm2go/p136.Fn4553
func Fn4553(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4563 github.com/syumai/phpwasm2go/p130.Fn4563
func Fn4563(*base.Module, int32) int32

//go:linkname Fn4569 github.com/syumai/phpwasm2go/p137.Fn4569
func Fn4569(*base.Module, int32)

//go:linkname Fn4571 github.com/syumai/phpwasm2go/p132.Fn4571
func Fn4571(*base.Module, int32)

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p32.Fn4588
func Fn4588(*base.Module, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p108.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4594 github.com/syumai/phpwasm2go/p124.Fn4594
func Fn4594(*base.Module, int32, int32, int32) int32

//go:linkname Fn4597 github.com/syumai/phpwasm2go/p112.Fn4597
func Fn4597(*base.Module, int32, int32) int32

//go:linkname Fn4605 github.com/syumai/phpwasm2go/p99.Fn4605
func Fn4605(*base.Module, int32, int32, int32) int32

//go:linkname Fn4606 github.com/syumai/phpwasm2go/p92.Fn4606
func Fn4606(*base.Module, int32, int32) int32

//go:linkname Fn4607 github.com/syumai/phpwasm2go/p102.Fn4607
func Fn4607(*base.Module, int32, int32) int32

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4685 github.com/syumai/phpwasm2go/p93.Fn4685
func Fn4685(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4703 github.com/syumai/phpwasm2go/p135.Fn4703
func Fn4703(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p132.Fn4706
func Fn4706(*base.Module, int32)

//go:linkname Fn4710 github.com/syumai/phpwasm2go/p86.Fn4710
func Fn4710(*base.Module, int32, int32) int32

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p100.Fn4720
func Fn4720(*base.Module, int32)

//go:linkname Fn4726 github.com/syumai/phpwasm2go/p120.Fn4726
func Fn4726(*base.Module, int32) float64

//go:linkname Fn4731 github.com/syumai/phpwasm2go/p139.Fn4731
func Fn4731(*base.Module, int32, int32, int32)

//go:linkname Fn4758 github.com/syumai/phpwasm2go/p76.Fn4758
func Fn4758(*base.Module, int32, int32) int32

//go:linkname Fn4776 github.com/syumai/phpwasm2go/p141.Fn4776
func Fn4776(*base.Module, int32, int32, int32) int32

//go:linkname Fn4818 github.com/syumai/phpwasm2go/p125.Fn4818
func Fn4818(*base.Module, int32, int32, int32) int32

//go:linkname Fn4819 github.com/syumai/phpwasm2go/p122.Fn4819
func Fn4819(*base.Module, int32, int32) int32

//go:linkname Fn4820 github.com/syumai/phpwasm2go/p126.Fn4820
func Fn4820(*base.Module, int32, int32, int32) int32

//go:linkname Fn4823 github.com/syumai/phpwasm2go/p119.Fn4823
func Fn4823(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5011 github.com/syumai/phpwasm2go/p131.Fn5011
func Fn5011(*base.Module) int32

//go:linkname Fn5018 github.com/syumai/phpwasm2go/p131.Fn5018
func Fn5018(*base.Module) int32

//go:linkname Fn5019 github.com/syumai/phpwasm2go/p131.Fn5019
func Fn5019(*base.Module) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p132.Fn5030
func Fn5030(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p136.Fn5044
func Fn5044(*base.Module, int32, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5273 github.com/syumai/phpwasm2go/p114.Fn5273
func Fn5273(*base.Module, int32, int32)

//go:linkname Fn5274 github.com/syumai/phpwasm2go/p105.Fn5274
func Fn5274(*base.Module, int32, int32)

//go:linkname Fn5435 github.com/syumai/phpwasm2go/p132.Fn5435
func Fn5435(*base.Module, int32, int32) int32

//go:linkname Fn5558 github.com/syumai/phpwasm2go/p142.Fn5558
func Fn5558(*base.Module, int32, int32, int32) int32

//go:linkname Fn5577 github.com/syumai/phpwasm2go/p121.Fn5577
func Fn5577(*base.Module, int32, int32)

//go:linkname Fn5587 github.com/syumai/phpwasm2go/p136.Fn5587
func Fn5587(*base.Module, int32) int32

//go:linkname Fn5595 github.com/syumai/phpwasm2go/p136.Fn5595
func Fn5595(*base.Module, int32) int32

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p136.Fn5872
func Fn5872(*base.Module, int32, int32, int32)

//go:linkname Fn5874 github.com/syumai/phpwasm2go/p129.Fn5874
func Fn5874(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5875 github.com/syumai/phpwasm2go/p95.Fn5875
func Fn5875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5877 github.com/syumai/phpwasm2go/p118.Fn5877
func Fn5877(*base.Module, int32, int32) int32

//go:linkname Fn5880 github.com/syumai/phpwasm2go/p94.Fn5880
func Fn5880(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5884 github.com/syumai/phpwasm2go/p82.Fn5884
func Fn5884(*base.Module, int32, int32, int32)

//go:linkname Fn5919 github.com/syumai/phpwasm2go/p132.Fn5919
func Fn5919(*base.Module, int32, int32, int32) int32

//go:linkname Fn6008 github.com/syumai/phpwasm2go/p129.Fn6008
func Fn6008(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6035 github.com/syumai/phpwasm2go/p94.Fn6035
func Fn6035(*base.Module, int32) int32

//go:linkname Fn6067 github.com/syumai/phpwasm2go/p140.Fn6067
func Fn6067(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6070 github.com/syumai/phpwasm2go/p132.Fn6070
func Fn6070(*base.Module, int32, int32, int32)

//go:linkname Fn6072 github.com/syumai/phpwasm2go/p122.Fn6072
func Fn6072(*base.Module, int32) int32

//go:linkname Fn6119 github.com/syumai/phpwasm2go/p120.Fn6119
func Fn6119(*base.Module, int32, int32, int32) int32

//go:linkname Fn6154 github.com/syumai/phpwasm2go/p127.Fn6154
func Fn6154(*base.Module, int32, int32) int32

//go:linkname Fn6269 github.com/syumai/phpwasm2go/p142.Fn6269
func Fn6269(*base.Module, int32) int32

//go:linkname Fn6311 github.com/syumai/phpwasm2go/p141.Fn6311
func Fn6311(*base.Module, int32) int32

//go:linkname Fn6314 github.com/syumai/phpwasm2go/p140.Fn6314
func Fn6314(*base.Module, int32, int32) int32

//go:linkname Fn6326 github.com/syumai/phpwasm2go/p140.Fn6326
func Fn6326(*base.Module) int32

//go:linkname Fn6327 github.com/syumai/phpwasm2go/p114.Fn6327
func Fn6327(*base.Module) int32

//go:linkname Fn6329 github.com/syumai/phpwasm2go/p136.Fn6329
func Fn6329(*base.Module) int32

//go:linkname Fn6346 github.com/syumai/phpwasm2go/p104.Fn6346
func Fn6346(*base.Module, int32, int32) int32

//go:linkname Fn6358 github.com/syumai/phpwasm2go/p142.Fn6358
func Fn6358(*base.Module, int32, int32, int32) int32

//go:linkname Fn6364 github.com/syumai/phpwasm2go/p136.Fn6364
func Fn6364(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6430 github.com/syumai/phpwasm2go/p138.Fn6430
func Fn6430(*base.Module, int32, int32) int32

//go:linkname Fn6434 github.com/syumai/phpwasm2go/p140.Fn6434
func Fn6434(*base.Module, int32)

//go:linkname Fn6436 github.com/syumai/phpwasm2go/p142.Fn6436
func Fn6436(*base.Module, int32) int32

//go:linkname Fn6444 github.com/syumai/phpwasm2go/p140.Fn6444
func Fn6444(*base.Module, int32) int32

//go:linkname Fn6448 github.com/syumai/phpwasm2go/p112.Fn6448
func Fn6448(*base.Module, int32)

//go:linkname Fn6449 github.com/syumai/phpwasm2go/p123.Fn6449
func Fn6449(*base.Module, int32)

//go:linkname Fn6451 github.com/syumai/phpwasm2go/p89.Fn6451
func Fn6451(*base.Module, int32) int32

//go:linkname Fn6477 github.com/syumai/phpwasm2go/p70.Fn6477
func Fn6477(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6478 github.com/syumai/phpwasm2go/p104.Fn6478
func Fn6478(*base.Module, int32, int32, int32) int32

//go:linkname Fn6481 github.com/syumai/phpwasm2go/p104.Fn6481
func Fn6481(*base.Module, int32, int32, int32) int32

//go:linkname Fn6510 github.com/syumai/phpwasm2go/p120.Fn6510
func Fn6510(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6512 github.com/syumai/phpwasm2go/p117.Fn6512
func Fn6512(*base.Module, int32) int32

//go:linkname Fn6513 github.com/syumai/phpwasm2go/p136.Fn6513
func Fn6513(*base.Module, int32)

//go:linkname Fn6515 github.com/syumai/phpwasm2go/p137.Fn6515
func Fn6515(*base.Module, int32)

//go:linkname Fn6519 github.com/syumai/phpwasm2go/p142.Fn6519
func Fn6519(*base.Module, int32, int32) int32

//go:linkname Fn6522 github.com/syumai/phpwasm2go/p140.Fn6522
func Fn6522(*base.Module, int32, int32) int32

//go:linkname Fn6557 github.com/syumai/phpwasm2go/p121.Fn6557
func Fn6557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6578 github.com/syumai/phpwasm2go/p142.Fn6578
func Fn6578(*base.Module, int32) int32

//go:linkname Fn6584 github.com/syumai/phpwasm2go/p86.Fn6584
func Fn6584(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6585 github.com/syumai/phpwasm2go/p122.Fn6585
func Fn6585(*base.Module, int32) int32

//go:linkname Fn6604 github.com/syumai/phpwasm2go/p140.Fn6604
func Fn6604(*base.Module, int32) int32

//go:linkname Fn6675 github.com/syumai/phpwasm2go/p41.Fn6675
func Fn6675(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6729 github.com/syumai/phpwasm2go/p107.Fn6729
func Fn6729(*base.Module, int32, int32) int32

//go:linkname Fn6744 github.com/syumai/phpwasm2go/p140.Fn6744
func Fn6744(*base.Module, int32, int32, int32) int32

//go:linkname Fn6750 github.com/syumai/phpwasm2go/p135.Fn6750
func Fn6750(*base.Module, int32, int32, int32) int32

//go:linkname Fn6761 github.com/syumai/phpwasm2go/p140.Fn6761
func Fn6761(*base.Module, int32) int32

//go:linkname Fn6926 github.com/syumai/phpwasm2go/p124.Fn6926
func Fn6926(*base.Module, int32, int32, int32) int32

//go:linkname Fn6927 github.com/syumai/phpwasm2go/p97.Fn6927
func Fn6927(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6931 github.com/syumai/phpwasm2go/p41.Fn6931
func Fn6931(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7038 github.com/syumai/phpwasm2go/p92.Fn7038
func Fn7038(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7102 github.com/syumai/phpwasm2go/p138.Fn7102
func Fn7102(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn7103 github.com/syumai/phpwasm2go/p142.Fn7103
func Fn7103(*base.Module, int32, int32) int32

//go:linkname Fn7106 github.com/syumai/phpwasm2go/p69.Fn7106
func Fn7106(*base.Module, int32, int32) int32

//go:linkname Fn7389 github.com/syumai/phpwasm2go/p136.Fn7389
func Fn7389(*base.Module, int32, int32, int32) int32

//go:linkname Fn7407 github.com/syumai/phpwasm2go/p140.Fn7407
func Fn7407(*base.Module, int32)

//go:linkname Fn7416 github.com/syumai/phpwasm2go/p54.Fn7416
func Fn7416(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7437 github.com/syumai/phpwasm2go/p125.Fn7437
func Fn7437(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7600 github.com/syumai/phpwasm2go/p139.Fn7600
func Fn7600(*base.Module, int32)

//go:linkname Fn7612 github.com/syumai/phpwasm2go/p43.Fn7612
func Fn7612(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7617 github.com/syumai/phpwasm2go/p110.Fn7617
func Fn7617(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7874 github.com/syumai/phpwasm2go/p142.Fn7874
func Fn7874(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8036 github.com/syumai/phpwasm2go/p143.Fn8036
func Fn8036(*base.Module, int32) int32

//go:linkname Fn8045 github.com/syumai/phpwasm2go/p143.Fn8045
func Fn8045(*base.Module, int32)

//go:linkname Fn8242 github.com/syumai/phpwasm2go/p99.Fn8242
func Fn8242(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8244 github.com/syumai/phpwasm2go/p134.Fn8244
func Fn8244(*base.Module) int32

//go:linkname Fn8245 github.com/syumai/phpwasm2go/p143.Fn8245
func Fn8245(*base.Module, int32, int32) int32

//go:linkname Fn8248 github.com/syumai/phpwasm2go/p138.Fn8248
func Fn8248(*base.Module, int32)

//go:linkname Fn8276 github.com/syumai/phpwasm2go/p139.Fn8276
func Fn8276(*base.Module, int32)

//go:linkname Fn8301 github.com/syumai/phpwasm2go/p80.Fn8301
func Fn8301(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8427 github.com/syumai/phpwasm2go/p133.Fn8427
func Fn8427(*base.Module, int32)

//go:linkname Fn8451 github.com/syumai/phpwasm2go/p143.Fn8451
func Fn8451(*base.Module) int32

//go:linkname Fn8452 github.com/syumai/phpwasm2go/p142.Fn8452
func Fn8452(*base.Module, int32)

//go:linkname Fn8458 github.com/syumai/phpwasm2go/p43.Fn8458
func Fn8458(*base.Module, int32, int32, int32) int32

//go:linkname Fn8459 github.com/syumai/phpwasm2go/p79.Fn8459
func Fn8459(*base.Module, int32, int32, int32) int32

//go:linkname Fn8461 github.com/syumai/phpwasm2go/p118.Fn8461
func Fn8461(*base.Module, int32, int32, int32) int32

//go:linkname Fn8544 github.com/syumai/phpwasm2go/p132.Fn8544
func Fn8544(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8598 github.com/syumai/phpwasm2go/p141.Fn8598
func Fn8598(*base.Module, int32) int32

//go:linkname Fn8664 github.com/syumai/phpwasm2go/p125.Fn8664
func Fn8664(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9133 github.com/syumai/phpwasm2go/p17.Fn9133
func Fn9133(*base.Module, int32) int32

//go:linkname Fn9294 github.com/syumai/phpwasm2go/p32.Fn9294
func Fn9294(*base.Module, int32, int32, int32)

//go:linkname Fn11514 github.com/syumai/phpwasm2go/p113.Fn11514
func Fn11514(*base.Module, int32)

//go:linkname Fn11517 github.com/syumai/phpwasm2go/p140.Fn11517
func Fn11517(*base.Module, int32) int32

//go:linkname Fn11755 github.com/syumai/phpwasm2go/p25.Fn11755
func Fn11755(*base.Module)

//go:linkname Fn11756 github.com/syumai/phpwasm2go/p25.Fn11756
func Fn11756(*base.Module, int32, int32, int32)

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p25.Fn11757
func Fn11757(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11759 github.com/syumai/phpwasm2go/p25.Fn11759
func Fn11759(*base.Module, int32, int32, int32) int32

//go:linkname Fn11760 github.com/syumai/phpwasm2go/p25.Fn11760
func Fn11760(*base.Module, int32, int32, int32) int32

//go:linkname Fn11763 github.com/syumai/phpwasm2go/p141.Fn11763
func Fn11763(*base.Module, int32, int32, int32)

//go:linkname Fn11765 github.com/syumai/phpwasm2go/p140.Fn11765
func Fn11765(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11840 github.com/syumai/phpwasm2go/p62.Fn11840
func Fn11840(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11991 github.com/syumai/phpwasm2go/p141.Fn11991
func Fn11991(*base.Module, int32) int32

//go:linkname Fn11992 github.com/syumai/phpwasm2go/p142.Fn11992
func Fn11992(*base.Module, int32) int32

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p143.Fn11993
func Fn11993(*base.Module, int32)

//go:linkname Fn12044 github.com/syumai/phpwasm2go/p136.Fn12044
func Fn12044(*base.Module)

//go:linkname Fn12098 github.com/syumai/phpwasm2go/p137.Fn12098
func Fn12098(*base.Module, int32, int32, int32) int32

//go:linkname Fn12099 github.com/syumai/phpwasm2go/p139.Fn12099
func Fn12099(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p12.Fn12226
func Fn12226(*base.Module, int32, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12236 github.com/syumai/phpwasm2go/p12.Fn12236
func Fn12236(*base.Module) int32

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12239 github.com/syumai/phpwasm2go/p112.Fn12239
func Fn12239(*base.Module, int32, int64) int32

//go:linkname Fn12244 github.com/syumai/phpwasm2go/p12.Fn12244
func Fn12244(*base.Module, int32, int32) int32

//go:linkname Fn12256 github.com/syumai/phpwasm2go/p129.Fn12256
func Fn12256(*base.Module, int32, int32) int32

//go:linkname Fn12262 github.com/syumai/phpwasm2go/p114.Fn12262
func Fn12262(*base.Module, int32, int32) int32

//go:linkname Fn12283 github.com/syumai/phpwasm2go/p120.Fn12283
func Fn12283(*base.Module, int32)

//go:linkname Fn12293 github.com/syumai/phpwasm2go/p142.Fn12293
func Fn12293(*base.Module, int32, int64)

//go:linkname Fn12294 github.com/syumai/phpwasm2go/p76.Fn12294
func Fn12294(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn12356 github.com/syumai/phpwasm2go/p142.Fn12356
func Fn12356(*base.Module, int32, int32) int32

//go:linkname Fn12366 github.com/syumai/phpwasm2go/p127.Fn12366
func Fn12366(*base.Module, int32)

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p122.Fn12417
func Fn12417(*base.Module, int32) int32

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12445 github.com/syumai/phpwasm2go/p48.Fn12445
func Fn12445(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p86.Fn12454
func Fn12454(*base.Module, int32, int32) int32

//go:linkname Fn12536 github.com/syumai/phpwasm2go/p134.Fn12536
func Fn12536(*base.Module, int32, int32, int32) int32

//go:linkname Fn12557 github.com/syumai/phpwasm2go/p109.Fn12557
func Fn12557(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12558 github.com/syumai/phpwasm2go/p43.Fn12558
func Fn12558(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12559 github.com/syumai/phpwasm2go/p139.Fn12559
func Fn12559(*base.Module, int32)

//go:linkname Fn12560 github.com/syumai/phpwasm2go/p49.Fn12560
func Fn12560(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12933 github.com/syumai/phpwasm2go/p109.Fn12933
func Fn12933(*base.Module, int32, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p73.Fn12985
func Fn12985(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13403 github.com/syumai/phpwasm2go/p129.Fn13403
func Fn13403(*base.Module, int32, int32, int32)

//go:linkname Fn13409 github.com/syumai/phpwasm2go/p118.Fn13409
func Fn13409(*base.Module, int32) int32

//go:linkname Fn13410 github.com/syumai/phpwasm2go/p103.Fn13410
func Fn13410(*base.Module, int32) int32

//go:linkname Fn13603 github.com/syumai/phpwasm2go/p142.Fn13603
func Fn13603(*base.Module, int32, int32) int32

//go:linkname Fn13624 github.com/syumai/phpwasm2go/p141.Fn13624
func Fn13624(*base.Module, int32, int32)

//go:linkname Fn14313 github.com/syumai/phpwasm2go/p136.Fn14313
func Fn14313(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14314 github.com/syumai/phpwasm2go/p127.Fn14314
func Fn14314(*base.Module, int32, int32) int32

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14915 github.com/syumai/phpwasm2go/p125.Fn14915
func Fn14915(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14917 github.com/syumai/phpwasm2go/p118.Fn14917
func Fn14917(*base.Module, int32, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14985 github.com/syumai/phpwasm2go/p140.Fn14985
func Fn14985(*base.Module, int32, int32) int32

//go:linkname Fn14992 github.com/syumai/phpwasm2go/p142.Fn14992
func Fn14992(*base.Module, int32, int32, int32) int32

//go:linkname Fn14993 github.com/syumai/phpwasm2go/p120.Fn14993
func Fn14993(*base.Module, int32, int32) int32

//go:linkname Fn14994 github.com/syumai/phpwasm2go/p140.Fn14994
func Fn14994(*base.Module, int32, int32)

//go:linkname Fn14995 github.com/syumai/phpwasm2go/p140.Fn14995
func Fn14995(*base.Module, int32)

//go:linkname Fn15237 github.com/syumai/phpwasm2go/p130.Fn15237
func Fn15237(*base.Module, int32, int32)

//go:linkname Fn15238 github.com/syumai/phpwasm2go/p126.Fn15238
func Fn15238(*base.Module, int32, int32)

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p98.Fn15289
func Fn15289(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15292 github.com/syumai/phpwasm2go/p76.Fn15292
func Fn15292(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15759 github.com/syumai/phpwasm2go/p140.Fn15759
func Fn15759(*base.Module, int32, int32)

//go:linkname Fn15762 github.com/syumai/phpwasm2go/p108.Fn15762
func Fn15762(*base.Module, int32, int32) int32

//go:linkname Fn15764 github.com/syumai/phpwasm2go/p130.Fn15764
func Fn15764(*base.Module, int32)

//go:linkname Fn15771 github.com/syumai/phpwasm2go/p128.Fn15771
func Fn15771(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15776 github.com/syumai/phpwasm2go/p65.Fn15776
func Fn15776(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17098 github.com/syumai/phpwasm2go/p132.Fn17098
func Fn17098(*base.Module, int32)

//go:linkname Fn17101 github.com/syumai/phpwasm2go/p132.Fn17101
func Fn17101(*base.Module, int32, int32)

//go:linkname Fn17108 github.com/syumai/phpwasm2go/p123.Fn17108
func Fn17108(*base.Module, int32, int32, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17131 github.com/syumai/phpwasm2go/p142.Fn17131
func Fn17131(*base.Module, int32, int32, int32)

//go:linkname Fn17135 github.com/syumai/phpwasm2go/p138.Fn17135
func Fn17135(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17136 github.com/syumai/phpwasm2go/p138.Fn17136
func Fn17136(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17170 github.com/syumai/phpwasm2go/p142.Fn17170
func Fn17170(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17172 github.com/syumai/phpwasm2go/p142.Fn17172
func Fn17172(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p81.Fn17175
func Fn17175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17191 github.com/syumai/phpwasm2go/p72.Fn17191
func Fn17191(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p136.Fn17228
func Fn17228(*base.Module, int32, int32, int32)

//go:linkname Fn17247 github.com/syumai/phpwasm2go/p135.Fn17247
func Fn17247(*base.Module, int32, int32) int32

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p140.Fn17279
func Fn17279(*base.Module, int32)

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p141.Fn17280
func Fn17280(*base.Module, int32, int32) int32

//go:linkname Fn17284 github.com/syumai/phpwasm2go/p137.Fn17284
func Fn17284(*base.Module, int32, int32, int32) int32

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p119.Fn17310
func Fn17310(*base.Module, int32, int32) int32

//go:linkname Fn17312 github.com/syumai/phpwasm2go/p143.Fn17312
func Fn17312(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17428 github.com/syumai/phpwasm2go/p133.Fn17428
func Fn17428(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17467 github.com/syumai/phpwasm2go/p143.Fn17467
func Fn17467(*base.Module, int32) int32

//go:linkname Fn17469 github.com/syumai/phpwasm2go/p89.Fn17469
func Fn17469(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17566 github.com/syumai/phpwasm2go/p131.Fn17566
func Fn17566(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17577 github.com/syumai/phpwasm2go/p4.Fn17577
func Fn17577(*base.Module, int32, int32) int32

//go:linkname Fn17697 github.com/syumai/phpwasm2go/p126.Fn17697
func Fn17697(*base.Module, int32, int32) int32

//go:linkname Fn18191 github.com/syumai/phpwasm2go/p123.Fn18191
func Fn18191(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18197 github.com/syumai/phpwasm2go/p142.Fn18197
func Fn18197(*base.Module, int32)

//go:linkname Fn18203 github.com/syumai/phpwasm2go/p142.Fn18203
func Fn18203(*base.Module, int32, int32)

//go:linkname Fn18205 github.com/syumai/phpwasm2go/p142.Fn18205
func Fn18205(*base.Module, int32, int32)

//go:linkname Fn18468 github.com/syumai/phpwasm2go/p76.Fn18468
func Fn18468(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18637 github.com/syumai/phpwasm2go/p119.Fn18637
func Fn18637(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18639 github.com/syumai/phpwasm2go/p137.Fn18639
func Fn18639(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn19076 github.com/syumai/phpwasm2go/p96.Fn19076
func Fn19076(*base.Module, int32) int32

//go:linkname Fn19126 github.com/syumai/phpwasm2go/p117.Fn19126
func Fn19126(*base.Module, int32)

//go:linkname Fn19255 github.com/syumai/phpwasm2go/p136.Fn19255
func Fn19255(*base.Module, int32)

//go:linkname Fn19257 github.com/syumai/phpwasm2go/p54.Fn19257
func Fn19257(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19260 github.com/syumai/phpwasm2go/p112.Fn19260
func Fn19260(*base.Module, int32, int32) int32

//go:linkname Fn19716 github.com/syumai/phpwasm2go/p50.Fn19716
func Fn19716(*base.Module, int32, int64, int32) int32

//go:linkname Fn20309 github.com/syumai/phpwasm2go/p139.Fn20309
func Fn20309(*base.Module, int32) int32

//go:linkname Fn20540 github.com/syumai/phpwasm2go/p142.Fn20540
func Fn20540(*base.Module, int32, int32) float64

//go:linkname Fn20782 github.com/syumai/phpwasm2go/p137.Fn20782
func Fn20782(*base.Module, int32, int32) float64

//go:linkname Fn21247 github.com/syumai/phpwasm2go/p129.Fn21247
func Fn21247(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21249 github.com/syumai/phpwasm2go/p143.Fn21249
func Fn21249(*base.Module, int32) int32

//go:linkname Fn21814 github.com/syumai/phpwasm2go/p48.Fn21814
func Fn21814(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21859 github.com/syumai/phpwasm2go/p142.Fn21859
func Fn21859(*base.Module) int32

//go:linkname Fn21898 github.com/syumai/phpwasm2go/p133.Fn21898
func Fn21898(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22145 github.com/syumai/phpwasm2go/p110.Fn22145
func Fn22145(*base.Module, int32, int32, int32)

//go:linkname Fn22479 github.com/syumai/phpwasm2go/p128.Fn22479
func Fn22479(*base.Module, int32, int32, int32) int32

//go:linkname Fn22726 github.com/syumai/phpwasm2go/p140.Fn22726
func Fn22726(*base.Module, int32, int32) int32

//go:linkname Fn22901 github.com/syumai/phpwasm2go/p112.Fn22901
func Fn22901(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22902 github.com/syumai/phpwasm2go/p97.Fn22902
func Fn22902(*base.Module, int32, int32)

//go:linkname Fn23006 github.com/syumai/phpwasm2go/p101.Fn23006
func Fn23006(*base.Module, int32) int32

//go:linkname Fn23173 github.com/syumai/phpwasm2go/p143.Fn23173
func Fn23173(*base.Module, int32, int32) int32

//go:linkname Fn23174 github.com/syumai/phpwasm2go/p19.Fn23174
func Fn23174(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24281 github.com/syumai/phpwasm2go/p35.Fn24281
func Fn24281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24360 github.com/syumai/phpwasm2go/p138.Fn24360
func Fn24360(*base.Module, int32, int64, int32) int64

//go:linkname Fn24366 github.com/syumai/phpwasm2go/p143.Fn24366
func Fn24366(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24381 github.com/syumai/phpwasm2go/p142.Fn24381
func Fn24381(*base.Module)

//go:linkname Fn24442 github.com/syumai/phpwasm2go/p137.Fn24442
func Fn24442(*base.Module, int32) int32

//go:linkname Fn24444 github.com/syumai/phpwasm2go/p28.Fn24444
func Fn24444(*base.Module, int32, int32) int32

//go:linkname Fn24456 github.com/syumai/phpwasm2go/p37.Fn24456
func Fn24456(*base.Module, float64, int32) int32

//go:linkname Fn24458 github.com/syumai/phpwasm2go/p127.Fn24458
func Fn24458(*base.Module, float64) float64

//go:linkname Fn24480 github.com/syumai/phpwasm2go/p127.Fn24480
func Fn24480(*base.Module, float64) float64

//go:linkname Fn24481 github.com/syumai/phpwasm2go/p109.Fn24481
func Fn24481(*base.Module, float64, float64, int32) float64

//go:linkname Fn24504 github.com/syumai/phpwasm2go/p141.Fn24504
func Fn24504(*base.Module, int32) int32

//go:linkname Fn24505 github.com/syumai/phpwasm2go/p119.Fn24505
func Fn24505(*base.Module, int32, int32, int32) int32

//go:linkname Fn24516 github.com/syumai/phpwasm2go/p132.Fn24516
func Fn24516(*base.Module, int32, int64, int32) int32

//go:linkname Fn24525 github.com/syumai/phpwasm2go/p42.Fn24525
func Fn24525(*base.Module, int32, int32, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p25.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24544 github.com/syumai/phpwasm2go/p135.Fn24544
func Fn24544(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24558 github.com/syumai/phpwasm2go/p135.Fn24558
func Fn24558(*base.Module, int32, int32, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24587 github.com/syumai/phpwasm2go/p132.Fn24587
func Fn24587(*base.Module, int32, int64, int64, int64, int64)
