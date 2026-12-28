//go:build !arm64 && !amd64

package p8

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn428 github.com/syumai/phpwasm2go/p138.Fn428
func Fn428(*base.Module, int32) int32

//go:linkname Fn433 github.com/syumai/phpwasm2go/p142.Fn433
func Fn433(*base.Module, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p143.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn1455 github.com/syumai/phpwasm2go/p142.Fn1455
func Fn1455(*base.Module, int32)

//go:linkname Fn1456 github.com/syumai/phpwasm2go/p132.Fn1456
func Fn1456(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1460 github.com/syumai/phpwasm2go/p139.Fn1460
func Fn1460(*base.Module, int32)

//go:linkname Fn1461 github.com/syumai/phpwasm2go/p137.Fn1461
func Fn1461(*base.Module, int32)

//go:linkname Fn1462 github.com/syumai/phpwasm2go/p101.Fn1462
func Fn1462(*base.Module, int32, int32, int32)

//go:linkname Fn1463 github.com/syumai/phpwasm2go/p118.Fn1463
func Fn1463(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1464 github.com/syumai/phpwasm2go/p103.Fn1464
func Fn1464(*base.Module, int32, int32, int32)

//go:linkname Fn1465 github.com/syumai/phpwasm2go/p95.Fn1465
func Fn1465(*base.Module, int32, int32, int32) int32

//go:linkname Fn1466 github.com/syumai/phpwasm2go/p128.Fn1466
func Fn1466(*base.Module, int32)

//go:linkname Fn1467 github.com/syumai/phpwasm2go/p139.Fn1467
func Fn1467(*base.Module, int32, int32)

//go:linkname Fn3254 github.com/syumai/phpwasm2go/p141.Fn3254
func Fn3254(*base.Module, int32, int32) int32

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4704 github.com/syumai/phpwasm2go/p125.Fn4704
func Fn4704(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p83.Fn4706
func Fn4706(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4718 github.com/syumai/phpwasm2go/p100.Fn4718
func Fn4718(*base.Module, int32)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5007 github.com/syumai/phpwasm2go/p131.Fn5007
func Fn5007(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn12224 github.com/syumai/phpwasm2go/p12.Fn12224
func Fn12224(*base.Module, int32, int32, int32)

//go:linkname Fn12225 github.com/syumai/phpwasm2go/p94.Fn12225
func Fn12225(*base.Module, int32, int32)

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p18.Fn12226
func Fn12226(*base.Module, int32, int32)

//go:linkname Fn12228 github.com/syumai/phpwasm2go/p103.Fn12228
func Fn12228(*base.Module, int32, int32)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p109.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12250 github.com/syumai/phpwasm2go/p12.Fn12250
func Fn12250(*base.Module, int32, int32, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p129.Fn12251
func Fn12251(*base.Module, int32, int32)

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12306 github.com/syumai/phpwasm2go/p110.Fn12306
func Fn12306(*base.Module, int32) int32

//go:linkname Fn12347 github.com/syumai/phpwasm2go/p125.Fn12347
func Fn12347(*base.Module, int32)

//go:linkname Fn12376 github.com/syumai/phpwasm2go/p139.Fn12376
func Fn12376(*base.Module, int32, int32) int32

//go:linkname Fn12386 github.com/syumai/phpwasm2go/p140.Fn12386
func Fn12386(*base.Module, int32, int64) int32

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p45.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p65.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p122.Fn12415
func Fn12415(*base.Module, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p132.Fn12416
func Fn12416(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p109.Fn12417
func Fn12417(*base.Module, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p112.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12419 github.com/syumai/phpwasm2go/p67.Fn12419
func Fn12419(*base.Module, int32, int32)

//go:linkname Fn12421 github.com/syumai/phpwasm2go/p57.Fn12421
func Fn12421(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12422 github.com/syumai/phpwasm2go/p49.Fn12422
func Fn12422(*base.Module, int32, int32, int32) int32

//go:linkname Fn12423 github.com/syumai/phpwasm2go/p109.Fn12423
func Fn12423(*base.Module, int32, int32, int32)

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12429 github.com/syumai/phpwasm2go/p136.Fn12429
func Fn12429(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12432 github.com/syumai/phpwasm2go/p72.Fn12432
func Fn12432(*base.Module, int32, int32, int32)

//go:linkname Fn12434 github.com/syumai/phpwasm2go/p18.Fn12434
func Fn12434(*base.Module, int32, int32)

//go:linkname Fn12449 github.com/syumai/phpwasm2go/p125.Fn12449
func Fn12449(*base.Module, int32, int64, int32) int32

//go:linkname Fn12450 github.com/syumai/phpwasm2go/p112.Fn12450
func Fn12450(*base.Module, int32, int32, int32)

//go:linkname Fn12453 github.com/syumai/phpwasm2go/p59.Fn12453
func Fn12453(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p60.Fn12466
func Fn12466(*base.Module, int32, int32, int32) int32

//go:linkname Fn12477 github.com/syumai/phpwasm2go/p87.Fn12477
func Fn12477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12665 github.com/syumai/phpwasm2go/p18.Fn12665
func Fn12665(*base.Module, int32, int32)

//go:linkname Fn12666 github.com/syumai/phpwasm2go/p18.Fn12666
func Fn12666(*base.Module, int32, int32, int32)

//go:linkname Fn12667 github.com/syumai/phpwasm2go/p18.Fn12667
func Fn12667(*base.Module, int32, int32)

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p136.Fn12701
func Fn12701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12702 github.com/syumai/phpwasm2go/p136.Fn12702
func Fn12702(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12705 github.com/syumai/phpwasm2go/p65.Fn12705
func Fn12705(*base.Module, int32, int32) int32

//go:linkname Fn12708 github.com/syumai/phpwasm2go/p124.Fn12708
func Fn12708(*base.Module, int32) int32

//go:linkname Fn12766 github.com/syumai/phpwasm2go/p105.Fn12766
func Fn12766(*base.Module, int32, int32)

//go:linkname Fn12767 github.com/syumai/phpwasm2go/p64.Fn12767
func Fn12767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12769 github.com/syumai/phpwasm2go/p103.Fn12769
func Fn12769(*base.Module, int32, int32, int32)

//go:linkname Fn12770 github.com/syumai/phpwasm2go/p54.Fn12770
func Fn12770(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12771 github.com/syumai/phpwasm2go/p29.Fn12771
func Fn12771(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12772 github.com/syumai/phpwasm2go/p52.Fn12772
func Fn12772(*base.Module, int32, int32, int32)

//go:linkname Fn12773 github.com/syumai/phpwasm2go/p86.Fn12773
func Fn12773(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12774 github.com/syumai/phpwasm2go/p120.Fn12774
func Fn12774(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12775 github.com/syumai/phpwasm2go/p117.Fn12775
func Fn12775(*base.Module, int32, int32, int32) int32

//go:linkname Fn12777 github.com/syumai/phpwasm2go/p88.Fn12777
func Fn12777(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12778 github.com/syumai/phpwasm2go/p31.Fn12778
func Fn12778(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12779 github.com/syumai/phpwasm2go/p115.Fn12779
func Fn12779(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12780 github.com/syumai/phpwasm2go/p63.Fn12780
func Fn12780(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12781 github.com/syumai/phpwasm2go/p80.Fn12781
func Fn12781(*base.Module, int32, int32, int32)

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p27.Fn12782
func Fn12782(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12783 github.com/syumai/phpwasm2go/p9.Fn12783
func Fn12783(*base.Module, int32, int32, int32) int32

//go:linkname Fn12784 github.com/syumai/phpwasm2go/p142.Fn12784
func Fn12784(*base.Module, int32, int32, int32) int32

//go:linkname Fn12785 github.com/syumai/phpwasm2go/p124.Fn12785
func Fn12785(*base.Module, int32, int32)

//go:linkname Fn12786 github.com/syumai/phpwasm2go/p100.Fn12786
func Fn12786(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12787 github.com/syumai/phpwasm2go/p91.Fn12787
func Fn12787(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12788 github.com/syumai/phpwasm2go/p137.Fn12788
func Fn12788(*base.Module, int32, int32, int32) int32

//go:linkname Fn12789 github.com/syumai/phpwasm2go/p123.Fn12789
func Fn12789(*base.Module, int32, int32, int32)

//go:linkname Fn12791 github.com/syumai/phpwasm2go/p121.Fn12791
func Fn12791(*base.Module, int32, int32, int32)

//go:linkname Fn12792 github.com/syumai/phpwasm2go/p89.Fn12792
func Fn12792(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12793 github.com/syumai/phpwasm2go/p113.Fn12793
func Fn12793(*base.Module, int32, int32, int32)

//go:linkname Fn12794 github.com/syumai/phpwasm2go/p129.Fn12794
func Fn12794(*base.Module, int32, int32) int32

//go:linkname Fn12795 github.com/syumai/phpwasm2go/p87.Fn12795
func Fn12795(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12796 github.com/syumai/phpwasm2go/p139.Fn12796
func Fn12796(*base.Module, int32, int32) int32

//go:linkname Fn12797 github.com/syumai/phpwasm2go/p45.Fn12797
func Fn12797(*base.Module, int32, int32, int32)

//go:linkname Fn12798 github.com/syumai/phpwasm2go/p84.Fn12798
func Fn12798(*base.Module, int32, int32)

//go:linkname Fn12799 github.com/syumai/phpwasm2go/p119.Fn12799
func Fn12799(*base.Module, int32, int32, int32) int32

//go:linkname Fn12800 github.com/syumai/phpwasm2go/p17.Fn12800
func Fn12800(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12801 github.com/syumai/phpwasm2go/p100.Fn12801
func Fn12801(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12802 github.com/syumai/phpwasm2go/p20.Fn12802
func Fn12802(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12803 github.com/syumai/phpwasm2go/p106.Fn12803
func Fn12803(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12804 github.com/syumai/phpwasm2go/p90.Fn12804
func Fn12804(*base.Module, int32, int32, int32) int32

//go:linkname Fn12805 github.com/syumai/phpwasm2go/p118.Fn12805
func Fn12805(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12806 github.com/syumai/phpwasm2go/p135.Fn12806
func Fn12806(*base.Module, int32, int32) int32

//go:linkname Fn12807 github.com/syumai/phpwasm2go/p138.Fn12807
func Fn12807(*base.Module, int32, int32, int32)

//go:linkname Fn12808 github.com/syumai/phpwasm2go/p127.Fn12808
func Fn12808(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12809 github.com/syumai/phpwasm2go/p119.Fn12809
func Fn12809(*base.Module, int32, int32, int32)

//go:linkname Fn12810 github.com/syumai/phpwasm2go/p138.Fn12810
func Fn12810(*base.Module, int32, int32, int32)

//go:linkname Fn12811 github.com/syumai/phpwasm2go/p127.Fn12811
func Fn12811(*base.Module, int32, int32, int32) int32

//go:linkname Fn12812 github.com/syumai/phpwasm2go/p105.Fn12812
func Fn12812(*base.Module, int32, int32, int32) int32

//go:linkname Fn12813 github.com/syumai/phpwasm2go/p140.Fn12813
func Fn12813(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12814 github.com/syumai/phpwasm2go/p106.Fn12814
func Fn12814(*base.Module, int32, int32)

//go:linkname Fn12817 github.com/syumai/phpwasm2go/p140.Fn12817
func Fn12817(*base.Module, int32, int32, int32)

//go:linkname Fn12818 github.com/syumai/phpwasm2go/p130.Fn12818
func Fn12818(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12819 github.com/syumai/phpwasm2go/p89.Fn12819
func Fn12819(*base.Module, int32, int32, int32)

//go:linkname Fn12820 github.com/syumai/phpwasm2go/p7.Fn12820
func Fn12820(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12821 github.com/syumai/phpwasm2go/p66.Fn12821
func Fn12821(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12822 github.com/syumai/phpwasm2go/p58.Fn12822
func Fn12822(*base.Module, int32, int32, int32)

//go:linkname Fn12823 github.com/syumai/phpwasm2go/p60.Fn12823
func Fn12823(*base.Module, int32, int32, int32)

//go:linkname Fn12824 github.com/syumai/phpwasm2go/p87.Fn12824
func Fn12824(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12825 github.com/syumai/phpwasm2go/p82.Fn12825
func Fn12825(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12826 github.com/syumai/phpwasm2go/p69.Fn12826
func Fn12826(*base.Module, int32, int32)

//go:linkname Fn12827 github.com/syumai/phpwasm2go/p74.Fn12827
func Fn12827(*base.Module, int32, int32, int32) int32

//go:linkname Fn12828 github.com/syumai/phpwasm2go/p103.Fn12828
func Fn12828(*base.Module, int32, int32, int32)

//go:linkname Fn12829 github.com/syumai/phpwasm2go/p133.Fn12829
func Fn12829(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12830 github.com/syumai/phpwasm2go/p102.Fn12830
func Fn12830(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12831 github.com/syumai/phpwasm2go/p141.Fn12831
func Fn12831(*base.Module, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p112.Fn12833
func Fn12833(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12835 github.com/syumai/phpwasm2go/p136.Fn12835
func Fn12835(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p95.Fn12836
func Fn12836(*base.Module, int32, int32) int32

//go:linkname Fn12837 github.com/syumai/phpwasm2go/p87.Fn12837
func Fn12837(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12838 github.com/syumai/phpwasm2go/p138.Fn12838
func Fn12838(*base.Module, int32, int32, int32)

//go:linkname Fn12839 github.com/syumai/phpwasm2go/p138.Fn12839
func Fn12839(*base.Module, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p137.Fn12840
func Fn12840(*base.Module, int32, int32, int32) int32

//go:linkname Fn12841 github.com/syumai/phpwasm2go/p140.Fn12841
func Fn12841(*base.Module, int32, int32)

//go:linkname Fn12842 github.com/syumai/phpwasm2go/p128.Fn12842
func Fn12842(*base.Module, int32)

//go:linkname Fn12843 github.com/syumai/phpwasm2go/p101.Fn12843
func Fn12843(*base.Module, int32, int32, int32) int32

//go:linkname Fn12851 github.com/syumai/phpwasm2go/p112.Fn12851
func Fn12851(*base.Module, int32, int32, int32)

//go:linkname Fn12852 github.com/syumai/phpwasm2go/p135.Fn12852
func Fn12852(*base.Module, int32, int32)

//go:linkname Fn12853 github.com/syumai/phpwasm2go/p111.Fn12853
func Fn12853(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12858 github.com/syumai/phpwasm2go/p108.Fn12858
func Fn12858(*base.Module, int32, int32) int32

//go:linkname Fn12863 github.com/syumai/phpwasm2go/p126.Fn12863
func Fn12863(*base.Module, int32, int32)

//go:linkname Fn12866 github.com/syumai/phpwasm2go/p124.Fn12866
func Fn12866(*base.Module, int32, int32, int32)

//go:linkname Fn12867 github.com/syumai/phpwasm2go/p72.Fn12867
func Fn12867(*base.Module, int32, int32) int32

//go:linkname Fn12868 github.com/syumai/phpwasm2go/p112.Fn12868
func Fn12868(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12870 github.com/syumai/phpwasm2go/p84.Fn12870
func Fn12870(*base.Module, int32, int32)

//go:linkname Fn12871 github.com/syumai/phpwasm2go/p113.Fn12871
func Fn12871(*base.Module, int32, int32, int32)

//go:linkname Fn12872 github.com/syumai/phpwasm2go/p38.Fn12872
func Fn12872(*base.Module, int32, int32, int32) int32

//go:linkname Fn12873 github.com/syumai/phpwasm2go/p38.Fn12873
func Fn12873(*base.Module, int32, int32, int32) int32

//go:linkname Fn12876 github.com/syumai/phpwasm2go/p100.Fn12876
func Fn12876(*base.Module, int32, int32, int32) int32

//go:linkname Fn12888 github.com/syumai/phpwasm2go/p113.Fn12888
func Fn12888(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12911 github.com/syumai/phpwasm2go/p95.Fn12911
func Fn12911(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p97.Fn12935
func Fn12935(*base.Module, int32) int32

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p137.Fn12936
func Fn12936(*base.Module, int32, int32)

//go:linkname Fn12942 github.com/syumai/phpwasm2go/p78.Fn12942
func Fn12942(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p133.Fn12977
func Fn12977(*base.Module, int32, int32, int32)

//go:linkname Fn12984 github.com/syumai/phpwasm2go/p88.Fn12984
func Fn12984(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p38.Fn12985
func Fn12985(*base.Module, int32, int32, int32) int32

//go:linkname Fn12989 github.com/syumai/phpwasm2go/p100.Fn12989
func Fn12989(*base.Module, int32, int32, int32) int32

//go:linkname Fn12990 github.com/syumai/phpwasm2go/p101.Fn12990
func Fn12990(*base.Module, int32, int32) int32

//go:linkname Fn12991 github.com/syumai/phpwasm2go/p130.Fn12991
func Fn12991(*base.Module, int32, int32, int32)

//go:linkname Fn12992 github.com/syumai/phpwasm2go/p135.Fn12992
func Fn12992(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12993 github.com/syumai/phpwasm2go/p111.Fn12993
func Fn12993(*base.Module, int32, int32, int32) int32

//go:linkname Fn12994 github.com/syumai/phpwasm2go/p118.Fn12994
func Fn12994(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12995 github.com/syumai/phpwasm2go/p140.Fn12995
func Fn12995(*base.Module, int32, int32, int32)

//go:linkname Fn12997 github.com/syumai/phpwasm2go/p97.Fn12997
func Fn12997(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32)

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24565 github.com/syumai/phpwasm2go/p30.Fn24565
func Fn24565(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
