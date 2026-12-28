//go:build !arm64 && !amd64

package p48

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn84 github.com/syumai/phpwasm2go/p137.Fn84
func Fn84(*base.Module, int32, int32, int32, int32)

//go:linkname Fn88 github.com/syumai/phpwasm2go/p137.Fn88
func Fn88(*base.Module, int32, int32)

//go:linkname Fn105 github.com/syumai/phpwasm2go/p137.Fn105
func Fn105(*base.Module)

//go:linkname Fn342 github.com/syumai/phpwasm2go/p135.Fn342
func Fn342(*base.Module, int32, int32) int32

//go:linkname Fn431 github.com/syumai/phpwasm2go/p138.Fn431
func Fn431(*base.Module, int32, int32)

//go:linkname Fn539 github.com/syumai/phpwasm2go/p45.Fn539
func Fn539(*base.Module, int32, int32) int32

//go:linkname Fn546 github.com/syumai/phpwasm2go/p132.Fn546
func Fn546(*base.Module, int32, int32, int32)

//go:linkname Fn607 github.com/syumai/phpwasm2go/p128.Fn607
func Fn607(*base.Module, int32, int32) int32

//go:linkname Fn690 github.com/syumai/phpwasm2go/p124.Fn690
func Fn690(*base.Module, int32, int32)

//go:linkname Fn691 github.com/syumai/phpwasm2go/p112.Fn691
func Fn691(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p138.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn708 github.com/syumai/phpwasm2go/p136.Fn708
func Fn708(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p135.Fn715
func Fn715(*base.Module, int32, int32, int32) int32

//go:linkname Fn887 github.com/syumai/phpwasm2go/p89.Fn887
func Fn887(*base.Module, int32, int32)

//go:linkname Fn904 github.com/syumai/phpwasm2go/p132.Fn904
func Fn904(*base.Module)

//go:linkname Fn1334 github.com/syumai/phpwasm2go/p102.Fn1334
func Fn1334(*base.Module, int32) int32

//go:linkname Fn1344 github.com/syumai/phpwasm2go/p101.Fn1344
func Fn1344(*base.Module, int32, int32, int32) int32

//go:linkname Fn1376 github.com/syumai/phpwasm2go/p82.Fn1376
func Fn1376(*base.Module)

//go:linkname Fn1380 github.com/syumai/phpwasm2go/p135.Fn1380
func Fn1380(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1381 github.com/syumai/phpwasm2go/p57.Fn1381
func Fn1381(*base.Module, int32, int32) int32

//go:linkname Fn1652 github.com/syumai/phpwasm2go/p96.Fn1652
func Fn1652(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1653 github.com/syumai/phpwasm2go/p68.Fn1653
func Fn1653(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3171 github.com/syumai/phpwasm2go/p78.Fn3171
func Fn3171(*base.Module, int32, int32) int32

//go:linkname Fn4496 github.com/syumai/phpwasm2go/p19.Fn4496
func Fn4496(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p137.Fn4498
func Fn4498(*base.Module, int32, int32, int32) int32

//go:linkname Fn4506 github.com/syumai/phpwasm2go/p132.Fn4506
func Fn4506(*base.Module)

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4587 github.com/syumai/phpwasm2go/p107.Fn4587
func Fn4587(*base.Module, int32, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/phpwasm2go/p88.Fn4614
func Fn4614(*base.Module, int32)

//go:linkname Fn4681 github.com/syumai/phpwasm2go/p90.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4698 github.com/syumai/phpwasm2go/p131.Fn4698
func Fn4698(*base.Module, int32)

//go:linkname Fn4717 github.com/syumai/phpwasm2go/p117.Fn4717
func Fn4717(*base.Module, int32) int32

//go:linkname Fn4723 github.com/syumai/phpwasm2go/p114.Fn4723
func Fn4723(*base.Module, int32) int32

//go:linkname Fn4800 github.com/syumai/phpwasm2go/p127.Fn4800
func Fn4800(*base.Module)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5005 github.com/syumai/phpwasm2go/p127.Fn5005
func Fn5005(*base.Module) int32

//go:linkname Fn5022 github.com/syumai/phpwasm2go/p133.Fn5022
func Fn5022(*base.Module, int32) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5038 github.com/syumai/phpwasm2go/p131.Fn5038
func Fn5038(*base.Module, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p92.Fn5039
func Fn5039(*base.Module, int32) int32

//go:linkname Fn5048 github.com/syumai/phpwasm2go/p120.Fn5048
func Fn5048(*base.Module, int32) int32

//go:linkname Fn5063 github.com/syumai/phpwasm2go/p124.Fn5063
func Fn5063(*base.Module, int32, int32, int32) int32

//go:linkname Fn5064 github.com/syumai/phpwasm2go/p99.Fn5064
func Fn5064(*base.Module, int32, int32, int32)

//go:linkname Fn5147 github.com/syumai/phpwasm2go/p58.Fn5147
func Fn5147(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6063 github.com/syumai/phpwasm2go/p136.Fn6063
func Fn6063(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6066 github.com/syumai/phpwasm2go/p128.Fn6066
func Fn6066(*base.Module, int32, int32, int32)

//go:linkname Fn6068 github.com/syumai/phpwasm2go/p118.Fn6068
func Fn6068(*base.Module, int32) int32

//go:linkname Fn6071 github.com/syumai/phpwasm2go/p98.Fn6071
func Fn6071(*base.Module, int32)

//go:linkname Fn6107 github.com/syumai/phpwasm2go/p122.Fn6107
func Fn6107(*base.Module, int32) int32

//go:linkname Fn6138 github.com/syumai/phpwasm2go/p114.Fn6138
func Fn6138(*base.Module, int32) int32

//go:linkname Fn6139 github.com/syumai/phpwasm2go/p96.Fn6139
func Fn6139(*base.Module, int32)

//go:linkname Fn6318 github.com/syumai/phpwasm2go/p135.Fn6318
func Fn6318(*base.Module, int32, int32) int32

//go:linkname Fn6322 github.com/syumai/phpwasm2go/p135.Fn6322
func Fn6322(*base.Module) int32

//go:linkname Fn6323 github.com/syumai/phpwasm2go/p111.Fn6323
func Fn6323(*base.Module) int32

//go:linkname Fn6325 github.com/syumai/phpwasm2go/p132.Fn6325
func Fn6325(*base.Module) int32

//go:linkname Fn6420 github.com/syumai/phpwasm2go/p137.Fn6420
func Fn6420(*base.Module, int32, int32)

//go:linkname Fn6912 github.com/syumai/phpwasm2go/p104.Fn6912
func Fn6912(*base.Module, int32, int32, int32) int32

//go:linkname Fn6916 github.com/syumai/phpwasm2go/p67.Fn6916
func Fn6916(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8063 github.com/syumai/phpwasm2go/p137.Fn8063
func Fn8063(*base.Module, int32)

//go:linkname Fn8064 github.com/syumai/phpwasm2go/p135.Fn8064
func Fn8064(*base.Module, int32)

//go:linkname Fn8066 github.com/syumai/phpwasm2go/p127.Fn8066
func Fn8066(*base.Module, int32) int32

//go:linkname Fn8067 github.com/syumai/phpwasm2go/p128.Fn8067
func Fn8067(*base.Module, int32, int32) int32

//go:linkname Fn8079 github.com/syumai/phpwasm2go/p125.Fn8079
func Fn8079(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8080 github.com/syumai/phpwasm2go/p132.Fn8080
func Fn8080(*base.Module, int32, int32) int32

//go:linkname Fn8085 github.com/syumai/phpwasm2go/p122.Fn8085
func Fn8085(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8086 github.com/syumai/phpwasm2go/p125.Fn8086
func Fn8086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8087 github.com/syumai/phpwasm2go/p129.Fn8087
func Fn8087(*base.Module, int32, int32, int32) int32

//go:linkname Fn8431 github.com/syumai/phpwasm2go/p114.Fn8431
func Fn8431(*base.Module, int32) int32

//go:linkname Fn8437 github.com/syumai/phpwasm2go/p108.Fn8437
func Fn8437(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10127 github.com/syumai/phpwasm2go/p124.Fn10127
func Fn10127(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10128 github.com/syumai/phpwasm2go/p107.Fn10128
func Fn10128(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11750 github.com/syumai/phpwasm2go/p19.Fn11750
func Fn11750(*base.Module)

//go:linkname Fn11751 github.com/syumai/phpwasm2go/p19.Fn11751
func Fn11751(*base.Module, int32, int32, int32)

//go:linkname Fn11752 github.com/syumai/phpwasm2go/p19.Fn11752
func Fn11752(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11754 github.com/syumai/phpwasm2go/p19.Fn11754
func Fn11754(*base.Module, int32, int32, int32) int32

//go:linkname Fn11758 github.com/syumai/phpwasm2go/p137.Fn11758
func Fn11758(*base.Module, int32, int32, int32)

//go:linkname Fn12154 github.com/syumai/phpwasm2go/p114.Fn12154
func Fn12154(*base.Module, int32, int32) int32

//go:linkname Fn13620 github.com/syumai/phpwasm2go/p132.Fn13620
func Fn13620(*base.Module, int32, int32, int32)

//go:linkname Fn13621 github.com/syumai/phpwasm2go/p43.Fn13621
func Fn13621(*base.Module, int32, int32, int32) int32

//go:linkname Fn13622 github.com/syumai/phpwasm2go/p134.Fn13622
func Fn13622(*base.Module, int32, int32, int32) int32

//go:linkname Fn13624 github.com/syumai/phpwasm2go/p138.Fn13624
func Fn13624(*base.Module, int32, int32)

//go:linkname Fn13679 github.com/syumai/phpwasm2go/p138.Fn13679
func Fn13679(*base.Module, int32) int32

//go:linkname Fn13680 github.com/syumai/phpwasm2go/p126.Fn13680
func Fn13680(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13681 github.com/syumai/phpwasm2go/p106.Fn13681
func Fn13681(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13744 github.com/syumai/phpwasm2go/p82.Fn13744
func Fn13744(*base.Module, int32, int32)

//go:linkname Fn13745 github.com/syumai/phpwasm2go/p113.Fn13745
func Fn13745(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14974 github.com/syumai/phpwasm2go/p129.Fn14974
func Fn14974(*base.Module, int32, int32) int32

//go:linkname Fn14981 github.com/syumai/phpwasm2go/p136.Fn14981
func Fn14981(*base.Module, int32, int32) int32

//go:linkname Fn14982 github.com/syumai/phpwasm2go/p137.Fn14982
func Fn14982(*base.Module, int32)

//go:linkname Fn15094 github.com/syumai/phpwasm2go/p110.Fn15094
func Fn15094(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15156 github.com/syumai/phpwasm2go/p64.Fn15156
func Fn15156(*base.Module, int32, int32, int32)

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15534 github.com/syumai/phpwasm2go/p137.Fn15534
func Fn15534(*base.Module, int32) int32

//go:linkname Fn15543 github.com/syumai/phpwasm2go/p123.Fn15543
func Fn15543(*base.Module, int32, int32) int32

//go:linkname Fn15590 github.com/syumai/phpwasm2go/p134.Fn15590
func Fn15590(*base.Module, int32)

//go:linkname Fn15601 github.com/syumai/phpwasm2go/p137.Fn15601
func Fn15601(*base.Module, int32, int32) int32

//go:linkname Fn15603 github.com/syumai/phpwasm2go/p126.Fn15603
func Fn15603(*base.Module, int32, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15619 github.com/syumai/phpwasm2go/p137.Fn15619
func Fn15619(*base.Module, int32, int32, int32) int32

//go:linkname Fn15645 github.com/syumai/phpwasm2go/p133.Fn15645
func Fn15645(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15753 github.com/syumai/phpwasm2go/p124.Fn15753
func Fn15753(*base.Module, int32, int32, int32)

//go:linkname Fn15936 github.com/syumai/phpwasm2go/p135.Fn15936
func Fn15936(*base.Module) int32

//go:linkname Fn15938 github.com/syumai/phpwasm2go/p133.Fn15938
func Fn15938(*base.Module, int32) int32

//go:linkname Fn15940 github.com/syumai/phpwasm2go/p4.Fn15940
func Fn15940(*base.Module, int32) int32

//go:linkname Fn15942 github.com/syumai/phpwasm2go/p4.Fn15942
func Fn15942(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15943 github.com/syumai/phpwasm2go/p137.Fn15943
func Fn15943(*base.Module, int32, int32) int32

//go:linkname Fn15945 github.com/syumai/phpwasm2go/p119.Fn15945
func Fn15945(*base.Module, int32, int32) int32

//go:linkname Fn15957 github.com/syumai/phpwasm2go/p4.Fn15957
func Fn15957(*base.Module, int32, int32)

//go:linkname Fn15959 github.com/syumai/phpwasm2go/p117.Fn15959
func Fn15959(*base.Module, int32) int32

//go:linkname Fn16072 github.com/syumai/phpwasm2go/p95.Fn16072
func Fn16072(*base.Module, int32, int32) int32

//go:linkname Fn16113 github.com/syumai/phpwasm2go/p133.Fn16113
func Fn16113(*base.Module, int32, int32)

//go:linkname Fn16169 github.com/syumai/phpwasm2go/p135.Fn16169
func Fn16169(*base.Module, int32) int32

//go:linkname Fn16265 github.com/syumai/phpwasm2go/p138.Fn16265
func Fn16265(*base.Module, int32) int32

//go:linkname Fn16268 github.com/syumai/phpwasm2go/p127.Fn16268
func Fn16268(*base.Module, int32) int32

//go:linkname Fn16321 github.com/syumai/phpwasm2go/p33.Fn16321
func Fn16321(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16477 github.com/syumai/phpwasm2go/p54.Fn16477
func Fn16477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16487 github.com/syumai/phpwasm2go/p137.Fn16487
func Fn16487(*base.Module, int32) int32

//go:linkname Fn16564 github.com/syumai/phpwasm2go/p119.Fn16564
func Fn16564(*base.Module, int32, int32, int32) int32

//go:linkname Fn16565 github.com/syumai/phpwasm2go/p94.Fn16565
func Fn16565(*base.Module, int32, int32, int32) int32

//go:linkname Fn16604 github.com/syumai/phpwasm2go/p119.Fn16604
func Fn16604(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16610 github.com/syumai/phpwasm2go/p137.Fn16610
func Fn16610(*base.Module, int32)

//go:linkname Fn16616 github.com/syumai/phpwasm2go/p138.Fn16616
func Fn16616(*base.Module, int32, int32)

//go:linkname Fn16617 github.com/syumai/phpwasm2go/p137.Fn16617
func Fn16617(*base.Module, int32, int32, int32)

//go:linkname Fn16696 github.com/syumai/phpwasm2go/p104.Fn16696
func Fn16696(*base.Module, int32, int32, int32) int32

//go:linkname Fn16871 github.com/syumai/phpwasm2go/p137.Fn16871
func Fn16871(*base.Module, int32) int32

//go:linkname Fn17526 github.com/syumai/phpwasm2go/p103.Fn17526
func Fn17526(*base.Module, int32, int32, int32)

//go:linkname Fn17527 github.com/syumai/phpwasm2go/p80.Fn17527
func Fn17527(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p115.Fn17664
func Fn17664(*base.Module, int32, int32) int32

//go:linkname Fn17667 github.com/syumai/phpwasm2go/p134.Fn17667
func Fn17667(*base.Module, int32)

//go:linkname Fn18374 github.com/syumai/phpwasm2go/p131.Fn18374
func Fn18374(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18400 github.com/syumai/phpwasm2go/p129.Fn18400
func Fn18400(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18402 github.com/syumai/phpwasm2go/p54.Fn18402
func Fn18402(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18926 github.com/syumai/phpwasm2go/p124.Fn18926
func Fn18926(*base.Module, int32) int32

//go:linkname Fn19186 github.com/syumai/phpwasm2go/p107.Fn19186
func Fn19186(*base.Module, int32, int32, int32) int32

//go:linkname Fn19290 github.com/syumai/phpwasm2go/p120.Fn19290
func Fn19290(*base.Module, int32, int32) int32

//go:linkname Fn19369 github.com/syumai/phpwasm2go/p89.Fn19369
func Fn19369(*base.Module, int32, int32, int32)

//go:linkname Fn19372 github.com/syumai/phpwasm2go/p106.Fn19372
func Fn19372(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19442 github.com/syumai/phpwasm2go/p138.Fn19442
func Fn19442(*base.Module, int32, int32, int32) int32

//go:linkname Fn19569 github.com/syumai/phpwasm2go/p86.Fn19569
func Fn19569(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19665 github.com/syumai/phpwasm2go/p128.Fn19665
func Fn19665(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19666 github.com/syumai/phpwasm2go/p108.Fn19666
func Fn19666(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20273 github.com/syumai/phpwasm2go/p138.Fn20273
func Fn20273(*base.Module) int32

//go:linkname Fn20274 github.com/syumai/phpwasm2go/p134.Fn20274
func Fn20274(*base.Module, int32) int32

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p90.Fn21834
func Fn21834(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p91.Fn21835
func Fn21835(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21839 github.com/syumai/phpwasm2go/p122.Fn21839
func Fn21839(*base.Module, int32, int32)

//go:linkname Fn23438 github.com/syumai/phpwasm2go/p114.Fn23438
func Fn23438(*base.Module, int32, int32)

//go:linkname Fn23440 github.com/syumai/phpwasm2go/p135.Fn23440
func Fn23440(*base.Module, int32, int32) int32

//go:linkname Fn23442 github.com/syumai/phpwasm2go/p35.Fn23442
func Fn23442(*base.Module, int32, int32) int32

//go:linkname Fn23443 github.com/syumai/phpwasm2go/p35.Fn23443
func Fn23443(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23451 github.com/syumai/phpwasm2go/p138.Fn23451
func Fn23451(*base.Module)

//go:linkname Fn23505 github.com/syumai/phpwasm2go/p137.Fn23505
func Fn23505(*base.Module, int32, int32)

//go:linkname Fn23515 github.com/syumai/phpwasm2go/p132.Fn23515
func Fn23515(*base.Module, int32, int32) int32

//go:linkname Fn23540 github.com/syumai/phpwasm2go/p138.Fn23540
func Fn23540(*base.Module)

//go:linkname Fn23568 github.com/syumai/phpwasm2go/p99.Fn23568
func Fn23568(*base.Module, int32)

//go:linkname Fn23671 github.com/syumai/phpwasm2go/p137.Fn23671
func Fn23671(*base.Module, int32, int32, int32)

//go:linkname Fn23678 github.com/syumai/phpwasm2go/p119.Fn23678
func Fn23678(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23696 github.com/syumai/phpwasm2go/p138.Fn23696
func Fn23696(*base.Module, int32, int32, int32) int32

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23705 github.com/syumai/phpwasm2go/p110.Fn23705
func Fn23705(*base.Module, int32, int32) int32

//go:linkname Fn23706 github.com/syumai/phpwasm2go/p133.Fn23706
func Fn23706(*base.Module, int32, int32) int32

//go:linkname Fn23715 github.com/syumai/phpwasm2go/p131.Fn23715
func Fn23715(*base.Module, int32, int32, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)
