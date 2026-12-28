//go:build !arm64 && !amd64

package p29

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn85 github.com/syumai/phpwasm2go/p136.Fn85
func Fn85(*base.Module, int32, int32)

//go:linkname Fn87 github.com/syumai/phpwasm2go/p137.Fn87
func Fn87(*base.Module, int32)

//go:linkname Fn91 github.com/syumai/phpwasm2go/p142.Fn91
func Fn91(*base.Module, int32, int32) int32

//go:linkname Fn93 github.com/syumai/phpwasm2go/p141.Fn93
func Fn93(*base.Module, int32, int32) int32

//go:linkname Fn168 github.com/syumai/phpwasm2go/p121.Fn168
func Fn168(*base.Module, int32, int32)

//go:linkname Fn181 github.com/syumai/phpwasm2go/p46.Fn181
func Fn181(*base.Module, int32)

//go:linkname Fn261 github.com/syumai/phpwasm2go/p18.Fn261
func Fn261(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn338 github.com/syumai/phpwasm2go/p140.Fn338
func Fn338(*base.Module, int32, int32) int32

//go:linkname Fn432 github.com/syumai/phpwasm2go/p135.Fn432
func Fn432(*base.Module, int32, int32) int32

//go:linkname Fn545 github.com/syumai/phpwasm2go/p137.Fn545
func Fn545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn558 github.com/syumai/phpwasm2go/p142.Fn558
func Fn558(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn559 github.com/syumai/phpwasm2go/p142.Fn559
func Fn559(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn560 github.com/syumai/phpwasm2go/p143.Fn560
func Fn560(*base.Module) int32

//go:linkname Fn601 github.com/syumai/phpwasm2go/p137.Fn601
func Fn601(*base.Module, int32, int32) int32

//go:linkname Fn769 github.com/syumai/phpwasm2go/p67.Fn769
func Fn769(*base.Module, int32, int32, int32, int32)

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn903 github.com/syumai/phpwasm2go/p141.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn911 github.com/syumai/phpwasm2go/p125.Fn911
func Fn911(*base.Module, int32) int32

//go:linkname Fn912 github.com/syumai/phpwasm2go/p142.Fn912
func Fn912(*base.Module, int32) int32

//go:linkname Fn914 github.com/syumai/phpwasm2go/p125.Fn914
func Fn914(*base.Module, int32, int32, int32) int32

//go:linkname Fn915 github.com/syumai/phpwasm2go/p142.Fn915
func Fn915(*base.Module, int32, int32) int32

//go:linkname Fn916 github.com/syumai/phpwasm2go/p140.Fn916
func Fn916(*base.Module, int32) int32

//go:linkname Fn917 github.com/syumai/phpwasm2go/p141.Fn917
func Fn917(*base.Module, int32, int32, int32) int32

//go:linkname Fn918 github.com/syumai/phpwasm2go/p142.Fn918
func Fn918(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3246 github.com/syumai/phpwasm2go/p135.Fn3246
func Fn3246(*base.Module, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p142.Fn4500
func Fn4500(*base.Module, int32, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p138.Fn4555
func Fn4555(*base.Module, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4558 github.com/syumai/phpwasm2go/p137.Fn4558
func Fn4558(*base.Module) int32

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4749 github.com/syumai/phpwasm2go/p136.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4783 github.com/syumai/phpwasm2go/p123.Fn4783
func Fn4783(*base.Module, int32, int32) int32

//go:linkname Fn4796 github.com/syumai/phpwasm2go/p138.Fn4796
func Fn4796(*base.Module, int32)

//go:linkname Fn4805 github.com/syumai/phpwasm2go/p141.Fn4805
func Fn4805(*base.Module, int32) int32

//go:linkname Fn4812 github.com/syumai/phpwasm2go/p139.Fn4812
func Fn4812(*base.Module, int32, int32)

//go:linkname Fn4813 github.com/syumai/phpwasm2go/p133.Fn4813
func Fn4813(*base.Module, int32, int32, int32)

//go:linkname Fn4815 github.com/syumai/phpwasm2go/p85.Fn4815
func Fn4815(*base.Module, int32, int32) int32

//go:linkname Fn4823 github.com/syumai/phpwasm2go/p140.Fn4823
func Fn4823(*base.Module, int32) int32

//go:linkname Fn4828 github.com/syumai/phpwasm2go/p132.Fn4828
func Fn4828(*base.Module, int32)

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p134.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/phpwasm2go/p134.Fn4831
func Fn4831(*base.Module) int32

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p129.Fn4832
func Fn4832(*base.Module, int32) int32

//go:linkname Fn4838 github.com/syumai/phpwasm2go/p128.Fn4838
func Fn4838(*base.Module, int32, int32, int32)

//go:linkname Fn4857 github.com/syumai/phpwasm2go/p18.Fn4857
func Fn4857(*base.Module, int32)

//go:linkname Fn4859 github.com/syumai/phpwasm2go/p139.Fn4859
func Fn4859(*base.Module, int32) int32

//go:linkname Fn4860 github.com/syumai/phpwasm2go/p138.Fn4860
func Fn4860(*base.Module, int32, int32)

//go:linkname Fn4862 github.com/syumai/phpwasm2go/p72.Fn4862
func Fn4862(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4863 github.com/syumai/phpwasm2go/p142.Fn4863
func Fn4863(*base.Module, int32, int32)

//go:linkname Fn4867 github.com/syumai/phpwasm2go/p134.Fn4867
func Fn4867(*base.Module, int32)

//go:linkname Fn4872 github.com/syumai/phpwasm2go/p128.Fn4872
func Fn4872(*base.Module, int32, int32, int32)

//go:linkname Fn4873 github.com/syumai/phpwasm2go/p121.Fn4873
func Fn4873(*base.Module, int32) int32

//go:linkname Fn4885 github.com/syumai/phpwasm2go/p134.Fn4885
func Fn4885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4908 github.com/syumai/phpwasm2go/p12.Fn4908
func Fn4908(*base.Module, int32) int32

//go:linkname Fn4912 github.com/syumai/phpwasm2go/p140.Fn4912
func Fn4912(*base.Module, int32, int32) int32

//go:linkname Fn4913 github.com/syumai/phpwasm2go/p126.Fn4913
func Fn4913(*base.Module, int32, int32, int32) int32

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p62.Fn4914
func Fn4914(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4921 github.com/syumai/phpwasm2go/p101.Fn4921
func Fn4921(*base.Module, int32, int32, int32)

//go:linkname Fn4922 github.com/syumai/phpwasm2go/p48.Fn4922
func Fn4922(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4923 github.com/syumai/phpwasm2go/p111.Fn4923
func Fn4923(*base.Module)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p131.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p58.Fn5033
func Fn5033(*base.Module, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p136.Fn5035
func Fn5035(*base.Module, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p136.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5041 github.com/syumai/phpwasm2go/p137.Fn5041
func Fn5041(*base.Module, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5049 github.com/syumai/phpwasm2go/p140.Fn5049
func Fn5049(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5069 github.com/syumai/phpwasm2go/p131.Fn5069
func Fn5069(*base.Module, int32, int32)

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5079 github.com/syumai/phpwasm2go/p139.Fn5079
func Fn5079(*base.Module, int32, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5115 github.com/syumai/phpwasm2go/p115.Fn5115
func Fn5115(*base.Module, int32) int32

//go:linkname Fn5120 github.com/syumai/phpwasm2go/p137.Fn5120
func Fn5120(*base.Module) int32

//go:linkname Fn5124 github.com/syumai/phpwasm2go/p143.Fn5124
func Fn5124(*base.Module, int32)

//go:linkname Fn5139 github.com/syumai/phpwasm2go/p141.Fn5139
func Fn5139(*base.Module, int32) int32

//go:linkname Fn5152 github.com/syumai/phpwasm2go/p124.Fn5152
func Fn5152(*base.Module, int32, int32)

//go:linkname Fn5162 github.com/syumai/phpwasm2go/p112.Fn5162
func Fn5162(*base.Module, int32, int32) int32

//go:linkname Fn5169 github.com/syumai/phpwasm2go/p143.Fn5169
func Fn5169(*base.Module, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5565 github.com/syumai/phpwasm2go/p70.Fn5565
func Fn5565(*base.Module, int32, int32) int32

//go:linkname Fn5567 github.com/syumai/phpwasm2go/p90.Fn5567
func Fn5567(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5568 github.com/syumai/phpwasm2go/p98.Fn5568
func Fn5568(*base.Module, int32, int32, int32, int32)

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

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p128.Fn5898
func Fn5898(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5912 github.com/syumai/phpwasm2go/p119.Fn5912
func Fn5912(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5914 github.com/syumai/phpwasm2go/p130.Fn5914
func Fn5914(*base.Module, int32, int32) int32

//go:linkname Fn5915 github.com/syumai/phpwasm2go/p81.Fn5915
func Fn5915(*base.Module, int32, int32) int32

//go:linkname Fn5916 github.com/syumai/phpwasm2go/p121.Fn5916
func Fn5916(*base.Module, int32, int32)

//go:linkname Fn5917 github.com/syumai/phpwasm2go/p132.Fn5917
func Fn5917(*base.Module, int32, int32, int32) int32

//go:linkname Fn5918 github.com/syumai/phpwasm2go/p123.Fn5918
func Fn5918(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5921 github.com/syumai/phpwasm2go/p135.Fn5921
func Fn5921(*base.Module, int32, int32, int32) int32

//go:linkname Fn5922 github.com/syumai/phpwasm2go/p131.Fn5922
func Fn5922(*base.Module, int32, int32) int32

//go:linkname Fn5923 github.com/syumai/phpwasm2go/p129.Fn5923
func Fn5923(*base.Module, int32, int32) int32

//go:linkname Fn5924 github.com/syumai/phpwasm2go/p119.Fn5924
func Fn5924(*base.Module, int32, int32) int32

//go:linkname Fn5925 github.com/syumai/phpwasm2go/p45.Fn5925
func Fn5925(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5926 github.com/syumai/phpwasm2go/p120.Fn5926
func Fn5926(*base.Module, int32, int32) int32

//go:linkname Fn5927 github.com/syumai/phpwasm2go/p127.Fn5927
func Fn5927(*base.Module, int32, int32, int32) int32

//go:linkname Fn5928 github.com/syumai/phpwasm2go/p16.Fn5928
func Fn5928(*base.Module, int32, int32) int32

//go:linkname Fn5929 github.com/syumai/phpwasm2go/p16.Fn5929
func Fn5929(*base.Module, int32, int32) int32

//go:linkname Fn5930 github.com/syumai/phpwasm2go/p53.Fn5930
func Fn5930(*base.Module, int32, int32)

//go:linkname Fn5998 github.com/syumai/phpwasm2go/p136.Fn5998
func Fn5998(*base.Module, int32, int32, int32) int32

//go:linkname Fn6002 github.com/syumai/phpwasm2go/p118.Fn6002
func Fn6002(*base.Module, int32, int32) int32

//go:linkname Fn6003 github.com/syumai/phpwasm2go/p16.Fn6003
func Fn6003(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6007 github.com/syumai/phpwasm2go/p40.Fn6007
func Fn6007(*base.Module, int32, int32) int32

//go:linkname Fn6033 github.com/syumai/phpwasm2go/p94.Fn6033
func Fn6033(*base.Module, int32) int32

//go:linkname Fn7329 github.com/syumai/phpwasm2go/p129.Fn7329
func Fn7329(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7331 github.com/syumai/phpwasm2go/p75.Fn7331
func Fn7331(*base.Module, int32, int32, int32)

//go:linkname Fn7332 github.com/syumai/phpwasm2go/p72.Fn7332
func Fn7332(*base.Module, int32, int32, int32)

//go:linkname Fn7333 github.com/syumai/phpwasm2go/p59.Fn7333
func Fn7333(*base.Module, int32, int32)

//go:linkname Fn7334 github.com/syumai/phpwasm2go/p94.Fn7334
func Fn7334(*base.Module, int32, int32)

//go:linkname Fn7335 github.com/syumai/phpwasm2go/p95.Fn7335
func Fn7335(*base.Module, int32, int32)

//go:linkname Fn7340 github.com/syumai/phpwasm2go/p75.Fn7340
func Fn7340(*base.Module, int32, int32, int32)

//go:linkname Fn8445 github.com/syumai/phpwasm2go/p141.Fn8445
func Fn8445(*base.Module, int32)

//go:linkname Fn8449 github.com/syumai/phpwasm2go/p143.Fn8449
func Fn8449(*base.Module) int32

//go:linkname Fn8450 github.com/syumai/phpwasm2go/p142.Fn8450
func Fn8450(*base.Module, int32)

//go:linkname Fn8457 github.com/syumai/phpwasm2go/p79.Fn8457
func Fn8457(*base.Module, int32, int32, int32) int32

//go:linkname Fn8459 github.com/syumai/phpwasm2go/p118.Fn8459
func Fn8459(*base.Module, int32, int32, int32) int32

//go:linkname Fn8467 github.com/syumai/phpwasm2go/p142.Fn8467
func Fn8467(*base.Module, int32, int32, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p18.Fn12226
func Fn12226(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p129.Fn12251
func Fn12251(*base.Module, int32, int32)

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p122.Fn12415
func Fn12415(*base.Module, int32) int32

//go:linkname Fn12434 github.com/syumai/phpwasm2go/p18.Fn12434
func Fn12434(*base.Module, int32, int32)

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p60.Fn12466
func Fn12466(*base.Module, int32, int32, int32) int32

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p136.Fn12701
func Fn12701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12702 github.com/syumai/phpwasm2go/p136.Fn12702
func Fn12702(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12778 github.com/syumai/phpwasm2go/p31.Fn12778
func Fn12778(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12783 github.com/syumai/phpwasm2go/p9.Fn12783
func Fn12783(*base.Module, int32, int32, int32) int32

//go:linkname Fn12796 github.com/syumai/phpwasm2go/p139.Fn12796
func Fn12796(*base.Module, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p137.Fn12840
func Fn12840(*base.Module, int32, int32, int32) int32

//go:linkname Fn12843 github.com/syumai/phpwasm2go/p101.Fn12843
func Fn12843(*base.Module, int32, int32, int32) int32

//go:linkname Fn12844 github.com/syumai/phpwasm2go/p114.Fn12844
func Fn12844(*base.Module, int32, int32) int32

//go:linkname Fn12845 github.com/syumai/phpwasm2go/p122.Fn12845
func Fn12845(*base.Module, int32, int32) int32

//go:linkname Fn12846 github.com/syumai/phpwasm2go/p125.Fn12846
func Fn12846(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12847 github.com/syumai/phpwasm2go/p121.Fn12847
func Fn12847(*base.Module, int32, int32, int32) int32

//go:linkname Fn12848 github.com/syumai/phpwasm2go/p136.Fn12848
func Fn12848(*base.Module, int32, int32)

//go:linkname Fn12849 github.com/syumai/phpwasm2go/p63.Fn12849
func Fn12849(*base.Module, int32, int32, int32)

//go:linkname Fn12850 github.com/syumai/phpwasm2go/p138.Fn12850
func Fn12850(*base.Module, int32, int32)

//go:linkname Fn12851 github.com/syumai/phpwasm2go/p112.Fn12851
func Fn12851(*base.Module, int32, int32, int32)

//go:linkname Fn12852 github.com/syumai/phpwasm2go/p135.Fn12852
func Fn12852(*base.Module, int32, int32)

//go:linkname Fn12853 github.com/syumai/phpwasm2go/p111.Fn12853
func Fn12853(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13036 github.com/syumai/phpwasm2go/p122.Fn13036
func Fn13036(*base.Module, int32, int32, int32) int32

//go:linkname Fn14730 github.com/syumai/phpwasm2go/p143.Fn14730
func Fn14730(*base.Module, int32)

//go:linkname Fn14753 github.com/syumai/phpwasm2go/p56.Fn14753
func Fn14753(*base.Module, int32)

//go:linkname Fn14765 github.com/syumai/phpwasm2go/p91.Fn14765
func Fn14765(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14767 github.com/syumai/phpwasm2go/p42.Fn14767
func Fn14767(*base.Module, int32, int32) int32

//go:linkname Fn14768 github.com/syumai/phpwasm2go/p117.Fn14768
func Fn14768(*base.Module, int32, int32, int32) int32

//go:linkname Fn14769 github.com/syumai/phpwasm2go/p143.Fn14769
func Fn14769(*base.Module, int32, int32) int32

//go:linkname Fn14770 github.com/syumai/phpwasm2go/p52.Fn14770
func Fn14770(*base.Module, int32, int32) int32

//go:linkname Fn14771 github.com/syumai/phpwasm2go/p88.Fn14771
func Fn14771(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14772 github.com/syumai/phpwasm2go/p91.Fn14772
func Fn14772(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14773 github.com/syumai/phpwasm2go/p138.Fn14773
func Fn14773(*base.Module, int32, int32)

//go:linkname Fn14775 github.com/syumai/phpwasm2go/p117.Fn14775
func Fn14775(*base.Module, int32, int32, int32, int64, int64) int32

//go:linkname Fn14776 github.com/syumai/phpwasm2go/p137.Fn14776
func Fn14776(*base.Module, int32, int32) int32

//go:linkname Fn14792 github.com/syumai/phpwasm2go/p82.Fn14792
func Fn14792(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14794 github.com/syumai/phpwasm2go/p82.Fn14794
func Fn14794(*base.Module, int32, int32, int32) int32

//go:linkname Fn14795 github.com/syumai/phpwasm2go/p141.Fn14795
func Fn14795(*base.Module, int32, int32, int32)

//go:linkname Fn14802 github.com/syumai/phpwasm2go/p134.Fn14802
func Fn14802(*base.Module, int32, int32) int32

//go:linkname Fn14818 github.com/syumai/phpwasm2go/p138.Fn14818
func Fn14818(*base.Module, int32, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17096 github.com/syumai/phpwasm2go/p132.Fn17096
func Fn17096(*base.Module, int32)

//go:linkname Fn17106 github.com/syumai/phpwasm2go/p123.Fn17106
func Fn17106(*base.Module, int32, int32, int32)

//go:linkname Fn17129 github.com/syumai/phpwasm2go/p142.Fn17129
func Fn17129(*base.Module, int32, int32, int32)

//go:linkname Fn17133 github.com/syumai/phpwasm2go/p138.Fn17133
func Fn17133(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17134 github.com/syumai/phpwasm2go/p138.Fn17134
func Fn17134(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17173 github.com/syumai/phpwasm2go/p81.Fn17173
func Fn17173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17174 github.com/syumai/phpwasm2go/p97.Fn17174
func Fn17174(*base.Module, int32, int32, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p139.Fn17175
func Fn17175(*base.Module, int32)

//go:linkname Fn17184 github.com/syumai/phpwasm2go/p126.Fn17184
func Fn17184(*base.Module, int32, int32, int32) int32

//go:linkname Fn17185 github.com/syumai/phpwasm2go/p115.Fn17185
func Fn17185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p130.Fn17188
func Fn17188(*base.Module, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17198 github.com/syumai/phpwasm2go/p143.Fn17198
func Fn17198(*base.Module, int32, int32) int32

//go:linkname Fn17199 github.com/syumai/phpwasm2go/p143.Fn17199
func Fn17199(*base.Module, int32, int32) int32

//go:linkname Fn17206 github.com/syumai/phpwasm2go/p122.Fn17206
func Fn17206(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17231 github.com/syumai/phpwasm2go/p135.Fn17231
func Fn17231(*base.Module, int32, int32)

//go:linkname Fn17298 github.com/syumai/phpwasm2go/p143.Fn17298
func Fn17298(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p128.Fn17303
func Fn17303(*base.Module, int32)

//go:linkname Fn17308 github.com/syumai/phpwasm2go/p119.Fn17308
func Fn17308(*base.Module, int32, int32) int32

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p143.Fn17310
func Fn17310(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17312 github.com/syumai/phpwasm2go/p143.Fn17312
func Fn17312(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17331 github.com/syumai/phpwasm2go/p138.Fn17331
func Fn17331(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17338 github.com/syumai/phpwasm2go/p128.Fn17338
func Fn17338(*base.Module, int32, int32, int32)

//go:linkname Fn17403 github.com/syumai/phpwasm2go/p133.Fn17403
func Fn17403(*base.Module, int32)

//go:linkname Fn17413 github.com/syumai/phpwasm2go/p124.Fn17413
func Fn17413(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17416 github.com/syumai/phpwasm2go/p4.Fn17416
func Fn17416(*base.Module, int32, int32, int32) int32

//go:linkname Fn17418 github.com/syumai/phpwasm2go/p122.Fn17418
func Fn17418(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17428 github.com/syumai/phpwasm2go/p4.Fn17428
func Fn17428(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17430 github.com/syumai/phpwasm2go/p4.Fn17430
func Fn17430(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17441 github.com/syumai/phpwasm2go/p4.Fn17441
func Fn17441(*base.Module, int32, int32, int32) int32

//go:linkname Fn18555 github.com/syumai/phpwasm2go/p140.Fn18555
func Fn18555(*base.Module, int32) int32

//go:linkname Fn18562 github.com/syumai/phpwasm2go/p142.Fn18562
func Fn18562(*base.Module, int32) int32

//go:linkname Fn18569 github.com/syumai/phpwasm2go/p142.Fn18569
func Fn18569(*base.Module, int32, int32)

//go:linkname Fn19097 github.com/syumai/phpwasm2go/p95.Fn19097
func Fn19097(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19104 github.com/syumai/phpwasm2go/p127.Fn19104
func Fn19104(*base.Module, int32, int32) int32

//go:linkname Fn19957 github.com/syumai/phpwasm2go/p139.Fn19957
func Fn19957(*base.Module, int32, int32) int32

//go:linkname Fn20486 github.com/syumai/phpwasm2go/p142.Fn20486
func Fn20486(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20775 github.com/syumai/phpwasm2go/p141.Fn20775
func Fn20775(*base.Module, int32, int32)

//go:linkname Fn20784 github.com/syumai/phpwasm2go/p130.Fn20784
func Fn20784(*base.Module, int32, int32, int32) int32

//go:linkname Fn20786 github.com/syumai/phpwasm2go/p112.Fn20786
func Fn20786(*base.Module, int32, int32, int32)

//go:linkname Fn20886 github.com/syumai/phpwasm2go/p143.Fn20886
func Fn20886(*base.Module, int32, int32) int32

//go:linkname Fn20968 github.com/syumai/phpwasm2go/p140.Fn20968
func Fn20968(*base.Module, int32, int32) int32

//go:linkname Fn20973 github.com/syumai/phpwasm2go/p127.Fn20973
func Fn20973(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn20974 github.com/syumai/phpwasm2go/p117.Fn20974
func Fn20974(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20975 github.com/syumai/phpwasm2go/p110.Fn20975
func Fn20975(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20976 github.com/syumai/phpwasm2go/p128.Fn20976
func Fn20976(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20977 github.com/syumai/phpwasm2go/p133.Fn20977
func Fn20977(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20979 github.com/syumai/phpwasm2go/p120.Fn20979
func Fn20979(*base.Module, int32, int32, int32) int32

//go:linkname Fn24279 github.com/syumai/phpwasm2go/p35.Fn24279
func Fn24279(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24319 github.com/syumai/phpwasm2go/p131.Fn24319
func Fn24319(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24360 github.com/syumai/phpwasm2go/p142.Fn24360
func Fn24360(*base.Module, int32) int32

//go:linkname Fn24365 github.com/syumai/phpwasm2go/p143.Fn24365
func Fn24365(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24374 github.com/syumai/phpwasm2go/p141.Fn24374
func Fn24374(*base.Module, int32, int32) int32

//go:linkname Fn24377 github.com/syumai/phpwasm2go/p88.Fn24377
func Fn24377(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24439 github.com/syumai/phpwasm2go/p142.Fn24439
func Fn24439(*base.Module, int32) int32

//go:linkname Fn24509 github.com/syumai/phpwasm2go/p142.Fn24509
func Fn24509(*base.Module, int32, int32, int32)

//go:linkname Fn24517 github.com/syumai/phpwasm2go/p123.Fn24517
func Fn24517(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24534 github.com/syumai/phpwasm2go/p137.Fn24534
func Fn24534(*base.Module, int32, int32, int32) int64

//go:linkname Fn24535 github.com/syumai/phpwasm2go/p139.Fn24535
func Fn24535(*base.Module, int32) int64

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24542 github.com/syumai/phpwasm2go/p135.Fn24542
func Fn24542(*base.Module, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p138.Fn24546
func Fn24546(*base.Module, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p128.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24735 github.com/syumai/phpwasm2go/p130.Fn24735
func Fn24735(*base.Module, int32, int32) int32
