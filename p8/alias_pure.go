//go:build !arm64 && !amd64

package p8

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn430 github.com/syumai/phpwasm2go/p138.Fn430
func Fn430(*base.Module, int32) int32

//go:linkname Fn435 github.com/syumai/phpwasm2go/p142.Fn435
func Fn435(*base.Module, int32) int32

//go:linkname Fn436 github.com/syumai/phpwasm2go/p143.Fn436
func Fn436(*base.Module, int32)

//go:linkname Fn1457 github.com/syumai/phpwasm2go/p142.Fn1457
func Fn1457(*base.Module, int32)

//go:linkname Fn1458 github.com/syumai/phpwasm2go/p132.Fn1458
func Fn1458(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1462 github.com/syumai/phpwasm2go/p139.Fn1462
func Fn1462(*base.Module, int32)

//go:linkname Fn1463 github.com/syumai/phpwasm2go/p137.Fn1463
func Fn1463(*base.Module, int32)

//go:linkname Fn1464 github.com/syumai/phpwasm2go/p101.Fn1464
func Fn1464(*base.Module, int32, int32, int32)

//go:linkname Fn1465 github.com/syumai/phpwasm2go/p118.Fn1465
func Fn1465(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1466 github.com/syumai/phpwasm2go/p103.Fn1466
func Fn1466(*base.Module, int32, int32, int32)

//go:linkname Fn1467 github.com/syumai/phpwasm2go/p95.Fn1467
func Fn1467(*base.Module, int32, int32, int32) int32

//go:linkname Fn1468 github.com/syumai/phpwasm2go/p128.Fn1468
func Fn1468(*base.Module, int32)

//go:linkname Fn1469 github.com/syumai/phpwasm2go/p139.Fn1469
func Fn1469(*base.Module, int32, int32)

//go:linkname Fn3256 github.com/syumai/phpwasm2go/p141.Fn3256
func Fn3256(*base.Module, int32, int32) int32

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p132.Fn4706
func Fn4706(*base.Module, int32)

//go:linkname Fn4708 github.com/syumai/phpwasm2go/p83.Fn4708
func Fn4708(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p100.Fn4720
func Fn4720(*base.Module, int32)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p12.Fn12226
func Fn12226(*base.Module, int32, int32, int32)

//go:linkname Fn12227 github.com/syumai/phpwasm2go/p94.Fn12227
func Fn12227(*base.Module, int32, int32)

//go:linkname Fn12228 github.com/syumai/phpwasm2go/p18.Fn12228
func Fn12228(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p103.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12232 github.com/syumai/phpwasm2go/p18.Fn12232
func Fn12232(*base.Module, int32, int32)

//go:linkname Fn12233 github.com/syumai/phpwasm2go/p109.Fn12233
func Fn12233(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12252 github.com/syumai/phpwasm2go/p12.Fn12252
func Fn12252(*base.Module, int32, int32, int64) int32

//go:linkname Fn12253 github.com/syumai/phpwasm2go/p129.Fn12253
func Fn12253(*base.Module, int32, int32)

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12308 github.com/syumai/phpwasm2go/p110.Fn12308
func Fn12308(*base.Module, int32) int32

//go:linkname Fn12349 github.com/syumai/phpwasm2go/p125.Fn12349
func Fn12349(*base.Module, int32)

//go:linkname Fn12378 github.com/syumai/phpwasm2go/p139.Fn12378
func Fn12378(*base.Module, int32, int32) int32

//go:linkname Fn12388 github.com/syumai/phpwasm2go/p140.Fn12388
func Fn12388(*base.Module, int32, int64) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p45.Fn12412
func Fn12412(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p142.Fn12414
func Fn12414(*base.Module, int32, int32, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p65.Fn12416
func Fn12416(*base.Module, int32, int32) int32

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p122.Fn12417
func Fn12417(*base.Module, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p132.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12419 github.com/syumai/phpwasm2go/p109.Fn12419
func Fn12419(*base.Module, int32) int32

//go:linkname Fn12420 github.com/syumai/phpwasm2go/p112.Fn12420
func Fn12420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12421 github.com/syumai/phpwasm2go/p68.Fn12421
func Fn12421(*base.Module, int32, int32)

//go:linkname Fn12423 github.com/syumai/phpwasm2go/p57.Fn12423
func Fn12423(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12424 github.com/syumai/phpwasm2go/p49.Fn12424
func Fn12424(*base.Module, int32, int32, int32) int32

//go:linkname Fn12425 github.com/syumai/phpwasm2go/p109.Fn12425
func Fn12425(*base.Module, int32, int32, int32)

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12431 github.com/syumai/phpwasm2go/p136.Fn12431
func Fn12431(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12434 github.com/syumai/phpwasm2go/p72.Fn12434
func Fn12434(*base.Module, int32, int32, int32)

//go:linkname Fn12436 github.com/syumai/phpwasm2go/p18.Fn12436
func Fn12436(*base.Module, int32, int32)

//go:linkname Fn12451 github.com/syumai/phpwasm2go/p125.Fn12451
func Fn12451(*base.Module, int32, int64, int32) int32

//go:linkname Fn12452 github.com/syumai/phpwasm2go/p112.Fn12452
func Fn12452(*base.Module, int32, int32, int32)

//go:linkname Fn12455 github.com/syumai/phpwasm2go/p59.Fn12455
func Fn12455(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12468 github.com/syumai/phpwasm2go/p60.Fn12468
func Fn12468(*base.Module, int32, int32, int32) int32

//go:linkname Fn12479 github.com/syumai/phpwasm2go/p87.Fn12479
func Fn12479(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12667 github.com/syumai/phpwasm2go/p18.Fn12667
func Fn12667(*base.Module, int32, int32)

//go:linkname Fn12668 github.com/syumai/phpwasm2go/p18.Fn12668
func Fn12668(*base.Module, int32, int32, int32)

//go:linkname Fn12669 github.com/syumai/phpwasm2go/p18.Fn12669
func Fn12669(*base.Module, int32, int32)

//go:linkname Fn12703 github.com/syumai/phpwasm2go/p136.Fn12703
func Fn12703(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12704 github.com/syumai/phpwasm2go/p136.Fn12704
func Fn12704(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12707 github.com/syumai/phpwasm2go/p65.Fn12707
func Fn12707(*base.Module, int32, int32) int32

//go:linkname Fn12710 github.com/syumai/phpwasm2go/p124.Fn12710
func Fn12710(*base.Module, int32) int32

//go:linkname Fn12768 github.com/syumai/phpwasm2go/p105.Fn12768
func Fn12768(*base.Module, int32, int32)

//go:linkname Fn12769 github.com/syumai/phpwasm2go/p64.Fn12769
func Fn12769(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12771 github.com/syumai/phpwasm2go/p103.Fn12771
func Fn12771(*base.Module, int32, int32, int32)

//go:linkname Fn12772 github.com/syumai/phpwasm2go/p54.Fn12772
func Fn12772(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12773 github.com/syumai/phpwasm2go/p29.Fn12773
func Fn12773(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12774 github.com/syumai/phpwasm2go/p52.Fn12774
func Fn12774(*base.Module, int32, int32, int32)

//go:linkname Fn12775 github.com/syumai/phpwasm2go/p86.Fn12775
func Fn12775(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12776 github.com/syumai/phpwasm2go/p120.Fn12776
func Fn12776(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12777 github.com/syumai/phpwasm2go/p117.Fn12777
func Fn12777(*base.Module, int32, int32, int32) int32

//go:linkname Fn12779 github.com/syumai/phpwasm2go/p88.Fn12779
func Fn12779(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12780 github.com/syumai/phpwasm2go/p31.Fn12780
func Fn12780(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12781 github.com/syumai/phpwasm2go/p115.Fn12781
func Fn12781(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12782 github.com/syumai/phpwasm2go/p63.Fn12782
func Fn12782(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12783 github.com/syumai/phpwasm2go/p80.Fn12783
func Fn12783(*base.Module, int32, int32, int32)

//go:linkname Fn12784 github.com/syumai/phpwasm2go/p27.Fn12784
func Fn12784(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12785 github.com/syumai/phpwasm2go/p9.Fn12785
func Fn12785(*base.Module, int32, int32, int32) int32

//go:linkname Fn12786 github.com/syumai/phpwasm2go/p142.Fn12786
func Fn12786(*base.Module, int32, int32, int32) int32

//go:linkname Fn12787 github.com/syumai/phpwasm2go/p124.Fn12787
func Fn12787(*base.Module, int32, int32)

//go:linkname Fn12788 github.com/syumai/phpwasm2go/p100.Fn12788
func Fn12788(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12789 github.com/syumai/phpwasm2go/p91.Fn12789
func Fn12789(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12790 github.com/syumai/phpwasm2go/p137.Fn12790
func Fn12790(*base.Module, int32, int32, int32) int32

//go:linkname Fn12791 github.com/syumai/phpwasm2go/p123.Fn12791
func Fn12791(*base.Module, int32, int32, int32)

//go:linkname Fn12793 github.com/syumai/phpwasm2go/p121.Fn12793
func Fn12793(*base.Module, int32, int32, int32)

//go:linkname Fn12794 github.com/syumai/phpwasm2go/p89.Fn12794
func Fn12794(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12795 github.com/syumai/phpwasm2go/p113.Fn12795
func Fn12795(*base.Module, int32, int32, int32)

//go:linkname Fn12796 github.com/syumai/phpwasm2go/p129.Fn12796
func Fn12796(*base.Module, int32, int32) int32

//go:linkname Fn12797 github.com/syumai/phpwasm2go/p87.Fn12797
func Fn12797(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12798 github.com/syumai/phpwasm2go/p139.Fn12798
func Fn12798(*base.Module, int32, int32) int32

//go:linkname Fn12799 github.com/syumai/phpwasm2go/p45.Fn12799
func Fn12799(*base.Module, int32, int32, int32)

//go:linkname Fn12800 github.com/syumai/phpwasm2go/p84.Fn12800
func Fn12800(*base.Module, int32, int32)

//go:linkname Fn12801 github.com/syumai/phpwasm2go/p119.Fn12801
func Fn12801(*base.Module, int32, int32, int32) int32

//go:linkname Fn12802 github.com/syumai/phpwasm2go/p17.Fn12802
func Fn12802(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12803 github.com/syumai/phpwasm2go/p100.Fn12803
func Fn12803(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12804 github.com/syumai/phpwasm2go/p20.Fn12804
func Fn12804(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12805 github.com/syumai/phpwasm2go/p106.Fn12805
func Fn12805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12806 github.com/syumai/phpwasm2go/p90.Fn12806
func Fn12806(*base.Module, int32, int32, int32) int32

//go:linkname Fn12807 github.com/syumai/phpwasm2go/p118.Fn12807
func Fn12807(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12808 github.com/syumai/phpwasm2go/p135.Fn12808
func Fn12808(*base.Module, int32, int32) int32

//go:linkname Fn12809 github.com/syumai/phpwasm2go/p138.Fn12809
func Fn12809(*base.Module, int32, int32, int32)

//go:linkname Fn12810 github.com/syumai/phpwasm2go/p127.Fn12810
func Fn12810(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12811 github.com/syumai/phpwasm2go/p119.Fn12811
func Fn12811(*base.Module, int32, int32, int32)

//go:linkname Fn12812 github.com/syumai/phpwasm2go/p138.Fn12812
func Fn12812(*base.Module, int32, int32, int32)

//go:linkname Fn12813 github.com/syumai/phpwasm2go/p127.Fn12813
func Fn12813(*base.Module, int32, int32, int32) int32

//go:linkname Fn12814 github.com/syumai/phpwasm2go/p105.Fn12814
func Fn12814(*base.Module, int32, int32, int32) int32

//go:linkname Fn12815 github.com/syumai/phpwasm2go/p140.Fn12815
func Fn12815(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12816 github.com/syumai/phpwasm2go/p106.Fn12816
func Fn12816(*base.Module, int32, int32)

//go:linkname Fn12819 github.com/syumai/phpwasm2go/p140.Fn12819
func Fn12819(*base.Module, int32, int32, int32)

//go:linkname Fn12820 github.com/syumai/phpwasm2go/p130.Fn12820
func Fn12820(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12821 github.com/syumai/phpwasm2go/p89.Fn12821
func Fn12821(*base.Module, int32, int32, int32)

//go:linkname Fn12822 github.com/syumai/phpwasm2go/p7.Fn12822
func Fn12822(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12823 github.com/syumai/phpwasm2go/p66.Fn12823
func Fn12823(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12824 github.com/syumai/phpwasm2go/p58.Fn12824
func Fn12824(*base.Module, int32, int32, int32)

//go:linkname Fn12825 github.com/syumai/phpwasm2go/p60.Fn12825
func Fn12825(*base.Module, int32, int32, int32)

//go:linkname Fn12826 github.com/syumai/phpwasm2go/p87.Fn12826
func Fn12826(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12827 github.com/syumai/phpwasm2go/p82.Fn12827
func Fn12827(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12828 github.com/syumai/phpwasm2go/p69.Fn12828
func Fn12828(*base.Module, int32, int32)

//go:linkname Fn12829 github.com/syumai/phpwasm2go/p74.Fn12829
func Fn12829(*base.Module, int32, int32, int32) int32

//go:linkname Fn12830 github.com/syumai/phpwasm2go/p103.Fn12830
func Fn12830(*base.Module, int32, int32, int32)

//go:linkname Fn12831 github.com/syumai/phpwasm2go/p133.Fn12831
func Fn12831(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p102.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p141.Fn12833
func Fn12833(*base.Module, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p121.Fn12834
func Fn12834(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12835 github.com/syumai/phpwasm2go/p112.Fn12835
func Fn12835(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p123.Fn12836
func Fn12836(*base.Module, int32, int32, int32)

//go:linkname Fn12837 github.com/syumai/phpwasm2go/p136.Fn12837
func Fn12837(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12838 github.com/syumai/phpwasm2go/p95.Fn12838
func Fn12838(*base.Module, int32, int32) int32

//go:linkname Fn12839 github.com/syumai/phpwasm2go/p87.Fn12839
func Fn12839(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p138.Fn12840
func Fn12840(*base.Module, int32, int32, int32)

//go:linkname Fn12841 github.com/syumai/phpwasm2go/p138.Fn12841
func Fn12841(*base.Module, int32, int32) int32

//go:linkname Fn12842 github.com/syumai/phpwasm2go/p137.Fn12842
func Fn12842(*base.Module, int32, int32, int32) int32

//go:linkname Fn12843 github.com/syumai/phpwasm2go/p140.Fn12843
func Fn12843(*base.Module, int32, int32)

//go:linkname Fn12844 github.com/syumai/phpwasm2go/p128.Fn12844
func Fn12844(*base.Module, int32)

//go:linkname Fn12845 github.com/syumai/phpwasm2go/p101.Fn12845
func Fn12845(*base.Module, int32, int32, int32) int32

//go:linkname Fn12853 github.com/syumai/phpwasm2go/p112.Fn12853
func Fn12853(*base.Module, int32, int32, int32)

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p135.Fn12854
func Fn12854(*base.Module, int32, int32)

//go:linkname Fn12855 github.com/syumai/phpwasm2go/p111.Fn12855
func Fn12855(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12856 github.com/syumai/phpwasm2go/p38.Fn12856
func Fn12856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12860 github.com/syumai/phpwasm2go/p108.Fn12860
func Fn12860(*base.Module, int32, int32) int32

//go:linkname Fn12865 github.com/syumai/phpwasm2go/p126.Fn12865
func Fn12865(*base.Module, int32, int32)

//go:linkname Fn12868 github.com/syumai/phpwasm2go/p124.Fn12868
func Fn12868(*base.Module, int32, int32, int32)

//go:linkname Fn12869 github.com/syumai/phpwasm2go/p72.Fn12869
func Fn12869(*base.Module, int32, int32) int32

//go:linkname Fn12870 github.com/syumai/phpwasm2go/p112.Fn12870
func Fn12870(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12872 github.com/syumai/phpwasm2go/p84.Fn12872
func Fn12872(*base.Module, int32, int32)

//go:linkname Fn12873 github.com/syumai/phpwasm2go/p113.Fn12873
func Fn12873(*base.Module, int32, int32, int32)

//go:linkname Fn12874 github.com/syumai/phpwasm2go/p38.Fn12874
func Fn12874(*base.Module, int32, int32, int32) int32

//go:linkname Fn12875 github.com/syumai/phpwasm2go/p38.Fn12875
func Fn12875(*base.Module, int32, int32, int32) int32

//go:linkname Fn12878 github.com/syumai/phpwasm2go/p100.Fn12878
func Fn12878(*base.Module, int32, int32, int32) int32

//go:linkname Fn12890 github.com/syumai/phpwasm2go/p113.Fn12890
func Fn12890(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12913 github.com/syumai/phpwasm2go/p95.Fn12913
func Fn12913(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p97.Fn12937
func Fn12937(*base.Module, int32) int32

//go:linkname Fn12938 github.com/syumai/phpwasm2go/p137.Fn12938
func Fn12938(*base.Module, int32, int32)

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p78.Fn12944
func Fn12944(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p133.Fn12979
func Fn12979(*base.Module, int32, int32, int32)

//go:linkname Fn12986 github.com/syumai/phpwasm2go/p88.Fn12986
func Fn12986(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12987 github.com/syumai/phpwasm2go/p38.Fn12987
func Fn12987(*base.Module, int32, int32, int32) int32

//go:linkname Fn12991 github.com/syumai/phpwasm2go/p100.Fn12991
func Fn12991(*base.Module, int32, int32, int32) int32

//go:linkname Fn12992 github.com/syumai/phpwasm2go/p101.Fn12992
func Fn12992(*base.Module, int32, int32) int32

//go:linkname Fn12993 github.com/syumai/phpwasm2go/p130.Fn12993
func Fn12993(*base.Module, int32, int32, int32)

//go:linkname Fn12994 github.com/syumai/phpwasm2go/p135.Fn12994
func Fn12994(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12995 github.com/syumai/phpwasm2go/p111.Fn12995
func Fn12995(*base.Module, int32, int32, int32) int32

//go:linkname Fn12996 github.com/syumai/phpwasm2go/p118.Fn12996
func Fn12996(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12997 github.com/syumai/phpwasm2go/p140.Fn12997
func Fn12997(*base.Module, int32, int32, int32)

//go:linkname Fn12999 github.com/syumai/phpwasm2go/p97.Fn12999
func Fn12999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24344 github.com/syumai/phpwasm2go/p142.Fn24344
func Fn24344(*base.Module, int32, int32)

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
