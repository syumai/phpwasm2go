//go:build !arm64 && !amd64

package p10

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn740 github.com/syumai/phpwasm2go/p133.Fn740
func Fn740(*base.Module, int32, int32, int32, int32)

//go:linkname Fn903 github.com/syumai/phpwasm2go/p141.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1403 github.com/syumai/phpwasm2go/p119.Fn1403
func Fn1403(*base.Module, int32, int32, int32) int32

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p139.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p95.Fn1410
func Fn1410(*base.Module, int32) int32

//go:linkname Fn1411 github.com/syumai/phpwasm2go/p136.Fn1411
func Fn1411(*base.Module, int32)

//go:linkname Fn3074 github.com/syumai/phpwasm2go/p131.Fn3074
func Fn3074(*base.Module, int32) int32

//go:linkname Fn3172 github.com/syumai/phpwasm2go/p81.Fn3172
func Fn3172(*base.Module, int32, int32) int32

//go:linkname Fn3178 github.com/syumai/phpwasm2go/p111.Fn3178
func Fn3178(*base.Module, int32, int32, int32) int32

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p138.Fn3180
func Fn3180(*base.Module, int32) int32

//go:linkname Fn3182 github.com/syumai/phpwasm2go/p136.Fn3182
func Fn3182(*base.Module, int32, int32, int32) int32

//go:linkname Fn3184 github.com/syumai/phpwasm2go/p140.Fn3184
func Fn3184(*base.Module, int32) int32

//go:linkname Fn3191 github.com/syumai/phpwasm2go/p95.Fn3191
func Fn3191(*base.Module, int32, int32, int32) int32

//go:linkname Fn3197 github.com/syumai/phpwasm2go/p74.Fn3197
func Fn3197(*base.Module, int32, int32) int32

//go:linkname Fn3198 github.com/syumai/phpwasm2go/p102.Fn3198
func Fn3198(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4539 github.com/syumai/phpwasm2go/p116.Fn4539
func Fn4539(*base.Module, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4558 github.com/syumai/phpwasm2go/p137.Fn4558
func Fn4558(*base.Module) int32

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4590 github.com/syumai/phpwasm2go/p108.Fn4590
func Fn4590(*base.Module, int32, int32, int32) int32

//go:linkname Fn4596 github.com/syumai/phpwasm2go/p109.Fn4596
func Fn4596(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4612 github.com/syumai/phpwasm2go/p98.Fn4612
func Fn4612(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5015 github.com/syumai/phpwasm2go/p131.Fn5015
func Fn5015(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p136.Fn5035
func Fn5035(*base.Module, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p136.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p136.Fn5043
func Fn5043(*base.Module, int32, int32) int32

//go:linkname Fn5062 github.com/syumai/phpwasm2go/p136.Fn5062
func Fn5062(*base.Module, int32, int32) int32

//go:linkname Fn12224 github.com/syumai/phpwasm2go/p12.Fn12224
func Fn12224(*base.Module, int32, int32, int32)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12306 github.com/syumai/phpwasm2go/p110.Fn12306
func Fn12306(*base.Module, int32) int32

//go:linkname Fn12376 github.com/syumai/phpwasm2go/p139.Fn12376
func Fn12376(*base.Module, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p65.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p132.Fn12416
func Fn12416(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p112.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12429 github.com/syumai/phpwasm2go/p136.Fn12429
func Fn12429(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12431 github.com/syumai/phpwasm2go/p132.Fn12431
func Fn12431(*base.Module, int32, int32, int32)

//go:linkname Fn12432 github.com/syumai/phpwasm2go/p72.Fn12432
func Fn12432(*base.Module, int32, int32, int32)

//go:linkname Fn12451 github.com/syumai/phpwasm2go/p133.Fn12451
func Fn12451(*base.Module, int32, int32) int32

//go:linkname Fn12452 github.com/syumai/phpwasm2go/p86.Fn12452
func Fn12452(*base.Module, int32, int32) int32

//go:linkname Fn12489 github.com/syumai/phpwasm2go/p129.Fn12489
func Fn12489(*base.Module, int32, int32)

//go:linkname Fn12569 github.com/syumai/phpwasm2go/p130.Fn12569
func Fn12569(*base.Module, int32, int32)

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p136.Fn12701
func Fn12701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12702 github.com/syumai/phpwasm2go/p136.Fn12702
func Fn12702(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12774 github.com/syumai/phpwasm2go/p120.Fn12774
func Fn12774(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12811 github.com/syumai/phpwasm2go/p127.Fn12811
func Fn12811(*base.Module, int32, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p112.Fn12833
func Fn12833(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12839 github.com/syumai/phpwasm2go/p138.Fn12839
func Fn12839(*base.Module, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p137.Fn12840
func Fn12840(*base.Module, int32, int32, int32) int32

//go:linkname Fn12850 github.com/syumai/phpwasm2go/p138.Fn12850
func Fn12850(*base.Module, int32, int32)

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12876 github.com/syumai/phpwasm2go/p100.Fn12876
func Fn12876(*base.Module, int32, int32, int32) int32

//go:linkname Fn12898 github.com/syumai/phpwasm2go/p137.Fn12898
func Fn12898(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12903 github.com/syumai/phpwasm2go/p140.Fn12903
func Fn12903(*base.Module, int32, int32)

//go:linkname Fn12916 github.com/syumai/phpwasm2go/p62.Fn12916
func Fn12916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12919 github.com/syumai/phpwasm2go/p141.Fn12919
func Fn12919(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12926 github.com/syumai/phpwasm2go/p133.Fn12926
func Fn12926(*base.Module, int32, int32, int32)

//go:linkname Fn12931 github.com/syumai/phpwasm2go/p109.Fn12931
func Fn12931(*base.Module, int32, int32, int32) int32

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p97.Fn12935
func Fn12935(*base.Module, int32) int32

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p120.Fn12941
func Fn12941(*base.Module, int32, int32)

//go:linkname Fn12942 github.com/syumai/phpwasm2go/p78.Fn12942
func Fn12942(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p113.Fn12944
func Fn12944(*base.Module, int32, int32) int32

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p124.Fn12980
func Fn12980(*base.Module, int32, int32, int32)

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p81.Fn12982
func Fn12982(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13007 github.com/syumai/phpwasm2go/p115.Fn13007
func Fn13007(*base.Module, int32, int32, int32) int32

//go:linkname Fn13028 github.com/syumai/phpwasm2go/p36.Fn13028
func Fn13028(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13065 github.com/syumai/phpwasm2go/p132.Fn13065
func Fn13065(*base.Module, int32, int32, int32)

//go:linkname Fn13066 github.com/syumai/phpwasm2go/p99.Fn13066
func Fn13066(*base.Module, int32, int32, int32) int32

//go:linkname Fn13067 github.com/syumai/phpwasm2go/p20.Fn13067
func Fn13067(*base.Module, int32, int32, int32)

//go:linkname Fn13069 github.com/syumai/phpwasm2go/p57.Fn13069
func Fn13069(*base.Module, int32) int32

//go:linkname Fn13070 github.com/syumai/phpwasm2go/p142.Fn13070
func Fn13070(*base.Module, int32) int32

//go:linkname Fn13071 github.com/syumai/phpwasm2go/p45.Fn13071
func Fn13071(*base.Module, int32, int64, int64) int32

//go:linkname Fn13072 github.com/syumai/phpwasm2go/p47.Fn13072
func Fn13072(*base.Module, int32, int64) int32

//go:linkname Fn13073 github.com/syumai/phpwasm2go/p60.Fn13073
func Fn13073(*base.Module, int32, int64, int64) int32

//go:linkname Fn13074 github.com/syumai/phpwasm2go/p123.Fn13074
func Fn13074(*base.Module, int32, int32)

//go:linkname Fn13075 github.com/syumai/phpwasm2go/p39.Fn13075
func Fn13075(*base.Module, int32, int32)

//go:linkname Fn13076 github.com/syumai/phpwasm2go/p101.Fn13076
func Fn13076(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13077 github.com/syumai/phpwasm2go/p95.Fn13077
func Fn13077(*base.Module, int32, int32)

//go:linkname Fn13087 github.com/syumai/phpwasm2go/p59.Fn13087
func Fn13087(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13097 github.com/syumai/phpwasm2go/p93.Fn13097
func Fn13097(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13099 github.com/syumai/phpwasm2go/p44.Fn13099
func Fn13099(*base.Module, int32, int32) int64

//go:linkname Fn13102 github.com/syumai/phpwasm2go/p119.Fn13102
func Fn13102(*base.Module, int32, int32, int32) int32

//go:linkname Fn13103 github.com/syumai/phpwasm2go/p94.Fn13103
func Fn13103(*base.Module, int32, int32, int32)

//go:linkname Fn13104 github.com/syumai/phpwasm2go/p44.Fn13104
func Fn13104(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13105 github.com/syumai/phpwasm2go/p122.Fn13105
func Fn13105(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13107 github.com/syumai/phpwasm2go/p79.Fn13107
func Fn13107(*base.Module, int32, int32, int32, int32, int64)

//go:linkname Fn13108 github.com/syumai/phpwasm2go/p63.Fn13108
func Fn13108(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13110 github.com/syumai/phpwasm2go/p134.Fn13110
func Fn13110(*base.Module, int32, int32, int32)

//go:linkname Fn23000 github.com/syumai/phpwasm2go/p139.Fn23000
func Fn23000(*base.Module, int32) int32

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p126.Fn23011
func Fn23011(*base.Module, int32, int32, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p67.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p102.Fn23162
func Fn23162(*base.Module, int32)

//go:linkname Fn23163 github.com/syumai/phpwasm2go/p134.Fn23163
func Fn23163(*base.Module, int32)

//go:linkname Fn23178 github.com/syumai/phpwasm2go/p135.Fn23178
func Fn23178(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23183 github.com/syumai/phpwasm2go/p117.Fn23183
func Fn23183(*base.Module)

//go:linkname Fn24361 github.com/syumai/phpwasm2go/p143.Fn24361
func Fn24361(*base.Module, int32, int64, int32) int32

//go:linkname Fn24415 github.com/syumai/phpwasm2go/p104.Fn24415
func Fn24415(*base.Module, int64, int32) int32

//go:linkname Fn24416 github.com/syumai/phpwasm2go/p140.Fn24416
func Fn24416(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24420 github.com/syumai/phpwasm2go/p102.Fn24420
func Fn24420(*base.Module, int32) int64

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p30.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24541 github.com/syumai/phpwasm2go/p97.Fn24541
func Fn24541(*base.Module, int32, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
