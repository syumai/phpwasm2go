//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn45 github.com/syumai/phpwasm2go/p101.Fn45
func Fn45(*base.Module, int32, int32) int64

//go:linkname Fn599 github.com/syumai/phpwasm2go/p139.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn603 github.com/syumai/phpwasm2go/p137.Fn603
func Fn603(*base.Module, int32, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p132.Fn604
func Fn604(*base.Module, int32, int32, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p136.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn688 github.com/syumai/phpwasm2go/p143.Fn688
func Fn688(*base.Module, int32) int32

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn700 github.com/syumai/phpwasm2go/p143.Fn700
func Fn700(*base.Module, int32, int32, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn717 github.com/syumai/phpwasm2go/p140.Fn717
func Fn717(*base.Module, int32, int32, int32) int32

//go:linkname Fn2392 github.com/syumai/phpwasm2go/p139.Fn2392
func Fn2392(*base.Module, int32, int32) int32

//go:linkname Fn2393 github.com/syumai/phpwasm2go/p141.Fn2393
func Fn2393(*base.Module, int32) int32

//go:linkname Fn2418 github.com/syumai/phpwasm2go/p138.Fn2418
func Fn2418(*base.Module, int32) int32

//go:linkname Fn2419 github.com/syumai/phpwasm2go/p141.Fn2419
func Fn2419(*base.Module, int32) int32

//go:linkname Fn2624 github.com/syumai/phpwasm2go/p141.Fn2624
func Fn2624(*base.Module, int32, int32)

//go:linkname Fn4475 github.com/syumai/phpwasm2go/p139.Fn4475
func Fn4475(*base.Module, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4603 github.com/syumai/phpwasm2go/p93.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p91.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p100.Fn4720
func Fn4720(*base.Module, int32)

//go:linkname Fn4741 github.com/syumai/phpwasm2go/p127.Fn4741
func Fn4741(*base.Module, int32) int32

//go:linkname Fn4750 github.com/syumai/phpwasm2go/p60.Fn4750
func Fn4750(*base.Module, int32, int32, int32) int32

//go:linkname Fn4751 github.com/syumai/phpwasm2go/p136.Fn4751
func Fn4751(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4770 github.com/syumai/phpwasm2go/p142.Fn4770
func Fn4770(*base.Module, int32, int32, int32) int32

//go:linkname Fn4771 github.com/syumai/phpwasm2go/p142.Fn4771
func Fn4771(*base.Module, int32, int32, int32) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p134.Fn4832
func Fn4832(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4833 github.com/syumai/phpwasm2go/p134.Fn4833
func Fn4833(*base.Module) int32

//go:linkname Fn4834 github.com/syumai/phpwasm2go/p130.Fn4834
func Fn4834(*base.Module, int32) int32

//go:linkname Fn4841 github.com/syumai/phpwasm2go/p51.Fn4841
func Fn4841(*base.Module, int32)

//go:linkname Fn4843 github.com/syumai/phpwasm2go/p141.Fn4843
func Fn4843(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4844 github.com/syumai/phpwasm2go/p136.Fn4844
func Fn4844(*base.Module, int32, int32, int32) int32

//go:linkname Fn4845 github.com/syumai/phpwasm2go/p140.Fn4845
func Fn4845(*base.Module, int32, int32, int32) int32

//go:linkname Fn4846 github.com/syumai/phpwasm2go/p67.Fn4846
func Fn4846(*base.Module, int32, int32) int32

//go:linkname Fn4847 github.com/syumai/phpwasm2go/p80.Fn4847
func Fn4847(*base.Module, int32, int32) int32

//go:linkname Fn4852 github.com/syumai/phpwasm2go/p123.Fn4852
func Fn4852(*base.Module, int32, int32) int32

//go:linkname Fn4856 github.com/syumai/phpwasm2go/p143.Fn4856
func Fn4856(*base.Module, int32, int32, int32) int32

//go:linkname Fn4858 github.com/syumai/phpwasm2go/p47.Fn4858
func Fn4858(*base.Module, int32, int32, int32)

//go:linkname Fn4872 github.com/syumai/phpwasm2go/p125.Fn4872
func Fn4872(*base.Module, int32, int32, int32) int32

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

//go:linkname Fn4884 github.com/syumai/phpwasm2go/p142.Fn4884
func Fn4884(*base.Module, int32)

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p25.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p125.Fn4887
func Fn4887(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4889 github.com/syumai/phpwasm2go/p142.Fn4889
func Fn4889(*base.Module, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p142.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p142.Fn4894
func Fn4894(*base.Module, int32) int32

//go:linkname Fn4896 github.com/syumai/phpwasm2go/p135.Fn4896
func Fn4896(*base.Module, int32, int32, int32) int32

//go:linkname Fn4899 github.com/syumai/phpwasm2go/p92.Fn4899
func Fn4899(*base.Module, int32)

//go:linkname Fn4905 github.com/syumai/phpwasm2go/p143.Fn4905
func Fn4905(*base.Module, int32, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p99.Fn4906
func Fn4906(*base.Module, int32, int32, int32)

//go:linkname Fn4907 github.com/syumai/phpwasm2go/p99.Fn4907
func Fn4907(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4910 github.com/syumai/phpwasm2go/p12.Fn4910
func Fn4910(*base.Module, int32) int32

//go:linkname Fn4918 github.com/syumai/phpwasm2go/p140.Fn4918
func Fn4918(*base.Module, int32) int32

//go:linkname Fn4925 github.com/syumai/phpwasm2go/p111.Fn4925
func Fn4925(*base.Module)

//go:linkname Fn4938 github.com/syumai/phpwasm2go/p128.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4939 github.com/syumai/phpwasm2go/p114.Fn4939
func Fn4939(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4940 github.com/syumai/phpwasm2go/p132.Fn4940
func Fn4940(*base.Module, int32) int32

//go:linkname Fn4941 github.com/syumai/phpwasm2go/p109.Fn4941
func Fn4941(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4942 github.com/syumai/phpwasm2go/p108.Fn4942
func Fn4942(*base.Module, int32, int32, int32)

//go:linkname Fn4943 github.com/syumai/phpwasm2go/p87.Fn4943
func Fn4943(*base.Module, int32, int32, int32) int32

//go:linkname Fn4944 github.com/syumai/phpwasm2go/p138.Fn4944
func Fn4944(*base.Module, int32) int32

//go:linkname Fn4948 github.com/syumai/phpwasm2go/p113.Fn4948
func Fn4948(*base.Module, int32, int32, int32)

//go:linkname Fn4950 github.com/syumai/phpwasm2go/p142.Fn4950
func Fn4950(*base.Module, int32) int32

//go:linkname Fn4952 github.com/syumai/phpwasm2go/p114.Fn4952
func Fn4952(*base.Module, int32, int32, int32)

//go:linkname Fn4953 github.com/syumai/phpwasm2go/p117.Fn4953
func Fn4953(*base.Module, int32, int32, int32)

//go:linkname Fn4956 github.com/syumai/phpwasm2go/p111.Fn4956
func Fn4956(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4957 github.com/syumai/phpwasm2go/p138.Fn4957
func Fn4957(*base.Module, int32, int32)

//go:linkname Fn4958 github.com/syumai/phpwasm2go/p111.Fn4958
func Fn4958(*base.Module, int32, int32, int32)

//go:linkname Fn4964 github.com/syumai/phpwasm2go/p79.Fn4964
func Fn4964(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4974 github.com/syumai/phpwasm2go/p142.Fn4974
func Fn4974(*base.Module)

//go:linkname Fn4975 github.com/syumai/phpwasm2go/p142.Fn4975
func Fn4975(*base.Module)

//go:linkname Fn4977 github.com/syumai/phpwasm2go/p127.Fn4977
func Fn4977(*base.Module, int32, int32, int32) int32

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p128.Fn4980
func Fn4980(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5012 github.com/syumai/phpwasm2go/p131.Fn5012
func Fn5012(*base.Module) int32

//go:linkname Fn5031 github.com/syumai/phpwasm2go/p132.Fn5031
func Fn5031(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5077 github.com/syumai/phpwasm2go/p139.Fn5077
func Fn5077(*base.Module, int32, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5159 github.com/syumai/phpwasm2go/p120.Fn5159
func Fn5159(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5202 github.com/syumai/phpwasm2go/p135.Fn5202
func Fn5202(*base.Module, int32, int32) int32

//go:linkname Fn5204 github.com/syumai/phpwasm2go/p125.Fn5204
func Fn5204(*base.Module, int32)

//go:linkname Fn5493 github.com/syumai/phpwasm2go/p129.Fn5493
func Fn5493(*base.Module, int32) int32

//go:linkname Fn5516 github.com/syumai/phpwasm2go/p142.Fn5516
func Fn5516(*base.Module, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5553 github.com/syumai/phpwasm2go/p135.Fn5553
func Fn5553(*base.Module, int32)

//go:linkname Fn5558 github.com/syumai/phpwasm2go/p142.Fn5558
func Fn5558(*base.Module, int32, int32, int32) int32

//go:linkname Fn5560 github.com/syumai/phpwasm2go/p141.Fn5560
func Fn5560(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5701 github.com/syumai/phpwasm2go/p117.Fn5701
func Fn5701(*base.Module, int32)

//go:linkname Fn5705 github.com/syumai/phpwasm2go/p130.Fn5705
func Fn5705(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5706 github.com/syumai/phpwasm2go/p69.Fn5706
func Fn5706(*base.Module, int32)

//go:linkname Fn5707 github.com/syumai/phpwasm2go/p53.Fn5707
func Fn5707(*base.Module, int32)

//go:linkname Fn5739 github.com/syumai/phpwasm2go/p126.Fn5739
func Fn5739(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5751 github.com/syumai/phpwasm2go/p91.Fn5751
func Fn5751(*base.Module, int32, int32)

//go:linkname Fn5753 github.com/syumai/phpwasm2go/p81.Fn5753
func Fn5753(*base.Module, int32, int32)

//go:linkname Fn5883 github.com/syumai/phpwasm2go/p55.Fn5883
func Fn5883(*base.Module, int32, int32, int32) int32

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p124.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5893 github.com/syumai/phpwasm2go/p106.Fn5893
func Fn5893(*base.Module, int32, int32) int32

//go:linkname Fn5897 github.com/syumai/phpwasm2go/p81.Fn5897
func Fn5897(*base.Module, int32, int32, int32) int32

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p124.Fn5898
func Fn5898(*base.Module, int32, int32)

//go:linkname Fn5900 github.com/syumai/phpwasm2go/p128.Fn5900
func Fn5900(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5980 github.com/syumai/phpwasm2go/p120.Fn5980
func Fn5980(*base.Module, int32, int32)

//go:linkname Fn6065 github.com/syumai/phpwasm2go/p133.Fn6065
func Fn6065(*base.Module, int32)

//go:linkname Fn6067 github.com/syumai/phpwasm2go/p140.Fn6067
func Fn6067(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6070 github.com/syumai/phpwasm2go/p132.Fn6070
func Fn6070(*base.Module, int32, int32, int32)

//go:linkname Fn6072 github.com/syumai/phpwasm2go/p122.Fn6072
func Fn6072(*base.Module, int32) int32

//go:linkname Fn6075 github.com/syumai/phpwasm2go/p101.Fn6075
func Fn6075(*base.Module, int32)

//go:linkname Fn6129 github.com/syumai/phpwasm2go/p30.Fn6129
func Fn6129(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6176 github.com/syumai/phpwasm2go/p70.Fn6176
func Fn6176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6183 github.com/syumai/phpwasm2go/p110.Fn6183
func Fn6183(*base.Module, int32, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12243 github.com/syumai/phpwasm2go/p12.Fn12243
func Fn12243(*base.Module, int32) float64

//go:linkname Fn12244 github.com/syumai/phpwasm2go/p12.Fn12244
func Fn12244(*base.Module, int32, int32) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12356 github.com/syumai/phpwasm2go/p142.Fn12356
func Fn12356(*base.Module, int32, int32) int32

//go:linkname Fn12488 github.com/syumai/phpwasm2go/p79.Fn12488
func Fn12488(*base.Module, int32, int32) int32

//go:linkname Fn13256 github.com/syumai/phpwasm2go/p108.Fn13256
func Fn13256(*base.Module, int32)

//go:linkname Fn13267 github.com/syumai/phpwasm2go/p124.Fn13267
func Fn13267(*base.Module, int32) int32

//go:linkname Fn13269 github.com/syumai/phpwasm2go/p91.Fn13269
func Fn13269(*base.Module, int32, int32, int32) int32

//go:linkname Fn13270 github.com/syumai/phpwasm2go/p94.Fn13270
func Fn13270(*base.Module, int32, int32) int32

//go:linkname Fn13750 github.com/syumai/phpwasm2go/p134.Fn13750
func Fn13750(*base.Module, int32, int32, int32) int32

//go:linkname Fn13765 github.com/syumai/phpwasm2go/p143.Fn13765
func Fn13765(*base.Module, int32) int32

//go:linkname Fn13777 github.com/syumai/phpwasm2go/p142.Fn13777
func Fn13777(*base.Module, int32)

//go:linkname Fn13780 github.com/syumai/phpwasm2go/p142.Fn13780
func Fn13780(*base.Module, int32, int32)

//go:linkname Fn13782 github.com/syumai/phpwasm2go/p140.Fn13782
func Fn13782(*base.Module, int32, int32, int32)

//go:linkname Fn13783 github.com/syumai/phpwasm2go/p143.Fn13783
func Fn13783(*base.Module, int32)

//go:linkname Fn13786 github.com/syumai/phpwasm2go/p143.Fn13786
func Fn13786(*base.Module, int32) int32

//go:linkname Fn13811 github.com/syumai/phpwasm2go/p138.Fn13811
func Fn13811(*base.Module, int32, int32, int32) int32

//go:linkname Fn13812 github.com/syumai/phpwasm2go/p135.Fn13812
func Fn13812(*base.Module, int32, int32, int32) int32

//go:linkname Fn13813 github.com/syumai/phpwasm2go/p137.Fn13813
func Fn13813(*base.Module, int32) int32

//go:linkname Fn13929 github.com/syumai/phpwasm2go/p133.Fn13929
func Fn13929(*base.Module, int32, int32, int32) int32

//go:linkname Fn13933 github.com/syumai/phpwasm2go/p123.Fn13933
func Fn13933(*base.Module, int32) int32

//go:linkname Fn13934 github.com/syumai/phpwasm2go/p105.Fn13934
func Fn13934(*base.Module, int32, int32)

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p143.Fn13939
func Fn13939(*base.Module, int32, int32) int32

//go:linkname Fn13941 github.com/syumai/phpwasm2go/p143.Fn13941
func Fn13941(*base.Module, int32)

//go:linkname Fn13956 github.com/syumai/phpwasm2go/p142.Fn13956
func Fn13956(*base.Module, int32, int32) int32

//go:linkname Fn13958 github.com/syumai/phpwasm2go/p135.Fn13958
func Fn13958(*base.Module, int32, int32)

//go:linkname Fn13962 github.com/syumai/phpwasm2go/p140.Fn13962
func Fn13962(*base.Module, int32, int32, int32) int32

//go:linkname Fn13964 github.com/syumai/phpwasm2go/p136.Fn13964
func Fn13964(*base.Module, int32, int32) int32

//go:linkname Fn13966 github.com/syumai/phpwasm2go/p128.Fn13966
func Fn13966(*base.Module, int32, int32)

//go:linkname Fn13980 github.com/syumai/phpwasm2go/p139.Fn13980
func Fn13980(*base.Module, int32, int32, int32)

//go:linkname Fn13983 github.com/syumai/phpwasm2go/p137.Fn13983
func Fn13983(*base.Module, int32, int32, int32) int32

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p105.Fn13984
func Fn13984(*base.Module, int32, int32, int32) int32

//go:linkname Fn13987 github.com/syumai/phpwasm2go/p120.Fn13987
func Fn13987(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13989 github.com/syumai/phpwasm2go/p135.Fn13989
func Fn13989(*base.Module, int32, int32) int32

//go:linkname Fn13991 github.com/syumai/phpwasm2go/p134.Fn13991
func Fn13991(*base.Module, int32, int32, int32) int32

//go:linkname Fn13992 github.com/syumai/phpwasm2go/p140.Fn13992
func Fn13992(*base.Module, int32, int32) int32

//go:linkname Fn13999 github.com/syumai/phpwasm2go/p138.Fn13999
func Fn13999(*base.Module, int32, int32)

//go:linkname Fn14000 github.com/syumai/phpwasm2go/p79.Fn14000
func Fn14000(*base.Module, int32, int32, int32)

//go:linkname Fn24412 github.com/syumai/phpwasm2go/p126.Fn24412
func Fn24412(*base.Module, int32) int32

//go:linkname Fn24468 github.com/syumai/phpwasm2go/p78.Fn24468
func Fn24468(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24574 github.com/syumai/phpwasm2go/p70.Fn24574
func Fn24574(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24578 github.com/syumai/phpwasm2go/p53.Fn24578
func Fn24578(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24582 github.com/syumai/phpwasm2go/p66.Fn24582
func Fn24582(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn24585 github.com/syumai/phpwasm2go/p138.Fn24585
func Fn24585(*base.Module, int32, int64, int64, int32)

//go:linkname Fn24862 github.com/syumai/phpwasm2go/p136.Fn24862
func Fn24862(*base.Module, int32, int32, int32)
