//go:build !arm64 && !amd64

package p28

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn256 github.com/syumai/phpwasm2go/p142.Fn256
func Fn256(*base.Module, int32, int32)

//go:linkname Fn264 github.com/syumai/phpwasm2go/p143.Fn264
func Fn264(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn290 github.com/syumai/phpwasm2go/p132.Fn290
func Fn290(*base.Module, int32)

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn700 github.com/syumai/phpwasm2go/p143.Fn700
func Fn700(*base.Module, int32, int32, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn739 github.com/syumai/phpwasm2go/p103.Fn739
func Fn739(*base.Module, int32, int32) int32

//go:linkname Fn742 github.com/syumai/phpwasm2go/p133.Fn742
func Fn742(*base.Module, int32, int32, int32, int32)

//go:linkname Fn746 github.com/syumai/phpwasm2go/p132.Fn746
func Fn746(*base.Module, int32, int32, int32, int32)

//go:linkname Fn747 github.com/syumai/phpwasm2go/p126.Fn747
func Fn747(*base.Module, int32, int32, int32, int32)

//go:linkname Fn750 github.com/syumai/phpwasm2go/p141.Fn750
func Fn750(*base.Module, int32, int32, int32)

//go:linkname Fn753 github.com/syumai/phpwasm2go/p135.Fn753
func Fn753(*base.Module, int32, int32, int32)

//go:linkname Fn805 github.com/syumai/phpwasm2go/p141.Fn805
func Fn805(*base.Module, int32, int32) int32

//go:linkname Fn905 github.com/syumai/phpwasm2go/p141.Fn905
func Fn905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn928 github.com/syumai/phpwasm2go/p82.Fn928
func Fn928(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn946 github.com/syumai/phpwasm2go/p140.Fn946
func Fn946(*base.Module, int32) int32

//go:linkname Fn2132 github.com/syumai/phpwasm2go/p91.Fn2132
func Fn2132(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2133 github.com/syumai/phpwasm2go/p135.Fn2133
func Fn2133(*base.Module, int32, int32) int32

//go:linkname Fn2137 github.com/syumai/phpwasm2go/p110.Fn2137
func Fn2137(*base.Module, int32, int32, int32) int32

//go:linkname Fn2141 github.com/syumai/phpwasm2go/p56.Fn2141
func Fn2141(*base.Module, int32, int32, int32) int32

//go:linkname Fn2151 github.com/syumai/phpwasm2go/p114.Fn2151
func Fn2151(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2152 github.com/syumai/phpwasm2go/p116.Fn2152
func Fn2152(*base.Module, int32) int32

//go:linkname Fn2158 github.com/syumai/phpwasm2go/p129.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32

//go:linkname Fn2159 github.com/syumai/phpwasm2go/p112.Fn2159
func Fn2159(*base.Module, int32, int32) int32

//go:linkname Fn2162 github.com/syumai/phpwasm2go/p100.Fn2162
func Fn2162(*base.Module, int32, int32) int32

//go:linkname Fn2164 github.com/syumai/phpwasm2go/p99.Fn2164
func Fn2164(*base.Module, int32, int32) int32

//go:linkname Fn2165 github.com/syumai/phpwasm2go/p126.Fn2165
func Fn2165(*base.Module, int32) int32

//go:linkname Fn2166 github.com/syumai/phpwasm2go/p139.Fn2166
func Fn2166(*base.Module, int32) int32

//go:linkname Fn3174 github.com/syumai/phpwasm2go/p81.Fn3174
func Fn3174(*base.Module, int32, int32) int32

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p111.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32

//go:linkname Fn3193 github.com/syumai/phpwasm2go/p95.Fn3193
func Fn3193(*base.Module, int32, int32, int32) int32

//go:linkname Fn3199 github.com/syumai/phpwasm2go/p74.Fn3199
func Fn3199(*base.Module, int32, int32) int32

//go:linkname Fn3214 github.com/syumai/phpwasm2go/p73.Fn3214
func Fn3214(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4564 github.com/syumai/phpwasm2go/p128.Fn4564
func Fn4564(*base.Module, int32) int32

//go:linkname Fn4568 github.com/syumai/phpwasm2go/p115.Fn4568
func Fn4568(*base.Module, int32, int32, int32) int32

//go:linkname Fn4571 github.com/syumai/phpwasm2go/p132.Fn4571
func Fn4571(*base.Module, int32)

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p32.Fn4588
func Fn4588(*base.Module, int32) int32

//go:linkname Fn4596 github.com/syumai/phpwasm2go/p121.Fn4596
func Fn4596(*base.Module, int32, int32, int32) int32

//go:linkname Fn4607 github.com/syumai/phpwasm2go/p102.Fn4607
func Fn4607(*base.Module, int32, int32) int32

//go:linkname Fn4609 github.com/syumai/phpwasm2go/p99.Fn4609
func Fn4609(*base.Module, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/phpwasm2go/p98.Fn4614
func Fn4614(*base.Module, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p91.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4630 github.com/syumai/phpwasm2go/p134.Fn4630
func Fn4630(*base.Module, int32, int32) int32

//go:linkname Fn4657 github.com/syumai/phpwasm2go/p132.Fn4657
func Fn4657(*base.Module, int32, int32, int32)

//go:linkname Fn4658 github.com/syumai/phpwasm2go/p109.Fn4658
func Fn4658(*base.Module, int32, int32, int32)

//go:linkname Fn4659 github.com/syumai/phpwasm2go/p119.Fn4659
func Fn4659(*base.Module, int32, int32, int32)

//go:linkname Fn4685 github.com/syumai/phpwasm2go/p93.Fn4685
func Fn4685(*base.Module, int32)

//go:linkname Fn4690 github.com/syumai/phpwasm2go/p141.Fn4690
func Fn4690(*base.Module, int32) int32

//go:linkname Fn4691 github.com/syumai/phpwasm2go/p47.Fn4691
func Fn4691(*base.Module, int32, int32)

//go:linkname Fn4692 github.com/syumai/phpwasm2go/p127.Fn4692
func Fn4692(*base.Module, int32)

//go:linkname Fn4693 github.com/syumai/phpwasm2go/p142.Fn4693
func Fn4693(*base.Module)

//go:linkname Fn4694 github.com/syumai/phpwasm2go/p142.Fn4694
func Fn4694(*base.Module, int32)

//go:linkname Fn4695 github.com/syumai/phpwasm2go/p140.Fn4695
func Fn4695(*base.Module, int32)

//go:linkname Fn4696 github.com/syumai/phpwasm2go/p138.Fn4696
func Fn4696(*base.Module) int32

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4703 github.com/syumai/phpwasm2go/p135.Fn4703
func Fn4703(*base.Module, int32)

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5046 github.com/syumai/phpwasm2go/p10.Fn5046
func Fn5046(*base.Module, int32) int32

//go:linkname Fn5047 github.com/syumai/phpwasm2go/p141.Fn5047
func Fn5047(*base.Module, int32, int32) int32

//go:linkname Fn5051 github.com/syumai/phpwasm2go/p117.Fn5051
func Fn5051(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5095 github.com/syumai/phpwasm2go/p116.Fn5095
func Fn5095(*base.Module, int32, int32) int32

//go:linkname Fn5502 github.com/syumai/phpwasm2go/p96.Fn5502
func Fn5502(*base.Module, int32, int32) int32

//go:linkname Fn5540 github.com/syumai/phpwasm2go/p92.Fn5540
func Fn5540(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5541 github.com/syumai/phpwasm2go/p140.Fn5541
func Fn5541(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13388 github.com/syumai/phpwasm2go/p131.Fn13388
func Fn13388(*base.Module, int32)

//go:linkname Fn13389 github.com/syumai/phpwasm2go/p50.Fn13389
func Fn13389(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13396 github.com/syumai/phpwasm2go/p71.Fn13396
func Fn13396(*base.Module, int32)

//go:linkname Fn13399 github.com/syumai/phpwasm2go/p56.Fn13399
func Fn13399(*base.Module, int32, int32) int32

//go:linkname Fn14732 github.com/syumai/phpwasm2go/p143.Fn14732
func Fn14732(*base.Module, int32)

//go:linkname Fn14733 github.com/syumai/phpwasm2go/p62.Fn14733
func Fn14733(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14737 github.com/syumai/phpwasm2go/p74.Fn14737
func Fn14737(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14742 github.com/syumai/phpwasm2go/p142.Fn14742
func Fn14742(*base.Module, int32)

//go:linkname Fn14743 github.com/syumai/phpwasm2go/p135.Fn14743
func Fn14743(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14746 github.com/syumai/phpwasm2go/p123.Fn14746
func Fn14746(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14748 github.com/syumai/phpwasm2go/p103.Fn14748
func Fn14748(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14752 github.com/syumai/phpwasm2go/p38.Fn14752
func Fn14752(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14765 github.com/syumai/phpwasm2go/p128.Fn14765
func Fn14765(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14796 github.com/syumai/phpwasm2go/p82.Fn14796
func Fn14796(*base.Module, int32, int32, int32) int32

//go:linkname Fn14798 github.com/syumai/phpwasm2go/p141.Fn14798
func Fn14798(*base.Module, int32, int32)

//go:linkname Fn14799 github.com/syumai/phpwasm2go/p143.Fn14799
func Fn14799(*base.Module, int32) int32

//go:linkname Fn14801 github.com/syumai/phpwasm2go/p141.Fn14801
func Fn14801(*base.Module, int32, int32) int32

//go:linkname Fn14805 github.com/syumai/phpwasm2go/p114.Fn14805
func Fn14805(*base.Module, int32, int32) int32

//go:linkname Fn14930 github.com/syumai/phpwasm2go/p106.Fn14930
func Fn14930(*base.Module, int32, int32, int32) int32

//go:linkname Fn14938 github.com/syumai/phpwasm2go/p106.Fn14938
func Fn14938(*base.Module, int32, int32) int32

//go:linkname Fn14950 github.com/syumai/phpwasm2go/p98.Fn14950
func Fn14950(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14953 github.com/syumai/phpwasm2go/p113.Fn14953
func Fn14953(*base.Module, int32, int32) int32

//go:linkname Fn14954 github.com/syumai/phpwasm2go/p130.Fn14954
func Fn14954(*base.Module, int32)

//go:linkname Fn14955 github.com/syumai/phpwasm2go/p96.Fn14955
func Fn14955(*base.Module, int32, int32, int32)

//go:linkname Fn14983 github.com/syumai/phpwasm2go/p135.Fn14983
func Fn14983(*base.Module, int32, int32, int32) int32

//go:linkname Fn14984 github.com/syumai/phpwasm2go/p131.Fn14984
func Fn14984(*base.Module, int32, int32) int32

//go:linkname Fn14987 github.com/syumai/phpwasm2go/p68.Fn14987
func Fn14987(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14988 github.com/syumai/phpwasm2go/p131.Fn14988
func Fn14988(*base.Module, int32, int32) int32

//go:linkname Fn15754 github.com/syumai/phpwasm2go/p140.Fn15754
func Fn15754(*base.Module, int32, int32) int32

//go:linkname Fn15758 github.com/syumai/phpwasm2go/p142.Fn15758
func Fn15758(*base.Module, int32, int32) int32

//go:linkname Fn15759 github.com/syumai/phpwasm2go/p140.Fn15759
func Fn15759(*base.Module, int32, int32)

//go:linkname Fn15760 github.com/syumai/phpwasm2go/p140.Fn15760
func Fn15760(*base.Module, int32, int32, int32)

//go:linkname Fn15762 github.com/syumai/phpwasm2go/p108.Fn15762
func Fn15762(*base.Module, int32, int32) int32

//go:linkname Fn15764 github.com/syumai/phpwasm2go/p130.Fn15764
func Fn15764(*base.Module, int32)

//go:linkname Fn15798 github.com/syumai/phpwasm2go/p82.Fn15798
func Fn15798(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16272 github.com/syumai/phpwasm2go/p139.Fn16272
func Fn16272(*base.Module, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17098 github.com/syumai/phpwasm2go/p132.Fn17098
func Fn17098(*base.Module, int32)

//go:linkname Fn17101 github.com/syumai/phpwasm2go/p132.Fn17101
func Fn17101(*base.Module, int32, int32)

//go:linkname Fn17138 github.com/syumai/phpwasm2go/p139.Fn17138
func Fn17138(*base.Module, int32, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p116.Fn17149
func Fn17149(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17276 github.com/syumai/phpwasm2go/p110.Fn17276
func Fn17276(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p140.Fn17279
func Fn17279(*base.Module, int32)

//go:linkname Fn17284 github.com/syumai/phpwasm2go/p137.Fn17284
func Fn17284(*base.Module, int32, int32, int32) int32

//go:linkname Fn17302 github.com/syumai/phpwasm2go/p90.Fn17302
func Fn17302(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17305 github.com/syumai/phpwasm2go/p128.Fn17305
func Fn17305(*base.Module, int32)

//go:linkname Fn17311 github.com/syumai/phpwasm2go/p118.Fn17311
func Fn17311(*base.Module, int32, int32, int32) int32

//go:linkname Fn17317 github.com/syumai/phpwasm2go/p143.Fn17317
func Fn17317(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17321 github.com/syumai/phpwasm2go/p119.Fn17321
func Fn17321(*base.Module, int32, int32) int32

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p128.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17445 github.com/syumai/phpwasm2go/p127.Fn17445
func Fn17445(*base.Module, int32, int32) int32

//go:linkname Fn17463 github.com/syumai/phpwasm2go/p143.Fn17463
func Fn17463(*base.Module, int32)

//go:linkname Fn17464 github.com/syumai/phpwasm2go/p136.Fn17464
func Fn17464(*base.Module, int32, int32) int32

//go:linkname Fn17484 github.com/syumai/phpwasm2go/p4.Fn17484
func Fn17484(*base.Module, int32) int32

//go:linkname Fn17485 github.com/syumai/phpwasm2go/p4.Fn17485
func Fn17485(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17529 github.com/syumai/phpwasm2go/p4.Fn17529
func Fn17529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p141.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17533 github.com/syumai/phpwasm2go/p140.Fn17533
func Fn17533(*base.Module, int32) int32

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn18199 github.com/syumai/phpwasm2go/p121.Fn18199
func Fn18199(*base.Module, int32, int32)

//go:linkname Fn18203 github.com/syumai/phpwasm2go/p142.Fn18203
func Fn18203(*base.Module, int32, int32)

//go:linkname Fn20139 github.com/syumai/phpwasm2go/p101.Fn20139
func Fn20139(*base.Module, int32, int32, int32, int32)

//go:linkname Fn20144 github.com/syumai/phpwasm2go/p52.Fn20144
func Fn20144(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20147 github.com/syumai/phpwasm2go/p136.Fn20147
func Fn20147(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24281 github.com/syumai/phpwasm2go/p35.Fn24281
func Fn24281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24352 github.com/syumai/phpwasm2go/p115.Fn24352
func Fn24352(*base.Module, int32, int32) int32

//go:linkname Fn24360 github.com/syumai/phpwasm2go/p138.Fn24360
func Fn24360(*base.Module, int32, int64, int32) int64

//go:linkname Fn24361 github.com/syumai/phpwasm2go/p138.Fn24361
func Fn24361(*base.Module, int32, int32, int32) int32

//go:linkname Fn24364 github.com/syumai/phpwasm2go/p143.Fn24364
func Fn24364(*base.Module, int32, int64, int32) int32

//go:linkname Fn24447 github.com/syumai/phpwasm2go/p94.Fn24447
func Fn24447(*base.Module, int32, int32) int32

//go:linkname Fn24512 github.com/syumai/phpwasm2go/p142.Fn24512
func Fn24512(*base.Module, int32, int32, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p138.Fn24549
func Fn24549(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32
