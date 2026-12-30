//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn199 github.com/syumai/phpwasm2go/p140.Fn199
func Fn199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn212 github.com/syumai/phpwasm2go/p142.Fn212
func Fn212(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn307 github.com/syumai/phpwasm2go/p32.Fn307
func Fn307(*base.Module, int32, int32) float64

//go:linkname Fn431 github.com/syumai/phpwasm2go/p84.Fn431
func Fn431(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn432 github.com/syumai/phpwasm2go/p97.Fn432
func Fn432(*base.Module, int32, int32, int32) int32

//go:linkname Fn580 github.com/syumai/phpwasm2go/p32.Fn580
func Fn580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn620 github.com/syumai/phpwasm2go/p132.Fn620
func Fn620(*base.Module, int32, int32) int32

//go:linkname Fn686 github.com/syumai/phpwasm2go/p134.Fn686
func Fn686(*base.Module, int32, int32)

//go:linkname Fn688 github.com/syumai/phpwasm2go/p143.Fn688
func Fn688(*base.Module, int32) int32

//go:linkname Fn739 github.com/syumai/phpwasm2go/p103.Fn739
func Fn739(*base.Module, int32, int32) int32

//go:linkname Fn760 github.com/syumai/phpwasm2go/p102.Fn760
func Fn760(*base.Module, int32, int32, int32) int32

//go:linkname Fn818 github.com/syumai/phpwasm2go/p140.Fn818
func Fn818(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3260 github.com/syumai/phpwasm2go/p113.Fn3260
func Fn3260(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3265 github.com/syumai/phpwasm2go/p143.Fn3265
func Fn3265(*base.Module, int32) int32

//go:linkname Fn3280 github.com/syumai/phpwasm2go/p122.Fn3280
func Fn3280(*base.Module, int32) int32

//go:linkname Fn3281 github.com/syumai/phpwasm2go/p130.Fn3281
func Fn3281(*base.Module, int32, int32)

//go:linkname Fn3290 github.com/syumai/phpwasm2go/p141.Fn3290
func Fn3290(*base.Module, int32)

//go:linkname Fn3308 github.com/syumai/phpwasm2go/p136.Fn3308
func Fn3308(*base.Module, int32, int32) int32

//go:linkname Fn3309 github.com/syumai/phpwasm2go/p143.Fn3309
func Fn3309(*base.Module, int32)

//go:linkname Fn3310 github.com/syumai/phpwasm2go/p128.Fn3310
func Fn3310(*base.Module, int32, int32) int32

//go:linkname Fn3311 github.com/syumai/phpwasm2go/p143.Fn3311
func Fn3311(*base.Module, int32)

//go:linkname Fn3312 github.com/syumai/phpwasm2go/p143.Fn3312
func Fn3312(*base.Module, int32, int32)

//go:linkname Fn3313 github.com/syumai/phpwasm2go/p140.Fn3313
func Fn3313(*base.Module, int32)

//go:linkname Fn3317 github.com/syumai/phpwasm2go/p142.Fn3317
func Fn3317(*base.Module, int32, int32)

//go:linkname Fn3318 github.com/syumai/phpwasm2go/p143.Fn3318
func Fn3318(*base.Module, int32)

//go:linkname Fn3319 github.com/syumai/phpwasm2go/p143.Fn3319
func Fn3319(*base.Module, int32)

//go:linkname Fn3320 github.com/syumai/phpwasm2go/p98.Fn3320
func Fn3320(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3321 github.com/syumai/phpwasm2go/p97.Fn3321
func Fn3321(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3335 github.com/syumai/phpwasm2go/p119.Fn3335
func Fn3335(*base.Module, int32) int32

//go:linkname Fn3336 github.com/syumai/phpwasm2go/p119.Fn3336
func Fn3336(*base.Module, int32, int32) int32

//go:linkname Fn3344 github.com/syumai/phpwasm2go/p87.Fn3344
func Fn3344(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4411 github.com/syumai/phpwasm2go/p137.Fn4411
func Fn4411(*base.Module, int32, int32)

//go:linkname Fn4417 github.com/syumai/phpwasm2go/p135.Fn4417
func Fn4417(*base.Module, int32) int32

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4439 github.com/syumai/phpwasm2go/p113.Fn4439
func Fn4439(*base.Module, int32) int32

//go:linkname Fn4481 github.com/syumai/phpwasm2go/p136.Fn4481
func Fn4481(*base.Module, int32, int32, int32)

//go:linkname Fn4482 github.com/syumai/phpwasm2go/p140.Fn4482
func Fn4482(*base.Module, int32)

//go:linkname Fn4495 github.com/syumai/phpwasm2go/p141.Fn4495
func Fn4495(*base.Module, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p140.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p128.Fn4525
func Fn4525(*base.Module, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p138.Fn4557
func Fn4557(*base.Module, int32, int32) int32

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4563 github.com/syumai/phpwasm2go/p130.Fn4563
func Fn4563(*base.Module, int32) int32

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p32.Fn4588
func Fn4588(*base.Module, int32) int32

//go:linkname Fn4591 github.com/syumai/phpwasm2go/p110.Fn4591
func Fn4591(*base.Module, int32, int32, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p108.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4594 github.com/syumai/phpwasm2go/p124.Fn4594
func Fn4594(*base.Module, int32, int32, int32) int32

//go:linkname Fn4597 github.com/syumai/phpwasm2go/p112.Fn4597
func Fn4597(*base.Module, int32, int32) int32

//go:linkname Fn4605 github.com/syumai/phpwasm2go/p99.Fn4605
func Fn4605(*base.Module, int32, int32, int32) int32

//go:linkname Fn4606 github.com/syumai/phpwasm2go/p92.Fn4606
func Fn4606(*base.Module, int32, int32) int32

//go:linkname Fn4610 github.com/syumai/phpwasm2go/p95.Fn4610
func Fn4610(*base.Module, int32, int32) int32

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4648 github.com/syumai/phpwasm2go/p114.Fn4648
func Fn4648(*base.Module, int32) int32

//go:linkname Fn4649 github.com/syumai/phpwasm2go/p100.Fn4649
func Fn4649(*base.Module, int32, int32) int32

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4706 github.com/syumai/phpwasm2go/p132.Fn4706
func Fn4706(*base.Module, int32)

//go:linkname Fn4708 github.com/syumai/phpwasm2go/p83.Fn4708
func Fn4708(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4715 github.com/syumai/phpwasm2go/p96.Fn4715
func Fn4715(*base.Module, int32, int32) int32

//go:linkname Fn4718 github.com/syumai/phpwasm2go/p141.Fn4718
func Fn4718(*base.Module, int32)

//go:linkname Fn4723 github.com/syumai/phpwasm2go/p140.Fn4723
func Fn4723(*base.Module, int32) int32

//go:linkname Fn4726 github.com/syumai/phpwasm2go/p120.Fn4726
func Fn4726(*base.Module, int32) float64

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4728 github.com/syumai/phpwasm2go/p76.Fn4728
func Fn4728(*base.Module, int32, int32, int32) int32

//go:linkname Fn4733 github.com/syumai/phpwasm2go/p78.Fn4733
func Fn4733(*base.Module, int32, int32, int32) int32

//go:linkname Fn4741 github.com/syumai/phpwasm2go/p127.Fn4741
func Fn4741(*base.Module, int32) int32

//go:linkname Fn4770 github.com/syumai/phpwasm2go/p142.Fn4770
func Fn4770(*base.Module, int32, int32, int32) int32

//go:linkname Fn4771 github.com/syumai/phpwasm2go/p142.Fn4771
func Fn4771(*base.Module, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p132.Fn5030
func Fn5030(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5046 github.com/syumai/phpwasm2go/p10.Fn5046
func Fn5046(*base.Module, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p12.Fn12226
func Fn12226(*base.Module, int32, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12283 github.com/syumai/phpwasm2go/p120.Fn12283
func Fn12283(*base.Module, int32)

//go:linkname Fn12318 github.com/syumai/phpwasm2go/p75.Fn12318
func Fn12318(*base.Module, int32) int32

//go:linkname Fn12319 github.com/syumai/phpwasm2go/p82.Fn12319
func Fn12319(*base.Module, int32) int32

//go:linkname Fn12320 github.com/syumai/phpwasm2go/p61.Fn12320
func Fn12320(*base.Module, int32) int32

//go:linkname Fn12549 github.com/syumai/phpwasm2go/p110.Fn12549
func Fn12549(*base.Module, int32, int32) int32

//go:linkname Fn12558 github.com/syumai/phpwasm2go/p43.Fn12558
func Fn12558(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12565 github.com/syumai/phpwasm2go/p106.Fn12565
func Fn12565(*base.Module, int32, int32)

//go:linkname Fn12567 github.com/syumai/phpwasm2go/p101.Fn12567
func Fn12567(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12569 github.com/syumai/phpwasm2go/p129.Fn12569
func Fn12569(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12643 github.com/syumai/phpwasm2go/p118.Fn12643
func Fn12643(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12646 github.com/syumai/phpwasm2go/p95.Fn12646
func Fn12646(*base.Module, int32) int32

//go:linkname Fn12648 github.com/syumai/phpwasm2go/p116.Fn12648
func Fn12648(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12650 github.com/syumai/phpwasm2go/p72.Fn12650
func Fn12650(*base.Module, int32, int32) int32

//go:linkname Fn12652 github.com/syumai/phpwasm2go/p81.Fn12652
func Fn12652(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12654 github.com/syumai/phpwasm2go/p64.Fn12654
func Fn12654(*base.Module, int32, int32, int32) int32

//go:linkname Fn12685 github.com/syumai/phpwasm2go/p128.Fn12685
func Fn12685(*base.Module, int32, int32, int32)

//go:linkname Fn12686 github.com/syumai/phpwasm2go/p91.Fn12686
func Fn12686(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12687 github.com/syumai/phpwasm2go/p140.Fn12687
func Fn12687(*base.Module, int32, int32) int32

//go:linkname Fn12688 github.com/syumai/phpwasm2go/p106.Fn12688
func Fn12688(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12689 github.com/syumai/phpwasm2go/p109.Fn12689
func Fn12689(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16118 github.com/syumai/phpwasm2go/p139.Fn16118
func Fn16118(*base.Module, int32, int32) int32

//go:linkname Fn16119 github.com/syumai/phpwasm2go/p139.Fn16119
func Fn16119(*base.Module, int32, int32) int32

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p135.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16161 github.com/syumai/phpwasm2go/p82.Fn16161
func Fn16161(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16170 github.com/syumai/phpwasm2go/p117.Fn16170
func Fn16170(*base.Module, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17081 github.com/syumai/phpwasm2go/p131.Fn17081
func Fn17081(*base.Module, int32, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17177 github.com/syumai/phpwasm2go/p139.Fn17177
func Fn17177(*base.Module, int32)

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p143.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p129.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17262 github.com/syumai/phpwasm2go/p95.Fn17262
func Fn17262(*base.Module, int32, int32)

//go:linkname Fn17263 github.com/syumai/phpwasm2go/p71.Fn17263
func Fn17263(*base.Module, int32, int32, int32)

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p141.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17681 github.com/syumai/phpwasm2go/p118.Fn17681
func Fn17681(*base.Module, int32, int32) int32

//go:linkname Fn18284 github.com/syumai/phpwasm2go/p143.Fn18284
func Fn18284(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18292 github.com/syumai/phpwasm2go/p98.Fn18292
func Fn18292(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18425 github.com/syumai/phpwasm2go/p78.Fn18425
func Fn18425(*base.Module, int32) int32

//go:linkname Fn18591 github.com/syumai/phpwasm2go/p134.Fn18591
func Fn18591(*base.Module, int32) int32

//go:linkname Fn18599 github.com/syumai/phpwasm2go/p142.Fn18599
func Fn18599(*base.Module, int32, int32) int32

//go:linkname Fn18625 github.com/syumai/phpwasm2go/p125.Fn18625
func Fn18625(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn18629 github.com/syumai/phpwasm2go/p134.Fn18629
func Fn18629(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18682 github.com/syumai/phpwasm2go/p91.Fn18682
func Fn18682(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18686 github.com/syumai/phpwasm2go/p115.Fn18686
func Fn18686(*base.Module, int32, int32, int32) int32

//go:linkname Fn18830 github.com/syumai/phpwasm2go/p137.Fn18830
func Fn18830(*base.Module, int32, int32) int32

//go:linkname Fn18833 github.com/syumai/phpwasm2go/p140.Fn18833
func Fn18833(*base.Module, int32, int32)

//go:linkname Fn18834 github.com/syumai/phpwasm2go/p142.Fn18834
func Fn18834(*base.Module, int32)

//go:linkname Fn18836 github.com/syumai/phpwasm2go/p124.Fn18836
func Fn18836(*base.Module, int32, float64)

//go:linkname Fn18837 github.com/syumai/phpwasm2go/p124.Fn18837
func Fn18837(*base.Module, int32, float64, int32)

//go:linkname Fn18897 github.com/syumai/phpwasm2go/p114.Fn18897
func Fn18897(*base.Module, int32, int32)

//go:linkname Fn19264 github.com/syumai/phpwasm2go/p79.Fn19264
func Fn19264(*base.Module, int32, int32, int32)

//go:linkname Fn19265 github.com/syumai/phpwasm2go/p109.Fn19265
func Fn19265(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19308 github.com/syumai/phpwasm2go/p96.Fn19308
func Fn19308(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19342 github.com/syumai/phpwasm2go/p133.Fn19342
func Fn19342(*base.Module, int32, int32) int32

//go:linkname Fn19346 github.com/syumai/phpwasm2go/p142.Fn19346
func Fn19346(*base.Module, int32, int32, int32) int32

//go:linkname Fn19351 github.com/syumai/phpwasm2go/p142.Fn19351
func Fn19351(*base.Module, int32, int32) int32

//go:linkname Fn19354 github.com/syumai/phpwasm2go/p142.Fn19354
func Fn19354(*base.Module, int32, int32) int32

//go:linkname Fn19357 github.com/syumai/phpwasm2go/p142.Fn19357
func Fn19357(*base.Module, int32, int32, int32) int32

//go:linkname Fn19361 github.com/syumai/phpwasm2go/p94.Fn19361
func Fn19361(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn19380 github.com/syumai/phpwasm2go/p76.Fn19380
func Fn19380(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19382 github.com/syumai/phpwasm2go/p124.Fn19382
func Fn19382(*base.Module, int32, int32) int32

//go:linkname Fn19391 github.com/syumai/phpwasm2go/p75.Fn19391
func Fn19391(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19402 github.com/syumai/phpwasm2go/p123.Fn19402
func Fn19402(*base.Module, int32, int32) int32

//go:linkname Fn19403 github.com/syumai/phpwasm2go/p115.Fn19403
func Fn19403(*base.Module, int32)

//go:linkname Fn19404 github.com/syumai/phpwasm2go/p123.Fn19404
func Fn19404(*base.Module, int32, int32) int32

//go:linkname Fn19405 github.com/syumai/phpwasm2go/p132.Fn19405
func Fn19405(*base.Module, int32) int32

//go:linkname Fn19420 github.com/syumai/phpwasm2go/p106.Fn19420
func Fn19420(*base.Module, int32) int32

//go:linkname Fn21580 github.com/syumai/phpwasm2go/p55.Fn21580
func Fn21580(*base.Module, int32)

//go:linkname Fn21583 github.com/syumai/phpwasm2go/p59.Fn21583
func Fn21583(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21586 github.com/syumai/phpwasm2go/p137.Fn21586
func Fn21586(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21588 github.com/syumai/phpwasm2go/p62.Fn21588
func Fn21588(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21589 github.com/syumai/phpwasm2go/p128.Fn21589
func Fn21589(*base.Module, int32, int32, int32)

//go:linkname Fn21591 github.com/syumai/phpwasm2go/p61.Fn21591
func Fn21591(*base.Module, int32, int32) int32

//go:linkname Fn21875 github.com/syumai/phpwasm2go/p134.Fn21875
func Fn21875(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p93.Fn21879
func Fn21879(*base.Module, int32, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p25.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24741 github.com/syumai/phpwasm2go/p129.Fn24741
func Fn24741(*base.Module, int32, int32) int32
