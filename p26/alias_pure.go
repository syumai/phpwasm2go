//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2821 github.com/syumai/phpwasm2go/p133.Fn2821
func Fn2821(*base.Module, int32, int32, int32)

//go:linkname Fn3483 github.com/syumai/phpwasm2go/p149.Fn3483
func Fn3483(*base.Module, int32, int32) int32

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p148.Fn3861
func Fn3861(*base.Module, int32, int32)

//go:linkname Fn3862 github.com/syumai/phpwasm2go/p148.Fn3862
func Fn3862(*base.Module, int32, int32, int32)

//go:linkname Fn3912 github.com/syumai/phpwasm2go/p149.Fn3912
func Fn3912(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3913 github.com/syumai/phpwasm2go/p149.Fn3913
func Fn3913(*base.Module, int32)

//go:linkname Fn3914 github.com/syumai/phpwasm2go/p131.Fn3914
func Fn3914(*base.Module, int32, int32) int32

//go:linkname Fn3922 github.com/syumai/phpwasm2go/p150.Fn3922
func Fn3922(*base.Module, int32, int32) int32

//go:linkname Fn4907 github.com/syumai/phpwasm2go/p149.Fn4907
func Fn4907(*base.Module, int32, int32) int32

//go:linkname Fn4912 github.com/syumai/phpwasm2go/p150.Fn4912
func Fn4912(*base.Module, int32, int32)

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p141.Fn4914
func Fn4914(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4915 github.com/syumai/phpwasm2go/p142.Fn4915
func Fn4915(*base.Module, int32, int32, int32) int32

//go:linkname Fn4916 github.com/syumai/phpwasm2go/p139.Fn4916
func Fn4916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5525 github.com/syumai/phpwasm2go/p151.Fn5525
func Fn5525(*base.Module, int32) int32

//go:linkname Fn5526 github.com/syumai/phpwasm2go/p151.Fn5526
func Fn5526(*base.Module, int32, int32) int32

//go:linkname Fn5528 github.com/syumai/phpwasm2go/p151.Fn5528
func Fn5528(*base.Module, int32) int32

//go:linkname Fn7522 github.com/syumai/phpwasm2go/p150.Fn7522
func Fn7522(*base.Module, int32, int32) int32

//go:linkname Fn8425 github.com/syumai/phpwasm2go/p125.Fn8425
func Fn8425(*base.Module, int32, int32, int32) int32

//go:linkname Fn8427 github.com/syumai/phpwasm2go/p107.Fn8427
func Fn8427(*base.Module, int32, int32) int32

//go:linkname Fn8428 github.com/syumai/phpwasm2go/p127.Fn8428
func Fn8428(*base.Module, int32, int32)

//go:linkname Fn8429 github.com/syumai/phpwasm2go/p123.Fn8429
func Fn8429(*base.Module, int32, int32, int32)

//go:linkname Fn8430 github.com/syumai/phpwasm2go/p139.Fn8430
func Fn8430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8639 github.com/syumai/phpwasm2go/p150.Fn8639
func Fn8639(*base.Module, int32)

//go:linkname Fn8640 github.com/syumai/phpwasm2go/p151.Fn8640
func Fn8640(*base.Module, int32, int32)

//go:linkname Fn8642 github.com/syumai/phpwasm2go/p150.Fn8642
func Fn8642(*base.Module, int32)

//go:linkname Fn8646 github.com/syumai/phpwasm2go/p143.Fn8646
func Fn8646(*base.Module, int32, int32) int32

//go:linkname Fn8647 github.com/syumai/phpwasm2go/p147.Fn8647
func Fn8647(*base.Module, int32, int32, int32) int32

//go:linkname Fn8649 github.com/syumai/phpwasm2go/p129.Fn8649
func Fn8649(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8650 github.com/syumai/phpwasm2go/p151.Fn8650
func Fn8650(*base.Module, int32, int32) int32

//go:linkname Fn8651 github.com/syumai/phpwasm2go/p135.Fn8651
func Fn8651(*base.Module, int32, int32, int32) int32

//go:linkname Fn8652 github.com/syumai/phpwasm2go/p148.Fn8652
func Fn8652(*base.Module, int32, int32) int32

//go:linkname Fn8653 github.com/syumai/phpwasm2go/p68.Fn8653
func Fn8653(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8654 github.com/syumai/phpwasm2go/p136.Fn8654
func Fn8654(*base.Module, int32, int32, int32) int32

//go:linkname Fn8657 github.com/syumai/phpwasm2go/p148.Fn8657
func Fn8657(*base.Module, int32, int32, int32) int32

//go:linkname Fn8658 github.com/syumai/phpwasm2go/p143.Fn8658
func Fn8658(*base.Module, int32, int32, int32) int32

//go:linkname Fn8659 github.com/syumai/phpwasm2go/p143.Fn8659
func Fn8659(*base.Module, int32, int32) int32

//go:linkname Fn8661 github.com/syumai/phpwasm2go/p151.Fn8661
func Fn8661(*base.Module, int32, int32, int32) int32

//go:linkname Fn8662 github.com/syumai/phpwasm2go/p118.Fn8662
func Fn8662(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32) int32

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9622 github.com/syumai/phpwasm2go/p151.Fn9622
func Fn9622(*base.Module, int32, int32, int32)

//go:linkname Fn9627 github.com/syumai/phpwasm2go/p151.Fn9627
func Fn9627(*base.Module, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p151.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p150.Fn9708
func Fn9708(*base.Module, int32, int32, int32) int32

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p145.Fn9710
func Fn9710(*base.Module, int32, int32, int32)

//go:linkname Fn9712 github.com/syumai/phpwasm2go/p152.Fn9712
func Fn9712(*base.Module, int32) int32

//go:linkname Fn9720 github.com/syumai/phpwasm2go/p61.Fn9720
func Fn9720(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p149.Fn9732
func Fn9732(*base.Module, int32, int32)

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p101.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p141.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10143 github.com/syumai/phpwasm2go/p126.Fn10143
func Fn10143(*base.Module, int32, int32, int32) int32

//go:linkname Fn10145 github.com/syumai/phpwasm2go/p105.Fn10145
func Fn10145(*base.Module, int32, int32, int32)

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10197 github.com/syumai/phpwasm2go/p150.Fn10197
func Fn10197(*base.Module) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p131.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10226 github.com/syumai/phpwasm2go/p112.Fn10226
func Fn10226(*base.Module) int32

//go:linkname Fn11381 github.com/syumai/phpwasm2go/p99.Fn11381
func Fn11381(*base.Module, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11460 github.com/syumai/phpwasm2go/p146.Fn11460
func Fn11460(*base.Module, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11498 github.com/syumai/phpwasm2go/p96.Fn11498
func Fn11498(*base.Module, int32)

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p93.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p150.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p128.Fn11809
func Fn11809(*base.Module, int32)

//go:linkname Fn11863 github.com/syumai/phpwasm2go/p128.Fn11863
func Fn11863(*base.Module, int32) int32

//go:linkname Fn11870 github.com/syumai/phpwasm2go/p124.Fn11870
func Fn11870(*base.Module, int32) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12034 github.com/syumai/phpwasm2go/p91.Fn12034
func Fn12034(*base.Module, float64, int32, int32, int32, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12038 github.com/syumai/phpwasm2go/p143.Fn12038
func Fn12038(*base.Module, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn12114 github.com/syumai/phpwasm2go/p151.Fn12114
func Fn12114(*base.Module, int32, int32)

//go:linkname Fn12137 github.com/syumai/phpwasm2go/p146.Fn12137
func Fn12137(*base.Module, int32, int32) int32

//go:linkname Fn12149 github.com/syumai/phpwasm2go/p148.Fn12149
func Fn12149(*base.Module, int32, int32, int32)

//go:linkname Fn12156 github.com/syumai/phpwasm2go/p151.Fn12156
func Fn12156(*base.Module, int32, int32)

//go:linkname Fn12176 github.com/syumai/phpwasm2go/p97.Fn12176
func Fn12176(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12179 github.com/syumai/phpwasm2go/p141.Fn12179
func Fn12179(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12182 github.com/syumai/phpwasm2go/p146.Fn12182
func Fn12182(*base.Module, int32)

//go:linkname Fn12242 github.com/syumai/phpwasm2go/p104.Fn12242
func Fn12242(*base.Module, int32, int32) int32

//go:linkname Fn12321 github.com/syumai/phpwasm2go/p141.Fn12321
func Fn12321(*base.Module, int32)

//go:linkname Fn12323 github.com/syumai/phpwasm2go/p149.Fn12323
func Fn12323(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p139.Fn12326
func Fn12326(*base.Module, int32, int32, int32)

//go:linkname Fn12328 github.com/syumai/phpwasm2go/p129.Fn12328
func Fn12328(*base.Module, int32) int32

//go:linkname Fn12329 github.com/syumai/phpwasm2go/p122.Fn12329
func Fn12329(*base.Module, int32, int32)

//go:linkname Fn12334 github.com/syumai/phpwasm2go/p126.Fn12334
func Fn12334(*base.Module, int32, int32)

//go:linkname Fn12337 github.com/syumai/phpwasm2go/p125.Fn12337
func Fn12337(*base.Module, int32, int32)

//go:linkname Fn12338 github.com/syumai/phpwasm2go/p79.Fn12338
func Fn12338(*base.Module, int32)

//go:linkname Fn12339 github.com/syumai/phpwasm2go/p93.Fn12339
func Fn12339(*base.Module, int32, int32)

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p144.Fn12340
func Fn12340(*base.Module, int32)

//go:linkname Fn12341 github.com/syumai/phpwasm2go/p150.Fn12341
func Fn12341(*base.Module, int32, int32) int32

//go:linkname Fn12345 github.com/syumai/phpwasm2go/p113.Fn12345
func Fn12345(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12352 github.com/syumai/phpwasm2go/p87.Fn12352
func Fn12352(*base.Module, int32)

//go:linkname Fn12356 github.com/syumai/phpwasm2go/p89.Fn12356
func Fn12356(*base.Module, int32, int32)

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p147.Fn12619
func Fn12619(*base.Module, int32, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p147.Fn12623
func Fn12623(*base.Module, int32, int32) int32

//go:linkname Fn12676 github.com/syumai/phpwasm2go/p100.Fn12676
func Fn12676(*base.Module, int32, int32, int32)

//go:linkname Fn12677 github.com/syumai/phpwasm2go/p120.Fn12677
func Fn12677(*base.Module, int32, int32)

//go:linkname Fn12678 github.com/syumai/phpwasm2go/p111.Fn12678
func Fn12678(*base.Module, int32, int32)

//go:linkname Fn12679 github.com/syumai/phpwasm2go/p123.Fn12679
func Fn12679(*base.Module, int32)

//go:linkname Fn12680 github.com/syumai/phpwasm2go/p118.Fn12680
func Fn12680(*base.Module, int32, int32, int32)

//go:linkname Fn12681 github.com/syumai/phpwasm2go/p130.Fn12681
func Fn12681(*base.Module, int32, int32)

//go:linkname Fn12682 github.com/syumai/phpwasm2go/p60.Fn12682
func Fn12682(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12683 github.com/syumai/phpwasm2go/p88.Fn12683
func Fn12683(*base.Module, int32)

//go:linkname Fn12684 github.com/syumai/phpwasm2go/p129.Fn12684
func Fn12684(*base.Module, int32)

//go:linkname Fn12686 github.com/syumai/phpwasm2go/p80.Fn12686
func Fn12686(*base.Module) int32

//go:linkname Fn12689 github.com/syumai/phpwasm2go/p126.Fn12689
func Fn12689(*base.Module, int32, int32, int32) int32

//go:linkname Fn12691 github.com/syumai/phpwasm2go/p131.Fn12691
func Fn12691(*base.Module, int32) int32

//go:linkname Fn12692 github.com/syumai/phpwasm2go/p61.Fn12692
func Fn12692(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12694 github.com/syumai/phpwasm2go/p107.Fn12694
func Fn12694(*base.Module, int32, int32) int32

//go:linkname Fn13618 github.com/syumai/phpwasm2go/p66.Fn13618
func Fn13618(*base.Module, int32, int32) int32

//go:linkname Fn13631 github.com/syumai/phpwasm2go/p149.Fn13631
func Fn13631(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20721 github.com/syumai/phpwasm2go/p47.Fn20721
func Fn20721(*base.Module, int32, int32, int32) int32

//go:linkname Fn20722 github.com/syumai/phpwasm2go/p147.Fn20722
func Fn20722(*base.Module, int32, int32, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p151.Fn20724
func Fn20724(*base.Module, int32, int32)

//go:linkname Fn20755 github.com/syumai/phpwasm2go/p47.Fn20755
func Fn20755(*base.Module, int32, int32, int32) int32

//go:linkname Fn20759 github.com/syumai/phpwasm2go/p148.Fn20759
func Fn20759(*base.Module, int32, int32) int32

//go:linkname Fn20765 github.com/syumai/phpwasm2go/p119.Fn20765
func Fn20765(*base.Module, int32, int32) int32

//go:linkname Fn20770 github.com/syumai/phpwasm2go/p128.Fn20770
func Fn20770(*base.Module, int32)

//go:linkname Fn20778 github.com/syumai/phpwasm2go/p144.Fn20778
func Fn20778(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20784 github.com/syumai/phpwasm2go/p94.Fn20784
func Fn20784(*base.Module, int32, int32)

//go:linkname Fn21580 github.com/syumai/phpwasm2go/p149.Fn21580
func Fn21580(*base.Module, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p138.Fn21881
func Fn21881(*base.Module, int32, int32, int32) int32

//go:linkname Fn22151 github.com/syumai/phpwasm2go/p148.Fn22151
func Fn22151(*base.Module, int32) int32

//go:linkname Fn22159 github.com/syumai/phpwasm2go/p132.Fn22159
func Fn22159(*base.Module, int32, int32) int32

//go:linkname Fn22816 github.com/syumai/phpwasm2go/p5.Fn22816
func Fn22816(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22829 github.com/syumai/phpwasm2go/p5.Fn22829
func Fn22829(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22860 github.com/syumai/phpwasm2go/p5.Fn22860
func Fn22860(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22908 github.com/syumai/phpwasm2go/p133.Fn22908
func Fn22908(*base.Module, int32) int32

//go:linkname Fn22983 github.com/syumai/phpwasm2go/p142.Fn22983
func Fn22983(*base.Module, int32, int32, int32)

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p133.Fn23014
func Fn23014(*base.Module, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23028 github.com/syumai/phpwasm2go/p151.Fn23028
func Fn23028(*base.Module, int32, int32) int32

//go:linkname Fn23034 github.com/syumai/phpwasm2go/p150.Fn23034
func Fn23034(*base.Module, int32, int32, int32) int32

//go:linkname Fn23043 github.com/syumai/phpwasm2go/p142.Fn23043
func Fn23043(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p144.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23058 github.com/syumai/phpwasm2go/p145.Fn23058
func Fn23058(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23274 github.com/syumai/phpwasm2go/p142.Fn23274
func Fn23274(*base.Module, int32, int32, int32) int32

//go:linkname Fn23282 github.com/syumai/phpwasm2go/p147.Fn23282
func Fn23282(*base.Module, int32, int32, int32) int32

//go:linkname Fn23394 github.com/syumai/phpwasm2go/p148.Fn23394
func Fn23394(*base.Module, int32, int32) int32

//go:linkname Fn23396 github.com/syumai/phpwasm2go/p150.Fn23396
func Fn23396(*base.Module, int32) int32

//go:linkname Fn23402 github.com/syumai/phpwasm2go/p151.Fn23402
func Fn23402(*base.Module, int32, int32, int32) int32

//go:linkname Fn24950 github.com/syumai/phpwasm2go/p87.Fn24950
func Fn24950(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24997 github.com/syumai/phpwasm2go/p106.Fn24997
func Fn24997(*base.Module, int32, int32) int32

//go:linkname Fn24998 github.com/syumai/phpwasm2go/p85.Fn24998
func Fn24998(*base.Module, int32, int32, int32) int32

//go:linkname Fn24999 github.com/syumai/phpwasm2go/p117.Fn24999
func Fn24999(*base.Module, int32) int32

//go:linkname Fn25001 github.com/syumai/phpwasm2go/p122.Fn25001
func Fn25001(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25002 github.com/syumai/phpwasm2go/p85.Fn25002
func Fn25002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25003 github.com/syumai/phpwasm2go/p147.Fn25003
func Fn25003(*base.Module, int32, int32) int32

//go:linkname Fn26108 github.com/syumai/phpwasm2go/p151.Fn26108
func Fn26108(*base.Module)

//go:linkname Fn26182 github.com/syumai/phpwasm2go/p140.Fn26182
func Fn26182(*base.Module, float64, float64) float64

//go:linkname Fn26183 github.com/syumai/phpwasm2go/p40.Fn26183
func Fn26183(*base.Module, float64, int32) int32

//go:linkname Fn26184 github.com/syumai/phpwasm2go/p140.Fn26184
func Fn26184(*base.Module, float64, float64, int32) float64

//go:linkname Fn26253 github.com/syumai/phpwasm2go/p149.Fn26253
func Fn26253(*base.Module, int32, int32, int32) int32

//go:linkname Fn26263 github.com/syumai/phpwasm2go/p146.Fn26263
func Fn26263(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26289 github.com/syumai/phpwasm2go/p143.Fn26289
func Fn26289(*base.Module, int32, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p33.Fn26300
func Fn26300(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
