//go:build !amd64 && (!arm64 || go1.27)

package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn270 github.com/syumai/phpwasm2go/p116.Fn270
func Fn270(*base.Module, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p119.Fn284
func Fn284(*base.Module, int32, int32, int32) int32

//go:linkname Fn286 github.com/syumai/phpwasm2go/p100.Fn286
func Fn286(*base.Module, int32, int32, int32)

//go:linkname Fn436 github.com/syumai/phpwasm2go/p143.Fn436
func Fn436(*base.Module, int32)

//go:linkname Fn596 github.com/syumai/phpwasm2go/p140.Fn596
func Fn596(*base.Module, int32) int32

//go:linkname Fn604 github.com/syumai/phpwasm2go/p132.Fn604
func Fn604(*base.Module, int32, int32, int32) int32

//go:linkname Fn607 github.com/syumai/phpwasm2go/p108.Fn607
func Fn607(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn612 github.com/syumai/phpwasm2go/p136.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn623 github.com/syumai/phpwasm2go/p89.Fn623
func Fn623(*base.Module, int32)

//go:linkname Fn783 github.com/syumai/phpwasm2go/p142.Fn783
func Fn783(*base.Module, int32, int32, int32) int32

//go:linkname Fn785 github.com/syumai/phpwasm2go/p137.Fn785
func Fn785(*base.Module, int32, int32, int32)

//go:linkname Fn786 github.com/syumai/phpwasm2go/p143.Fn786
func Fn786(*base.Module, int32) int32

//go:linkname Fn794 github.com/syumai/phpwasm2go/p57.Fn794
func Fn794(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn807 github.com/syumai/phpwasm2go/p96.Fn807
func Fn807(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4475 github.com/syumai/phpwasm2go/p139.Fn4475
func Fn4475(*base.Module, int32, int32) int32

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4563 github.com/syumai/phpwasm2go/p130.Fn4563
func Fn4563(*base.Module, int32) int32

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4603 github.com/syumai/phpwasm2go/p93.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4708 github.com/syumai/phpwasm2go/p83.Fn4708
func Fn4708(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4741 github.com/syumai/phpwasm2go/p127.Fn4741
func Fn4741(*base.Module, int32) int32

//go:linkname Fn4751 github.com/syumai/phpwasm2go/p136.Fn4751
func Fn4751(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4785 github.com/syumai/phpwasm2go/p123.Fn4785
func Fn4785(*base.Module, int32, int32) int32

//go:linkname Fn4823 github.com/syumai/phpwasm2go/p119.Fn4823
func Fn4823(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4824 github.com/syumai/phpwasm2go/p130.Fn4824
func Fn4824(*base.Module, int32) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p134.Fn4832
func Fn4832(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4833 github.com/syumai/phpwasm2go/p134.Fn4833
func Fn4833(*base.Module) int32

//go:linkname Fn4834 github.com/syumai/phpwasm2go/p130.Fn4834
func Fn4834(*base.Module, int32) int32

//go:linkname Fn4841 github.com/syumai/phpwasm2go/p51.Fn4841
func Fn4841(*base.Module, int32)

//go:linkname Fn4846 github.com/syumai/phpwasm2go/p67.Fn4846
func Fn4846(*base.Module, int32, int32) int32

//go:linkname Fn4848 github.com/syumai/phpwasm2go/p142.Fn4848
func Fn4848(*base.Module, int32, int32, int32) int32

//go:linkname Fn4849 github.com/syumai/phpwasm2go/p111.Fn4849
func Fn4849(*base.Module, int32, int32, int32) int32

//go:linkname Fn4850 github.com/syumai/phpwasm2go/p141.Fn4850
func Fn4850(*base.Module, int32) int32

//go:linkname Fn4854 github.com/syumai/phpwasm2go/p142.Fn4854
func Fn4854(*base.Module, int32, int32, int32) int32

//go:linkname Fn4867 github.com/syumai/phpwasm2go/p139.Fn4867
func Fn4867(*base.Module, int32) int32

//go:linkname Fn4869 github.com/syumai/phpwasm2go/p134.Fn4869
func Fn4869(*base.Module, int32)

//go:linkname Fn4870 github.com/syumai/phpwasm2go/p26.Fn4870
func Fn4870(*base.Module, int32, int32)

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p142.Fn4880
func Fn4880(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p141.Fn4881
func Fn4881(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4882 github.com/syumai/phpwasm2go/p117.Fn4882
func Fn4882(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4887 github.com/syumai/phpwasm2go/p125.Fn4887
func Fn4887(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4894 github.com/syumai/phpwasm2go/p142.Fn4894
func Fn4894(*base.Module, int32) int32

//go:linkname Fn4895 github.com/syumai/phpwasm2go/p125.Fn4895
func Fn4895(*base.Module, int32, int32, int32)

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p99.Fn4906
func Fn4906(*base.Module, int32, int32, int32)

//go:linkname Fn4907 github.com/syumai/phpwasm2go/p99.Fn4907
func Fn4907(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4918 github.com/syumai/phpwasm2go/p140.Fn4918
func Fn4918(*base.Module, int32) int32

//go:linkname Fn4938 github.com/syumai/phpwasm2go/p128.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4948 github.com/syumai/phpwasm2go/p113.Fn4948
func Fn4948(*base.Module, int32, int32, int32)

//go:linkname Fn4950 github.com/syumai/phpwasm2go/p142.Fn4950
func Fn4950(*base.Module, int32) int32

//go:linkname Fn4951 github.com/syumai/phpwasm2go/p131.Fn4951
func Fn4951(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4955 github.com/syumai/phpwasm2go/p133.Fn4955
func Fn4955(*base.Module, int32, int32)

//go:linkname Fn4957 github.com/syumai/phpwasm2go/p138.Fn4957
func Fn4957(*base.Module, int32, int32)

//go:linkname Fn4958 github.com/syumai/phpwasm2go/p111.Fn4958
func Fn4958(*base.Module, int32, int32, int32)

//go:linkname Fn4959 github.com/syumai/phpwasm2go/p109.Fn4959
func Fn4959(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4960 github.com/syumai/phpwasm2go/p103.Fn4960
func Fn4960(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4961 github.com/syumai/phpwasm2go/p133.Fn4961
func Fn4961(*base.Module, int32) int32

//go:linkname Fn4964 github.com/syumai/phpwasm2go/p79.Fn4964
func Fn4964(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4965 github.com/syumai/phpwasm2go/p116.Fn4965
func Fn4965(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4967 github.com/syumai/phpwasm2go/p138.Fn4967
func Fn4967(*base.Module, int32, int32, int32) int32

//go:linkname Fn4968 github.com/syumai/phpwasm2go/p136.Fn4968
func Fn4968(*base.Module, int32, int32, int32) int32

//go:linkname Fn4969 github.com/syumai/phpwasm2go/p109.Fn4969
func Fn4969(*base.Module, int32, int32, int32)

//go:linkname Fn4971 github.com/syumai/phpwasm2go/p112.Fn4971
func Fn4971(*base.Module, int32, int32) int32

//go:linkname Fn4972 github.com/syumai/phpwasm2go/p81.Fn4972
func Fn4972(*base.Module, int32, int32) int32

//go:linkname Fn4976 github.com/syumai/phpwasm2go/p140.Fn4976
func Fn4976(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5081 github.com/syumai/phpwasm2go/p139.Fn5081
func Fn5081(*base.Module, int32, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5100 github.com/syumai/phpwasm2go/p120.Fn5100
func Fn5100(*base.Module, int32, int32, int32) int32

//go:linkname Fn5106 github.com/syumai/phpwasm2go/p122.Fn5106
func Fn5106(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5164 github.com/syumai/phpwasm2go/p112.Fn5164
func Fn5164(*base.Module, int32, int32) int32

//go:linkname Fn5167 github.com/syumai/phpwasm2go/p120.Fn5167
func Fn5167(*base.Module, int32, int32, int32)

//go:linkname Fn5171 github.com/syumai/phpwasm2go/p143.Fn5171
func Fn5171(*base.Module, int32) int32

//go:linkname Fn5222 github.com/syumai/phpwasm2go/p141.Fn5222
func Fn5222(*base.Module, int32, int32) int32

//go:linkname Fn5441 github.com/syumai/phpwasm2go/p120.Fn5441
func Fn5441(*base.Module, int32, int32, int32) int32

//go:linkname Fn5460 github.com/syumai/phpwasm2go/p142.Fn5460
func Fn5460(*base.Module, int32, int32, int32) int32

//go:linkname Fn5462 github.com/syumai/phpwasm2go/p142.Fn5462
func Fn5462(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5509 github.com/syumai/phpwasm2go/p141.Fn5509
func Fn5509(*base.Module, int32, int32) int32

//go:linkname Fn5517 github.com/syumai/phpwasm2go/p141.Fn5517
func Fn5517(*base.Module, int32, int32) int32

//go:linkname Fn5518 github.com/syumai/phpwasm2go/p141.Fn5518
func Fn5518(*base.Module, int32, int32) int32

//go:linkname Fn5558 github.com/syumai/phpwasm2go/p142.Fn5558
func Fn5558(*base.Module, int32, int32, int32) int32

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p136.Fn5872
func Fn5872(*base.Module, int32, int32, int32)

//go:linkname Fn5873 github.com/syumai/phpwasm2go/p54.Fn5873
func Fn5873(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5874 github.com/syumai/phpwasm2go/p129.Fn5874
func Fn5874(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5875 github.com/syumai/phpwasm2go/p95.Fn5875
func Fn5875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5884 github.com/syumai/phpwasm2go/p82.Fn5884
func Fn5884(*base.Module, int32, int32, int32)

//go:linkname Fn5887 github.com/syumai/phpwasm2go/p43.Fn5887
func Fn5887(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5888 github.com/syumai/phpwasm2go/p27.Fn5888
func Fn5888(*base.Module, int32, int32, int32) int32

//go:linkname Fn5889 github.com/syumai/phpwasm2go/p29.Fn5889
func Fn5889(*base.Module, int32, int32) int32

//go:linkname Fn5934 github.com/syumai/phpwasm2go/p140.Fn5934
func Fn5934(*base.Module, int32)

//go:linkname Fn6004 github.com/syumai/phpwasm2go/p118.Fn6004
func Fn6004(*base.Module, int32, int32) int32

//go:linkname Fn6018 github.com/syumai/phpwasm2go/p108.Fn6018
func Fn6018(*base.Module, int32) int32

//go:linkname Fn6019 github.com/syumai/phpwasm2go/p85.Fn6019
func Fn6019(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6021 github.com/syumai/phpwasm2go/p89.Fn6021
func Fn6021(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6022 github.com/syumai/phpwasm2go/p107.Fn6022
func Fn6022(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6023 github.com/syumai/phpwasm2go/p101.Fn6023
func Fn6023(*base.Module, int32, int32) int32

//go:linkname Fn6025 github.com/syumai/phpwasm2go/p41.Fn6025
func Fn6025(*base.Module, int32, int32) int32

//go:linkname Fn6029 github.com/syumai/phpwasm2go/p124.Fn6029
func Fn6029(*base.Module, int32, int32, int32)

//go:linkname Fn6035 github.com/syumai/phpwasm2go/p94.Fn6035
func Fn6035(*base.Module, int32) int32

//go:linkname Fn6039 github.com/syumai/phpwasm2go/p132.Fn6039
func Fn6039(*base.Module, int32)

//go:linkname Fn6041 github.com/syumai/phpwasm2go/p132.Fn6041
func Fn6041(*base.Module, int32) int32

//go:linkname Fn6042 github.com/syumai/phpwasm2go/p103.Fn6042
func Fn6042(*base.Module, int32) int32

//go:linkname Fn11736 github.com/syumai/phpwasm2go/p127.Fn11736
func Fn11736(*base.Module, int32)

//go:linkname Fn11763 github.com/syumai/phpwasm2go/p141.Fn11763
func Fn11763(*base.Module, int32, int32, int32)

//go:linkname Fn11774 github.com/syumai/phpwasm2go/p142.Fn11774
func Fn11774(*base.Module, int32, int32) int32

//go:linkname Fn12232 github.com/syumai/phpwasm2go/p18.Fn12232
func Fn12232(*base.Module, int32, int32)

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p65.Fn12416
func Fn12416(*base.Module, int32, int32) int32

//go:linkname Fn12707 github.com/syumai/phpwasm2go/p65.Fn12707
func Fn12707(*base.Module, int32, int32) int32

//go:linkname Fn12846 github.com/syumai/phpwasm2go/p114.Fn12846
func Fn12846(*base.Module, int32, int32) int32

//go:linkname Fn12847 github.com/syumai/phpwasm2go/p122.Fn12847
func Fn12847(*base.Module, int32, int32) int32

//go:linkname Fn12856 github.com/syumai/phpwasm2go/p38.Fn12856
func Fn12856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12879 github.com/syumai/phpwasm2go/p125.Fn12879
func Fn12879(*base.Module, int32, int32, int32)

//go:linkname Fn12934 github.com/syumai/phpwasm2go/p137.Fn12934
func Fn12934(*base.Module, int32, int32, int32) int32

//go:linkname Fn12938 github.com/syumai/phpwasm2go/p137.Fn12938
func Fn12938(*base.Module, int32, int32)

//go:linkname Fn13017 github.com/syumai/phpwasm2go/p61.Fn13017
func Fn13017(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13049 github.com/syumai/phpwasm2go/p120.Fn13049
func Fn13049(*base.Module, int32, int32, int32) int32

//go:linkname Fn13050 github.com/syumai/phpwasm2go/p81.Fn13050
func Fn13050(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p81.Fn17175
func Fn17175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p136.Fn17228
func Fn17228(*base.Module, int32, int32, int32)

//go:linkname Fn17344 github.com/syumai/phpwasm2go/p141.Fn17344
func Fn17344(*base.Module, int32, int32) int32

//go:linkname Fn17604 github.com/syumai/phpwasm2go/p142.Fn17604
func Fn17604(*base.Module, int32, int32, int32) int32

//go:linkname Fn17659 github.com/syumai/phpwasm2go/p98.Fn17659
func Fn17659(*base.Module, int32, int32) int32

//go:linkname Fn17666 github.com/syumai/phpwasm2go/p126.Fn17666
func Fn17666(*base.Module, int32) int32

//go:linkname Fn17675 github.com/syumai/phpwasm2go/p143.Fn17675
func Fn17675(*base.Module, int32) int32

//go:linkname Fn17676 github.com/syumai/phpwasm2go/p142.Fn17676
func Fn17676(*base.Module, int32, int32) int32

//go:linkname Fn17677 github.com/syumai/phpwasm2go/p143.Fn17677
func Fn17677(*base.Module, int32, int32) int32

//go:linkname Fn17716 github.com/syumai/phpwasm2go/p15.Fn17716
func Fn17716(*base.Module, int32)

//go:linkname Fn17844 github.com/syumai/phpwasm2go/p78.Fn17844
func Fn17844(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn18060 github.com/syumai/phpwasm2go/p142.Fn18060
func Fn18060(*base.Module, int32) int32

//go:linkname Fn18108 github.com/syumai/phpwasm2go/p140.Fn18108
func Fn18108(*base.Module, int32, int32)

//go:linkname Fn18412 github.com/syumai/phpwasm2go/p127.Fn18412
func Fn18412(*base.Module, int32, int32, int32) int32

//go:linkname Fn19960 github.com/syumai/phpwasm2go/p96.Fn19960
func Fn19960(*base.Module, int32, int32, int32) int32

//go:linkname Fn19961 github.com/syumai/phpwasm2go/p135.Fn19961
func Fn19961(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19962 github.com/syumai/phpwasm2go/p64.Fn19962
func Fn19962(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19965 github.com/syumai/phpwasm2go/p77.Fn19965
func Fn19965(*base.Module, int32, int32, int32)

//go:linkname Fn19966 github.com/syumai/phpwasm2go/p91.Fn19966
func Fn19966(*base.Module, int32, int32) int32

//go:linkname Fn19980 github.com/syumai/phpwasm2go/p9.Fn19980
func Fn19980(*base.Module, int32, int32, int32) int32

//go:linkname Fn19989 github.com/syumai/phpwasm2go/p55.Fn19989
func Fn19989(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24523 github.com/syumai/phpwasm2go/p141.Fn24523
func Fn24523(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24571 github.com/syumai/phpwasm2go/p76.Fn24571
func Fn24571(*base.Module, int32, int32) int32

//go:linkname Fn24834 github.com/syumai/phpwasm2go/p137.Fn24834
func Fn24834(*base.Module, int32, int32, int32, int64) int32
