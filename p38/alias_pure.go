//go:build !arm64 && !amd64

package p38

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn162 github.com/syumai/phpwasm2go/p142.Fn162
func Fn162(*base.Module, int32)

//go:linkname Fn163 github.com/syumai/phpwasm2go/p142.Fn163
func Fn163(*base.Module, int32, int32)

//go:linkname Fn518 github.com/syumai/phpwasm2go/p90.Fn518
func Fn518(*base.Module, int32)

//go:linkname Fn727 github.com/syumai/phpwasm2go/p62.Fn727
func Fn727(*base.Module, int32)

//go:linkname Fn787 github.com/syumai/phpwasm2go/p107.Fn787
func Fn787(*base.Module, int32, int32) int32

//go:linkname Fn790 github.com/syumai/phpwasm2go/p34.Fn790
func Fn790(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn903 github.com/syumai/phpwasm2go/p141.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3257 github.com/syumai/phpwasm2go/p139.Fn3257
func Fn3257(*base.Module)

//go:linkname Fn3278 github.com/syumai/phpwasm2go/p122.Fn3278
func Fn3278(*base.Module, int32) int32

//go:linkname Fn3296 github.com/syumai/phpwasm2go/p87.Fn3296
func Fn3296(*base.Module, int32)

//go:linkname Fn3300 github.com/syumai/phpwasm2go/p126.Fn3300
func Fn3300(*base.Module, int32)

//go:linkname Fn3312 github.com/syumai/phpwasm2go/p130.Fn3312
func Fn3312(*base.Module, int32, int32)

//go:linkname Fn3323 github.com/syumai/phpwasm2go/p139.Fn3323
func Fn3323(*base.Module, int32, int32)

//go:linkname Fn3332 github.com/syumai/phpwasm2go/p139.Fn3332
func Fn3332(*base.Module, int32)

//go:linkname Fn3335 github.com/syumai/phpwasm2go/p129.Fn3335
func Fn3335(*base.Module, int32)

//go:linkname Fn3337 github.com/syumai/phpwasm2go/p104.Fn3337
func Fn3337(*base.Module, int32, int32, int32) int32

//go:linkname Fn3340 github.com/syumai/phpwasm2go/p141.Fn3340
func Fn3340(*base.Module, int32)

//go:linkname Fn3342 github.com/syumai/phpwasm2go/p87.Fn3342
func Fn3342(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3343 github.com/syumai/phpwasm2go/p72.Fn3343
func Fn3343(*base.Module, int32) int32

//go:linkname Fn3775 github.com/syumai/phpwasm2go/p143.Fn3775
func Fn3775(*base.Module, int32, int32)

//go:linkname Fn4422 github.com/syumai/phpwasm2go/p121.Fn4422
func Fn4422(*base.Module, int32)

//go:linkname Fn4523 github.com/syumai/phpwasm2go/p128.Fn4523
func Fn4523(*base.Module, int32, int32, int32)

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p123.Fn4552
func Fn4552(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4596 github.com/syumai/phpwasm2go/p109.Fn4596
func Fn4596(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4602 github.com/syumai/phpwasm2go/p142.Fn4602
func Fn4602(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4628 github.com/syumai/phpwasm2go/p134.Fn4628
func Fn4628(*base.Module, int32, int32) int32

//go:linkname Fn4683 github.com/syumai/phpwasm2go/p93.Fn4683
func Fn4683(*base.Module, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p10.Fn5044
func Fn5044(*base.Module, int32) int32

//go:linkname Fn5045 github.com/syumai/phpwasm2go/p141.Fn5045
func Fn5045(*base.Module, int32, int32) int32

//go:linkname Fn5061 github.com/syumai/phpwasm2go/p93.Fn5061
func Fn5061(*base.Module)

//go:linkname Fn5093 github.com/syumai/phpwasm2go/p116.Fn5093
func Fn5093(*base.Module, int32, int32) int32

//go:linkname Fn5176 github.com/syumai/phpwasm2go/p141.Fn5176
func Fn5176(*base.Module, int32)

//go:linkname Fn5197 github.com/syumai/phpwasm2go/p55.Fn5197
func Fn5197(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5216 github.com/syumai/phpwasm2go/p136.Fn5216
func Fn5216(*base.Module, int32, int32) int32

//go:linkname Fn5295 github.com/syumai/phpwasm2go/p138.Fn5295
func Fn5295(*base.Module, int32)

//go:linkname Fn5310 github.com/syumai/phpwasm2go/p113.Fn5310
func Fn5310(*base.Module, int32, int32, int32) int32

//go:linkname Fn5318 github.com/syumai/phpwasm2go/p116.Fn5318
func Fn5318(*base.Module, int32) int32

//go:linkname Fn5341 github.com/syumai/phpwasm2go/p140.Fn5341
func Fn5341(*base.Module, int32, int32) int32

//go:linkname Fn5348 github.com/syumai/phpwasm2go/p142.Fn5348
func Fn5348(*base.Module, int32, int32) int32

//go:linkname Fn5350 github.com/syumai/phpwasm2go/p130.Fn5350
func Fn5350(*base.Module, int32, int32) int32

//go:linkname Fn5351 github.com/syumai/phpwasm2go/p31.Fn5351
func Fn5351(*base.Module, int32, int32)

//go:linkname Fn5352 github.com/syumai/phpwasm2go/p31.Fn5352
func Fn5352(*base.Module, int32, int32)

//go:linkname Fn5361 github.com/syumai/phpwasm2go/p142.Fn5361
func Fn5361(*base.Module, int32) int32

//go:linkname Fn6060 github.com/syumai/phpwasm2go/p87.Fn6060
func Fn6060(*base.Module)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12666 github.com/syumai/phpwasm2go/p18.Fn12666
func Fn12666(*base.Module, int32, int32, int32)

//go:linkname Fn12705 github.com/syumai/phpwasm2go/p65.Fn12705
func Fn12705(*base.Module, int32, int32) int32

//go:linkname Fn13033 github.com/syumai/phpwasm2go/p130.Fn13033
func Fn13033(*base.Module, int32, int32) int32

//go:linkname Fn13035 github.com/syumai/phpwasm2go/p133.Fn13035
func Fn13035(*base.Module, int32) int64

//go:linkname Fn13600 github.com/syumai/phpwasm2go/p139.Fn13600
func Fn13600(*base.Module, int32, int32) int32

//go:linkname Fn13712 github.com/syumai/phpwasm2go/p113.Fn13712
func Fn13712(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13714 github.com/syumai/phpwasm2go/p130.Fn13714
func Fn13714(*base.Module, int32)

//go:linkname Fn13715 github.com/syumai/phpwasm2go/p140.Fn13715
func Fn13715(*base.Module, int32, int32) int32

//go:linkname Fn13716 github.com/syumai/phpwasm2go/p140.Fn13716
func Fn13716(*base.Module, int32, int32) int32

//go:linkname Fn13718 github.com/syumai/phpwasm2go/p130.Fn13718
func Fn13718(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13719 github.com/syumai/phpwasm2go/p119.Fn13719
func Fn13719(*base.Module, int32, int32, int32) int32

//go:linkname Fn13721 github.com/syumai/phpwasm2go/p129.Fn13721
func Fn13721(*base.Module, int32, int32) int32

//go:linkname Fn13722 github.com/syumai/phpwasm2go/p139.Fn13722
func Fn13722(*base.Module, int32, int32) int32

//go:linkname Fn14746 github.com/syumai/phpwasm2go/p103.Fn14746
func Fn14746(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14747 github.com/syumai/phpwasm2go/p138.Fn14747
func Fn14747(*base.Module, int32, int32, int32) int32

//go:linkname Fn14748 github.com/syumai/phpwasm2go/p138.Fn14748
func Fn14748(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14749 github.com/syumai/phpwasm2go/p101.Fn14749
func Fn14749(*base.Module, int32, int64)

//go:linkname Fn14752 github.com/syumai/phpwasm2go/p138.Fn14752
func Fn14752(*base.Module, int32, int32) int32

//go:linkname Fn14794 github.com/syumai/phpwasm2go/p82.Fn14794
func Fn14794(*base.Module, int32, int32, int32) int32

//go:linkname Fn14907 github.com/syumai/phpwasm2go/p44.Fn14907
func Fn14907(*base.Module, int32, int32, int32) int32

//go:linkname Fn14908 github.com/syumai/phpwasm2go/p139.Fn14908
func Fn14908(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p143.Fn14910
func Fn14910(*base.Module, int32, int32)

//go:linkname Fn14913 github.com/syumai/phpwasm2go/p125.Fn14913
func Fn14913(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14923 github.com/syumai/phpwasm2go/p128.Fn14923
func Fn14923(*base.Module, int32, int32)

//go:linkname Fn14925 github.com/syumai/phpwasm2go/p133.Fn14925
func Fn14925(*base.Module, int32, int32) int32

//go:linkname Fn14942 github.com/syumai/phpwasm2go/p135.Fn14942
func Fn14942(*base.Module, int32, int32, int32) int32

//go:linkname Fn14955 github.com/syumai/phpwasm2go/p140.Fn14955
func Fn14955(*base.Module, int32, int32, int32) int32

//go:linkname Fn14960 github.com/syumai/phpwasm2go/p138.Fn14960
func Fn14960(*base.Module, int32, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p130.Fn14966
func Fn14966(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14967 github.com/syumai/phpwasm2go/p110.Fn14967
func Fn14967(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14973 github.com/syumai/phpwasm2go/p133.Fn14973
func Fn14973(*base.Module, int32, int32, int32) int32

//go:linkname Fn14981 github.com/syumai/phpwasm2go/p135.Fn14981
func Fn14981(*base.Module, int32, int32, int32) int32

//go:linkname Fn14982 github.com/syumai/phpwasm2go/p131.Fn14982
func Fn14982(*base.Module, int32, int32) int32

//go:linkname Fn14983 github.com/syumai/phpwasm2go/p140.Fn14983
func Fn14983(*base.Module, int32, int32) int32

//go:linkname Fn14984 github.com/syumai/phpwasm2go/p138.Fn14984
func Fn14984(*base.Module, int32, int32) int32

//go:linkname Fn14989 github.com/syumai/phpwasm2go/p136.Fn14989
func Fn14989(*base.Module, int32, int32, int32) int32

//go:linkname Fn15002 github.com/syumai/phpwasm2go/p133.Fn15002
func Fn15002(*base.Module, int32, int32) int32

//go:linkname Fn15012 github.com/syumai/phpwasm2go/p135.Fn15012
func Fn15012(*base.Module, int32, int32, int32) int32

//go:linkname Fn15052 github.com/syumai/phpwasm2go/p117.Fn15052
func Fn15052(*base.Module, int32)

//go:linkname Fn15063 github.com/syumai/phpwasm2go/p63.Fn15063
func Fn15063(*base.Module, int32, int32, int32) int32

//go:linkname Fn15174 github.com/syumai/phpwasm2go/p132.Fn15174
func Fn15174(*base.Module, int32, int32, int32) int32

//go:linkname Fn15175 github.com/syumai/phpwasm2go/p58.Fn15175
func Fn15175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15176 github.com/syumai/phpwasm2go/p103.Fn15176
func Fn15176(*base.Module, int32)

//go:linkname Fn15178 github.com/syumai/phpwasm2go/p102.Fn15178
func Fn15178(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15402 github.com/syumai/phpwasm2go/p104.Fn15402
func Fn15402(*base.Module, int32)

//go:linkname Fn15403 github.com/syumai/phpwasm2go/p132.Fn15403
func Fn15403(*base.Module, int32)

//go:linkname Fn15404 github.com/syumai/phpwasm2go/p140.Fn15404
func Fn15404(*base.Module, int32, int32) int32

//go:linkname Fn15685 github.com/syumai/phpwasm2go/p110.Fn15685
func Fn15685(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15686 github.com/syumai/phpwasm2go/p114.Fn15686
func Fn15686(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15752 github.com/syumai/phpwasm2go/p140.Fn15752
func Fn15752(*base.Module, int32, int32) int32

//go:linkname Fn15760 github.com/syumai/phpwasm2go/p108.Fn15760
func Fn15760(*base.Module, int32, int32) int32

//go:linkname Fn15761 github.com/syumai/phpwasm2go/p113.Fn15761
func Fn15761(*base.Module, int32, int32) int32

//go:linkname Fn15762 github.com/syumai/phpwasm2go/p130.Fn15762
func Fn15762(*base.Module, int32)

//go:linkname Fn15774 github.com/syumai/phpwasm2go/p65.Fn15774
func Fn15774(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16105 github.com/syumai/phpwasm2go/p142.Fn16105
func Fn16105(*base.Module, int32, int32) int32

//go:linkname Fn16107 github.com/syumai/phpwasm2go/p140.Fn16107
func Fn16107(*base.Module, int32, int32) int32

//go:linkname Fn16109 github.com/syumai/phpwasm2go/p136.Fn16109
func Fn16109(*base.Module, int32, int32) int32

//go:linkname Fn16111 github.com/syumai/phpwasm2go/p143.Fn16111
func Fn16111(*base.Module, int32, int32, int32) int32

//go:linkname Fn16112 github.com/syumai/phpwasm2go/p143.Fn16112
func Fn16112(*base.Module, int32, int32) int32

//go:linkname Fn16113 github.com/syumai/phpwasm2go/p143.Fn16113
func Fn16113(*base.Module, int32) int32

//go:linkname Fn16344 github.com/syumai/phpwasm2go/p135.Fn16344
func Fn16344(*base.Module, int32, int32, int32) int32

//go:linkname Fn16345 github.com/syumai/phpwasm2go/p129.Fn16345
func Fn16345(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16346 github.com/syumai/phpwasm2go/p139.Fn16346
func Fn16346(*base.Module, int32, int32, int32) int32

//go:linkname Fn16349 github.com/syumai/phpwasm2go/p90.Fn16349
func Fn16349(*base.Module, int32, int32, int32) int32

//go:linkname Fn16350 github.com/syumai/phpwasm2go/p141.Fn16350
func Fn16350(*base.Module, int32) int32

//go:linkname Fn16351 github.com/syumai/phpwasm2go/p142.Fn16351
func Fn16351(*base.Module, int32) int32

//go:linkname Fn16522 github.com/syumai/phpwasm2go/p143.Fn16522
func Fn16522(*base.Module)

//go:linkname Fn16523 github.com/syumai/phpwasm2go/p133.Fn16523
func Fn16523(*base.Module, int32, int32) int32

//go:linkname Fn16530 github.com/syumai/phpwasm2go/p141.Fn16530
func Fn16530(*base.Module, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/phpwasm2go/p141.Fn16531
func Fn16531(*base.Module, int32)

//go:linkname Fn16564 github.com/syumai/phpwasm2go/p7.Fn16564
func Fn16564(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16591 github.com/syumai/phpwasm2go/p7.Fn16591
func Fn16591(*base.Module, int32, int32, int32)

//go:linkname Fn16707 github.com/syumai/phpwasm2go/p22.Fn16707
func Fn16707(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16708 github.com/syumai/phpwasm2go/p78.Fn16708
func Fn16708(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p130.Fn17149
func Fn17149(*base.Module, int32, int32, int32) int32

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17198 github.com/syumai/phpwasm2go/p143.Fn17198
func Fn17198(*base.Module, int32, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p129.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17203 github.com/syumai/phpwasm2go/p136.Fn17203
func Fn17203(*base.Module, int32, int32) int32

//go:linkname Fn17204 github.com/syumai/phpwasm2go/p142.Fn17204
func Fn17204(*base.Module, int32, int32, int32) int32

//go:linkname Fn17228 github.com/syumai/phpwasm2go/p137.Fn17228
func Fn17228(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17342 github.com/syumai/phpwasm2go/p141.Fn17342
func Fn17342(*base.Module, int32, int32) int32

//go:linkname Fn17523 github.com/syumai/phpwasm2go/p138.Fn17523
func Fn17523(*base.Module, int32) int32

//go:linkname Fn17528 github.com/syumai/phpwasm2go/p141.Fn17528
func Fn17528(*base.Module, int32, int32) int32

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn17606 github.com/syumai/phpwasm2go/p136.Fn17606
func Fn17606(*base.Module, int32, int32) int32

//go:linkname Fn17613 github.com/syumai/phpwasm2go/p82.Fn17613
func Fn17613(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17614 github.com/syumai/phpwasm2go/p140.Fn17614
func Fn17614(*base.Module, int32, int32) int32

//go:linkname Fn17654 github.com/syumai/phpwasm2go/p105.Fn17654
func Fn17654(*base.Module, int32, int32, int32) int32

//go:linkname Fn17655 github.com/syumai/phpwasm2go/p123.Fn17655
func Fn17655(*base.Module, int32, int32) int32

//go:linkname Fn17657 github.com/syumai/phpwasm2go/p98.Fn17657
func Fn17657(*base.Module, int32, int32) int32

//go:linkname Fn17664 github.com/syumai/phpwasm2go/p126.Fn17664
func Fn17664(*base.Module, int32) int32

//go:linkname Fn17669 github.com/syumai/phpwasm2go/p103.Fn17669
func Fn17669(*base.Module, int32) int32

//go:linkname Fn17673 github.com/syumai/phpwasm2go/p143.Fn17673
func Fn17673(*base.Module, int32) int32

//go:linkname Fn17674 github.com/syumai/phpwasm2go/p142.Fn17674
func Fn17674(*base.Module, int32, int32) int32

//go:linkname Fn17675 github.com/syumai/phpwasm2go/p143.Fn17675
func Fn17675(*base.Module, int32, int32) int32

//go:linkname Fn17714 github.com/syumai/phpwasm2go/p15.Fn17714
func Fn17714(*base.Module, int32)

//go:linkname Fn17753 github.com/syumai/phpwasm2go/p109.Fn17753
func Fn17753(*base.Module, int32, int32, int32) int32

//go:linkname Fn17754 github.com/syumai/phpwasm2go/p139.Fn17754
func Fn17754(*base.Module, int32) int32

//go:linkname Fn17757 github.com/syumai/phpwasm2go/p140.Fn17757
func Fn17757(*base.Module, int32, int32) int32

//go:linkname Fn17897 github.com/syumai/phpwasm2go/p129.Fn17897
func Fn17897(*base.Module, int32, int32) int32

//go:linkname Fn18058 github.com/syumai/phpwasm2go/p142.Fn18058
func Fn18058(*base.Module, int32) int32

//go:linkname Fn18137 github.com/syumai/phpwasm2go/p139.Fn18137
func Fn18137(*base.Module, int32) int32

//go:linkname Fn18426 github.com/syumai/phpwasm2go/p136.Fn18426
func Fn18426(*base.Module, int32, int32) int32

//go:linkname Fn18478 github.com/syumai/phpwasm2go/p90.Fn18478
func Fn18478(*base.Module, int32, int32)

//go:linkname Fn18652 github.com/syumai/phpwasm2go/p113.Fn18652
func Fn18652(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18891 github.com/syumai/phpwasm2go/p112.Fn18891
func Fn18891(*base.Module, int32, int32, int32) int32

//go:linkname Fn18900 github.com/syumai/phpwasm2go/p137.Fn18900
func Fn18900(*base.Module, int32, int32, int32)

//go:linkname Fn18961 github.com/syumai/phpwasm2go/p143.Fn18961
func Fn18961(*base.Module, int32) int32

//go:linkname Fn18962 github.com/syumai/phpwasm2go/p85.Fn18962
func Fn18962(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18963 github.com/syumai/phpwasm2go/p129.Fn18963
func Fn18963(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18965 github.com/syumai/phpwasm2go/p128.Fn18965
func Fn18965(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18967 github.com/syumai/phpwasm2go/p125.Fn18967
func Fn18967(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19001 github.com/syumai/phpwasm2go/p63.Fn19001
func Fn19001(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19002 github.com/syumai/phpwasm2go/p75.Fn19002
func Fn19002(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19003 github.com/syumai/phpwasm2go/p113.Fn19003
func Fn19003(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19007 github.com/syumai/phpwasm2go/p78.Fn19007
func Fn19007(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19008 github.com/syumai/phpwasm2go/p33.Fn19008
func Fn19008(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19009 github.com/syumai/phpwasm2go/p101.Fn19009
func Fn19009(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19010 github.com/syumai/phpwasm2go/p127.Fn19010
func Fn19010(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19986 github.com/syumai/phpwasm2go/p50.Fn19986
func Fn19986(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19997 github.com/syumai/phpwasm2go/p143.Fn19997
func Fn19997(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19999 github.com/syumai/phpwasm2go/p137.Fn19999
func Fn19999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20023 github.com/syumai/phpwasm2go/p113.Fn20023
func Fn20023(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20026 github.com/syumai/phpwasm2go/p120.Fn20026
func Fn20026(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn20030 github.com/syumai/phpwasm2go/p130.Fn20030
func Fn20030(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20031 github.com/syumai/phpwasm2go/p65.Fn20031
func Fn20031(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24413 github.com/syumai/phpwasm2go/p132.Fn24413
func Fn24413(*base.Module, int32, int32) int32

//go:linkname Fn24415 github.com/syumai/phpwasm2go/p104.Fn24415
func Fn24415(*base.Module, int64, int32) int32

//go:linkname Fn24416 github.com/syumai/phpwasm2go/p140.Fn24416
func Fn24416(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24439 github.com/syumai/phpwasm2go/p142.Fn24439
func Fn24439(*base.Module, int32) int32

//go:linkname Fn24520 github.com/syumai/phpwasm2go/p141.Fn24520
func Fn24520(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p138.Fn24546
func Fn24546(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24731 github.com/syumai/phpwasm2go/p137.Fn24731
func Fn24731(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn24862 github.com/syumai/phpwasm2go/p132.Fn24862
func Fn24862(*base.Module, int32, int32, int32) int32
