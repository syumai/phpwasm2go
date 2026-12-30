//go:build !arm64 && !amd64

package p23

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn329 github.com/syumai/phpwasm2go/p86.Fn329
func Fn329(*base.Module, float64, int32, int32, int32, int32) int32

//go:linkname Fn547 github.com/syumai/phpwasm2go/p137.Fn547
func Fn547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn700 github.com/syumai/phpwasm2go/p143.Fn700
func Fn700(*base.Module, int32, int32, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn717 github.com/syumai/phpwasm2go/p140.Fn717
func Fn717(*base.Module, int32, int32, int32) int32

//go:linkname Fn806 github.com/syumai/phpwasm2go/p141.Fn806
func Fn806(*base.Module, int32, int32)

//go:linkname Fn1817 github.com/syumai/phpwasm2go/p142.Fn1817
func Fn1817(*base.Module, int32, int32) int32

//go:linkname Fn1935 github.com/syumai/phpwasm2go/p118.Fn1935
func Fn1935(*base.Module, int32, int32, int32) int32

//go:linkname Fn1937 github.com/syumai/phpwasm2go/p101.Fn1937
func Fn1937(*base.Module, int32, int32) int32

//go:linkname Fn1938 github.com/syumai/phpwasm2go/p120.Fn1938
func Fn1938(*base.Module, int32, int32)

//go:linkname Fn1939 github.com/syumai/phpwasm2go/p116.Fn1939
func Fn1939(*base.Module, int32, int32, int32)

//go:linkname Fn1940 github.com/syumai/phpwasm2go/p131.Fn1940
func Fn1940(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2376 github.com/syumai/phpwasm2go/p143.Fn2376
func Fn2376(*base.Module, int32) int32

//go:linkname Fn2377 github.com/syumai/phpwasm2go/p143.Fn2377
func Fn2377(*base.Module, int32, int32) int32

//go:linkname Fn2379 github.com/syumai/phpwasm2go/p143.Fn2379
func Fn2379(*base.Module, int32) int32

//go:linkname Fn2413 github.com/syumai/phpwasm2go/p141.Fn2413
func Fn2413(*base.Module, int32, int32) int32

//go:linkname Fn2624 github.com/syumai/phpwasm2go/p141.Fn2624
func Fn2624(*base.Module, int32, int32)

//go:linkname Fn2626 github.com/syumai/phpwasm2go/p133.Fn2626
func Fn2626(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2627 github.com/syumai/phpwasm2go/p135.Fn2627
func Fn2627(*base.Module, int32, int32, int32) int32

//go:linkname Fn2628 github.com/syumai/phpwasm2go/p131.Fn2628
func Fn2628(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2643 github.com/syumai/phpwasm2go/p142.Fn2643
func Fn2643(*base.Module, int32)

//go:linkname Fn2644 github.com/syumai/phpwasm2go/p143.Fn2644
func Fn2644(*base.Module, int32, int32)

//go:linkname Fn2646 github.com/syumai/phpwasm2go/p142.Fn2646
func Fn2646(*base.Module, int32)

//go:linkname Fn2650 github.com/syumai/phpwasm2go/p136.Fn2650
func Fn2650(*base.Module, int32, int32) int32

//go:linkname Fn2651 github.com/syumai/phpwasm2go/p139.Fn2651
func Fn2651(*base.Module, int32, int32, int32) int32

//go:linkname Fn2653 github.com/syumai/phpwasm2go/p122.Fn2653
func Fn2653(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2654 github.com/syumai/phpwasm2go/p143.Fn2654
func Fn2654(*base.Module, int32, int32) int32

//go:linkname Fn2655 github.com/syumai/phpwasm2go/p127.Fn2655
func Fn2655(*base.Module, int32, int32, int32) int32

//go:linkname Fn2656 github.com/syumai/phpwasm2go/p140.Fn2656
func Fn2656(*base.Module, int32, int32) int32

//go:linkname Fn2657 github.com/syumai/phpwasm2go/p64.Fn2657
func Fn2657(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2658 github.com/syumai/phpwasm2go/p128.Fn2658
func Fn2658(*base.Module, int32, int32, int32) int32

//go:linkname Fn2661 github.com/syumai/phpwasm2go/p140.Fn2661
func Fn2661(*base.Module, int32, int32, int32) int32

//go:linkname Fn2662 github.com/syumai/phpwasm2go/p135.Fn2662
func Fn2662(*base.Module, int32, int32, int32) int32

//go:linkname Fn2663 github.com/syumai/phpwasm2go/p136.Fn2663
func Fn2663(*base.Module, int32, int32) int32

//go:linkname Fn2665 github.com/syumai/phpwasm2go/p142.Fn2665
func Fn2665(*base.Module, int32, int32, int32) int32

//go:linkname Fn2666 github.com/syumai/phpwasm2go/p112.Fn2666
func Fn2666(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3247 github.com/syumai/phpwasm2go/p141.Fn3247
func Fn3247(*base.Module) int32

//go:linkname Fn3260 github.com/syumai/phpwasm2go/p113.Fn3260
func Fn3260(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3276 github.com/syumai/phpwasm2go/p106.Fn3276
func Fn3276(*base.Module) int32

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4495 github.com/syumai/phpwasm2go/p141.Fn4495
func Fn4495(*base.Module, int32, int32) int32

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p128.Fn4525
func Fn4525(*base.Module, int32, int32, int32)

//go:linkname Fn4527 github.com/syumai/phpwasm2go/p143.Fn4527
func Fn4527(*base.Module, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4582 github.com/syumai/phpwasm2go/p138.Fn4582
func Fn4582(*base.Module, int32) int32

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p32.Fn4588
func Fn4588(*base.Module, int32) int32

//go:linkname Fn4594 github.com/syumai/phpwasm2go/p124.Fn4594
func Fn4594(*base.Module, int32, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p91.Fn4618
func Fn4618(*base.Module, int32)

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

//go:linkname Fn4721 github.com/syumai/phpwasm2go/p121.Fn4721
func Fn4721(*base.Module, int32) int32

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4822 github.com/syumai/phpwasm2go/p134.Fn4822
func Fn4822(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5011 github.com/syumai/phpwasm2go/p131.Fn5011
func Fn5011(*base.Module) int32

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p128.Fn5067
func Fn5067(*base.Module, int32, int32, int32) int32

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12232 github.com/syumai/phpwasm2go/p18.Fn12232
func Fn12232(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p142.Fn12414
func Fn12414(*base.Module, int32, int32, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p65.Fn12416
func Fn12416(*base.Module, int32, int32) int32

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p122.Fn12417
func Fn12417(*base.Module, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p132.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12420 github.com/syumai/phpwasm2go/p112.Fn12420
func Fn12420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12479 github.com/syumai/phpwasm2go/p87.Fn12479
func Fn12479(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12769 github.com/syumai/phpwasm2go/p64.Fn12769
func Fn12769(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p121.Fn12834
func Fn12834(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p123.Fn12836
func Fn12836(*base.Module, int32, int32, int32)

//go:linkname Fn12851 github.com/syumai/phpwasm2go/p63.Fn12851
func Fn12851(*base.Module, int32, int32, int32)

//go:linkname Fn12856 github.com/syumai/phpwasm2go/p38.Fn12856
func Fn12856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12918 github.com/syumai/phpwasm2go/p62.Fn12918
func Fn12918(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12939 github.com/syumai/phpwasm2go/p98.Fn12939
func Fn12939(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12948 github.com/syumai/phpwasm2go/p54.Fn12948
func Fn12948(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12957 github.com/syumai/phpwasm2go/p78.Fn12957
func Fn12957(*base.Module, int32, int32, int32)

//go:linkname Fn12961 github.com/syumai/phpwasm2go/p101.Fn12961
func Fn12961(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p124.Fn12982
func Fn12982(*base.Module, int32, int32, int32)

//go:linkname Fn12983 github.com/syumai/phpwasm2go/p60.Fn12983
func Fn12983(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13062 github.com/syumai/phpwasm2go/p89.Fn13062
func Fn13062(*base.Module, int32, int32, int32)

//go:linkname Fn13146 github.com/syumai/phpwasm2go/p123.Fn13146
func Fn13146(*base.Module, int32, int32, int32)

//go:linkname Fn13147 github.com/syumai/phpwasm2go/p67.Fn13147
func Fn13147(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p139.Fn14910
func Fn14910(*base.Module, int32, int32, int32) int32

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14915 github.com/syumai/phpwasm2go/p125.Fn14915
func Fn14915(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14969 github.com/syumai/phpwasm2go/p110.Fn14969
func Fn14969(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14975 github.com/syumai/phpwasm2go/p133.Fn14975
func Fn14975(*base.Module, int32, int32, int32) int32

//go:linkname Fn14984 github.com/syumai/phpwasm2go/p131.Fn14984
func Fn14984(*base.Module, int32, int32) int32

//go:linkname Fn14985 github.com/syumai/phpwasm2go/p140.Fn14985
func Fn14985(*base.Module, int32, int32) int32

//go:linkname Fn14986 github.com/syumai/phpwasm2go/p138.Fn14986
func Fn14986(*base.Module, int32, int32) int32

//go:linkname Fn14988 github.com/syumai/phpwasm2go/p131.Fn14988
func Fn14988(*base.Module, int32, int32) int32

//go:linkname Fn14992 github.com/syumai/phpwasm2go/p142.Fn14992
func Fn14992(*base.Module, int32, int32, int32) int32

//go:linkname Fn14993 github.com/syumai/phpwasm2go/p120.Fn14993
func Fn14993(*base.Module, int32, int32) int32

//go:linkname Fn14994 github.com/syumai/phpwasm2go/p140.Fn14994
func Fn14994(*base.Module, int32, int32)

//go:linkname Fn14995 github.com/syumai/phpwasm2go/p140.Fn14995
func Fn14995(*base.Module, int32)

//go:linkname Fn15001 github.com/syumai/phpwasm2go/p134.Fn15001
func Fn15001(*base.Module, int32, int32) int32

//go:linkname Fn15005 github.com/syumai/phpwasm2go/p98.Fn15005
func Fn15005(*base.Module, int32, int32, int32) int32

//go:linkname Fn15014 github.com/syumai/phpwasm2go/p135.Fn15014
func Fn15014(*base.Module, int32, int32, int32) int32

//go:linkname Fn15074 github.com/syumai/phpwasm2go/p109.Fn15074
func Fn15074(*base.Module, int32, int32) int32

//go:linkname Fn15234 github.com/syumai/phpwasm2go/p138.Fn15234
func Fn15234(*base.Module, int32, int32) int32

//go:linkname Fn15235 github.com/syumai/phpwasm2go/p132.Fn15235
func Fn15235(*base.Module, int32, int32) int32

//go:linkname Fn15238 github.com/syumai/phpwasm2go/p126.Fn15238
func Fn15238(*base.Module, int32, int32)

//go:linkname Fn15301 github.com/syumai/phpwasm2go/p100.Fn15301
func Fn15301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15302 github.com/syumai/phpwasm2go/p82.Fn15302
func Fn15302(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15303 github.com/syumai/phpwasm2go/p88.Fn15303
func Fn15303(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17124 github.com/syumai/phpwasm2go/p135.Fn17124
func Fn17124(*base.Module, int32, int32, int32) int32

//go:linkname Fn17132 github.com/syumai/phpwasm2go/p139.Fn17132
func Fn17132(*base.Module, int32, int32, int32) int32

//go:linkname Fn17151 github.com/syumai/phpwasm2go/p130.Fn17151
func Fn17151(*base.Module, int32, int32, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p81.Fn17175
func Fn17175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p126.Fn17186
func Fn17186(*base.Module, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p143.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17206 github.com/syumai/phpwasm2go/p142.Fn17206
func Fn17206(*base.Module, int32, int32, int32) int32

//go:linkname Fn17215 github.com/syumai/phpwasm2go/p134.Fn17215
func Fn17215(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17229 github.com/syumai/phpwasm2go/p136.Fn17229
func Fn17229(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17246 github.com/syumai/phpwasm2go/p140.Fn17246
func Fn17246(*base.Module, int32) int32

//go:linkname Fn17299 github.com/syumai/phpwasm2go/p4.Fn17299
func Fn17299(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17476 github.com/syumai/phpwasm2go/p125.Fn17476
func Fn17476(*base.Module, int32, int32) int32

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17568 github.com/syumai/phpwasm2go/p4.Fn17568
func Fn17568(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17581 github.com/syumai/phpwasm2go/p4.Fn17581
func Fn17581(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17596 github.com/syumai/phpwasm2go/p140.Fn17596
func Fn17596(*base.Module, int32, int32) int32

//go:linkname Fn17598 github.com/syumai/phpwasm2go/p142.Fn17598
func Fn17598(*base.Module, int32) int32

//go:linkname Fn17604 github.com/syumai/phpwasm2go/p142.Fn17604
func Fn17604(*base.Module, int32, int32, int32) int32

//go:linkname Fn17615 github.com/syumai/phpwasm2go/p82.Fn17615
func Fn17615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17666 github.com/syumai/phpwasm2go/p126.Fn17666
func Fn17666(*base.Module, int32) int32

//go:linkname Fn18414 github.com/syumai/phpwasm2go/p134.Fn18414
func Fn18414(*base.Module, int32, int32, int32)

//go:linkname Fn19953 github.com/syumai/phpwasm2go/p100.Fn19953
func Fn19953(*base.Module, int32, int32) int32

//go:linkname Fn19954 github.com/syumai/phpwasm2go/p80.Fn19954
func Fn19954(*base.Module, int32, int32, int32) int32

//go:linkname Fn19955 github.com/syumai/phpwasm2go/p111.Fn19955
func Fn19955(*base.Module, int32) int32

//go:linkname Fn19957 github.com/syumai/phpwasm2go/p115.Fn19957
func Fn19957(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19958 github.com/syumai/phpwasm2go/p80.Fn19958
func Fn19958(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19959 github.com/syumai/phpwasm2go/p139.Fn19959
func Fn19959(*base.Module, int32, int32) int32

//go:linkname Fn24281 github.com/syumai/phpwasm2go/p35.Fn24281
func Fn24281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p138.Fn24549
func Fn24549(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
