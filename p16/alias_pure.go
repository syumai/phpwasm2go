//go:build !amd64 && (!arm64 || go1.27)

package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn524 github.com/syumai/phpwasm2go/p131.Fn524
func Fn524(*base.Module, int32, int32, int32) int32

//go:linkname Fn556 github.com/syumai/phpwasm2go/p143.Fn556
func Fn556(*base.Module, int32) int32

//go:linkname Fn595 github.com/syumai/phpwasm2go/p135.Fn595
func Fn595(*base.Module, int32) int32

//go:linkname Fn596 github.com/syumai/phpwasm2go/p140.Fn596
func Fn596(*base.Module, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p139.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn598 github.com/syumai/phpwasm2go/p139.Fn598
func Fn598(*base.Module, int32) int32

//go:linkname Fn599 github.com/syumai/phpwasm2go/p141.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn600 github.com/syumai/phpwasm2go/p134.Fn600
func Fn600(*base.Module, int32, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p137.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p132.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn603 github.com/syumai/phpwasm2go/p136.Fn603
func Fn603(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p141.Fn604
func Fn604(*base.Module, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p108.Fn605
func Fn605(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p122.Fn606
func Fn606(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn608 github.com/syumai/phpwasm2go/p92.Fn608
func Fn608(*base.Module, int32, int32) int32

//go:linkname Fn609 github.com/syumai/phpwasm2go/p141.Fn609
func Fn609(*base.Module, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p136.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn611 github.com/syumai/phpwasm2go/p131.Fn611
func Fn611(*base.Module, int32, int32, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p142.Fn612
func Fn612(*base.Module, int32) int32

//go:linkname Fn614 github.com/syumai/phpwasm2go/p137.Fn614
func Fn614(*base.Module, int32, int32) int32

//go:linkname Fn615 github.com/syumai/phpwasm2go/p140.Fn615
func Fn615(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p89.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn645 github.com/syumai/phpwasm2go/p135.Fn645
func Fn645(*base.Module, int32, int32) int32

//go:linkname Fn649 github.com/syumai/phpwasm2go/p92.Fn649
func Fn649(*base.Module, int32, int32, int32) int32

//go:linkname Fn650 github.com/syumai/phpwasm2go/p107.Fn650
func Fn650(*base.Module, int32, int32)

//go:linkname Fn658 github.com/syumai/phpwasm2go/p126.Fn658
func Fn658(*base.Module, int32, int32) int32

//go:linkname Fn659 github.com/syumai/phpwasm2go/p82.Fn659
func Fn659(*base.Module, int32)

//go:linkname Fn672 github.com/syumai/phpwasm2go/p3.Fn672
func Fn672(*base.Module, int32, int32) int32

//go:linkname Fn4507 github.com/syumai/phpwasm2go/p141.Fn4507
func Fn4507(*base.Module, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4725 github.com/syumai/phpwasm2go/p114.Fn4725
func Fn4725(*base.Module, int32) int32

//go:linkname Fn4748 github.com/syumai/phpwasm2go/p60.Fn4748
func Fn4748(*base.Module, int32, int32, int32) int32

//go:linkname Fn4806 github.com/syumai/phpwasm2go/p117.Fn4806
func Fn4806(*base.Module, int32, int32) int32

//go:linkname Fn4808 github.com/syumai/phpwasm2go/p121.Fn4808
func Fn4808(*base.Module, int32, int32) int32

//go:linkname Fn4809 github.com/syumai/phpwasm2go/p139.Fn4809
func Fn4809(*base.Module, int32, int32) int32

//go:linkname Fn4837 github.com/syumai/phpwasm2go/p99.Fn4837
func Fn4837(*base.Module, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5007 github.com/syumai/phpwasm2go/p131.Fn5007
func Fn5007(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5869 github.com/syumai/phpwasm2go/p66.Fn5869
func Fn5869(*base.Module, int32, int32, int32) int32

//go:linkname Fn5870 github.com/syumai/phpwasm2go/p136.Fn5870
func Fn5870(*base.Module, int32, int32, int32)

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p129.Fn5872
func Fn5872(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5873 github.com/syumai/phpwasm2go/p95.Fn5873
func Fn5873(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5879 github.com/syumai/phpwasm2go/p134.Fn5879
func Fn5879(*base.Module, int32, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p55.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5889 github.com/syumai/phpwasm2go/p124.Fn5889
func Fn5889(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p128.Fn5898
func Fn5898(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5914 github.com/syumai/phpwasm2go/p130.Fn5914
func Fn5914(*base.Module, int32, int32) int32

//go:linkname Fn5924 github.com/syumai/phpwasm2go/p119.Fn5924
func Fn5924(*base.Module, int32, int32) int32

//go:linkname Fn5925 github.com/syumai/phpwasm2go/p45.Fn5925
func Fn5925(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5926 github.com/syumai/phpwasm2go/p120.Fn5926
func Fn5926(*base.Module, int32, int32) int32

//go:linkname Fn5931 github.com/syumai/phpwasm2go/p131.Fn5931
func Fn5931(*base.Module, int32) int32

//go:linkname Fn5972 github.com/syumai/phpwasm2go/p140.Fn5972
func Fn5972(*base.Module, int32)

//go:linkname Fn5975 github.com/syumai/phpwasm2go/p102.Fn5975
func Fn5975(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5988 github.com/syumai/phpwasm2go/p128.Fn5988
func Fn5988(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5992 github.com/syumai/phpwasm2go/p122.Fn5992
func Fn5992(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5997 github.com/syumai/phpwasm2go/p137.Fn5997
func Fn5997(*base.Module, int32) int32

//go:linkname Fn6001 github.com/syumai/phpwasm2go/p132.Fn6001
func Fn6001(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6004 github.com/syumai/phpwasm2go/p134.Fn6004
func Fn6004(*base.Module, int32) int32

//go:linkname Fn6009 github.com/syumai/phpwasm2go/p125.Fn6009
func Fn6009(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6010 github.com/syumai/phpwasm2go/p126.Fn6010
func Fn6010(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6051 github.com/syumai/phpwasm2go/p139.Fn6051
func Fn6051(*base.Module, int32, int32) int32

//go:linkname Fn6267 github.com/syumai/phpwasm2go/p142.Fn6267
func Fn6267(*base.Module, int32) int32

//go:linkname Fn6447 github.com/syumai/phpwasm2go/p123.Fn6447
func Fn6447(*base.Module, int32)

//go:linkname Fn6449 github.com/syumai/phpwasm2go/p89.Fn6449
func Fn6449(*base.Module, int32) int32

//go:linkname Fn6467 github.com/syumai/phpwasm2go/p143.Fn6467
func Fn6467(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6468 github.com/syumai/phpwasm2go/p106.Fn6468
func Fn6468(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6475 github.com/syumai/phpwasm2go/p70.Fn6475
func Fn6475(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6476 github.com/syumai/phpwasm2go/p104.Fn6476
func Fn6476(*base.Module, int32, int32, int32) int32

//go:linkname Fn6479 github.com/syumai/phpwasm2go/p104.Fn6479
func Fn6479(*base.Module, int32, int32, int32) int32

//go:linkname Fn6482 github.com/syumai/phpwasm2go/p99.Fn6482
func Fn6482(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6484 github.com/syumai/phpwasm2go/p92.Fn6484
func Fn6484(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6499 github.com/syumai/phpwasm2go/p137.Fn6499
func Fn6499(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6502 github.com/syumai/phpwasm2go/p141.Fn6502
func Fn6502(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6503 github.com/syumai/phpwasm2go/p143.Fn6503
func Fn6503(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6508 github.com/syumai/phpwasm2go/p120.Fn6508
func Fn6508(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6513 github.com/syumai/phpwasm2go/p137.Fn6513
func Fn6513(*base.Module, int32)

//go:linkname Fn6929 github.com/syumai/phpwasm2go/p41.Fn6929
func Fn6929(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6930 github.com/syumai/phpwasm2go/p41.Fn6930
func Fn6930(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17099 github.com/syumai/phpwasm2go/p132.Fn17099
func Fn17099(*base.Module, int32, int32)

//go:linkname Fn17117 github.com/syumai/phpwasm2go/p78.Fn17117
func Fn17117(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17151 github.com/syumai/phpwasm2go/p143.Fn17151
func Fn17151(*base.Module, int32, int32) int32

//go:linkname Fn17152 github.com/syumai/phpwasm2go/p143.Fn17152
func Fn17152(*base.Module, int32, int32) int32

//go:linkname Fn17173 github.com/syumai/phpwasm2go/p81.Fn17173
func Fn17173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17189 github.com/syumai/phpwasm2go/p72.Fn17189
func Fn17189(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17198 github.com/syumai/phpwasm2go/p143.Fn17198
func Fn17198(*base.Module, int32, int32) int32

//go:linkname Fn17199 github.com/syumai/phpwasm2go/p143.Fn17199
func Fn17199(*base.Module, int32, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p129.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p142.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17203 github.com/syumai/phpwasm2go/p136.Fn17203
func Fn17203(*base.Module, int32, int32) int32

//go:linkname Fn17209 github.com/syumai/phpwasm2go/p128.Fn17209
func Fn17209(*base.Module, int32, int32) int32

//go:linkname Fn17213 github.com/syumai/phpwasm2go/p134.Fn17213
func Fn17213(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17223 github.com/syumai/phpwasm2go/p142.Fn17223
func Fn17223(*base.Module, int32)

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p137.Fn17228
func Fn17228(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17245 github.com/syumai/phpwasm2go/p135.Fn17245
func Fn17245(*base.Module, int32, int32) int32

//go:linkname Fn17301 github.com/syumai/phpwasm2go/p127.Fn17301
func Fn17301(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17308 github.com/syumai/phpwasm2go/p119.Fn17308
func Fn17308(*base.Module, int32, int32) int32

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p143.Fn17310
func Fn17310(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17317 github.com/syumai/phpwasm2go/p129.Fn17317
func Fn17317(*base.Module, int32)

//go:linkname Fn17328 github.com/syumai/phpwasm2go/p138.Fn17328
func Fn17328(*base.Module, int32, int32) int32

//go:linkname Fn17331 github.com/syumai/phpwasm2go/p138.Fn17331
func Fn17331(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17332 github.com/syumai/phpwasm2go/p135.Fn17332
func Fn17332(*base.Module, int32) int32

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32)

//go:linkname Fn17336 github.com/syumai/phpwasm2go/p103.Fn17336
func Fn17336(*base.Module, int32, int32, int32)

//go:linkname Fn17337 github.com/syumai/phpwasm2go/p129.Fn17337
func Fn17337(*base.Module, int32, int32, int32)

//go:linkname Fn17338 github.com/syumai/phpwasm2go/p128.Fn17338
func Fn17338(*base.Module, int32, int32, int32)

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p137.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17341 github.com/syumai/phpwasm2go/p118.Fn17341
func Fn17341(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17343 github.com/syumai/phpwasm2go/p134.Fn17343
func Fn17343(*base.Module, int32, int32)

//go:linkname Fn17519 github.com/syumai/phpwasm2go/p116.Fn17519
func Fn17519(*base.Module, int32, int32) int32

//go:linkname Fn17523 github.com/syumai/phpwasm2go/p138.Fn17523
func Fn17523(*base.Module, int32) int32

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p126.Fn17664
func Fn17664(*base.Module, int32) int32

//go:linkname Fn17668 github.com/syumai/phpwasm2go/p73.Fn17668
func Fn17668(*base.Module, int32) int32

//go:linkname Fn17708 github.com/syumai/phpwasm2go/p126.Fn17708
func Fn17708(*base.Module, int32) int32

//go:linkname Fn17793 github.com/syumai/phpwasm2go/p141.Fn17793
func Fn17793(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18225 github.com/syumai/phpwasm2go/p117.Fn18225
func Fn18225(*base.Module, int32, int32) int32

//go:linkname Fn18272 github.com/syumai/phpwasm2go/p138.Fn18272
func Fn18272(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18410 github.com/syumai/phpwasm2go/p127.Fn18410
func Fn18410(*base.Module, int32, int32, int32) int32

//go:linkname Fn18713 github.com/syumai/phpwasm2go/p85.Fn18713
func Fn18713(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20016 github.com/syumai/phpwasm2go/p137.Fn20016
func Fn20016(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21314 github.com/syumai/phpwasm2go/p61.Fn21314
func Fn21314(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21315 github.com/syumai/phpwasm2go/p63.Fn21315
func Fn21315(*base.Module, int32, int32) int32

//go:linkname Fn21316 github.com/syumai/phpwasm2go/p89.Fn21316
func Fn21316(*base.Module, int32, int32) int32

//go:linkname Fn21318 github.com/syumai/phpwasm2go/p94.Fn21318
func Fn21318(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21320 github.com/syumai/phpwasm2go/p98.Fn21320
func Fn21320(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21324 github.com/syumai/phpwasm2go/p110.Fn21324
func Fn21324(*base.Module, int32, int32, int32)

//go:linkname Fn21341 github.com/syumai/phpwasm2go/p139.Fn21341
func Fn21341(*base.Module, int32, int32, int32)

//go:linkname Fn21342 github.com/syumai/phpwasm2go/p77.Fn21342
func Fn21342(*base.Module, int32, int32, int32)

//go:linkname Fn21345 github.com/syumai/phpwasm2go/p134.Fn21345
func Fn21345(*base.Module, int32) int32

//go:linkname Fn21363 github.com/syumai/phpwasm2go/p137.Fn21363
func Fn21363(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21417 github.com/syumai/phpwasm2go/p122.Fn21417
func Fn21417(*base.Module, int32, int32, int32) int32

//go:linkname Fn21418 github.com/syumai/phpwasm2go/p128.Fn21418
func Fn21418(*base.Module, int32, int32, int32) int32

//go:linkname Fn21419 github.com/syumai/phpwasm2go/p126.Fn21419
func Fn21419(*base.Module, int32, int32) int32

//go:linkname Fn21420 github.com/syumai/phpwasm2go/p126.Fn21420
func Fn21420(*base.Module, int32)

//go:linkname Fn21435 github.com/syumai/phpwasm2go/p141.Fn21435
func Fn21435(*base.Module, int32) int32

//go:linkname Fn21441 github.com/syumai/phpwasm2go/p86.Fn21441
func Fn21441(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21442 github.com/syumai/phpwasm2go/p77.Fn21442
func Fn21442(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21518 github.com/syumai/phpwasm2go/p129.Fn21518
func Fn21518(*base.Module, int32, int32, int32) int32

//go:linkname Fn21521 github.com/syumai/phpwasm2go/p142.Fn21521
func Fn21521(*base.Module, int32, int32)

//go:linkname Fn21535 github.com/syumai/phpwasm2go/p27.Fn21535
func Fn21535(*base.Module, int32) int32

//go:linkname Fn24547 github.com/syumai/phpwasm2go/p113.Fn24547
func Fn24547(*base.Module, int32, int32) int32

//go:linkname Fn24565 github.com/syumai/phpwasm2go/p30.Fn24565
func Fn24565(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
