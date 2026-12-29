//go:build !arm64 && !amd64

package p129

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn100 github.com/syumai/phpwasm2go/p149.Fn100
func Fn100(*base.Module, int32, int32)

//go:linkname Fn170 github.com/syumai/phpwasm2go/p146.Fn170
func Fn170(*base.Module, int32, int32, int32)

//go:linkname Fn242 github.com/syumai/phpwasm2go/p149.Fn242
func Fn242(*base.Module, int32, int32) int32

//go:linkname Fn255 github.com/syumai/phpwasm2go/p148.Fn255
func Fn255(*base.Module, int32, int32, int32) int32

//go:linkname Fn589 github.com/syumai/phpwasm2go/p81.Fn589
func Fn589(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p112.Fn597
func Fn597(*base.Module, int32, int32, int32) int32

//go:linkname Fn598 github.com/syumai/phpwasm2go/p127.Fn598
func Fn598(*base.Module, int32, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p136.Fn605
func Fn605(*base.Module, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p149.Fn606
func Fn606(*base.Module, int32, int64)

//go:linkname Fn607 github.com/syumai/phpwasm2go/p77.Fn607
func Fn607(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1109 github.com/syumai/phpwasm2go/p81.Fn1109
func Fn1109(*base.Module, int32, int32, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p142.Fn1406
func Fn1406(*base.Module, int32, int32, int32) int32

//go:linkname Fn1407 github.com/syumai/phpwasm2go/p99.Fn1407
func Fn1407(*base.Module, int32, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p138.Fn1410
func Fn1410(*base.Module, int32, int32)

//go:linkname Fn1414 github.com/syumai/phpwasm2go/p137.Fn1414
func Fn1414(*base.Module, int32, int32) int32

//go:linkname Fn1418 github.com/syumai/phpwasm2go/p142.Fn1418
func Fn1418(*base.Module, int32, int32)

//go:linkname Fn1419 github.com/syumai/phpwasm2go/p146.Fn1419
func Fn1419(*base.Module, int32, int32)

//go:linkname Fn1517 github.com/syumai/phpwasm2go/p18.Fn1517
func Fn1517(*base.Module, int32) int32

//go:linkname Fn1518 github.com/syumai/phpwasm2go/p142.Fn1518
func Fn1518(*base.Module, int32, int32)

//go:linkname Fn1994 github.com/syumai/phpwasm2go/p142.Fn1994
func Fn1994(*base.Module, int32)

//go:linkname Fn1998 github.com/syumai/phpwasm2go/p150.Fn1998
func Fn1998(*base.Module, int32) int32

//go:linkname Fn1999 github.com/syumai/phpwasm2go/p143.Fn1999
func Fn1999(*base.Module, int32) int32

//go:linkname Fn2200 github.com/syumai/phpwasm2go/p144.Fn2200
func Fn2200(*base.Module)

//go:linkname Fn2293 github.com/syumai/phpwasm2go/p131.Fn2293
func Fn2293(*base.Module, int32, int32, int32) int32

//go:linkname Fn2349 github.com/syumai/phpwasm2go/p146.Fn2349
func Fn2349(*base.Module, int32)

//go:linkname Fn2353 github.com/syumai/phpwasm2go/p16.Fn2353
func Fn2353(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2511 github.com/syumai/phpwasm2go/p138.Fn2511
func Fn2511(*base.Module) int32

//go:linkname Fn2513 github.com/syumai/phpwasm2go/p104.Fn2513
func Fn2513(*base.Module, int32, int32) int32

//go:linkname Fn2593 github.com/syumai/phpwasm2go/p150.Fn2593
func Fn2593(*base.Module, int32, int32, int32) int32

//go:linkname Fn2646 github.com/syumai/phpwasm2go/p151.Fn2646
func Fn2646(*base.Module, int32, int32) int32

//go:linkname Fn2874 github.com/syumai/phpwasm2go/p67.Fn2874
func Fn2874(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2875 github.com/syumai/phpwasm2go/p150.Fn2875
func Fn2875(*base.Module, int32) int32

//go:linkname Fn2876 github.com/syumai/phpwasm2go/p126.Fn2876
func Fn2876(*base.Module, int32, int32, int32)

//go:linkname Fn3215 github.com/syumai/phpwasm2go/p148.Fn3215
func Fn3215(*base.Module, int32) int32

//go:linkname Fn3216 github.com/syumai/phpwasm2go/p107.Fn3216
func Fn3216(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3217 github.com/syumai/phpwasm2go/p147.Fn3217
func Fn3217(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3255 github.com/syumai/phpwasm2go/p148.Fn3255
func Fn3255(*base.Module) int32

//go:linkname Fn3258 github.com/syumai/phpwasm2go/p144.Fn3258
func Fn3258(*base.Module, int32)

//go:linkname Fn3363 github.com/syumai/phpwasm2go/p151.Fn3363
func Fn3363(*base.Module, int32)

//go:linkname Fn3364 github.com/syumai/phpwasm2go/p147.Fn3364
func Fn3364(*base.Module, int32, int32) int32

//go:linkname Fn3365 github.com/syumai/phpwasm2go/p146.Fn3365
func Fn3365(*base.Module, int32, int32) int32

//go:linkname Fn3391 github.com/syumai/phpwasm2go/p136.Fn3391
func Fn3391(*base.Module, int32, int32) int32

//go:linkname Fn3425 github.com/syumai/phpwasm2go/p149.Fn3425
func Fn3425(*base.Module, int32, int32)

//go:linkname Fn3942 github.com/syumai/phpwasm2go/p63.Fn3942
func Fn3942(*base.Module, int32, int32, int32)

//go:linkname Fn3943 github.com/syumai/phpwasm2go/p150.Fn3943
func Fn3943(*base.Module, int32, int32)

//go:linkname Fn3954 github.com/syumai/phpwasm2go/p151.Fn3954
func Fn3954(*base.Module, int32, int32, int32) int32

//go:linkname Fn3993 github.com/syumai/phpwasm2go/p140.Fn3993
func Fn3993(*base.Module)

//go:linkname Fn4267 github.com/syumai/phpwasm2go/p150.Fn4267
func Fn4267(*base.Module, int32)

//go:linkname Fn4275 github.com/syumai/phpwasm2go/p151.Fn4275
func Fn4275(*base.Module, int32, int32)

//go:linkname Fn4277 github.com/syumai/phpwasm2go/p151.Fn4277
func Fn4277(*base.Module, int32)

//go:linkname Fn4305 github.com/syumai/phpwasm2go/p136.Fn4305
func Fn4305(*base.Module, int32) int32

//go:linkname Fn4345 github.com/syumai/phpwasm2go/p148.Fn4345
func Fn4345(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4882 github.com/syumai/phpwasm2go/p149.Fn4882
func Fn4882(*base.Module, int32) int32

//go:linkname Fn4891 github.com/syumai/phpwasm2go/p150.Fn4891
func Fn4891(*base.Module, int32, int32) int32

//go:linkname Fn4928 github.com/syumai/phpwasm2go/p95.Fn4928
func Fn4928(*base.Module, int32, int32, int32) int32

//go:linkname Fn4932 github.com/syumai/phpwasm2go/p142.Fn4932
func Fn4932(*base.Module, int32, int32) int32

//go:linkname Fn4950 github.com/syumai/phpwasm2go/p149.Fn4950
func Fn4950(*base.Module, int32)

//go:linkname Fn5055 github.com/syumai/phpwasm2go/p150.Fn5055
func Fn5055(*base.Module, int32, int32, int32)

//go:linkname Fn5068 github.com/syumai/phpwasm2go/p149.Fn5068
func Fn5068(*base.Module, int32, int32, int32) int32

//go:linkname Fn5071 github.com/syumai/phpwasm2go/p147.Fn5071
func Fn5071(*base.Module, int32, int32, int32) int32

//go:linkname Fn5341 github.com/syumai/phpwasm2go/p145.Fn5341
func Fn5341(*base.Module, int32)

//go:linkname Fn5342 github.com/syumai/phpwasm2go/p147.Fn5342
func Fn5342(*base.Module, int32)

//go:linkname Fn5449 github.com/syumai/phpwasm2go/p147.Fn5449
func Fn5449(*base.Module, int32, int32, int32)

//go:linkname Fn5458 github.com/syumai/phpwasm2go/p143.Fn5458
func Fn5458(*base.Module, int32, int32) int32

//go:linkname Fn5524 github.com/syumai/phpwasm2go/p146.Fn5524
func Fn5524(*base.Module, int32, int32, int32) int32

//go:linkname Fn5594 github.com/syumai/phpwasm2go/p141.Fn5594
func Fn5594(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p116.Fn5881
func Fn5881(*base.Module, int32, int32, int32)

//go:linkname Fn6126 github.com/syumai/phpwasm2go/p47.Fn6126
func Fn6126(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6204 github.com/syumai/phpwasm2go/p146.Fn6204
func Fn6204(*base.Module, int32)

//go:linkname Fn6207 github.com/syumai/phpwasm2go/p142.Fn6207
func Fn6207(*base.Module, int32, int32)

//go:linkname Fn6423 github.com/syumai/phpwasm2go/p151.Fn6423
func Fn6423(*base.Module, int32)

//go:linkname Fn6424 github.com/syumai/phpwasm2go/p147.Fn6424
func Fn6424(*base.Module, int32)

//go:linkname Fn6581 github.com/syumai/phpwasm2go/p149.Fn6581
func Fn6581(*base.Module, int32)

//go:linkname Fn6825 github.com/syumai/phpwasm2go/p150.Fn6825
func Fn6825(*base.Module, int32, int32) int32

//go:linkname Fn6833 github.com/syumai/phpwasm2go/p138.Fn6833
func Fn6833(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn7396 github.com/syumai/phpwasm2go/p109.Fn7396
func Fn7396(*base.Module, int32, int32, int32) int32

//go:linkname Fn7539 github.com/syumai/phpwasm2go/p92.Fn7539
func Fn7539(*base.Module, int32, int32) int32

//go:linkname Fn7786 github.com/syumai/phpwasm2go/p121.Fn7786
func Fn7786(*base.Module, int32, int32, int32)

//go:linkname Fn7890 github.com/syumai/phpwasm2go/p89.Fn7890
func Fn7890(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8211 github.com/syumai/phpwasm2go/p119.Fn8211
func Fn8211(*base.Module, int32, int32) int32

//go:linkname Fn8618 github.com/syumai/phpwasm2go/p124.Fn8618
func Fn8618(*base.Module, int32) int32

//go:linkname Fn8636 github.com/syumai/phpwasm2go/p148.Fn8636
func Fn8636(*base.Module)

//go:linkname Fn8643 github.com/syumai/phpwasm2go/p148.Fn8643
func Fn8643(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8647 github.com/syumai/phpwasm2go/p147.Fn8647
func Fn8647(*base.Module, int32, int32, int32) int32

//go:linkname Fn8674 github.com/syumai/phpwasm2go/p147.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8821 github.com/syumai/phpwasm2go/p148.Fn8821
func Fn8821(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9019 github.com/syumai/phpwasm2go/p149.Fn9019
func Fn9019(*base.Module, int32) int32

//go:linkname Fn9034 github.com/syumai/phpwasm2go/p112.Fn9034
func Fn9034(*base.Module, int32, int32, int32, int64, int64, int32, int32) int32

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9286 github.com/syumai/phpwasm2go/p148.Fn9286
func Fn9286(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9378 github.com/syumai/phpwasm2go/p139.Fn9378
func Fn9378(*base.Module, int32) int32

//go:linkname Fn9406 github.com/syumai/phpwasm2go/p132.Fn9406
func Fn9406(*base.Module)

//go:linkname Fn9409 github.com/syumai/phpwasm2go/p144.Fn9409
func Fn9409(*base.Module, int32)

//go:linkname Fn9429 github.com/syumai/phpwasm2go/p85.Fn9429
func Fn9429(*base.Module, int32, int32) int32

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p140.Fn9438
func Fn9438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9439 github.com/syumai/phpwasm2go/p144.Fn9439
func Fn9439(*base.Module, int32, int32, int32) int32

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p109.Fn9524
func Fn9524(*base.Module, int32)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9537 github.com/syumai/phpwasm2go/p122.Fn9537
func Fn9537(*base.Module, int32, int32) int32

//go:linkname Fn9538 github.com/syumai/phpwasm2go/p128.Fn9538
func Fn9538(*base.Module, int32, int32) int32

//go:linkname Fn9539 github.com/syumai/phpwasm2go/p103.Fn9539
func Fn9539(*base.Module, int32, int32) int32

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9560 github.com/syumai/phpwasm2go/p138.Fn9560
func Fn9560(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p140.Fn9571
func Fn9571(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p62.Fn9576
func Fn9576(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p150.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p145.Fn9584
func Fn9584(*base.Module, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9588 github.com/syumai/phpwasm2go/p149.Fn9588
func Fn9588(*base.Module, int32, int32, int32) int32

//go:linkname Fn9603 github.com/syumai/phpwasm2go/p98.Fn9603
func Fn9603(*base.Module)

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p5.Fn9610
func Fn9610(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p143.Fn9613
func Fn9613(*base.Module)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9620 github.com/syumai/phpwasm2go/p137.Fn9620
func Fn9620(*base.Module, int32, int32, int32)

//go:linkname Fn9621 github.com/syumai/phpwasm2go/p151.Fn9621
func Fn9621(*base.Module, int32, int32, int32)

//go:linkname Fn9622 github.com/syumai/phpwasm2go/p151.Fn9622
func Fn9622(*base.Module, int32, int32, int32)

//go:linkname Fn9627 github.com/syumai/phpwasm2go/p151.Fn9627
func Fn9627(*base.Module, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9636 github.com/syumai/phpwasm2go/p148.Fn9636
func Fn9636(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p145.Fn9650
func Fn9650(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p145.Fn9651
func Fn9651(*base.Module, int32)

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p151.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9653 github.com/syumai/phpwasm2go/p132.Fn9653
func Fn9653(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p141.Fn9664
func Fn9664(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9666 github.com/syumai/phpwasm2go/p141.Fn9666
func Fn9666(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9667 github.com/syumai/phpwasm2go/p141.Fn9667
func Fn9667(*base.Module, int32, int32, int32, float64)

//go:linkname Fn9670 github.com/syumai/phpwasm2go/p134.Fn9670
func Fn9670(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9671 github.com/syumai/phpwasm2go/p143.Fn9671
func Fn9671(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9675 github.com/syumai/phpwasm2go/p143.Fn9675
func Fn9675(*base.Module, int32, int32, int32)

//go:linkname Fn9677 github.com/syumai/phpwasm2go/p149.Fn9677
func Fn9677(*base.Module, int32, int32)

//go:linkname Fn9678 github.com/syumai/phpwasm2go/p150.Fn9678
func Fn9678(*base.Module, int32)

//go:linkname Fn9679 github.com/syumai/phpwasm2go/p149.Fn9679
func Fn9679(*base.Module, int32, int32)

//go:linkname Fn9680 github.com/syumai/phpwasm2go/p149.Fn9680
func Fn9680(*base.Module, int32, float64)

//go:linkname Fn9682 github.com/syumai/phpwasm2go/p143.Fn9682
func Fn9682(*base.Module, int32, int32)

//go:linkname Fn9683 github.com/syumai/phpwasm2go/p143.Fn9683
func Fn9683(*base.Module, int32, int32, int32)

//go:linkname Fn9737 github.com/syumai/phpwasm2go/p139.Fn9737
func Fn9737(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9753 github.com/syumai/phpwasm2go/p143.Fn9753
func Fn9753(*base.Module, int32) int32

//go:linkname Fn9806 github.com/syumai/phpwasm2go/p139.Fn9806
func Fn9806(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10159 github.com/syumai/phpwasm2go/p118.Fn10159
func Fn10159(*base.Module, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10198 github.com/syumai/phpwasm2go/p143.Fn10198
func Fn10198(*base.Module, int32) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p131.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10226 github.com/syumai/phpwasm2go/p112.Fn10226
func Fn10226(*base.Module) int32

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p151.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10268 github.com/syumai/phpwasm2go/p151.Fn10268
func Fn10268(*base.Module, int32)

//go:linkname Fn10274 github.com/syumai/phpwasm2go/p147.Fn10274
func Fn10274(*base.Module, int32, int32)

//go:linkname Fn10285 github.com/syumai/phpwasm2go/p126.Fn10285
func Fn10285(*base.Module, int32, int32) int32

//go:linkname Fn10293 github.com/syumai/phpwasm2go/p92.Fn10293
func Fn10293(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10297 github.com/syumai/phpwasm2go/p134.Fn10297
func Fn10297(*base.Module, int32, int32) int32

//go:linkname Fn10301 github.com/syumai/phpwasm2go/p136.Fn10301
func Fn10301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10307 github.com/syumai/phpwasm2go/p136.Fn10307
func Fn10307(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10312 github.com/syumai/phpwasm2go/p136.Fn10312
func Fn10312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10556 github.com/syumai/phpwasm2go/p139.Fn10556
func Fn10556(*base.Module, int32, int32, int32)

//go:linkname Fn11193 github.com/syumai/phpwasm2go/p105.Fn11193
func Fn11193(*base.Module, int32, int32, int32) int32

//go:linkname Fn11194 github.com/syumai/phpwasm2go/p146.Fn11194
func Fn11194(*base.Module, int32, int32, int32)

//go:linkname Fn11381 github.com/syumai/phpwasm2go/p99.Fn11381
func Fn11381(*base.Module, int32)

//go:linkname Fn11394 github.com/syumai/phpwasm2go/p147.Fn11394
func Fn11394(*base.Module, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p144.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11447 github.com/syumai/phpwasm2go/p145.Fn11447
func Fn11447(*base.Module, int32)

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p117.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11477 github.com/syumai/phpwasm2go/p111.Fn11477
func Fn11477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11483 github.com/syumai/phpwasm2go/p150.Fn11483
func Fn11483(*base.Module, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p97.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p108.Fn11487
func Fn11487(*base.Module, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p104.Fn11494
func Fn11494(*base.Module, int32, int32) int32

//go:linkname Fn11495 github.com/syumai/phpwasm2go/p98.Fn11495
func Fn11495(*base.Module, int32, int32)

//go:linkname Fn11501 github.com/syumai/phpwasm2go/p97.Fn11501
func Fn11501(*base.Module, int32)

//go:linkname Fn11508 github.com/syumai/phpwasm2go/p72.Fn11508
func Fn11508(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11558 github.com/syumai/phpwasm2go/p144.Fn11558
func Fn11558(*base.Module, int32, int32)

//go:linkname Fn11751 github.com/syumai/phpwasm2go/p149.Fn11751
func Fn11751(*base.Module, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p128.Fn11809
func Fn11809(*base.Module, int32)

//go:linkname Fn11815 github.com/syumai/phpwasm2go/p120.Fn11815
func Fn11815(*base.Module, int32)

//go:linkname Fn11819 github.com/syumai/phpwasm2go/p88.Fn11819
func Fn11819(*base.Module, int32, int32)

//go:linkname Fn11836 github.com/syumai/phpwasm2go/p135.Fn11836
func Fn11836(*base.Module, int32, int32)

//go:linkname Fn11850 github.com/syumai/phpwasm2go/p87.Fn11850
func Fn11850(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11857 github.com/syumai/phpwasm2go/p102.Fn11857
func Fn11857(*base.Module, int32, int32) int32

//go:linkname Fn11866 github.com/syumai/phpwasm2go/p124.Fn11866
func Fn11866(*base.Module, int32) int32

//go:linkname Fn11870 github.com/syumai/phpwasm2go/p124.Fn11870
func Fn11870(*base.Module, int32) int32

//go:linkname Fn11884 github.com/syumai/phpwasm2go/p134.Fn11884
func Fn11884(*base.Module, int32) int32

//go:linkname Fn11901 github.com/syumai/phpwasm2go/p81.Fn11901
func Fn11901(*base.Module, int32, int32) int32

//go:linkname Fn11907 github.com/syumai/phpwasm2go/p138.Fn11907
func Fn11907(*base.Module, int32, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12046 github.com/syumai/phpwasm2go/p105.Fn12046
func Fn12046(*base.Module, int32, int32, int32) int32

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12088 github.com/syumai/phpwasm2go/p124.Fn12088
func Fn12088(*base.Module, int32, int32, int32) int32

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p148.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn12116 github.com/syumai/phpwasm2go/p151.Fn12116
func Fn12116(*base.Module, int32, int32)

//go:linkname Fn12133 github.com/syumai/phpwasm2go/p143.Fn12133
func Fn12133(*base.Module, int32) int32

//go:linkname Fn12136 github.com/syumai/phpwasm2go/p149.Fn12136
func Fn12136(*base.Module, int32)

//go:linkname Fn12168 github.com/syumai/phpwasm2go/p140.Fn12168
func Fn12168(*base.Module, int32) int32

//go:linkname Fn12182 github.com/syumai/phpwasm2go/p146.Fn12182
func Fn12182(*base.Module, int32)

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12227 github.com/syumai/phpwasm2go/p119.Fn12227
func Fn12227(*base.Module, int32, int32) int32

//go:linkname Fn12253 github.com/syumai/phpwasm2go/p49.Fn12253
func Fn12253(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12321 github.com/syumai/phpwasm2go/p141.Fn12321
func Fn12321(*base.Module, int32)

//go:linkname Fn12322 github.com/syumai/phpwasm2go/p141.Fn12322
func Fn12322(*base.Module, int32, int32)

//go:linkname Fn12323 github.com/syumai/phpwasm2go/p149.Fn12323
func Fn12323(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p139.Fn12326
func Fn12326(*base.Module, int32, int32, int32)

//go:linkname Fn12409 github.com/syumai/phpwasm2go/p51.Fn12409
func Fn12409(*base.Module, int32)

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p51.Fn12416
func Fn12416(*base.Module, int32)

//go:linkname Fn12437 github.com/syumai/phpwasm2go/p128.Fn12437
func Fn12437(*base.Module, int32, int32) int32

//go:linkname Fn12448 github.com/syumai/phpwasm2go/p132.Fn12448
func Fn12448(*base.Module, int32)

//go:linkname Fn12455 github.com/syumai/phpwasm2go/p136.Fn12455
func Fn12455(*base.Module, int32) int32

//go:linkname Fn12503 github.com/syumai/phpwasm2go/p118.Fn12503
func Fn12503(*base.Module, int32, int32) int32

//go:linkname Fn12584 github.com/syumai/phpwasm2go/p80.Fn12584
func Fn12584(*base.Module, int32, int32) int32

//go:linkname Fn12586 github.com/syumai/phpwasm2go/p119.Fn12586
func Fn12586(*base.Module, int32, int32, int32) int32

//go:linkname Fn12593 github.com/syumai/phpwasm2go/p137.Fn12593
func Fn12593(*base.Module, int32) int32

//go:linkname Fn12600 github.com/syumai/phpwasm2go/p149.Fn12600
func Fn12600(*base.Module, int32, int32, int32) int32

//go:linkname Fn12612 github.com/syumai/phpwasm2go/p125.Fn12612
func Fn12612(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p147.Fn12619
func Fn12619(*base.Module, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12626 github.com/syumai/phpwasm2go/p146.Fn12626
func Fn12626(*base.Module, int32, int32) int32

//go:linkname Fn12682 github.com/syumai/phpwasm2go/p60.Fn12682
func Fn12682(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12706 github.com/syumai/phpwasm2go/p34.Fn12706
func Fn12706(*base.Module, int32, int32, int32) int32

//go:linkname Fn12783 github.com/syumai/phpwasm2go/p50.Fn12783
func Fn12783(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12784 github.com/syumai/phpwasm2go/p107.Fn12784
func Fn12784(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p146.Fn12833
func Fn12833(*base.Module, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p137.Fn12834
func Fn12834(*base.Module, int32)

//go:linkname Fn12835 github.com/syumai/phpwasm2go/p116.Fn12835
func Fn12835(*base.Module, int32)

//go:linkname Fn12929 github.com/syumai/phpwasm2go/p137.Fn12929
func Fn12929(*base.Module, int32)

//go:linkname Fn12974 github.com/syumai/phpwasm2go/p132.Fn12974
func Fn12974(*base.Module, int32, int32, int32) int32

//go:linkname Fn13313 github.com/syumai/phpwasm2go/p142.Fn13313
func Fn13313(*base.Module, int32, int32)

//go:linkname Fn13319 github.com/syumai/phpwasm2go/p149.Fn13319
func Fn13319(*base.Module, int32, int32)

//go:linkname Fn13335 github.com/syumai/phpwasm2go/p150.Fn13335
func Fn13335(*base.Module, int32, int32, int32)

//go:linkname Fn13398 github.com/syumai/phpwasm2go/p150.Fn13398
func Fn13398(*base.Module, int32, int32, int32)

//go:linkname Fn13429 github.com/syumai/phpwasm2go/p138.Fn13429
func Fn13429(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn13447 github.com/syumai/phpwasm2go/p137.Fn13447
func Fn13447(*base.Module, int32) int32

//go:linkname Fn13464 github.com/syumai/phpwasm2go/p151.Fn13464
func Fn13464(*base.Module, int32, int32, int32)

//go:linkname Fn13536 github.com/syumai/phpwasm2go/p150.Fn13536
func Fn13536(*base.Module, int32) int32

//go:linkname Fn13543 github.com/syumai/phpwasm2go/p152.Fn13543
func Fn13543(*base.Module, int32) int32

//go:linkname Fn13572 github.com/syumai/phpwasm2go/p144.Fn13572
func Fn13572(*base.Module, int32, int64, int32) int32

//go:linkname Fn13883 github.com/syumai/phpwasm2go/p151.Fn13883
func Fn13883(*base.Module, int32, int32, int32) int32

//go:linkname Fn13886 github.com/syumai/phpwasm2go/p123.Fn13886
func Fn13886(*base.Module, int32) int32

//go:linkname Fn13897 github.com/syumai/phpwasm2go/p17.Fn13897
func Fn13897(*base.Module, int32, int32) int32

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p13.Fn13939
func Fn13939(*base.Module, int32, int32) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13947 github.com/syumai/phpwasm2go/p13.Fn13947
func Fn13947(*base.Module, int32, int32, int64) int32

//go:linkname Fn13974 github.com/syumai/phpwasm2go/p40.Fn13974
func Fn13974(*base.Module, int32) int32

//go:linkname Fn13979 github.com/syumai/phpwasm2go/p138.Fn13979
func Fn13979(*base.Module, int32) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p143.Fn13984
func Fn13984(*base.Module, int32, int32) int32

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn13986 github.com/syumai/phpwasm2go/p13.Fn13986
func Fn13986(*base.Module, int32, int32, int32) int32

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p80.Fn13989
func Fn13989(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn13993 github.com/syumai/phpwasm2go/p145.Fn13993
func Fn13993(*base.Module, int32, int32)

//go:linkname Fn14046 github.com/syumai/phpwasm2go/p130.Fn14046
func Fn14046(*base.Module, int32)

//go:linkname Fn14082 github.com/syumai/phpwasm2go/p140.Fn14082
func Fn14082(*base.Module, int32, int32) int32

//go:linkname Fn14104 github.com/syumai/phpwasm2go/p132.Fn14104
func Fn14104(*base.Module, int32, int32) int32

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p99.Fn14105
func Fn14105(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p13.Fn14124
func Fn14124(*base.Module, int32, int64) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14134 github.com/syumai/phpwasm2go/p64.Fn14134
func Fn14134(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14309 github.com/syumai/phpwasm2go/p54.Fn14309
func Fn14309(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14323 github.com/syumai/phpwasm2go/p120.Fn14323
func Fn14323(*base.Module, int32, int32, int32)

//go:linkname Fn14340 github.com/syumai/phpwasm2go/p52.Fn14340
func Fn14340(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14456 github.com/syumai/phpwasm2go/p99.Fn14456
func Fn14456(*base.Module, int32, int32, int32)

//go:linkname Fn14462 github.com/syumai/phpwasm2go/p133.Fn14462
func Fn14462(*base.Module, int32)

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14703 github.com/syumai/phpwasm2go/p61.Fn14703
func Fn14703(*base.Module, int32, int32) int32

//go:linkname Fn14712 github.com/syumai/phpwasm2go/p65.Fn14712
func Fn14712(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14719 github.com/syumai/phpwasm2go/p65.Fn14719
func Fn14719(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14967 github.com/syumai/phpwasm2go/p62.Fn14967
func Fn14967(*base.Module, int32, int32, int32) int32

//go:linkname Fn14980 github.com/syumai/phpwasm2go/p58.Fn14980
func Fn14980(*base.Module, int32, int32) int32

//go:linkname Fn15057 github.com/syumai/phpwasm2go/p140.Fn15057
func Fn15057(*base.Module, int32, int32) int32

//go:linkname Fn15083 github.com/syumai/phpwasm2go/p150.Fn15083
func Fn15083(*base.Module, int32) int32

//go:linkname Fn15085 github.com/syumai/phpwasm2go/p148.Fn15085
func Fn15085(*base.Module, int32, int32) int32

//go:linkname Fn15103 github.com/syumai/phpwasm2go/p151.Fn15103
func Fn15103(*base.Module, int32, int32, int32) int32

//go:linkname Fn15123 github.com/syumai/phpwasm2go/p150.Fn15123
func Fn15123(*base.Module, int32, int32)

//go:linkname Fn15128 github.com/syumai/phpwasm2go/p148.Fn15128
func Fn15128(*base.Module, int32) int32

//go:linkname Fn15217 github.com/syumai/phpwasm2go/p103.Fn15217
func Fn15217(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15222 github.com/syumai/phpwasm2go/p136.Fn15222
func Fn15222(*base.Module, int32) int32

//go:linkname Fn15232 github.com/syumai/phpwasm2go/p148.Fn15232
func Fn15232(*base.Module, int32, int32, int32) int32

//go:linkname Fn15236 github.com/syumai/phpwasm2go/p110.Fn15236
func Fn15236(*base.Module, int32, int32) int32

//go:linkname Fn15239 github.com/syumai/phpwasm2go/p147.Fn15239
func Fn15239(*base.Module, int32, int32, int32) int32

//go:linkname Fn15251 github.com/syumai/phpwasm2go/p150.Fn15251
func Fn15251(*base.Module, int32, int32, int32) int32

//go:linkname Fn15285 github.com/syumai/phpwasm2go/p148.Fn15285
func Fn15285(*base.Module, int32) int32

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p118.Fn15289
func Fn15289(*base.Module, int32)

//go:linkname Fn15312 github.com/syumai/phpwasm2go/p144.Fn15312
func Fn15312(*base.Module, int32)

//go:linkname Fn15345 github.com/syumai/phpwasm2go/p151.Fn15345
func Fn15345(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15374 github.com/syumai/phpwasm2go/p147.Fn15374
func Fn15374(*base.Module) int32

//go:linkname Fn15375 github.com/syumai/phpwasm2go/p148.Fn15375
func Fn15375(*base.Module, int32)

//go:linkname Fn15376 github.com/syumai/phpwasm2go/p111.Fn15376
func Fn15376(*base.Module, int32, int32, int32) int32

//go:linkname Fn15978 github.com/syumai/phpwasm2go/p127.Fn15978
func Fn15978(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32)

//go:linkname Fn16185 github.com/syumai/phpwasm2go/p27.Fn16185
func Fn16185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16207 github.com/syumai/phpwasm2go/p147.Fn16207
func Fn16207(*base.Module, int32)

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p151.Fn16240
func Fn16240(*base.Module) int32

//go:linkname Fn16241 github.com/syumai/phpwasm2go/p150.Fn16241
func Fn16241(*base.Module, int32)

//go:linkname Fn16296 github.com/syumai/phpwasm2go/p34.Fn16296
func Fn16296(*base.Module, int32, int32, int32)

//go:linkname Fn16456 github.com/syumai/phpwasm2go/p149.Fn16456
func Fn16456(*base.Module, int32)

//go:linkname Fn16486 github.com/syumai/phpwasm2go/p150.Fn16486
func Fn16486(*base.Module, int32, int32, int32) int32

//go:linkname Fn16526 github.com/syumai/phpwasm2go/p138.Fn16526
func Fn16526(*base.Module, int32) int32

//go:linkname Fn16559 github.com/syumai/phpwasm2go/p48.Fn16559
func Fn16559(*base.Module, int32, int32, int32) int32

//go:linkname Fn16560 github.com/syumai/phpwasm2go/p135.Fn16560
func Fn16560(*base.Module, int32, int32) int32

//go:linkname Fn16622 github.com/syumai/phpwasm2go/p92.Fn16622
func Fn16622(*base.Module, int32, int32) int32

//go:linkname Fn16629 github.com/syumai/phpwasm2go/p141.Fn16629
func Fn16629(*base.Module) int32

//go:linkname Fn16633 github.com/syumai/phpwasm2go/p146.Fn16633
func Fn16633(*base.Module, int32)

//go:linkname Fn16642 github.com/syumai/phpwasm2go/p149.Fn16642
func Fn16642(*base.Module, int32) int32

//go:linkname Fn16725 github.com/syumai/phpwasm2go/p52.Fn16725
func Fn16725(*base.Module, int32, int32) int32

//go:linkname Fn16784 github.com/syumai/phpwasm2go/p133.Fn16784
func Fn16784(*base.Module, int32, int32) int32

//go:linkname Fn16797 github.com/syumai/phpwasm2go/p146.Fn16797
func Fn16797(*base.Module, int32) int32

//go:linkname Fn16799 github.com/syumai/phpwasm2go/p126.Fn16799
func Fn16799(*base.Module, int32, int32) int32

//go:linkname Fn16981 github.com/syumai/phpwasm2go/p27.Fn16981
func Fn16981(*base.Module, int64) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17008 github.com/syumai/phpwasm2go/p27.Fn17008
func Fn17008(*base.Module, int32, int32, int32) int32

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p149.Fn17011
func Fn17011(*base.Module, int32, int32, int32)

//go:linkname Fn17012 github.com/syumai/phpwasm2go/p119.Fn17012
func Fn17012(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p148.Fn17013
func Fn17013(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17014 github.com/syumai/phpwasm2go/p150.Fn17014
func Fn17014(*base.Module, int32, int32)

//go:linkname Fn17016 github.com/syumai/phpwasm2go/p151.Fn17016
func Fn17016(*base.Module, int32, int32, int32) int32

//go:linkname Fn17018 github.com/syumai/phpwasm2go/p150.Fn17018
func Fn17018(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17022 github.com/syumai/phpwasm2go/p143.Fn17022
func Fn17022(*base.Module, int32, int32) int32

//go:linkname Fn17070 github.com/syumai/phpwasm2go/p112.Fn17070
func Fn17070(*base.Module, int32, int32) int32

//go:linkname Fn17072 github.com/syumai/phpwasm2go/p117.Fn17072
func Fn17072(*base.Module, int32, int32) int32

//go:linkname Fn17075 github.com/syumai/phpwasm2go/p152.Fn17075
func Fn17075(*base.Module, int32, int32) int32

//go:linkname Fn17088 github.com/syumai/phpwasm2go/p140.Fn17088
func Fn17088(*base.Module, int32, int32, int32) int32

//go:linkname Fn17090 github.com/syumai/phpwasm2go/p149.Fn17090
func Fn17090(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17091 github.com/syumai/phpwasm2go/p147.Fn17091
func Fn17091(*base.Module, int32, int32) int32

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p148.Fn17093
func Fn17093(*base.Module, int32, int32, int32) int32

//go:linkname Fn17123 github.com/syumai/phpwasm2go/p148.Fn17123
func Fn17123(*base.Module, int32, int32) int32

//go:linkname Fn17133 github.com/syumai/phpwasm2go/p118.Fn17133
func Fn17133(*base.Module, int32)

//go:linkname Fn17187 github.com/syumai/phpwasm2go/p150.Fn17187
func Fn17187(*base.Module, int32, int32) int32

//go:linkname Fn17243 github.com/syumai/phpwasm2go/p117.Fn17243
func Fn17243(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17245 github.com/syumai/phpwasm2go/p79.Fn17245
func Fn17245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17246 github.com/syumai/phpwasm2go/p79.Fn17246
func Fn17246(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17267 github.com/syumai/phpwasm2go/p130.Fn17267
func Fn17267(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p90.Fn17280
func Fn17280(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17283 github.com/syumai/phpwasm2go/p151.Fn17283
func Fn17283(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17466 github.com/syumai/phpwasm2go/p139.Fn17466
func Fn17466(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17494 github.com/syumai/phpwasm2go/p34.Fn17494
func Fn17494(*base.Module, int32, int32, int32)

//go:linkname Fn17661 github.com/syumai/phpwasm2go/p40.Fn17661
func Fn17661(*base.Module, int32, int32, int32)

//go:linkname Fn17695 github.com/syumai/phpwasm2go/p29.Fn17695
func Fn17695(*base.Module, int32, int32, int32)

//go:linkname Fn17706 github.com/syumai/phpwasm2go/p150.Fn17706
func Fn17706(*base.Module, int32) int32

//go:linkname Fn17711 github.com/syumai/phpwasm2go/p151.Fn17711
func Fn17711(*base.Module, int32, int32) int32

//go:linkname Fn17714 github.com/syumai/phpwasm2go/p27.Fn17714
func Fn17714(*base.Module, int32, int32) int32

//go:linkname Fn17721 github.com/syumai/phpwasm2go/p148.Fn17721
func Fn17721(*base.Module, int32)

//go:linkname Fn17773 github.com/syumai/phpwasm2go/p96.Fn17773
func Fn17773(*base.Module, int32, int32, int32)

//go:linkname Fn18253 github.com/syumai/phpwasm2go/p147.Fn18253
func Fn18253(*base.Module, int32, int32) int32

//go:linkname Fn18265 github.com/syumai/phpwasm2go/p148.Fn18265
func Fn18265(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18386 github.com/syumai/phpwasm2go/p105.Fn18386
func Fn18386(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18389 github.com/syumai/phpwasm2go/p123.Fn18389
func Fn18389(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18893 github.com/syumai/phpwasm2go/p58.Fn18893
func Fn18893(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19079 github.com/syumai/phpwasm2go/p143.Fn19079
func Fn19079(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19082 github.com/syumai/phpwasm2go/p138.Fn19082
func Fn19082(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20177 github.com/syumai/phpwasm2go/p92.Fn20177
func Fn20177(*base.Module, int32, int32, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p151.Fn20724
func Fn20724(*base.Module, int32, int32)

//go:linkname Fn20728 github.com/syumai/phpwasm2go/p77.Fn20728
func Fn20728(*base.Module, int32, int32, int32) int32

//go:linkname Fn20769 github.com/syumai/phpwasm2go/p149.Fn20769
func Fn20769(*base.Module, int32, int32, int32) int32

//go:linkname Fn20826 github.com/syumai/phpwasm2go/p143.Fn20826
func Fn20826(*base.Module, int32, int32, int32) int32

//go:linkname Fn21087 github.com/syumai/phpwasm2go/p87.Fn21087
func Fn21087(*base.Module, int32, int32, int32) int32

//go:linkname Fn21444 github.com/syumai/phpwasm2go/p46.Fn21444
func Fn21444(*base.Module, int32, int32) int32

//go:linkname Fn21447 github.com/syumai/phpwasm2go/p76.Fn21447
func Fn21447(*base.Module, int32, int32, int32) int32

//go:linkname Fn21631 github.com/syumai/phpwasm2go/p123.Fn21631
func Fn21631(*base.Module, int32, int32, int32) int32

//go:linkname Fn21648 github.com/syumai/phpwasm2go/p141.Fn21648
func Fn21648(*base.Module, int32, int32) int32

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21970 github.com/syumai/phpwasm2go/p151.Fn21970
func Fn21970(*base.Module, int32) int32

//go:linkname Fn21972 github.com/syumai/phpwasm2go/p94.Fn21972
func Fn21972(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22072 github.com/syumai/phpwasm2go/p141.Fn22072
func Fn22072(*base.Module, int32) int32

//go:linkname Fn22115 github.com/syumai/phpwasm2go/p135.Fn22115
func Fn22115(*base.Module, int32, int32, int32) int32

//go:linkname Fn22140 github.com/syumai/phpwasm2go/p51.Fn22140
func Fn22140(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22324 github.com/syumai/phpwasm2go/p145.Fn22324
func Fn22324(*base.Module, int32)

//go:linkname Fn22444 github.com/syumai/phpwasm2go/p107.Fn22444
func Fn22444(*base.Module, int32, int32) int32

//go:linkname Fn22753 github.com/syumai/phpwasm2go/p125.Fn22753
func Fn22753(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22754 github.com/syumai/phpwasm2go/p104.Fn22754
func Fn22754(*base.Module, int32, int32) int32

//go:linkname Fn22765 github.com/syumai/phpwasm2go/p150.Fn22765
func Fn22765(*base.Module, int32)

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn22921 github.com/syumai/phpwasm2go/p135.Fn22921
func Fn22921(*base.Module, int32, int32) int32

//go:linkname Fn22936 github.com/syumai/phpwasm2go/p124.Fn22936
func Fn22936(*base.Module, int32, int32, int32)

//go:linkname Fn22940 github.com/syumai/phpwasm2go/p138.Fn22940
func Fn22940(*base.Module, int32, int32)

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23005 github.com/syumai/phpwasm2go/p147.Fn23005
func Fn23005(*base.Module, int32)

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p76.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p137.Fn23030
func Fn23030(*base.Module, int32, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p144.Fn23033
func Fn23033(*base.Module, int32, int32) int32

//go:linkname Fn23034 github.com/syumai/phpwasm2go/p150.Fn23034
func Fn23034(*base.Module, int32, int32, int32) int32

//go:linkname Fn23039 github.com/syumai/phpwasm2go/p135.Fn23039
func Fn23039(*base.Module, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32)

//go:linkname Fn23058 github.com/syumai/phpwasm2go/p145.Fn23058
func Fn23058(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p145.Fn23060
func Fn23060(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23139 github.com/syumai/phpwasm2go/p140.Fn23139
func Fn23139(*base.Module, int32)

//go:linkname Fn23150 github.com/syumai/phpwasm2go/p143.Fn23150
func Fn23150(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23156 github.com/syumai/phpwasm2go/p151.Fn23156
func Fn23156(*base.Module, int32, int32, int32) int32

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p5.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23164 github.com/syumai/phpwasm2go/p5.Fn23164
func Fn23164(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23166 github.com/syumai/phpwasm2go/p5.Fn23166
func Fn23166(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23269 github.com/syumai/phpwasm2go/p83.Fn23269
func Fn23269(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23298 github.com/syumai/phpwasm2go/p133.Fn23298
func Fn23298(*base.Module, int32, int64)

//go:linkname Fn23305 github.com/syumai/phpwasm2go/p115.Fn23305
func Fn23305(*base.Module, int32, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p146.Fn23369
func Fn23369(*base.Module, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p146.Fn23372
func Fn23372(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23374 github.com/syumai/phpwasm2go/p146.Fn23374
func Fn23374(*base.Module, int32)

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p137.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p136.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn23394 github.com/syumai/phpwasm2go/p148.Fn23394
func Fn23394(*base.Module, int32, int32) int32

//go:linkname Fn23402 github.com/syumai/phpwasm2go/p151.Fn23402
func Fn23402(*base.Module, int32, int32, int32) int32

//go:linkname Fn23697 github.com/syumai/phpwasm2go/p35.Fn23697
func Fn23697(*base.Module, int32, int32)

//go:linkname Fn23837 github.com/syumai/phpwasm2go/p148.Fn23837
func Fn23837(*base.Module, int32) int32

//go:linkname Fn23844 github.com/syumai/phpwasm2go/p150.Fn23844
func Fn23844(*base.Module, int32) int32

//go:linkname Fn23848 github.com/syumai/phpwasm2go/p141.Fn23848
func Fn23848(*base.Module, int32, int32) float64

//go:linkname Fn23850 github.com/syumai/phpwasm2go/p151.Fn23850
func Fn23850(*base.Module, int32, float64)

//go:linkname Fn23851 github.com/syumai/phpwasm2go/p151.Fn23851
func Fn23851(*base.Module, int32, int32)

//go:linkname Fn23858 github.com/syumai/phpwasm2go/p142.Fn23858
func Fn23858(*base.Module, int32, int32)

//go:linkname Fn23866 github.com/syumai/phpwasm2go/p151.Fn23866
func Fn23866(*base.Module, int32) int32

//go:linkname Fn23875 github.com/syumai/phpwasm2go/p145.Fn23875
func Fn23875(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23877 github.com/syumai/phpwasm2go/p108.Fn23877
func Fn23877(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23878 github.com/syumai/phpwasm2go/p121.Fn23878
func Fn23878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23889 github.com/syumai/phpwasm2go/p148.Fn23889
func Fn23889(*base.Module, int32, int32, int32) int32

//go:linkname Fn23892 github.com/syumai/phpwasm2go/p123.Fn23892
func Fn23892(*base.Module, int32, int32, int32) int32

//go:linkname Fn23893 github.com/syumai/phpwasm2go/p146.Fn23893
func Fn23893(*base.Module, int32, int32)

//go:linkname Fn23902 github.com/syumai/phpwasm2go/p145.Fn23902
func Fn23902(*base.Module, int32, int32, int32) int32

//go:linkname Fn23903 github.com/syumai/phpwasm2go/p149.Fn23903
func Fn23903(*base.Module, int32) int32

//go:linkname Fn24086 github.com/syumai/phpwasm2go/p121.Fn24086
func Fn24086(*base.Module, int32, int32) int32

//go:linkname Fn24196 github.com/syumai/phpwasm2go/p142.Fn24196
func Fn24196(*base.Module, int32, int64)

//go:linkname Fn24217 github.com/syumai/phpwasm2go/p110.Fn24217
func Fn24217(*base.Module, int32, float64)

//go:linkname Fn24239 github.com/syumai/phpwasm2go/p67.Fn24239
func Fn24239(*base.Module, int32, int32, int32)

//go:linkname Fn24419 github.com/syumai/phpwasm2go/p150.Fn24419
func Fn24419(*base.Module, int32) int32

//go:linkname Fn24570 github.com/syumai/phpwasm2go/p147.Fn24570
func Fn24570(*base.Module, int32) int32

//go:linkname Fn24572 github.com/syumai/phpwasm2go/p145.Fn24572
func Fn24572(*base.Module, int32, int32, int32) int32

//go:linkname Fn24754 github.com/syumai/phpwasm2go/p149.Fn24754
func Fn24754(*base.Module, int32, int64, int32, int32, int32, int32)

//go:linkname Fn24760 github.com/syumai/phpwasm2go/p100.Fn24760
func Fn24760(*base.Module, int32, int32, int32, float64, int32, int32, int32)

//go:linkname Fn24869 github.com/syumai/phpwasm2go/p102.Fn24869
func Fn24869(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24914 github.com/syumai/phpwasm2go/p137.Fn24914
func Fn24914(*base.Module, int32, int32) int32

//go:linkname Fn24981 github.com/syumai/phpwasm2go/p148.Fn24981
func Fn24981(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25005 github.com/syumai/phpwasm2go/p148.Fn25005
func Fn25005(*base.Module, int32, int32)

//go:linkname Fn25108 github.com/syumai/phpwasm2go/p139.Fn25108
func Fn25108(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25218 github.com/syumai/phpwasm2go/p106.Fn25218
func Fn25218(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25357 github.com/syumai/phpwasm2go/p140.Fn25357
func Fn25357(*base.Module, int32, int32) int32

//go:linkname Fn25624 github.com/syumai/phpwasm2go/p150.Fn25624
func Fn25624(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26043 github.com/syumai/phpwasm2go/p148.Fn26043
func Fn26043(*base.Module, int32, int32)

//go:linkname Fn26045 github.com/syumai/phpwasm2go/p104.Fn26045
func Fn26045(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p150.Fn26090
func Fn26090(*base.Module, int32) int32

//go:linkname Fn26092 github.com/syumai/phpwasm2go/p151.Fn26092
func Fn26092(*base.Module, int32, int32) int32

//go:linkname Fn26096 github.com/syumai/phpwasm2go/p150.Fn26096
func Fn26096(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26103 github.com/syumai/phpwasm2go/p115.Fn26103
func Fn26103(*base.Module, int32, int32, int32) int32

//go:linkname Fn26104 github.com/syumai/phpwasm2go/p149.Fn26104
func Fn26104(*base.Module, int32, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p93.Fn26107
func Fn26107(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26182 github.com/syumai/phpwasm2go/p140.Fn26182
func Fn26182(*base.Module, float64, float64) float64

//go:linkname Fn26183 github.com/syumai/phpwasm2go/p40.Fn26183
func Fn26183(*base.Module, float64, int32) int32

//go:linkname Fn26184 github.com/syumai/phpwasm2go/p140.Fn26184
func Fn26184(*base.Module, float64, float64, int32) float64

//go:linkname Fn26201 github.com/syumai/phpwasm2go/p102.Fn26201
func Fn26201(*base.Module, float64) float64

//go:linkname Fn26209 github.com/syumai/phpwasm2go/p115.Fn26209
func Fn26209(*base.Module, float64, float64, int32) float64

//go:linkname Fn26229 github.com/syumai/phpwasm2go/p144.Fn26229
func Fn26229(*base.Module, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p120.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p135.Fn26282
func Fn26282(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p149.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p134.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26474 github.com/syumai/phpwasm2go/p138.Fn26474
func Fn26474(*base.Module, int32, int32) int32
