//go:build !arm64 && !amd64

package p23

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn327 github.com/syumai/phpwasm2go/p86.Fn327
func Fn327(*base.Module, float64, int32, int32, int32, int32) int32

//go:linkname Fn545 github.com/syumai/phpwasm2go/p137.Fn545
func Fn545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn690 github.com/syumai/phpwasm2go/p128.Fn690
func Fn690(*base.Module, int32, int32)

//go:linkname Fn691 github.com/syumai/phpwasm2go/p116.Fn691
func Fn691(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p143.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn708 github.com/syumai/phpwasm2go/p140.Fn708
func Fn708(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p140.Fn715
func Fn715(*base.Module, int32, int32, int32) int32

//go:linkname Fn804 github.com/syumai/phpwasm2go/p141.Fn804
func Fn804(*base.Module, int32, int32)

//go:linkname Fn1815 github.com/syumai/phpwasm2go/p142.Fn1815
func Fn1815(*base.Module, int32, int32) int32

//go:linkname Fn1933 github.com/syumai/phpwasm2go/p118.Fn1933
func Fn1933(*base.Module, int32, int32, int32) int32

//go:linkname Fn1935 github.com/syumai/phpwasm2go/p101.Fn1935
func Fn1935(*base.Module, int32, int32) int32

//go:linkname Fn1936 github.com/syumai/phpwasm2go/p120.Fn1936
func Fn1936(*base.Module, int32, int32)

//go:linkname Fn1937 github.com/syumai/phpwasm2go/p116.Fn1937
func Fn1937(*base.Module, int32, int32, int32)

//go:linkname Fn1938 github.com/syumai/phpwasm2go/p131.Fn1938
func Fn1938(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2374 github.com/syumai/phpwasm2go/p143.Fn2374
func Fn2374(*base.Module, int32) int32

//go:linkname Fn2375 github.com/syumai/phpwasm2go/p143.Fn2375
func Fn2375(*base.Module, int32, int32) int32

//go:linkname Fn2377 github.com/syumai/phpwasm2go/p143.Fn2377
func Fn2377(*base.Module, int32) int32

//go:linkname Fn2411 github.com/syumai/phpwasm2go/p141.Fn2411
func Fn2411(*base.Module, int32, int32) int32

//go:linkname Fn2622 github.com/syumai/phpwasm2go/p141.Fn2622
func Fn2622(*base.Module, int32, int32)

//go:linkname Fn2624 github.com/syumai/phpwasm2go/p133.Fn2624
func Fn2624(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2625 github.com/syumai/phpwasm2go/p135.Fn2625
func Fn2625(*base.Module, int32, int32, int32) int32

//go:linkname Fn2626 github.com/syumai/phpwasm2go/p131.Fn2626
func Fn2626(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2641 github.com/syumai/phpwasm2go/p142.Fn2641
func Fn2641(*base.Module, int32)

//go:linkname Fn2642 github.com/syumai/phpwasm2go/p143.Fn2642
func Fn2642(*base.Module, int32, int32)

//go:linkname Fn2644 github.com/syumai/phpwasm2go/p142.Fn2644
func Fn2644(*base.Module, int32)

//go:linkname Fn2648 github.com/syumai/phpwasm2go/p136.Fn2648
func Fn2648(*base.Module, int32, int32) int32

//go:linkname Fn2649 github.com/syumai/phpwasm2go/p139.Fn2649
func Fn2649(*base.Module, int32, int32, int32) int32

//go:linkname Fn2651 github.com/syumai/phpwasm2go/p122.Fn2651
func Fn2651(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2652 github.com/syumai/phpwasm2go/p143.Fn2652
func Fn2652(*base.Module, int32, int32) int32

//go:linkname Fn2653 github.com/syumai/phpwasm2go/p127.Fn2653
func Fn2653(*base.Module, int32, int32, int32) int32

//go:linkname Fn2654 github.com/syumai/phpwasm2go/p140.Fn2654
func Fn2654(*base.Module, int32, int32) int32

//go:linkname Fn2655 github.com/syumai/phpwasm2go/p64.Fn2655
func Fn2655(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2656 github.com/syumai/phpwasm2go/p128.Fn2656
func Fn2656(*base.Module, int32, int32, int32) int32

//go:linkname Fn2659 github.com/syumai/phpwasm2go/p140.Fn2659
func Fn2659(*base.Module, int32, int32, int32) int32

//go:linkname Fn2660 github.com/syumai/phpwasm2go/p135.Fn2660
func Fn2660(*base.Module, int32, int32, int32) int32

//go:linkname Fn2661 github.com/syumai/phpwasm2go/p136.Fn2661
func Fn2661(*base.Module, int32, int32) int32

//go:linkname Fn2663 github.com/syumai/phpwasm2go/p142.Fn2663
func Fn2663(*base.Module, int32, int32, int32) int32

//go:linkname Fn2664 github.com/syumai/phpwasm2go/p112.Fn2664
func Fn2664(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3245 github.com/syumai/phpwasm2go/p141.Fn3245
func Fn3245(*base.Module) int32

//go:linkname Fn3258 github.com/syumai/phpwasm2go/p124.Fn3258
func Fn3258(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3274 github.com/syumai/phpwasm2go/p106.Fn3274
func Fn3274(*base.Module) int32

//go:linkname Fn4422 github.com/syumai/phpwasm2go/p121.Fn4422
func Fn4422(*base.Module, int32)

//go:linkname Fn4493 github.com/syumai/phpwasm2go/p141.Fn4493
func Fn4493(*base.Module, int32, int32) int32

//go:linkname Fn4523 github.com/syumai/phpwasm2go/p128.Fn4523
func Fn4523(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p143.Fn4525
func Fn4525(*base.Module, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4580 github.com/syumai/phpwasm2go/p138.Fn4580
func Fn4580(*base.Module, int32) int32

//go:linkname Fn4586 github.com/syumai/phpwasm2go/p32.Fn4586
func Fn4586(*base.Module, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p113.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4683 github.com/syumai/phpwasm2go/p93.Fn4683
func Fn4683(*base.Module, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p135.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4719 github.com/syumai/phpwasm2go/p121.Fn4719
func Fn4719(*base.Module, int32) int32

//go:linkname Fn4725 github.com/syumai/phpwasm2go/p114.Fn4725
func Fn4725(*base.Module, int32) int32

//go:linkname Fn4820 github.com/syumai/phpwasm2go/p133.Fn4820
func Fn4820(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5065 github.com/syumai/phpwasm2go/p128.Fn5065
func Fn5065(*base.Module, int32, int32, int32) int32

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p65.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p122.Fn12415
func Fn12415(*base.Module, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p132.Fn12416
func Fn12416(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p112.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12477 github.com/syumai/phpwasm2go/p87.Fn12477
func Fn12477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12767 github.com/syumai/phpwasm2go/p64.Fn12767
func Fn12767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12849 github.com/syumai/phpwasm2go/p63.Fn12849
func Fn12849(*base.Module, int32, int32, int32)

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12916 github.com/syumai/phpwasm2go/p62.Fn12916
func Fn12916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p98.Fn12937
func Fn12937(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12946 github.com/syumai/phpwasm2go/p54.Fn12946
func Fn12946(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12955 github.com/syumai/phpwasm2go/p77.Fn12955
func Fn12955(*base.Module, int32, int32, int32)

//go:linkname Fn12959 github.com/syumai/phpwasm2go/p101.Fn12959
func Fn12959(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p124.Fn12980
func Fn12980(*base.Module, int32, int32, int32)

//go:linkname Fn12981 github.com/syumai/phpwasm2go/p60.Fn12981
func Fn12981(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13060 github.com/syumai/phpwasm2go/p89.Fn13060
func Fn13060(*base.Module, int32, int32, int32)

//go:linkname Fn13144 github.com/syumai/phpwasm2go/p123.Fn13144
func Fn13144(*base.Module, int32, int32, int32)

//go:linkname Fn13145 github.com/syumai/phpwasm2go/p67.Fn13145
func Fn13145(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14908 github.com/syumai/phpwasm2go/p139.Fn14908
func Fn14908(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p143.Fn14910
func Fn14910(*base.Module, int32, int32)

//go:linkname Fn14913 github.com/syumai/phpwasm2go/p125.Fn14913
func Fn14913(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p130.Fn14966
func Fn14966(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14967 github.com/syumai/phpwasm2go/p110.Fn14967
func Fn14967(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14973 github.com/syumai/phpwasm2go/p133.Fn14973
func Fn14973(*base.Module, int32, int32, int32) int32

//go:linkname Fn14982 github.com/syumai/phpwasm2go/p131.Fn14982
func Fn14982(*base.Module, int32, int32) int32

//go:linkname Fn14983 github.com/syumai/phpwasm2go/p140.Fn14983
func Fn14983(*base.Module, int32, int32) int32

//go:linkname Fn14984 github.com/syumai/phpwasm2go/p138.Fn14984
func Fn14984(*base.Module, int32, int32) int32

//go:linkname Fn14986 github.com/syumai/phpwasm2go/p131.Fn14986
func Fn14986(*base.Module, int32, int32) int32

//go:linkname Fn14990 github.com/syumai/phpwasm2go/p142.Fn14990
func Fn14990(*base.Module, int32, int32, int32) int32

//go:linkname Fn14991 github.com/syumai/phpwasm2go/p120.Fn14991
func Fn14991(*base.Module, int32, int32) int32

//go:linkname Fn14992 github.com/syumai/phpwasm2go/p140.Fn14992
func Fn14992(*base.Module, int32, int32)

//go:linkname Fn14993 github.com/syumai/phpwasm2go/p140.Fn14993
func Fn14993(*base.Module, int32)

//go:linkname Fn14999 github.com/syumai/phpwasm2go/p134.Fn14999
func Fn14999(*base.Module, int32, int32) int32

//go:linkname Fn15003 github.com/syumai/phpwasm2go/p98.Fn15003
func Fn15003(*base.Module, int32, int32, int32) int32

//go:linkname Fn15012 github.com/syumai/phpwasm2go/p135.Fn15012
func Fn15012(*base.Module, int32, int32, int32) int32

//go:linkname Fn15072 github.com/syumai/phpwasm2go/p109.Fn15072
func Fn15072(*base.Module, int32, int32) int32

//go:linkname Fn15232 github.com/syumai/phpwasm2go/p138.Fn15232
func Fn15232(*base.Module, int32, int32) int32

//go:linkname Fn15233 github.com/syumai/phpwasm2go/p132.Fn15233
func Fn15233(*base.Module, int32, int32) int32

//go:linkname Fn15236 github.com/syumai/phpwasm2go/p126.Fn15236
func Fn15236(*base.Module, int32, int32)

//go:linkname Fn15299 github.com/syumai/phpwasm2go/p100.Fn15299
func Fn15299(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15300 github.com/syumai/phpwasm2go/p82.Fn15300
func Fn15300(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15301 github.com/syumai/phpwasm2go/p88.Fn15301
func Fn15301(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17122 github.com/syumai/phpwasm2go/p135.Fn17122
func Fn17122(*base.Module, int32, int32, int32) int32

//go:linkname Fn17130 github.com/syumai/phpwasm2go/p139.Fn17130
func Fn17130(*base.Module, int32, int32, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p130.Fn17149
func Fn17149(*base.Module, int32, int32, int32) int32

//go:linkname Fn17173 github.com/syumai/phpwasm2go/p81.Fn17173
func Fn17173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17184 github.com/syumai/phpwasm2go/p126.Fn17184
func Fn17184(*base.Module, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17198 github.com/syumai/phpwasm2go/p143.Fn17198
func Fn17198(*base.Module, int32, int32) int32

//go:linkname Fn17204 github.com/syumai/phpwasm2go/p142.Fn17204
func Fn17204(*base.Module, int32, int32, int32) int32

//go:linkname Fn17213 github.com/syumai/phpwasm2go/p134.Fn17213
func Fn17213(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17227 github.com/syumai/phpwasm2go/p136.Fn17227
func Fn17227(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p137.Fn17228
func Fn17228(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17244 github.com/syumai/phpwasm2go/p140.Fn17244
func Fn17244(*base.Module, int32) int32

//go:linkname Fn17297 github.com/syumai/phpwasm2go/p4.Fn17297
func Fn17297(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17474 github.com/syumai/phpwasm2go/p125.Fn17474
func Fn17474(*base.Module, int32, int32) int32

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn17566 github.com/syumai/phpwasm2go/p4.Fn17566
func Fn17566(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17579 github.com/syumai/phpwasm2go/p4.Fn17579
func Fn17579(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17594 github.com/syumai/phpwasm2go/p140.Fn17594
func Fn17594(*base.Module, int32, int32) int32

//go:linkname Fn17596 github.com/syumai/phpwasm2go/p142.Fn17596
func Fn17596(*base.Module, int32) int32

//go:linkname Fn17602 github.com/syumai/phpwasm2go/p142.Fn17602
func Fn17602(*base.Module, int32, int32, int32) int32

//go:linkname Fn17613 github.com/syumai/phpwasm2go/p82.Fn17613
func Fn17613(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p126.Fn17664
func Fn17664(*base.Module, int32) int32

//go:linkname Fn18412 github.com/syumai/phpwasm2go/p134.Fn18412
func Fn18412(*base.Module, int32, int32, int32)

//go:linkname Fn19951 github.com/syumai/phpwasm2go/p100.Fn19951
func Fn19951(*base.Module, int32, int32) int32

//go:linkname Fn19952 github.com/syumai/phpwasm2go/p80.Fn19952
func Fn19952(*base.Module, int32, int32, int32) int32

//go:linkname Fn19953 github.com/syumai/phpwasm2go/p111.Fn19953
func Fn19953(*base.Module, int32) int32

//go:linkname Fn19955 github.com/syumai/phpwasm2go/p115.Fn19955
func Fn19955(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19956 github.com/syumai/phpwasm2go/p80.Fn19956
func Fn19956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19957 github.com/syumai/phpwasm2go/p139.Fn19957
func Fn19957(*base.Module, int32, int32) int32

//go:linkname Fn24279 github.com/syumai/phpwasm2go/p35.Fn24279
func Fn24279(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p138.Fn24546
func Fn24546(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
