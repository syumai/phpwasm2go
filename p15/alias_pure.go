//go:build !amd64 && (!arm64 || go1.27)

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn84 github.com/syumai/phpwasm2go/p137.Fn84
func Fn84(*base.Module, int32, int32, int32, int32)

//go:linkname Fn85 github.com/syumai/phpwasm2go/p131.Fn85
func Fn85(*base.Module, int32, int32)

//go:linkname Fn87 github.com/syumai/phpwasm2go/p133.Fn87
func Fn87(*base.Module, int32)

//go:linkname Fn88 github.com/syumai/phpwasm2go/p137.Fn88
func Fn88(*base.Module, int32, int32)

//go:linkname Fn108 github.com/syumai/phpwasm2go/p131.Fn108
func Fn108(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/phpwasm2go/p41.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn332 github.com/syumai/phpwasm2go/p101.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn342 github.com/syumai/phpwasm2go/p135.Fn342
func Fn342(*base.Module, int32, int32) int32

//go:linkname Fn417 github.com/syumai/phpwasm2go/p134.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn418 github.com/syumai/phpwasm2go/p134.Fn418
func Fn418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn420 github.com/syumai/phpwasm2go/p75.Fn420
func Fn420(*base.Module, int32) int32

//go:linkname Fn422 github.com/syumai/phpwasm2go/p134.Fn422
func Fn422(*base.Module, int32, int32, float64, int32)

//go:linkname Fn524 github.com/syumai/phpwasm2go/p63.Fn524
func Fn524(*base.Module, int32, int32, int32) int32

//go:linkname Fn556 github.com/syumai/phpwasm2go/p138.Fn556
func Fn556(*base.Module, int32) int32

//go:linkname Fn565 github.com/syumai/phpwasm2go/p131.Fn565
func Fn565(*base.Module, int32, int32, int32)

//go:linkname Fn574 github.com/syumai/phpwasm2go/p137.Fn574
func Fn574(*base.Module, int32)

//go:linkname Fn595 github.com/syumai/phpwasm2go/p130.Fn595
func Fn595(*base.Module, int32) int32

//go:linkname Fn596 github.com/syumai/phpwasm2go/p136.Fn596
func Fn596(*base.Module, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p135.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn598 github.com/syumai/phpwasm2go/p135.Fn598
func Fn598(*base.Module, int32) int32

//go:linkname Fn599 github.com/syumai/phpwasm2go/p136.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn600 github.com/syumai/phpwasm2go/p130.Fn600
func Fn600(*base.Module, int32, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p133.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p128.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn603 github.com/syumai/phpwasm2go/p132.Fn603
func Fn603(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p137.Fn604
func Fn604(*base.Module, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p89.Fn605
func Fn605(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p118.Fn606
func Fn606(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn608 github.com/syumai/phpwasm2go/p48.Fn608
func Fn608(*base.Module, int32, int32) int32

//go:linkname Fn609 github.com/syumai/phpwasm2go/p136.Fn609
func Fn609(*base.Module, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p132.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn611 github.com/syumai/phpwasm2go/p126.Fn611
func Fn611(*base.Module, int32, int32, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p128.Fn612
func Fn612(*base.Module, int32) int32

//go:linkname Fn614 github.com/syumai/phpwasm2go/p132.Fn614
func Fn614(*base.Module, int32, int32) int32

//go:linkname Fn615 github.com/syumai/phpwasm2go/p135.Fn615
func Fn615(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p87.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn645 github.com/syumai/phpwasm2go/p10.Fn645
func Fn645(*base.Module, int32, int32) int32

//go:linkname Fn649 github.com/syumai/phpwasm2go/p90.Fn649
func Fn649(*base.Module, int32, int32, int32) int32

//go:linkname Fn650 github.com/syumai/phpwasm2go/p104.Fn650
func Fn650(*base.Module, int32, int32)

//go:linkname Fn658 github.com/syumai/phpwasm2go/p122.Fn658
func Fn658(*base.Module, int32, int32) int32

//go:linkname Fn659 github.com/syumai/phpwasm2go/p80.Fn659
func Fn659(*base.Module, int32)

//go:linkname Fn672 github.com/syumai/phpwasm2go/p3.Fn672
func Fn672(*base.Module, int32, int32) int32

//go:linkname Fn766 github.com/syumai/phpwasm2go/p93.Fn766
func Fn766(*base.Module, int32) int32

//go:linkname Fn767 github.com/syumai/phpwasm2go/p51.Fn767
func Fn767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn768 github.com/syumai/phpwasm2go/p101.Fn768
func Fn768(*base.Module, int32, int32, int32, int32)

//go:linkname Fn781 github.com/syumai/phpwasm2go/p137.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p132.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p132.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn786 github.com/syumai/phpwasm2go/p129.Fn786
func Fn786(*base.Module, int32, int32)

//go:linkname Fn790 github.com/syumai/phpwasm2go/p32.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p55.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p93.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn836 github.com/syumai/phpwasm2go/p132.Fn836
func Fn836(*base.Module, int32)

//go:linkname Fn903 github.com/syumai/phpwasm2go/p137.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1376 github.com/syumai/phpwasm2go/p82.Fn1376
func Fn1376(*base.Module)

//go:linkname Fn1377 github.com/syumai/phpwasm2go/p116.Fn1377
func Fn1377(*base.Module)

//go:linkname Fn1378 github.com/syumai/phpwasm2go/p134.Fn1378
func Fn1378(*base.Module)

//go:linkname Fn1436 github.com/syumai/phpwasm2go/p137.Fn1436
func Fn1436(*base.Module)

//go:linkname Fn1440 github.com/syumai/phpwasm2go/p118.Fn1440
func Fn1440(*base.Module, int32, int32) int32

//go:linkname Fn1442 github.com/syumai/phpwasm2go/p138.Fn1442
func Fn1442(*base.Module, int32, int32) int32

//go:linkname Fn1448 github.com/syumai/phpwasm2go/p104.Fn1448
func Fn1448(*base.Module, int32, int32, int32) int32

//go:linkname Fn1457 github.com/syumai/phpwasm2go/p125.Fn1457
func Fn1457(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1467 github.com/syumai/phpwasm2go/p129.Fn1467
func Fn1467(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3223 github.com/syumai/phpwasm2go/p123.Fn3223
func Fn3223(*base.Module, int32, int32, int32)

//go:linkname Fn3226 github.com/syumai/phpwasm2go/p50.Fn3226
func Fn3226(*base.Module, int32, int32, int32) int32

//go:linkname Fn3260 github.com/syumai/phpwasm2go/p76.Fn3260
func Fn3260(*base.Module, int32, int32, int32) int32

//go:linkname Fn3267 github.com/syumai/phpwasm2go/p125.Fn3267
func Fn3267(*base.Module, int32, int32) int32

//go:linkname Fn3280 github.com/syumai/phpwasm2go/p135.Fn3280
func Fn3280(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3292 github.com/syumai/phpwasm2go/p127.Fn3292
func Fn3292(*base.Module, int32, int32) int32

//go:linkname Fn3293 github.com/syumai/phpwasm2go/p123.Fn3293
func Fn3293(*base.Module, int32, int32)

//go:linkname Fn4399 github.com/syumai/phpwasm2go/p113.Fn4399
func Fn4399(*base.Module, int32, int32) int32

//go:linkname Fn4493 github.com/syumai/phpwasm2go/p126.Fn4493
func Fn4493(*base.Module, int32, int32)

//go:linkname Fn4496 github.com/syumai/phpwasm2go/p19.Fn4496
func Fn4496(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4505 github.com/syumai/phpwasm2go/p137.Fn4505
func Fn4505(*base.Module, int32)

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p136.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4543 github.com/syumai/phpwasm2go/p95.Fn4543
func Fn4543(*base.Module, int32, int32, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4567 github.com/syumai/phpwasm2go/p127.Fn4567
func Fn4567(*base.Module, int32)

//go:linkname Fn4570 github.com/syumai/phpwasm2go/p80.Fn4570
func Fn4570(*base.Module, int32)

//go:linkname Fn4595 github.com/syumai/phpwasm2go/p102.Fn4595
func Fn4595(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4619 github.com/syumai/phpwasm2go/p80.Fn4619
func Fn4619(*base.Module, int32, int32)

//go:linkname Fn4639 github.com/syumai/phpwasm2go/p138.Fn4639
func Fn4639(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4711 github.com/syumai/phpwasm2go/p93.Fn4711
func Fn4711(*base.Module, int32, int32) int32

//go:linkname Fn4723 github.com/syumai/phpwasm2go/p114.Fn4723
func Fn4723(*base.Module, int32) int32

//go:linkname Fn4746 github.com/syumai/phpwasm2go/p58.Fn4746
func Fn4746(*base.Module, int32, int32, int32) int32

//go:linkname Fn4747 github.com/syumai/phpwasm2go/p132.Fn4747
func Fn4747(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4804 github.com/syumai/phpwasm2go/p113.Fn4804
func Fn4804(*base.Module, int32, int32) int32

//go:linkname Fn4806 github.com/syumai/phpwasm2go/p118.Fn4806
func Fn4806(*base.Module, int32, int32) int32

//go:linkname Fn4807 github.com/syumai/phpwasm2go/p134.Fn4807
func Fn4807(*base.Module, int32, int32) int32

//go:linkname Fn4822 github.com/syumai/phpwasm2go/p131.Fn4822
func Fn4822(*base.Module, int32, int32, int32)

//go:linkname Fn4835 github.com/syumai/phpwasm2go/p96.Fn4835
func Fn4835(*base.Module, int32, int32, int32) int32

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p137.Fn4980
func Fn4980(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5005 github.com/syumai/phpwasm2go/p127.Fn5005
func Fn5005(*base.Module) int32

//go:linkname Fn5026 github.com/syumai/phpwasm2go/p128.Fn5026
func Fn5026(*base.Module, int32)

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p137.Fn5037
func Fn5037(*base.Module, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p92.Fn5039
func Fn5039(*base.Module, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p132.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5041 github.com/syumai/phpwasm2go/p131.Fn5041
func Fn5041(*base.Module, int32, int32) int32

//go:linkname Fn5051 github.com/syumai/phpwasm2go/p138.Fn5051
func Fn5051(*base.Module, int32, int32)

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15495 github.com/syumai/phpwasm2go/p136.Fn15495
func Fn15495(*base.Module, int32)

//go:linkname Fn15508 github.com/syumai/phpwasm2go/p138.Fn15508
func Fn15508(*base.Module, int32)

//go:linkname Fn15514 github.com/syumai/phpwasm2go/p128.Fn15514
func Fn15514(*base.Module, int32, int32)

//go:linkname Fn15545 github.com/syumai/phpwasm2go/p135.Fn15545
func Fn15545(*base.Module, int32, int32, int32) int32

//go:linkname Fn15553 github.com/syumai/phpwasm2go/p129.Fn15553
func Fn15553(*base.Module, int32, int32)

//go:linkname Fn15562 github.com/syumai/phpwasm2go/p113.Fn15562
func Fn15562(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15565 github.com/syumai/phpwasm2go/p132.Fn15565
func Fn15565(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15589 github.com/syumai/phpwasm2go/p94.Fn15589
func Fn15589(*base.Module, int32, int32, int32) int32

//go:linkname Fn15595 github.com/syumai/phpwasm2go/p137.Fn15595
func Fn15595(*base.Module, int32, int32, int32) int32

//go:linkname Fn15601 github.com/syumai/phpwasm2go/p137.Fn15601
func Fn15601(*base.Module, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15615 github.com/syumai/phpwasm2go/p125.Fn15615
func Fn15615(*base.Module, int32, int32) int32

//go:linkname Fn15637 github.com/syumai/phpwasm2go/p94.Fn15637
func Fn15637(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15646 github.com/syumai/phpwasm2go/p131.Fn15646
func Fn15646(*base.Module, int32, int32)

//go:linkname Fn15745 github.com/syumai/phpwasm2go/p132.Fn15745
func Fn15745(*base.Module, int32, int32, int32) int32

//go:linkname Fn15747 github.com/syumai/phpwasm2go/p131.Fn15747
func Fn15747(*base.Module, int32) int32

//go:linkname Fn15752 github.com/syumai/phpwasm2go/p125.Fn15752
func Fn15752(*base.Module, int32, int32, int32)

//go:linkname Fn15818 github.com/syumai/phpwasm2go/p129.Fn15818
func Fn15818(*base.Module, int32)

//go:linkname Fn15835 github.com/syumai/phpwasm2go/p138.Fn15835
func Fn15835(*base.Module, int32, int32, int32) int32

//go:linkname Fn15839 github.com/syumai/phpwasm2go/p127.Fn15839
func Fn15839(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15841 github.com/syumai/phpwasm2go/p129.Fn15841
func Fn15841(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15856 github.com/syumai/phpwasm2go/p4.Fn15856
func Fn15856(*base.Module, int32, int32, int32) int32

//go:linkname Fn15880 github.com/syumai/phpwasm2go/p138.Fn15880
func Fn15880(*base.Module, int32) int32

//go:linkname Fn15884 github.com/syumai/phpwasm2go/p90.Fn15884
func Fn15884(*base.Module, int32, int32, int32) int32

//go:linkname Fn15907 github.com/syumai/phpwasm2go/p114.Fn15907
func Fn15907(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15940 github.com/syumai/phpwasm2go/p4.Fn15940
func Fn15940(*base.Module, int32) int32

//go:linkname Fn15943 github.com/syumai/phpwasm2go/p137.Fn15943
func Fn15943(*base.Module, int32, int32) int32

//go:linkname Fn15965 github.com/syumai/phpwasm2go/p4.Fn15965
func Fn15965(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15975 github.com/syumai/phpwasm2go/p138.Fn15975
func Fn15975(*base.Module, int32)

//go:linkname Fn16006 github.com/syumai/phpwasm2go/p135.Fn16006
func Fn16006(*base.Module, int32)

//go:linkname Fn16681 github.com/syumai/phpwasm2go/p82.Fn16681
func Fn16681(*base.Module, int32, int32) int32

//go:linkname Fn16848 github.com/syumai/phpwasm2go/p116.Fn16848
func Fn16848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16856 github.com/syumai/phpwasm2go/p135.Fn16856
func Fn16856(*base.Module, int32, int32, int32) int32

//go:linkname Fn16857 github.com/syumai/phpwasm2go/p128.Fn16857
func Fn16857(*base.Module, int32, int32, int32) float64

//go:linkname Fn16859 github.com/syumai/phpwasm2go/p55.Fn16859
func Fn16859(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16861 github.com/syumai/phpwasm2go/p88.Fn16861
func Fn16861(*base.Module, int32, int32, int32)

//go:linkname Fn16901 github.com/syumai/phpwasm2go/p123.Fn16901
func Fn16901(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16904 github.com/syumai/phpwasm2go/p122.Fn16904
func Fn16904(*base.Module, int32, int32, int32)

//go:linkname Fn16917 github.com/syumai/phpwasm2go/p136.Fn16917
func Fn16917(*base.Module, int32) int32

//go:linkname Fn16995 github.com/syumai/phpwasm2go/p137.Fn16995
func Fn16995(*base.Module, int32, int32) int32

//go:linkname Fn16996 github.com/syumai/phpwasm2go/p92.Fn16996
func Fn16996(*base.Module, int32, int32) int32

//go:linkname Fn17001 github.com/syumai/phpwasm2go/p126.Fn17001
func Fn17001(*base.Module, int32, int32, int32)

//go:linkname Fn17002 github.com/syumai/phpwasm2go/p128.Fn17002
func Fn17002(*base.Module, int32, int32)

//go:linkname Fn17004 github.com/syumai/phpwasm2go/p130.Fn17004
func Fn17004(*base.Module, int32) int32

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p120.Fn17011
func Fn17011(*base.Module, int32, int32, int32) int32

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p134.Fn17013
func Fn17013(*base.Module, int32, int32, int32) int32

//go:linkname Fn17015 github.com/syumai/phpwasm2go/p137.Fn17015
func Fn17015(*base.Module, int32, int32)

//go:linkname Fn17118 github.com/syumai/phpwasm2go/p127.Fn17118
func Fn17118(*base.Module, int32, float64)

//go:linkname Fn17168 github.com/syumai/phpwasm2go/p138.Fn17168
func Fn17168(*base.Module, int32, int32) int32

//go:linkname Fn17173 github.com/syumai/phpwasm2go/p131.Fn17173
func Fn17173(*base.Module, int32, int32) int32

//go:linkname Fn17203 github.com/syumai/phpwasm2go/p130.Fn17203
func Fn17203(*base.Module, int32) int32

//go:linkname Fn17206 github.com/syumai/phpwasm2go/p124.Fn17206
func Fn17206(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17209 github.com/syumai/phpwasm2go/p83.Fn17209
func Fn17209(*base.Module, int32, int32) int32

//go:linkname Fn17223 github.com/syumai/phpwasm2go/p106.Fn17223
func Fn17223(*base.Module, int32, int32, int32)

//go:linkname Fn17302 github.com/syumai/phpwasm2go/p17.Fn17302
func Fn17302(*base.Module, int32)

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p78.Fn17303
func Fn17303(*base.Module, int32, int32)

//go:linkname Fn17306 github.com/syumai/phpwasm2go/p109.Fn17306
func Fn17306(*base.Module, int32, int32, int32) int32

//go:linkname Fn17307 github.com/syumai/phpwasm2go/p121.Fn17307
func Fn17307(*base.Module, int32, int32, int32) int32

//go:linkname Fn17312 github.com/syumai/phpwasm2go/p138.Fn17312
func Fn17312(*base.Module, int32, int32, int32)

//go:linkname Fn17314 github.com/syumai/phpwasm2go/p134.Fn17314
func Fn17314(*base.Module, int32, int32, int32)

//go:linkname Fn17315 github.com/syumai/phpwasm2go/p132.Fn17315
func Fn17315(*base.Module, int32, int32, int32)

//go:linkname Fn17316 github.com/syumai/phpwasm2go/p99.Fn17316
func Fn17316(*base.Module, int32, int32, int32)

//go:linkname Fn17319 github.com/syumai/phpwasm2go/p125.Fn17319
func Fn17319(*base.Module, int32, int32) int32

//go:linkname Fn17320 github.com/syumai/phpwasm2go/p109.Fn17320
func Fn17320(*base.Module, int32, int32, int32)

//go:linkname Fn17321 github.com/syumai/phpwasm2go/p103.Fn17321
func Fn17321(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17324 github.com/syumai/phpwasm2go/p134.Fn17324
func Fn17324(*base.Module, int32, int32)

//go:linkname Fn17326 github.com/syumai/phpwasm2go/p114.Fn17326
func Fn17326(*base.Module, int32, int32) int32

//go:linkname Fn17327 github.com/syumai/phpwasm2go/p75.Fn17327
func Fn17327(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17332 github.com/syumai/phpwasm2go/p84.Fn17332
func Fn17332(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17337 github.com/syumai/phpwasm2go/p109.Fn17337
func Fn17337(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17341 github.com/syumai/phpwasm2go/p122.Fn17341
func Fn17341(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17352 github.com/syumai/phpwasm2go/p126.Fn17352
func Fn17352(*base.Module, int32)

//go:linkname Fn17353 github.com/syumai/phpwasm2go/p116.Fn17353
func Fn17353(*base.Module, int32)

//go:linkname Fn17362 github.com/syumai/phpwasm2go/p109.Fn17362
func Fn17362(*base.Module, int32, int32, int32)

//go:linkname Fn17415 github.com/syumai/phpwasm2go/p38.Fn17415
func Fn17415(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17418 github.com/syumai/phpwasm2go/p110.Fn17418
func Fn17418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17419 github.com/syumai/phpwasm2go/p131.Fn17419
func Fn17419(*base.Module, int32, int32) int32

//go:linkname Fn17430 github.com/syumai/phpwasm2go/p69.Fn17430
func Fn17430(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17447 github.com/syumai/phpwasm2go/p126.Fn17447
func Fn17447(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17457 github.com/syumai/phpwasm2go/p134.Fn17457
func Fn17457(*base.Module, int32, int32, int32)

//go:linkname Fn17458 github.com/syumai/phpwasm2go/p135.Fn17458
func Fn17458(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17701 github.com/syumai/phpwasm2go/p138.Fn17701
func Fn17701(*base.Module, int32, int32, int32)

//go:linkname Fn23451 github.com/syumai/phpwasm2go/p138.Fn23451
func Fn23451(*base.Module)

//go:linkname Fn23505 github.com/syumai/phpwasm2go/p137.Fn23505
func Fn23505(*base.Module, int32, int32)

//go:linkname Fn23507 github.com/syumai/phpwasm2go/p90.Fn23507
func Fn23507(*base.Module, int32) int32

//go:linkname Fn23524 github.com/syumai/phpwasm2go/p137.Fn23524
func Fn23524(*base.Module, int32) int32

//go:linkname Fn23525 github.com/syumai/phpwasm2go/p138.Fn23525
func Fn23525(*base.Module, int32, int64, int32) int32

//go:linkname Fn23526 github.com/syumai/phpwasm2go/p137.Fn23526
func Fn23526(*base.Module, int32, int32) int32

//go:linkname Fn23528 github.com/syumai/phpwasm2go/p138.Fn23528
func Fn23528(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn23530 github.com/syumai/phpwasm2go/p138.Fn23530
func Fn23530(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23534 github.com/syumai/phpwasm2go/p117.Fn23534
func Fn23534(*base.Module, int32, int32, int32) int32

//go:linkname Fn23539 github.com/syumai/phpwasm2go/p86.Fn23539
func Fn23539(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23540 github.com/syumai/phpwasm2go/p138.Fn23540
func Fn23540(*base.Module)

//go:linkname Fn23607 github.com/syumai/phpwasm2go/p137.Fn23607
func Fn23607(*base.Module, int32) int32

//go:linkname Fn23610 github.com/syumai/phpwasm2go/p72.Fn23610
func Fn23610(*base.Module, int32, int32) int32

//go:linkname Fn23650 github.com/syumai/phpwasm2go/p113.Fn23650
func Fn23650(*base.Module, int32, int32) int32

//go:linkname Fn23659 github.com/syumai/phpwasm2go/p132.Fn23659
func Fn23659(*base.Module, int32) int32

//go:linkname Fn23671 github.com/syumai/phpwasm2go/p137.Fn23671
func Fn23671(*base.Module, int32, int32, int32)

//go:linkname Fn23678 github.com/syumai/phpwasm2go/p119.Fn23678
func Fn23678(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23694 github.com/syumai/phpwasm2go/p82.Fn23694
func Fn23694(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23696 github.com/syumai/phpwasm2go/p138.Fn23696
func Fn23696(*base.Module, int32, int32, int32) int32

//go:linkname Fn23698 github.com/syumai/phpwasm2go/p138.Fn23698
func Fn23698(*base.Module, int32, int32)

//go:linkname Fn23699 github.com/syumai/phpwasm2go/p110.Fn23699
func Fn23699(*base.Module, int32, int32, int32) int32

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23701 github.com/syumai/phpwasm2go/p136.Fn23701
func Fn23701(*base.Module, int32, int32, int32) int32

//go:linkname Fn23704 github.com/syumai/phpwasm2go/p137.Fn23704
func Fn23704(*base.Module, int32, int32) int32

//go:linkname Fn23705 github.com/syumai/phpwasm2go/p110.Fn23705
func Fn23705(*base.Module, int32, int32) int32

//go:linkname Fn23706 github.com/syumai/phpwasm2go/p133.Fn23706
func Fn23706(*base.Module, int32, int32) int32

//go:linkname Fn23707 github.com/syumai/phpwasm2go/p110.Fn23707
func Fn23707(*base.Module, int32, int32) int32

//go:linkname Fn23708 github.com/syumai/phpwasm2go/p124.Fn23708
func Fn23708(*base.Module, int32, int32) int32

//go:linkname Fn23709 github.com/syumai/phpwasm2go/p137.Fn23709
func Fn23709(*base.Module, int32) int32

//go:linkname Fn23711 github.com/syumai/phpwasm2go/p136.Fn23711
func Fn23711(*base.Module, int32, int32, int32)

//go:linkname Fn23712 github.com/syumai/phpwasm2go/p102.Fn23712
func Fn23712(*base.Module, int32, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23715 github.com/syumai/phpwasm2go/p131.Fn23715
func Fn23715(*base.Module, int32, int32, int32) int32

//go:linkname Fn23717 github.com/syumai/phpwasm2go/p136.Fn23717
func Fn23717(*base.Module, int32, int32) int32

//go:linkname Fn23720 github.com/syumai/phpwasm2go/p123.Fn23720
func Fn23720(*base.Module, int32, int32) int32

//go:linkname Fn23725 github.com/syumai/phpwasm2go/p29.Fn23725
func Fn23725(*base.Module, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)

//go:linkname Fn23728 github.com/syumai/phpwasm2go/p73.Fn23728
func Fn23728(*base.Module, int32, int32) int32

//go:linkname Fn23729 github.com/syumai/phpwasm2go/p61.Fn23729
func Fn23729(*base.Module, int32, int32)

//go:linkname Fn23971 github.com/syumai/phpwasm2go/p133.Fn23971
func Fn23971(*base.Module, int32, int32, int32) int32
