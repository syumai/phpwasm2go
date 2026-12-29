//go:build !arm64 && !amd64

package p99

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn41 github.com/syumai/phpwasm2go/p149.Fn41
func Fn41(*base.Module, int32) int64

//go:linkname Fn47 github.com/syumai/phpwasm2go/p145.Fn47
func Fn47(*base.Module, int32, int32) int32

//go:linkname Fn49 github.com/syumai/phpwasm2go/p145.Fn49
func Fn49(*base.Module, int32, int64)

//go:linkname Fn57 github.com/syumai/phpwasm2go/p145.Fn57
func Fn57(*base.Module, int32, int32)

//go:linkname Fn596 github.com/syumai/phpwasm2go/p152.Fn596
func Fn596(*base.Module, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p142.Fn1406
func Fn1406(*base.Module, int32, int32, int32) int32

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p147.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p151.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p138.Fn1410
func Fn1410(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p146.Fn1413
func Fn1413(*base.Module, int32, int32) int32

//go:linkname Fn1454 github.com/syumai/phpwasm2go/p88.Fn1454
func Fn1454(*base.Module, int32, int32, int32)

//go:linkname Fn1465 github.com/syumai/phpwasm2go/p123.Fn1465
func Fn1465(*base.Module, int32, int32) int32

//go:linkname Fn1560 github.com/syumai/phpwasm2go/p140.Fn1560
func Fn1560(*base.Module, int32, int32) int32

//go:linkname Fn1670 github.com/syumai/phpwasm2go/p84.Fn1670
func Fn1670(*base.Module, int32) float64

//go:linkname Fn1835 github.com/syumai/phpwasm2go/p146.Fn1835
func Fn1835(*base.Module) int32

//go:linkname Fn1846 github.com/syumai/phpwasm2go/p152.Fn1846
func Fn1846(*base.Module, int32, int32, int32) int32

//go:linkname Fn2015 github.com/syumai/phpwasm2go/p140.Fn2015
func Fn2015(*base.Module, int64, int64, int64, int32) int64

//go:linkname Fn2030 github.com/syumai/phpwasm2go/p113.Fn2030
func Fn2030(*base.Module, int32, int32) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p152.Fn2074
func Fn2074(*base.Module) int32

//go:linkname Fn2075 github.com/syumai/phpwasm2go/p150.Fn2075
func Fn2075(*base.Module, int32)

//go:linkname Fn2080 github.com/syumai/phpwasm2go/p145.Fn2080
func Fn2080(*base.Module, int32, int32)

//go:linkname Fn2087 github.com/syumai/phpwasm2go/p143.Fn2087
func Fn2087(*base.Module, int32, int32) int32

//go:linkname Fn2098 github.com/syumai/phpwasm2go/p137.Fn2098
func Fn2098(*base.Module, int32, int64)

//go:linkname Fn2200 github.com/syumai/phpwasm2go/p144.Fn2200
func Fn2200(*base.Module)

//go:linkname Fn2205 github.com/syumai/phpwasm2go/p151.Fn2205
func Fn2205(*base.Module, int32, int32, int32) int32

//go:linkname Fn2290 github.com/syumai/phpwasm2go/p123.Fn2290
func Fn2290(*base.Module, int32, int32) int32

//go:linkname Fn2403 github.com/syumai/phpwasm2go/p147.Fn2403
func Fn2403(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3058 github.com/syumai/phpwasm2go/p149.Fn3058
func Fn3058(*base.Module, int32, int32) int32

//go:linkname Fn3067 github.com/syumai/phpwasm2go/p149.Fn3067
func Fn3067(*base.Module, int32, int32) int32

//go:linkname Fn3331 github.com/syumai/phpwasm2go/p141.Fn3331
func Fn3331(*base.Module, int32, int32) int32

//go:linkname Fn3332 github.com/syumai/phpwasm2go/p149.Fn3332
func Fn3332(*base.Module, int32, int32, int32) int32

//go:linkname Fn3356 github.com/syumai/phpwasm2go/p151.Fn3356
func Fn3356(*base.Module, int32, int32, int32)

//go:linkname Fn3529 github.com/syumai/phpwasm2go/p101.Fn3529
func Fn3529(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3570 github.com/syumai/phpwasm2go/p150.Fn3570
func Fn3570(*base.Module, int32, int32)

//go:linkname Fn3700 github.com/syumai/phpwasm2go/p143.Fn3700
func Fn3700(*base.Module, int32, int32, int32) int32

//go:linkname Fn3725 github.com/syumai/phpwasm2go/p144.Fn3725
func Fn3725(*base.Module, int32, int32) int32

//go:linkname Fn5566 github.com/syumai/phpwasm2go/p121.Fn5566
func Fn5566(*base.Module, int32, int32) int32

//go:linkname Fn5569 github.com/syumai/phpwasm2go/p137.Fn5569
func Fn5569(*base.Module, int32, int32) int32

//go:linkname Fn5582 github.com/syumai/phpwasm2go/p132.Fn5582
func Fn5582(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5594 github.com/syumai/phpwasm2go/p141.Fn5594
func Fn5594(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5629 github.com/syumai/phpwasm2go/p53.Fn5629
func Fn5629(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p116.Fn5881
func Fn5881(*base.Module, int32, int32, int32)

//go:linkname Fn6296 github.com/syumai/phpwasm2go/p148.Fn6296
func Fn6296(*base.Module, int32, int32, int32) int32

//go:linkname Fn6581 github.com/syumai/phpwasm2go/p149.Fn6581
func Fn6581(*base.Module, int32)

//go:linkname Fn8212 github.com/syumai/phpwasm2go/p127.Fn8212
func Fn8212(*base.Module, int32, int32, int32)

//go:linkname Fn8423 github.com/syumai/phpwasm2go/p149.Fn8423
func Fn8423(*base.Module, int32, int32, int32)

//go:linkname Fn8431 github.com/syumai/phpwasm2go/p143.Fn8431
func Fn8431(*base.Module) int32

//go:linkname Fn8432 github.com/syumai/phpwasm2go/p148.Fn8432
func Fn8432(*base.Module, int32)

//go:linkname Fn8909 github.com/syumai/phpwasm2go/p150.Fn8909
func Fn8909(*base.Module, int32) int32

//go:linkname Fn9100 github.com/syumai/phpwasm2go/p152.Fn9100
func Fn9100(*base.Module, int32) int32

//go:linkname Fn9105 github.com/syumai/phpwasm2go/p118.Fn9105
func Fn9105(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9120 github.com/syumai/phpwasm2go/p52.Fn9120
func Fn9120(*base.Module) int32

//go:linkname Fn9132 github.com/syumai/phpwasm2go/p80.Fn9132
func Fn9132(*base.Module)

//go:linkname Fn9161 github.com/syumai/phpwasm2go/p145.Fn9161
func Fn9161(*base.Module, int32, int32, int32) int32

//go:linkname Fn9238 github.com/syumai/phpwasm2go/p138.Fn9238
func Fn9238(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9292 github.com/syumai/phpwasm2go/p126.Fn9292
func Fn9292(*base.Module, int32)

//go:linkname Fn9319 github.com/syumai/phpwasm2go/p148.Fn9319
func Fn9319(*base.Module, int32)

//go:linkname Fn9413 github.com/syumai/phpwasm2go/p146.Fn9413
func Fn9413(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9415 github.com/syumai/phpwasm2go/p120.Fn9415
func Fn9415(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9427 github.com/syumai/phpwasm2go/p131.Fn9427
func Fn9427(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9429 github.com/syumai/phpwasm2go/p85.Fn9429
func Fn9429(*base.Module, int32, int32) int32

//go:linkname Fn9439 github.com/syumai/phpwasm2go/p144.Fn9439
func Fn9439(*base.Module, int32, int32, int32) int32

//go:linkname Fn9447 github.com/syumai/phpwasm2go/p147.Fn9447
func Fn9447(*base.Module, int32, int32, int32)

//go:linkname Fn9469 github.com/syumai/phpwasm2go/p77.Fn9469
func Fn9469(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9501 github.com/syumai/phpwasm2go/p136.Fn9501
func Fn9501(*base.Module, int32, int32, int32)

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9553 github.com/syumai/phpwasm2go/p139.Fn9553
func Fn9553(*base.Module) int32

//go:linkname Fn9560 github.com/syumai/phpwasm2go/p138.Fn9560
func Fn9560(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p140.Fn9571
func Fn9571(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p143.Fn9583
func Fn9583(*base.Module, int32, int32) int32

//go:linkname Fn9588 github.com/syumai/phpwasm2go/p149.Fn9588
func Fn9588(*base.Module, int32, int32, int32) int32

//go:linkname Fn9591 github.com/syumai/phpwasm2go/p148.Fn9591
func Fn9591(*base.Module, int32, int32, int32, int32) int32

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

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9636 github.com/syumai/phpwasm2go/p148.Fn9636
func Fn9636(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn9645 github.com/syumai/phpwasm2go/p148.Fn9645
func Fn9645(*base.Module, int32, int32) int32

//go:linkname Fn9646 github.com/syumai/phpwasm2go/p145.Fn9646
func Fn9646(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p145.Fn9650
func Fn9650(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p145.Fn9651
func Fn9651(*base.Module, int32)

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p151.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9662 github.com/syumai/phpwasm2go/p93.Fn9662
func Fn9662(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p141.Fn9664
func Fn9664(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p142.Fn9665
func Fn9665(*base.Module, int32, int32, int32)

//go:linkname Fn9669 github.com/syumai/phpwasm2go/p133.Fn9669
func Fn9669(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9672 github.com/syumai/phpwasm2go/p149.Fn9672
func Fn9672(*base.Module, int32, int32, int32)

//go:linkname Fn9677 github.com/syumai/phpwasm2go/p149.Fn9677
func Fn9677(*base.Module, int32, int32)

//go:linkname Fn9693 github.com/syumai/phpwasm2go/p56.Fn9693
func Fn9693(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9958 github.com/syumai/phpwasm2go/p149.Fn9958
func Fn9958(*base.Module, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p126.Fn9960
func Fn9960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10159 github.com/syumai/phpwasm2go/p118.Fn10159
func Fn10159(*base.Module, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10204 github.com/syumai/phpwasm2go/p147.Fn10204
func Fn10204(*base.Module) int32

//go:linkname Fn10212 github.com/syumai/phpwasm2go/p136.Fn10212
func Fn10212(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10215 github.com/syumai/phpwasm2go/p150.Fn10215
func Fn10215(*base.Module, int32) int32

//go:linkname Fn10226 github.com/syumai/phpwasm2go/p112.Fn10226
func Fn10226(*base.Module) int32

//go:linkname Fn10238 github.com/syumai/phpwasm2go/p151.Fn10238
func Fn10238(*base.Module, int32)

//go:linkname Fn10240 github.com/syumai/phpwasm2go/p136.Fn10240
func Fn10240(*base.Module, int32, int32)

//go:linkname Fn10273 github.com/syumai/phpwasm2go/p112.Fn10273
func Fn10273(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10274 github.com/syumai/phpwasm2go/p147.Fn10274
func Fn10274(*base.Module, int32, int32)

//go:linkname Fn10276 github.com/syumai/phpwasm2go/p80.Fn10276
func Fn10276(*base.Module, int32, int32, int32) int32

//go:linkname Fn10293 github.com/syumai/phpwasm2go/p92.Fn10293
func Fn10293(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10297 github.com/syumai/phpwasm2go/p134.Fn10297
func Fn10297(*base.Module, int32, int32) int32

//go:linkname Fn10524 github.com/syumai/phpwasm2go/p140.Fn10524
func Fn10524(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10543 github.com/syumai/phpwasm2go/p141.Fn10543
func Fn10543(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10544 github.com/syumai/phpwasm2go/p122.Fn10544
func Fn10544(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10555 github.com/syumai/phpwasm2go/p138.Fn10555
func Fn10555(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10556 github.com/syumai/phpwasm2go/p139.Fn10556
func Fn10556(*base.Module, int32, int32, int32)

//go:linkname Fn10588 github.com/syumai/phpwasm2go/p147.Fn10588
func Fn10588(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10750 github.com/syumai/phpwasm2go/p114.Fn10750
func Fn10750(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11359 github.com/syumai/phpwasm2go/p138.Fn11359
func Fn11359(*base.Module, int32, int32, int32)

//go:linkname Fn11382 github.com/syumai/phpwasm2go/p140.Fn11382
func Fn11382(*base.Module)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11447 github.com/syumai/phpwasm2go/p145.Fn11447
func Fn11447(*base.Module, int32)

//go:linkname Fn11462 github.com/syumai/phpwasm2go/p119.Fn11462
func Fn11462(*base.Module, int32, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11470 github.com/syumai/phpwasm2go/p114.Fn11470
func Fn11470(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11477 github.com/syumai/phpwasm2go/p111.Fn11477
func Fn11477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p104.Fn11485
func Fn11485(*base.Module, int32, int32, int32) int32

//go:linkname Fn11707 github.com/syumai/phpwasm2go/p55.Fn11707
func Fn11707(*base.Module, int32) int32

//go:linkname Fn11712 github.com/syumai/phpwasm2go/p149.Fn11712
func Fn11712(*base.Module, int32)

//go:linkname Fn11717 github.com/syumai/phpwasm2go/p142.Fn11717
func Fn11717(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11758 github.com/syumai/phpwasm2go/p146.Fn11758
func Fn11758(*base.Module, int32, int32) int32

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

//go:linkname Fn11918 github.com/syumai/phpwasm2go/p71.Fn11918
func Fn11918(*base.Module, int32)

//go:linkname Fn11920 github.com/syumai/phpwasm2go/p90.Fn11920
func Fn11920(*base.Module, int32)

//go:linkname Fn11932 github.com/syumai/phpwasm2go/p114.Fn11932
func Fn11932(*base.Module, int32, int32) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11970 github.com/syumai/phpwasm2go/p138.Fn11970
func Fn11970(*base.Module, int32, int32)

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p148.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn12114 github.com/syumai/phpwasm2go/p151.Fn12114
func Fn12114(*base.Module, int32, int32)

//go:linkname Fn12159 github.com/syumai/phpwasm2go/p150.Fn12159
func Fn12159(*base.Module, int32, int32, int32) int32

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12221 github.com/syumai/phpwasm2go/p118.Fn12221
func Fn12221(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12222 github.com/syumai/phpwasm2go/p127.Fn12222
func Fn12222(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12321 github.com/syumai/phpwasm2go/p141.Fn12321
func Fn12321(*base.Module, int32)

//go:linkname Fn12396 github.com/syumai/phpwasm2go/p140.Fn12396
func Fn12396(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12399 github.com/syumai/phpwasm2go/p143.Fn12399
func Fn12399(*base.Module, int32, int32) int32

//go:linkname Fn12455 github.com/syumai/phpwasm2go/p136.Fn12455
func Fn12455(*base.Module, int32) int32

//go:linkname Fn12533 github.com/syumai/phpwasm2go/p133.Fn12533
func Fn12533(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p147.Fn12623
func Fn12623(*base.Module, int32, int32) int32

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p134.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12640 github.com/syumai/phpwasm2go/p128.Fn12640
func Fn12640(*base.Module, int32) int32

//go:linkname Fn12753 github.com/syumai/phpwasm2go/p84.Fn12753
func Fn12753(*base.Module, int32)

//go:linkname Fn12779 github.com/syumai/phpwasm2go/p144.Fn12779
func Fn12779(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12933 github.com/syumai/phpwasm2go/p144.Fn12933
func Fn12933(*base.Module, int32, int32, int32)

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p100.Fn12936
func Fn12936(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12945 github.com/syumai/phpwasm2go/p86.Fn12945
func Fn12945(*base.Module, int32, int32, int32)

//go:linkname Fn13170 github.com/syumai/phpwasm2go/p75.Fn13170
func Fn13170(*base.Module, int32, int32) int32

//go:linkname Fn13172 github.com/syumai/phpwasm2go/p95.Fn13172
func Fn13172(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13173 github.com/syumai/phpwasm2go/p103.Fn13173
func Fn13173(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13176 github.com/syumai/phpwasm2go/p120.Fn13176
func Fn13176(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13180 github.com/syumai/phpwasm2go/p128.Fn13180
func Fn13180(*base.Module, int32, int32)

//go:linkname Fn13181 github.com/syumai/phpwasm2go/p89.Fn13181
func Fn13181(*base.Module, int32, int32)

//go:linkname Fn13183 github.com/syumai/phpwasm2go/p93.Fn13183
func Fn13183(*base.Module, int32) float64

//go:linkname Fn13324 github.com/syumai/phpwasm2go/p142.Fn13324
func Fn13324(*base.Module, int32, int32)

//go:linkname Fn13335 github.com/syumai/phpwasm2go/p150.Fn13335
func Fn13335(*base.Module, int32, int32, int32)

//go:linkname Fn13342 github.com/syumai/phpwasm2go/p123.Fn13342
func Fn13342(*base.Module, int32, int32, int32) int32

//go:linkname Fn13883 github.com/syumai/phpwasm2go/p151.Fn13883
func Fn13883(*base.Module, int32, int32, int32) int32

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13936 github.com/syumai/phpwasm2go/p13.Fn13936
func Fn13936(*base.Module, int32, int32, int32)

//go:linkname Fn13941 github.com/syumai/phpwasm2go/p13.Fn13941
func Fn13941(*base.Module, int32, int32, int32)

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13949 github.com/syumai/phpwasm2go/p13.Fn13949
func Fn13949(*base.Module, int32) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p126.Fn13978
func Fn13978(*base.Module, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p80.Fn13989
func Fn13989(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14061 github.com/syumai/phpwasm2go/p134.Fn14061
func Fn14061(*base.Module, int32)

//go:linkname Fn14068 github.com/syumai/phpwasm2go/p126.Fn14068
func Fn14068(*base.Module, int32, int32, int64, int32, int32)

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p118.Fn14115
func Fn14115(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14183 github.com/syumai/phpwasm2go/p84.Fn14183
func Fn14183(*base.Module, int32, int32) int32

//go:linkname Fn14258 github.com/syumai/phpwasm2go/p109.Fn14258
func Fn14258(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14349 github.com/syumai/phpwasm2go/p68.Fn14349
func Fn14349(*base.Module, int32, int32, int32) int32

//go:linkname Fn14402 github.com/syumai/phpwasm2go/p69.Fn14402
func Fn14402(*base.Module, int32, int32) int32

//go:linkname Fn14445 github.com/syumai/phpwasm2go/p83.Fn14445
func Fn14445(*base.Module, int32, int32, int32) int32

//go:linkname Fn14452 github.com/syumai/phpwasm2go/p149.Fn14452
func Fn14452(*base.Module, int32, int32)

//go:linkname Fn14459 github.com/syumai/phpwasm2go/p120.Fn14459
func Fn14459(*base.Module, int32)

//go:linkname Fn14460 github.com/syumai/phpwasm2go/p81.Fn14460
func Fn14460(*base.Module, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14630 github.com/syumai/phpwasm2go/p105.Fn14630
func Fn14630(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14763 github.com/syumai/phpwasm2go/p104.Fn14763
func Fn14763(*base.Module, int32, int32, int32) int32

//go:linkname Fn15123 github.com/syumai/phpwasm2go/p150.Fn15123
func Fn15123(*base.Module, int32, int32)

//go:linkname Fn15128 github.com/syumai/phpwasm2go/p148.Fn15128
func Fn15128(*base.Module, int32) int32

//go:linkname Fn15222 github.com/syumai/phpwasm2go/p136.Fn15222
func Fn15222(*base.Module, int32) int32

//go:linkname Fn15259 github.com/syumai/phpwasm2go/p133.Fn15259
func Fn15259(*base.Module, int32, int32) int32

//go:linkname Fn15290 github.com/syumai/phpwasm2go/p130.Fn15290
func Fn15290(*base.Module, int32)

//go:linkname Fn15292 github.com/syumai/phpwasm2go/p94.Fn15292
func Fn15292(*base.Module, int32) int32

//go:linkname Fn15309 github.com/syumai/phpwasm2go/p124.Fn15309
func Fn15309(*base.Module, int32) int32

//go:linkname Fn15315 github.com/syumai/phpwasm2go/p143.Fn15315
func Fn15315(*base.Module, int32, int32) int32

//go:linkname Fn15316 github.com/syumai/phpwasm2go/p150.Fn15316
func Fn15316(*base.Module, int32, int32) int32

//go:linkname Fn15319 github.com/syumai/phpwasm2go/p148.Fn15319
func Fn15319(*base.Module, int32, int32) int32

//go:linkname Fn15355 github.com/syumai/phpwasm2go/p144.Fn15355
func Fn15355(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15402 github.com/syumai/phpwasm2go/p151.Fn15402
func Fn15402(*base.Module) int32

//go:linkname Fn15403 github.com/syumai/phpwasm2go/p146.Fn15403
func Fn15403(*base.Module, int32)

//go:linkname Fn15836 github.com/syumai/phpwasm2go/p131.Fn15836
func Fn15836(*base.Module, int32, int32, int32) int32

//go:linkname Fn15911 github.com/syumai/phpwasm2go/p140.Fn15911
func Fn15911(*base.Module, int32, int32) int32

//go:linkname Fn15922 github.com/syumai/phpwasm2go/p144.Fn15922
func Fn15922(*base.Module, int32, int32) int32

//go:linkname Fn15929 github.com/syumai/phpwasm2go/p141.Fn15929
func Fn15929(*base.Module, int32, int32, int32) int32

//go:linkname Fn16004 github.com/syumai/phpwasm2go/p76.Fn16004
func Fn16004(*base.Module, int32, int32, int32)

//go:linkname Fn16049 github.com/syumai/phpwasm2go/p140.Fn16049
func Fn16049(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16050 github.com/syumai/phpwasm2go/p146.Fn16050
func Fn16050(*base.Module, int32)

//go:linkname Fn16051 github.com/syumai/phpwasm2go/p150.Fn16051
func Fn16051(*base.Module, int32) int32

//go:linkname Fn16053 github.com/syumai/phpwasm2go/p136.Fn16053
func Fn16053(*base.Module, int32) int32

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32)

//go:linkname Fn16185 github.com/syumai/phpwasm2go/p27.Fn16185
func Fn16185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16404 github.com/syumai/phpwasm2go/p149.Fn16404
func Fn16404(*base.Module, int32) int32

//go:linkname Fn16556 github.com/syumai/phpwasm2go/p148.Fn16556
func Fn16556(*base.Module, int32) int32

//go:linkname Fn16789 github.com/syumai/phpwasm2go/p134.Fn16789
func Fn16789(*base.Module, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17008 github.com/syumai/phpwasm2go/p27.Fn17008
func Fn17008(*base.Module, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p27.Fn17010
func Fn17010(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17014 github.com/syumai/phpwasm2go/p150.Fn17014
func Fn17014(*base.Module, int32, int32)

//go:linkname Fn17024 github.com/syumai/phpwasm2go/p148.Fn17024
func Fn17024(*base.Module, int32, int32) int32

//go:linkname Fn17040 github.com/syumai/phpwasm2go/p150.Fn17040
func Fn17040(*base.Module, int32) int32

//go:linkname Fn17042 github.com/syumai/phpwasm2go/p144.Fn17042
func Fn17042(*base.Module, int32, int32, int32) int32

//go:linkname Fn17044 github.com/syumai/phpwasm2go/p147.Fn17044
func Fn17044(*base.Module, int32) int32

//go:linkname Fn17046 github.com/syumai/phpwasm2go/p148.Fn17046
func Fn17046(*base.Module, int32) int32

//go:linkname Fn17047 github.com/syumai/phpwasm2go/p147.Fn17047
func Fn17047(*base.Module, int32) int32

//go:linkname Fn17048 github.com/syumai/phpwasm2go/p122.Fn17048
func Fn17048(*base.Module, int32, int64, int32) int32

//go:linkname Fn17051 github.com/syumai/phpwasm2go/p149.Fn17051
func Fn17051(*base.Module, int32)

//go:linkname Fn17281 github.com/syumai/phpwasm2go/p128.Fn17281
func Fn17281(*base.Module, int32) int32

//go:linkname Fn17297 github.com/syumai/phpwasm2go/p150.Fn17297
func Fn17297(*base.Module, int32, int32) int32

//go:linkname Fn17461 github.com/syumai/phpwasm2go/p139.Fn17461
func Fn17461(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17466 github.com/syumai/phpwasm2go/p139.Fn17466
func Fn17466(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17556 github.com/syumai/phpwasm2go/p151.Fn17556
func Fn17556(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17558 github.com/syumai/phpwasm2go/p151.Fn17558
func Fn17558(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17626 github.com/syumai/phpwasm2go/p79.Fn17626
func Fn17626(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17627 github.com/syumai/phpwasm2go/p89.Fn17627
func Fn17627(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17638 github.com/syumai/phpwasm2go/p135.Fn17638
func Fn17638(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17642 github.com/syumai/phpwasm2go/p126.Fn17642
func Fn17642(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17645 github.com/syumai/phpwasm2go/p148.Fn17645
func Fn17645(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17659 github.com/syumai/phpwasm2go/p146.Fn17659
func Fn17659(*base.Module, int32, int32, int32) int32

//go:linkname Fn17714 github.com/syumai/phpwasm2go/p27.Fn17714
func Fn17714(*base.Module, int32, int32) int32

//go:linkname Fn17757 github.com/syumai/phpwasm2go/p69.Fn17757
func Fn17757(*base.Module, int32, int32) int32

//go:linkname Fn17767 github.com/syumai/phpwasm2go/p146.Fn17767
func Fn17767(*base.Module, int32, int32) int32

//go:linkname Fn17768 github.com/syumai/phpwasm2go/p150.Fn17768
func Fn17768(*base.Module, int32, int32)

//go:linkname Fn17785 github.com/syumai/phpwasm2go/p151.Fn17785
func Fn17785(*base.Module, int32)

//go:linkname Fn17787 github.com/syumai/phpwasm2go/p151.Fn17787
func Fn17787(*base.Module, int32)

//go:linkname Fn17807 github.com/syumai/phpwasm2go/p118.Fn17807
func Fn17807(*base.Module, int32, int32, int32) int32

//go:linkname Fn17808 github.com/syumai/phpwasm2go/p123.Fn17808
func Fn17808(*base.Module, int32, int32) int32

//go:linkname Fn17952 github.com/syumai/phpwasm2go/p146.Fn17952
func Fn17952(*base.Module, int32, int32) int32

//go:linkname Fn17974 github.com/syumai/phpwasm2go/p151.Fn17974
func Fn17974(*base.Module, int32, int32) int32

//go:linkname Fn18014 github.com/syumai/phpwasm2go/p120.Fn18014
func Fn18014(*base.Module, int32, int32) int32

//go:linkname Fn18054 github.com/syumai/phpwasm2go/p151.Fn18054
func Fn18054(*base.Module, int32) int32

//go:linkname Fn18116 github.com/syumai/phpwasm2go/p111.Fn18116
func Fn18116(*base.Module, int32, int32, int32) int32

//go:linkname Fn18153 github.com/syumai/phpwasm2go/p148.Fn18153
func Fn18153(*base.Module, int32, int32) int32

//go:linkname Fn18209 github.com/syumai/phpwasm2go/p151.Fn18209
func Fn18209(*base.Module, int32)

//go:linkname Fn20065 github.com/syumai/phpwasm2go/p78.Fn20065
func Fn20065(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20066 github.com/syumai/phpwasm2go/p130.Fn20066
func Fn20066(*base.Module, int32) int32

//go:linkname Fn20067 github.com/syumai/phpwasm2go/p97.Fn20067
func Fn20067(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20367 github.com/syumai/phpwasm2go/p90.Fn20367
func Fn20367(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20741 github.com/syumai/phpwasm2go/p151.Fn20741
func Fn20741(*base.Module, int32, int32)

//go:linkname Fn20774 github.com/syumai/phpwasm2go/p146.Fn20774
func Fn20774(*base.Module, int32, int32) int32

//go:linkname Fn21606 github.com/syumai/phpwasm2go/p149.Fn21606
func Fn21606(*base.Module, int32, int32) int32

//go:linkname Fn21607 github.com/syumai/phpwasm2go/p150.Fn21607
func Fn21607(*base.Module, int32)

//go:linkname Fn21648 github.com/syumai/phpwasm2go/p141.Fn21648
func Fn21648(*base.Module, int32, int32) int32

//go:linkname Fn21811 github.com/syumai/phpwasm2go/p46.Fn21811
func Fn21811(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p123.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p146.Fn21985
func Fn21985(*base.Module, int32) int32

//go:linkname Fn21990 github.com/syumai/phpwasm2go/p150.Fn21990
func Fn21990(*base.Module, int32, int32) int32

//go:linkname Fn22121 github.com/syumai/phpwasm2go/p128.Fn22121
func Fn22121(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22133 github.com/syumai/phpwasm2go/p106.Fn22133
func Fn22133(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22152 github.com/syumai/phpwasm2go/p143.Fn22152
func Fn22152(*base.Module, int32, int32) int32

//go:linkname Fn22438 github.com/syumai/phpwasm2go/p53.Fn22438
func Fn22438(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22442 github.com/syumai/phpwasm2go/p151.Fn22442
func Fn22442(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn22789 github.com/syumai/phpwasm2go/p151.Fn22789
func Fn22789(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22808 github.com/syumai/phpwasm2go/p130.Fn22808
func Fn22808(*base.Module, int32, int32, int32)

//go:linkname Fn22908 github.com/syumai/phpwasm2go/p133.Fn22908
func Fn22908(*base.Module, int32) int32

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23005 github.com/syumai/phpwasm2go/p147.Fn23005
func Fn23005(*base.Module, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p122.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p76.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p137.Fn23030
func Fn23030(*base.Module, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p144.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23058 github.com/syumai/phpwasm2go/p145.Fn23058
func Fn23058(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p145.Fn23060
func Fn23060(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p140.Fn23162
func Fn23162(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23221 github.com/syumai/phpwasm2go/p145.Fn23221
func Fn23221(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p150.Fn23281
func Fn23281(*base.Module, int32, int32, int32)

//go:linkname Fn23285 github.com/syumai/phpwasm2go/p146.Fn23285
func Fn23285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23286 github.com/syumai/phpwasm2go/p146.Fn23286
func Fn23286(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23777 github.com/syumai/phpwasm2go/p136.Fn23777
func Fn23777(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24083 github.com/syumai/phpwasm2go/p133.Fn24083
func Fn24083(*base.Module, int32, int32) int32

//go:linkname Fn24178 github.com/syumai/phpwasm2go/p41.Fn24178
func Fn24178(*base.Module, float64, int32, int32, int32, int32, int32)

//go:linkname Fn24342 github.com/syumai/phpwasm2go/p141.Fn24342
func Fn24342(*base.Module, int32, int32, int32)

//go:linkname Fn24343 github.com/syumai/phpwasm2go/p149.Fn24343
func Fn24343(*base.Module, int32, int32)

//go:linkname Fn24344 github.com/syumai/phpwasm2go/p143.Fn24344
func Fn24344(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25391 github.com/syumai/phpwasm2go/p144.Fn25391
func Fn25391(*base.Module, int32) int32

//go:linkname Fn25514 github.com/syumai/phpwasm2go/p142.Fn25514
func Fn25514(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25515 github.com/syumai/phpwasm2go/p132.Fn25515
func Fn25515(*base.Module, int32, int32, int32) int32

//go:linkname Fn25532 github.com/syumai/phpwasm2go/p125.Fn25532
func Fn25532(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26030 github.com/syumai/phpwasm2go/p82.Fn26030
func Fn26030(*base.Module, int32, int32, int32)

//go:linkname Fn26079 github.com/syumai/phpwasm2go/p145.Fn26079
func Fn26079(*base.Module, int32) int32

//go:linkname Fn26083 github.com/syumai/phpwasm2go/p147.Fn26083
func Fn26083(*base.Module, int32) int64

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int64, int32) int32

//go:linkname Fn26108 github.com/syumai/phpwasm2go/p151.Fn26108
func Fn26108(*base.Module)

//go:linkname Fn26122 github.com/syumai/phpwasm2go/p143.Fn26122
func Fn26122(*base.Module, int32, int32) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26171 github.com/syumai/phpwasm2go/p37.Fn26171
func Fn26171(*base.Module, int32, int32) int32

//go:linkname Fn26201 github.com/syumai/phpwasm2go/p102.Fn26201
func Fn26201(*base.Module, float64) float64

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p149.Fn26275
func Fn26275(*base.Module, int32, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26288 github.com/syumai/phpwasm2go/p142.Fn26288
func Fn26288(*base.Module, int32, int32, int32) int32

//go:linkname Fn26289 github.com/syumai/phpwasm2go/p143.Fn26289
func Fn26289(*base.Module, int32, int32, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p134.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26473 github.com/syumai/phpwasm2go/p137.Fn26473
func Fn26473(*base.Module, int32, int32) int32

//go:linkname Fn26525 github.com/syumai/phpwasm2go/p145.Fn26525
func Fn26525(*base.Module, int32, int32, int32) int32
