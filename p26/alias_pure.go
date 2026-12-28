//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn45 github.com/syumai/phpwasm2go/p101.Fn45
func Fn45(*base.Module, int32, int32) int64

//go:linkname Fn597 github.com/syumai/phpwasm2go/p139.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p137.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p132.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p136.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn686 github.com/syumai/phpwasm2go/p143.Fn686
func Fn686(*base.Module, int32) int32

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

//go:linkname Fn2390 github.com/syumai/phpwasm2go/p139.Fn2390
func Fn2390(*base.Module, int32, int32) int32

//go:linkname Fn2391 github.com/syumai/phpwasm2go/p141.Fn2391
func Fn2391(*base.Module, int32) int32

//go:linkname Fn2416 github.com/syumai/phpwasm2go/p138.Fn2416
func Fn2416(*base.Module, int32) int32

//go:linkname Fn2417 github.com/syumai/phpwasm2go/p141.Fn2417
func Fn2417(*base.Module, int32) int32

//go:linkname Fn2622 github.com/syumai/phpwasm2go/p141.Fn2622
func Fn2622(*base.Module, int32, int32)

//go:linkname Fn4473 github.com/syumai/phpwasm2go/p139.Fn4473
func Fn4473(*base.Module, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4601 github.com/syumai/phpwasm2go/p93.Fn4601
func Fn4601(*base.Module, int32, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4718 github.com/syumai/phpwasm2go/p100.Fn4718
func Fn4718(*base.Module, int32)

//go:linkname Fn4739 github.com/syumai/phpwasm2go/p127.Fn4739
func Fn4739(*base.Module, int32) int32

//go:linkname Fn4748 github.com/syumai/phpwasm2go/p60.Fn4748
func Fn4748(*base.Module, int32, int32, int32) int32

//go:linkname Fn4749 github.com/syumai/phpwasm2go/p136.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4768 github.com/syumai/phpwasm2go/p142.Fn4768
func Fn4768(*base.Module, int32, int32, int32) int32

//go:linkname Fn4769 github.com/syumai/phpwasm2go/p142.Fn4769
func Fn4769(*base.Module, int32, int32, int32) int32

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p134.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/phpwasm2go/p134.Fn4831
func Fn4831(*base.Module) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p129.Fn4832
func Fn4832(*base.Module, int32) int32

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p51.Fn4839
func Fn4839(*base.Module, int32)

//go:linkname Fn4841 github.com/syumai/phpwasm2go/p141.Fn4841
func Fn4841(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4842 github.com/syumai/phpwasm2go/p136.Fn4842
func Fn4842(*base.Module, int32, int32, int32) int32

//go:linkname Fn4843 github.com/syumai/phpwasm2go/p140.Fn4843
func Fn4843(*base.Module, int32, int32, int32) int32

//go:linkname Fn4844 github.com/syumai/phpwasm2go/p77.Fn4844
func Fn4844(*base.Module, int32, int32) int32

//go:linkname Fn4845 github.com/syumai/phpwasm2go/p80.Fn4845
func Fn4845(*base.Module, int32, int32) int32

//go:linkname Fn4850 github.com/syumai/phpwasm2go/p103.Fn4850
func Fn4850(*base.Module, int32, int32) int32

//go:linkname Fn4854 github.com/syumai/phpwasm2go/p143.Fn4854
func Fn4854(*base.Module, int32, int32, int32) int32

//go:linkname Fn4856 github.com/syumai/phpwasm2go/p47.Fn4856
func Fn4856(*base.Module, int32, int32, int32)

//go:linkname Fn4870 github.com/syumai/phpwasm2go/p125.Fn4870
func Fn4870(*base.Module, int32, int32, int32) int32

//go:linkname Fn4875 github.com/syumai/phpwasm2go/p136.Fn4875
func Fn4875(*base.Module, int32)

//go:linkname Fn4877 github.com/syumai/phpwasm2go/p126.Fn4877
func Fn4877(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4878 github.com/syumai/phpwasm2go/p142.Fn4878
func Fn4878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4879 github.com/syumai/phpwasm2go/p141.Fn4879
func Fn4879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p110.Fn4880
func Fn4880(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4882 github.com/syumai/phpwasm2go/p142.Fn4882
func Fn4882(*base.Module, int32)

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p25.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p134.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p142.Fn4887
func Fn4887(*base.Module, int32) int32

//go:linkname Fn4888 github.com/syumai/phpwasm2go/p142.Fn4888
func Fn4888(*base.Module, int32) int32

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p142.Fn4892
func Fn4892(*base.Module, int32) int32

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p135.Fn4894
func Fn4894(*base.Module, int32, int32, int32) int32

//go:linkname Fn4897 github.com/syumai/phpwasm2go/p92.Fn4897
func Fn4897(*base.Module, int32)

//go:linkname Fn4903 github.com/syumai/phpwasm2go/p143.Fn4903
func Fn4903(*base.Module, int32, int32)

//go:linkname Fn4904 github.com/syumai/phpwasm2go/p99.Fn4904
func Fn4904(*base.Module, int32, int32, int32)

//go:linkname Fn4905 github.com/syumai/phpwasm2go/p99.Fn4905
func Fn4905(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4908 github.com/syumai/phpwasm2go/p12.Fn4908
func Fn4908(*base.Module, int32) int32

//go:linkname Fn4916 github.com/syumai/phpwasm2go/p140.Fn4916
func Fn4916(*base.Module, int32) int32

//go:linkname Fn4923 github.com/syumai/phpwasm2go/p111.Fn4923
func Fn4923(*base.Module)

//go:linkname Fn4936 github.com/syumai/phpwasm2go/p128.Fn4936
func Fn4936(*base.Module, int32, int32, int32)

//go:linkname Fn4937 github.com/syumai/phpwasm2go/p114.Fn4937
func Fn4937(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4938 github.com/syumai/phpwasm2go/p132.Fn4938
func Fn4938(*base.Module, int32) int32

//go:linkname Fn4939 github.com/syumai/phpwasm2go/p109.Fn4939
func Fn4939(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4940 github.com/syumai/phpwasm2go/p108.Fn4940
func Fn4940(*base.Module, int32, int32, int32)

//go:linkname Fn4941 github.com/syumai/phpwasm2go/p87.Fn4941
func Fn4941(*base.Module, int32, int32, int32) int32

//go:linkname Fn4942 github.com/syumai/phpwasm2go/p138.Fn4942
func Fn4942(*base.Module, int32) int32

//go:linkname Fn4946 github.com/syumai/phpwasm2go/p113.Fn4946
func Fn4946(*base.Module, int32, int32, int32)

//go:linkname Fn4948 github.com/syumai/phpwasm2go/p142.Fn4948
func Fn4948(*base.Module, int32) int32

//go:linkname Fn4950 github.com/syumai/phpwasm2go/p114.Fn4950
func Fn4950(*base.Module, int32, int32, int32)

//go:linkname Fn4951 github.com/syumai/phpwasm2go/p117.Fn4951
func Fn4951(*base.Module, int32, int32, int32)

//go:linkname Fn4954 github.com/syumai/phpwasm2go/p111.Fn4954
func Fn4954(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4955 github.com/syumai/phpwasm2go/p138.Fn4955
func Fn4955(*base.Module, int32, int32)

//go:linkname Fn4956 github.com/syumai/phpwasm2go/p111.Fn4956
func Fn4956(*base.Module, int32, int32, int32)

//go:linkname Fn4962 github.com/syumai/phpwasm2go/p79.Fn4962
func Fn4962(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4972 github.com/syumai/phpwasm2go/p142.Fn4972
func Fn4972(*base.Module)

//go:linkname Fn4973 github.com/syumai/phpwasm2go/p142.Fn4973
func Fn4973(*base.Module)

//go:linkname Fn4975 github.com/syumai/phpwasm2go/p127.Fn4975
func Fn4975(*base.Module, int32, int32, int32) int32

//go:linkname Fn4978 github.com/syumai/phpwasm2go/p128.Fn4978
func Fn4978(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5029 github.com/syumai/phpwasm2go/p132.Fn5029
func Fn5029(*base.Module, int32)

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p136.Fn5035
func Fn5035(*base.Module, int32, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5075 github.com/syumai/phpwasm2go/p139.Fn5075
func Fn5075(*base.Module, int32, int32) int32

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5157 github.com/syumai/phpwasm2go/p120.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5200 github.com/syumai/phpwasm2go/p135.Fn5200
func Fn5200(*base.Module, int32, int32) int32

//go:linkname Fn5202 github.com/syumai/phpwasm2go/p125.Fn5202
func Fn5202(*base.Module, int32)

//go:linkname Fn5491 github.com/syumai/phpwasm2go/p129.Fn5491
func Fn5491(*base.Module, int32) int32

//go:linkname Fn5514 github.com/syumai/phpwasm2go/p142.Fn5514
func Fn5514(*base.Module, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5551 github.com/syumai/phpwasm2go/p135.Fn5551
func Fn5551(*base.Module, int32)

//go:linkname Fn5556 github.com/syumai/phpwasm2go/p142.Fn5556
func Fn5556(*base.Module, int32, int32, int32) int32

//go:linkname Fn5558 github.com/syumai/phpwasm2go/p141.Fn5558
func Fn5558(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5699 github.com/syumai/phpwasm2go/p117.Fn5699
func Fn5699(*base.Module, int32)

//go:linkname Fn5703 github.com/syumai/phpwasm2go/p130.Fn5703
func Fn5703(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5704 github.com/syumai/phpwasm2go/p69.Fn5704
func Fn5704(*base.Module, int32)

//go:linkname Fn5705 github.com/syumai/phpwasm2go/p53.Fn5705
func Fn5705(*base.Module, int32)

//go:linkname Fn5737 github.com/syumai/phpwasm2go/p126.Fn5737
func Fn5737(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5749 github.com/syumai/phpwasm2go/p91.Fn5749
func Fn5749(*base.Module, int32, int32)

//go:linkname Fn5751 github.com/syumai/phpwasm2go/p81.Fn5751
func Fn5751(*base.Module, int32, int32)

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p55.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5889 github.com/syumai/phpwasm2go/p124.Fn5889
func Fn5889(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p106.Fn5891
func Fn5891(*base.Module, int32, int32) int32

//go:linkname Fn5895 github.com/syumai/phpwasm2go/p81.Fn5895
func Fn5895(*base.Module, int32, int32, int32) int32

//go:linkname Fn5896 github.com/syumai/phpwasm2go/p124.Fn5896
func Fn5896(*base.Module, int32, int32)

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p128.Fn5898
func Fn5898(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5978 github.com/syumai/phpwasm2go/p120.Fn5978
func Fn5978(*base.Module, int32, int32)

//go:linkname Fn6063 github.com/syumai/phpwasm2go/p133.Fn6063
func Fn6063(*base.Module, int32)

//go:linkname Fn6065 github.com/syumai/phpwasm2go/p140.Fn6065
func Fn6065(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6068 github.com/syumai/phpwasm2go/p132.Fn6068
func Fn6068(*base.Module, int32, int32, int32)

//go:linkname Fn6070 github.com/syumai/phpwasm2go/p122.Fn6070
func Fn6070(*base.Module, int32) int32

//go:linkname Fn6073 github.com/syumai/phpwasm2go/p101.Fn6073
func Fn6073(*base.Module, int32)

//go:linkname Fn6127 github.com/syumai/phpwasm2go/p30.Fn6127
func Fn6127(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6174 github.com/syumai/phpwasm2go/p70.Fn6174
func Fn6174(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6181 github.com/syumai/phpwasm2go/p110.Fn6181
func Fn6181(*base.Module, int32, int32, int32)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12241 github.com/syumai/phpwasm2go/p12.Fn12241
func Fn12241(*base.Module, int32) float64

//go:linkname Fn12242 github.com/syumai/phpwasm2go/p12.Fn12242
func Fn12242(*base.Module, int32, int32) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12354 github.com/syumai/phpwasm2go/p142.Fn12354
func Fn12354(*base.Module, int32, int32) int32

//go:linkname Fn12486 github.com/syumai/phpwasm2go/p79.Fn12486
func Fn12486(*base.Module, int32, int32) int32

//go:linkname Fn13254 github.com/syumai/phpwasm2go/p108.Fn13254
func Fn13254(*base.Module, int32)

//go:linkname Fn13265 github.com/syumai/phpwasm2go/p124.Fn13265
func Fn13265(*base.Module, int32) int32

//go:linkname Fn13267 github.com/syumai/phpwasm2go/p91.Fn13267
func Fn13267(*base.Module, int32, int32, int32) int32

//go:linkname Fn13268 github.com/syumai/phpwasm2go/p94.Fn13268
func Fn13268(*base.Module, int32, int32) int32

//go:linkname Fn13748 github.com/syumai/phpwasm2go/p134.Fn13748
func Fn13748(*base.Module, int32, int32, int32) int32

//go:linkname Fn13763 github.com/syumai/phpwasm2go/p143.Fn13763
func Fn13763(*base.Module, int32) int32

//go:linkname Fn13775 github.com/syumai/phpwasm2go/p142.Fn13775
func Fn13775(*base.Module, int32)

//go:linkname Fn13778 github.com/syumai/phpwasm2go/p142.Fn13778
func Fn13778(*base.Module, int32, int32)

//go:linkname Fn13780 github.com/syumai/phpwasm2go/p140.Fn13780
func Fn13780(*base.Module, int32, int32, int32)

//go:linkname Fn13781 github.com/syumai/phpwasm2go/p143.Fn13781
func Fn13781(*base.Module, int32)

//go:linkname Fn13784 github.com/syumai/phpwasm2go/p143.Fn13784
func Fn13784(*base.Module, int32) int32

//go:linkname Fn13809 github.com/syumai/phpwasm2go/p138.Fn13809
func Fn13809(*base.Module, int32, int32, int32) int32

//go:linkname Fn13810 github.com/syumai/phpwasm2go/p135.Fn13810
func Fn13810(*base.Module, int32, int32, int32) int32

//go:linkname Fn13811 github.com/syumai/phpwasm2go/p137.Fn13811
func Fn13811(*base.Module, int32) int32

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p133.Fn13927
func Fn13927(*base.Module, int32, int32, int32) int32

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p123.Fn13931
func Fn13931(*base.Module, int32) int32

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p105.Fn13932
func Fn13932(*base.Module, int32, int32)

//go:linkname Fn13937 github.com/syumai/phpwasm2go/p143.Fn13937
func Fn13937(*base.Module, int32, int32) int32

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p143.Fn13939
func Fn13939(*base.Module, int32)

//go:linkname Fn13954 github.com/syumai/phpwasm2go/p142.Fn13954
func Fn13954(*base.Module, int32, int32) int32

//go:linkname Fn13956 github.com/syumai/phpwasm2go/p135.Fn13956
func Fn13956(*base.Module, int32, int32)

//go:linkname Fn13960 github.com/syumai/phpwasm2go/p140.Fn13960
func Fn13960(*base.Module, int32, int32, int32) int32

//go:linkname Fn13962 github.com/syumai/phpwasm2go/p136.Fn13962
func Fn13962(*base.Module, int32, int32) int32

//go:linkname Fn13964 github.com/syumai/phpwasm2go/p128.Fn13964
func Fn13964(*base.Module, int32, int32)

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p139.Fn13978
func Fn13978(*base.Module, int32, int32, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p137.Fn13981
func Fn13981(*base.Module, int32, int32, int32) int32

//go:linkname Fn13982 github.com/syumai/phpwasm2go/p105.Fn13982
func Fn13982(*base.Module, int32, int32, int32) int32

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p120.Fn13985
func Fn13985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13987 github.com/syumai/phpwasm2go/p135.Fn13987
func Fn13987(*base.Module, int32, int32) int32

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p134.Fn13989
func Fn13989(*base.Module, int32, int32, int32) int32

//go:linkname Fn13990 github.com/syumai/phpwasm2go/p140.Fn13990
func Fn13990(*base.Module, int32, int32) int32

//go:linkname Fn13997 github.com/syumai/phpwasm2go/p138.Fn13997
func Fn13997(*base.Module, int32, int32)

//go:linkname Fn13998 github.com/syumai/phpwasm2go/p79.Fn13998
func Fn13998(*base.Module, int32, int32, int32)

//go:linkname Fn24409 github.com/syumai/phpwasm2go/p126.Fn24409
func Fn24409(*base.Module, int32) int32

//go:linkname Fn24465 github.com/syumai/phpwasm2go/p86.Fn24465
func Fn24465(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24571 github.com/syumai/phpwasm2go/p68.Fn24571
func Fn24571(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24575 github.com/syumai/phpwasm2go/p53.Fn24575
func Fn24575(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24579 github.com/syumai/phpwasm2go/p66.Fn24579
func Fn24579(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24582 github.com/syumai/phpwasm2go/p112.Fn24582
func Fn24582(*base.Module, int32, int64, int64, int32)

//go:linkname Fn24859 github.com/syumai/phpwasm2go/p136.Fn24859
func Fn24859(*base.Module, int32, int32, int32)
