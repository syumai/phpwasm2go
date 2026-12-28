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

//go:linkname Fn595 github.com/syumai/phpwasm2go/p152.Fn595
func Fn595(*base.Module, int32)

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p142.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1407 github.com/syumai/phpwasm2go/p147.Fn1407
func Fn1407(*base.Module, int32, int32)

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p151.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p138.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1412 github.com/syumai/phpwasm2go/p146.Fn1412
func Fn1412(*base.Module, int32, int32) int32

//go:linkname Fn1453 github.com/syumai/phpwasm2go/p88.Fn1453
func Fn1453(*base.Module, int32, int32, int32)

//go:linkname Fn1464 github.com/syumai/phpwasm2go/p123.Fn1464
func Fn1464(*base.Module, int32, int32) int32

//go:linkname Fn1559 github.com/syumai/phpwasm2go/p140.Fn1559
func Fn1559(*base.Module, int32, int32) int32

//go:linkname Fn1669 github.com/syumai/phpwasm2go/p84.Fn1669
func Fn1669(*base.Module, int32) float64

//go:linkname Fn1834 github.com/syumai/phpwasm2go/p146.Fn1834
func Fn1834(*base.Module) int32

//go:linkname Fn1845 github.com/syumai/phpwasm2go/p152.Fn1845
func Fn1845(*base.Module, int32, int32, int32) int32

//go:linkname Fn2014 github.com/syumai/phpwasm2go/p140.Fn2014
func Fn2014(*base.Module, int64, int64, int64, int32) int64

//go:linkname Fn2029 github.com/syumai/phpwasm2go/p113.Fn2029
func Fn2029(*base.Module, int32, int32) int32

//go:linkname Fn2073 github.com/syumai/phpwasm2go/p152.Fn2073
func Fn2073(*base.Module) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p150.Fn2074
func Fn2074(*base.Module, int32)

//go:linkname Fn2079 github.com/syumai/phpwasm2go/p145.Fn2079
func Fn2079(*base.Module, int32, int32)

//go:linkname Fn2086 github.com/syumai/phpwasm2go/p143.Fn2086
func Fn2086(*base.Module, int32, int32) int32

//go:linkname Fn2097 github.com/syumai/phpwasm2go/p137.Fn2097
func Fn2097(*base.Module, int32, int64)

//go:linkname Fn2199 github.com/syumai/phpwasm2go/p144.Fn2199
func Fn2199(*base.Module)

//go:linkname Fn2204 github.com/syumai/phpwasm2go/p151.Fn2204
func Fn2204(*base.Module, int32, int32, int32) int32

//go:linkname Fn2289 github.com/syumai/phpwasm2go/p123.Fn2289
func Fn2289(*base.Module, int32, int32) int32

//go:linkname Fn2402 github.com/syumai/phpwasm2go/p147.Fn2402
func Fn2402(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3057 github.com/syumai/phpwasm2go/p149.Fn3057
func Fn3057(*base.Module, int32, int32) int32

//go:linkname Fn3066 github.com/syumai/phpwasm2go/p149.Fn3066
func Fn3066(*base.Module, int32, int32) int32

//go:linkname Fn3330 github.com/syumai/phpwasm2go/p141.Fn3330
func Fn3330(*base.Module, int32, int32) int32

//go:linkname Fn3331 github.com/syumai/phpwasm2go/p149.Fn3331
func Fn3331(*base.Module, int32, int32, int32) int32

//go:linkname Fn3355 github.com/syumai/phpwasm2go/p151.Fn3355
func Fn3355(*base.Module, int32, int32, int32)

//go:linkname Fn3528 github.com/syumai/phpwasm2go/p101.Fn3528
func Fn3528(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3569 github.com/syumai/phpwasm2go/p150.Fn3569
func Fn3569(*base.Module, int32, int32)

//go:linkname Fn3699 github.com/syumai/phpwasm2go/p143.Fn3699
func Fn3699(*base.Module, int32, int32, int32) int32

//go:linkname Fn3724 github.com/syumai/phpwasm2go/p144.Fn3724
func Fn3724(*base.Module, int32, int32) int32

//go:linkname Fn5565 github.com/syumai/phpwasm2go/p121.Fn5565
func Fn5565(*base.Module, int32, int32) int32

//go:linkname Fn5568 github.com/syumai/phpwasm2go/p137.Fn5568
func Fn5568(*base.Module, int32, int32) int32

//go:linkname Fn5581 github.com/syumai/phpwasm2go/p132.Fn5581
func Fn5581(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5593 github.com/syumai/phpwasm2go/p141.Fn5593
func Fn5593(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5628 github.com/syumai/phpwasm2go/p53.Fn5628
func Fn5628(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5880 github.com/syumai/phpwasm2go/p116.Fn5880
func Fn5880(*base.Module, int32, int32, int32)

//go:linkname Fn6295 github.com/syumai/phpwasm2go/p148.Fn6295
func Fn6295(*base.Module, int32, int32, int32) int32

//go:linkname Fn6580 github.com/syumai/phpwasm2go/p149.Fn6580
func Fn6580(*base.Module, int32)

//go:linkname Fn8211 github.com/syumai/phpwasm2go/p127.Fn8211
func Fn8211(*base.Module, int32, int32, int32)

//go:linkname Fn8422 github.com/syumai/phpwasm2go/p149.Fn8422
func Fn8422(*base.Module, int32, int32, int32)

//go:linkname Fn8430 github.com/syumai/phpwasm2go/p143.Fn8430
func Fn8430(*base.Module) int32

//go:linkname Fn8431 github.com/syumai/phpwasm2go/p148.Fn8431
func Fn8431(*base.Module, int32)

//go:linkname Fn8908 github.com/syumai/phpwasm2go/p150.Fn8908
func Fn8908(*base.Module, int32) int32

//go:linkname Fn9099 github.com/syumai/phpwasm2go/p152.Fn9099
func Fn9099(*base.Module, int32) int32

//go:linkname Fn9104 github.com/syumai/phpwasm2go/p117.Fn9104
func Fn9104(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9119 github.com/syumai/phpwasm2go/p52.Fn9119
func Fn9119(*base.Module) int32

//go:linkname Fn9131 github.com/syumai/phpwasm2go/p80.Fn9131
func Fn9131(*base.Module)

//go:linkname Fn9160 github.com/syumai/phpwasm2go/p145.Fn9160
func Fn9160(*base.Module, int32, int32, int32) int32

//go:linkname Fn9237 github.com/syumai/phpwasm2go/p138.Fn9237
func Fn9237(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9291 github.com/syumai/phpwasm2go/p126.Fn9291
func Fn9291(*base.Module, int32)

//go:linkname Fn9318 github.com/syumai/phpwasm2go/p148.Fn9318
func Fn9318(*base.Module, int32)

//go:linkname Fn9412 github.com/syumai/phpwasm2go/p146.Fn9412
func Fn9412(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9414 github.com/syumai/phpwasm2go/p120.Fn9414
func Fn9414(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9426 github.com/syumai/phpwasm2go/p131.Fn9426
func Fn9426(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9428 github.com/syumai/phpwasm2go/p85.Fn9428
func Fn9428(*base.Module, int32, int32) int32

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p144.Fn9438
func Fn9438(*base.Module, int32, int32, int32) int32

//go:linkname Fn9446 github.com/syumai/phpwasm2go/p147.Fn9446
func Fn9446(*base.Module, int32, int32, int32)

//go:linkname Fn9468 github.com/syumai/phpwasm2go/p77.Fn9468
func Fn9468(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9500 github.com/syumai/phpwasm2go/p136.Fn9500
func Fn9500(*base.Module, int32, int32, int32)

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9559 github.com/syumai/phpwasm2go/p138.Fn9559
func Fn9559(*base.Module) int32

//go:linkname Fn9570 github.com/syumai/phpwasm2go/p140.Fn9570
func Fn9570(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32, int32, int32) int32

//go:linkname Fn9590 github.com/syumai/phpwasm2go/p148.Fn9590
func Fn9590(*base.Module, int32, int32, int32, int32) int32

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

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn9644 github.com/syumai/phpwasm2go/p148.Fn9644
func Fn9644(*base.Module, int32, int32) int32

//go:linkname Fn9645 github.com/syumai/phpwasm2go/p145.Fn9645
func Fn9645(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9649 github.com/syumai/phpwasm2go/p145.Fn9649
func Fn9649(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p145.Fn9650
func Fn9650(*base.Module, int32)

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p151.Fn9651
func Fn9651(*base.Module, int32, int32, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p93.Fn9661
func Fn9661(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p141.Fn9663
func Fn9663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p142.Fn9664
func Fn9664(*base.Module, int32, int32, int32)

//go:linkname Fn9668 github.com/syumai/phpwasm2go/p133.Fn9668
func Fn9668(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9671 github.com/syumai/phpwasm2go/p149.Fn9671
func Fn9671(*base.Module, int32, int32, int32)

//go:linkname Fn9676 github.com/syumai/phpwasm2go/p149.Fn9676
func Fn9676(*base.Module, int32, int32)

//go:linkname Fn9692 github.com/syumai/phpwasm2go/p56.Fn9692
func Fn9692(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9957 github.com/syumai/phpwasm2go/p149.Fn9957
func Fn9957(*base.Module, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10158 github.com/syumai/phpwasm2go/p130.Fn10158
func Fn10158(*base.Module, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10203 github.com/syumai/phpwasm2go/p147.Fn10203
func Fn10203(*base.Module) int32

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p136.Fn10211
func Fn10211(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn10225 github.com/syumai/phpwasm2go/p112.Fn10225
func Fn10225(*base.Module) int32

//go:linkname Fn10237 github.com/syumai/phpwasm2go/p151.Fn10237
func Fn10237(*base.Module, int32)

//go:linkname Fn10239 github.com/syumai/phpwasm2go/p136.Fn10239
func Fn10239(*base.Module, int32, int32)

//go:linkname Fn10272 github.com/syumai/phpwasm2go/p112.Fn10272
func Fn10272(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10273 github.com/syumai/phpwasm2go/p147.Fn10273
func Fn10273(*base.Module, int32, int32)

//go:linkname Fn10275 github.com/syumai/phpwasm2go/p80.Fn10275
func Fn10275(*base.Module, int32, int32, int32) int32

//go:linkname Fn10292 github.com/syumai/phpwasm2go/p92.Fn10292
func Fn10292(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10296 github.com/syumai/phpwasm2go/p134.Fn10296
func Fn10296(*base.Module, int32, int32) int32

//go:linkname Fn10523 github.com/syumai/phpwasm2go/p140.Fn10523
func Fn10523(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10542 github.com/syumai/phpwasm2go/p141.Fn10542
func Fn10542(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10543 github.com/syumai/phpwasm2go/p122.Fn10543
func Fn10543(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10554 github.com/syumai/phpwasm2go/p138.Fn10554
func Fn10554(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10555 github.com/syumai/phpwasm2go/p139.Fn10555
func Fn10555(*base.Module, int32, int32, int32)

//go:linkname Fn10587 github.com/syumai/phpwasm2go/p147.Fn10587
func Fn10587(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10749 github.com/syumai/phpwasm2go/p114.Fn10749
func Fn10749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11358 github.com/syumai/phpwasm2go/p138.Fn11358
func Fn11358(*base.Module, int32, int32, int32)

//go:linkname Fn11381 github.com/syumai/phpwasm2go/p140.Fn11381
func Fn11381(*base.Module)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p138.Fn11440
func Fn11440(*base.Module, int32) int32

//go:linkname Fn11446 github.com/syumai/phpwasm2go/p145.Fn11446
func Fn11446(*base.Module, int32)

//go:linkname Fn11461 github.com/syumai/phpwasm2go/p119.Fn11461
func Fn11461(*base.Module, int32, int32) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p114.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11476 github.com/syumai/phpwasm2go/p111.Fn11476
func Fn11476(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11484 github.com/syumai/phpwasm2go/p104.Fn11484
func Fn11484(*base.Module, int32, int32, int32) int32

//go:linkname Fn11706 github.com/syumai/phpwasm2go/p55.Fn11706
func Fn11706(*base.Module, int32) int32

//go:linkname Fn11711 github.com/syumai/phpwasm2go/p149.Fn11711
func Fn11711(*base.Module, int32)

//go:linkname Fn11716 github.com/syumai/phpwasm2go/p142.Fn11716
func Fn11716(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p146.Fn11757
func Fn11757(*base.Module, int32, int32) int32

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

//go:linkname Fn11917 github.com/syumai/phpwasm2go/p71.Fn11917
func Fn11917(*base.Module, int32)

//go:linkname Fn11919 github.com/syumai/phpwasm2go/p90.Fn11919
func Fn11919(*base.Module, int32)

//go:linkname Fn11931 github.com/syumai/phpwasm2go/p114.Fn11931
func Fn11931(*base.Module, int32, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11969 github.com/syumai/phpwasm2go/p138.Fn11969
func Fn11969(*base.Module, int32, int32)

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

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

//go:linkname Fn12199 github.com/syumai/phpwasm2go/p107.Fn12199
func Fn12199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12220 github.com/syumai/phpwasm2go/p118.Fn12220
func Fn12220(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12221 github.com/syumai/phpwasm2go/p127.Fn12221
func Fn12221(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12320 github.com/syumai/phpwasm2go/p141.Fn12320
func Fn12320(*base.Module, int32)

//go:linkname Fn12395 github.com/syumai/phpwasm2go/p140.Fn12395
func Fn12395(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12398 github.com/syumai/phpwasm2go/p143.Fn12398
func Fn12398(*base.Module, int32, int32) int32

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p136.Fn12454
func Fn12454(*base.Module, int32) int32

//go:linkname Fn12532 github.com/syumai/phpwasm2go/p133.Fn12532
func Fn12532(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p147.Fn12622
func Fn12622(*base.Module, int32, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p134.Fn12633
func Fn12633(*base.Module, int32, int32) int32

//go:linkname Fn12639 github.com/syumai/phpwasm2go/p128.Fn12639
func Fn12639(*base.Module, int32) int32

//go:linkname Fn12752 github.com/syumai/phpwasm2go/p84.Fn12752
func Fn12752(*base.Module, int32)

//go:linkname Fn12778 github.com/syumai/phpwasm2go/p144.Fn12778
func Fn12778(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p144.Fn12932
func Fn12932(*base.Module, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p100.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p86.Fn12944
func Fn12944(*base.Module, int32, int32, int32)

//go:linkname Fn13169 github.com/syumai/phpwasm2go/p75.Fn13169
func Fn13169(*base.Module, int32, int32) int32

//go:linkname Fn13171 github.com/syumai/phpwasm2go/p95.Fn13171
func Fn13171(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13172 github.com/syumai/phpwasm2go/p103.Fn13172
func Fn13172(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13175 github.com/syumai/phpwasm2go/p120.Fn13175
func Fn13175(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13179 github.com/syumai/phpwasm2go/p128.Fn13179
func Fn13179(*base.Module, int32, int32)

//go:linkname Fn13180 github.com/syumai/phpwasm2go/p89.Fn13180
func Fn13180(*base.Module, int32, int32)

//go:linkname Fn13182 github.com/syumai/phpwasm2go/p93.Fn13182
func Fn13182(*base.Module, int32) float64

//go:linkname Fn13323 github.com/syumai/phpwasm2go/p142.Fn13323
func Fn13323(*base.Module, int32, int32)

//go:linkname Fn13334 github.com/syumai/phpwasm2go/p150.Fn13334
func Fn13334(*base.Module, int32, int32, int32)

//go:linkname Fn13341 github.com/syumai/phpwasm2go/p123.Fn13341
func Fn13341(*base.Module, int32, int32, int32) int32

//go:linkname Fn13882 github.com/syumai/phpwasm2go/p151.Fn13882
func Fn13882(*base.Module, int32, int32, int32) int32

//go:linkname Fn13920 github.com/syumai/phpwasm2go/p13.Fn13920
func Fn13920(*base.Module, int32, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p31.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13935 github.com/syumai/phpwasm2go/p13.Fn13935
func Fn13935(*base.Module, int32, int32, int32)

//go:linkname Fn13940 github.com/syumai/phpwasm2go/p13.Fn13940
func Fn13940(*base.Module, int32, int32, int32)

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p13.Fn13948
func Fn13948(*base.Module, int32) int32

//go:linkname Fn13977 github.com/syumai/phpwasm2go/p126.Fn13977
func Fn13977(*base.Module, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p80.Fn13988
func Fn13988(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14060 github.com/syumai/phpwasm2go/p134.Fn14060
func Fn14060(*base.Module, int32)

//go:linkname Fn14067 github.com/syumai/phpwasm2go/p126.Fn14067
func Fn14067(*base.Module, int32, int32, int64, int32, int32)

//go:linkname Fn14110 github.com/syumai/phpwasm2go/p69.Fn14110
func Fn14110(*base.Module, int32, int32) int32

//go:linkname Fn14114 github.com/syumai/phpwasm2go/p118.Fn14114
func Fn14114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p144.Fn14124
func Fn14124(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14182 github.com/syumai/phpwasm2go/p84.Fn14182
func Fn14182(*base.Module, int32, int32) int32

//go:linkname Fn14257 github.com/syumai/phpwasm2go/p109.Fn14257
func Fn14257(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14348 github.com/syumai/phpwasm2go/p68.Fn14348
func Fn14348(*base.Module, int32, int32, int32) int32

//go:linkname Fn14401 github.com/syumai/phpwasm2go/p69.Fn14401
func Fn14401(*base.Module, int32, int32) int32

//go:linkname Fn14444 github.com/syumai/phpwasm2go/p83.Fn14444
func Fn14444(*base.Module, int32, int32, int32) int32

//go:linkname Fn14451 github.com/syumai/phpwasm2go/p149.Fn14451
func Fn14451(*base.Module, int32, int32)

//go:linkname Fn14458 github.com/syumai/phpwasm2go/p120.Fn14458
func Fn14458(*base.Module, int32)

//go:linkname Fn14459 github.com/syumai/phpwasm2go/p81.Fn14459
func Fn14459(*base.Module, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p128.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p130.Fn14530
func Fn14530(*base.Module, int32, int32, int32)

//go:linkname Fn14550 github.com/syumai/phpwasm2go/p15.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14629 github.com/syumai/phpwasm2go/p105.Fn14629
func Fn14629(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14762 github.com/syumai/phpwasm2go/p104.Fn14762
func Fn14762(*base.Module, int32, int32, int32) int32

//go:linkname Fn15122 github.com/syumai/phpwasm2go/p150.Fn15122
func Fn15122(*base.Module, int32, int32)

//go:linkname Fn15127 github.com/syumai/phpwasm2go/p148.Fn15127
func Fn15127(*base.Module, int32) int32

//go:linkname Fn15221 github.com/syumai/phpwasm2go/p136.Fn15221
func Fn15221(*base.Module, int32) int32

//go:linkname Fn15258 github.com/syumai/phpwasm2go/p133.Fn15258
func Fn15258(*base.Module, int32, int32) int32

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p130.Fn15289
func Fn15289(*base.Module, int32)

//go:linkname Fn15291 github.com/syumai/phpwasm2go/p94.Fn15291
func Fn15291(*base.Module, int32) int32

//go:linkname Fn15308 github.com/syumai/phpwasm2go/p124.Fn15308
func Fn15308(*base.Module, int32) int32

//go:linkname Fn15314 github.com/syumai/phpwasm2go/p143.Fn15314
func Fn15314(*base.Module, int32, int32) int32

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p150.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15318 github.com/syumai/phpwasm2go/p148.Fn15318
func Fn15318(*base.Module, int32, int32) int32

//go:linkname Fn15354 github.com/syumai/phpwasm2go/p144.Fn15354
func Fn15354(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15401 github.com/syumai/phpwasm2go/p151.Fn15401
func Fn15401(*base.Module) int32

//go:linkname Fn15402 github.com/syumai/phpwasm2go/p146.Fn15402
func Fn15402(*base.Module, int32)

//go:linkname Fn15835 github.com/syumai/phpwasm2go/p131.Fn15835
func Fn15835(*base.Module, int32, int32, int32) int32

//go:linkname Fn15910 github.com/syumai/phpwasm2go/p140.Fn15910
func Fn15910(*base.Module, int32, int32) int32

//go:linkname Fn15921 github.com/syumai/phpwasm2go/p144.Fn15921
func Fn15921(*base.Module, int32, int32) int32

//go:linkname Fn15928 github.com/syumai/phpwasm2go/p141.Fn15928
func Fn15928(*base.Module, int32, int32, int32) int32

//go:linkname Fn16003 github.com/syumai/phpwasm2go/p76.Fn16003
func Fn16003(*base.Module, int32, int32, int32)

//go:linkname Fn16048 github.com/syumai/phpwasm2go/p140.Fn16048
func Fn16048(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16049 github.com/syumai/phpwasm2go/p146.Fn16049
func Fn16049(*base.Module, int32)

//go:linkname Fn16050 github.com/syumai/phpwasm2go/p150.Fn16050
func Fn16050(*base.Module, int32) int32

//go:linkname Fn16052 github.com/syumai/phpwasm2go/p136.Fn16052
func Fn16052(*base.Module, int32) int32

//go:linkname Fn16182 github.com/syumai/phpwasm2go/p27.Fn16182
func Fn16182(*base.Module)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module, int32, int32, int32)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16403 github.com/syumai/phpwasm2go/p149.Fn16403
func Fn16403(*base.Module, int32) int32

//go:linkname Fn16555 github.com/syumai/phpwasm2go/p148.Fn16555
func Fn16555(*base.Module, int32) int32

//go:linkname Fn16788 github.com/syumai/phpwasm2go/p134.Fn16788
func Fn16788(*base.Module, int32, int32) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17009 github.com/syumai/phpwasm2go/p27.Fn17009
func Fn17009(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p150.Fn17013
func Fn17013(*base.Module, int32, int32)

//go:linkname Fn17023 github.com/syumai/phpwasm2go/p148.Fn17023
func Fn17023(*base.Module, int32, int32) int32

//go:linkname Fn17039 github.com/syumai/phpwasm2go/p150.Fn17039
func Fn17039(*base.Module, int32) int32

//go:linkname Fn17041 github.com/syumai/phpwasm2go/p144.Fn17041
func Fn17041(*base.Module, int32, int32, int32) int32

//go:linkname Fn17043 github.com/syumai/phpwasm2go/p147.Fn17043
func Fn17043(*base.Module, int32) int32

//go:linkname Fn17045 github.com/syumai/phpwasm2go/p148.Fn17045
func Fn17045(*base.Module, int32) int32

//go:linkname Fn17046 github.com/syumai/phpwasm2go/p147.Fn17046
func Fn17046(*base.Module, int32) int32

//go:linkname Fn17047 github.com/syumai/phpwasm2go/p122.Fn17047
func Fn17047(*base.Module, int32, int64, int32) int32

//go:linkname Fn17050 github.com/syumai/phpwasm2go/p149.Fn17050
func Fn17050(*base.Module, int32)

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p128.Fn17280
func Fn17280(*base.Module, int32) int32

//go:linkname Fn17296 github.com/syumai/phpwasm2go/p150.Fn17296
func Fn17296(*base.Module, int32, int32) int32

//go:linkname Fn17460 github.com/syumai/phpwasm2go/p139.Fn17460
func Fn17460(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17465 github.com/syumai/phpwasm2go/p139.Fn17465
func Fn17465(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17555 github.com/syumai/phpwasm2go/p151.Fn17555
func Fn17555(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17557 github.com/syumai/phpwasm2go/p151.Fn17557
func Fn17557(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17625 github.com/syumai/phpwasm2go/p79.Fn17625
func Fn17625(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17626 github.com/syumai/phpwasm2go/p89.Fn17626
func Fn17626(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17637 github.com/syumai/phpwasm2go/p135.Fn17637
func Fn17637(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17641 github.com/syumai/phpwasm2go/p126.Fn17641
func Fn17641(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17644 github.com/syumai/phpwasm2go/p148.Fn17644
func Fn17644(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17658 github.com/syumai/phpwasm2go/p146.Fn17658
func Fn17658(*base.Module, int32, int32, int32) int32

//go:linkname Fn17713 github.com/syumai/phpwasm2go/p27.Fn17713
func Fn17713(*base.Module, int32, int32) int32

//go:linkname Fn17756 github.com/syumai/phpwasm2go/p69.Fn17756
func Fn17756(*base.Module, int32, int32) int32

//go:linkname Fn17766 github.com/syumai/phpwasm2go/p146.Fn17766
func Fn17766(*base.Module, int32, int32) int32

//go:linkname Fn17767 github.com/syumai/phpwasm2go/p150.Fn17767
func Fn17767(*base.Module, int32, int32)

//go:linkname Fn17784 github.com/syumai/phpwasm2go/p151.Fn17784
func Fn17784(*base.Module, int32)

//go:linkname Fn17786 github.com/syumai/phpwasm2go/p151.Fn17786
func Fn17786(*base.Module, int32)

//go:linkname Fn17806 github.com/syumai/phpwasm2go/p118.Fn17806
func Fn17806(*base.Module, int32, int32, int32) int32

//go:linkname Fn17807 github.com/syumai/phpwasm2go/p123.Fn17807
func Fn17807(*base.Module, int32, int32) int32

//go:linkname Fn17951 github.com/syumai/phpwasm2go/p146.Fn17951
func Fn17951(*base.Module, int32, int32) int32

//go:linkname Fn17973 github.com/syumai/phpwasm2go/p151.Fn17973
func Fn17973(*base.Module, int32, int32) int32

//go:linkname Fn18013 github.com/syumai/phpwasm2go/p120.Fn18013
func Fn18013(*base.Module, int32, int32) int32

//go:linkname Fn18053 github.com/syumai/phpwasm2go/p151.Fn18053
func Fn18053(*base.Module, int32) int32

//go:linkname Fn18115 github.com/syumai/phpwasm2go/p111.Fn18115
func Fn18115(*base.Module, int32, int32, int32) int32

//go:linkname Fn18152 github.com/syumai/phpwasm2go/p148.Fn18152
func Fn18152(*base.Module, int32, int32) int32

//go:linkname Fn18208 github.com/syumai/phpwasm2go/p151.Fn18208
func Fn18208(*base.Module, int32)

//go:linkname Fn20064 github.com/syumai/phpwasm2go/p78.Fn20064
func Fn20064(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20065 github.com/syumai/phpwasm2go/p130.Fn20065
func Fn20065(*base.Module, int32) int32

//go:linkname Fn20066 github.com/syumai/phpwasm2go/p97.Fn20066
func Fn20066(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20366 github.com/syumai/phpwasm2go/p90.Fn20366
func Fn20366(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20740 github.com/syumai/phpwasm2go/p151.Fn20740
func Fn20740(*base.Module, int32, int32)

//go:linkname Fn20773 github.com/syumai/phpwasm2go/p146.Fn20773
func Fn20773(*base.Module, int32, int32) int32

//go:linkname Fn21605 github.com/syumai/phpwasm2go/p149.Fn21605
func Fn21605(*base.Module, int32, int32) int32

//go:linkname Fn21606 github.com/syumai/phpwasm2go/p150.Fn21606
func Fn21606(*base.Module, int32)

//go:linkname Fn21647 github.com/syumai/phpwasm2go/p141.Fn21647
func Fn21647(*base.Module, int32, int32) int32

//go:linkname Fn21810 github.com/syumai/phpwasm2go/p46.Fn21810
func Fn21810(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p123.Fn21878
func Fn21878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn21989 github.com/syumai/phpwasm2go/p150.Fn21989
func Fn21989(*base.Module, int32, int32) int32

//go:linkname Fn22120 github.com/syumai/phpwasm2go/p128.Fn22120
func Fn22120(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22132 github.com/syumai/phpwasm2go/p106.Fn22132
func Fn22132(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22151 github.com/syumai/phpwasm2go/p143.Fn22151
func Fn22151(*base.Module, int32, int32) int32

//go:linkname Fn22437 github.com/syumai/phpwasm2go/p53.Fn22437
func Fn22437(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22441 github.com/syumai/phpwasm2go/p151.Fn22441
func Fn22441(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22786 github.com/syumai/phpwasm2go/p126.Fn22786
func Fn22786(*base.Module, int32, int32) int32

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p151.Fn22788
func Fn22788(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22807 github.com/syumai/phpwasm2go/p130.Fn22807
func Fn22807(*base.Module, int32, int32, int32)

//go:linkname Fn22907 github.com/syumai/phpwasm2go/p133.Fn22907
func Fn22907(*base.Module, int32) int32

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p147.Fn23004
func Fn23004(*base.Module, int32)

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p122.Fn23014
func Fn23014(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p76.Fn23018
func Fn23018(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p137.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23055 github.com/syumai/phpwasm2go/p144.Fn23055
func Fn23055(*base.Module, int32, int32, int32)

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p145.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23059 github.com/syumai/phpwasm2go/p145.Fn23059
func Fn23059(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23161 github.com/syumai/phpwasm2go/p140.Fn23161
func Fn23161(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23220 github.com/syumai/phpwasm2go/p145.Fn23220
func Fn23220(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23280 github.com/syumai/phpwasm2go/p150.Fn23280
func Fn23280(*base.Module, int32, int32, int32)

//go:linkname Fn23284 github.com/syumai/phpwasm2go/p146.Fn23284
func Fn23284(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23285 github.com/syumai/phpwasm2go/p146.Fn23285
func Fn23285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23776 github.com/syumai/phpwasm2go/p136.Fn23776
func Fn23776(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24082 github.com/syumai/phpwasm2go/p133.Fn24082
func Fn24082(*base.Module, int32, int32) int32

//go:linkname Fn24177 github.com/syumai/phpwasm2go/p41.Fn24177
func Fn24177(*base.Module, float64, int32, int32, int32, int32, int32)

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32, int32)

//go:linkname Fn24342 github.com/syumai/phpwasm2go/p149.Fn24342
func Fn24342(*base.Module, int32, int32)

//go:linkname Fn24343 github.com/syumai/phpwasm2go/p143.Fn24343
func Fn24343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25390 github.com/syumai/phpwasm2go/p144.Fn25390
func Fn25390(*base.Module, int32) int32

//go:linkname Fn25513 github.com/syumai/phpwasm2go/p142.Fn25513
func Fn25513(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25514 github.com/syumai/phpwasm2go/p132.Fn25514
func Fn25514(*base.Module, int32, int32, int32) int32

//go:linkname Fn25531 github.com/syumai/phpwasm2go/p125.Fn25531
func Fn25531(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26029 github.com/syumai/phpwasm2go/p82.Fn26029
func Fn26029(*base.Module, int32, int32, int32)

//go:linkname Fn26078 github.com/syumai/phpwasm2go/p145.Fn26078
func Fn26078(*base.Module, int32) int32

//go:linkname Fn26082 github.com/syumai/phpwasm2go/p147.Fn26082
func Fn26082(*base.Module, int32) int64

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p151.Fn26107
func Fn26107(*base.Module)

//go:linkname Fn26121 github.com/syumai/phpwasm2go/p143.Fn26121
func Fn26121(*base.Module, int32, int32) int32

//go:linkname Fn26168 github.com/syumai/phpwasm2go/p151.Fn26168
func Fn26168(*base.Module, int32) int32

//go:linkname Fn26170 github.com/syumai/phpwasm2go/p37.Fn26170
func Fn26170(*base.Module, int32, int32) int32

//go:linkname Fn26200 github.com/syumai/phpwasm2go/p102.Fn26200
func Fn26200(*base.Module, float64) float64

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p142.Fn26287
func Fn26287(*base.Module, int32, int32, int32) int32

//go:linkname Fn26288 github.com/syumai/phpwasm2go/p143.Fn26288
func Fn26288(*base.Module, int32, int32, int32) int32

//go:linkname Fn26294 github.com/syumai/phpwasm2go/p134.Fn26294
func Fn26294(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26472 github.com/syumai/phpwasm2go/p137.Fn26472
func Fn26472(*base.Module, int32, int32) int32

//go:linkname Fn26524 github.com/syumai/phpwasm2go/p145.Fn26524
func Fn26524(*base.Module, int32, int32, int32) int32
