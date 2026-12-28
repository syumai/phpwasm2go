//go:build !arm64 && !amd64

package p18

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn417 github.com/syumai/phpwasm2go/p138.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn432 github.com/syumai/phpwasm2go/p135.Fn432
func Fn432(*base.Module, int32, int32) int32

//go:linkname Fn434 github.com/syumai/phpwasm2go/p143.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn594 github.com/syumai/phpwasm2go/p140.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn597 github.com/syumai/phpwasm2go/p139.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p137.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn606 github.com/syumai/phpwasm2go/p122.Fn606
func Fn606(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p136.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p89.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn686 github.com/syumai/phpwasm2go/p143.Fn686
func Fn686(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p96.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn806 github.com/syumai/phpwasm2go/p141.Fn806
func Fn806(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn903 github.com/syumai/phpwasm2go/p141.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p94.Fn2074
func Fn2074(*base.Module, int32, int32, int32)

//go:linkname Fn2077 github.com/syumai/phpwasm2go/p91.Fn2077
func Fn2077(*base.Module, int32, int32, int32)

//go:linkname Fn2079 github.com/syumai/phpwasm2go/p25.Fn2079
func Fn2079(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2140 github.com/syumai/phpwasm2go/p143.Fn2140
func Fn2140(*base.Module, int32, int32, int32) int32

//go:linkname Fn3228 github.com/syumai/phpwasm2go/p52.Fn3228
func Fn3228(*base.Module, int32, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4558 github.com/syumai/phpwasm2go/p137.Fn4558
func Fn4558(*base.Module) int32

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4590 github.com/syumai/phpwasm2go/p108.Fn4590
func Fn4590(*base.Module, int32, int32, int32) int32

//go:linkname Fn4601 github.com/syumai/phpwasm2go/p93.Fn4601
func Fn4601(*base.Module, int32, int32, int32) int32

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p83.Fn4706
func Fn4706(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4713 github.com/syumai/phpwasm2go/p96.Fn4713
func Fn4713(*base.Module, int32, int32) int32

//go:linkname Fn4718 github.com/syumai/phpwasm2go/p100.Fn4718
func Fn4718(*base.Module, int32)

//go:linkname Fn4749 github.com/syumai/phpwasm2go/p136.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4783 github.com/syumai/phpwasm2go/p123.Fn4783
func Fn4783(*base.Module, int32, int32) int32

//go:linkname Fn4799 github.com/syumai/phpwasm2go/p138.Fn4799
func Fn4799(*base.Module)

//go:linkname Fn4800 github.com/syumai/phpwasm2go/p134.Fn4800
func Fn4800(*base.Module)

//go:linkname Fn4805 github.com/syumai/phpwasm2go/p141.Fn4805
func Fn4805(*base.Module, int32) int32

//go:linkname Fn4815 github.com/syumai/phpwasm2go/p85.Fn4815
func Fn4815(*base.Module, int32, int32) int32

//go:linkname Fn4820 github.com/syumai/phpwasm2go/p133.Fn4820
func Fn4820(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4822 github.com/syumai/phpwasm2go/p130.Fn4822
func Fn4822(*base.Module, int32) int32

//go:linkname Fn4829 github.com/syumai/phpwasm2go/p107.Fn4829
func Fn4829(*base.Module, int32, int32, int32)

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p134.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/phpwasm2go/p134.Fn4831
func Fn4831(*base.Module) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p129.Fn4832
func Fn4832(*base.Module, int32) int32

//go:linkname Fn4838 github.com/syumai/phpwasm2go/p128.Fn4838
func Fn4838(*base.Module, int32, int32, int32)

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p51.Fn4839
func Fn4839(*base.Module, int32)

//go:linkname Fn4848 github.com/syumai/phpwasm2go/p141.Fn4848
func Fn4848(*base.Module, int32) int32

//go:linkname Fn4854 github.com/syumai/phpwasm2go/p143.Fn4854
func Fn4854(*base.Module, int32, int32, int32) int32

//go:linkname Fn4855 github.com/syumai/phpwasm2go/p124.Fn4855
func Fn4855(*base.Module, int32)

//go:linkname Fn4856 github.com/syumai/phpwasm2go/p47.Fn4856
func Fn4856(*base.Module, int32, int32, int32)

//go:linkname Fn4859 github.com/syumai/phpwasm2go/p139.Fn4859
func Fn4859(*base.Module, int32) int32

//go:linkname Fn4860 github.com/syumai/phpwasm2go/p138.Fn4860
func Fn4860(*base.Module, int32, int32)

//go:linkname Fn4861 github.com/syumai/phpwasm2go/p139.Fn4861
func Fn4861(*base.Module, int32, int32) int32

//go:linkname Fn4862 github.com/syumai/phpwasm2go/p72.Fn4862
func Fn4862(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4863 github.com/syumai/phpwasm2go/p142.Fn4863
func Fn4863(*base.Module, int32, int32)

//go:linkname Fn4867 github.com/syumai/phpwasm2go/p134.Fn4867
func Fn4867(*base.Module, int32)

//go:linkname Fn4868 github.com/syumai/phpwasm2go/p26.Fn4868
func Fn4868(*base.Module, int32, int32)

//go:linkname Fn4870 github.com/syumai/phpwasm2go/p125.Fn4870
func Fn4870(*base.Module, int32, int32, int32) int32

//go:linkname Fn4871 github.com/syumai/phpwasm2go/p143.Fn4871
func Fn4871(*base.Module, int32, int32)

//go:linkname Fn4872 github.com/syumai/phpwasm2go/p128.Fn4872
func Fn4872(*base.Module, int32, int32, int32)

//go:linkname Fn4873 github.com/syumai/phpwasm2go/p121.Fn4873
func Fn4873(*base.Module, int32) int32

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

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p143.Fn4881
func Fn4881(*base.Module, int32) int32

//go:linkname Fn4882 github.com/syumai/phpwasm2go/p142.Fn4882
func Fn4882(*base.Module, int32)

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p25.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p134.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4886 github.com/syumai/phpwasm2go/p142.Fn4886
func Fn4886(*base.Module, int32)

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p142.Fn4887
func Fn4887(*base.Module, int32) int32

//go:linkname Fn4888 github.com/syumai/phpwasm2go/p142.Fn4888
func Fn4888(*base.Module, int32) int32

//go:linkname Fn4889 github.com/syumai/phpwasm2go/p140.Fn4889
func Fn4889(*base.Module, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p119.Fn4890
func Fn4890(*base.Module, int32, int32) int32

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p142.Fn4892
func Fn4892(*base.Module, int32) int32

//go:linkname Fn4893 github.com/syumai/phpwasm2go/p125.Fn4893
func Fn4893(*base.Module, int32, int32, int32)

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p135.Fn4894
func Fn4894(*base.Module, int32, int32, int32) int32

//go:linkname Fn4896 github.com/syumai/phpwasm2go/p135.Fn4896
func Fn4896(*base.Module, int32, int32)

//go:linkname Fn4897 github.com/syumai/phpwasm2go/p92.Fn4897
func Fn4897(*base.Module, int32)

//go:linkname Fn4899 github.com/syumai/phpwasm2go/p136.Fn4899
func Fn4899(*base.Module, int32) int32

//go:linkname Fn4900 github.com/syumai/phpwasm2go/p138.Fn4900
func Fn4900(*base.Module, int32, int32, int32)

//go:linkname Fn4901 github.com/syumai/phpwasm2go/p88.Fn4901
func Fn4901(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4902 github.com/syumai/phpwasm2go/p141.Fn4902
func Fn4902(*base.Module, int32, int32)

//go:linkname Fn4904 github.com/syumai/phpwasm2go/p99.Fn4904
func Fn4904(*base.Module, int32, int32, int32)

//go:linkname Fn4905 github.com/syumai/phpwasm2go/p99.Fn4905
func Fn4905(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p138.Fn4906
func Fn4906(*base.Module, int32)

//go:linkname Fn4908 github.com/syumai/phpwasm2go/p12.Fn4908
func Fn4908(*base.Module, int32) int32

//go:linkname Fn4909 github.com/syumai/phpwasm2go/p73.Fn4909
func Fn4909(*base.Module, int32)

//go:linkname Fn4910 github.com/syumai/phpwasm2go/p142.Fn4910
func Fn4910(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4911 github.com/syumai/phpwasm2go/p139.Fn4911
func Fn4911(*base.Module, int32, int32)

//go:linkname Fn4912 github.com/syumai/phpwasm2go/p140.Fn4912
func Fn4912(*base.Module, int32, int32) int32

//go:linkname Fn4913 github.com/syumai/phpwasm2go/p126.Fn4913
func Fn4913(*base.Module, int32, int32, int32) int32

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p62.Fn4914
func Fn4914(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4916 github.com/syumai/phpwasm2go/p140.Fn4916
func Fn4916(*base.Module, int32) int32

//go:linkname Fn4942 github.com/syumai/phpwasm2go/p138.Fn4942
func Fn4942(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5005 github.com/syumai/phpwasm2go/p131.Fn5005
func Fn5005(*base.Module) int32

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p131.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5016 github.com/syumai/phpwasm2go/p131.Fn5016
func Fn5016(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p58.Fn5033
func Fn5033(*base.Module, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p136.Fn5035
func Fn5035(*base.Module, int32, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p10.Fn5044
func Fn5044(*base.Module, int32) int32

//go:linkname Fn5045 github.com/syumai/phpwasm2go/p141.Fn5045
func Fn5045(*base.Module, int32, int32) int32

//go:linkname Fn10195 github.com/syumai/phpwasm2go/p142.Fn10195
func Fn10195(*base.Module, int32, int32)

//go:linkname Fn12117 github.com/syumai/phpwasm2go/p139.Fn12117
func Fn12117(*base.Module, int32, int32, int32) int32

//go:linkname Fn12154 github.com/syumai/phpwasm2go/p142.Fn12154
func Fn12154(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12159 github.com/syumai/phpwasm2go/p81.Fn12159
func Fn12159(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p109.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p60.Fn12466
func Fn12466(*base.Module, int32, int32, int32) int32

//go:linkname Fn15752 github.com/syumai/phpwasm2go/p140.Fn15752
func Fn15752(*base.Module, int32, int32) int32

//go:linkname Fn15757 github.com/syumai/phpwasm2go/p140.Fn15757
func Fn15757(*base.Module, int32, int32)

//go:linkname Fn16115 github.com/syumai/phpwasm2go/p141.Fn16115
func Fn16115(*base.Module, int32, int32)

//go:linkname Fn16117 github.com/syumai/phpwasm2go/p139.Fn16117
func Fn16117(*base.Module, int32, int32) int32

//go:linkname Fn16121 github.com/syumai/phpwasm2go/p135.Fn16121
func Fn16121(*base.Module, int32, int32)

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p141.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16129 github.com/syumai/phpwasm2go/p143.Fn16129
func Fn16129(*base.Module, int32, int32)

//go:linkname Fn16130 github.com/syumai/phpwasm2go/p143.Fn16130
func Fn16130(*base.Module, int32, int32)

//go:linkname Fn16133 github.com/syumai/phpwasm2go/p141.Fn16133
func Fn16133(*base.Module, int32, int32, int32)

//go:linkname Fn16136 github.com/syumai/phpwasm2go/p139.Fn16136
func Fn16136(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16137 github.com/syumai/phpwasm2go/p127.Fn16137
func Fn16137(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16139 github.com/syumai/phpwasm2go/p117.Fn16139
func Fn16139(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16141 github.com/syumai/phpwasm2go/p107.Fn16141
func Fn16141(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16143 github.com/syumai/phpwasm2go/p79.Fn16143
func Fn16143(*base.Module, int32, int32, int32) int32

//go:linkname Fn16154 github.com/syumai/phpwasm2go/p120.Fn16154
func Fn16154(*base.Module, int32, int32, int32)

//go:linkname Fn16155 github.com/syumai/phpwasm2go/p107.Fn16155
func Fn16155(*base.Module, int32, int32)

//go:linkname Fn16156 github.com/syumai/phpwasm2go/p21.Fn16156
func Fn16156(*base.Module, int32, int32)

//go:linkname Fn16157 github.com/syumai/phpwasm2go/p125.Fn16157
func Fn16157(*base.Module, int32, int32)

//go:linkname Fn16158 github.com/syumai/phpwasm2go/p122.Fn16158
func Fn16158(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16162 github.com/syumai/phpwasm2go/p98.Fn16162
func Fn16162(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16163 github.com/syumai/phpwasm2go/p122.Fn16163
func Fn16163(*base.Module, int32, int32, int32)

//go:linkname Fn16164 github.com/syumai/phpwasm2go/p116.Fn16164
func Fn16164(*base.Module, int32, int32, int32)

//go:linkname Fn16165 github.com/syumai/phpwasm2go/p103.Fn16165
func Fn16165(*base.Module, int32, int32, int32)

//go:linkname Fn16166 github.com/syumai/phpwasm2go/p86.Fn16166
func Fn16166(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16167 github.com/syumai/phpwasm2go/p129.Fn16167
func Fn16167(*base.Module, int32, int32)

//go:linkname Fn16223 github.com/syumai/phpwasm2go/p86.Fn16223
func Fn16223(*base.Module, int32) int32

//go:linkname Fn16224 github.com/syumai/phpwasm2go/p141.Fn16224
func Fn16224(*base.Module, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17637 github.com/syumai/phpwasm2go/p86.Fn17637
func Fn17637(*base.Module, int32, int32) int32

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32)

//go:linkname Fn24536 github.com/syumai/phpwasm2go/p143.Fn24536
func Fn24536(*base.Module, int32, int32, int32) int32

//go:linkname Fn24538 github.com/syumai/phpwasm2go/p143.Fn24538
func Fn24538(*base.Module, int32, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p103.Fn24556
func Fn24556(*base.Module, int32, int32, int32) int32

//go:linkname Fn24859 github.com/syumai/phpwasm2go/p136.Fn24859
func Fn24859(*base.Module, int32, int32, int32)
