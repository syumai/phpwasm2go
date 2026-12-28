//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p134.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5075 github.com/syumai/phpwasm2go/p139.Fn5075
func Fn5075(*base.Module, int32, int32) int32

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5079 github.com/syumai/phpwasm2go/p139.Fn5079
func Fn5079(*base.Module, int32, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5125 github.com/syumai/phpwasm2go/p106.Fn5125
func Fn5125(*base.Module, int32)

//go:linkname Fn5491 github.com/syumai/phpwasm2go/p129.Fn5491
func Fn5491(*base.Module, int32) int32

//go:linkname Fn5521 github.com/syumai/phpwasm2go/p139.Fn5521
func Fn5521(*base.Module, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5556 github.com/syumai/phpwasm2go/p142.Fn5556
func Fn5556(*base.Module, int32, int32, int32) int32

//go:linkname Fn5872 github.com/syumai/phpwasm2go/p129.Fn5872
func Fn5872(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5873 github.com/syumai/phpwasm2go/p95.Fn5873
func Fn5873(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5879 github.com/syumai/phpwasm2go/p134.Fn5879
func Fn5879(*base.Module, int32, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/phpwasm2go/p55.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5882 github.com/syumai/phpwasm2go/p82.Fn5882
func Fn5882(*base.Module, int32, int32, int32)

//go:linkname Fn5888 github.com/syumai/phpwasm2go/p135.Fn5888
func Fn5888(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5889 github.com/syumai/phpwasm2go/p124.Fn5889
func Fn5889(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5891 github.com/syumai/phpwasm2go/p106.Fn5891
func Fn5891(*base.Module, int32, int32) int32

//go:linkname Fn5892 github.com/syumai/phpwasm2go/p134.Fn5892
func Fn5892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5893 github.com/syumai/phpwasm2go/p79.Fn5893
func Fn5893(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5894 github.com/syumai/phpwasm2go/p101.Fn5894
func Fn5894(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5895 github.com/syumai/phpwasm2go/p81.Fn5895
func Fn5895(*base.Module, int32, int32, int32) int32

//go:linkname Fn5896 github.com/syumai/phpwasm2go/p124.Fn5896
func Fn5896(*base.Module, int32, int32)

//go:linkname Fn5898 github.com/syumai/phpwasm2go/p128.Fn5898
func Fn5898(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5904 github.com/syumai/phpwasm2go/p119.Fn5904
func Fn5904(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5905 github.com/syumai/phpwasm2go/p136.Fn5905
func Fn5905(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5906 github.com/syumai/phpwasm2go/p134.Fn5906
func Fn5906(*base.Module, int32, int32, int32)

//go:linkname Fn5907 github.com/syumai/phpwasm2go/p137.Fn5907
func Fn5907(*base.Module, int32, int32) int32

//go:linkname Fn5908 github.com/syumai/phpwasm2go/p125.Fn5908
func Fn5908(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5911 github.com/syumai/phpwasm2go/p125.Fn5911
func Fn5911(*base.Module, int32, int32, int32) int32

//go:linkname Fn5972 github.com/syumai/phpwasm2go/p140.Fn5972
func Fn5972(*base.Module, int32)

//go:linkname Fn5975 github.com/syumai/phpwasm2go/p102.Fn5975
func Fn5975(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5976 github.com/syumai/phpwasm2go/p135.Fn5976
func Fn5976(*base.Module, int32, int32) int32

//go:linkname Fn5977 github.com/syumai/phpwasm2go/p133.Fn5977
func Fn5977(*base.Module, int32, int32, int32) int32

//go:linkname Fn5978 github.com/syumai/phpwasm2go/p120.Fn5978
func Fn5978(*base.Module, int32, int32)

//go:linkname Fn5981 github.com/syumai/phpwasm2go/p92.Fn5981
func Fn5981(*base.Module, int32, int32, int32) int32

//go:linkname Fn5984 github.com/syumai/phpwasm2go/p109.Fn5984
func Fn5984(*base.Module, int32, int32, int32) int32

//go:linkname Fn5985 github.com/syumai/phpwasm2go/p106.Fn5985
func Fn5985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5986 github.com/syumai/phpwasm2go/p103.Fn5986
func Fn5986(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5987 github.com/syumai/phpwasm2go/p109.Fn5987
func Fn5987(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5988 github.com/syumai/phpwasm2go/p128.Fn5988
func Fn5988(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5989 github.com/syumai/phpwasm2go/p116.Fn5989
func Fn5989(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5990 github.com/syumai/phpwasm2go/p129.Fn5990
func Fn5990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5991 github.com/syumai/phpwasm2go/p26.Fn5991
func Fn5991(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5992 github.com/syumai/phpwasm2go/p122.Fn5992
func Fn5992(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5993 github.com/syumai/phpwasm2go/p127.Fn5993
func Fn5993(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5994 github.com/syumai/phpwasm2go/p81.Fn5994
func Fn5994(*base.Module, int32, int32, int32) int32

//go:linkname Fn5995 github.com/syumai/phpwasm2go/p128.Fn5995
func Fn5995(*base.Module, int32, int32) int32

//go:linkname Fn5996 github.com/syumai/phpwasm2go/p106.Fn5996
func Fn5996(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6033 github.com/syumai/phpwasm2go/p94.Fn6033
func Fn6033(*base.Module, int32) int32

//go:linkname Fn6037 github.com/syumai/phpwasm2go/p132.Fn6037
func Fn6037(*base.Module, int32)

//go:linkname Fn6038 github.com/syumai/phpwasm2go/p142.Fn6038
func Fn6038(*base.Module, int32, int32) int32

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p112.Fn12237
func Fn12237(*base.Module, int32, int64) int32

//go:linkname Fn12245 github.com/syumai/phpwasm2go/p122.Fn12245
func Fn12245(*base.Module, int32)

//go:linkname Fn12246 github.com/syumai/phpwasm2go/p107.Fn12246
func Fn12246(*base.Module, int32, int32) int64

//go:linkname Fn12293 github.com/syumai/phpwasm2go/p140.Fn12293
func Fn12293(*base.Module, int32)

//go:linkname Fn12349 github.com/syumai/phpwasm2go/p123.Fn12349
func Fn12349(*base.Module, int32)

//go:linkname Fn12408 github.com/syumai/phpwasm2go/p93.Fn12408
func Fn12408(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12486 github.com/syumai/phpwasm2go/p79.Fn12486
func Fn12486(*base.Module, int32, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17099 github.com/syumai/phpwasm2go/p132.Fn17099
func Fn17099(*base.Module, int32, int32)

//go:linkname Fn17130 github.com/syumai/phpwasm2go/p139.Fn17130
func Fn17130(*base.Module, int32, int32, int32) int32

//go:linkname Fn17138 github.com/syumai/phpwasm2go/p134.Fn17138
func Fn17138(*base.Module, int32, int32)

//go:linkname Fn17147 github.com/syumai/phpwasm2go/p116.Fn17147
func Fn17147(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17150 github.com/syumai/phpwasm2go/p136.Fn17150
func Fn17150(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17174 github.com/syumai/phpwasm2go/p97.Fn17174
func Fn17174(*base.Module, int32, int32, int32) int32

//go:linkname Fn17180 github.com/syumai/phpwasm2go/p142.Fn17180
func Fn17180(*base.Module, int32, int32, int32) int32

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p129.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17222 github.com/syumai/phpwasm2go/p97.Fn17222
func Fn17222(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17231 github.com/syumai/phpwasm2go/p135.Fn17231
func Fn17231(*base.Module, int32, int32)

//go:linkname Fn17330 github.com/syumai/phpwasm2go/p136.Fn17330
func Fn17330(*base.Module, int32, int32, int32) int32

//go:linkname Fn17332 github.com/syumai/phpwasm2go/p135.Fn17332
func Fn17332(*base.Module, int32) int32

//go:linkname Fn17337 github.com/syumai/phpwasm2go/p129.Fn17337
func Fn17337(*base.Module, int32, int32, int32)

//go:linkname Fn17403 github.com/syumai/phpwasm2go/p133.Fn17403
func Fn17403(*base.Module, int32)

//go:linkname Fn17420 github.com/syumai/phpwasm2go/p143.Fn17420
func Fn17420(*base.Module, int32, int32, int32) int32

//go:linkname Fn17424 github.com/syumai/phpwasm2go/p131.Fn17424
func Fn17424(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17426 github.com/syumai/phpwasm2go/p133.Fn17426
func Fn17426(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17441 github.com/syumai/phpwasm2go/p4.Fn17441
func Fn17441(*base.Module, int32, int32, int32) int32

//go:linkname Fn17465 github.com/syumai/phpwasm2go/p143.Fn17465
func Fn17465(*base.Module, int32) int32

//go:linkname Fn17469 github.com/syumai/phpwasm2go/p93.Fn17469
func Fn17469(*base.Module, int32, int32, int32) int32

//go:linkname Fn17492 github.com/syumai/phpwasm2go/p117.Fn17492
func Fn17492(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p4.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17528 github.com/syumai/phpwasm2go/p141.Fn17528
func Fn17528(*base.Module, int32, int32) int32

//go:linkname Fn17550 github.com/syumai/phpwasm2go/p4.Fn17550
func Fn17550(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn17591 github.com/syumai/phpwasm2go/p140.Fn17591
func Fn17591(*base.Module, int32)

//go:linkname Fn18266 github.com/syumai/phpwasm2go/p84.Fn18266
func Fn18266(*base.Module, int32, int32) int32

//go:linkname Fn18433 github.com/syumai/phpwasm2go/p119.Fn18433
func Fn18433(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18441 github.com/syumai/phpwasm2go/p140.Fn18441
func Fn18441(*base.Module, int32, int32, int32) int32

//go:linkname Fn18442 github.com/syumai/phpwasm2go/p133.Fn18442
func Fn18442(*base.Module, int32, int32, int32) float64

//go:linkname Fn18444 github.com/syumai/phpwasm2go/p55.Fn18444
func Fn18444(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18446 github.com/syumai/phpwasm2go/p90.Fn18446
func Fn18446(*base.Module, int32, int32, int32)

//go:linkname Fn18486 github.com/syumai/phpwasm2go/p127.Fn18486
func Fn18486(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18489 github.com/syumai/phpwasm2go/p125.Fn18489
func Fn18489(*base.Module, int32, int32, int32)

//go:linkname Fn18502 github.com/syumai/phpwasm2go/p141.Fn18502
func Fn18502(*base.Module, int32) int32

//go:linkname Fn18580 github.com/syumai/phpwasm2go/p142.Fn18580
func Fn18580(*base.Module, int32, int32) int32

//go:linkname Fn18581 github.com/syumai/phpwasm2go/p94.Fn18581
func Fn18581(*base.Module, int32, int32) int32

//go:linkname Fn18586 github.com/syumai/phpwasm2go/p130.Fn18586
func Fn18586(*base.Module, int32, int32, int32)

//go:linkname Fn18587 github.com/syumai/phpwasm2go/p132.Fn18587
func Fn18587(*base.Module, int32, int32)

//go:linkname Fn18589 github.com/syumai/phpwasm2go/p134.Fn18589
func Fn18589(*base.Module, int32) int32

//go:linkname Fn18596 github.com/syumai/phpwasm2go/p123.Fn18596
func Fn18596(*base.Module, int32, int32, int32) int32

//go:linkname Fn18598 github.com/syumai/phpwasm2go/p138.Fn18598
func Fn18598(*base.Module, int32, int32, int32) int32

//go:linkname Fn18600 github.com/syumai/phpwasm2go/p142.Fn18600
func Fn18600(*base.Module, int32, int32)

//go:linkname Fn18703 github.com/syumai/phpwasm2go/p131.Fn18703
func Fn18703(*base.Module, int32, float64)

//go:linkname Fn18753 github.com/syumai/phpwasm2go/p143.Fn18753
func Fn18753(*base.Module, int32, int32) int32

//go:linkname Fn18758 github.com/syumai/phpwasm2go/p135.Fn18758
func Fn18758(*base.Module, int32, int32) int32

//go:linkname Fn18788 github.com/syumai/phpwasm2go/p134.Fn18788
func Fn18788(*base.Module, int32) int32

//go:linkname Fn18791 github.com/syumai/phpwasm2go/p128.Fn18791
func Fn18791(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn18794 github.com/syumai/phpwasm2go/p86.Fn18794
func Fn18794(*base.Module, int32, int32) int32

//go:linkname Fn18808 github.com/syumai/phpwasm2go/p109.Fn18808
func Fn18808(*base.Module, int32, int32, int32)

//go:linkname Fn18887 github.com/syumai/phpwasm2go/p61.Fn18887
func Fn18887(*base.Module, int32)

//go:linkname Fn18888 github.com/syumai/phpwasm2go/p79.Fn18888
func Fn18888(*base.Module, int32, int32)

//go:linkname Fn18891 github.com/syumai/phpwasm2go/p112.Fn18891
func Fn18891(*base.Module, int32, int32, int32) int32

//go:linkname Fn18892 github.com/syumai/phpwasm2go/p124.Fn18892
func Fn18892(*base.Module, int32, int32, int32) int32

//go:linkname Fn18897 github.com/syumai/phpwasm2go/p143.Fn18897
func Fn18897(*base.Module, int32, int32, int32)

//go:linkname Fn18899 github.com/syumai/phpwasm2go/p139.Fn18899
func Fn18899(*base.Module, int32, int32, int32)

//go:linkname Fn18900 github.com/syumai/phpwasm2go/p137.Fn18900
func Fn18900(*base.Module, int32, int32, int32)

//go:linkname Fn18901 github.com/syumai/phpwasm2go/p102.Fn18901
func Fn18901(*base.Module, int32, int32, int32)

//go:linkname Fn18904 github.com/syumai/phpwasm2go/p129.Fn18904
func Fn18904(*base.Module, int32, int32) int32

//go:linkname Fn18905 github.com/syumai/phpwasm2go/p112.Fn18905
func Fn18905(*base.Module, int32, int32, int32)

//go:linkname Fn18906 github.com/syumai/phpwasm2go/p106.Fn18906
func Fn18906(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18909 github.com/syumai/phpwasm2go/p138.Fn18909
func Fn18909(*base.Module, int32, int32)

//go:linkname Fn18911 github.com/syumai/phpwasm2go/p117.Fn18911
func Fn18911(*base.Module, int32, int32) int32

//go:linkname Fn18912 github.com/syumai/phpwasm2go/p77.Fn18912
func Fn18912(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18917 github.com/syumai/phpwasm2go/p86.Fn18917
func Fn18917(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18922 github.com/syumai/phpwasm2go/p112.Fn18922
func Fn18922(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18926 github.com/syumai/phpwasm2go/p126.Fn18926
func Fn18926(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18937 github.com/syumai/phpwasm2go/p130.Fn18937
func Fn18937(*base.Module, int32)

//go:linkname Fn18938 github.com/syumai/phpwasm2go/p118.Fn18938
func Fn18938(*base.Module, int32)

//go:linkname Fn18947 github.com/syumai/phpwasm2go/p112.Fn18947
func Fn18947(*base.Module, int32, int32, int32)

//go:linkname Fn19000 github.com/syumai/phpwasm2go/p38.Fn19000
func Fn19000(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19003 github.com/syumai/phpwasm2go/p113.Fn19003
func Fn19003(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19004 github.com/syumai/phpwasm2go/p135.Fn19004
func Fn19004(*base.Module, int32, int32) int32

//go:linkname Fn19015 github.com/syumai/phpwasm2go/p71.Fn19015
func Fn19015(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19032 github.com/syumai/phpwasm2go/p130.Fn19032
func Fn19032(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19042 github.com/syumai/phpwasm2go/p139.Fn19042
func Fn19042(*base.Module, int32, int32, int32)

//go:linkname Fn19043 github.com/syumai/phpwasm2go/p140.Fn19043
func Fn19043(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19286 github.com/syumai/phpwasm2go/p143.Fn19286
func Fn19286(*base.Module, int32, int32, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p138.Fn24546
func Fn24546(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32
