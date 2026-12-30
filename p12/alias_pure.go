//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4832 github.com/syumai/phpwasm2go/p134.Fn4832
func Fn4832(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5077 github.com/syumai/phpwasm2go/p139.Fn5077
func Fn5077(*base.Module, int32, int32) int32

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5081 github.com/syumai/phpwasm2go/p139.Fn5081
func Fn5081(*base.Module, int32, int32) int32

//go:linkname Fn5092 github.com/syumai/phpwasm2go/p126.Fn5092
func Fn5092(*base.Module, int32, int32) int32

//go:linkname Fn5127 github.com/syumai/phpwasm2go/p106.Fn5127
func Fn5127(*base.Module, int32)

//go:linkname Fn5493 github.com/syumai/phpwasm2go/p129.Fn5493
func Fn5493(*base.Module, int32) int32

//go:linkname Fn5523 github.com/syumai/phpwasm2go/p139.Fn5523
func Fn5523(*base.Module, int32, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5558 github.com/syumai/phpwasm2go/p142.Fn5558
func Fn5558(*base.Module, int32, int32, int32) int32

//go:linkname Fn5874 github.com/syumai/phpwasm2go/p129.Fn5874
func Fn5874(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5875 github.com/syumai/phpwasm2go/p95.Fn5875
func Fn5875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p134.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5883 github.com/syumai/phpwasm2go/p55.Fn5883
func Fn5883(*base.Module, int32, int32, int32) int32

//go:linkname Fn5884 github.com/syumai/phpwasm2go/p82.Fn5884
func Fn5884(*base.Module, int32, int32, int32)

//go:linkname Fn5890 github.com/syumai/phpwasm2go/p135.Fn5890
func Fn5890(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p124.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5893 github.com/syumai/phpwasm2go/p106.Fn5893
func Fn5893(*base.Module, int32, int32) int32

//go:linkname Fn5894 github.com/syumai/phpwasm2go/p134.Fn5894
func Fn5894(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5895 github.com/syumai/phpwasm2go/p79.Fn5895
func Fn5895(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5896 github.com/syumai/phpwasm2go/p101.Fn5896
func Fn5896(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5897 github.com/syumai/phpwasm2go/p81.Fn5897
func Fn5897(*base.Module, int32, int32, int32) int32

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p124.Fn5898
func Fn5898(*base.Module, int32, int32)

//go:linkname Fn5900 github.com/syumai/phpwasm2go/p128.Fn5900
func Fn5900(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5906 github.com/syumai/phpwasm2go/p119.Fn5906
func Fn5906(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5907 github.com/syumai/phpwasm2go/p136.Fn5907
func Fn5907(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5908 github.com/syumai/phpwasm2go/p134.Fn5908
func Fn5908(*base.Module, int32, int32, int32)

//go:linkname Fn5909 github.com/syumai/phpwasm2go/p137.Fn5909
func Fn5909(*base.Module, int32, int32) int32

//go:linkname Fn5910 github.com/syumai/phpwasm2go/p125.Fn5910
func Fn5910(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5913 github.com/syumai/phpwasm2go/p125.Fn5913
func Fn5913(*base.Module, int32, int32, int32) int32

//go:linkname Fn5974 github.com/syumai/phpwasm2go/p140.Fn5974
func Fn5974(*base.Module, int32)

//go:linkname Fn5977 github.com/syumai/phpwasm2go/p102.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5978 github.com/syumai/phpwasm2go/p135.Fn5978
func Fn5978(*base.Module, int32, int32) int32

//go:linkname Fn5979 github.com/syumai/phpwasm2go/p133.Fn5979
func Fn5979(*base.Module, int32, int32, int32) int32

//go:linkname Fn5980 github.com/syumai/phpwasm2go/p120.Fn5980
func Fn5980(*base.Module, int32, int32)

//go:linkname Fn5983 github.com/syumai/phpwasm2go/p92.Fn5983
func Fn5983(*base.Module, int32, int32, int32) int32

//go:linkname Fn5986 github.com/syumai/phpwasm2go/p109.Fn5986
func Fn5986(*base.Module, int32, int32, int32) int32

//go:linkname Fn5987 github.com/syumai/phpwasm2go/p106.Fn5987
func Fn5987(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5988 github.com/syumai/phpwasm2go/p103.Fn5988
func Fn5988(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5989 github.com/syumai/phpwasm2go/p109.Fn5989
func Fn5989(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5990 github.com/syumai/phpwasm2go/p128.Fn5990
func Fn5990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5991 github.com/syumai/phpwasm2go/p116.Fn5991
func Fn5991(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5992 github.com/syumai/phpwasm2go/p129.Fn5992
func Fn5992(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5993 github.com/syumai/phpwasm2go/p26.Fn5993
func Fn5993(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5994 github.com/syumai/phpwasm2go/p122.Fn5994
func Fn5994(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5995 github.com/syumai/phpwasm2go/p127.Fn5995
func Fn5995(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5996 github.com/syumai/phpwasm2go/p81.Fn5996
func Fn5996(*base.Module, int32, int32, int32) int32

//go:linkname Fn5997 github.com/syumai/phpwasm2go/p128.Fn5997
func Fn5997(*base.Module, int32, int32) int32

//go:linkname Fn5998 github.com/syumai/phpwasm2go/p106.Fn5998
func Fn5998(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6035 github.com/syumai/phpwasm2go/p94.Fn6035
func Fn6035(*base.Module, int32) int32

//go:linkname Fn6039 github.com/syumai/phpwasm2go/p132.Fn6039
func Fn6039(*base.Module, int32)

//go:linkname Fn6040 github.com/syumai/phpwasm2go/p142.Fn6040
func Fn6040(*base.Module, int32, int32) int32

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12239 github.com/syumai/phpwasm2go/p112.Fn12239
func Fn12239(*base.Module, int32, int64) int32

//go:linkname Fn12247 github.com/syumai/phpwasm2go/p122.Fn12247
func Fn12247(*base.Module, int32)

//go:linkname Fn12248 github.com/syumai/phpwasm2go/p107.Fn12248
func Fn12248(*base.Module, int32, int32) int64

//go:linkname Fn12295 github.com/syumai/phpwasm2go/p140.Fn12295
func Fn12295(*base.Module, int32)

//go:linkname Fn12351 github.com/syumai/phpwasm2go/p123.Fn12351
func Fn12351(*base.Module, int32)

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p94.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12488 github.com/syumai/phpwasm2go/p79.Fn12488
func Fn12488(*base.Module, int32, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17101 github.com/syumai/phpwasm2go/p132.Fn17101
func Fn17101(*base.Module, int32, int32)

//go:linkname Fn17132 github.com/syumai/phpwasm2go/p139.Fn17132
func Fn17132(*base.Module, int32, int32, int32) int32

//go:linkname Fn17140 github.com/syumai/phpwasm2go/p134.Fn17140
func Fn17140(*base.Module, int32, int32)

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p116.Fn17149
func Fn17149(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17152 github.com/syumai/phpwasm2go/p136.Fn17152
func Fn17152(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17176 github.com/syumai/phpwasm2go/p97.Fn17176
func Fn17176(*base.Module, int32, int32, int32) int32

//go:linkname Fn17182 github.com/syumai/phpwasm2go/p142.Fn17182
func Fn17182(*base.Module, int32, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p129.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17224 github.com/syumai/phpwasm2go/p97.Fn17224
func Fn17224(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17233 github.com/syumai/phpwasm2go/p135.Fn17233
func Fn17233(*base.Module, int32, int32)

//go:linkname Fn17332 github.com/syumai/phpwasm2go/p136.Fn17332
func Fn17332(*base.Module, int32, int32, int32) int32

//go:linkname Fn17334 github.com/syumai/phpwasm2go/p135.Fn17334
func Fn17334(*base.Module, int32) int32

//go:linkname Fn17339 github.com/syumai/phpwasm2go/p129.Fn17339
func Fn17339(*base.Module, int32, int32, int32)

//go:linkname Fn17405 github.com/syumai/phpwasm2go/p133.Fn17405
func Fn17405(*base.Module, int32)

//go:linkname Fn17422 github.com/syumai/phpwasm2go/p143.Fn17422
func Fn17422(*base.Module, int32, int32, int32) int32

//go:linkname Fn17426 github.com/syumai/phpwasm2go/p131.Fn17426
func Fn17426(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17428 github.com/syumai/phpwasm2go/p133.Fn17428
func Fn17428(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17443 github.com/syumai/phpwasm2go/p4.Fn17443
func Fn17443(*base.Module, int32, int32, int32) int32

//go:linkname Fn17467 github.com/syumai/phpwasm2go/p143.Fn17467
func Fn17467(*base.Module, int32) int32

//go:linkname Fn17471 github.com/syumai/phpwasm2go/p93.Fn17471
func Fn17471(*base.Module, int32, int32, int32) int32

//go:linkname Fn17494 github.com/syumai/phpwasm2go/p117.Fn17494
func Fn17494(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17527 github.com/syumai/phpwasm2go/p4.Fn17527
func Fn17527(*base.Module, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p141.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17552 github.com/syumai/phpwasm2go/p4.Fn17552
func Fn17552(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17593 github.com/syumai/phpwasm2go/p140.Fn17593
func Fn17593(*base.Module, int32)

//go:linkname Fn18268 github.com/syumai/phpwasm2go/p84.Fn18268
func Fn18268(*base.Module, int32, int32) int32

//go:linkname Fn18435 github.com/syumai/phpwasm2go/p119.Fn18435
func Fn18435(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18443 github.com/syumai/phpwasm2go/p140.Fn18443
func Fn18443(*base.Module, int32, int32, int32) int32

//go:linkname Fn18444 github.com/syumai/phpwasm2go/p133.Fn18444
func Fn18444(*base.Module, int32, int32, int32) float64

//go:linkname Fn18446 github.com/syumai/phpwasm2go/p55.Fn18446
func Fn18446(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18448 github.com/syumai/phpwasm2go/p90.Fn18448
func Fn18448(*base.Module, int32, int32, int32)

//go:linkname Fn18488 github.com/syumai/phpwasm2go/p127.Fn18488
func Fn18488(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18491 github.com/syumai/phpwasm2go/p125.Fn18491
func Fn18491(*base.Module, int32, int32, int32)

//go:linkname Fn18504 github.com/syumai/phpwasm2go/p141.Fn18504
func Fn18504(*base.Module, int32) int32

//go:linkname Fn18582 github.com/syumai/phpwasm2go/p142.Fn18582
func Fn18582(*base.Module, int32, int32) int32

//go:linkname Fn18583 github.com/syumai/phpwasm2go/p94.Fn18583
func Fn18583(*base.Module, int32, int32) int32

//go:linkname Fn18588 github.com/syumai/phpwasm2go/p130.Fn18588
func Fn18588(*base.Module, int32, int32, int32)

//go:linkname Fn18589 github.com/syumai/phpwasm2go/p132.Fn18589
func Fn18589(*base.Module, int32, int32)

//go:linkname Fn18591 github.com/syumai/phpwasm2go/p134.Fn18591
func Fn18591(*base.Module, int32) int32

//go:linkname Fn18598 github.com/syumai/phpwasm2go/p123.Fn18598
func Fn18598(*base.Module, int32, int32, int32) int32

//go:linkname Fn18600 github.com/syumai/phpwasm2go/p138.Fn18600
func Fn18600(*base.Module, int32, int32, int32) int32

//go:linkname Fn18602 github.com/syumai/phpwasm2go/p142.Fn18602
func Fn18602(*base.Module, int32, int32)

//go:linkname Fn18705 github.com/syumai/phpwasm2go/p131.Fn18705
func Fn18705(*base.Module, int32, float64)

//go:linkname Fn18755 github.com/syumai/phpwasm2go/p143.Fn18755
func Fn18755(*base.Module, int32, int32) int32

//go:linkname Fn18760 github.com/syumai/phpwasm2go/p135.Fn18760
func Fn18760(*base.Module, int32, int32) int32

//go:linkname Fn18790 github.com/syumai/phpwasm2go/p134.Fn18790
func Fn18790(*base.Module, int32) int32

//go:linkname Fn18793 github.com/syumai/phpwasm2go/p128.Fn18793
func Fn18793(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn18796 github.com/syumai/phpwasm2go/p86.Fn18796
func Fn18796(*base.Module, int32, int32) int32

//go:linkname Fn18810 github.com/syumai/phpwasm2go/p109.Fn18810
func Fn18810(*base.Module, int32, int32, int32)

//go:linkname Fn18889 github.com/syumai/phpwasm2go/p61.Fn18889
func Fn18889(*base.Module, int32)

//go:linkname Fn18890 github.com/syumai/phpwasm2go/p79.Fn18890
func Fn18890(*base.Module, int32, int32)

//go:linkname Fn18893 github.com/syumai/phpwasm2go/p112.Fn18893
func Fn18893(*base.Module, int32, int32, int32) int32

//go:linkname Fn18894 github.com/syumai/phpwasm2go/p124.Fn18894
func Fn18894(*base.Module, int32, int32, int32) int32

//go:linkname Fn18899 github.com/syumai/phpwasm2go/p143.Fn18899
func Fn18899(*base.Module, int32, int32, int32)

//go:linkname Fn18901 github.com/syumai/phpwasm2go/p139.Fn18901
func Fn18901(*base.Module, int32, int32, int32)

//go:linkname Fn18902 github.com/syumai/phpwasm2go/p137.Fn18902
func Fn18902(*base.Module, int32, int32, int32)

//go:linkname Fn18903 github.com/syumai/phpwasm2go/p102.Fn18903
func Fn18903(*base.Module, int32, int32, int32)

//go:linkname Fn18906 github.com/syumai/phpwasm2go/p129.Fn18906
func Fn18906(*base.Module, int32, int32) int32

//go:linkname Fn18907 github.com/syumai/phpwasm2go/p112.Fn18907
func Fn18907(*base.Module, int32, int32, int32)

//go:linkname Fn18908 github.com/syumai/phpwasm2go/p106.Fn18908
func Fn18908(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18911 github.com/syumai/phpwasm2go/p138.Fn18911
func Fn18911(*base.Module, int32, int32)

//go:linkname Fn18913 github.com/syumai/phpwasm2go/p117.Fn18913
func Fn18913(*base.Module, int32, int32) int32

//go:linkname Fn18914 github.com/syumai/phpwasm2go/p77.Fn18914
func Fn18914(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18919 github.com/syumai/phpwasm2go/p86.Fn18919
func Fn18919(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18924 github.com/syumai/phpwasm2go/p112.Fn18924
func Fn18924(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18928 github.com/syumai/phpwasm2go/p126.Fn18928
func Fn18928(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18939 github.com/syumai/phpwasm2go/p130.Fn18939
func Fn18939(*base.Module, int32)

//go:linkname Fn18940 github.com/syumai/phpwasm2go/p118.Fn18940
func Fn18940(*base.Module, int32)

//go:linkname Fn18949 github.com/syumai/phpwasm2go/p112.Fn18949
func Fn18949(*base.Module, int32, int32, int32)

//go:linkname Fn19002 github.com/syumai/phpwasm2go/p38.Fn19002
func Fn19002(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19005 github.com/syumai/phpwasm2go/p113.Fn19005
func Fn19005(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19006 github.com/syumai/phpwasm2go/p135.Fn19006
func Fn19006(*base.Module, int32, int32) int32

//go:linkname Fn19017 github.com/syumai/phpwasm2go/p71.Fn19017
func Fn19017(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19034 github.com/syumai/phpwasm2go/p130.Fn19034
func Fn19034(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19044 github.com/syumai/phpwasm2go/p139.Fn19044
func Fn19044(*base.Module, int32, int32, int32)

//go:linkname Fn19045 github.com/syumai/phpwasm2go/p140.Fn19045
func Fn19045(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19288 github.com/syumai/phpwasm2go/p143.Fn19288
func Fn19288(*base.Module, int32, int32, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p138.Fn24549
func Fn24549(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32
