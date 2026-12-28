//go:build !arm64 && !amd64

package p18

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn43 github.com/syumai/phpwasm2go/p137.Fn43
func Fn43(*base.Module, int32, int32)

//go:linkname Fn261 github.com/syumai/phpwasm2go/p130.Fn261
func Fn261(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn417 github.com/syumai/phpwasm2go/p134.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn432 github.com/syumai/phpwasm2go/p131.Fn432
func Fn432(*base.Module, int32, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p138.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn594 github.com/syumai/phpwasm2go/p135.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p135.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p133.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p118.Fn606
func Fn606(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p132.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p87.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn686 github.com/syumai/phpwasm2go/p28.Fn686
func Fn686(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p55.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p93.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn806 github.com/syumai/phpwasm2go/p136.Fn806
func Fn806(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn837 github.com/syumai/phpwasm2go/p41.Fn837
func Fn837(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn838 github.com/syumai/phpwasm2go/p132.Fn838
func Fn838(*base.Module, int32, int32, int32) int32

//go:linkname Fn839 github.com/syumai/phpwasm2go/p132.Fn839
func Fn839(*base.Module, int32, int32) int32

//go:linkname Fn903 github.com/syumai/phpwasm2go/p137.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn931 github.com/syumai/phpwasm2go/p105.Fn931
func Fn931(*base.Module, int32, int32) int32

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p136.Fn1405
func Fn1405(*base.Module, int32)

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p135.Fn1408
func Fn1408(*base.Module, int32, int32)

//go:linkname Fn1587 github.com/syumai/phpwasm2go/p109.Fn1587
func Fn1587(*base.Module, int32, int32) int32

//go:linkname Fn2073 github.com/syumai/phpwasm2go/p92.Fn2073
func Fn2073(*base.Module, int32, int32, int32)

//go:linkname Fn2076 github.com/syumai/phpwasm2go/p88.Fn2076
func Fn2076(*base.Module, int32, int32, int32)

//go:linkname Fn2078 github.com/syumai/phpwasm2go/p25.Fn2078
func Fn2078(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2720 github.com/syumai/phpwasm2go/p135.Fn2720
func Fn2720(*base.Module, int32) int32

//go:linkname Fn2722 github.com/syumai/phpwasm2go/p101.Fn2722
func Fn2722(*base.Module, int32, int32, int32) int32

//go:linkname Fn2723 github.com/syumai/phpwasm2go/p101.Fn2723
func Fn2723(*base.Module, int32)

//go:linkname Fn2814 github.com/syumai/phpwasm2go/p101.Fn2814
func Fn2814(*base.Module, int32, int32) int32

//go:linkname Fn2817 github.com/syumai/phpwasm2go/p135.Fn2817
func Fn2817(*base.Module, int32) int32

//go:linkname Fn2818 github.com/syumai/phpwasm2go/p116.Fn2818
func Fn2818(*base.Module, int32, int32, int32)

//go:linkname Fn2819 github.com/syumai/phpwasm2go/p64.Fn2819
func Fn2819(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2821 github.com/syumai/phpwasm2go/p134.Fn2821
func Fn2821(*base.Module, int32) int32

//go:linkname Fn2822 github.com/syumai/phpwasm2go/p135.Fn2822
func Fn2822(*base.Module, int32) int32

//go:linkname Fn3108 github.com/syumai/phpwasm2go/p134.Fn3108
func Fn3108(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3110 github.com/syumai/phpwasm2go/p110.Fn3110
func Fn3110(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3171 github.com/syumai/phpwasm2go/p78.Fn3171
func Fn3171(*base.Module, int32, int32) int32

//go:linkname Fn3176 github.com/syumai/phpwasm2go/p136.Fn3176
func Fn3176(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3179 github.com/syumai/phpwasm2go/p134.Fn3179
func Fn3179(*base.Module, int32) int32

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p129.Fn3180
func Fn3180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3181 github.com/syumai/phpwasm2go/p132.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32

//go:linkname Fn3186 github.com/syumai/phpwasm2go/p109.Fn3186
func Fn3186(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3211 github.com/syumai/phpwasm2go/p71.Fn3211
func Fn3211(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3212 github.com/syumai/phpwasm2go/p134.Fn3212
func Fn3212(*base.Module, int32, int32)

//go:linkname Fn3215 github.com/syumai/phpwasm2go/p137.Fn3215
func Fn3215(*base.Module, int32, int32, int32) int32

//go:linkname Fn3216 github.com/syumai/phpwasm2go/p115.Fn3216
func Fn3216(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3217 github.com/syumai/phpwasm2go/p124.Fn3217
func Fn3217(*base.Module, int32)

//go:linkname Fn3226 github.com/syumai/phpwasm2go/p50.Fn3226
func Fn3226(*base.Module, int32, int32, int32) int32

//go:linkname Fn3240 github.com/syumai/phpwasm2go/p135.Fn3240
func Fn3240(*base.Module, int32) int32

//go:linkname Fn4496 github.com/syumai/phpwasm2go/p19.Fn4496
func Fn4496(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p137.Fn4498
func Fn4498(*base.Module, int32, int32, int32) int32

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p136.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p138.Fn4525
func Fn4525(*base.Module, int32, int32)

//go:linkname Fn4536 github.com/syumai/phpwasm2go/p138.Fn4536
func Fn4536(*base.Module, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p134.Fn4556
func Fn4556(*base.Module) int32

//go:linkname Fn4587 github.com/syumai/phpwasm2go/p107.Fn4587
func Fn4587(*base.Module, int32, int32, int32) int32

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p105.Fn4588
func Fn4588(*base.Module, int32, int32, int32) int32

//go:linkname Fn4599 github.com/syumai/phpwasm2go/p90.Fn4599
func Fn4599(*base.Module, int32, int32, int32) int32

//go:linkname Fn4602 github.com/syumai/phpwasm2go/p89.Fn4602
func Fn4602(*base.Module, int32, int32) int32

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4698 github.com/syumai/phpwasm2go/p131.Fn4698
func Fn4698(*base.Module, int32)

//go:linkname Fn4704 github.com/syumai/phpwasm2go/p80.Fn4704
func Fn4704(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4711 github.com/syumai/phpwasm2go/p93.Fn4711
func Fn4711(*base.Module, int32, int32) int32

//go:linkname Fn4716 github.com/syumai/phpwasm2go/p97.Fn4716
func Fn4716(*base.Module, int32)

//go:linkname Fn4722 github.com/syumai/phpwasm2go/p116.Fn4722
func Fn4722(*base.Module, int32) float64

//go:linkname Fn4737 github.com/syumai/phpwasm2go/p123.Fn4737
func Fn4737(*base.Module, int32) int32

//go:linkname Fn4747 github.com/syumai/phpwasm2go/p132.Fn4747
func Fn4747(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4781 github.com/syumai/phpwasm2go/p119.Fn4781
func Fn4781(*base.Module, int32, int32) int32

//go:linkname Fn4797 github.com/syumai/phpwasm2go/p134.Fn4797
func Fn4797(*base.Module)

//go:linkname Fn4798 github.com/syumai/phpwasm2go/p130.Fn4798
func Fn4798(*base.Module)

//go:linkname Fn4803 github.com/syumai/phpwasm2go/p20.Fn4803
func Fn4803(*base.Module, int32) int32

//go:linkname Fn4813 github.com/syumai/phpwasm2go/p83.Fn4813
func Fn4813(*base.Module, int32, int32) int32

//go:linkname Fn4818 github.com/syumai/phpwasm2go/p114.Fn4818
func Fn4818(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4820 github.com/syumai/phpwasm2go/p126.Fn4820
func Fn4820(*base.Module, int32) int32

//go:linkname Fn4827 github.com/syumai/phpwasm2go/p104.Fn4827
func Fn4827(*base.Module, int32, int32, int32)

//go:linkname Fn4828 github.com/syumai/phpwasm2go/p130.Fn4828
func Fn4828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4829 github.com/syumai/phpwasm2go/p129.Fn4829
func Fn4829(*base.Module) int32

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p125.Fn4830
func Fn4830(*base.Module, int32) int32

//go:linkname Fn4836 github.com/syumai/phpwasm2go/p124.Fn4836
func Fn4836(*base.Module, int32, int32, int32)

//go:linkname Fn4837 github.com/syumai/phpwasm2go/p49.Fn4837
func Fn4837(*base.Module, int32)

//go:linkname Fn4846 github.com/syumai/phpwasm2go/p137.Fn4846
func Fn4846(*base.Module, int32) int32

//go:linkname Fn4852 github.com/syumai/phpwasm2go/p138.Fn4852
func Fn4852(*base.Module, int32, int32, int32) int32

//go:linkname Fn4853 github.com/syumai/phpwasm2go/p120.Fn4853
func Fn4853(*base.Module, int32)

//go:linkname Fn4854 github.com/syumai/phpwasm2go/p46.Fn4854
func Fn4854(*base.Module, int32, int32, int32)

//go:linkname Fn4857 github.com/syumai/phpwasm2go/p135.Fn4857
func Fn4857(*base.Module, int32) int32

//go:linkname Fn4858 github.com/syumai/phpwasm2go/p134.Fn4858
func Fn4858(*base.Module, int32, int32)

//go:linkname Fn4859 github.com/syumai/phpwasm2go/p134.Fn4859
func Fn4859(*base.Module, int32, int32) int32

//go:linkname Fn4860 github.com/syumai/phpwasm2go/p70.Fn4860
func Fn4860(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4861 github.com/syumai/phpwasm2go/p133.Fn4861
func Fn4861(*base.Module, int32, int32)

//go:linkname Fn4865 github.com/syumai/phpwasm2go/p130.Fn4865
func Fn4865(*base.Module, int32)

//go:linkname Fn4866 github.com/syumai/phpwasm2go/p26.Fn4866
func Fn4866(*base.Module, int32, int32)

//go:linkname Fn4868 github.com/syumai/phpwasm2go/p121.Fn4868
func Fn4868(*base.Module, int32, int32, int32) int32

//go:linkname Fn4869 github.com/syumai/phpwasm2go/p138.Fn4869
func Fn4869(*base.Module, int32, int32)

//go:linkname Fn4870 github.com/syumai/phpwasm2go/p124.Fn4870
func Fn4870(*base.Module, int32, int32, int32)

//go:linkname Fn4871 github.com/syumai/phpwasm2go/p117.Fn4871
func Fn4871(*base.Module, int32) int32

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

//go:linkname Fn4879 github.com/syumai/phpwasm2go/p138.Fn4879
func Fn4879(*base.Module, int32) int32

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p138.Fn4880
func Fn4880(*base.Module, int32)

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p25.Fn4881
func Fn4881(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p130.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4884 github.com/syumai/phpwasm2go/p138.Fn4884
func Fn4884(*base.Module, int32)

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p135.Fn4885
func Fn4885(*base.Module, int32) int32

//go:linkname Fn4886 github.com/syumai/phpwasm2go/p138.Fn4886
func Fn4886(*base.Module, int32) int32

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p135.Fn4887
func Fn4887(*base.Module, int32) int32

//go:linkname Fn4888 github.com/syumai/phpwasm2go/p115.Fn4888
func Fn4888(*base.Module, int32, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p137.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4891 github.com/syumai/phpwasm2go/p121.Fn4891
func Fn4891(*base.Module, int32, int32, int32)

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p131.Fn4892
func Fn4892(*base.Module, int32, int32, int32) int32

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p131.Fn4894
func Fn4894(*base.Module, int32, int32)

//go:linkname Fn4895 github.com/syumai/phpwasm2go/p90.Fn4895
func Fn4895(*base.Module, int32)

//go:linkname Fn4897 github.com/syumai/phpwasm2go/p132.Fn4897
func Fn4897(*base.Module, int32) int32

//go:linkname Fn4898 github.com/syumai/phpwasm2go/p134.Fn4898
func Fn4898(*base.Module, int32, int32, int32)

//go:linkname Fn4899 github.com/syumai/phpwasm2go/p86.Fn4899
func Fn4899(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4900 github.com/syumai/phpwasm2go/p136.Fn4900
func Fn4900(*base.Module, int32, int32)

//go:linkname Fn4902 github.com/syumai/phpwasm2go/p83.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/phpwasm2go/p81.Fn4903
func Fn4903(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4904 github.com/syumai/phpwasm2go/p133.Fn4904
func Fn4904(*base.Module, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p126.Fn4906
func Fn4906(*base.Module, int32) int32

//go:linkname Fn4907 github.com/syumai/phpwasm2go/p71.Fn4907
func Fn4907(*base.Module, int32)

//go:linkname Fn4908 github.com/syumai/phpwasm2go/p138.Fn4908
func Fn4908(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4909 github.com/syumai/phpwasm2go/p134.Fn4909
func Fn4909(*base.Module, int32, int32)

//go:linkname Fn4910 github.com/syumai/phpwasm2go/p136.Fn4910
func Fn4910(*base.Module, int32, int32) int32

//go:linkname Fn4911 github.com/syumai/phpwasm2go/p122.Fn4911
func Fn4911(*base.Module, int32, int32, int32) int32

//go:linkname Fn4912 github.com/syumai/phpwasm2go/p60.Fn4912
func Fn4912(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p123.Fn4914
func Fn4914(*base.Module, int32) int32

//go:linkname Fn4940 github.com/syumai/phpwasm2go/p134.Fn4940
func Fn4940(*base.Module, int32) int32

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p137.Fn4980
func Fn4980(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5003 github.com/syumai/phpwasm2go/p127.Fn5003
func Fn5003(*base.Module) int32

//go:linkname Fn5004 github.com/syumai/phpwasm2go/p127.Fn5004
func Fn5004(*base.Module) int32

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p127.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5014 github.com/syumai/phpwasm2go/p127.Fn5014
func Fn5014(*base.Module) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5031 github.com/syumai/phpwasm2go/p57.Fn5031
func Fn5031(*base.Module, int32, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p132.Fn5033
func Fn5033(*base.Module, int32, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p132.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5063 github.com/syumai/phpwasm2go/p124.Fn5063
func Fn5063(*base.Module, int32, int32, int32) int32

//go:linkname Fn5066 github.com/syumai/phpwasm2go/p137.Fn5066
func Fn5066(*base.Module, int32, int32, int32)

//go:linkname Fn12114 github.com/syumai/phpwasm2go/p135.Fn12114
func Fn12114(*base.Module, int32, int32, int32) int32

//go:linkname Fn12151 github.com/syumai/phpwasm2go/p137.Fn12151
func Fn12151(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12156 github.com/syumai/phpwasm2go/p79.Fn12156
func Fn12156(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14974 github.com/syumai/phpwasm2go/p129.Fn14974
func Fn14974(*base.Module, int32, int32) int32

//go:linkname Fn14977 github.com/syumai/phpwasm2go/p125.Fn14977
func Fn14977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14979 github.com/syumai/phpwasm2go/p70.Fn14979
func Fn14979(*base.Module, int32, int32, int32)

//go:linkname Fn14981 github.com/syumai/phpwasm2go/p136.Fn14981
func Fn14981(*base.Module, int32, int32) int32

//go:linkname Fn14982 github.com/syumai/phpwasm2go/p137.Fn14982
func Fn14982(*base.Module, int32)

//go:linkname Fn15015 github.com/syumai/phpwasm2go/p7.Fn15015
func Fn15015(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15043 github.com/syumai/phpwasm2go/p69.Fn15043
func Fn15043(*base.Module, int32, int32, int32)

//go:linkname Fn15069 github.com/syumai/phpwasm2go/p30.Fn15069
func Fn15069(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15100 github.com/syumai/phpwasm2go/p42.Fn15100
func Fn15100(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15101 github.com/syumai/phpwasm2go/p91.Fn15101
func Fn15101(*base.Module, int32, int32, int32)

//go:linkname Fn15139 github.com/syumai/phpwasm2go/p65.Fn15139
func Fn15139(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15141 github.com/syumai/phpwasm2go/p59.Fn15141
func Fn15141(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15148 github.com/syumai/phpwasm2go/p38.Fn15148
func Fn15148(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15150 github.com/syumai/phpwasm2go/p47.Fn15150
func Fn15150(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15495 github.com/syumai/phpwasm2go/p136.Fn15495
func Fn15495(*base.Module, int32)

//go:linkname Fn16052 github.com/syumai/phpwasm2go/p84.Fn16052
func Fn16052(*base.Module, int32, int32) int32

//go:linkname Fn23599 github.com/syumai/phpwasm2go/p138.Fn23599
func Fn23599(*base.Module, int32) int32

//go:linkname Fn23696 github.com/syumai/phpwasm2go/p138.Fn23696
func Fn23696(*base.Module, int32, int32, int32) int32

//go:linkname Fn23698 github.com/syumai/phpwasm2go/p138.Fn23698
func Fn23698(*base.Module, int32, int32)

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23701 github.com/syumai/phpwasm2go/p136.Fn23701
func Fn23701(*base.Module, int32, int32, int32) int32

//go:linkname Fn23705 github.com/syumai/phpwasm2go/p110.Fn23705
func Fn23705(*base.Module, int32, int32) int32

//go:linkname Fn23708 github.com/syumai/phpwasm2go/p124.Fn23708
func Fn23708(*base.Module, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23715 github.com/syumai/phpwasm2go/p131.Fn23715
func Fn23715(*base.Module, int32, int32, int32) int32

//go:linkname Fn23716 github.com/syumai/phpwasm2go/p100.Fn23716
func Fn23716(*base.Module, int32, int32, int32) int32

//go:linkname Fn23721 github.com/syumai/phpwasm2go/p66.Fn23721
func Fn23721(*base.Module, int32, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)

//go:linkname Fn24000 github.com/syumai/phpwasm2go/p131.Fn24000
func Fn24000(*base.Module, int32, int32, int32)
