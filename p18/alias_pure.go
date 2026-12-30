//go:build !arm64 && !amd64

package p18

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p135.Fn434
func Fn434(*base.Module, int32, int32) int32

//go:linkname Fn436 github.com/syumai/phpwasm2go/p143.Fn436
func Fn436(*base.Module, int32)

//go:linkname Fn596 github.com/syumai/phpwasm2go/p140.Fn596
func Fn596(*base.Module, int32) int32

//go:linkname Fn599 github.com/syumai/phpwasm2go/p139.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn603 github.com/syumai/phpwasm2go/p137.Fn603
func Fn603(*base.Module, int32, int32) int32

//go:linkname Fn608 github.com/syumai/phpwasm2go/p122.Fn608
func Fn608(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p136.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn623 github.com/syumai/phpwasm2go/p89.Fn623
func Fn623(*base.Module, int32)

//go:linkname Fn688 github.com/syumai/phpwasm2go/p143.Fn688
func Fn688(*base.Module, int32) int32

//go:linkname Fn794 github.com/syumai/phpwasm2go/p57.Fn794
func Fn794(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn807 github.com/syumai/phpwasm2go/p96.Fn807
func Fn807(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn808 github.com/syumai/phpwasm2go/p141.Fn808
func Fn808(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn905 github.com/syumai/phpwasm2go/p141.Fn905
func Fn905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2076 github.com/syumai/phpwasm2go/p94.Fn2076
func Fn2076(*base.Module, int32, int32, int32)

//go:linkname Fn2079 github.com/syumai/phpwasm2go/p91.Fn2079
func Fn2079(*base.Module, int32, int32, int32)

//go:linkname Fn2081 github.com/syumai/phpwasm2go/p25.Fn2081
func Fn2081(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2142 github.com/syumai/phpwasm2go/p143.Fn2142
func Fn2142(*base.Module, int32, int32, int32) int32

//go:linkname Fn3230 github.com/syumai/phpwasm2go/p52.Fn3230
func Fn3230(*base.Module, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p108.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4603 github.com/syumai/phpwasm2go/p93.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4708 github.com/syumai/phpwasm2go/p83.Fn4708
func Fn4708(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4715 github.com/syumai/phpwasm2go/p96.Fn4715
func Fn4715(*base.Module, int32, int32) int32

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p100.Fn4720
func Fn4720(*base.Module, int32)

//go:linkname Fn4751 github.com/syumai/phpwasm2go/p136.Fn4751
func Fn4751(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4785 github.com/syumai/phpwasm2go/p123.Fn4785
func Fn4785(*base.Module, int32, int32) int32

//go:linkname Fn4801 github.com/syumai/phpwasm2go/p138.Fn4801
func Fn4801(*base.Module)

//go:linkname Fn4802 github.com/syumai/phpwasm2go/p134.Fn4802
func Fn4802(*base.Module)

//go:linkname Fn4807 github.com/syumai/phpwasm2go/p141.Fn4807
func Fn4807(*base.Module, int32) int32

//go:linkname Fn4817 github.com/syumai/phpwasm2go/p85.Fn4817
func Fn4817(*base.Module, int32, int32) int32

//go:linkname Fn4822 github.com/syumai/phpwasm2go/p134.Fn4822
func Fn4822(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4824 github.com/syumai/phpwasm2go/p130.Fn4824
func Fn4824(*base.Module, int32) int32

//go:linkname Fn4831 github.com/syumai/phpwasm2go/p107.Fn4831
func Fn4831(*base.Module, int32, int32, int32)

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p134.Fn4832
func Fn4832(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4833 github.com/syumai/phpwasm2go/p134.Fn4833
func Fn4833(*base.Module) int32

//go:linkname Fn4834 github.com/syumai/phpwasm2go/p130.Fn4834
func Fn4834(*base.Module, int32) int32

//go:linkname Fn4840 github.com/syumai/phpwasm2go/p128.Fn4840
func Fn4840(*base.Module, int32, int32, int32)

//go:linkname Fn4841 github.com/syumai/phpwasm2go/p51.Fn4841
func Fn4841(*base.Module, int32)

//go:linkname Fn4850 github.com/syumai/phpwasm2go/p141.Fn4850
func Fn4850(*base.Module, int32) int32

//go:linkname Fn4856 github.com/syumai/phpwasm2go/p143.Fn4856
func Fn4856(*base.Module, int32, int32, int32) int32

//go:linkname Fn4857 github.com/syumai/phpwasm2go/p124.Fn4857
func Fn4857(*base.Module, int32)

//go:linkname Fn4858 github.com/syumai/phpwasm2go/p47.Fn4858
func Fn4858(*base.Module, int32, int32, int32)

//go:linkname Fn4861 github.com/syumai/phpwasm2go/p139.Fn4861
func Fn4861(*base.Module, int32) int32

//go:linkname Fn4862 github.com/syumai/phpwasm2go/p138.Fn4862
func Fn4862(*base.Module, int32, int32)

//go:linkname Fn4863 github.com/syumai/phpwasm2go/p139.Fn4863
func Fn4863(*base.Module, int32, int32) int32

//go:linkname Fn4864 github.com/syumai/phpwasm2go/p72.Fn4864
func Fn4864(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4865 github.com/syumai/phpwasm2go/p142.Fn4865
func Fn4865(*base.Module, int32, int32)

//go:linkname Fn4869 github.com/syumai/phpwasm2go/p134.Fn4869
func Fn4869(*base.Module, int32)

//go:linkname Fn4870 github.com/syumai/phpwasm2go/p26.Fn4870
func Fn4870(*base.Module, int32, int32)

//go:linkname Fn4872 github.com/syumai/phpwasm2go/p125.Fn4872
func Fn4872(*base.Module, int32, int32, int32) int32

//go:linkname Fn4873 github.com/syumai/phpwasm2go/p143.Fn4873
func Fn4873(*base.Module, int32, int32)

//go:linkname Fn4874 github.com/syumai/phpwasm2go/p128.Fn4874
func Fn4874(*base.Module, int32, int32, int32)

//go:linkname Fn4875 github.com/syumai/phpwasm2go/p121.Fn4875
func Fn4875(*base.Module, int32) int32

//go:linkname Fn4877 github.com/syumai/phpwasm2go/p136.Fn4877
func Fn4877(*base.Module, int32)

//go:linkname Fn4879 github.com/syumai/phpwasm2go/p126.Fn4879
func Fn4879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p142.Fn4880
func Fn4880(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p141.Fn4881
func Fn4881(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4882 github.com/syumai/phpwasm2go/p117.Fn4882
func Fn4882(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p143.Fn4883
func Fn4883(*base.Module, int32) int32

//go:linkname Fn4884 github.com/syumai/phpwasm2go/p142.Fn4884
func Fn4884(*base.Module, int32)

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p25.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p125.Fn4887
func Fn4887(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4888 github.com/syumai/phpwasm2go/p141.Fn4888
func Fn4888(*base.Module, int32)

//go:linkname Fn4889 github.com/syumai/phpwasm2go/p142.Fn4889
func Fn4889(*base.Module, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p142.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4891 github.com/syumai/phpwasm2go/p140.Fn4891
func Fn4891(*base.Module, int32) int32

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p119.Fn4892
func Fn4892(*base.Module, int32, int32) int32

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p142.Fn4894
func Fn4894(*base.Module, int32) int32

//go:linkname Fn4895 github.com/syumai/phpwasm2go/p125.Fn4895
func Fn4895(*base.Module, int32, int32, int32)

//go:linkname Fn4896 github.com/syumai/phpwasm2go/p135.Fn4896
func Fn4896(*base.Module, int32, int32, int32) int32

//go:linkname Fn4898 github.com/syumai/phpwasm2go/p135.Fn4898
func Fn4898(*base.Module, int32, int32)

//go:linkname Fn4899 github.com/syumai/phpwasm2go/p92.Fn4899
func Fn4899(*base.Module, int32)

//go:linkname Fn4901 github.com/syumai/phpwasm2go/p136.Fn4901
func Fn4901(*base.Module, int32) int32

//go:linkname Fn4902 github.com/syumai/phpwasm2go/p138.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/phpwasm2go/p88.Fn4903
func Fn4903(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4904 github.com/syumai/phpwasm2go/p141.Fn4904
func Fn4904(*base.Module, int32, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p99.Fn4906
func Fn4906(*base.Module, int32, int32, int32)

//go:linkname Fn4907 github.com/syumai/phpwasm2go/p99.Fn4907
func Fn4907(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4908 github.com/syumai/phpwasm2go/p138.Fn4908
func Fn4908(*base.Module, int32)

//go:linkname Fn4910 github.com/syumai/phpwasm2go/p12.Fn4910
func Fn4910(*base.Module, int32) int32

//go:linkname Fn4911 github.com/syumai/phpwasm2go/p73.Fn4911
func Fn4911(*base.Module, int32)

//go:linkname Fn4912 github.com/syumai/phpwasm2go/p142.Fn4912
func Fn4912(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4913 github.com/syumai/phpwasm2go/p139.Fn4913
func Fn4913(*base.Module, int32, int32)

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p140.Fn4914
func Fn4914(*base.Module, int32, int32) int32

//go:linkname Fn4915 github.com/syumai/phpwasm2go/p126.Fn4915
func Fn4915(*base.Module, int32, int32, int32) int32

//go:linkname Fn4916 github.com/syumai/phpwasm2go/p62.Fn4916
func Fn4916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4918 github.com/syumai/phpwasm2go/p140.Fn4918
func Fn4918(*base.Module, int32) int32

//go:linkname Fn4944 github.com/syumai/phpwasm2go/p138.Fn4944
func Fn4944(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5007 github.com/syumai/phpwasm2go/p131.Fn5007
func Fn5007(*base.Module) int32

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5012 github.com/syumai/phpwasm2go/p131.Fn5012
func Fn5012(*base.Module) int32

//go:linkname Fn5018 github.com/syumai/phpwasm2go/p131.Fn5018
func Fn5018(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p58.Fn5035
func Fn5035(*base.Module, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5046 github.com/syumai/phpwasm2go/p10.Fn5046
func Fn5046(*base.Module, int32) int32

//go:linkname Fn5047 github.com/syumai/phpwasm2go/p141.Fn5047
func Fn5047(*base.Module, int32, int32) int32

//go:linkname Fn10197 github.com/syumai/phpwasm2go/p142.Fn10197
func Fn10197(*base.Module, int32, int32)

//go:linkname Fn12119 github.com/syumai/phpwasm2go/p139.Fn12119
func Fn12119(*base.Module, int32, int32, int32) int32

//go:linkname Fn12156 github.com/syumai/phpwasm2go/p142.Fn12156
func Fn12156(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12161 github.com/syumai/phpwasm2go/p81.Fn12161
func Fn12161(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12233 github.com/syumai/phpwasm2go/p109.Fn12233
func Fn12233(*base.Module, int32, int32)

//go:linkname Fn12468 github.com/syumai/phpwasm2go/p60.Fn12468
func Fn12468(*base.Module, int32, int32, int32) int32

//go:linkname Fn15754 github.com/syumai/phpwasm2go/p140.Fn15754
func Fn15754(*base.Module, int32, int32) int32

//go:linkname Fn15759 github.com/syumai/phpwasm2go/p140.Fn15759
func Fn15759(*base.Module, int32, int32)

//go:linkname Fn16117 github.com/syumai/phpwasm2go/p141.Fn16117
func Fn16117(*base.Module, int32, int32)

//go:linkname Fn16119 github.com/syumai/phpwasm2go/p139.Fn16119
func Fn16119(*base.Module, int32, int32) int32

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p135.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16125 github.com/syumai/phpwasm2go/p141.Fn16125
func Fn16125(*base.Module, int32, int32)

//go:linkname Fn16131 github.com/syumai/phpwasm2go/p143.Fn16131
func Fn16131(*base.Module, int32, int32)

//go:linkname Fn16132 github.com/syumai/phpwasm2go/p143.Fn16132
func Fn16132(*base.Module, int32, int32)

//go:linkname Fn16135 github.com/syumai/phpwasm2go/p141.Fn16135
func Fn16135(*base.Module, int32, int32, int32)

//go:linkname Fn16138 github.com/syumai/phpwasm2go/p139.Fn16138
func Fn16138(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16139 github.com/syumai/phpwasm2go/p127.Fn16139
func Fn16139(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16141 github.com/syumai/phpwasm2go/p117.Fn16141
func Fn16141(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16143 github.com/syumai/phpwasm2go/p107.Fn16143
func Fn16143(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16145 github.com/syumai/phpwasm2go/p79.Fn16145
func Fn16145(*base.Module, int32, int32, int32) int32

//go:linkname Fn16156 github.com/syumai/phpwasm2go/p120.Fn16156
func Fn16156(*base.Module, int32, int32, int32)

//go:linkname Fn16157 github.com/syumai/phpwasm2go/p107.Fn16157
func Fn16157(*base.Module, int32, int32)

//go:linkname Fn16158 github.com/syumai/phpwasm2go/p21.Fn16158
func Fn16158(*base.Module, int32, int32)

//go:linkname Fn16159 github.com/syumai/phpwasm2go/p125.Fn16159
func Fn16159(*base.Module, int32, int32)

//go:linkname Fn16160 github.com/syumai/phpwasm2go/p122.Fn16160
func Fn16160(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16164 github.com/syumai/phpwasm2go/p98.Fn16164
func Fn16164(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16165 github.com/syumai/phpwasm2go/p122.Fn16165
func Fn16165(*base.Module, int32, int32, int32)

//go:linkname Fn16166 github.com/syumai/phpwasm2go/p116.Fn16166
func Fn16166(*base.Module, int32, int32, int32)

//go:linkname Fn16167 github.com/syumai/phpwasm2go/p103.Fn16167
func Fn16167(*base.Module, int32, int32, int32)

//go:linkname Fn16168 github.com/syumai/phpwasm2go/p86.Fn16168
func Fn16168(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16169 github.com/syumai/phpwasm2go/p129.Fn16169
func Fn16169(*base.Module, int32, int32)

//go:linkname Fn16225 github.com/syumai/phpwasm2go/p86.Fn16225
func Fn16225(*base.Module, int32) int32

//go:linkname Fn16226 github.com/syumai/phpwasm2go/p141.Fn16226
func Fn16226(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17639 github.com/syumai/phpwasm2go/p86.Fn17639
func Fn17639(*base.Module, int32, int32) int32

//go:linkname Fn24344 github.com/syumai/phpwasm2go/p142.Fn24344
func Fn24344(*base.Module, int32, int32)

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p143.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32

//go:linkname Fn24541 github.com/syumai/phpwasm2go/p143.Fn24541
func Fn24541(*base.Module, int32, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24559 github.com/syumai/phpwasm2go/p103.Fn24559
func Fn24559(*base.Module, int32, int32, int32) int32

//go:linkname Fn24862 github.com/syumai/phpwasm2go/p136.Fn24862
func Fn24862(*base.Module, int32, int32, int32)
