//go:build !arm64 && !amd64

package p90

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p142.Fn1406
func Fn1406(*base.Module, int32, int32, int32) int32

//go:linkname Fn1407 github.com/syumai/phpwasm2go/p99.Fn1407
func Fn1407(*base.Module, int32, int32, int32)

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p147.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p151.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p138.Fn1410
func Fn1410(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p146.Fn1413
func Fn1413(*base.Module, int32, int32) int32

//go:linkname Fn1417 github.com/syumai/phpwasm2go/p146.Fn1417
func Fn1417(*base.Module, int32, float64)

//go:linkname Fn2200 github.com/syumai/phpwasm2go/p144.Fn2200
func Fn2200(*base.Module)

//go:linkname Fn2254 github.com/syumai/phpwasm2go/p144.Fn2254
func Fn2254(*base.Module, int32, int32, int32) int32

//go:linkname Fn2255 github.com/syumai/phpwasm2go/p146.Fn2255
func Fn2255(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2291 github.com/syumai/phpwasm2go/p65.Fn2291
func Fn2291(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2308 github.com/syumai/phpwasm2go/p149.Fn2308
func Fn2308(*base.Module, int32) int32

//go:linkname Fn2309 github.com/syumai/phpwasm2go/p150.Fn2309
func Fn2309(*base.Module, int32) int32

//go:linkname Fn2310 github.com/syumai/phpwasm2go/p151.Fn2310
func Fn2310(*base.Module, int32)

//go:linkname Fn2687 github.com/syumai/phpwasm2go/p150.Fn2687
func Fn2687(*base.Module, int32, int32)

//go:linkname Fn2700 github.com/syumai/phpwasm2go/p151.Fn2700
func Fn2700(*base.Module, int32, int32) int32

//go:linkname Fn2977 github.com/syumai/phpwasm2go/p144.Fn2977
func Fn2977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2978 github.com/syumai/phpwasm2go/p135.Fn2978
func Fn2978(*base.Module, int32, int32) int32

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p148.Fn3861
func Fn3861(*base.Module, int32, int32)

//go:linkname Fn3864 github.com/syumai/phpwasm2go/p114.Fn3864
func Fn3864(*base.Module, int32, int32) int32

//go:linkname Fn3866 github.com/syumai/phpwasm2go/p137.Fn3866
func Fn3866(*base.Module, int32)

//go:linkname Fn3873 github.com/syumai/phpwasm2go/p135.Fn3873
func Fn3873(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3878 github.com/syumai/phpwasm2go/p69.Fn3878
func Fn3878(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4261 github.com/syumai/phpwasm2go/p130.Fn4261
func Fn4261(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4267 github.com/syumai/phpwasm2go/p150.Fn4267
func Fn4267(*base.Module, int32)

//go:linkname Fn4273 github.com/syumai/phpwasm2go/p151.Fn4273
func Fn4273(*base.Module, int32, int32)

//go:linkname Fn4275 github.com/syumai/phpwasm2go/p151.Fn4275
func Fn4275(*base.Module, int32, int32)

//go:linkname Fn4279 github.com/syumai/phpwasm2go/p150.Fn4279
func Fn4279(*base.Module) int32

//go:linkname Fn4444 github.com/syumai/phpwasm2go/p52.Fn4444
func Fn4444(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5528 github.com/syumai/phpwasm2go/p151.Fn5528
func Fn5528(*base.Module, int32) int32

//go:linkname Fn5931 github.com/syumai/phpwasm2go/p103.Fn5931
func Fn5931(*base.Module, int32, int32)

//go:linkname Fn5939 github.com/syumai/phpwasm2go/p146.Fn5939
func Fn5939(*base.Module, int32, int32, int32) int32

//go:linkname Fn5940 github.com/syumai/phpwasm2go/p135.Fn5940
func Fn5940(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5963 github.com/syumai/phpwasm2go/p124.Fn5963
func Fn5963(*base.Module, int32) int32

//go:linkname Fn5992 github.com/syumai/phpwasm2go/p72.Fn5992
func Fn5992(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6202 github.com/syumai/phpwasm2go/p151.Fn6202
func Fn6202(*base.Module, int32, int32) int32

//go:linkname Fn6203 github.com/syumai/phpwasm2go/p22.Fn6203
func Fn6203(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6279 github.com/syumai/phpwasm2go/p107.Fn6279
func Fn6279(*base.Module, int32) int32

//go:linkname Fn7168 github.com/syumai/phpwasm2go/p148.Fn7168
func Fn7168(*base.Module, int32, int32) int32

//go:linkname Fn7370 github.com/syumai/phpwasm2go/p135.Fn7370
func Fn7370(*base.Module, int32, int32, int32) int32

//go:linkname Fn7773 github.com/syumai/phpwasm2go/p146.Fn7773
func Fn7773(*base.Module, int32, int32) int32

//go:linkname Fn7777 github.com/syumai/phpwasm2go/p70.Fn7777
func Fn7777(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7778 github.com/syumai/phpwasm2go/p149.Fn7778
func Fn7778(*base.Module) int32

//go:linkname Fn7918 github.com/syumai/phpwasm2go/p54.Fn7918
func Fn7918(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8212 github.com/syumai/phpwasm2go/p127.Fn8212
func Fn8212(*base.Module, int32, int32, int32)

//go:linkname Fn8575 github.com/syumai/phpwasm2go/p140.Fn8575
func Fn8575(*base.Module, int32, int32) int32

//go:linkname Fn8577 github.com/syumai/phpwasm2go/p82.Fn8577
func Fn8577(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8579 github.com/syumai/phpwasm2go/p151.Fn8579
func Fn8579(*base.Module) int32

//go:linkname Fn8587 github.com/syumai/phpwasm2go/p142.Fn8587
func Fn8587(*base.Module, int32, int32, int32) int32

//go:linkname Fn8588 github.com/syumai/phpwasm2go/p139.Fn8588
func Fn8588(*base.Module, int32, int32, int32) int32

//go:linkname Fn8589 github.com/syumai/phpwasm2go/p136.Fn8589
func Fn8589(*base.Module, int32, int32, int32) int32

//go:linkname Fn8590 github.com/syumai/phpwasm2go/p143.Fn8590
func Fn8590(*base.Module, int32, int32, int32) int32

//go:linkname Fn8591 github.com/syumai/phpwasm2go/p142.Fn8591
func Fn8591(*base.Module, int32, int32, int32) int32

//go:linkname Fn8592 github.com/syumai/phpwasm2go/p142.Fn8592
func Fn8592(*base.Module, int32, int32, int32) int32

//go:linkname Fn8619 github.com/syumai/phpwasm2go/p150.Fn8619
func Fn8619(*base.Module, int32) int32

//go:linkname Fn8623 github.com/syumai/phpwasm2go/p143.Fn8623
func Fn8623(*base.Module, int32, int32, int32) int32

//go:linkname Fn8634 github.com/syumai/phpwasm2go/p149.Fn8634
func Fn8634(*base.Module, int32, int32, int32) int32

//go:linkname Fn8749 github.com/syumai/phpwasm2go/p143.Fn8749
func Fn8749(*base.Module, int32) int32

//go:linkname Fn8770 github.com/syumai/phpwasm2go/p111.Fn8770
func Fn8770(*base.Module, int32)

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9378 github.com/syumai/phpwasm2go/p139.Fn9378
func Fn9378(*base.Module, int32) int32

//go:linkname Fn9406 github.com/syumai/phpwasm2go/p132.Fn9406
func Fn9406(*base.Module)

//go:linkname Fn9409 github.com/syumai/phpwasm2go/p144.Fn9409
func Fn9409(*base.Module, int32)

//go:linkname Fn9413 github.com/syumai/phpwasm2go/p146.Fn9413
func Fn9413(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9429 github.com/syumai/phpwasm2go/p85.Fn9429
func Fn9429(*base.Module, int32, int32) int32

//go:linkname Fn9444 github.com/syumai/phpwasm2go/p66.Fn9444
func Fn9444(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9454 github.com/syumai/phpwasm2go/p78.Fn9454
func Fn9454(*base.Module, int32, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9559 github.com/syumai/phpwasm2go/p138.Fn9559
func Fn9559(*base.Module) int32

//go:linkname Fn9560 github.com/syumai/phpwasm2go/p138.Fn9560
func Fn9560(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p140.Fn9571
func Fn9571(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p5.Fn9610
func Fn9610(*base.Module, int32) int32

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

//go:linkname Fn9637 github.com/syumai/phpwasm2go/p149.Fn9637
func Fn9637(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn9642 github.com/syumai/phpwasm2go/p146.Fn9642
func Fn9642(*base.Module, int32, int32) float64

//go:linkname Fn9645 github.com/syumai/phpwasm2go/p148.Fn9645
func Fn9645(*base.Module, int32, int32) int32

//go:linkname Fn9646 github.com/syumai/phpwasm2go/p145.Fn9646
func Fn9646(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9647 github.com/syumai/phpwasm2go/p151.Fn9647
func Fn9647(*base.Module, int32, int32, int32) int32

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p151.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9654 github.com/syumai/phpwasm2go/p93.Fn9654
func Fn9654(*base.Module, int32) int32

//go:linkname Fn9656 github.com/syumai/phpwasm2go/p111.Fn9656
func Fn9656(*base.Module, int32, int32, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p62.Fn9657
func Fn9657(*base.Module, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p109.Fn9661
func Fn9661(*base.Module, int32, int32) int32

//go:linkname Fn9662 github.com/syumai/phpwasm2go/p93.Fn9662
func Fn9662(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9668 github.com/syumai/phpwasm2go/p140.Fn9668
func Fn9668(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9674 github.com/syumai/phpwasm2go/p149.Fn9674
func Fn9674(*base.Module, int32, int32, float64)

//go:linkname Fn9728 github.com/syumai/phpwasm2go/p148.Fn9728
func Fn9728(*base.Module, int32, int32)

//go:linkname Fn9955 github.com/syumai/phpwasm2go/p132.Fn9955
func Fn9955(*base.Module, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p129.Fn9956
func Fn9956(*base.Module, int32, int32) int32

//go:linkname Fn9957 github.com/syumai/phpwasm2go/p133.Fn9957
func Fn9957(*base.Module, int32, int32, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p126.Fn9960
func Fn9960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9970 github.com/syumai/phpwasm2go/p142.Fn9970
func Fn9970(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10008 github.com/syumai/phpwasm2go/p28.Fn10008
func Fn10008(*base.Module, int32, int32)

//go:linkname Fn10010 github.com/syumai/phpwasm2go/p132.Fn10010
func Fn10010(*base.Module, int32, int32, int32) int32

//go:linkname Fn10015 github.com/syumai/phpwasm2go/p143.Fn10015
func Fn10015(*base.Module, int32)

//go:linkname Fn10017 github.com/syumai/phpwasm2go/p133.Fn10017
func Fn10017(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10022 github.com/syumai/phpwasm2go/p150.Fn10022
func Fn10022(*base.Module, int32)

//go:linkname Fn10023 github.com/syumai/phpwasm2go/p28.Fn10023
func Fn10023(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10025 github.com/syumai/phpwasm2go/p142.Fn10025
func Fn10025(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10027 github.com/syumai/phpwasm2go/p150.Fn10027
func Fn10027(*base.Module, int32) int32

//go:linkname Fn10028 github.com/syumai/phpwasm2go/p150.Fn10028
func Fn10028(*base.Module, int32) int32

//go:linkname Fn10039 github.com/syumai/phpwasm2go/p144.Fn10039
func Fn10039(*base.Module, int32) int32

//go:linkname Fn10041 github.com/syumai/phpwasm2go/p93.Fn10041
func Fn10041(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10048 github.com/syumai/phpwasm2go/p151.Fn10048
func Fn10048(*base.Module, int32) int32

//go:linkname Fn10077 github.com/syumai/phpwasm2go/p95.Fn10077
func Fn10077(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10078 github.com/syumai/phpwasm2go/p140.Fn10078
func Fn10078(*base.Module, int32) int32

//go:linkname Fn10079 github.com/syumai/phpwasm2go/p115.Fn10079
func Fn10079(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10080 github.com/syumai/phpwasm2go/p114.Fn10080
func Fn10080(*base.Module, int32, int32, int32)

//go:linkname Fn10081 github.com/syumai/phpwasm2go/p29.Fn10081
func Fn10081(*base.Module, int32, int32, int32) int32

//go:linkname Fn10082 github.com/syumai/phpwasm2go/p146.Fn10082
func Fn10082(*base.Module, int32) int32

//go:linkname Fn10159 github.com/syumai/phpwasm2go/p118.Fn10159
func Fn10159(*base.Module, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10197 github.com/syumai/phpwasm2go/p150.Fn10197
func Fn10197(*base.Module) int32

//go:linkname Fn10204 github.com/syumai/phpwasm2go/p147.Fn10204
func Fn10204(*base.Module) int32

//go:linkname Fn10208 github.com/syumai/phpwasm2go/p41.Fn10208
func Fn10208(*base.Module, int32, int32) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p131.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10238 github.com/syumai/phpwasm2go/p151.Fn10238
func Fn10238(*base.Module, int32)

//go:linkname Fn10239 github.com/syumai/phpwasm2go/p149.Fn10239
func Fn10239(*base.Module, int32)

//go:linkname Fn10240 github.com/syumai/phpwasm2go/p136.Fn10240
func Fn10240(*base.Module, int32, int32)

//go:linkname Fn10251 github.com/syumai/phpwasm2go/p133.Fn10251
func Fn10251(*base.Module, int32)

//go:linkname Fn10254 github.com/syumai/phpwasm2go/p135.Fn10254
func Fn10254(*base.Module, int32, int32)

//go:linkname Fn10256 github.com/syumai/phpwasm2go/p151.Fn10256
func Fn10256(*base.Module)

//go:linkname Fn10264 github.com/syumai/phpwasm2go/p151.Fn10264
func Fn10264(*base.Module)

//go:linkname Fn10271 github.com/syumai/phpwasm2go/p128.Fn10271
func Fn10271(*base.Module, int32) int32

//go:linkname Fn10274 github.com/syumai/phpwasm2go/p147.Fn10274
func Fn10274(*base.Module, int32, int32)

//go:linkname Fn10283 github.com/syumai/phpwasm2go/p147.Fn10283
func Fn10283(*base.Module, int32)

//go:linkname Fn10291 github.com/syumai/phpwasm2go/p149.Fn10291
func Fn10291(*base.Module, int32)

//go:linkname Fn10297 github.com/syumai/phpwasm2go/p134.Fn10297
func Fn10297(*base.Module, int32, int32) int32

//go:linkname Fn10462 github.com/syumai/phpwasm2go/p144.Fn10462
func Fn10462(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10464 github.com/syumai/phpwasm2go/p151.Fn10464
func Fn10464(*base.Module)

//go:linkname Fn10473 github.com/syumai/phpwasm2go/p151.Fn10473
func Fn10473(*base.Module)

//go:linkname Fn11381 github.com/syumai/phpwasm2go/p99.Fn11381
func Fn11381(*base.Module, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11447 github.com/syumai/phpwasm2go/p145.Fn11447
func Fn11447(*base.Module, int32)

//go:linkname Fn11449 github.com/syumai/phpwasm2go/p139.Fn11449
func Fn11449(*base.Module, int32)

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11470 github.com/syumai/phpwasm2go/p114.Fn11470
func Fn11470(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p119.Fn11475
func Fn11475(*base.Module, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p97.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p108.Fn11487
func Fn11487(*base.Module, int32, int32) int32

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p93.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11720 github.com/syumai/phpwasm2go/p134.Fn11720
func Fn11720(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11758 github.com/syumai/phpwasm2go/p146.Fn11758
func Fn11758(*base.Module, int32, int32) int32

//go:linkname Fn11760 github.com/syumai/phpwasm2go/p124.Fn11760
func Fn11760(*base.Module, int32, int32, int32) int32

//go:linkname Fn11786 github.com/syumai/phpwasm2go/p147.Fn11786
func Fn11786(*base.Module, int32, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p128.Fn11809
func Fn11809(*base.Module, int32)

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p83.Fn11862
func Fn11862(*base.Module, int32)

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p127.Fn11869
func Fn11869(*base.Module, int32) float64

//go:linkname Fn11901 github.com/syumai/phpwasm2go/p81.Fn11901
func Fn11901(*base.Module, int32, int32) int32

//go:linkname Fn11919 github.com/syumai/phpwasm2go/p150.Fn11919
func Fn11919(*base.Module, int32, int32, int32) int32

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12010 github.com/syumai/phpwasm2go/p144.Fn12010
func Fn12010(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12038 github.com/syumai/phpwasm2go/p143.Fn12038
func Fn12038(*base.Module, int32)

//go:linkname Fn12041 github.com/syumai/phpwasm2go/p139.Fn12041
func Fn12041(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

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

//go:linkname Fn12254 github.com/syumai/phpwasm2go/p127.Fn12254
func Fn12254(*base.Module, int32, int32, int32) int32

//go:linkname Fn12289 github.com/syumai/phpwasm2go/p134.Fn12289
func Fn12289(*base.Module, int32, int32) int32

//go:linkname Fn12323 github.com/syumai/phpwasm2go/p149.Fn12323
func Fn12323(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p139.Fn12326
func Fn12326(*base.Module, int32, int32, int32)

//go:linkname Fn12328 github.com/syumai/phpwasm2go/p129.Fn12328
func Fn12328(*base.Module, int32) int32

//go:linkname Fn12397 github.com/syumai/phpwasm2go/p139.Fn12397
func Fn12397(*base.Module, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p134.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12933 github.com/syumai/phpwasm2go/p144.Fn12933
func Fn12933(*base.Module, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p136.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p100.Fn12936
func Fn12936(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12938 github.com/syumai/phpwasm2go/p125.Fn12938
func Fn12938(*base.Module, int32, int32) int32

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p99.Fn12941
func Fn12941(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12945 github.com/syumai/phpwasm2go/p86.Fn12945
func Fn12945(*base.Module, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p140.Fn12980
func Fn12980(*base.Module, int32, int32, int32) int32

//go:linkname Fn13069 github.com/syumai/phpwasm2go/p137.Fn13069
func Fn13069(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13096 github.com/syumai/phpwasm2go/p100.Fn13096
func Fn13096(*base.Module, int32) int32

//go:linkname Fn13180 github.com/syumai/phpwasm2go/p128.Fn13180
func Fn13180(*base.Module, int32, int32)

//go:linkname Fn13190 github.com/syumai/phpwasm2go/p144.Fn13190
func Fn13190(*base.Module, int32) int32

//go:linkname Fn13198 github.com/syumai/phpwasm2go/p143.Fn13198
func Fn13198(*base.Module, int32) int32

//go:linkname Fn13895 github.com/syumai/phpwasm2go/p119.Fn13895
func Fn13895(*base.Module, int32) int32

//go:linkname Fn13896 github.com/syumai/phpwasm2go/p125.Fn13896
func Fn13896(*base.Module, int32, int32) int32

//go:linkname Fn13913 github.com/syumai/phpwasm2go/p136.Fn13913
func Fn13913(*base.Module, int32, int32, int32)

//go:linkname Fn13916 github.com/syumai/phpwasm2go/p125.Fn13916
func Fn13916(*base.Module, int32) int32

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p109.Fn13917
func Fn13917(*base.Module, int32) int32

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p13.Fn13931
func Fn13931(*base.Module) int32

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13934 github.com/syumai/phpwasm2go/p118.Fn13934
func Fn13934(*base.Module, int32, int64) int32

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p13.Fn13939
func Fn13939(*base.Module, int32, int32) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13951 github.com/syumai/phpwasm2go/p136.Fn13951
func Fn13951(*base.Module, int32, int32) int32

//go:linkname Fn13957 github.com/syumai/phpwasm2go/p121.Fn13957
func Fn13957(*base.Module, int32, int32) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p126.Fn13978
func Fn13978(*base.Module, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn13988 github.com/syumai/phpwasm2go/p150.Fn13988
func Fn13988(*base.Module, int32, int64)

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p80.Fn13989
func Fn13989(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn14051 github.com/syumai/phpwasm2go/p151.Fn14051
func Fn14051(*base.Module, int32, int32) int32

//go:linkname Fn14061 github.com/syumai/phpwasm2go/p134.Fn14061
func Fn14061(*base.Module, int32)

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14140 github.com/syumai/phpwasm2go/p51.Fn14140
func Fn14140(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14231 github.com/syumai/phpwasm2go/p142.Fn14231
func Fn14231(*base.Module, int32, int32, int32) int32

//go:linkname Fn14252 github.com/syumai/phpwasm2go/p115.Fn14252
func Fn14252(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14253 github.com/syumai/phpwasm2go/p47.Fn14253
func Fn14253(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14254 github.com/syumai/phpwasm2go/p147.Fn14254
func Fn14254(*base.Module, int32)

//go:linkname Fn14255 github.com/syumai/phpwasm2go/p52.Fn14255
func Fn14255(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14543 github.com/syumai/phpwasm2go/p132.Fn14543
func Fn14543(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14680 github.com/syumai/phpwasm2go/p78.Fn14680
func Fn14680(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15042 github.com/syumai/phpwasm2go/p142.Fn15042
func Fn15042(*base.Module, int32)

//go:linkname Fn15063 github.com/syumai/phpwasm2go/p144.Fn15063
func Fn15063(*base.Module, int32, int32, int32)

//go:linkname Fn15065 github.com/syumai/phpwasm2go/p137.Fn15065
func Fn15065(*base.Module, int32, int32, int32) int32

//go:linkname Fn15077 github.com/syumai/phpwasm2go/p146.Fn15077
func Fn15077(*base.Module, int32, int32) int32

//go:linkname Fn15081 github.com/syumai/phpwasm2go/p148.Fn15081
func Fn15081(*base.Module, int32)

//go:linkname Fn15083 github.com/syumai/phpwasm2go/p150.Fn15083
func Fn15083(*base.Module, int32) int32

//go:linkname Fn15107 github.com/syumai/phpwasm2go/p44.Fn15107
func Fn15107(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15128 github.com/syumai/phpwasm2go/p148.Fn15128
func Fn15128(*base.Module, int32) int32

//go:linkname Fn15151 github.com/syumai/phpwasm2go/p151.Fn15151
func Fn15151(*base.Module, int32, int32, int32) int32

//go:linkname Fn15169 github.com/syumai/phpwasm2go/p151.Fn15169
func Fn15169(*base.Module, int32)

//go:linkname Fn15220 github.com/syumai/phpwasm2go/p127.Fn15220
func Fn15220(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15236 github.com/syumai/phpwasm2go/p110.Fn15236
func Fn15236(*base.Module, int32, int32) int32

//go:linkname Fn15251 github.com/syumai/phpwasm2go/p150.Fn15251
func Fn15251(*base.Module, int32, int32, int32) int32

//go:linkname Fn15257 github.com/syumai/phpwasm2go/p144.Fn15257
func Fn15257(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15281 github.com/syumai/phpwasm2go/p115.Fn15281
func Fn15281(*base.Module, int32) int32

//go:linkname Fn15285 github.com/syumai/phpwasm2go/p148.Fn15285
func Fn15285(*base.Module, int32) int32

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p118.Fn15289
func Fn15289(*base.Module, int32)

//go:linkname Fn15290 github.com/syumai/phpwasm2go/p130.Fn15290
func Fn15290(*base.Module, int32)

//go:linkname Fn15292 github.com/syumai/phpwasm2go/p94.Fn15292
func Fn15292(*base.Module, int32) int32

//go:linkname Fn15302 github.com/syumai/phpwasm2go/p75.Fn15302
func Fn15302(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15304 github.com/syumai/phpwasm2go/p44.Fn15304
func Fn15304(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15309 github.com/syumai/phpwasm2go/p124.Fn15309
func Fn15309(*base.Module, int32) int32

//go:linkname Fn15310 github.com/syumai/phpwasm2go/p143.Fn15310
func Fn15310(*base.Module, int32)

//go:linkname Fn15312 github.com/syumai/phpwasm2go/p144.Fn15312
func Fn15312(*base.Module, int32)

//go:linkname Fn15316 github.com/syumai/phpwasm2go/p150.Fn15316
func Fn15316(*base.Module, int32, int32) int32

//go:linkname Fn15319 github.com/syumai/phpwasm2go/p148.Fn15319
func Fn15319(*base.Module, int32, int32) int32

//go:linkname Fn15351 github.com/syumai/phpwasm2go/p110.Fn15351
func Fn15351(*base.Module, int32, int32, int32) int32

//go:linkname Fn15354 github.com/syumai/phpwasm2go/p109.Fn15354
func Fn15354(*base.Module, int32, int32, int32) int32

//go:linkname Fn15378 github.com/syumai/phpwasm2go/p126.Fn15378
func Fn15378(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15389 github.com/syumai/phpwasm2go/p148.Fn15389
func Fn15389(*base.Module, int32, int32, int32) int32

//go:linkname Fn15399 github.com/syumai/phpwasm2go/p107.Fn15399
func Fn15399(*base.Module, int32, int32) int32

//go:linkname Fn15400 github.com/syumai/phpwasm2go/p107.Fn15400
func Fn15400(*base.Module, int32, int32) int32

//go:linkname Fn15480 github.com/syumai/phpwasm2go/p146.Fn15480
func Fn15480(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn15481 github.com/syumai/phpwasm2go/p151.Fn15481
func Fn15481(*base.Module, int32, int32) int32

//go:linkname Fn15484 github.com/syumai/phpwasm2go/p73.Fn15484
func Fn15484(*base.Module, int32, int32) int32

//go:linkname Fn15666 github.com/syumai/phpwasm2go/p132.Fn15666
func Fn15666(*base.Module, int32, int32, int32) int32

//go:linkname Fn15667 github.com/syumai/phpwasm2go/p102.Fn15667
func Fn15667(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p143.Fn16123
func Fn16123(*base.Module, int32, int32, int32) int32

//go:linkname Fn16147 github.com/syumai/phpwasm2go/p148.Fn16147
func Fn16147(*base.Module, int32)

//go:linkname Fn16159 github.com/syumai/phpwasm2go/p57.Fn16159
func Fn16159(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16181 github.com/syumai/phpwasm2go/p107.Fn16181
func Fn16181(*base.Module, int32, int32)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32)

//go:linkname Fn16185 github.com/syumai/phpwasm2go/p27.Fn16185
func Fn16185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16187 github.com/syumai/phpwasm2go/p148.Fn16187
func Fn16187(*base.Module) int32

//go:linkname Fn16188 github.com/syumai/phpwasm2go/p121.Fn16188
func Fn16188(*base.Module) int32

//go:linkname Fn16190 github.com/syumai/phpwasm2go/p144.Fn16190
func Fn16190(*base.Module) int32

//go:linkname Fn16207 github.com/syumai/phpwasm2go/p147.Fn16207
func Fn16207(*base.Module, int32)

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p149.Fn16236
func Fn16236(*base.Module, int32)

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p151.Fn16240
func Fn16240(*base.Module) int32

//go:linkname Fn16241 github.com/syumai/phpwasm2go/p150.Fn16241
func Fn16241(*base.Module, int32)

//go:linkname Fn16258 github.com/syumai/phpwasm2go/p150.Fn16258
func Fn16258(*base.Module, int32, int32, int32) int32

//go:linkname Fn16297 github.com/syumai/phpwasm2go/p35.Fn16297
func Fn16297(*base.Module, int32, int32, int32)

//go:linkname Fn16327 github.com/syumai/phpwasm2go/p151.Fn16327
func Fn16327(*base.Module, int32)

//go:linkname Fn16361 github.com/syumai/phpwasm2go/p149.Fn16361
func Fn16361(*base.Module, int32, int32) int32

//go:linkname Fn16385 github.com/syumai/phpwasm2go/p147.Fn16385
func Fn16385(*base.Module, int32, int32) int32

//go:linkname Fn16386 github.com/syumai/phpwasm2go/p136.Fn16386
func Fn16386(*base.Module, int32, int32) int32

//go:linkname Fn16401 github.com/syumai/phpwasm2go/p147.Fn16401
func Fn16401(*base.Module, int32, int32) int32

//go:linkname Fn16404 github.com/syumai/phpwasm2go/p149.Fn16404
func Fn16404(*base.Module, int32) int32

//go:linkname Fn16461 github.com/syumai/phpwasm2go/p147.Fn16461
func Fn16461(*base.Module, int32)

//go:linkname Fn16478 github.com/syumai/phpwasm2go/p147.Fn16478
func Fn16478(*base.Module, int32)

//go:linkname Fn16517 github.com/syumai/phpwasm2go/p45.Fn16517
func Fn16517(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16522 github.com/syumai/phpwasm2go/p116.Fn16522
func Fn16522(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16627 github.com/syumai/phpwasm2go/p102.Fn16627
func Fn16627(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16629 github.com/syumai/phpwasm2go/p141.Fn16629
func Fn16629(*base.Module) int32

//go:linkname Fn16630 github.com/syumai/phpwasm2go/p151.Fn16630
func Fn16630(*base.Module, int32, int32) int32

//go:linkname Fn16633 github.com/syumai/phpwasm2go/p146.Fn16633
func Fn16633(*base.Module, int32)

//go:linkname Fn16715 github.com/syumai/phpwasm2go/p140.Fn16715
func Fn16715(*base.Module, int32)

//go:linkname Fn16799 github.com/syumai/phpwasm2go/p126.Fn16799
func Fn16799(*base.Module, int32, int32) int32

//go:linkname Fn16804 github.com/syumai/phpwasm2go/p148.Fn16804
func Fn16804(*base.Module, int32) int32

//go:linkname Fn16820 github.com/syumai/phpwasm2go/p86.Fn16820
func Fn16820(*base.Module, int32) int32

//go:linkname Fn16827 github.com/syumai/phpwasm2go/p97.Fn16827
func Fn16827(*base.Module, int32, int32) int32

//go:linkname Fn16834 github.com/syumai/phpwasm2go/p96.Fn16834
func Fn16834(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17008 github.com/syumai/phpwasm2go/p27.Fn17008
func Fn17008(*base.Module, int32, int32, int32) int32

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p149.Fn17011
func Fn17011(*base.Module, int32, int32, int32)

//go:linkname Fn17014 github.com/syumai/phpwasm2go/p150.Fn17014
func Fn17014(*base.Module, int32, int32)

//go:linkname Fn17021 github.com/syumai/phpwasm2go/p149.Fn17021
func Fn17021(*base.Module, int32) int32

//go:linkname Fn17024 github.com/syumai/phpwasm2go/p148.Fn17024
func Fn17024(*base.Module, int32, int32) int32

//go:linkname Fn17043 github.com/syumai/phpwasm2go/p146.Fn17043
func Fn17043(*base.Module, int32, int32, int32) int32

//go:linkname Fn17046 github.com/syumai/phpwasm2go/p148.Fn17046
func Fn17046(*base.Module, int32) int32

//go:linkname Fn17051 github.com/syumai/phpwasm2go/p149.Fn17051
func Fn17051(*base.Module, int32)

//go:linkname Fn17133 github.com/syumai/phpwasm2go/p118.Fn17133
func Fn17133(*base.Module, int32)

//go:linkname Fn17136 github.com/syumai/phpwasm2go/p148.Fn17136
func Fn17136(*base.Module, int32) int32

//go:linkname Fn17216 github.com/syumai/phpwasm2go/p124.Fn17216
func Fn17216(*base.Module, int32, int32, int32)

//go:linkname Fn17217 github.com/syumai/phpwasm2go/p77.Fn17217
func Fn17217(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17218 github.com/syumai/phpwasm2go/p83.Fn17218
func Fn17218(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17219 github.com/syumai/phpwasm2go/p86.Fn17219
func Fn17219(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17221 github.com/syumai/phpwasm2go/p96.Fn17221
func Fn17221(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17271 github.com/syumai/phpwasm2go/p126.Fn17271
func Fn17271(*base.Module, int32) int32

//go:linkname Fn17274 github.com/syumai/phpwasm2go/p151.Fn17274
func Fn17274(*base.Module, int32) int32

//go:linkname Fn17281 github.com/syumai/phpwasm2go/p128.Fn17281
func Fn17281(*base.Module, int32) int32

//go:linkname Fn17423 github.com/syumai/phpwasm2go/p106.Fn17423
func Fn17423(*base.Module, int32, int32) int32

//go:linkname Fn17443 github.com/syumai/phpwasm2go/p150.Fn17443
func Fn17443(*base.Module, int32, int32, int32) int32

//go:linkname Fn17446 github.com/syumai/phpwasm2go/p131.Fn17446
func Fn17446(*base.Module, int32, int32) int32

//go:linkname Fn17447 github.com/syumai/phpwasm2go/p139.Fn17447
func Fn17447(*base.Module, int32)

//go:linkname Fn17448 github.com/syumai/phpwasm2go/p146.Fn17448
func Fn17448(*base.Module, int32, int32) int32

//go:linkname Fn17558 github.com/syumai/phpwasm2go/p151.Fn17558
func Fn17558(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17644 github.com/syumai/phpwasm2go/p85.Fn17644
func Fn17644(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17706 github.com/syumai/phpwasm2go/p150.Fn17706
func Fn17706(*base.Module, int32) int32

//go:linkname Fn17717 github.com/syumai/phpwasm2go/p144.Fn17717
func Fn17717(*base.Module, int32, int32)

//go:linkname Fn17767 github.com/syumai/phpwasm2go/p146.Fn17767
func Fn17767(*base.Module, int32, int32) int32

//go:linkname Fn17768 github.com/syumai/phpwasm2go/p150.Fn17768
func Fn17768(*base.Module, int32, int32)

//go:linkname Fn17930 github.com/syumai/phpwasm2go/p54.Fn17930
func Fn17930(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17933 github.com/syumai/phpwasm2go/p151.Fn17933
func Fn17933(*base.Module, int32)

//go:linkname Fn18016 github.com/syumai/phpwasm2go/p81.Fn18016
func Fn18016(*base.Module, int32) int32

//go:linkname Fn18204 github.com/syumai/phpwasm2go/p131.Fn18204
func Fn18204(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19615 github.com/syumai/phpwasm2go/p139.Fn19615
func Fn19615(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19620 github.com/syumai/phpwasm2go/p152.Fn19620
func Fn19620(*base.Module, int32) int32

//go:linkname Fn19621 github.com/syumai/phpwasm2go/p143.Fn19621
func Fn19621(*base.Module, int32) int32

//go:linkname Fn20156 github.com/syumai/phpwasm2go/p132.Fn20156
func Fn20156(*base.Module, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p151.Fn20724
func Fn20724(*base.Module, int32, int32)

//go:linkname Fn20727 github.com/syumai/phpwasm2go/p132.Fn20727
func Fn20727(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20729 github.com/syumai/phpwasm2go/p124.Fn20729
func Fn20729(*base.Module, int32, int32) int32

//go:linkname Fn20780 github.com/syumai/phpwasm2go/p138.Fn20780
func Fn20780(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20796 github.com/syumai/phpwasm2go/p139.Fn20796
func Fn20796(*base.Module, int32, int32) int32

//go:linkname Fn20797 github.com/syumai/phpwasm2go/p148.Fn20797
func Fn20797(*base.Module, int32, int32) int32

//go:linkname Fn20804 github.com/syumai/phpwasm2go/p150.Fn20804
func Fn20804(*base.Module, int32, int32, int32) int32

//go:linkname Fn20805 github.com/syumai/phpwasm2go/p127.Fn20805
func Fn20805(*base.Module, int32, int32) int32

//go:linkname Fn20806 github.com/syumai/phpwasm2go/p148.Fn20806
func Fn20806(*base.Module, int32, int32)

//go:linkname Fn20807 github.com/syumai/phpwasm2go/p149.Fn20807
func Fn20807(*base.Module, int32)

//go:linkname Fn20817 github.com/syumai/phpwasm2go/p103.Fn20817
func Fn20817(*base.Module, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21970 github.com/syumai/phpwasm2go/p151.Fn21970
func Fn21970(*base.Module, int32) int32

//go:linkname Fn21972 github.com/syumai/phpwasm2go/p94.Fn21972
func Fn21972(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22550 github.com/syumai/phpwasm2go/p140.Fn22550
func Fn22550(*base.Module, int32, int32)

//go:linkname Fn22553 github.com/syumai/phpwasm2go/p123.Fn22553
func Fn22553(*base.Module, int32)

//go:linkname Fn22581 github.com/syumai/phpwasm2go/p144.Fn22581
func Fn22581(*base.Module, int32)

//go:linkname Fn22583 github.com/syumai/phpwasm2go/p57.Fn22583
func Fn22583(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22586 github.com/syumai/phpwasm2go/p119.Fn22586
func Fn22586(*base.Module, int32, int32) int32

//go:linkname Fn22610 github.com/syumai/phpwasm2go/p70.Fn22610
func Fn22610(*base.Module, int32) int32

//go:linkname Fn22770 github.com/syumai/phpwasm2go/p148.Fn22770
func Fn22770(*base.Module, int32)

//go:linkname Fn22771 github.com/syumai/phpwasm2go/p149.Fn22771
func Fn22771(*base.Module, int32, int32) int32

//go:linkname Fn22775 github.com/syumai/phpwasm2go/p144.Fn22775
func Fn22775(*base.Module, int32, int32, int32) int32

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn22789 github.com/syumai/phpwasm2go/p151.Fn22789
func Fn22789(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22808 github.com/syumai/phpwasm2go/p130.Fn22808
func Fn22808(*base.Module, int32, int32, int32)

//go:linkname Fn22814 github.com/syumai/phpwasm2go/p138.Fn22814
func Fn22814(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22825 github.com/syumai/phpwasm2go/p5.Fn22825
func Fn22825(*base.Module, int32, int32) int32

//go:linkname Fn22873 github.com/syumai/phpwasm2go/p140.Fn22873
func Fn22873(*base.Module, int32)

//go:linkname Fn22939 github.com/syumai/phpwasm2go/p133.Fn22939
func Fn22939(*base.Module, int32, int32) int32

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p76.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32)

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p140.Fn23162
func Fn23162(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p150.Fn23281
func Fn23281(*base.Module, int32, int32, int32)

//go:linkname Fn23285 github.com/syumai/phpwasm2go/p146.Fn23285
func Fn23285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23286 github.com/syumai/phpwasm2go/p146.Fn23286
func Fn23286(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23290 github.com/syumai/phpwasm2go/p151.Fn23290
func Fn23290(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23292 github.com/syumai/phpwasm2go/p151.Fn23292
func Fn23292(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23314 github.com/syumai/phpwasm2go/p53.Fn23314
func Fn23314(*base.Module, int32, int64, int32) int32

//go:linkname Fn23451 github.com/syumai/phpwasm2go/p144.Fn23451
func Fn23451(*base.Module, int32, int32) float64

//go:linkname Fn23873 github.com/syumai/phpwasm2go/p126.Fn23873
func Fn23873(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23875 github.com/syumai/phpwasm2go/p145.Fn23875
func Fn23875(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24533 github.com/syumai/phpwasm2go/p80.Fn24533
func Fn24533(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25619 github.com/syumai/phpwasm2go/p150.Fn25619
func Fn25619(*base.Module, int32, int32) float64

//go:linkname Fn25640 github.com/syumai/phpwasm2go/p136.Fn25640
func Fn25640(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn25641 github.com/syumai/phpwasm2go/p151.Fn25641
func Fn25641(*base.Module, int32) int32

//go:linkname Fn26035 github.com/syumai/phpwasm2go/p147.Fn26035
func Fn26035(*base.Module, int32) int32

//go:linkname Fn26086 github.com/syumai/phpwasm2go/p146.Fn26086
func Fn26086(*base.Module, int32, int64, int32) int64

//go:linkname Fn26093 github.com/syumai/phpwasm2go/p151.Fn26093
func Fn26093(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26171 github.com/syumai/phpwasm2go/p37.Fn26171
func Fn26171(*base.Module, int32, int32) int32

//go:linkname Fn26183 github.com/syumai/phpwasm2go/p40.Fn26183
func Fn26183(*base.Module, float64, int32) int32

//go:linkname Fn26185 github.com/syumai/phpwasm2go/p135.Fn26185
func Fn26185(*base.Module, float64) float64

//go:linkname Fn26208 github.com/syumai/phpwasm2go/p134.Fn26208
func Fn26208(*base.Module, float64) float64

//go:linkname Fn26209 github.com/syumai/phpwasm2go/p115.Fn26209
func Fn26209(*base.Module, float64, float64, int32) float64

//go:linkname Fn26233 github.com/syumai/phpwasm2go/p149.Fn26233
func Fn26233(*base.Module, int32) int32

//go:linkname Fn26234 github.com/syumai/phpwasm2go/p125.Fn26234
func Fn26234(*base.Module, int32, int32, int32) int32

//go:linkname Fn26245 github.com/syumai/phpwasm2go/p139.Fn26245
func Fn26245(*base.Module, int32, int64, int32) int32

//go:linkname Fn26254 github.com/syumai/phpwasm2go/p45.Fn26254
func Fn26254(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p149.Fn26275
func Fn26275(*base.Module, int32, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p33.Fn26300
func Fn26300(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26319 github.com/syumai/phpwasm2go/p143.Fn26319
func Fn26319(*base.Module, int32, int64, int64, int64, int64)
