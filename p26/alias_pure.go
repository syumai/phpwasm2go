//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2820 github.com/syumai/phpwasm2go/p133.Fn2820
func Fn2820(*base.Module, int32, int32, int32)

//go:linkname Fn3482 github.com/syumai/phpwasm2go/p149.Fn3482
func Fn3482(*base.Module, int32, int32) int32

//go:linkname Fn3860 github.com/syumai/phpwasm2go/p148.Fn3860
func Fn3860(*base.Module, int32, int32)

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p148.Fn3861
func Fn3861(*base.Module, int32, int32, int32)

//go:linkname Fn3911 github.com/syumai/phpwasm2go/p149.Fn3911
func Fn3911(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3912 github.com/syumai/phpwasm2go/p149.Fn3912
func Fn3912(*base.Module, int32)

//go:linkname Fn3913 github.com/syumai/phpwasm2go/p131.Fn3913
func Fn3913(*base.Module, int32, int32) int32

//go:linkname Fn3921 github.com/syumai/phpwasm2go/p150.Fn3921
func Fn3921(*base.Module, int32, int32) int32

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p149.Fn4906
func Fn4906(*base.Module, int32, int32) int32

//go:linkname Fn4911 github.com/syumai/phpwasm2go/p149.Fn4911
func Fn4911(*base.Module, int32, int32)

//go:linkname Fn4913 github.com/syumai/phpwasm2go/p141.Fn4913
func Fn4913(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p142.Fn4914
func Fn4914(*base.Module, int32, int32, int32) int32

//go:linkname Fn4915 github.com/syumai/phpwasm2go/p139.Fn4915
func Fn4915(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5524 github.com/syumai/phpwasm2go/p151.Fn5524
func Fn5524(*base.Module, int32) int32

//go:linkname Fn5525 github.com/syumai/phpwasm2go/p151.Fn5525
func Fn5525(*base.Module, int32, int32) int32

//go:linkname Fn5527 github.com/syumai/phpwasm2go/p151.Fn5527
func Fn5527(*base.Module, int32) int32

//go:linkname Fn7521 github.com/syumai/phpwasm2go/p150.Fn7521
func Fn7521(*base.Module, int32, int32) int32

//go:linkname Fn8424 github.com/syumai/phpwasm2go/p125.Fn8424
func Fn8424(*base.Module, int32, int32, int32) int32

//go:linkname Fn8426 github.com/syumai/phpwasm2go/p107.Fn8426
func Fn8426(*base.Module, int32, int32) int32

//go:linkname Fn8427 github.com/syumai/phpwasm2go/p127.Fn8427
func Fn8427(*base.Module, int32, int32)

//go:linkname Fn8428 github.com/syumai/phpwasm2go/p123.Fn8428
func Fn8428(*base.Module, int32, int32, int32)

//go:linkname Fn8429 github.com/syumai/phpwasm2go/p139.Fn8429
func Fn8429(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8638 github.com/syumai/phpwasm2go/p150.Fn8638
func Fn8638(*base.Module, int32)

//go:linkname Fn8639 github.com/syumai/phpwasm2go/p151.Fn8639
func Fn8639(*base.Module, int32, int32)

//go:linkname Fn8641 github.com/syumai/phpwasm2go/p150.Fn8641
func Fn8641(*base.Module, int32)

//go:linkname Fn8645 github.com/syumai/phpwasm2go/p143.Fn8645
func Fn8645(*base.Module, int32, int32) int32

//go:linkname Fn8646 github.com/syumai/phpwasm2go/p147.Fn8646
func Fn8646(*base.Module, int32, int32, int32) int32

//go:linkname Fn8648 github.com/syumai/phpwasm2go/p129.Fn8648
func Fn8648(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8649 github.com/syumai/phpwasm2go/p151.Fn8649
func Fn8649(*base.Module, int32, int32) int32

//go:linkname Fn8650 github.com/syumai/phpwasm2go/p135.Fn8650
func Fn8650(*base.Module, int32, int32, int32) int32

//go:linkname Fn8651 github.com/syumai/phpwasm2go/p148.Fn8651
func Fn8651(*base.Module, int32, int32) int32

//go:linkname Fn8652 github.com/syumai/phpwasm2go/p68.Fn8652
func Fn8652(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8653 github.com/syumai/phpwasm2go/p136.Fn8653
func Fn8653(*base.Module, int32, int32, int32) int32

//go:linkname Fn8656 github.com/syumai/phpwasm2go/p148.Fn8656
func Fn8656(*base.Module, int32, int32, int32) int32

//go:linkname Fn8657 github.com/syumai/phpwasm2go/p143.Fn8657
func Fn8657(*base.Module, int32, int32, int32) int32

//go:linkname Fn8658 github.com/syumai/phpwasm2go/p143.Fn8658
func Fn8658(*base.Module, int32, int32) int32

//go:linkname Fn8660 github.com/syumai/phpwasm2go/p151.Fn8660
func Fn8660(*base.Module, int32, int32, int32) int32

//go:linkname Fn8661 github.com/syumai/phpwasm2go/p118.Fn8661
func Fn8661(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9524 github.com/syumai/phpwasm2go/p11.Fn9524
func Fn9524(*base.Module, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9586 github.com/syumai/phpwasm2go/p133.Fn9586
func Fn9586(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9621 github.com/syumai/phpwasm2go/p151.Fn9621
func Fn9621(*base.Module, int32, int32, int32)

//go:linkname Fn9626 github.com/syumai/phpwasm2go/p151.Fn9626
func Fn9626(*base.Module, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn9651 github.com/syumai/phpwasm2go/p151.Fn9651
func Fn9651(*base.Module, int32, int32, int32) int32

//go:linkname Fn9707 github.com/syumai/phpwasm2go/p150.Fn9707
func Fn9707(*base.Module, int32, int32, int32) int32

//go:linkname Fn9709 github.com/syumai/phpwasm2go/p145.Fn9709
func Fn9709(*base.Module, int32, int32, int32)

//go:linkname Fn9711 github.com/syumai/phpwasm2go/p152.Fn9711
func Fn9711(*base.Module, int32) int32

//go:linkname Fn9719 github.com/syumai/phpwasm2go/p61.Fn9719
func Fn9719(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9731 github.com/syumai/phpwasm2go/p149.Fn9731
func Fn9731(*base.Module, int32, int32)

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p101.Fn9732
func Fn9732(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9958 github.com/syumai/phpwasm2go/p141.Fn9958
func Fn9958(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10142 github.com/syumai/phpwasm2go/p126.Fn10142
func Fn10142(*base.Module, int32, int32, int32) int32

//go:linkname Fn10144 github.com/syumai/phpwasm2go/p105.Fn10144
func Fn10144(*base.Module, int32, int32, int32)

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10196 github.com/syumai/phpwasm2go/p150.Fn10196
func Fn10196(*base.Module) int32

//go:linkname Fn10209 github.com/syumai/phpwasm2go/p131.Fn10209
func Fn10209(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10225 github.com/syumai/phpwasm2go/p112.Fn10225
func Fn10225(*base.Module) int32

//go:linkname Fn11380 github.com/syumai/phpwasm2go/p99.Fn11380
func Fn11380(*base.Module, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11459 github.com/syumai/phpwasm2go/p146.Fn11459
func Fn11459(*base.Module, int32) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p34.Fn11465
func Fn11465(*base.Module, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p96.Fn11497
func Fn11497(*base.Module, int32)

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p93.Fn11499
func Fn11499(*base.Module, int32)

//go:linkname Fn11805 github.com/syumai/phpwasm2go/p150.Fn11805
func Fn11805(*base.Module, int32, int32) int32

//go:linkname Fn11808 github.com/syumai/phpwasm2go/p128.Fn11808
func Fn11808(*base.Module, int32)

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p128.Fn11862
func Fn11862(*base.Module, int32) int32

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p124.Fn11869
func Fn11869(*base.Module, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p91.Fn12033
func Fn12033(*base.Module, float64, int32, int32, int32, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p143.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn12113 github.com/syumai/phpwasm2go/p151.Fn12113
func Fn12113(*base.Module, int32, int32)

//go:linkname Fn12136 github.com/syumai/phpwasm2go/p146.Fn12136
func Fn12136(*base.Module, int32, int32) int32

//go:linkname Fn12148 github.com/syumai/phpwasm2go/p148.Fn12148
func Fn12148(*base.Module, int32, int32, int32)

//go:linkname Fn12155 github.com/syumai/phpwasm2go/p151.Fn12155
func Fn12155(*base.Module, int32, int32)

//go:linkname Fn12175 github.com/syumai/phpwasm2go/p97.Fn12175
func Fn12175(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12178 github.com/syumai/phpwasm2go/p141.Fn12178
func Fn12178(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12181 github.com/syumai/phpwasm2go/p146.Fn12181
func Fn12181(*base.Module, int32)

//go:linkname Fn12241 github.com/syumai/phpwasm2go/p104.Fn12241
func Fn12241(*base.Module, int32, int32) int32

//go:linkname Fn12320 github.com/syumai/phpwasm2go/p141.Fn12320
func Fn12320(*base.Module, int32)

//go:linkname Fn12322 github.com/syumai/phpwasm2go/p149.Fn12322
func Fn12322(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12325 github.com/syumai/phpwasm2go/p139.Fn12325
func Fn12325(*base.Module, int32, int32, int32)

//go:linkname Fn12327 github.com/syumai/phpwasm2go/p129.Fn12327
func Fn12327(*base.Module, int32) int32

//go:linkname Fn12328 github.com/syumai/phpwasm2go/p122.Fn12328
func Fn12328(*base.Module, int32, int32)

//go:linkname Fn12333 github.com/syumai/phpwasm2go/p126.Fn12333
func Fn12333(*base.Module, int32, int32)

//go:linkname Fn12336 github.com/syumai/phpwasm2go/p125.Fn12336
func Fn12336(*base.Module, int32, int32)

//go:linkname Fn12337 github.com/syumai/phpwasm2go/p79.Fn12337
func Fn12337(*base.Module, int32)

//go:linkname Fn12338 github.com/syumai/phpwasm2go/p93.Fn12338
func Fn12338(*base.Module, int32, int32)

//go:linkname Fn12339 github.com/syumai/phpwasm2go/p143.Fn12339
func Fn12339(*base.Module, int32)

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p150.Fn12340
func Fn12340(*base.Module, int32, int32) int32

//go:linkname Fn12344 github.com/syumai/phpwasm2go/p113.Fn12344
func Fn12344(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12351 github.com/syumai/phpwasm2go/p87.Fn12351
func Fn12351(*base.Module, int32)

//go:linkname Fn12355 github.com/syumai/phpwasm2go/p89.Fn12355
func Fn12355(*base.Module, int32, int32)

//go:linkname Fn12618 github.com/syumai/phpwasm2go/p147.Fn12618
func Fn12618(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p146.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p147.Fn12622
func Fn12622(*base.Module, int32, int32) int32

//go:linkname Fn12675 github.com/syumai/phpwasm2go/p100.Fn12675
func Fn12675(*base.Module, int32, int32, int32)

//go:linkname Fn12676 github.com/syumai/phpwasm2go/p120.Fn12676
func Fn12676(*base.Module, int32, int32)

//go:linkname Fn12677 github.com/syumai/phpwasm2go/p111.Fn12677
func Fn12677(*base.Module, int32, int32)

//go:linkname Fn12678 github.com/syumai/phpwasm2go/p123.Fn12678
func Fn12678(*base.Module, int32)

//go:linkname Fn12679 github.com/syumai/phpwasm2go/p118.Fn12679
func Fn12679(*base.Module, int32, int32, int32)

//go:linkname Fn12680 github.com/syumai/phpwasm2go/p130.Fn12680
func Fn12680(*base.Module, int32, int32)

//go:linkname Fn12681 github.com/syumai/phpwasm2go/p60.Fn12681
func Fn12681(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12682 github.com/syumai/phpwasm2go/p88.Fn12682
func Fn12682(*base.Module, int32)

//go:linkname Fn12683 github.com/syumai/phpwasm2go/p129.Fn12683
func Fn12683(*base.Module, int32)

//go:linkname Fn12685 github.com/syumai/phpwasm2go/p80.Fn12685
func Fn12685(*base.Module) int32

//go:linkname Fn12688 github.com/syumai/phpwasm2go/p126.Fn12688
func Fn12688(*base.Module, int32, int32, int32) int32

//go:linkname Fn12690 github.com/syumai/phpwasm2go/p131.Fn12690
func Fn12690(*base.Module, int32) int32

//go:linkname Fn12691 github.com/syumai/phpwasm2go/p61.Fn12691
func Fn12691(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12693 github.com/syumai/phpwasm2go/p107.Fn12693
func Fn12693(*base.Module, int32, int32) int32

//go:linkname Fn13617 github.com/syumai/phpwasm2go/p66.Fn13617
func Fn13617(*base.Module, int32, int32) int32

//go:linkname Fn13630 github.com/syumai/phpwasm2go/p149.Fn13630
func Fn13630(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p47.Fn20720
func Fn20720(*base.Module, int32, int32, int32) int32

//go:linkname Fn20721 github.com/syumai/phpwasm2go/p147.Fn20721
func Fn20721(*base.Module, int32, int32, int32) int32

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p151.Fn20723
func Fn20723(*base.Module, int32, int32)

//go:linkname Fn20754 github.com/syumai/phpwasm2go/p47.Fn20754
func Fn20754(*base.Module, int32, int32, int32) int32

//go:linkname Fn20758 github.com/syumai/phpwasm2go/p148.Fn20758
func Fn20758(*base.Module, int32, int32) int32

//go:linkname Fn20764 github.com/syumai/phpwasm2go/p119.Fn20764
func Fn20764(*base.Module, int32, int32) int32

//go:linkname Fn20769 github.com/syumai/phpwasm2go/p128.Fn20769
func Fn20769(*base.Module, int32)

//go:linkname Fn20777 github.com/syumai/phpwasm2go/p144.Fn20777
func Fn20777(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20783 github.com/syumai/phpwasm2go/p94.Fn20783
func Fn20783(*base.Module, int32, int32)

//go:linkname Fn21579 github.com/syumai/phpwasm2go/p149.Fn21579
func Fn21579(*base.Module, int32)

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p138.Fn21880
func Fn21880(*base.Module, int32, int32, int32) int32

//go:linkname Fn22150 github.com/syumai/phpwasm2go/p148.Fn22150
func Fn22150(*base.Module, int32) int32

//go:linkname Fn22158 github.com/syumai/phpwasm2go/p132.Fn22158
func Fn22158(*base.Module, int32, int32) int32

//go:linkname Fn22815 github.com/syumai/phpwasm2go/p5.Fn22815
func Fn22815(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22828 github.com/syumai/phpwasm2go/p5.Fn22828
func Fn22828(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22859 github.com/syumai/phpwasm2go/p5.Fn22859
func Fn22859(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22907 github.com/syumai/phpwasm2go/p133.Fn22907
func Fn22907(*base.Module, int32) int32

//go:linkname Fn22982 github.com/syumai/phpwasm2go/p142.Fn22982
func Fn22982(*base.Module, int32, int32, int32)

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23013 github.com/syumai/phpwasm2go/p133.Fn23013
func Fn23013(*base.Module, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23027 github.com/syumai/phpwasm2go/p151.Fn23027
func Fn23027(*base.Module, int32, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p150.Fn23033
func Fn23033(*base.Module, int32, int32, int32) int32

//go:linkname Fn23042 github.com/syumai/phpwasm2go/p142.Fn23042
func Fn23042(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p145.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23273 github.com/syumai/phpwasm2go/p142.Fn23273
func Fn23273(*base.Module, int32, int32, int32) int32

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p147.Fn23281
func Fn23281(*base.Module, int32, int32, int32) int32

//go:linkname Fn23393 github.com/syumai/phpwasm2go/p147.Fn23393
func Fn23393(*base.Module, int32, int32) int32

//go:linkname Fn23395 github.com/syumai/phpwasm2go/p150.Fn23395
func Fn23395(*base.Module, int32) int32

//go:linkname Fn23401 github.com/syumai/phpwasm2go/p151.Fn23401
func Fn23401(*base.Module, int32, int32, int32) int32

//go:linkname Fn24949 github.com/syumai/phpwasm2go/p87.Fn24949
func Fn24949(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24996 github.com/syumai/phpwasm2go/p106.Fn24996
func Fn24996(*base.Module, int32, int32) int32

//go:linkname Fn24997 github.com/syumai/phpwasm2go/p85.Fn24997
func Fn24997(*base.Module, int32, int32, int32) int32

//go:linkname Fn24998 github.com/syumai/phpwasm2go/p117.Fn24998
func Fn24998(*base.Module, int32) int32

//go:linkname Fn25000 github.com/syumai/phpwasm2go/p122.Fn25000
func Fn25000(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25001 github.com/syumai/phpwasm2go/p85.Fn25001
func Fn25001(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25002 github.com/syumai/phpwasm2go/p147.Fn25002
func Fn25002(*base.Module, int32, int32) int32

//go:linkname Fn26107 github.com/syumai/phpwasm2go/p151.Fn26107
func Fn26107(*base.Module)

//go:linkname Fn26181 github.com/syumai/phpwasm2go/p140.Fn26181
func Fn26181(*base.Module, float64, float64) float64

//go:linkname Fn26182 github.com/syumai/phpwasm2go/p40.Fn26182
func Fn26182(*base.Module, float64, int32) int32

//go:linkname Fn26183 github.com/syumai/phpwasm2go/p140.Fn26183
func Fn26183(*base.Module, float64, float64, int32) float64

//go:linkname Fn26252 github.com/syumai/phpwasm2go/p149.Fn26252
func Fn26252(*base.Module, int32, int32, int32) int32

//go:linkname Fn26262 github.com/syumai/phpwasm2go/p146.Fn26262
func Fn26262(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26288 github.com/syumai/phpwasm2go/p143.Fn26288
func Fn26288(*base.Module, int32, int32, int32) int32

//go:linkname Fn26299 github.com/syumai/phpwasm2go/p33.Fn26299
func Fn26299(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
