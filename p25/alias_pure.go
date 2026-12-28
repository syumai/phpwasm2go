//go:build !amd64 && (!arm64 || go1.27)

package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p116.Fn268
func Fn268(*base.Module, int32) int32

//go:linkname Fn282 github.com/syumai/phpwasm2go/p119.Fn282
func Fn282(*base.Module, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p100.Fn284
func Fn284(*base.Module, int32, int32, int32)

//go:linkname Fn434 github.com/syumai/phpwasm2go/p143.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn594 github.com/syumai/phpwasm2go/p140.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p132.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p108.Fn605
func Fn605(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p136.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p89.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn781 github.com/syumai/phpwasm2go/p142.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p137.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p45.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p96.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4473 github.com/syumai/phpwasm2go/p139.Fn4473
func Fn4473(*base.Module, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4561 github.com/syumai/phpwasm2go/p130.Fn4561
func Fn4561(*base.Module, int32) int32

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4601 github.com/syumai/phpwasm2go/p93.Fn4601
func Fn4601(*base.Module, int32, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p83.Fn4706
func Fn4706(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4725 github.com/syumai/phpwasm2go/p114.Fn4725
func Fn4725(*base.Module, int32) int32

//go:linkname Fn4739 github.com/syumai/phpwasm2go/p127.Fn4739
func Fn4739(*base.Module, int32) int32

//go:linkname Fn4749 github.com/syumai/phpwasm2go/p136.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4783 github.com/syumai/phpwasm2go/p123.Fn4783
func Fn4783(*base.Module, int32, int32) int32

//go:linkname Fn4821 github.com/syumai/phpwasm2go/p119.Fn4821
func Fn4821(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4822 github.com/syumai/phpwasm2go/p130.Fn4822
func Fn4822(*base.Module, int32) int32

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p134.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/phpwasm2go/p134.Fn4831
func Fn4831(*base.Module) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p129.Fn4832
func Fn4832(*base.Module, int32) int32

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p51.Fn4839
func Fn4839(*base.Module, int32)

//go:linkname Fn4844 github.com/syumai/phpwasm2go/p77.Fn4844
func Fn4844(*base.Module, int32, int32) int32

//go:linkname Fn4846 github.com/syumai/phpwasm2go/p142.Fn4846
func Fn4846(*base.Module, int32, int32, int32) int32

//go:linkname Fn4847 github.com/syumai/phpwasm2go/p111.Fn4847
func Fn4847(*base.Module, int32, int32, int32) int32

//go:linkname Fn4848 github.com/syumai/phpwasm2go/p141.Fn4848
func Fn4848(*base.Module, int32) int32

//go:linkname Fn4852 github.com/syumai/phpwasm2go/p142.Fn4852
func Fn4852(*base.Module, int32, int32, int32) int32

//go:linkname Fn4865 github.com/syumai/phpwasm2go/p139.Fn4865
func Fn4865(*base.Module, int32) int32

//go:linkname Fn4867 github.com/syumai/phpwasm2go/p134.Fn4867
func Fn4867(*base.Module, int32)

//go:linkname Fn4868 github.com/syumai/phpwasm2go/p26.Fn4868
func Fn4868(*base.Module, int32, int32)

//go:linkname Fn4878 github.com/syumai/phpwasm2go/p142.Fn4878
func Fn4878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4879 github.com/syumai/phpwasm2go/p141.Fn4879
func Fn4879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p110.Fn4880
func Fn4880(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p134.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4892 github.com/syumai/phpwasm2go/p142.Fn4892
func Fn4892(*base.Module, int32) int32

//go:linkname Fn4893 github.com/syumai/phpwasm2go/p125.Fn4893
func Fn4893(*base.Module, int32, int32, int32)

//go:linkname Fn4904 github.com/syumai/phpwasm2go/p99.Fn4904
func Fn4904(*base.Module, int32, int32, int32)

//go:linkname Fn4905 github.com/syumai/phpwasm2go/p99.Fn4905
func Fn4905(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4916 github.com/syumai/phpwasm2go/p140.Fn4916
func Fn4916(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/phpwasm2go/p128.Fn4936
func Fn4936(*base.Module, int32, int32, int32)

//go:linkname Fn4946 github.com/syumai/phpwasm2go/p113.Fn4946
func Fn4946(*base.Module, int32, int32, int32)

//go:linkname Fn4948 github.com/syumai/phpwasm2go/p142.Fn4948
func Fn4948(*base.Module, int32) int32

//go:linkname Fn4949 github.com/syumai/phpwasm2go/p131.Fn4949
func Fn4949(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4953 github.com/syumai/phpwasm2go/p133.Fn4953
func Fn4953(*base.Module, int32, int32)

//go:linkname Fn4955 github.com/syumai/phpwasm2go/p138.Fn4955
func Fn4955(*base.Module, int32, int32)

//go:linkname Fn4956 github.com/syumai/phpwasm2go/p111.Fn4956
func Fn4956(*base.Module, int32, int32, int32)

//go:linkname Fn4957 github.com/syumai/phpwasm2go/p109.Fn4957
func Fn4957(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4958 github.com/syumai/phpwasm2go/p100.Fn4958
func Fn4958(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4959 github.com/syumai/phpwasm2go/p133.Fn4959
func Fn4959(*base.Module, int32) int32

//go:linkname Fn4962 github.com/syumai/phpwasm2go/p79.Fn4962
func Fn4962(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4963 github.com/syumai/phpwasm2go/p116.Fn4963
func Fn4963(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4965 github.com/syumai/phpwasm2go/p138.Fn4965
func Fn4965(*base.Module, int32, int32, int32) int32

//go:linkname Fn4966 github.com/syumai/phpwasm2go/p136.Fn4966
func Fn4966(*base.Module, int32, int32, int32) int32

//go:linkname Fn4967 github.com/syumai/phpwasm2go/p95.Fn4967
func Fn4967(*base.Module, int32, int32, int32)

//go:linkname Fn4969 github.com/syumai/phpwasm2go/p112.Fn4969
func Fn4969(*base.Module, int32, int32) int32

//go:linkname Fn4970 github.com/syumai/phpwasm2go/p81.Fn4970
func Fn4970(*base.Module, int32, int32) int32

//go:linkname Fn4974 github.com/syumai/phpwasm2go/p140.Fn4974
func Fn4974(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5079 github.com/syumai/phpwasm2go/p139.Fn5079
func Fn5079(*base.Module, int32, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5098 github.com/syumai/phpwasm2go/p120.Fn5098
func Fn5098(*base.Module, int32, int32, int32) int32

//go:linkname Fn5104 github.com/syumai/phpwasm2go/p122.Fn5104
func Fn5104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5162 github.com/syumai/phpwasm2go/p112.Fn5162
func Fn5162(*base.Module, int32, int32) int32

//go:linkname Fn5165 github.com/syumai/phpwasm2go/p120.Fn5165
func Fn5165(*base.Module, int32, int32, int32)

//go:linkname Fn5169 github.com/syumai/phpwasm2go/p143.Fn5169
func Fn5169(*base.Module, int32) int32

//go:linkname Fn5220 github.com/syumai/phpwasm2go/p141.Fn5220
func Fn5220(*base.Module, int32, int32) int32

//go:linkname Fn5439 github.com/syumai/phpwasm2go/p120.Fn5439
func Fn5439(*base.Module, int32, int32, int32) int32

//go:linkname Fn5458 github.com/syumai/phpwasm2go/p142.Fn5458
func Fn5458(*base.Module, int32, int32, int32) int32

//go:linkname Fn5460 github.com/syumai/phpwasm2go/p142.Fn5460
func Fn5460(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5507 github.com/syumai/phpwasm2go/p141.Fn5507
func Fn5507(*base.Module, int32, int32) int32

//go:linkname Fn5515 github.com/syumai/phpwasm2go/p141.Fn5515
func Fn5515(*base.Module, int32, int32) int32

//go:linkname Fn5516 github.com/syumai/phpwasm2go/p141.Fn5516
func Fn5516(*base.Module, int32, int32) int32

//go:linkname Fn5556 github.com/syumai/phpwasm2go/p142.Fn5556
func Fn5556(*base.Module, int32, int32, int32) int32

//go:linkname Fn5870 github.com/syumai/phpwasm2go/p136.Fn5870
func Fn5870(*base.Module, int32, int32, int32)

//go:linkname Fn5871 github.com/syumai/phpwasm2go/p54.Fn5871
func Fn5871(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p129.Fn5872
func Fn5872(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5873 github.com/syumai/phpwasm2go/p95.Fn5873
func Fn5873(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5882 github.com/syumai/phpwasm2go/p82.Fn5882
func Fn5882(*base.Module, int32, int32, int32)

//go:linkname Fn5885 github.com/syumai/phpwasm2go/p43.Fn5885
func Fn5885(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5886 github.com/syumai/phpwasm2go/p27.Fn5886
func Fn5886(*base.Module, int32, int32, int32) int32

//go:linkname Fn5887 github.com/syumai/phpwasm2go/p29.Fn5887
func Fn5887(*base.Module, int32, int32) int32

//go:linkname Fn5932 github.com/syumai/phpwasm2go/p140.Fn5932
func Fn5932(*base.Module, int32)

//go:linkname Fn6002 github.com/syumai/phpwasm2go/p118.Fn6002
func Fn6002(*base.Module, int32, int32) int32

//go:linkname Fn6016 github.com/syumai/phpwasm2go/p108.Fn6016
func Fn6016(*base.Module, int32) int32

//go:linkname Fn6017 github.com/syumai/phpwasm2go/p85.Fn6017
func Fn6017(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6019 github.com/syumai/phpwasm2go/p89.Fn6019
func Fn6019(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6020 github.com/syumai/phpwasm2go/p107.Fn6020
func Fn6020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6021 github.com/syumai/phpwasm2go/p101.Fn6021
func Fn6021(*base.Module, int32, int32) int32

//go:linkname Fn6023 github.com/syumai/phpwasm2go/p41.Fn6023
func Fn6023(*base.Module, int32, int32) int32

//go:linkname Fn6027 github.com/syumai/phpwasm2go/p124.Fn6027
func Fn6027(*base.Module, int32, int32, int32)

//go:linkname Fn6033 github.com/syumai/phpwasm2go/p94.Fn6033
func Fn6033(*base.Module, int32) int32

//go:linkname Fn6037 github.com/syumai/phpwasm2go/p132.Fn6037
func Fn6037(*base.Module, int32)

//go:linkname Fn6039 github.com/syumai/phpwasm2go/p132.Fn6039
func Fn6039(*base.Module, int32) int32

//go:linkname Fn6040 github.com/syumai/phpwasm2go/p103.Fn6040
func Fn6040(*base.Module, int32) int32

//go:linkname Fn11734 github.com/syumai/phpwasm2go/p127.Fn11734
func Fn11734(*base.Module, int32)

//go:linkname Fn11761 github.com/syumai/phpwasm2go/p141.Fn11761
func Fn11761(*base.Module, int32, int32, int32)

//go:linkname Fn11772 github.com/syumai/phpwasm2go/p142.Fn11772
func Fn11772(*base.Module, int32, int32) int32

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p65.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12705 github.com/syumai/phpwasm2go/p65.Fn12705
func Fn12705(*base.Module, int32, int32) int32

//go:linkname Fn12844 github.com/syumai/phpwasm2go/p114.Fn12844
func Fn12844(*base.Module, int32, int32) int32

//go:linkname Fn12845 github.com/syumai/phpwasm2go/p122.Fn12845
func Fn12845(*base.Module, int32, int32) int32

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12877 github.com/syumai/phpwasm2go/p125.Fn12877
func Fn12877(*base.Module, int32, int32, int32)

//go:linkname Fn12932 github.com/syumai/phpwasm2go/p137.Fn12932
func Fn12932(*base.Module, int32, int32, int32) int32

//go:linkname Fn12936 github.com/syumai/phpwasm2go/p137.Fn12936
func Fn12936(*base.Module, int32, int32)

//go:linkname Fn13015 github.com/syumai/phpwasm2go/p61.Fn13015
func Fn13015(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13047 github.com/syumai/phpwasm2go/p120.Fn13047
func Fn13047(*base.Module, int32, int32, int32) int32

//go:linkname Fn13048 github.com/syumai/phpwasm2go/p81.Fn13048
func Fn13048(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17173 github.com/syumai/phpwasm2go/p81.Fn17173
func Fn17173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17226 github.com/syumai/phpwasm2go/p136.Fn17226
func Fn17226(*base.Module, int32, int32, int32)

//go:linkname Fn17342 github.com/syumai/phpwasm2go/p141.Fn17342
func Fn17342(*base.Module, int32, int32) int32

//go:linkname Fn17602 github.com/syumai/phpwasm2go/p142.Fn17602
func Fn17602(*base.Module, int32, int32, int32) int32

//go:linkname Fn17657 github.com/syumai/phpwasm2go/p98.Fn17657
func Fn17657(*base.Module, int32, int32) int32

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p126.Fn17664
func Fn17664(*base.Module, int32) int32

//go:linkname Fn17673 github.com/syumai/phpwasm2go/p143.Fn17673
func Fn17673(*base.Module, int32) int32

//go:linkname Fn17674 github.com/syumai/phpwasm2go/p142.Fn17674
func Fn17674(*base.Module, int32, int32) int32

//go:linkname Fn17675 github.com/syumai/phpwasm2go/p143.Fn17675
func Fn17675(*base.Module, int32, int32) int32

//go:linkname Fn17714 github.com/syumai/phpwasm2go/p15.Fn17714
func Fn17714(*base.Module, int32)

//go:linkname Fn17842 github.com/syumai/phpwasm2go/p78.Fn17842
func Fn17842(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn18058 github.com/syumai/phpwasm2go/p142.Fn18058
func Fn18058(*base.Module, int32) int32

//go:linkname Fn18106 github.com/syumai/phpwasm2go/p140.Fn18106
func Fn18106(*base.Module, int32, int32)

//go:linkname Fn18410 github.com/syumai/phpwasm2go/p127.Fn18410
func Fn18410(*base.Module, int32, int32, int32) int32

//go:linkname Fn19958 github.com/syumai/phpwasm2go/p96.Fn19958
func Fn19958(*base.Module, int32, int32, int32) int32

//go:linkname Fn19959 github.com/syumai/phpwasm2go/p135.Fn19959
func Fn19959(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19960 github.com/syumai/phpwasm2go/p64.Fn19960
func Fn19960(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19963 github.com/syumai/phpwasm2go/p77.Fn19963
func Fn19963(*base.Module, int32, int32, int32)

//go:linkname Fn19964 github.com/syumai/phpwasm2go/p91.Fn19964
func Fn19964(*base.Module, int32, int32) int32

//go:linkname Fn19978 github.com/syumai/phpwasm2go/p9.Fn19978
func Fn19978(*base.Module, int32, int32, int32) int32

//go:linkname Fn19987 github.com/syumai/phpwasm2go/p55.Fn19987
func Fn19987(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24520 github.com/syumai/phpwasm2go/p141.Fn24520
func Fn24520(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24565 github.com/syumai/phpwasm2go/p30.Fn24565
func Fn24565(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p76.Fn24568
func Fn24568(*base.Module, int32, int32) int32

//go:linkname Fn24831 github.com/syumai/phpwasm2go/p137.Fn24831
func Fn24831(*base.Module, int32, int32, int32, int64) int32
