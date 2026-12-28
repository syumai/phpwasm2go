//go:build !amd64 && (!arm64 || go1.27)

package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn266 github.com/syumai/phpwasm2go/p41.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p112.Fn268
func Fn268(*base.Module, int32) int32

//go:linkname Fn282 github.com/syumai/phpwasm2go/p116.Fn282
func Fn282(*base.Module, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p97.Fn284
func Fn284(*base.Module, int32, int32, int32)

//go:linkname Fn434 github.com/syumai/phpwasm2go/p138.Fn434
func Fn434(*base.Module, int32)

//go:linkname Fn594 github.com/syumai/phpwasm2go/p135.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn602 github.com/syumai/phpwasm2go/p128.Fn602
func Fn602(*base.Module, int32, int32, int32) int32

//go:linkname Fn605 github.com/syumai/phpwasm2go/p89.Fn605
func Fn605(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn610 github.com/syumai/phpwasm2go/p132.Fn610
func Fn610(*base.Module, int32, int32) int32

//go:linkname Fn621 github.com/syumai/phpwasm2go/p87.Fn621
func Fn621(*base.Module, int32)

//go:linkname Fn781 github.com/syumai/phpwasm2go/p137.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p132.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p132.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p55.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p93.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4471 github.com/syumai/phpwasm2go/p134.Fn4471
func Fn4471(*base.Module, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p136.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4536 github.com/syumai/phpwasm2go/p138.Fn4536
func Fn4536(*base.Module, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p126.Fn4559
func Fn4559(*base.Module, int32) int32

//go:linkname Fn4587 github.com/syumai/phpwasm2go/p107.Fn4587
func Fn4587(*base.Module, int32, int32, int32) int32

//go:linkname Fn4599 github.com/syumai/phpwasm2go/p90.Fn4599
func Fn4599(*base.Module, int32, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p85.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4698 github.com/syumai/phpwasm2go/p131.Fn4698
func Fn4698(*base.Module, int32)

//go:linkname Fn4704 github.com/syumai/phpwasm2go/p80.Fn4704
func Fn4704(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4723 github.com/syumai/phpwasm2go/p114.Fn4723
func Fn4723(*base.Module, int32) int32

//go:linkname Fn4737 github.com/syumai/phpwasm2go/p123.Fn4737
func Fn4737(*base.Module, int32) int32

//go:linkname Fn4747 github.com/syumai/phpwasm2go/p132.Fn4747
func Fn4747(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4781 github.com/syumai/phpwasm2go/p119.Fn4781
func Fn4781(*base.Module, int32, int32) int32

//go:linkname Fn4819 github.com/syumai/phpwasm2go/p115.Fn4819
func Fn4819(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4820 github.com/syumai/phpwasm2go/p126.Fn4820
func Fn4820(*base.Module, int32) int32

//go:linkname Fn4828 github.com/syumai/phpwasm2go/p130.Fn4828
func Fn4828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4829 github.com/syumai/phpwasm2go/p129.Fn4829
func Fn4829(*base.Module) int32

//go:linkname Fn4830 github.com/syumai/phpwasm2go/p125.Fn4830
func Fn4830(*base.Module, int32) int32

//go:linkname Fn4837 github.com/syumai/phpwasm2go/p49.Fn4837
func Fn4837(*base.Module, int32)

//go:linkname Fn4842 github.com/syumai/phpwasm2go/p75.Fn4842
func Fn4842(*base.Module, int32, int32) int32

//go:linkname Fn4844 github.com/syumai/phpwasm2go/p138.Fn4844
func Fn4844(*base.Module, int32, int32, int32) int32

//go:linkname Fn4845 github.com/syumai/phpwasm2go/p108.Fn4845
func Fn4845(*base.Module, int32, int32, int32) int32

//go:linkname Fn4846 github.com/syumai/phpwasm2go/p137.Fn4846
func Fn4846(*base.Module, int32) int32

//go:linkname Fn4850 github.com/syumai/phpwasm2go/p138.Fn4850
func Fn4850(*base.Module, int32, int32, int32) int32

//go:linkname Fn4863 github.com/syumai/phpwasm2go/p135.Fn4863
func Fn4863(*base.Module, int32) int32

//go:linkname Fn4865 github.com/syumai/phpwasm2go/p130.Fn4865
func Fn4865(*base.Module, int32)

//go:linkname Fn4866 github.com/syumai/phpwasm2go/p26.Fn4866
func Fn4866(*base.Module, int32, int32)

//go:linkname Fn4876 github.com/syumai/phpwasm2go/p137.Fn4876
func Fn4876(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4877 github.com/syumai/phpwasm2go/p137.Fn4877
func Fn4877(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4878 github.com/syumai/phpwasm2go/p114.Fn4878
func Fn4878(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p130.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4890 github.com/syumai/phpwasm2go/p137.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4891 github.com/syumai/phpwasm2go/p121.Fn4891
func Fn4891(*base.Module, int32, int32, int32)

//go:linkname Fn4902 github.com/syumai/phpwasm2go/p83.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/phpwasm2go/p81.Fn4903
func Fn4903(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4914 github.com/syumai/phpwasm2go/p123.Fn4914
func Fn4914(*base.Module, int32) int32

//go:linkname Fn4934 github.com/syumai/phpwasm2go/p124.Fn4934
func Fn4934(*base.Module, int32, int32, int32)

//go:linkname Fn4944 github.com/syumai/phpwasm2go/p110.Fn4944
func Fn4944(*base.Module, int32, int32, int32)

//go:linkname Fn4946 github.com/syumai/phpwasm2go/p138.Fn4946
func Fn4946(*base.Module, int32) int32

//go:linkname Fn4947 github.com/syumai/phpwasm2go/p127.Fn4947
func Fn4947(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4951 github.com/syumai/phpwasm2go/p129.Fn4951
func Fn4951(*base.Module, int32, int32)

//go:linkname Fn4953 github.com/syumai/phpwasm2go/p134.Fn4953
func Fn4953(*base.Module, int32, int32)

//go:linkname Fn4954 github.com/syumai/phpwasm2go/p108.Fn4954
func Fn4954(*base.Module, int32, int32, int32)

//go:linkname Fn4955 github.com/syumai/phpwasm2go/p106.Fn4955
func Fn4955(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4956 github.com/syumai/phpwasm2go/p99.Fn4956
func Fn4956(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4957 github.com/syumai/phpwasm2go/p128.Fn4957
func Fn4957(*base.Module, int32) int32

//go:linkname Fn4960 github.com/syumai/phpwasm2go/p77.Fn4960
func Fn4960(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4961 github.com/syumai/phpwasm2go/p113.Fn4961
func Fn4961(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4963 github.com/syumai/phpwasm2go/p134.Fn4963
func Fn4963(*base.Module, int32, int32, int32) int32

//go:linkname Fn4964 github.com/syumai/phpwasm2go/p132.Fn4964
func Fn4964(*base.Module, int32, int32, int32) int32

//go:linkname Fn4965 github.com/syumai/phpwasm2go/p105.Fn4965
func Fn4965(*base.Module, int32, int32, int32)

//go:linkname Fn4967 github.com/syumai/phpwasm2go/p108.Fn4967
func Fn4967(*base.Module, int32, int32) int32

//go:linkname Fn4968 github.com/syumai/phpwasm2go/p79.Fn4968
func Fn4968(*base.Module, int32, int32) int32

//go:linkname Fn4972 github.com/syumai/phpwasm2go/p136.Fn4972
func Fn4972(*base.Module, int32) int32

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p137.Fn4980
func Fn4980(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5073 github.com/syumai/phpwasm2go/p135.Fn5073
func Fn5073(*base.Module, int32, int32) int32

//go:linkname Fn5074 github.com/syumai/phpwasm2go/p134.Fn5074
func Fn5074(*base.Module, int32) int32

//go:linkname Fn5155 github.com/syumai/phpwasm2go/p116.Fn5155
func Fn5155(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5163 github.com/syumai/phpwasm2go/p116.Fn5163
func Fn5163(*base.Module, int32, int32, int32)

//go:linkname Fn5198 github.com/syumai/phpwasm2go/p130.Fn5198
func Fn5198(*base.Module, int32, int32) int32

//go:linkname Fn5200 github.com/syumai/phpwasm2go/p121.Fn5200
func Fn5200(*base.Module, int32)

//go:linkname Fn5213 github.com/syumai/phpwasm2go/p37.Fn5213
func Fn5213(*base.Module, int32) int32

//go:linkname Fn5217 github.com/syumai/phpwasm2go/p49.Fn5217
func Fn5217(*base.Module, int32, int32, int32) int32

//go:linkname Fn5280 github.com/syumai/phpwasm2go/p131.Fn5280
func Fn5280(*base.Module, int32, int32)

//go:linkname Fn5288 github.com/syumai/phpwasm2go/p138.Fn5288
func Fn5288(*base.Module, int32, int32, int32) int32

//go:linkname Fn5293 github.com/syumai/phpwasm2go/p134.Fn5293
func Fn5293(*base.Module, int32)

//go:linkname Fn5337 github.com/syumai/phpwasm2go/p138.Fn5337
func Fn5337(*base.Module, int32, int32) int32

//go:linkname Fn5391 github.com/syumai/phpwasm2go/p133.Fn5391
func Fn5391(*base.Module, int32)

//go:linkname Fn5443 github.com/syumai/phpwasm2go/p46.Fn5443
func Fn5443(*base.Module, int32)

//go:linkname Fn5445 github.com/syumai/phpwasm2go/p102.Fn5445
func Fn5445(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5448 github.com/syumai/phpwasm2go/p46.Fn5448
func Fn5448(*base.Module, int32)

//go:linkname Fn5450 github.com/syumai/phpwasm2go/p46.Fn5450
func Fn5450(*base.Module, int32)

//go:linkname Fn5452 github.com/syumai/phpwasm2go/p138.Fn5452
func Fn5452(*base.Module, int32, int32) int32

//go:linkname Fn5462 github.com/syumai/phpwasm2go/p104.Fn5462
func Fn5462(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5475 github.com/syumai/phpwasm2go/p134.Fn5475
func Fn5475(*base.Module, int32, int32) int32

//go:linkname Fn5478 github.com/syumai/phpwasm2go/p134.Fn5478
func Fn5478(*base.Module, int32, int32) int32

//go:linkname Fn5482 github.com/syumai/phpwasm2go/p121.Fn5482
func Fn5482(*base.Module, int32)

//go:linkname Fn5490 github.com/syumai/phpwasm2go/p45.Fn5490
func Fn5490(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5496 github.com/syumai/phpwasm2go/p138.Fn5496
func Fn5496(*base.Module, int32, int32, int32) int32

//go:linkname Fn5504 github.com/syumai/phpwasm2go/p86.Fn5504
func Fn5504(*base.Module, int32, int32, int32) int32

//go:linkname Fn5509 github.com/syumai/phpwasm2go/p109.Fn5509
func Fn5509(*base.Module, int32, int32, int32) int32

//go:linkname Fn5521 github.com/syumai/phpwasm2go/p122.Fn5521
func Fn5521(*base.Module, int32, int32)

//go:linkname Fn5527 github.com/syumai/phpwasm2go/p136.Fn5527
func Fn5527(*base.Module, int32, int32) int32

//go:linkname Fn5532 github.com/syumai/phpwasm2go/p99.Fn5532
func Fn5532(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p125.Fn5534
func Fn5534(*base.Module, int32)

//go:linkname Fn5549 github.com/syumai/phpwasm2go/p131.Fn5549
func Fn5549(*base.Module, int32)

//go:linkname Fn5556 github.com/syumai/phpwasm2go/p137.Fn5556
func Fn5556(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5567 github.com/syumai/phpwasm2go/p136.Fn5567
func Fn5567(*base.Module, int32)

//go:linkname Fn5568 github.com/syumai/phpwasm2go/p136.Fn5568
func Fn5568(*base.Module, int32, int32)

//go:linkname Fn5570 github.com/syumai/phpwasm2go/p115.Fn5570
func Fn5570(*base.Module, int32)

//go:linkname Fn5571 github.com/syumai/phpwasm2go/p117.Fn5571
func Fn5571(*base.Module, int32)

//go:linkname Fn5574 github.com/syumai/phpwasm2go/p82.Fn5574
func Fn5574(*base.Module, int32, int32)

//go:linkname Fn5589 github.com/syumai/phpwasm2go/p123.Fn5589
func Fn5589(*base.Module, int32, int32, int32) int32

//go:linkname Fn5592 github.com/syumai/phpwasm2go/p133.Fn5592
func Fn5592(*base.Module, int32) int32

//go:linkname Fn5594 github.com/syumai/phpwasm2go/p111.Fn5594
func Fn5594(*base.Module, int32, int32) int32

//go:linkname Fn5619 github.com/syumai/phpwasm2go/p137.Fn5619
func Fn5619(*base.Module, int32)

//go:linkname Fn5649 github.com/syumai/phpwasm2go/p138.Fn5649
func Fn5649(*base.Module, int32) int32

//go:linkname Fn5650 github.com/syumai/phpwasm2go/p138.Fn5650
func Fn5650(*base.Module, int32) int32

//go:linkname Fn5655 github.com/syumai/phpwasm2go/p106.Fn5655
func Fn5655(*base.Module, int32)

//go:linkname Fn5705 github.com/syumai/phpwasm2go/p120.Fn5705
func Fn5705(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5706 github.com/syumai/phpwasm2go/p98.Fn5706
func Fn5706(*base.Module, int32, int32)

//go:linkname Fn5709 github.com/syumai/phpwasm2go/p122.Fn5709
func Fn5709(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5711 github.com/syumai/phpwasm2go/p119.Fn5711
func Fn5711(*base.Module, int32, int32, int32) int32

//go:linkname Fn5712 github.com/syumai/phpwasm2go/p136.Fn5712
func Fn5712(*base.Module, int32)

//go:linkname Fn5714 github.com/syumai/phpwasm2go/p56.Fn5714
func Fn5714(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6058 github.com/syumai/phpwasm2go/p84.Fn6058
func Fn6058(*base.Module)

//go:linkname Fn6061 github.com/syumai/phpwasm2go/p129.Fn6061
func Fn6061(*base.Module, int32)

//go:linkname Fn6063 github.com/syumai/phpwasm2go/p136.Fn6063
func Fn6063(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6066 github.com/syumai/phpwasm2go/p128.Fn6066
func Fn6066(*base.Module, int32, int32, int32)

//go:linkname Fn6068 github.com/syumai/phpwasm2go/p118.Fn6068
func Fn6068(*base.Module, int32) int32

//go:linkname Fn6071 github.com/syumai/phpwasm2go/p98.Fn6071
func Fn6071(*base.Module, int32)

//go:linkname Fn6080 github.com/syumai/phpwasm2go/p131.Fn6080
func Fn6080(*base.Module, int32)

//go:linkname Fn6082 github.com/syumai/phpwasm2go/p9.Fn6082
func Fn6082(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6092 github.com/syumai/phpwasm2go/p80.Fn6092
func Fn6092(*base.Module, int32)

//go:linkname Fn6093 github.com/syumai/phpwasm2go/p135.Fn6093
func Fn6093(*base.Module) int32

//go:linkname Fn6103 github.com/syumai/phpwasm2go/p96.Fn6103
func Fn6103(*base.Module, int32, int32) int32

//go:linkname Fn6125 github.com/syumai/phpwasm2go/p30.Fn6125
func Fn6125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6160 github.com/syumai/phpwasm2go/p9.Fn6160
func Fn6160(*base.Module, int32) int32

//go:linkname Fn6172 github.com/syumai/phpwasm2go/p68.Fn6172
func Fn6172(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6179 github.com/syumai/phpwasm2go/p107.Fn6179
func Fn6179(*base.Module, int32, int32, int32)

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15495 github.com/syumai/phpwasm2go/p136.Fn15495
func Fn15495(*base.Module, int32)

//go:linkname Fn15534 github.com/syumai/phpwasm2go/p137.Fn15534
func Fn15534(*base.Module, int32) int32

//go:linkname Fn15588 github.com/syumai/phpwasm2go/p79.Fn15588
func Fn15588(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15641 github.com/syumai/phpwasm2go/p132.Fn15641
func Fn15641(*base.Module, int32, int32, int32)

//go:linkname Fn15757 github.com/syumai/phpwasm2go/p137.Fn15757
func Fn15757(*base.Module, int32, int32) int32

//go:linkname Fn16017 github.com/syumai/phpwasm2go/p138.Fn16017
func Fn16017(*base.Module, int32, int32, int32) int32

//go:linkname Fn16072 github.com/syumai/phpwasm2go/p95.Fn16072
func Fn16072(*base.Module, int32, int32) int32

//go:linkname Fn16079 github.com/syumai/phpwasm2go/p123.Fn16079
func Fn16079(*base.Module, int32) int32

//go:linkname Fn16088 github.com/syumai/phpwasm2go/p138.Fn16088
func Fn16088(*base.Module, int32) int32

//go:linkname Fn16089 github.com/syumai/phpwasm2go/p138.Fn16089
func Fn16089(*base.Module, int32, int32) int32

//go:linkname Fn16090 github.com/syumai/phpwasm2go/p138.Fn16090
func Fn16090(*base.Module, int32, int32) int32

//go:linkname Fn16129 github.com/syumai/phpwasm2go/p14.Fn16129
func Fn16129(*base.Module, int32)

//go:linkname Fn16257 github.com/syumai/phpwasm2go/p76.Fn16257
func Fn16257(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16473 github.com/syumai/phpwasm2go/p137.Fn16473
func Fn16473(*base.Module, int32) int32

//go:linkname Fn16521 github.com/syumai/phpwasm2go/p135.Fn16521
func Fn16521(*base.Module, int32, int32)

//go:linkname Fn16825 github.com/syumai/phpwasm2go/p123.Fn16825
func Fn16825(*base.Module, int32, int32, int32) int32

//go:linkname Fn18373 github.com/syumai/phpwasm2go/p94.Fn18373
func Fn18373(*base.Module, int32, int32, int32) int32

//go:linkname Fn18374 github.com/syumai/phpwasm2go/p131.Fn18374
func Fn18374(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18375 github.com/syumai/phpwasm2go/p62.Fn18375
func Fn18375(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18378 github.com/syumai/phpwasm2go/p74.Fn18378
func Fn18378(*base.Module, int32, int32, int32)

//go:linkname Fn18379 github.com/syumai/phpwasm2go/p89.Fn18379
func Fn18379(*base.Module, int32, int32) int32

//go:linkname Fn18393 github.com/syumai/phpwasm2go/p63.Fn18393
func Fn18393(*base.Module, int32, int32, int32) int32

//go:linkname Fn18402 github.com/syumai/phpwasm2go/p54.Fn18402
func Fn18402(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21357 github.com/syumai/phpwasm2go/p133.Fn21357
func Fn21357(*base.Module, int32, int32)

//go:linkname Fn21377 github.com/syumai/phpwasm2go/p12.Fn21377
func Fn21377(*base.Module, int32, int64) int32

//go:linkname Fn21515 github.com/syumai/phpwasm2go/p62.Fn21515
func Fn21515(*base.Module, int32, int32) int32

//go:linkname Fn21517 github.com/syumai/phpwasm2go/p128.Fn21517
func Fn21517(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21519 github.com/syumai/phpwasm2go/p108.Fn21519
func Fn21519(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21529 github.com/syumai/phpwasm2go/p132.Fn21529
func Fn21529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21533 github.com/syumai/phpwasm2go/p70.Fn21533
func Fn21533(*base.Module, int32, int32, int32)

//go:linkname Fn21550 github.com/syumai/phpwasm2go/p84.Fn21550
func Fn21550(*base.Module, int32, int32) int32

//go:linkname Fn21759 github.com/syumai/phpwasm2go/p10.Fn21759
func Fn21759(*base.Module, int32, int32, int32)

//go:linkname Fn21876 github.com/syumai/phpwasm2go/p9.Fn21876
func Fn21876(*base.Module, int32, int32, int32) int32

//go:linkname Fn21927 github.com/syumai/phpwasm2go/p119.Fn21927
func Fn21927(*base.Module, int32, int32, int32)

//go:linkname Fn21965 github.com/syumai/phpwasm2go/p37.Fn21965
func Fn21965(*base.Module, int32, int32, int32) int32

//go:linkname Fn21991 github.com/syumai/phpwasm2go/p132.Fn21991
func Fn21991(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22024 github.com/syumai/phpwasm2go/p105.Fn22024
func Fn22024(*base.Module, int32, int32, int32) int32

//go:linkname Fn22028 github.com/syumai/phpwasm2go/p94.Fn22028
func Fn22028(*base.Module, int32) int32

//go:linkname Fn22113 github.com/syumai/phpwasm2go/p105.Fn22113
func Fn22113(*base.Module, int32, int32) int32

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)

//go:linkname Fn23972 github.com/syumai/phpwasm2go/p133.Fn23972
func Fn23972(*base.Module, int32, int32, int32, int64) int32
