//go:build !amd64 && (!arm64 || go1.27)

package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn526 github.com/syumai/phpwasm2go/p131.Fn526
func Fn526(*base.Module, int32, int32, int32) int32

//go:linkname Fn558 github.com/syumai/phpwasm2go/p143.Fn558
func Fn558(*base.Module, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p135.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn598 github.com/syumai/phpwasm2go/p128.Fn598
func Fn598(*base.Module, int32) int32

//go:linkname Fn599 github.com/syumai/phpwasm2go/p139.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn600 github.com/syumai/phpwasm2go/p139.Fn600
func Fn600(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p141.Fn601
func Fn601(*base.Module, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p134.Fn602
func Fn602(*base.Module, int32, int32) int32

//go:linkname Fn603 github.com/syumai/phpwasm2go/p137.Fn603
func Fn603(*base.Module, int32, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p132.Fn604
func Fn604(*base.Module, int32, int32, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p136.Fn605
func Fn605(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p141.Fn606
func Fn606(*base.Module, int32) int32

//go:linkname Fn607 github.com/syumai/phpwasm2go/p108.Fn607
func Fn607(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn608 github.com/syumai/phpwasm2go/p122.Fn608
func Fn608(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p141.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn611 github.com/syumai/phpwasm2go/p141.Fn611
func Fn611(*base.Module, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p136.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn613 github.com/syumai/phpwasm2go/p131.Fn613
func Fn613(*base.Module, int32, int32, int32) int32

//go:linkname Fn614 github.com/syumai/phpwasm2go/p142.Fn614
func Fn614(*base.Module, int32) int32

//go:linkname Fn616 github.com/syumai/phpwasm2go/p137.Fn616
func Fn616(*base.Module, int32, int32) int32

//go:linkname Fn617 github.com/syumai/phpwasm2go/p131.Fn617
func Fn617(*base.Module, int32, int32) int32

//go:linkname Fn623 github.com/syumai/phpwasm2go/p89.Fn623
func Fn623(*base.Module, int32)

//go:linkname Fn647 github.com/syumai/phpwasm2go/p135.Fn647
func Fn647(*base.Module, int32, int32) int32

//go:linkname Fn651 github.com/syumai/phpwasm2go/p92.Fn651
func Fn651(*base.Module, int32, int32, int32) int32

//go:linkname Fn652 github.com/syumai/phpwasm2go/p107.Fn652
func Fn652(*base.Module, int32, int32)

//go:linkname Fn660 github.com/syumai/phpwasm2go/p126.Fn660
func Fn660(*base.Module, int32, int32) int32

//go:linkname Fn661 github.com/syumai/phpwasm2go/p82.Fn661
func Fn661(*base.Module, int32)

//go:linkname Fn674 github.com/syumai/phpwasm2go/p3.Fn674
func Fn674(*base.Module, int32, int32) int32

//go:linkname Fn4509 github.com/syumai/phpwasm2go/p141.Fn4509
func Fn4509(*base.Module, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4750 github.com/syumai/phpwasm2go/p60.Fn4750
func Fn4750(*base.Module, int32, int32, int32) int32

//go:linkname Fn4808 github.com/syumai/phpwasm2go/p117.Fn4808
func Fn4808(*base.Module, int32, int32) int32

//go:linkname Fn4810 github.com/syumai/phpwasm2go/p121.Fn4810
func Fn4810(*base.Module, int32, int32) int32

//go:linkname Fn4811 github.com/syumai/phpwasm2go/p138.Fn4811
func Fn4811(*base.Module, int32, int32) int32

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p99.Fn4839
func Fn4839(*base.Module, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5871 github.com/syumai/phpwasm2go/p66.Fn5871
func Fn5871(*base.Module, int32, int32, int32) int32

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p136.Fn5872
func Fn5872(*base.Module, int32, int32, int32)

//go:linkname Fn5874 github.com/syumai/phpwasm2go/p129.Fn5874
func Fn5874(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5875 github.com/syumai/phpwasm2go/p95.Fn5875
func Fn5875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p134.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5883 github.com/syumai/phpwasm2go/p55.Fn5883
func Fn5883(*base.Module, int32, int32, int32) int32

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p124.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5900 github.com/syumai/phpwasm2go/p128.Fn5900
func Fn5900(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5916 github.com/syumai/phpwasm2go/p130.Fn5916
func Fn5916(*base.Module, int32, int32) int32

//go:linkname Fn5926 github.com/syumai/phpwasm2go/p119.Fn5926
func Fn5926(*base.Module, int32, int32) int32

//go:linkname Fn5927 github.com/syumai/phpwasm2go/p45.Fn5927
func Fn5927(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5928 github.com/syumai/phpwasm2go/p120.Fn5928
func Fn5928(*base.Module, int32, int32) int32

//go:linkname Fn5933 github.com/syumai/phpwasm2go/p131.Fn5933
func Fn5933(*base.Module, int32) int32

//go:linkname Fn5974 github.com/syumai/phpwasm2go/p140.Fn5974
func Fn5974(*base.Module, int32)

//go:linkname Fn5977 github.com/syumai/phpwasm2go/p102.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5990 github.com/syumai/phpwasm2go/p128.Fn5990
func Fn5990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5994 github.com/syumai/phpwasm2go/p122.Fn5994
func Fn5994(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5999 github.com/syumai/phpwasm2go/p137.Fn5999
func Fn5999(*base.Module, int32) int32

//go:linkname Fn6003 github.com/syumai/phpwasm2go/p132.Fn6003
func Fn6003(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6006 github.com/syumai/phpwasm2go/p134.Fn6006
func Fn6006(*base.Module, int32) int32

//go:linkname Fn6011 github.com/syumai/phpwasm2go/p125.Fn6011
func Fn6011(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6012 github.com/syumai/phpwasm2go/p126.Fn6012
func Fn6012(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6053 github.com/syumai/phpwasm2go/p139.Fn6053
func Fn6053(*base.Module, int32, int32) int32

//go:linkname Fn6269 github.com/syumai/phpwasm2go/p142.Fn6269
func Fn6269(*base.Module, int32) int32

//go:linkname Fn6449 github.com/syumai/phpwasm2go/p123.Fn6449
func Fn6449(*base.Module, int32)

//go:linkname Fn6451 github.com/syumai/phpwasm2go/p89.Fn6451
func Fn6451(*base.Module, int32) int32

//go:linkname Fn6469 github.com/syumai/phpwasm2go/p143.Fn6469
func Fn6469(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6470 github.com/syumai/phpwasm2go/p106.Fn6470
func Fn6470(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6477 github.com/syumai/phpwasm2go/p70.Fn6477
func Fn6477(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6478 github.com/syumai/phpwasm2go/p104.Fn6478
func Fn6478(*base.Module, int32, int32, int32) int32

//go:linkname Fn6481 github.com/syumai/phpwasm2go/p104.Fn6481
func Fn6481(*base.Module, int32, int32, int32) int32

//go:linkname Fn6484 github.com/syumai/phpwasm2go/p99.Fn6484
func Fn6484(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6486 github.com/syumai/phpwasm2go/p92.Fn6486
func Fn6486(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6501 github.com/syumai/phpwasm2go/p137.Fn6501
func Fn6501(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6504 github.com/syumai/phpwasm2go/p141.Fn6504
func Fn6504(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6505 github.com/syumai/phpwasm2go/p143.Fn6505
func Fn6505(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6510 github.com/syumai/phpwasm2go/p120.Fn6510
func Fn6510(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6515 github.com/syumai/phpwasm2go/p137.Fn6515
func Fn6515(*base.Module, int32)

//go:linkname Fn6931 github.com/syumai/phpwasm2go/p41.Fn6931
func Fn6931(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6932 github.com/syumai/phpwasm2go/p41.Fn6932
func Fn6932(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17101 github.com/syumai/phpwasm2go/p132.Fn17101
func Fn17101(*base.Module, int32, int32)

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p78.Fn17119
func Fn17119(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17153 github.com/syumai/phpwasm2go/p143.Fn17153
func Fn17153(*base.Module, int32, int32) int32

//go:linkname Fn17154 github.com/syumai/phpwasm2go/p143.Fn17154
func Fn17154(*base.Module, int32, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p81.Fn17175
func Fn17175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17191 github.com/syumai/phpwasm2go/p72.Fn17191
func Fn17191(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p143.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17201 github.com/syumai/phpwasm2go/p143.Fn17201
func Fn17201(*base.Module, int32, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p129.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17204 github.com/syumai/phpwasm2go/p142.Fn17204
func Fn17204(*base.Module, int32, int32) int32

//go:linkname Fn17205 github.com/syumai/phpwasm2go/p136.Fn17205
func Fn17205(*base.Module, int32, int32) int32

//go:linkname Fn17211 github.com/syumai/phpwasm2go/p128.Fn17211
func Fn17211(*base.Module, int32, int32) int32

//go:linkname Fn17215 github.com/syumai/phpwasm2go/p134.Fn17215
func Fn17215(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17225 github.com/syumai/phpwasm2go/p142.Fn17225
func Fn17225(*base.Module, int32)

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17232 github.com/syumai/phpwasm2go/p137.Fn17232
func Fn17232(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17247 github.com/syumai/phpwasm2go/p135.Fn17247
func Fn17247(*base.Module, int32, int32) int32

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p127.Fn17303
func Fn17303(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p119.Fn17310
func Fn17310(*base.Module, int32, int32) int32

//go:linkname Fn17312 github.com/syumai/phpwasm2go/p143.Fn17312
func Fn17312(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17319 github.com/syumai/phpwasm2go/p129.Fn17319
func Fn17319(*base.Module, int32)

//go:linkname Fn17330 github.com/syumai/phpwasm2go/p138.Fn17330
func Fn17330(*base.Module, int32, int32) int32

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17334 github.com/syumai/phpwasm2go/p135.Fn17334
func Fn17334(*base.Module, int32) int32

//go:linkname Fn17335 github.com/syumai/phpwasm2go/p138.Fn17335
func Fn17335(*base.Module, int32)

//go:linkname Fn17338 github.com/syumai/phpwasm2go/p103.Fn17338
func Fn17338(*base.Module, int32, int32, int32)

//go:linkname Fn17339 github.com/syumai/phpwasm2go/p129.Fn17339
func Fn17339(*base.Module, int32, int32, int32)

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p128.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17342 github.com/syumai/phpwasm2go/p137.Fn17342
func Fn17342(*base.Module, int32, int32, int32)

//go:linkname Fn17343 github.com/syumai/phpwasm2go/p118.Fn17343
func Fn17343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17345 github.com/syumai/phpwasm2go/p134.Fn17345
func Fn17345(*base.Module, int32, int32)

//go:linkname Fn17521 github.com/syumai/phpwasm2go/p116.Fn17521
func Fn17521(*base.Module, int32, int32) int32

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17666 github.com/syumai/phpwasm2go/p126.Fn17666
func Fn17666(*base.Module, int32) int32

//go:linkname Fn17670 github.com/syumai/phpwasm2go/p73.Fn17670
func Fn17670(*base.Module, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p126.Fn17710
func Fn17710(*base.Module, int32) int32

//go:linkname Fn17795 github.com/syumai/phpwasm2go/p141.Fn17795
func Fn17795(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18227 github.com/syumai/phpwasm2go/p117.Fn18227
func Fn18227(*base.Module, int32, int32) int32

//go:linkname Fn18274 github.com/syumai/phpwasm2go/p138.Fn18274
func Fn18274(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18412 github.com/syumai/phpwasm2go/p127.Fn18412
func Fn18412(*base.Module, int32, int32, int32) int32

//go:linkname Fn18715 github.com/syumai/phpwasm2go/p85.Fn18715
func Fn18715(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20018 github.com/syumai/phpwasm2go/p137.Fn20018
func Fn20018(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21316 github.com/syumai/phpwasm2go/p61.Fn21316
func Fn21316(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21317 github.com/syumai/phpwasm2go/p63.Fn21317
func Fn21317(*base.Module, int32, int32) int32

//go:linkname Fn21318 github.com/syumai/phpwasm2go/p89.Fn21318
func Fn21318(*base.Module, int32, int32) int32

//go:linkname Fn21320 github.com/syumai/phpwasm2go/p94.Fn21320
func Fn21320(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21322 github.com/syumai/phpwasm2go/p98.Fn21322
func Fn21322(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21326 github.com/syumai/phpwasm2go/p110.Fn21326
func Fn21326(*base.Module, int32, int32, int32)

//go:linkname Fn21343 github.com/syumai/phpwasm2go/p139.Fn21343
func Fn21343(*base.Module, int32, int32, int32)

//go:linkname Fn21344 github.com/syumai/phpwasm2go/p77.Fn21344
func Fn21344(*base.Module, int32, int32, int32)

//go:linkname Fn21347 github.com/syumai/phpwasm2go/p134.Fn21347
func Fn21347(*base.Module, int32) int32

//go:linkname Fn21365 github.com/syumai/phpwasm2go/p137.Fn21365
func Fn21365(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21419 github.com/syumai/phpwasm2go/p122.Fn21419
func Fn21419(*base.Module, int32, int32, int32) int32

//go:linkname Fn21420 github.com/syumai/phpwasm2go/p128.Fn21420
func Fn21420(*base.Module, int32, int32, int32) int32

//go:linkname Fn21421 github.com/syumai/phpwasm2go/p126.Fn21421
func Fn21421(*base.Module, int32, int32) int32

//go:linkname Fn21422 github.com/syumai/phpwasm2go/p126.Fn21422
func Fn21422(*base.Module, int32)

//go:linkname Fn21437 github.com/syumai/phpwasm2go/p141.Fn21437
func Fn21437(*base.Module, int32) int32

//go:linkname Fn21443 github.com/syumai/phpwasm2go/p86.Fn21443
func Fn21443(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21444 github.com/syumai/phpwasm2go/p77.Fn21444
func Fn21444(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21520 github.com/syumai/phpwasm2go/p129.Fn21520
func Fn21520(*base.Module, int32, int32, int32) int32

//go:linkname Fn21523 github.com/syumai/phpwasm2go/p142.Fn21523
func Fn21523(*base.Module, int32, int32)

//go:linkname Fn21537 github.com/syumai/phpwasm2go/p27.Fn21537
func Fn21537(*base.Module, int32) int32

//go:linkname Fn24550 github.com/syumai/phpwasm2go/p113.Fn24550
func Fn24550(*base.Module, int32, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
