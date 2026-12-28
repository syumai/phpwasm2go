//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn740 github.com/syumai/phpwasm2go/p133.Fn740
func Fn740(*base.Module, int32, int32, int32, int32)

//go:linkname Fn837 github.com/syumai/phpwasm2go/p42.Fn837
func Fn837(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn838 github.com/syumai/phpwasm2go/p136.Fn838
func Fn838(*base.Module, int32, int32, int32) int32

//go:linkname Fn839 github.com/syumai/phpwasm2go/p136.Fn839
func Fn839(*base.Module, int32, int32) int32

//go:linkname Fn931 github.com/syumai/phpwasm2go/p108.Fn931
func Fn931(*base.Module, int32, int32) int32

//go:linkname Fn1403 github.com/syumai/phpwasm2go/p119.Fn1403
func Fn1403(*base.Module, int32, int32, int32) int32

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p141.Fn1406
func Fn1406(*base.Module, int32)

//go:linkname Fn1409 github.com/syumai/phpwasm2go/p139.Fn1409
func Fn1409(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p95.Fn1410
func Fn1410(*base.Module, int32) int32

//go:linkname Fn1411 github.com/syumai/phpwasm2go/p136.Fn1411
func Fn1411(*base.Module, int32)

//go:linkname Fn1588 github.com/syumai/phpwasm2go/p113.Fn1588
func Fn1588(*base.Module, int32, int32) int32

//go:linkname Fn1931 github.com/syumai/phpwasm2go/p141.Fn1931
func Fn1931(*base.Module, int32, int32, int32)

//go:linkname Fn1939 github.com/syumai/phpwasm2go/p135.Fn1939
func Fn1939(*base.Module) int32

//go:linkname Fn1940 github.com/syumai/phpwasm2go/p140.Fn1940
func Fn1940(*base.Module, int32)

//go:linkname Fn2721 github.com/syumai/phpwasm2go/p140.Fn2721
func Fn2721(*base.Module, int32) int32

//go:linkname Fn2723 github.com/syumai/phpwasm2go/p105.Fn2723
func Fn2723(*base.Module, int32, int32, int32) int32

//go:linkname Fn2724 github.com/syumai/phpwasm2go/p104.Fn2724
func Fn2724(*base.Module, int32)

//go:linkname Fn2815 github.com/syumai/phpwasm2go/p104.Fn2815
func Fn2815(*base.Module, int32, int32) int32

//go:linkname Fn2818 github.com/syumai/phpwasm2go/p139.Fn2818
func Fn2818(*base.Module, int32) int32

//go:linkname Fn2819 github.com/syumai/phpwasm2go/p119.Fn2819
func Fn2819(*base.Module, int32, int32, int32)

//go:linkname Fn2820 github.com/syumai/phpwasm2go/p66.Fn2820
func Fn2820(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2822 github.com/syumai/phpwasm2go/p139.Fn2822
func Fn2822(*base.Module, int32) int32

//go:linkname Fn2823 github.com/syumai/phpwasm2go/p139.Fn2823
func Fn2823(*base.Module, int32) int32

//go:linkname Fn2879 github.com/syumai/phpwasm2go/p137.Fn2879
func Fn2879(*base.Module, int32, int32, int32) int32

//go:linkname Fn3074 github.com/syumai/phpwasm2go/p131.Fn3074
func Fn3074(*base.Module, int32) int32

//go:linkname Fn3109 github.com/syumai/phpwasm2go/p138.Fn3109
func Fn3109(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3111 github.com/syumai/phpwasm2go/p113.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3172 github.com/syumai/phpwasm2go/p81.Fn3172
func Fn3172(*base.Module, int32, int32) int32

//go:linkname Fn3177 github.com/syumai/phpwasm2go/p141.Fn3177
func Fn3177(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p138.Fn3180
func Fn3180(*base.Module, int32) int32

//go:linkname Fn3181 github.com/syumai/phpwasm2go/p133.Fn3181
func Fn3181(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3182 github.com/syumai/phpwasm2go/p136.Fn3182
func Fn3182(*base.Module, int32, int32, int32) int32

//go:linkname Fn3187 github.com/syumai/phpwasm2go/p113.Fn3187
func Fn3187(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3189 github.com/syumai/phpwasm2go/p143.Fn3189
func Fn3189(*base.Module, int32) int32

//go:linkname Fn3191 github.com/syumai/phpwasm2go/p95.Fn3191
func Fn3191(*base.Module, int32, int32, int32) int32

//go:linkname Fn3198 github.com/syumai/phpwasm2go/p102.Fn3198
func Fn3198(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3212 github.com/syumai/phpwasm2go/p73.Fn3212
func Fn3212(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3213 github.com/syumai/phpwasm2go/p138.Fn3213
func Fn3213(*base.Module, int32, int32)

//go:linkname Fn3216 github.com/syumai/phpwasm2go/p141.Fn3216
func Fn3216(*base.Module, int32, int32, int32) int32

//go:linkname Fn3217 github.com/syumai/phpwasm2go/p119.Fn3217
func Fn3217(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3218 github.com/syumai/phpwasm2go/p128.Fn3218
func Fn3218(*base.Module, int32)

//go:linkname Fn3242 github.com/syumai/phpwasm2go/p139.Fn3242
func Fn3242(*base.Module, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p142.Fn4500
func Fn4500(*base.Module, int32, int32, int32) int32

//go:linkname Fn4527 github.com/syumai/phpwasm2go/p143.Fn4527
func Fn4527(*base.Module, int32, int32)

//go:linkname Fn4538 github.com/syumai/phpwasm2go/p142.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4558 github.com/syumai/phpwasm2go/p137.Fn4558
func Fn4558(*base.Module) int32

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4590 github.com/syumai/phpwasm2go/p108.Fn4590
func Fn4590(*base.Module, int32, int32, int32) int32

//go:linkname Fn4604 github.com/syumai/phpwasm2go/p92.Fn4604
func Fn4604(*base.Module, int32, int32) int32

//go:linkname Fn4612 github.com/syumai/phpwasm2go/p98.Fn4612
func Fn4612(*base.Module, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/phpwasm2go/p83.Fn4614
func Fn4614(*base.Module, int32, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4619 github.com/syumai/phpwasm2go/p92.Fn4619
func Fn4619(*base.Module, int32)

//go:linkname Fn4621 github.com/syumai/phpwasm2go/p82.Fn4621
func Fn4621(*base.Module, int32, int32)

//go:linkname Fn4622 github.com/syumai/phpwasm2go/p82.Fn4622
func Fn4622(*base.Module, int32, int32, int32)

//go:linkname Fn4628 github.com/syumai/phpwasm2go/p134.Fn4628
func Fn4628(*base.Module, int32, int32) int32

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4713 github.com/syumai/phpwasm2go/p96.Fn4713
func Fn4713(*base.Module, int32, int32) int32

//go:linkname Fn4724 github.com/syumai/phpwasm2go/p120.Fn4724
func Fn4724(*base.Module, int32) float64

//go:linkname Fn4739 github.com/syumai/phpwasm2go/p127.Fn4739
func Fn4739(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5015 github.com/syumai/phpwasm2go/p131.Fn5015
func Fn5015(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p136.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5041 github.com/syumai/phpwasm2go/p137.Fn5041
func Fn5041(*base.Module, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5065 github.com/syumai/phpwasm2go/p128.Fn5065
func Fn5065(*base.Module, int32, int32, int32) int32

//go:linkname Fn5068 github.com/syumai/phpwasm2go/p141.Fn5068
func Fn5068(*base.Module, int32, int32, int32)

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5165 github.com/syumai/phpwasm2go/p120.Fn5165
func Fn5165(*base.Module, int32, int32, int32)

//go:linkname Fn5200 github.com/syumai/phpwasm2go/p135.Fn5200
func Fn5200(*base.Module, int32, int32) int32

//go:linkname Fn5202 github.com/syumai/phpwasm2go/p125.Fn5202
func Fn5202(*base.Module, int32)

//go:linkname Fn5215 github.com/syumai/phpwasm2go/p38.Fn5215
func Fn5215(*base.Module, int32) int32

//go:linkname Fn5219 github.com/syumai/phpwasm2go/p50.Fn5219
func Fn5219(*base.Module, int32, int32, int32) int32

//go:linkname Fn5282 github.com/syumai/phpwasm2go/p135.Fn5282
func Fn5282(*base.Module, int32, int32)

//go:linkname Fn5290 github.com/syumai/phpwasm2go/p142.Fn5290
func Fn5290(*base.Module, int32, int32, int32) int32

//go:linkname Fn5295 github.com/syumai/phpwasm2go/p138.Fn5295
func Fn5295(*base.Module, int32)

//go:linkname Fn5339 github.com/syumai/phpwasm2go/p143.Fn5339
func Fn5339(*base.Module, int32, int32) int32

//go:linkname Fn5393 github.com/syumai/phpwasm2go/p137.Fn5393
func Fn5393(*base.Module, int32)

//go:linkname Fn5445 github.com/syumai/phpwasm2go/p48.Fn5445
func Fn5445(*base.Module, int32)

//go:linkname Fn5447 github.com/syumai/phpwasm2go/p105.Fn5447
func Fn5447(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5450 github.com/syumai/phpwasm2go/p48.Fn5450
func Fn5450(*base.Module, int32)

//go:linkname Fn5452 github.com/syumai/phpwasm2go/p48.Fn5452
func Fn5452(*base.Module, int32)

//go:linkname Fn5454 github.com/syumai/phpwasm2go/p143.Fn5454
func Fn5454(*base.Module, int32, int32) int32

//go:linkname Fn5464 github.com/syumai/phpwasm2go/p107.Fn5464
func Fn5464(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5477 github.com/syumai/phpwasm2go/p138.Fn5477
func Fn5477(*base.Module, int32, int32) int32

//go:linkname Fn5480 github.com/syumai/phpwasm2go/p138.Fn5480
func Fn5480(*base.Module, int32, int32) int32

//go:linkname Fn5484 github.com/syumai/phpwasm2go/p125.Fn5484
func Fn5484(*base.Module, int32)

//go:linkname Fn5492 github.com/syumai/phpwasm2go/p46.Fn5492
func Fn5492(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5498 github.com/syumai/phpwasm2go/p143.Fn5498
func Fn5498(*base.Module, int32, int32, int32) int32

//go:linkname Fn5506 github.com/syumai/phpwasm2go/p89.Fn5506
func Fn5506(*base.Module, int32, int32, int32) int32

//go:linkname Fn5511 github.com/syumai/phpwasm2go/p113.Fn5511
func Fn5511(*base.Module, int32, int32, int32) int32

//go:linkname Fn5523 github.com/syumai/phpwasm2go/p126.Fn5523
func Fn5523(*base.Module, int32, int32)

//go:linkname Fn5529 github.com/syumai/phpwasm2go/p141.Fn5529
func Fn5529(*base.Module, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p129.Fn5536
func Fn5536(*base.Module, int32)

//go:linkname Fn5551 github.com/syumai/phpwasm2go/p135.Fn5551
func Fn5551(*base.Module, int32)

//go:linkname Fn5569 github.com/syumai/phpwasm2go/p140.Fn5569
func Fn5569(*base.Module, int32)

//go:linkname Fn5570 github.com/syumai/phpwasm2go/p140.Fn5570
func Fn5570(*base.Module, int32, int32)

//go:linkname Fn5572 github.com/syumai/phpwasm2go/p118.Fn5572
func Fn5572(*base.Module, int32)

//go:linkname Fn5573 github.com/syumai/phpwasm2go/p121.Fn5573
func Fn5573(*base.Module, int32)

//go:linkname Fn5576 github.com/syumai/phpwasm2go/p84.Fn5576
func Fn5576(*base.Module, int32, int32)

//go:linkname Fn5591 github.com/syumai/phpwasm2go/p127.Fn5591
func Fn5591(*base.Module, int32, int32, int32) int32

//go:linkname Fn5594 github.com/syumai/phpwasm2go/p138.Fn5594
func Fn5594(*base.Module, int32) int32

//go:linkname Fn5596 github.com/syumai/phpwasm2go/p115.Fn5596
func Fn5596(*base.Module, int32, int32) int32

//go:linkname Fn5621 github.com/syumai/phpwasm2go/p142.Fn5621
func Fn5621(*base.Module, int32)

//go:linkname Fn5651 github.com/syumai/phpwasm2go/p143.Fn5651
func Fn5651(*base.Module, int32) int32

//go:linkname Fn5652 github.com/syumai/phpwasm2go/p143.Fn5652
func Fn5652(*base.Module, int32) int32

//go:linkname Fn5657 github.com/syumai/phpwasm2go/p109.Fn5657
func Fn5657(*base.Module, int32)

//go:linkname Fn5707 github.com/syumai/phpwasm2go/p124.Fn5707
func Fn5707(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5708 github.com/syumai/phpwasm2go/p101.Fn5708
func Fn5708(*base.Module, int32, int32)

//go:linkname Fn5711 github.com/syumai/phpwasm2go/p126.Fn5711
func Fn5711(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5713 github.com/syumai/phpwasm2go/p123.Fn5713
func Fn5713(*base.Module, int32, int32, int32) int32

//go:linkname Fn5714 github.com/syumai/phpwasm2go/p141.Fn5714
func Fn5714(*base.Module, int32)

//go:linkname Fn5716 github.com/syumai/phpwasm2go/p58.Fn5716
func Fn5716(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6060 github.com/syumai/phpwasm2go/p87.Fn6060
func Fn6060(*base.Module)

//go:linkname Fn6082 github.com/syumai/phpwasm2go/p136.Fn6082
func Fn6082(*base.Module, int32)

//go:linkname Fn6084 github.com/syumai/phpwasm2go/p9.Fn6084
func Fn6084(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6094 github.com/syumai/phpwasm2go/p82.Fn6094
func Fn6094(*base.Module, int32)

//go:linkname Fn6095 github.com/syumai/phpwasm2go/p140.Fn6095
func Fn6095(*base.Module) int32

//go:linkname Fn6105 github.com/syumai/phpwasm2go/p99.Fn6105
func Fn6105(*base.Module, int32, int32) int32

//go:linkname Fn6162 github.com/syumai/phpwasm2go/p9.Fn6162
func Fn6162(*base.Module, int32) int32

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p65.Fn12414
func Fn12414(*base.Module, int32, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p112.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12429 github.com/syumai/phpwasm2go/p136.Fn12429
func Fn12429(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12452 github.com/syumai/phpwasm2go/p86.Fn12452
func Fn12452(*base.Module, int32, int32) int32

//go:linkname Fn12464 github.com/syumai/phpwasm2go/p67.Fn12464
func Fn12464(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p136.Fn12701
func Fn12701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12702 github.com/syumai/phpwasm2go/p136.Fn12702
func Fn12702(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p137.Fn12840
func Fn12840(*base.Module, int32, int32, int32) int32

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12891 github.com/syumai/phpwasm2go/p123.Fn12891
func Fn12891(*base.Module, int32, int32, int32) int32

//go:linkname Fn12903 github.com/syumai/phpwasm2go/p140.Fn12903
func Fn12903(*base.Module, int32, int32)

//go:linkname Fn12911 github.com/syumai/phpwasm2go/p95.Fn12911
func Fn12911(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12916 github.com/syumai/phpwasm2go/p62.Fn12916
func Fn12916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p97.Fn12935
func Fn12935(*base.Module, int32) int32

//go:linkname Fn12942 github.com/syumai/phpwasm2go/p78.Fn12942
func Fn12942(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p133.Fn12977
func Fn12977(*base.Module, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p124.Fn12980
func Fn12980(*base.Module, int32, int32, int32)

//go:linkname Fn13002 github.com/syumai/phpwasm2go/p94.Fn13002
func Fn13002(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13003 github.com/syumai/phpwasm2go/p94.Fn13003
func Fn13003(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13005 github.com/syumai/phpwasm2go/p131.Fn13005
func Fn13005(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13006 github.com/syumai/phpwasm2go/p57.Fn13006
func Fn13006(*base.Module, int32, int32) int32

//go:linkname Fn13007 github.com/syumai/phpwasm2go/p115.Fn13007
func Fn13007(*base.Module, int32, int32, int32) int32

//go:linkname Fn13008 github.com/syumai/phpwasm2go/p121.Fn13008
func Fn13008(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13009 github.com/syumai/phpwasm2go/p93.Fn13009
func Fn13009(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13010 github.com/syumai/phpwasm2go/p96.Fn13010
func Fn13010(*base.Module, int32, int32, int32) int32

//go:linkname Fn13011 github.com/syumai/phpwasm2go/p137.Fn13011
func Fn13011(*base.Module, int32, int32, int32)

//go:linkname Fn13012 github.com/syumai/phpwasm2go/p35.Fn13012
func Fn13012(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13013 github.com/syumai/phpwasm2go/p88.Fn13013
func Fn13013(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13014 github.com/syumai/phpwasm2go/p114.Fn13014
func Fn13014(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13015 github.com/syumai/phpwasm2go/p61.Fn13015
func Fn13015(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13017 github.com/syumai/phpwasm2go/p132.Fn13017
func Fn13017(*base.Module, int32) int32

//go:linkname Fn13018 github.com/syumai/phpwasm2go/p99.Fn13018
func Fn13018(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14907 github.com/syumai/phpwasm2go/p44.Fn14907
func Fn14907(*base.Module, int32, int32, int32) int32

//go:linkname Fn14908 github.com/syumai/phpwasm2go/p139.Fn14908
func Fn14908(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p143.Fn14910
func Fn14910(*base.Module, int32, int32)

//go:linkname Fn14913 github.com/syumai/phpwasm2go/p125.Fn14913
func Fn14913(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14914 github.com/syumai/phpwasm2go/p73.Fn14914
func Fn14914(*base.Module, int32, int32, int32) int32

//go:linkname Fn14936 github.com/syumai/phpwasm2go/p106.Fn14936
func Fn14936(*base.Module, int32, int32) int32

//go:linkname Fn14938 github.com/syumai/phpwasm2go/p133.Fn14938
func Fn14938(*base.Module, int32)

//go:linkname Fn15129 github.com/syumai/phpwasm2go/p60.Fn15129
func Fn15129(*base.Module, int32) int32

//go:linkname Fn15146 github.com/syumai/phpwasm2go/p97.Fn15146
func Fn15146(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15147 github.com/syumai/phpwasm2go/p43.Fn15147
func Fn15147(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17146 github.com/syumai/phpwasm2go/p139.Fn17146
func Fn17146(*base.Module, int32, int32, int32) int32

//go:linkname Fn17203 github.com/syumai/phpwasm2go/p136.Fn17203
func Fn17203(*base.Module, int32, int32) int32

//go:linkname Fn17227 github.com/syumai/phpwasm2go/p136.Fn17227
func Fn17227(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p137.Fn17228
func Fn17228(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17465 github.com/syumai/phpwasm2go/p143.Fn17465
func Fn17465(*base.Module, int32) int32

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn17621 github.com/syumai/phpwasm2go/p101.Fn17621
func Fn17621(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17622 github.com/syumai/phpwasm2go/p119.Fn17622
func Fn17622(*base.Module, int32, int32) int32

//go:linkname Fn17626 github.com/syumai/phpwasm2go/p130.Fn17626
func Fn17626(*base.Module, int32, int32) int32

//go:linkname Fn17762 github.com/syumai/phpwasm2go/p114.Fn17762
func Fn17762(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22989 github.com/syumai/phpwasm2go/p128.Fn22989
func Fn22989(*base.Module, int32, int32) int32

//go:linkname Fn22994 github.com/syumai/phpwasm2go/p133.Fn22994
func Fn22994(*base.Module, int32, int32, int32) int32

//go:linkname Fn22999 github.com/syumai/phpwasm2go/p66.Fn22999
func Fn22999(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p126.Fn23011
func Fn23011(*base.Module, int32, int32, int32)

//go:linkname Fn23013 github.com/syumai/phpwasm2go/p136.Fn23013
func Fn23013(*base.Module, int32, int32, int32) int32

//go:linkname Fn23017 github.com/syumai/phpwasm2go/p70.Fn23017
func Fn23017(*base.Module, int32, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p39.Fn23019
func Fn23019(*base.Module, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p121.Fn23022
func Fn23022(*base.Module, int32, int32, int32) int32

//go:linkname Fn23025 github.com/syumai/phpwasm2go/p67.Fn23025
func Fn23025(*base.Module, int32, int32) int32

//go:linkname Fn23173 github.com/syumai/phpwasm2go/p138.Fn23173
func Fn23173(*base.Module, int32)

//go:linkname Fn23191 github.com/syumai/phpwasm2go/p117.Fn23191
func Fn23191(*base.Module, int32, int32, int32) int32

//go:linkname Fn24361 github.com/syumai/phpwasm2go/p143.Fn24361
func Fn24361(*base.Module, int32, int64, int32) int32

//go:linkname Fn24439 github.com/syumai/phpwasm2go/p142.Fn24439
func Fn24439(*base.Module, int32) int32

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p30.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24541 github.com/syumai/phpwasm2go/p97.Fn24541
func Fn24541(*base.Module, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p128.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24555 github.com/syumai/phpwasm2go/p135.Fn24555
func Fn24555(*base.Module, int32, int32, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
