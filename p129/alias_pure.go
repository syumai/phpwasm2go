//go:build !arm64 && !amd64

package p129

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn99 github.com/syumai/phpwasm2go/p149.Fn99
func Fn99(*base.Module, int32, int32)

//go:linkname Fn169 github.com/syumai/phpwasm2go/p146.Fn169
func Fn169(*base.Module, int32, int32, int32)

//go:linkname Fn241 github.com/syumai/phpwasm2go/p149.Fn241
func Fn241(*base.Module, int32, int32) int32

//go:linkname Fn254 github.com/syumai/phpwasm2go/p148.Fn254
func Fn254(*base.Module, int32, int32, int32) int32

//go:linkname Fn588 github.com/syumai/phpwasm2go/p81.Fn588
func Fn588(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn596 github.com/syumai/phpwasm2go/p112.Fn596
func Fn596(*base.Module, int32, int32, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p127.Fn597
func Fn597(*base.Module, int32, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p136.Fn604
func Fn604(*base.Module, int32, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p149.Fn605
func Fn605(*base.Module, int32, int64)

//go:linkname Fn606 github.com/syumai/phpwasm2go/p77.Fn606
func Fn606(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1108 github.com/syumai/phpwasm2go/p81.Fn1108
func Fn1108(*base.Module, int32, int32, int32)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p142.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p99.Fn1406
func Fn1406(*base.Module, int32, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p138.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p137.Fn1413
func Fn1413(*base.Module, int32, int32) int32

//go:linkname Fn1417 github.com/syumai/phpwasm2go/p142.Fn1417
func Fn1417(*base.Module, int32, int32)

//go:linkname Fn1418 github.com/syumai/phpwasm2go/p146.Fn1418
func Fn1418(*base.Module, int32, int32)

//go:linkname Fn1516 github.com/syumai/phpwasm2go/p18.Fn1516
func Fn1516(*base.Module, int32) int32

//go:linkname Fn1517 github.com/syumai/phpwasm2go/p142.Fn1517
func Fn1517(*base.Module, int32, int32)

//go:linkname Fn1993 github.com/syumai/phpwasm2go/p142.Fn1993
func Fn1993(*base.Module, int32)

//go:linkname Fn1997 github.com/syumai/phpwasm2go/p150.Fn1997
func Fn1997(*base.Module, int32) int32

//go:linkname Fn1998 github.com/syumai/phpwasm2go/p143.Fn1998
func Fn1998(*base.Module, int32) int32

//go:linkname Fn2199 github.com/syumai/phpwasm2go/p144.Fn2199
func Fn2199(*base.Module)

//go:linkname Fn2292 github.com/syumai/phpwasm2go/p131.Fn2292
func Fn2292(*base.Module, int32, int32, int32) int32

//go:linkname Fn2348 github.com/syumai/phpwasm2go/p146.Fn2348
func Fn2348(*base.Module, int32)

//go:linkname Fn2352 github.com/syumai/phpwasm2go/p16.Fn2352
func Fn2352(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2510 github.com/syumai/phpwasm2go/p138.Fn2510
func Fn2510(*base.Module) int32

//go:linkname Fn2512 github.com/syumai/phpwasm2go/p104.Fn2512
func Fn2512(*base.Module, int32, int32) int32

//go:linkname Fn2592 github.com/syumai/phpwasm2go/p150.Fn2592
func Fn2592(*base.Module, int32, int32, int32) int32

//go:linkname Fn2645 github.com/syumai/phpwasm2go/p151.Fn2645
func Fn2645(*base.Module, int32, int32) int32

//go:linkname Fn2873 github.com/syumai/phpwasm2go/p67.Fn2873
func Fn2873(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2874 github.com/syumai/phpwasm2go/p150.Fn2874
func Fn2874(*base.Module, int32) int32

//go:linkname Fn2875 github.com/syumai/phpwasm2go/p126.Fn2875
func Fn2875(*base.Module, int32, int32, int32)

//go:linkname Fn3214 github.com/syumai/phpwasm2go/p148.Fn3214
func Fn3214(*base.Module, int32) int32

//go:linkname Fn3215 github.com/syumai/phpwasm2go/p107.Fn3215
func Fn3215(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3216 github.com/syumai/phpwasm2go/p147.Fn3216
func Fn3216(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3254 github.com/syumai/phpwasm2go/p148.Fn3254
func Fn3254(*base.Module) int32

//go:linkname Fn3257 github.com/syumai/phpwasm2go/p144.Fn3257
func Fn3257(*base.Module, int32)

//go:linkname Fn3362 github.com/syumai/phpwasm2go/p151.Fn3362
func Fn3362(*base.Module, int32)

//go:linkname Fn3363 github.com/syumai/phpwasm2go/p147.Fn3363
func Fn3363(*base.Module, int32, int32) int32

//go:linkname Fn3364 github.com/syumai/phpwasm2go/p146.Fn3364
func Fn3364(*base.Module, int32, int32) int32

//go:linkname Fn3390 github.com/syumai/phpwasm2go/p136.Fn3390
func Fn3390(*base.Module, int32, int32) int32

//go:linkname Fn3424 github.com/syumai/phpwasm2go/p149.Fn3424
func Fn3424(*base.Module, int32, int32)

//go:linkname Fn3941 github.com/syumai/phpwasm2go/p63.Fn3941
func Fn3941(*base.Module, int32, int32, int32)

//go:linkname Fn3942 github.com/syumai/phpwasm2go/p150.Fn3942
func Fn3942(*base.Module, int32, int32)

//go:linkname Fn3953 github.com/syumai/phpwasm2go/p151.Fn3953
func Fn3953(*base.Module, int32, int32, int32) int32

//go:linkname Fn3992 github.com/syumai/phpwasm2go/p140.Fn3992
func Fn3992(*base.Module)

//go:linkname Fn4266 github.com/syumai/phpwasm2go/p150.Fn4266
func Fn4266(*base.Module, int32)

//go:linkname Fn4274 github.com/syumai/phpwasm2go/p151.Fn4274
func Fn4274(*base.Module, int32, int32)

//go:linkname Fn4276 github.com/syumai/phpwasm2go/p151.Fn4276
func Fn4276(*base.Module, int32)

//go:linkname Fn4304 github.com/syumai/phpwasm2go/p136.Fn4304
func Fn4304(*base.Module, int32) int32

//go:linkname Fn4344 github.com/syumai/phpwasm2go/p148.Fn4344
func Fn4344(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p149.Fn4881
func Fn4881(*base.Module, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p149.Fn4890
func Fn4890(*base.Module, int32, int32) int32

//go:linkname Fn4927 github.com/syumai/phpwasm2go/p95.Fn4927
func Fn4927(*base.Module, int32, int32, int32) int32

//go:linkname Fn4931 github.com/syumai/phpwasm2go/p142.Fn4931
func Fn4931(*base.Module, int32, int32) int32

//go:linkname Fn4949 github.com/syumai/phpwasm2go/p149.Fn4949
func Fn4949(*base.Module, int32)

//go:linkname Fn5054 github.com/syumai/phpwasm2go/p150.Fn5054
func Fn5054(*base.Module, int32, int32, int32)

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p149.Fn5067
func Fn5067(*base.Module, int32, int32, int32) int32

//go:linkname Fn5070 github.com/syumai/phpwasm2go/p146.Fn5070
func Fn5070(*base.Module, int32, int32, int32) int32

//go:linkname Fn5340 github.com/syumai/phpwasm2go/p145.Fn5340
func Fn5340(*base.Module, int32)

//go:linkname Fn5341 github.com/syumai/phpwasm2go/p147.Fn5341
func Fn5341(*base.Module, int32)

//go:linkname Fn5448 github.com/syumai/phpwasm2go/p147.Fn5448
func Fn5448(*base.Module, int32, int32, int32)

//go:linkname Fn5457 github.com/syumai/phpwasm2go/p143.Fn5457
func Fn5457(*base.Module, int32, int32) int32

//go:linkname Fn5523 github.com/syumai/phpwasm2go/p146.Fn5523
func Fn5523(*base.Module, int32, int32, int32) int32

//go:linkname Fn5593 github.com/syumai/phpwasm2go/p141.Fn5593
func Fn5593(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5880 github.com/syumai/phpwasm2go/p116.Fn5880
func Fn5880(*base.Module, int32, int32, int32)

//go:linkname Fn6125 github.com/syumai/phpwasm2go/p47.Fn6125
func Fn6125(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6203 github.com/syumai/phpwasm2go/p146.Fn6203
func Fn6203(*base.Module, int32)

//go:linkname Fn6206 github.com/syumai/phpwasm2go/p142.Fn6206
func Fn6206(*base.Module, int32, int32)

//go:linkname Fn6422 github.com/syumai/phpwasm2go/p151.Fn6422
func Fn6422(*base.Module, int32)

//go:linkname Fn6423 github.com/syumai/phpwasm2go/p147.Fn6423
func Fn6423(*base.Module, int32)

//go:linkname Fn6580 github.com/syumai/phpwasm2go/p149.Fn6580
func Fn6580(*base.Module, int32)

//go:linkname Fn6824 github.com/syumai/phpwasm2go/p150.Fn6824
func Fn6824(*base.Module, int32, int32) int32

//go:linkname Fn6832 github.com/syumai/phpwasm2go/p138.Fn6832
func Fn6832(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn7395 github.com/syumai/phpwasm2go/p109.Fn7395
func Fn7395(*base.Module, int32, int32, int32) int32

//go:linkname Fn7538 github.com/syumai/phpwasm2go/p92.Fn7538
func Fn7538(*base.Module, int32, int32) int32

//go:linkname Fn7785 github.com/syumai/phpwasm2go/p121.Fn7785
func Fn7785(*base.Module, int32, int32, int32)

//go:linkname Fn7889 github.com/syumai/phpwasm2go/p89.Fn7889
func Fn7889(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8210 github.com/syumai/phpwasm2go/p119.Fn8210
func Fn8210(*base.Module, int32, int32) int32

//go:linkname Fn8617 github.com/syumai/phpwasm2go/p124.Fn8617
func Fn8617(*base.Module, int32) int32

//go:linkname Fn8635 github.com/syumai/phpwasm2go/p148.Fn8635
func Fn8635(*base.Module)

//go:linkname Fn8642 github.com/syumai/phpwasm2go/p148.Fn8642
func Fn8642(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8646 github.com/syumai/phpwasm2go/p147.Fn8646
func Fn8646(*base.Module, int32, int32, int32) int32

//go:linkname Fn8673 github.com/syumai/phpwasm2go/p147.Fn8673
func Fn8673(*base.Module, int32) int32

//go:linkname Fn8820 github.com/syumai/phpwasm2go/p148.Fn8820
func Fn8820(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9018 github.com/syumai/phpwasm2go/p149.Fn9018
func Fn9018(*base.Module, int32) int32

//go:linkname Fn9033 github.com/syumai/phpwasm2go/p112.Fn9033
func Fn9033(*base.Module, int32, int32, int32, int64, int64, int32, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9285 github.com/syumai/phpwasm2go/p148.Fn9285
func Fn9285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9377 github.com/syumai/phpwasm2go/p139.Fn9377
func Fn9377(*base.Module, int32) int32

//go:linkname Fn9405 github.com/syumai/phpwasm2go/p132.Fn9405
func Fn9405(*base.Module)

//go:linkname Fn9408 github.com/syumai/phpwasm2go/p144.Fn9408
func Fn9408(*base.Module, int32)

//go:linkname Fn9428 github.com/syumai/phpwasm2go/p85.Fn9428
func Fn9428(*base.Module, int32, int32) int32

//go:linkname Fn9437 github.com/syumai/phpwasm2go/p140.Fn9437
func Fn9437(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p144.Fn9438
func Fn9438(*base.Module, int32, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p149.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9536 github.com/syumai/phpwasm2go/p122.Fn9536
func Fn9536(*base.Module, int32, int32) int32

//go:linkname Fn9537 github.com/syumai/phpwasm2go/p147.Fn9537
func Fn9537(*base.Module, int32, int32) int32

//go:linkname Fn9538 github.com/syumai/phpwasm2go/p103.Fn9538
func Fn9538(*base.Module, int32, int32) int32

//go:linkname Fn9547 github.com/syumai/phpwasm2go/p139.Fn9547
func Fn9547(*base.Module) int32

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9559 github.com/syumai/phpwasm2go/p138.Fn9559
func Fn9559(*base.Module) int32

//go:linkname Fn9570 github.com/syumai/phpwasm2go/p140.Fn9570
func Fn9570(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p62.Fn9575
func Fn9575(*base.Module, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p150.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32, int32, int32) int32

//go:linkname Fn9602 github.com/syumai/phpwasm2go/p98.Fn9602
func Fn9602(*base.Module)

//go:linkname Fn9609 github.com/syumai/phpwasm2go/p5.Fn9609
func Fn9609(*base.Module, int32) int32

//go:linkname Fn9612 github.com/syumai/phpwasm2go/p143.Fn9612
func Fn9612(*base.Module)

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

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn9649 github.com/syumai/phpwasm2go/p145.Fn9649
func Fn9649(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p145.Fn9650
func Fn9650(*base.Module, int32)

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p151.Fn9651
func Fn9651(*base.Module, int32, int32, int32) int32

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p132.Fn9652
func Fn9652(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p141.Fn9663
func Fn9663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p141.Fn9665
func Fn9665(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9666 github.com/syumai/phpwasm2go/p141.Fn9666
func Fn9666(*base.Module, int32, int32, int32, float64)

//go:linkname Fn9669 github.com/syumai/phpwasm2go/p134.Fn9669
func Fn9669(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9670 github.com/syumai/phpwasm2go/p143.Fn9670
func Fn9670(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9674 github.com/syumai/phpwasm2go/p143.Fn9674
func Fn9674(*base.Module, int32, int32, int32)

//go:linkname Fn9676 github.com/syumai/phpwasm2go/p149.Fn9676
func Fn9676(*base.Module, int32, int32)

//go:linkname Fn9677 github.com/syumai/phpwasm2go/p150.Fn9677
func Fn9677(*base.Module, int32)

//go:linkname Fn9678 github.com/syumai/phpwasm2go/p149.Fn9678
func Fn9678(*base.Module, int32, int32)

//go:linkname Fn9679 github.com/syumai/phpwasm2go/p149.Fn9679
func Fn9679(*base.Module, int32, float64)

//go:linkname Fn9681 github.com/syumai/phpwasm2go/p143.Fn9681
func Fn9681(*base.Module, int32, int32)

//go:linkname Fn9682 github.com/syumai/phpwasm2go/p143.Fn9682
func Fn9682(*base.Module, int32, int32, int32)

//go:linkname Fn9736 github.com/syumai/phpwasm2go/p139.Fn9736
func Fn9736(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9752 github.com/syumai/phpwasm2go/p143.Fn9752
func Fn9752(*base.Module, int32) int32

//go:linkname Fn9805 github.com/syumai/phpwasm2go/p139.Fn9805
func Fn9805(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10158 github.com/syumai/phpwasm2go/p130.Fn10158
func Fn10158(*base.Module, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10197 github.com/syumai/phpwasm2go/p143.Fn10197
func Fn10197(*base.Module, int32) int32

//go:linkname Fn10209 github.com/syumai/phpwasm2go/p131.Fn10209
func Fn10209(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10225 github.com/syumai/phpwasm2go/p112.Fn10225
func Fn10225(*base.Module) int32

//go:linkname Fn10266 github.com/syumai/phpwasm2go/p151.Fn10266
func Fn10266(*base.Module, int32)

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p151.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10273 github.com/syumai/phpwasm2go/p147.Fn10273
func Fn10273(*base.Module, int32, int32)

//go:linkname Fn10284 github.com/syumai/phpwasm2go/p126.Fn10284
func Fn10284(*base.Module, int32, int32) int32

//go:linkname Fn10292 github.com/syumai/phpwasm2go/p92.Fn10292
func Fn10292(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10296 github.com/syumai/phpwasm2go/p134.Fn10296
func Fn10296(*base.Module, int32, int32) int32

//go:linkname Fn10300 github.com/syumai/phpwasm2go/p136.Fn10300
func Fn10300(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10306 github.com/syumai/phpwasm2go/p136.Fn10306
func Fn10306(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10311 github.com/syumai/phpwasm2go/p136.Fn10311
func Fn10311(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10555 github.com/syumai/phpwasm2go/p139.Fn10555
func Fn10555(*base.Module, int32, int32, int32)

//go:linkname Fn11192 github.com/syumai/phpwasm2go/p105.Fn11192
func Fn11192(*base.Module, int32, int32, int32) int32

//go:linkname Fn11193 github.com/syumai/phpwasm2go/p146.Fn11193
func Fn11193(*base.Module, int32, int32, int32)

//go:linkname Fn11380 github.com/syumai/phpwasm2go/p99.Fn11380
func Fn11380(*base.Module, int32)

//go:linkname Fn11393 github.com/syumai/phpwasm2go/p147.Fn11393
func Fn11393(*base.Module, int32)

//go:linkname Fn11432 github.com/syumai/phpwasm2go/p144.Fn11432
func Fn11432(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p138.Fn11440
func Fn11440(*base.Module, int32) int32

//go:linkname Fn11446 github.com/syumai/phpwasm2go/p145.Fn11446
func Fn11446(*base.Module, int32)

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11476 github.com/syumai/phpwasm2go/p111.Fn11476
func Fn11476(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p137.Fn11482
func Fn11482(*base.Module, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p97.Fn11485
func Fn11485(*base.Module, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p108.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11493 github.com/syumai/phpwasm2go/p104.Fn11493
func Fn11493(*base.Module, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p98.Fn11494
func Fn11494(*base.Module, int32, int32)

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p97.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11507 github.com/syumai/phpwasm2go/p72.Fn11507
func Fn11507(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11557 github.com/syumai/phpwasm2go/p144.Fn11557
func Fn11557(*base.Module, int32, int32)

//go:linkname Fn11750 github.com/syumai/phpwasm2go/p149.Fn11750
func Fn11750(*base.Module, int32) int32

//go:linkname Fn11808 github.com/syumai/phpwasm2go/p128.Fn11808
func Fn11808(*base.Module, int32)

//go:linkname Fn11814 github.com/syumai/phpwasm2go/p120.Fn11814
func Fn11814(*base.Module, int32)

//go:linkname Fn11818 github.com/syumai/phpwasm2go/p88.Fn11818
func Fn11818(*base.Module, int32, int32)

//go:linkname Fn11835 github.com/syumai/phpwasm2go/p135.Fn11835
func Fn11835(*base.Module, int32, int32)

//go:linkname Fn11849 github.com/syumai/phpwasm2go/p87.Fn11849
func Fn11849(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p102.Fn11856
func Fn11856(*base.Module, int32, int32) int32

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p124.Fn11865
func Fn11865(*base.Module, int32) int32

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p124.Fn11869
func Fn11869(*base.Module, int32) int32

//go:linkname Fn11883 github.com/syumai/phpwasm2go/p134.Fn11883
func Fn11883(*base.Module, int32) int32

//go:linkname Fn11900 github.com/syumai/phpwasm2go/p81.Fn11900
func Fn11900(*base.Module, int32, int32) int32

//go:linkname Fn11906 github.com/syumai/phpwasm2go/p138.Fn11906
func Fn11906(*base.Module, int32, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12045 github.com/syumai/phpwasm2go/p105.Fn12045
func Fn12045(*base.Module, int32, int32, int32) int32

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p124.Fn12087
func Fn12087(*base.Module, int32, int32, int32) int32

//go:linkname Fn12107 github.com/syumai/phpwasm2go/p148.Fn12107
func Fn12107(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn12115 github.com/syumai/phpwasm2go/p151.Fn12115
func Fn12115(*base.Module, int32, int32)

//go:linkname Fn12132 github.com/syumai/phpwasm2go/p143.Fn12132
func Fn12132(*base.Module, int32) int32

//go:linkname Fn12135 github.com/syumai/phpwasm2go/p149.Fn12135
func Fn12135(*base.Module, int32)

//go:linkname Fn12167 github.com/syumai/phpwasm2go/p140.Fn12167
func Fn12167(*base.Module, int32) int32

//go:linkname Fn12181 github.com/syumai/phpwasm2go/p146.Fn12181
func Fn12181(*base.Module, int32)

//go:linkname Fn12199 github.com/syumai/phpwasm2go/p107.Fn12199
func Fn12199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p119.Fn12226
func Fn12226(*base.Module, int32, int32) int32

//go:linkname Fn12252 github.com/syumai/phpwasm2go/p49.Fn12252
func Fn12252(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12320 github.com/syumai/phpwasm2go/p141.Fn12320
func Fn12320(*base.Module, int32)

//go:linkname Fn12321 github.com/syumai/phpwasm2go/p141.Fn12321
func Fn12321(*base.Module, int32, int32)

//go:linkname Fn12322 github.com/syumai/phpwasm2go/p149.Fn12322
func Fn12322(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12325 github.com/syumai/phpwasm2go/p139.Fn12325
func Fn12325(*base.Module, int32, int32, int32)

//go:linkname Fn12408 github.com/syumai/phpwasm2go/p51.Fn12408
func Fn12408(*base.Module, int32)

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p51.Fn12415
func Fn12415(*base.Module, int32)

//go:linkname Fn12436 github.com/syumai/phpwasm2go/p128.Fn12436
func Fn12436(*base.Module, int32, int32) int32

//go:linkname Fn12447 github.com/syumai/phpwasm2go/p132.Fn12447
func Fn12447(*base.Module, int32)

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p136.Fn12454
func Fn12454(*base.Module, int32) int32

//go:linkname Fn12502 github.com/syumai/phpwasm2go/p118.Fn12502
func Fn12502(*base.Module, int32, int32) int32

//go:linkname Fn12583 github.com/syumai/phpwasm2go/p80.Fn12583
func Fn12583(*base.Module, int32, int32) int32

//go:linkname Fn12585 github.com/syumai/phpwasm2go/p119.Fn12585
func Fn12585(*base.Module, int32, int32, int32) int32

//go:linkname Fn12592 github.com/syumai/phpwasm2go/p137.Fn12592
func Fn12592(*base.Module, int32) int32

//go:linkname Fn12599 github.com/syumai/phpwasm2go/p149.Fn12599
func Fn12599(*base.Module, int32, int32, int32) int32

//go:linkname Fn12611 github.com/syumai/phpwasm2go/p125.Fn12611
func Fn12611(*base.Module, int32, int32) int32

//go:linkname Fn12618 github.com/syumai/phpwasm2go/p147.Fn12618
func Fn12618(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12625 github.com/syumai/phpwasm2go/p146.Fn12625
func Fn12625(*base.Module, int32, int32) int32

//go:linkname Fn12681 github.com/syumai/phpwasm2go/p60.Fn12681
func Fn12681(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12705 github.com/syumai/phpwasm2go/p34.Fn12705
func Fn12705(*base.Module, int32, int32, int32) int32

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p50.Fn12782
func Fn12782(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12783 github.com/syumai/phpwasm2go/p107.Fn12783
func Fn12783(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p146.Fn12832
func Fn12832(*base.Module, int32)

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p137.Fn12833
func Fn12833(*base.Module, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p116.Fn12834
func Fn12834(*base.Module, int32)

//go:linkname Fn12928 github.com/syumai/phpwasm2go/p137.Fn12928
func Fn12928(*base.Module, int32)

//go:linkname Fn12973 github.com/syumai/phpwasm2go/p132.Fn12973
func Fn12973(*base.Module, int32, int32, int32) int32

//go:linkname Fn13312 github.com/syumai/phpwasm2go/p142.Fn13312
func Fn13312(*base.Module, int32, int32)

//go:linkname Fn13318 github.com/syumai/phpwasm2go/p149.Fn13318
func Fn13318(*base.Module, int32, int32)

//go:linkname Fn13334 github.com/syumai/phpwasm2go/p150.Fn13334
func Fn13334(*base.Module, int32, int32, int32)

//go:linkname Fn13397 github.com/syumai/phpwasm2go/p150.Fn13397
func Fn13397(*base.Module, int32, int32, int32)

//go:linkname Fn13428 github.com/syumai/phpwasm2go/p138.Fn13428
func Fn13428(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn13446 github.com/syumai/phpwasm2go/p137.Fn13446
func Fn13446(*base.Module, int32) int32

//go:linkname Fn13463 github.com/syumai/phpwasm2go/p151.Fn13463
func Fn13463(*base.Module, int32, int32, int32)

//go:linkname Fn13535 github.com/syumai/phpwasm2go/p150.Fn13535
func Fn13535(*base.Module, int32) int32

//go:linkname Fn13542 github.com/syumai/phpwasm2go/p152.Fn13542
func Fn13542(*base.Module, int32) int32

//go:linkname Fn13571 github.com/syumai/phpwasm2go/p144.Fn13571
func Fn13571(*base.Module, int32, int64, int32) int32

//go:linkname Fn13882 github.com/syumai/phpwasm2go/p151.Fn13882
func Fn13882(*base.Module, int32, int32, int32) int32

//go:linkname Fn13885 github.com/syumai/phpwasm2go/p123.Fn13885
func Fn13885(*base.Module, int32) int32

//go:linkname Fn13896 github.com/syumai/phpwasm2go/p17.Fn13896
func Fn13896(*base.Module, int32, int32) int32

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13938 github.com/syumai/phpwasm2go/p13.Fn13938
func Fn13938(*base.Module, int32, int32) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int32, int64) int32

//go:linkname Fn13973 github.com/syumai/phpwasm2go/p40.Fn13973
func Fn13973(*base.Module, int32) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p138.Fn13978
func Fn13978(*base.Module, int32) int32

//go:linkname Fn13983 github.com/syumai/phpwasm2go/p143.Fn13983
func Fn13983(*base.Module, int32, int32) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32) int32

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p80.Fn13988
func Fn13988(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn13992 github.com/syumai/phpwasm2go/p145.Fn13992
func Fn13992(*base.Module, int32, int32)

//go:linkname Fn14045 github.com/syumai/phpwasm2go/p130.Fn14045
func Fn14045(*base.Module, int32)

//go:linkname Fn14081 github.com/syumai/phpwasm2go/p140.Fn14081
func Fn14081(*base.Module, int32, int32) int32

//go:linkname Fn14103 github.com/syumai/phpwasm2go/p132.Fn14103
func Fn14103(*base.Module, int32, int32) int32

//go:linkname Fn14104 github.com/syumai/phpwasm2go/p99.Fn14104
func Fn14104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14123 github.com/syumai/phpwasm2go/p13.Fn14123
func Fn14123(*base.Module, int32, int64) int32

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p144.Fn14124
func Fn14124(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14133 github.com/syumai/phpwasm2go/p64.Fn14133
func Fn14133(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14308 github.com/syumai/phpwasm2go/p54.Fn14308
func Fn14308(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14322 github.com/syumai/phpwasm2go/p120.Fn14322
func Fn14322(*base.Module, int32, int32, int32)

//go:linkname Fn14339 github.com/syumai/phpwasm2go/p52.Fn14339
func Fn14339(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14455 github.com/syumai/phpwasm2go/p99.Fn14455
func Fn14455(*base.Module, int32, int32, int32)

//go:linkname Fn14461 github.com/syumai/phpwasm2go/p133.Fn14461
func Fn14461(*base.Module, int32)

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p130.Fn14530
func Fn14530(*base.Module, int32, int32, int32)

//go:linkname Fn14702 github.com/syumai/phpwasm2go/p61.Fn14702
func Fn14702(*base.Module, int32, int32) int32

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p65.Fn14711
func Fn14711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14718 github.com/syumai/phpwasm2go/p65.Fn14718
func Fn14718(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p62.Fn14966
func Fn14966(*base.Module, int32, int32, int32) int32

//go:linkname Fn14979 github.com/syumai/phpwasm2go/p58.Fn14979
func Fn14979(*base.Module, int32, int32) int32

//go:linkname Fn15056 github.com/syumai/phpwasm2go/p140.Fn15056
func Fn15056(*base.Module, int32, int32) int32

//go:linkname Fn15082 github.com/syumai/phpwasm2go/p150.Fn15082
func Fn15082(*base.Module, int32) int32

//go:linkname Fn15084 github.com/syumai/phpwasm2go/p148.Fn15084
func Fn15084(*base.Module, int32, int32) int32

//go:linkname Fn15102 github.com/syumai/phpwasm2go/p151.Fn15102
func Fn15102(*base.Module, int32, int32, int32) int32

//go:linkname Fn15122 github.com/syumai/phpwasm2go/p150.Fn15122
func Fn15122(*base.Module, int32, int32)

//go:linkname Fn15127 github.com/syumai/phpwasm2go/p148.Fn15127
func Fn15127(*base.Module, int32) int32

//go:linkname Fn15216 github.com/syumai/phpwasm2go/p103.Fn15216
func Fn15216(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15221 github.com/syumai/phpwasm2go/p136.Fn15221
func Fn15221(*base.Module, int32) int32

//go:linkname Fn15231 github.com/syumai/phpwasm2go/p148.Fn15231
func Fn15231(*base.Module, int32, int32, int32) int32

//go:linkname Fn15235 github.com/syumai/phpwasm2go/p110.Fn15235
func Fn15235(*base.Module, int32, int32) int32

//go:linkname Fn15238 github.com/syumai/phpwasm2go/p147.Fn15238
func Fn15238(*base.Module, int32, int32, int32) int32

//go:linkname Fn15250 github.com/syumai/phpwasm2go/p150.Fn15250
func Fn15250(*base.Module, int32, int32, int32) int32

//go:linkname Fn15284 github.com/syumai/phpwasm2go/p148.Fn15284
func Fn15284(*base.Module, int32) int32

//go:linkname Fn15288 github.com/syumai/phpwasm2go/p118.Fn15288
func Fn15288(*base.Module, int32)

//go:linkname Fn15311 github.com/syumai/phpwasm2go/p144.Fn15311
func Fn15311(*base.Module, int32)

//go:linkname Fn15344 github.com/syumai/phpwasm2go/p151.Fn15344
func Fn15344(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15373 github.com/syumai/phpwasm2go/p147.Fn15373
func Fn15373(*base.Module) int32

//go:linkname Fn15374 github.com/syumai/phpwasm2go/p148.Fn15374
func Fn15374(*base.Module, int32)

//go:linkname Fn15375 github.com/syumai/phpwasm2go/p111.Fn15375
func Fn15375(*base.Module, int32, int32, int32) int32

//go:linkname Fn15977 github.com/syumai/phpwasm2go/p127.Fn15977
func Fn15977(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16182 github.com/syumai/phpwasm2go/p27.Fn16182
func Fn16182(*base.Module)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module, int32, int32, int32)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16206 github.com/syumai/phpwasm2go/p147.Fn16206
func Fn16206(*base.Module, int32)

//go:linkname Fn16239 github.com/syumai/phpwasm2go/p151.Fn16239
func Fn16239(*base.Module) int32

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p150.Fn16240
func Fn16240(*base.Module, int32)

//go:linkname Fn16295 github.com/syumai/phpwasm2go/p34.Fn16295
func Fn16295(*base.Module, int32, int32, int32)

//go:linkname Fn16455 github.com/syumai/phpwasm2go/p149.Fn16455
func Fn16455(*base.Module, int32)

//go:linkname Fn16485 github.com/syumai/phpwasm2go/p150.Fn16485
func Fn16485(*base.Module, int32, int32, int32) int32

//go:linkname Fn16525 github.com/syumai/phpwasm2go/p138.Fn16525
func Fn16525(*base.Module, int32) int32

//go:linkname Fn16558 github.com/syumai/phpwasm2go/p48.Fn16558
func Fn16558(*base.Module, int32, int32, int32) int32

//go:linkname Fn16559 github.com/syumai/phpwasm2go/p135.Fn16559
func Fn16559(*base.Module, int32, int32) int32

//go:linkname Fn16621 github.com/syumai/phpwasm2go/p92.Fn16621
func Fn16621(*base.Module, int32, int32) int32

//go:linkname Fn16628 github.com/syumai/phpwasm2go/p141.Fn16628
func Fn16628(*base.Module) int32

//go:linkname Fn16632 github.com/syumai/phpwasm2go/p146.Fn16632
func Fn16632(*base.Module, int32)

//go:linkname Fn16641 github.com/syumai/phpwasm2go/p149.Fn16641
func Fn16641(*base.Module, int32) int32

//go:linkname Fn16724 github.com/syumai/phpwasm2go/p52.Fn16724
func Fn16724(*base.Module, int32, int32) int32

//go:linkname Fn16783 github.com/syumai/phpwasm2go/p133.Fn16783
func Fn16783(*base.Module, int32, int32) int32

//go:linkname Fn16796 github.com/syumai/phpwasm2go/p146.Fn16796
func Fn16796(*base.Module, int32) int32

//go:linkname Fn16798 github.com/syumai/phpwasm2go/p126.Fn16798
func Fn16798(*base.Module, int32, int32) int32

//go:linkname Fn16980 github.com/syumai/phpwasm2go/p27.Fn16980
func Fn16980(*base.Module, int64) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p149.Fn17010
func Fn17010(*base.Module, int32, int32, int32)

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p119.Fn17011
func Fn17011(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17012 github.com/syumai/phpwasm2go/p148.Fn17012
func Fn17012(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p150.Fn17013
func Fn17013(*base.Module, int32, int32)

//go:linkname Fn17015 github.com/syumai/phpwasm2go/p151.Fn17015
func Fn17015(*base.Module, int32, int32, int32) int32

//go:linkname Fn17017 github.com/syumai/phpwasm2go/p150.Fn17017
func Fn17017(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17021 github.com/syumai/phpwasm2go/p143.Fn17021
func Fn17021(*base.Module, int32, int32) int32

//go:linkname Fn17069 github.com/syumai/phpwasm2go/p112.Fn17069
func Fn17069(*base.Module, int32, int32) int32

//go:linkname Fn17071 github.com/syumai/phpwasm2go/p117.Fn17071
func Fn17071(*base.Module, int32, int32) int32

//go:linkname Fn17074 github.com/syumai/phpwasm2go/p152.Fn17074
func Fn17074(*base.Module, int32, int32) int32

//go:linkname Fn17087 github.com/syumai/phpwasm2go/p140.Fn17087
func Fn17087(*base.Module, int32, int32, int32) int32

//go:linkname Fn17089 github.com/syumai/phpwasm2go/p149.Fn17089
func Fn17089(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17090 github.com/syumai/phpwasm2go/p147.Fn17090
func Fn17090(*base.Module, int32, int32) int32

//go:linkname Fn17092 github.com/syumai/phpwasm2go/p148.Fn17092
func Fn17092(*base.Module, int32, int32, int32) int32

//go:linkname Fn17122 github.com/syumai/phpwasm2go/p148.Fn17122
func Fn17122(*base.Module, int32, int32) int32

//go:linkname Fn17132 github.com/syumai/phpwasm2go/p118.Fn17132
func Fn17132(*base.Module, int32)

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p150.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17242 github.com/syumai/phpwasm2go/p117.Fn17242
func Fn17242(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17244 github.com/syumai/phpwasm2go/p79.Fn17244
func Fn17244(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17245 github.com/syumai/phpwasm2go/p79.Fn17245
func Fn17245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17266 github.com/syumai/phpwasm2go/p130.Fn17266
func Fn17266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p90.Fn17279
func Fn17279(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17282 github.com/syumai/phpwasm2go/p151.Fn17282
func Fn17282(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17465 github.com/syumai/phpwasm2go/p139.Fn17465
func Fn17465(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17493 github.com/syumai/phpwasm2go/p34.Fn17493
func Fn17493(*base.Module, int32, int32, int32)

//go:linkname Fn17660 github.com/syumai/phpwasm2go/p40.Fn17660
func Fn17660(*base.Module, int32, int32, int32)

//go:linkname Fn17694 github.com/syumai/phpwasm2go/p29.Fn17694
func Fn17694(*base.Module, int32, int32, int32)

//go:linkname Fn17705 github.com/syumai/phpwasm2go/p150.Fn17705
func Fn17705(*base.Module, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p151.Fn17710
func Fn17710(*base.Module, int32, int32) int32

//go:linkname Fn17713 github.com/syumai/phpwasm2go/p27.Fn17713
func Fn17713(*base.Module, int32, int32) int32

//go:linkname Fn17720 github.com/syumai/phpwasm2go/p148.Fn17720
func Fn17720(*base.Module, int32)

//go:linkname Fn17772 github.com/syumai/phpwasm2go/p96.Fn17772
func Fn17772(*base.Module, int32, int32, int32)

//go:linkname Fn18252 github.com/syumai/phpwasm2go/p147.Fn18252
func Fn18252(*base.Module, int32, int32) int32

//go:linkname Fn18264 github.com/syumai/phpwasm2go/p148.Fn18264
func Fn18264(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18385 github.com/syumai/phpwasm2go/p105.Fn18385
func Fn18385(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18388 github.com/syumai/phpwasm2go/p123.Fn18388
func Fn18388(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18892 github.com/syumai/phpwasm2go/p58.Fn18892
func Fn18892(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19078 github.com/syumai/phpwasm2go/p143.Fn19078
func Fn19078(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19081 github.com/syumai/phpwasm2go/p138.Fn19081
func Fn19081(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20176 github.com/syumai/phpwasm2go/p92.Fn20176
func Fn20176(*base.Module, int32, int32, int32) int32

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p151.Fn20723
func Fn20723(*base.Module, int32, int32)

//go:linkname Fn20727 github.com/syumai/phpwasm2go/p77.Fn20727
func Fn20727(*base.Module, int32, int32, int32) int32

//go:linkname Fn20768 github.com/syumai/phpwasm2go/p149.Fn20768
func Fn20768(*base.Module, int32, int32, int32) int32

//go:linkname Fn20825 github.com/syumai/phpwasm2go/p143.Fn20825
func Fn20825(*base.Module, int32, int32, int32) int32

//go:linkname Fn21086 github.com/syumai/phpwasm2go/p87.Fn21086
func Fn21086(*base.Module, int32, int32, int32) int32

//go:linkname Fn21443 github.com/syumai/phpwasm2go/p46.Fn21443
func Fn21443(*base.Module, int32, int32) int32

//go:linkname Fn21446 github.com/syumai/phpwasm2go/p76.Fn21446
func Fn21446(*base.Module, int32, int32, int32) int32

//go:linkname Fn21630 github.com/syumai/phpwasm2go/p123.Fn21630
func Fn21630(*base.Module, int32, int32, int32) int32

//go:linkname Fn21647 github.com/syumai/phpwasm2go/p141.Fn21647
func Fn21647(*base.Module, int32, int32) int32

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p151.Fn21969
func Fn21969(*base.Module, int32) int32

//go:linkname Fn21971 github.com/syumai/phpwasm2go/p94.Fn21971
func Fn21971(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22071 github.com/syumai/phpwasm2go/p141.Fn22071
func Fn22071(*base.Module, int32) int32

//go:linkname Fn22114 github.com/syumai/phpwasm2go/p135.Fn22114
func Fn22114(*base.Module, int32, int32, int32) int32

//go:linkname Fn22139 github.com/syumai/phpwasm2go/p51.Fn22139
func Fn22139(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22323 github.com/syumai/phpwasm2go/p145.Fn22323
func Fn22323(*base.Module, int32)

//go:linkname Fn22443 github.com/syumai/phpwasm2go/p107.Fn22443
func Fn22443(*base.Module, int32, int32) int32

//go:linkname Fn22752 github.com/syumai/phpwasm2go/p125.Fn22752
func Fn22752(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22753 github.com/syumai/phpwasm2go/p104.Fn22753
func Fn22753(*base.Module, int32, int32) int32

//go:linkname Fn22764 github.com/syumai/phpwasm2go/p150.Fn22764
func Fn22764(*base.Module, int32)

//go:linkname Fn22786 github.com/syumai/phpwasm2go/p126.Fn22786
func Fn22786(*base.Module, int32, int32) int32

//go:linkname Fn22920 github.com/syumai/phpwasm2go/p135.Fn22920
func Fn22920(*base.Module, int32, int32) int32

//go:linkname Fn22935 github.com/syumai/phpwasm2go/p124.Fn22935
func Fn22935(*base.Module, int32, int32, int32)

//go:linkname Fn22939 github.com/syumai/phpwasm2go/p138.Fn22939
func Fn22939(*base.Module, int32, int32)

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p147.Fn23004
func Fn23004(*base.Module, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p76.Fn23018
func Fn23018(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p137.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23032 github.com/syumai/phpwasm2go/p144.Fn23032
func Fn23032(*base.Module, int32, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p150.Fn23033
func Fn23033(*base.Module, int32, int32, int32) int32

//go:linkname Fn23038 github.com/syumai/phpwasm2go/p135.Fn23038
func Fn23038(*base.Module, int32, int32) int32

//go:linkname Fn23055 github.com/syumai/phpwasm2go/p144.Fn23055
func Fn23055(*base.Module, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p145.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23059 github.com/syumai/phpwasm2go/p145.Fn23059
func Fn23059(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23138 github.com/syumai/phpwasm2go/p140.Fn23138
func Fn23138(*base.Module, int32)

//go:linkname Fn23149 github.com/syumai/phpwasm2go/p143.Fn23149
func Fn23149(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23155 github.com/syumai/phpwasm2go/p151.Fn23155
func Fn23155(*base.Module, int32, int32, int32) int32

//go:linkname Fn23157 github.com/syumai/phpwasm2go/p5.Fn23157
func Fn23157(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23163 github.com/syumai/phpwasm2go/p5.Fn23163
func Fn23163(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23165 github.com/syumai/phpwasm2go/p5.Fn23165
func Fn23165(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23268 github.com/syumai/phpwasm2go/p83.Fn23268
func Fn23268(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23297 github.com/syumai/phpwasm2go/p133.Fn23297
func Fn23297(*base.Module, int32, int64)

//go:linkname Fn23304 github.com/syumai/phpwasm2go/p115.Fn23304
func Fn23304(*base.Module, int32, int32, int32) int32

//go:linkname Fn23368 github.com/syumai/phpwasm2go/p146.Fn23368
func Fn23368(*base.Module, int32, int32) int32

//go:linkname Fn23371 github.com/syumai/phpwasm2go/p146.Fn23371
func Fn23371(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23373 github.com/syumai/phpwasm2go/p146.Fn23373
func Fn23373(*base.Module, int32)

//go:linkname Fn23377 github.com/syumai/phpwasm2go/p137.Fn23377
func Fn23377(*base.Module, int32, int32, int32)

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p136.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23393 github.com/syumai/phpwasm2go/p147.Fn23393
func Fn23393(*base.Module, int32, int32) int32

//go:linkname Fn23401 github.com/syumai/phpwasm2go/p151.Fn23401
func Fn23401(*base.Module, int32, int32, int32) int32

//go:linkname Fn23696 github.com/syumai/phpwasm2go/p35.Fn23696
func Fn23696(*base.Module, int32, int32)

//go:linkname Fn23836 github.com/syumai/phpwasm2go/p148.Fn23836
func Fn23836(*base.Module, int32) int32

//go:linkname Fn23843 github.com/syumai/phpwasm2go/p150.Fn23843
func Fn23843(*base.Module, int32) int32

//go:linkname Fn23847 github.com/syumai/phpwasm2go/p141.Fn23847
func Fn23847(*base.Module, int32, int32) float64

//go:linkname Fn23849 github.com/syumai/phpwasm2go/p151.Fn23849
func Fn23849(*base.Module, int32, float64)

//go:linkname Fn23850 github.com/syumai/phpwasm2go/p150.Fn23850
func Fn23850(*base.Module, int32, int32)

//go:linkname Fn23857 github.com/syumai/phpwasm2go/p142.Fn23857
func Fn23857(*base.Module, int32, int32)

//go:linkname Fn23865 github.com/syumai/phpwasm2go/p151.Fn23865
func Fn23865(*base.Module, int32) int32

//go:linkname Fn23874 github.com/syumai/phpwasm2go/p145.Fn23874
func Fn23874(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23876 github.com/syumai/phpwasm2go/p108.Fn23876
func Fn23876(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23877 github.com/syumai/phpwasm2go/p121.Fn23877
func Fn23877(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23888 github.com/syumai/phpwasm2go/p148.Fn23888
func Fn23888(*base.Module, int32, int32, int32) int32

//go:linkname Fn23891 github.com/syumai/phpwasm2go/p123.Fn23891
func Fn23891(*base.Module, int32, int32, int32) int32

//go:linkname Fn23892 github.com/syumai/phpwasm2go/p146.Fn23892
func Fn23892(*base.Module, int32, int32)

//go:linkname Fn23901 github.com/syumai/phpwasm2go/p145.Fn23901
func Fn23901(*base.Module, int32, int32, int32) int32

//go:linkname Fn23902 github.com/syumai/phpwasm2go/p149.Fn23902
func Fn23902(*base.Module, int32) int32

//go:linkname Fn24085 github.com/syumai/phpwasm2go/p121.Fn24085
func Fn24085(*base.Module, int32, int32) int32

//go:linkname Fn24195 github.com/syumai/phpwasm2go/p142.Fn24195
func Fn24195(*base.Module, int32, int64)

//go:linkname Fn24238 github.com/syumai/phpwasm2go/p67.Fn24238
func Fn24238(*base.Module, int32, int32, int32)

//go:linkname Fn24418 github.com/syumai/phpwasm2go/p150.Fn24418
func Fn24418(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p147.Fn24569
func Fn24569(*base.Module, int32) int32

//go:linkname Fn24571 github.com/syumai/phpwasm2go/p145.Fn24571
func Fn24571(*base.Module, int32, int32, int32) int32

//go:linkname Fn24753 github.com/syumai/phpwasm2go/p149.Fn24753
func Fn24753(*base.Module, int32, int64, int32, int32, int32, int32)

//go:linkname Fn24759 github.com/syumai/phpwasm2go/p100.Fn24759
func Fn24759(*base.Module, int32, int32, int32, float64, int32, int32, int32)

//go:linkname Fn24868 github.com/syumai/phpwasm2go/p102.Fn24868
func Fn24868(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24913 github.com/syumai/phpwasm2go/p137.Fn24913
func Fn24913(*base.Module, int32, int32) int32

//go:linkname Fn24980 github.com/syumai/phpwasm2go/p148.Fn24980
func Fn24980(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25004 github.com/syumai/phpwasm2go/p148.Fn25004
func Fn25004(*base.Module, int32, int32)

//go:linkname Fn25107 github.com/syumai/phpwasm2go/p139.Fn25107
func Fn25107(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25217 github.com/syumai/phpwasm2go/p106.Fn25217
func Fn25217(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25356 github.com/syumai/phpwasm2go/p140.Fn25356
func Fn25356(*base.Module, int32, int32) int32

//go:linkname Fn25623 github.com/syumai/phpwasm2go/p150.Fn25623
func Fn25623(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26042 github.com/syumai/phpwasm2go/p148.Fn26042
func Fn26042(*base.Module, int32, int32)

//go:linkname Fn26044 github.com/syumai/phpwasm2go/p104.Fn26044
func Fn26044(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26089 github.com/syumai/phpwasm2go/p150.Fn26089
func Fn26089(*base.Module, int32) int32

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int32) int32

//go:linkname Fn26095 github.com/syumai/phpwasm2go/p150.Fn26095
func Fn26095(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26102 github.com/syumai/phpwasm2go/p115.Fn26102
func Fn26102(*base.Module, int32, int32, int32) int32

//go:linkname Fn26103 github.com/syumai/phpwasm2go/p149.Fn26103
func Fn26103(*base.Module, int32, int32) int32

//go:linkname Fn26106 github.com/syumai/phpwasm2go/p93.Fn26106
func Fn26106(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26168 github.com/syumai/phpwasm2go/p151.Fn26168
func Fn26168(*base.Module, int32) int32

//go:linkname Fn26181 github.com/syumai/phpwasm2go/p140.Fn26181
func Fn26181(*base.Module, float64, float64) float64

//go:linkname Fn26182 github.com/syumai/phpwasm2go/p40.Fn26182
func Fn26182(*base.Module, float64, int32) int32

//go:linkname Fn26183 github.com/syumai/phpwasm2go/p140.Fn26183
func Fn26183(*base.Module, float64, float64, int32) float64

//go:linkname Fn26200 github.com/syumai/phpwasm2go/p102.Fn26200
func Fn26200(*base.Module, float64) float64

//go:linkname Fn26208 github.com/syumai/phpwasm2go/p115.Fn26208
func Fn26208(*base.Module, float64, float64, int32) float64

//go:linkname Fn26225 github.com/syumai/phpwasm2go/p142.Fn26225
func Fn26225(*base.Module, int32) int32

//go:linkname Fn26228 github.com/syumai/phpwasm2go/p144.Fn26228
func Fn26228(*base.Module, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p146.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p120.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p135.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26282 github.com/syumai/phpwasm2go/p149.Fn26282
func Fn26282(*base.Module, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26294 github.com/syumai/phpwasm2go/p134.Fn26294
func Fn26294(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26473 github.com/syumai/phpwasm2go/p138.Fn26473
func Fn26473(*base.Module, int32, int32) int32
