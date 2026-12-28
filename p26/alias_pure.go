//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn45 github.com/syumai/phpwasm2go/p98.Fn45
func Fn45(*base.Module, int32, int32) int64

//go:linkname Fn597 github.com/syumai/phpwasm2go/p135.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p133.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p128.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p132.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn686 github.com/syumai/phpwasm2go/p28.Fn686
func Fn686(*base.Module, int32) int32

//go:linkname Fn690 github.com/syumai/phpwasm2go/p124.Fn690
func Fn690(*base.Module, int32, int32)

//go:linkname Fn691 github.com/syumai/phpwasm2go/p112.Fn691
func Fn691(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p138.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn708 github.com/syumai/phpwasm2go/p136.Fn708
func Fn708(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p135.Fn715
func Fn715(*base.Module, int32, int32, int32) int32

//go:linkname Fn1399 github.com/syumai/phpwasm2go/p133.Fn1399
func Fn1399(*base.Module, int32)

//go:linkname Fn2389 github.com/syumai/phpwasm2go/p134.Fn2389
func Fn2389(*base.Module, int32, int32) int32

//go:linkname Fn2390 github.com/syumai/phpwasm2go/p137.Fn2390
func Fn2390(*base.Module, int32) int32

//go:linkname Fn2415 github.com/syumai/phpwasm2go/p134.Fn2415
func Fn2415(*base.Module, int32) int32

//go:linkname Fn2416 github.com/syumai/phpwasm2go/p137.Fn2416
func Fn2416(*base.Module, int32) int32

//go:linkname Fn2621 github.com/syumai/phpwasm2go/p137.Fn2621
func Fn2621(*base.Module, int32, int32)

//go:linkname Fn4471 github.com/syumai/phpwasm2go/p134.Fn4471
func Fn4471(*base.Module, int32, int32) int32

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p136.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4536 github.com/syumai/phpwasm2go/p138.Fn4536
func Fn4536(*base.Module, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4587 github.com/syumai/phpwasm2go/p107.Fn4587
func Fn4587(*base.Module, int32, int32, int32) int32

//go:linkname Fn4599 github.com/syumai/phpwasm2go/p90.Fn4599
func Fn4599(*base.Module, int32, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/phpwasm2go/p88.Fn4614
func Fn4614(*base.Module, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4698 github.com/syumai/phpwasm2go/p131.Fn4698
func Fn4698(*base.Module, int32)

//go:linkname Fn4716 github.com/syumai/phpwasm2go/p97.Fn4716
func Fn4716(*base.Module, int32)

//go:linkname Fn4737 github.com/syumai/phpwasm2go/p123.Fn4737
func Fn4737(*base.Module, int32) int32

//go:linkname Fn4746 github.com/syumai/phpwasm2go/p58.Fn4746
func Fn4746(*base.Module, int32, int32, int32) int32

//go:linkname Fn4747 github.com/syumai/phpwasm2go/p132.Fn4747
func Fn4747(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4766 github.com/syumai/phpwasm2go/p138.Fn4766
func Fn4766(*base.Module, int32, int32, int32) int32

//go:linkname Fn4767 github.com/syumai/phpwasm2go/p138.Fn4767
func Fn4767(*base.Module, int32, int32, int32) int32

//go:linkname Fn4828 github.com/syumai/phpwasm2go/p130.Fn4828
func Fn4828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4829 github.com/syumai/phpwasm2go/p129.Fn4829
func Fn4829(*base.Module) int32

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p125.Fn4830
func Fn4830(*base.Module, int32) int32

//go:linkname Fn4837 github.com/syumai/phpwasm2go/p49.Fn4837
func Fn4837(*base.Module, int32)

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p137.Fn4839
func Fn4839(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4840 github.com/syumai/phpwasm2go/p132.Fn4840
func Fn4840(*base.Module, int32, int32, int32) int32

//go:linkname Fn4841 github.com/syumai/phpwasm2go/p136.Fn4841
func Fn4841(*base.Module, int32, int32, int32) int32

//go:linkname Fn4842 github.com/syumai/phpwasm2go/p75.Fn4842
func Fn4842(*base.Module, int32, int32) int32

//go:linkname Fn4843 github.com/syumai/phpwasm2go/p77.Fn4843
func Fn4843(*base.Module, int32, int32) int32

//go:linkname Fn4848 github.com/syumai/phpwasm2go/p119.Fn4848
func Fn4848(*base.Module, int32, int32) int32

//go:linkname Fn4852 github.com/syumai/phpwasm2go/p138.Fn4852
func Fn4852(*base.Module, int32, int32, int32) int32

//go:linkname Fn4854 github.com/syumai/phpwasm2go/p46.Fn4854
func Fn4854(*base.Module, int32, int32, int32)

//go:linkname Fn4868 github.com/syumai/phpwasm2go/p121.Fn4868
func Fn4868(*base.Module, int32, int32, int32) int32

//go:linkname Fn4873 github.com/syumai/phpwasm2go/p131.Fn4873
func Fn4873(*base.Module, int32)

//go:linkname Fn4875 github.com/syumai/phpwasm2go/p122.Fn4875
func Fn4875(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4876 github.com/syumai/phpwasm2go/p137.Fn4876
func Fn4876(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4877 github.com/syumai/phpwasm2go/p137.Fn4877
func Fn4877(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4878 github.com/syumai/phpwasm2go/p114.Fn4878
func Fn4878(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p138.Fn4880
func Fn4880(*base.Module, int32)

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p25.Fn4881
func Fn4881(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p130.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p135.Fn4885
func Fn4885(*base.Module, int32) int32

//go:linkname Fn4886 github.com/syumai/phpwasm2go/p138.Fn4886
func Fn4886(*base.Module, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p137.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p131.Fn4892
func Fn4892(*base.Module, int32, int32, int32) int32

//go:linkname Fn4895 github.com/syumai/phpwasm2go/p90.Fn4895
func Fn4895(*base.Module, int32)

//go:linkname Fn4901 github.com/syumai/phpwasm2go/p138.Fn4901
func Fn4901(*base.Module, int32, int32)

//go:linkname Fn4902 github.com/syumai/phpwasm2go/p83.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/phpwasm2go/p81.Fn4903
func Fn4903(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p126.Fn4906
func Fn4906(*base.Module, int32) int32

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p123.Fn4914
func Fn4914(*base.Module, int32) int32

//go:linkname Fn4921 github.com/syumai/phpwasm2go/p108.Fn4921
func Fn4921(*base.Module)

//go:linkname Fn4934 github.com/syumai/phpwasm2go/p124.Fn4934
func Fn4934(*base.Module, int32, int32, int32)

//go:linkname Fn4935 github.com/syumai/phpwasm2go/p110.Fn4935
func Fn4935(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4936 github.com/syumai/phpwasm2go/p128.Fn4936
func Fn4936(*base.Module, int32) int32

//go:linkname Fn4937 github.com/syumai/phpwasm2go/p106.Fn4937
func Fn4937(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4938 github.com/syumai/phpwasm2go/p104.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4939 github.com/syumai/phpwasm2go/p85.Fn4939
func Fn4939(*base.Module, int32, int32, int32) int32

//go:linkname Fn4940 github.com/syumai/phpwasm2go/p134.Fn4940
func Fn4940(*base.Module, int32) int32

//go:linkname Fn4944 github.com/syumai/phpwasm2go/p110.Fn4944
func Fn4944(*base.Module, int32, int32, int32)

//go:linkname Fn4946 github.com/syumai/phpwasm2go/p138.Fn4946
func Fn4946(*base.Module, int32) int32

//go:linkname Fn4948 github.com/syumai/phpwasm2go/p111.Fn4948
func Fn4948(*base.Module, int32, int32, int32)

//go:linkname Fn4949 github.com/syumai/phpwasm2go/p113.Fn4949
func Fn4949(*base.Module, int32, int32, int32)

//go:linkname Fn4952 github.com/syumai/phpwasm2go/p107.Fn4952
func Fn4952(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4953 github.com/syumai/phpwasm2go/p134.Fn4953
func Fn4953(*base.Module, int32, int32)

//go:linkname Fn4954 github.com/syumai/phpwasm2go/p108.Fn4954
func Fn4954(*base.Module, int32, int32, int32)

//go:linkname Fn4960 github.com/syumai/phpwasm2go/p77.Fn4960
func Fn4960(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4970 github.com/syumai/phpwasm2go/p137.Fn4970
func Fn4970(*base.Module)

//go:linkname Fn4971 github.com/syumai/phpwasm2go/p137.Fn4971
func Fn4971(*base.Module)

//go:linkname Fn4973 github.com/syumai/phpwasm2go/p123.Fn4973
func Fn4973(*base.Module, int32, int32, int32) int32

//go:linkname Fn4976 github.com/syumai/phpwasm2go/p124.Fn4976
func Fn4976(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p127.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p127.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5027 github.com/syumai/phpwasm2go/p128.Fn5027
func Fn5027(*base.Module, int32)

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5031 github.com/syumai/phpwasm2go/p57.Fn5031
func Fn5031(*base.Module, int32, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p132.Fn5033
func Fn5033(*base.Module, int32, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p137.Fn5037
func Fn5037(*base.Module, int32, int32) int32

//go:linkname Fn5074 github.com/syumai/phpwasm2go/p134.Fn5074
func Fn5074(*base.Module, int32) int32

//go:linkname Fn5088 github.com/syumai/phpwasm2go/p122.Fn5088
func Fn5088(*base.Module, int32, int32) int32

//go:linkname Fn5096 github.com/syumai/phpwasm2go/p116.Fn5096
func Fn5096(*base.Module, int32, int32, int32) int32

//go:linkname Fn5097 github.com/syumai/phpwasm2go/p116.Fn5097
func Fn5097(*base.Module, int32)

//go:linkname Fn5098 github.com/syumai/phpwasm2go/p138.Fn5098
func Fn5098(*base.Module, int32, int32, int32) int32

//go:linkname Fn5102 github.com/syumai/phpwasm2go/p118.Fn5102
func Fn5102(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5155 github.com/syumai/phpwasm2go/p116.Fn5155
func Fn5155(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5218 github.com/syumai/phpwasm2go/p137.Fn5218
func Fn5218(*base.Module, int32, int32) int32

//go:linkname Fn5489 github.com/syumai/phpwasm2go/p125.Fn5489
func Fn5489(*base.Module, int32) int32

//go:linkname Fn5505 github.com/syumai/phpwasm2go/p137.Fn5505
func Fn5505(*base.Module, int32, int32) int32

//go:linkname Fn5519 github.com/syumai/phpwasm2go/p135.Fn5519
func Fn5519(*base.Module, int32, int32) int32

//go:linkname Fn5532 github.com/syumai/phpwasm2go/p99.Fn5532
func Fn5532(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5554 github.com/syumai/phpwasm2go/p137.Fn5554
func Fn5554(*base.Module, int32, int32, int32) int32

//go:linkname Fn5754 github.com/syumai/phpwasm2go/p97.Fn5754
func Fn5754(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5757 github.com/syumai/phpwasm2go/p116.Fn5757
func Fn5757(*base.Module, int32)

//go:linkname Fn5760 github.com/syumai/phpwasm2go/p91.Fn5760
func Fn5760(*base.Module, int32, int32) int32

//go:linkname Fn5762 github.com/syumai/phpwasm2go/p127.Fn5762
func Fn5762(*base.Module, int32, int32) int32

//go:linkname Fn5763 github.com/syumai/phpwasm2go/p122.Fn5763
func Fn5763(*base.Module, int32, int32)

//go:linkname Fn5764 github.com/syumai/phpwasm2go/p124.Fn5764
func Fn5764(*base.Module, int32)

//go:linkname Fn5765 github.com/syumai/phpwasm2go/p117.Fn5765
func Fn5765(*base.Module, int32, int32)

//go:linkname Fn5769 github.com/syumai/phpwasm2go/p107.Fn5769
func Fn5769(*base.Module, int32, int32, int32) int32

//go:linkname Fn5770 github.com/syumai/phpwasm2go/p118.Fn5770
func Fn5770(*base.Module, int32, int32) int32

//go:linkname Fn5771 github.com/syumai/phpwasm2go/p126.Fn5771
func Fn5771(*base.Module, int32, int32)

//go:linkname Fn5789 github.com/syumai/phpwasm2go/p97.Fn5789
func Fn5789(*base.Module, int32, int32, int32) int32

//go:linkname Fn5790 github.com/syumai/phpwasm2go/p93.Fn5790
func Fn5790(*base.Module, int32, int32) int32

//go:linkname Fn5792 github.com/syumai/phpwasm2go/p50.Fn5792
func Fn5792(*base.Module, int32, int32) int32

//go:linkname Fn5793 github.com/syumai/phpwasm2go/p50.Fn5793
func Fn5793(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5794 github.com/syumai/phpwasm2go/p104.Fn5794
func Fn5794(*base.Module, int32, int32) int32

//go:linkname Fn5862 github.com/syumai/phpwasm2go/p70.Fn5862
func Fn5862(*base.Module, int32)

//go:linkname Fn5870 github.com/syumai/phpwasm2go/p124.Fn5870
func Fn5870(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5871 github.com/syumai/phpwasm2go/p92.Fn5871
func Fn5871(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5879 github.com/syumai/phpwasm2go/p53.Fn5879
func Fn5879(*base.Module, int32, int32, int32) int32

//go:linkname Fn5880 github.com/syumai/phpwasm2go/p79.Fn5880
func Fn5880(*base.Module, int32, int32, int32)

//go:linkname Fn5883 github.com/syumai/phpwasm2go/p42.Fn5883
func Fn5883(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5886 github.com/syumai/phpwasm2go/p131.Fn5886
func Fn5886(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5887 github.com/syumai/phpwasm2go/p120.Fn5887
func Fn5887(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5889 github.com/syumai/phpwasm2go/p103.Fn5889
func Fn5889(*base.Module, int32, int32) int32

//go:linkname Fn5890 github.com/syumai/phpwasm2go/p129.Fn5890
func Fn5890(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p77.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5892 github.com/syumai/phpwasm2go/p98.Fn5892
func Fn5892(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5893 github.com/syumai/phpwasm2go/p51.Fn5893
func Fn5893(*base.Module, int32, int32, int32) int32

//go:linkname Fn5894 github.com/syumai/phpwasm2go/p120.Fn5894
func Fn5894(*base.Module, int32, int32)

//go:linkname Fn5895 github.com/syumai/phpwasm2go/p123.Fn5895
func Fn5895(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5896 github.com/syumai/phpwasm2go/p124.Fn5896
func Fn5896(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5899 github.com/syumai/phpwasm2go/p7.Fn5899
func Fn5899(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5900 github.com/syumai/phpwasm2go/p7.Fn5900
func Fn5900(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5901 github.com/syumai/phpwasm2go/p7.Fn5901
func Fn5901(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5902 github.com/syumai/phpwasm2go/p115.Fn5902
func Fn5902(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5903 github.com/syumai/phpwasm2go/p131.Fn5903
func Fn5903(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5904 github.com/syumai/phpwasm2go/p130.Fn5904
func Fn5904(*base.Module, int32, int32, int32)

//go:linkname Fn5905 github.com/syumai/phpwasm2go/p132.Fn5905
func Fn5905(*base.Module, int32, int32) int32

//go:linkname Fn5906 github.com/syumai/phpwasm2go/p121.Fn5906
func Fn5906(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5907 github.com/syumai/phpwasm2go/p70.Fn5907
func Fn5907(*base.Module, int32, int32, int32)

//go:linkname Fn5908 github.com/syumai/phpwasm2go/p70.Fn5908
func Fn5908(*base.Module, int32, int32, int32)

//go:linkname Fn5909 github.com/syumai/phpwasm2go/p121.Fn5909
func Fn5909(*base.Module, int32, int32, int32) int32

//go:linkname Fn6031 github.com/syumai/phpwasm2go/p92.Fn6031
func Fn6031(*base.Module, int32) int32

//go:linkname Fn12584 github.com/syumai/phpwasm2go/p129.Fn12584
func Fn12584(*base.Module, int32, int32, int32) int32

//go:linkname Fn12599 github.com/syumai/phpwasm2go/p138.Fn12599
func Fn12599(*base.Module, int32) int32

//go:linkname Fn12611 github.com/syumai/phpwasm2go/p137.Fn12611
func Fn12611(*base.Module, int32)

//go:linkname Fn12614 github.com/syumai/phpwasm2go/p137.Fn12614
func Fn12614(*base.Module, int32, int32)

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p135.Fn12616
func Fn12616(*base.Module, int32, int32, int32)

//go:linkname Fn12617 github.com/syumai/phpwasm2go/p138.Fn12617
func Fn12617(*base.Module, int32)

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p138.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12645 github.com/syumai/phpwasm2go/p134.Fn12645
func Fn12645(*base.Module, int32, int32, int32) int32

//go:linkname Fn12646 github.com/syumai/phpwasm2go/p131.Fn12646
func Fn12646(*base.Module, int32, int32, int32) int32

//go:linkname Fn12647 github.com/syumai/phpwasm2go/p133.Fn12647
func Fn12647(*base.Module, int32) int32

//go:linkname Fn12763 github.com/syumai/phpwasm2go/p129.Fn12763
func Fn12763(*base.Module, int32, int32, int32) int32

//go:linkname Fn12767 github.com/syumai/phpwasm2go/p119.Fn12767
func Fn12767(*base.Module, int32) int32

//go:linkname Fn12768 github.com/syumai/phpwasm2go/p102.Fn12768
func Fn12768(*base.Module, int32, int32)

//go:linkname Fn12773 github.com/syumai/phpwasm2go/p138.Fn12773
func Fn12773(*base.Module, int32, int32) int32

//go:linkname Fn12775 github.com/syumai/phpwasm2go/p138.Fn12775
func Fn12775(*base.Module, int32)

//go:linkname Fn12790 github.com/syumai/phpwasm2go/p137.Fn12790
func Fn12790(*base.Module, int32, int32) int32

//go:linkname Fn12792 github.com/syumai/phpwasm2go/p131.Fn12792
func Fn12792(*base.Module, int32, int32)

//go:linkname Fn12796 github.com/syumai/phpwasm2go/p136.Fn12796
func Fn12796(*base.Module, int32, int32, int32) int32

//go:linkname Fn12798 github.com/syumai/phpwasm2go/p132.Fn12798
func Fn12798(*base.Module, int32, int32) int32

//go:linkname Fn12800 github.com/syumai/phpwasm2go/p124.Fn12800
func Fn12800(*base.Module, int32, int32)

//go:linkname Fn12814 github.com/syumai/phpwasm2go/p135.Fn12814
func Fn12814(*base.Module, int32, int32, int32)

//go:linkname Fn12817 github.com/syumai/phpwasm2go/p133.Fn12817
func Fn12817(*base.Module, int32, int32, int32) int32

//go:linkname Fn12818 github.com/syumai/phpwasm2go/p102.Fn12818
func Fn12818(*base.Module, int32, int32, int32) int32

//go:linkname Fn12821 github.com/syumai/phpwasm2go/p116.Fn12821
func Fn12821(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12823 github.com/syumai/phpwasm2go/p131.Fn12823
func Fn12823(*base.Module, int32, int32) int32

//go:linkname Fn12825 github.com/syumai/phpwasm2go/p130.Fn12825
func Fn12825(*base.Module, int32, int32, int32) int32

//go:linkname Fn12826 github.com/syumai/phpwasm2go/p135.Fn12826
func Fn12826(*base.Module, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p133.Fn12833
func Fn12833(*base.Module, int32, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p77.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn15588 github.com/syumai/phpwasm2go/p79.Fn15588
func Fn15588(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15618 github.com/syumai/phpwasm2go/p132.Fn15618
func Fn15618(*base.Module, int32, int32) int32

//go:linkname Fn15642 github.com/syumai/phpwasm2go/p132.Fn15642
func Fn15642(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15646 github.com/syumai/phpwasm2go/p131.Fn15646
func Fn15646(*base.Module, int32, int32)

//go:linkname Fn16910 github.com/syumai/phpwasm2go/p46.Fn16910
func Fn16910(*base.Module, int32, int32) float64

//go:linkname Fn16914 github.com/syumai/phpwasm2go/p70.Fn16914
func Fn16914(*base.Module, int32, int32, int32, int32, int32, float64, int32) float64

//go:linkname Fn23570 github.com/syumai/phpwasm2go/p122.Fn23570
func Fn23570(*base.Module, int32) int32

//go:linkname Fn23629 github.com/syumai/phpwasm2go/p83.Fn23629
func Fn23629(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23731 github.com/syumai/phpwasm2go/p68.Fn23731
func Fn23731(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23735 github.com/syumai/phpwasm2go/p52.Fn23735
func Fn23735(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23739 github.com/syumai/phpwasm2go/p65.Fn23739
func Fn23739(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23742 github.com/syumai/phpwasm2go/p134.Fn23742
func Fn23742(*base.Module, int32, int64, int64, int32)

//go:linkname Fn24000 github.com/syumai/phpwasm2go/p131.Fn24000
func Fn24000(*base.Module, int32, int32, int32)
