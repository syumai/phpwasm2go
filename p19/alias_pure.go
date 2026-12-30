//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn742 github.com/syumai/phpwasm2go/p133.Fn742
func Fn742(*base.Module, int32, int32, int32, int32)

//go:linkname Fn839 github.com/syumai/phpwasm2go/p42.Fn839
func Fn839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn840 github.com/syumai/phpwasm2go/p136.Fn840
func Fn840(*base.Module, int32, int32, int32) int32

//go:linkname Fn841 github.com/syumai/phpwasm2go/p136.Fn841
func Fn841(*base.Module, int32, int32) int32

//go:linkname Fn933 github.com/syumai/phpwasm2go/p108.Fn933
func Fn933(*base.Module, int32, int32) int32

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p119.Fn1405
func Fn1405(*base.Module, int32, int32, int32) int32

//go:linkname Fn1408 github.com/syumai/phpwasm2go/p141.Fn1408
func Fn1408(*base.Module, int32)

//go:linkname Fn1411 github.com/syumai/phpwasm2go/p139.Fn1411
func Fn1411(*base.Module, int32, int32)

//go:linkname Fn1412 github.com/syumai/phpwasm2go/p88.Fn1412
func Fn1412(*base.Module, int32) int32

//go:linkname Fn1413 github.com/syumai/phpwasm2go/p136.Fn1413
func Fn1413(*base.Module, int32)

//go:linkname Fn1590 github.com/syumai/phpwasm2go/p113.Fn1590
func Fn1590(*base.Module, int32, int32) int32

//go:linkname Fn1933 github.com/syumai/phpwasm2go/p141.Fn1933
func Fn1933(*base.Module, int32, int32, int32)

//go:linkname Fn1941 github.com/syumai/phpwasm2go/p135.Fn1941
func Fn1941(*base.Module) int32

//go:linkname Fn1942 github.com/syumai/phpwasm2go/p140.Fn1942
func Fn1942(*base.Module, int32)

//go:linkname Fn2723 github.com/syumai/phpwasm2go/p140.Fn2723
func Fn2723(*base.Module, int32) int32

//go:linkname Fn2725 github.com/syumai/phpwasm2go/p105.Fn2725
func Fn2725(*base.Module, int32, int32, int32) int32

//go:linkname Fn2726 github.com/syumai/phpwasm2go/p104.Fn2726
func Fn2726(*base.Module, int32)

//go:linkname Fn2817 github.com/syumai/phpwasm2go/p100.Fn2817
func Fn2817(*base.Module, int32, int32) int32

//go:linkname Fn2820 github.com/syumai/phpwasm2go/p139.Fn2820
func Fn2820(*base.Module, int32) int32

//go:linkname Fn2821 github.com/syumai/phpwasm2go/p119.Fn2821
func Fn2821(*base.Module, int32, int32, int32)

//go:linkname Fn2822 github.com/syumai/phpwasm2go/p66.Fn2822
func Fn2822(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2824 github.com/syumai/phpwasm2go/p139.Fn2824
func Fn2824(*base.Module, int32) int32

//go:linkname Fn2825 github.com/syumai/phpwasm2go/p139.Fn2825
func Fn2825(*base.Module, int32) int32

//go:linkname Fn2881 github.com/syumai/phpwasm2go/p137.Fn2881
func Fn2881(*base.Module, int32, int32, int32) int32

//go:linkname Fn3076 github.com/syumai/phpwasm2go/p131.Fn3076
func Fn3076(*base.Module, int32) int32

//go:linkname Fn3111 github.com/syumai/phpwasm2go/p138.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3113 github.com/syumai/phpwasm2go/p113.Fn3113
func Fn3113(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3174 github.com/syumai/phpwasm2go/p81.Fn3174
func Fn3174(*base.Module, int32, int32) int32

//go:linkname Fn3179 github.com/syumai/phpwasm2go/p141.Fn3179
func Fn3179(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3182 github.com/syumai/phpwasm2go/p138.Fn3182
func Fn3182(*base.Module, int32) int32

//go:linkname Fn3183 github.com/syumai/phpwasm2go/p133.Fn3183
func Fn3183(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3184 github.com/syumai/phpwasm2go/p136.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int32

//go:linkname Fn3189 github.com/syumai/phpwasm2go/p113.Fn3189
func Fn3189(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3191 github.com/syumai/phpwasm2go/p143.Fn3191
func Fn3191(*base.Module, int32) int32

//go:linkname Fn3193 github.com/syumai/phpwasm2go/p95.Fn3193
func Fn3193(*base.Module, int32, int32, int32) int32

//go:linkname Fn3200 github.com/syumai/phpwasm2go/p102.Fn3200
func Fn3200(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3214 github.com/syumai/phpwasm2go/p73.Fn3214
func Fn3214(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3215 github.com/syumai/phpwasm2go/p138.Fn3215
func Fn3215(*base.Module, int32, int32)

//go:linkname Fn3218 github.com/syumai/phpwasm2go/p141.Fn3218
func Fn3218(*base.Module, int32, int32, int32) int32

//go:linkname Fn3219 github.com/syumai/phpwasm2go/p119.Fn3219
func Fn3219(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3220 github.com/syumai/phpwasm2go/p128.Fn3220
func Fn3220(*base.Module, int32)

//go:linkname Fn3244 github.com/syumai/phpwasm2go/p139.Fn3244
func Fn3244(*base.Module, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4502 github.com/syumai/phpwasm2go/p142.Fn4502
func Fn4502(*base.Module, int32, int32, int32) int32

//go:linkname Fn4529 github.com/syumai/phpwasm2go/p143.Fn4529
func Fn4529(*base.Module, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p108.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4606 github.com/syumai/phpwasm2go/p92.Fn4606
func Fn4606(*base.Module, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/phpwasm2go/p98.Fn4614
func Fn4614(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p83.Fn4616
func Fn4616(*base.Module, int32, int32, int32) int32

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4621 github.com/syumai/phpwasm2go/p92.Fn4621
func Fn4621(*base.Module, int32)

//go:linkname Fn4623 github.com/syumai/phpwasm2go/p82.Fn4623
func Fn4623(*base.Module, int32, int32)

//go:linkname Fn4624 github.com/syumai/phpwasm2go/p82.Fn4624
func Fn4624(*base.Module, int32, int32, int32)

//go:linkname Fn4630 github.com/syumai/phpwasm2go/p134.Fn4630
func Fn4630(*base.Module, int32, int32) int32

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4715 github.com/syumai/phpwasm2go/p96.Fn4715
func Fn4715(*base.Module, int32, int32) int32

//go:linkname Fn4726 github.com/syumai/phpwasm2go/p120.Fn4726
func Fn4726(*base.Module, int32) float64

//go:linkname Fn4741 github.com/syumai/phpwasm2go/p127.Fn4741
func Fn4741(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5011 github.com/syumai/phpwasm2go/p131.Fn5011
func Fn5011(*base.Module) int32

//go:linkname Fn5017 github.com/syumai/phpwasm2go/p131.Fn5017
func Fn5017(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p137.Fn5043
func Fn5043(*base.Module, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p136.Fn5044
func Fn5044(*base.Module, int32, int32) int32

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p128.Fn5067
func Fn5067(*base.Module, int32, int32, int32) int32

//go:linkname Fn5070 github.com/syumai/phpwasm2go/p141.Fn5070
func Fn5070(*base.Module, int32, int32, int32)

//go:linkname Fn5078 github.com/syumai/phpwasm2go/p138.Fn5078
func Fn5078(*base.Module, int32) int32

//go:linkname Fn5167 github.com/syumai/phpwasm2go/p120.Fn5167
func Fn5167(*base.Module, int32, int32, int32)

//go:linkname Fn5202 github.com/syumai/phpwasm2go/p135.Fn5202
func Fn5202(*base.Module, int32, int32) int32

//go:linkname Fn5204 github.com/syumai/phpwasm2go/p125.Fn5204
func Fn5204(*base.Module, int32)

//go:linkname Fn5217 github.com/syumai/phpwasm2go/p38.Fn5217
func Fn5217(*base.Module, int32) int32

//go:linkname Fn5221 github.com/syumai/phpwasm2go/p50.Fn5221
func Fn5221(*base.Module, int32, int32, int32) int32

//go:linkname Fn5284 github.com/syumai/phpwasm2go/p135.Fn5284
func Fn5284(*base.Module, int32, int32)

//go:linkname Fn5292 github.com/syumai/phpwasm2go/p142.Fn5292
func Fn5292(*base.Module, int32, int32, int32) int32

//go:linkname Fn5297 github.com/syumai/phpwasm2go/p138.Fn5297
func Fn5297(*base.Module, int32)

//go:linkname Fn5341 github.com/syumai/phpwasm2go/p143.Fn5341
func Fn5341(*base.Module, int32, int32) int32

//go:linkname Fn5395 github.com/syumai/phpwasm2go/p138.Fn5395
func Fn5395(*base.Module, int32)

//go:linkname Fn5447 github.com/syumai/phpwasm2go/p48.Fn5447
func Fn5447(*base.Module, int32)

//go:linkname Fn5449 github.com/syumai/phpwasm2go/p105.Fn5449
func Fn5449(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5452 github.com/syumai/phpwasm2go/p48.Fn5452
func Fn5452(*base.Module, int32)

//go:linkname Fn5454 github.com/syumai/phpwasm2go/p48.Fn5454
func Fn5454(*base.Module, int32)

//go:linkname Fn5456 github.com/syumai/phpwasm2go/p143.Fn5456
func Fn5456(*base.Module, int32, int32) int32

//go:linkname Fn5466 github.com/syumai/phpwasm2go/p107.Fn5466
func Fn5466(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5479 github.com/syumai/phpwasm2go/p138.Fn5479
func Fn5479(*base.Module, int32, int32) int32

//go:linkname Fn5482 github.com/syumai/phpwasm2go/p138.Fn5482
func Fn5482(*base.Module, int32, int32) int32

//go:linkname Fn5486 github.com/syumai/phpwasm2go/p125.Fn5486
func Fn5486(*base.Module, int32)

//go:linkname Fn5494 github.com/syumai/phpwasm2go/p46.Fn5494
func Fn5494(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5500 github.com/syumai/phpwasm2go/p143.Fn5500
func Fn5500(*base.Module, int32, int32, int32) int32

//go:linkname Fn5508 github.com/syumai/phpwasm2go/p89.Fn5508
func Fn5508(*base.Module, int32, int32, int32) int32

//go:linkname Fn5513 github.com/syumai/phpwasm2go/p113.Fn5513
func Fn5513(*base.Module, int32, int32, int32) int32

//go:linkname Fn5525 github.com/syumai/phpwasm2go/p126.Fn5525
func Fn5525(*base.Module, int32, int32)

//go:linkname Fn5531 github.com/syumai/phpwasm2go/p141.Fn5531
func Fn5531(*base.Module, int32, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5538 github.com/syumai/phpwasm2go/p129.Fn5538
func Fn5538(*base.Module, int32)

//go:linkname Fn5553 github.com/syumai/phpwasm2go/p135.Fn5553
func Fn5553(*base.Module, int32)

//go:linkname Fn5571 github.com/syumai/phpwasm2go/p140.Fn5571
func Fn5571(*base.Module, int32)

//go:linkname Fn5572 github.com/syumai/phpwasm2go/p140.Fn5572
func Fn5572(*base.Module, int32, int32)

//go:linkname Fn5574 github.com/syumai/phpwasm2go/p118.Fn5574
func Fn5574(*base.Module, int32)

//go:linkname Fn5575 github.com/syumai/phpwasm2go/p121.Fn5575
func Fn5575(*base.Module, int32)

//go:linkname Fn5578 github.com/syumai/phpwasm2go/p84.Fn5578
func Fn5578(*base.Module, int32, int32)

//go:linkname Fn5593 github.com/syumai/phpwasm2go/p128.Fn5593
func Fn5593(*base.Module, int32, int32, int32) int32

//go:linkname Fn5596 github.com/syumai/phpwasm2go/p138.Fn5596
func Fn5596(*base.Module, int32) int32

//go:linkname Fn5598 github.com/syumai/phpwasm2go/p115.Fn5598
func Fn5598(*base.Module, int32, int32) int32

//go:linkname Fn5623 github.com/syumai/phpwasm2go/p142.Fn5623
func Fn5623(*base.Module, int32)

//go:linkname Fn5653 github.com/syumai/phpwasm2go/p143.Fn5653
func Fn5653(*base.Module, int32) int32

//go:linkname Fn5654 github.com/syumai/phpwasm2go/p143.Fn5654
func Fn5654(*base.Module, int32) int32

//go:linkname Fn5659 github.com/syumai/phpwasm2go/p109.Fn5659
func Fn5659(*base.Module, int32)

//go:linkname Fn5709 github.com/syumai/phpwasm2go/p124.Fn5709
func Fn5709(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5710 github.com/syumai/phpwasm2go/p101.Fn5710
func Fn5710(*base.Module, int32, int32)

//go:linkname Fn5713 github.com/syumai/phpwasm2go/p126.Fn5713
func Fn5713(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5715 github.com/syumai/phpwasm2go/p123.Fn5715
func Fn5715(*base.Module, int32, int32, int32) int32

//go:linkname Fn5716 github.com/syumai/phpwasm2go/p141.Fn5716
func Fn5716(*base.Module, int32)

//go:linkname Fn5718 github.com/syumai/phpwasm2go/p58.Fn5718
func Fn5718(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6062 github.com/syumai/phpwasm2go/p87.Fn6062
func Fn6062(*base.Module)

//go:linkname Fn6084 github.com/syumai/phpwasm2go/p136.Fn6084
func Fn6084(*base.Module, int32)

//go:linkname Fn6086 github.com/syumai/phpwasm2go/p9.Fn6086
func Fn6086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6096 github.com/syumai/phpwasm2go/p82.Fn6096
func Fn6096(*base.Module, int32)

//go:linkname Fn6097 github.com/syumai/phpwasm2go/p140.Fn6097
func Fn6097(*base.Module) int32

//go:linkname Fn6107 github.com/syumai/phpwasm2go/p99.Fn6107
func Fn6107(*base.Module, int32, int32) int32

//go:linkname Fn6164 github.com/syumai/phpwasm2go/p9.Fn6164
func Fn6164(*base.Module, int32) int32

//go:linkname Fn12232 github.com/syumai/phpwasm2go/p18.Fn12232
func Fn12232(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p65.Fn12416
func Fn12416(*base.Module, int32, int32) int32

//go:linkname Fn12420 github.com/syumai/phpwasm2go/p112.Fn12420
func Fn12420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12431 github.com/syumai/phpwasm2go/p136.Fn12431
func Fn12431(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p86.Fn12454
func Fn12454(*base.Module, int32, int32) int32

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p67.Fn12466
func Fn12466(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12703 github.com/syumai/phpwasm2go/p136.Fn12703
func Fn12703(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12704 github.com/syumai/phpwasm2go/p136.Fn12704
func Fn12704(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p121.Fn12834
func Fn12834(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p123.Fn12836
func Fn12836(*base.Module, int32, int32, int32)

//go:linkname Fn12842 github.com/syumai/phpwasm2go/p137.Fn12842
func Fn12842(*base.Module, int32, int32, int32) int32

//go:linkname Fn12856 github.com/syumai/phpwasm2go/p38.Fn12856
func Fn12856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12893 github.com/syumai/phpwasm2go/p123.Fn12893
func Fn12893(*base.Module, int32, int32, int32) int32

//go:linkname Fn12905 github.com/syumai/phpwasm2go/p140.Fn12905
func Fn12905(*base.Module, int32, int32)

//go:linkname Fn12913 github.com/syumai/phpwasm2go/p95.Fn12913
func Fn12913(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12918 github.com/syumai/phpwasm2go/p62.Fn12918
func Fn12918(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p97.Fn12937
func Fn12937(*base.Module, int32) int32

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p78.Fn12944
func Fn12944(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p133.Fn12979
func Fn12979(*base.Module, int32, int32, int32)

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p124.Fn12982
func Fn12982(*base.Module, int32, int32, int32)

//go:linkname Fn13004 github.com/syumai/phpwasm2go/p94.Fn13004
func Fn13004(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13005 github.com/syumai/phpwasm2go/p94.Fn13005
func Fn13005(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13007 github.com/syumai/phpwasm2go/p131.Fn13007
func Fn13007(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13008 github.com/syumai/phpwasm2go/p57.Fn13008
func Fn13008(*base.Module, int32, int32) int32

//go:linkname Fn13009 github.com/syumai/phpwasm2go/p115.Fn13009
func Fn13009(*base.Module, int32, int32, int32) int32

//go:linkname Fn13010 github.com/syumai/phpwasm2go/p121.Fn13010
func Fn13010(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13011 github.com/syumai/phpwasm2go/p93.Fn13011
func Fn13011(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13012 github.com/syumai/phpwasm2go/p96.Fn13012
func Fn13012(*base.Module, int32, int32, int32) int32

//go:linkname Fn13013 github.com/syumai/phpwasm2go/p137.Fn13013
func Fn13013(*base.Module, int32, int32, int32)

//go:linkname Fn13014 github.com/syumai/phpwasm2go/p35.Fn13014
func Fn13014(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13015 github.com/syumai/phpwasm2go/p88.Fn13015
func Fn13015(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13016 github.com/syumai/phpwasm2go/p114.Fn13016
func Fn13016(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13017 github.com/syumai/phpwasm2go/p61.Fn13017
func Fn13017(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13019 github.com/syumai/phpwasm2go/p132.Fn13019
func Fn13019(*base.Module, int32) int32

//go:linkname Fn13020 github.com/syumai/phpwasm2go/p99.Fn13020
func Fn13020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14909 github.com/syumai/phpwasm2go/p44.Fn14909
func Fn14909(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p139.Fn14910
func Fn14910(*base.Module, int32, int32, int32) int32

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14915 github.com/syumai/phpwasm2go/p125.Fn14915
func Fn14915(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14916 github.com/syumai/phpwasm2go/p73.Fn14916
func Fn14916(*base.Module, int32, int32, int32) int32

//go:linkname Fn14938 github.com/syumai/phpwasm2go/p106.Fn14938
func Fn14938(*base.Module, int32, int32) int32

//go:linkname Fn14940 github.com/syumai/phpwasm2go/p133.Fn14940
func Fn14940(*base.Module, int32)

//go:linkname Fn15131 github.com/syumai/phpwasm2go/p60.Fn15131
func Fn15131(*base.Module, int32) int32

//go:linkname Fn15148 github.com/syumai/phpwasm2go/p97.Fn15148
func Fn15148(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15149 github.com/syumai/phpwasm2go/p43.Fn15149
func Fn15149(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17148 github.com/syumai/phpwasm2go/p139.Fn17148
func Fn17148(*base.Module, int32, int32, int32) int32

//go:linkname Fn17205 github.com/syumai/phpwasm2go/p136.Fn17205
func Fn17205(*base.Module, int32, int32) int32

//go:linkname Fn17229 github.com/syumai/phpwasm2go/p136.Fn17229
func Fn17229(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17467 github.com/syumai/phpwasm2go/p143.Fn17467
func Fn17467(*base.Module, int32) int32

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17623 github.com/syumai/phpwasm2go/p101.Fn17623
func Fn17623(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17624 github.com/syumai/phpwasm2go/p119.Fn17624
func Fn17624(*base.Module, int32, int32) int32

//go:linkname Fn17628 github.com/syumai/phpwasm2go/p130.Fn17628
func Fn17628(*base.Module, int32, int32) int32

//go:linkname Fn17764 github.com/syumai/phpwasm2go/p114.Fn17764
func Fn17764(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22991 github.com/syumai/phpwasm2go/p128.Fn22991
func Fn22991(*base.Module, int32, int32) int32

//go:linkname Fn22996 github.com/syumai/phpwasm2go/p133.Fn22996
func Fn22996(*base.Module, int32, int32, int32) int32

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p66.Fn23001
func Fn23001(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23013 github.com/syumai/phpwasm2go/p126.Fn23013
func Fn23013(*base.Module, int32, int32, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p136.Fn23015
func Fn23015(*base.Module, int32, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p70.Fn23019
func Fn23019(*base.Module, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p39.Fn23021
func Fn23021(*base.Module, int32, int32) int32

//go:linkname Fn23024 github.com/syumai/phpwasm2go/p121.Fn23024
func Fn23024(*base.Module, int32, int32, int32) int32

//go:linkname Fn23027 github.com/syumai/phpwasm2go/p67.Fn23027
func Fn23027(*base.Module, int32, int32) int32

//go:linkname Fn23175 github.com/syumai/phpwasm2go/p138.Fn23175
func Fn23175(*base.Module, int32)

//go:linkname Fn23193 github.com/syumai/phpwasm2go/p117.Fn23193
func Fn23193(*base.Module, int32, int32, int32) int32

//go:linkname Fn24364 github.com/syumai/phpwasm2go/p143.Fn24364
func Fn24364(*base.Module, int32, int64, int32) int32

//go:linkname Fn24442 github.com/syumai/phpwasm2go/p137.Fn24442
func Fn24442(*base.Module, int32) int32

//go:linkname Fn24542 github.com/syumai/phpwasm2go/p30.Fn24542
func Fn24542(*base.Module, int32, int32, int32) int32

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24544 github.com/syumai/phpwasm2go/p135.Fn24544
func Fn24544(*base.Module, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24551 github.com/syumai/phpwasm2go/p128.Fn24551
func Fn24551(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24558 github.com/syumai/phpwasm2go/p135.Fn24558
func Fn24558(*base.Module, int32, int32, int32) int32

//go:linkname Fn24564 github.com/syumai/phpwasm2go/p68.Fn24564
func Fn24564(*base.Module, int32, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)
