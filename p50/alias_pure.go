//go:build !arm64 && !amd64

package p50

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn87 github.com/syumai/phpwasm2go/p137.Fn87
func Fn87(*base.Module, int32)

//go:linkname Fn337 github.com/syumai/phpwasm2go/p134.Fn337
func Fn337(*base.Module, int32, int32)

//go:linkname Fn690 github.com/syumai/phpwasm2go/p128.Fn690
func Fn690(*base.Module, int32, int32)

//go:linkname Fn691 github.com/syumai/phpwasm2go/p116.Fn691
func Fn691(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p143.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn708 github.com/syumai/phpwasm2go/p140.Fn708
func Fn708(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p140.Fn715
func Fn715(*base.Module, int32, int32, int32) int32

//go:linkname Fn865 github.com/syumai/phpwasm2go/p109.Fn865
func Fn865(*base.Module, int32, int32) int32

//go:linkname Fn872 github.com/syumai/phpwasm2go/p111.Fn872
func Fn872(*base.Module, int32, int32) int32

//go:linkname Fn873 github.com/syumai/phpwasm2go/p110.Fn873
func Fn873(*base.Module, int32, int32, int32, int32)

//go:linkname Fn926 github.com/syumai/phpwasm2go/p82.Fn926
func Fn926(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1383 github.com/syumai/phpwasm2go/p140.Fn1383
func Fn1383(*base.Module, int32)

//go:linkname Fn1384 github.com/syumai/phpwasm2go/p135.Fn1384
func Fn1384(*base.Module, int32, int32)

//go:linkname Fn1385 github.com/syumai/phpwasm2go/p128.Fn1385
func Fn1385(*base.Module, int32, int32, int32)

//go:linkname Fn1653 github.com/syumai/phpwasm2go/p99.Fn1653
func Fn1653(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1654 github.com/syumai/phpwasm2go/p70.Fn1654
func Fn1654(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3111 github.com/syumai/phpwasm2go/p113.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3172 github.com/syumai/phpwasm2go/p81.Fn3172
func Fn3172(*base.Module, int32, int32) int32

//go:linkname Fn3212 github.com/syumai/phpwasm2go/p73.Fn3212
func Fn3212(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4447 github.com/syumai/phpwasm2go/p117.Fn4447
func Fn4447(*base.Module, int32, int32, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4527 github.com/syumai/phpwasm2go/p143.Fn4527
func Fn4527(*base.Module, int32, int32)

//go:linkname Fn4551 github.com/syumai/phpwasm2go/p136.Fn4551
func Fn4551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p123.Fn4552
func Fn4552(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4558 github.com/syumai/phpwasm2go/p137.Fn4558
func Fn4558(*base.Module) int32

//go:linkname Fn4565 github.com/syumai/phpwasm2go/p143.Fn4565
func Fn4565(*base.Module, int32)

//go:linkname Fn4567 github.com/syumai/phpwasm2go/p137.Fn4567
func Fn4567(*base.Module, int32)

//go:linkname Fn4589 github.com/syumai/phpwasm2go/p110.Fn4589
func Fn4589(*base.Module, int32, int32, int32) int32

//go:linkname Fn4603 github.com/syumai/phpwasm2go/p99.Fn4603
func Fn4603(*base.Module, int32, int32, int32) int32

//go:linkname Fn4605 github.com/syumai/phpwasm2go/p102.Fn4605
func Fn4605(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p91.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4683 github.com/syumai/phpwasm2go/p93.Fn4683
func Fn4683(*base.Module, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p142.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4719 github.com/syumai/phpwasm2go/p121.Fn4719
func Fn4719(*base.Module, int32) int32

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p131.Fn4720
func Fn4720(*base.Module, float64) int32

//go:linkname Fn4725 github.com/syumai/phpwasm2go/p114.Fn4725
func Fn4725(*base.Module, int32) int32

//go:linkname Fn4821 github.com/syumai/phpwasm2go/p119.Fn4821
func Fn4821(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5005 github.com/syumai/phpwasm2go/p131.Fn5005
func Fn5005(*base.Module) int32

//go:linkname Fn5009 github.com/syumai/phpwasm2go/p131.Fn5009
func Fn5009(*base.Module) int32

//go:linkname Fn5020 github.com/syumai/phpwasm2go/p131.Fn5020
func Fn5020(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p58.Fn5033
func Fn5033(*base.Module, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p136.Fn5035
func Fn5035(*base.Module, int32, int32, int32) int32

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

//go:linkname Fn5075 github.com/syumai/phpwasm2go/p139.Fn5075
func Fn5075(*base.Module, int32, int32) int32

//go:linkname Fn5076 github.com/syumai/phpwasm2go/p138.Fn5076
func Fn5076(*base.Module, int32) int32

//go:linkname Fn5090 github.com/syumai/phpwasm2go/p126.Fn5090
func Fn5090(*base.Module, int32, int32) int32

//go:linkname Fn5201 github.com/syumai/phpwasm2go/p62.Fn5201
func Fn5201(*base.Module, int32, int32) int32

//go:linkname Fn5202 github.com/syumai/phpwasm2go/p125.Fn5202
func Fn5202(*base.Module, int32)

//go:linkname Fn5210 github.com/syumai/phpwasm2go/p111.Fn5210
func Fn5210(*base.Module, int32, int32) int32

//go:linkname Fn5215 github.com/syumai/phpwasm2go/p38.Fn5215
func Fn5215(*base.Module, int32) int32

//go:linkname Fn6422 github.com/syumai/phpwasm2go/p142.Fn6422
func Fn6422(*base.Module, int32, int32)

//go:linkname Fn6429 github.com/syumai/phpwasm2go/p129.Fn6429
func Fn6429(*base.Module, int32, int32, int32) int32

//go:linkname Fn6432 github.com/syumai/phpwasm2go/p140.Fn6432
func Fn6432(*base.Module, int32)

//go:linkname Fn6433 github.com/syumai/phpwasm2go/p142.Fn6433
func Fn6433(*base.Module, int32, int32, int32)

//go:linkname Fn6434 github.com/syumai/phpwasm2go/p142.Fn6434
func Fn6434(*base.Module, int32) int32

//go:linkname Fn6562 github.com/syumai/phpwasm2go/p95.Fn6562
func Fn6562(*base.Module, int32, int32, int32) int32

//go:linkname Fn6602 github.com/syumai/phpwasm2go/p140.Fn6602
func Fn6602(*base.Module, int32) int32

//go:linkname Fn6627 github.com/syumai/phpwasm2go/p143.Fn6627
func Fn6627(*base.Module, int32)

//go:linkname Fn6635 github.com/syumai/phpwasm2go/p98.Fn6635
func Fn6635(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6662 github.com/syumai/phpwasm2go/p116.Fn6662
func Fn6662(*base.Module, int32, int32) int32

//go:linkname Fn6668 github.com/syumai/phpwasm2go/p136.Fn6668
func Fn6668(*base.Module, int32, int32, int32)

//go:linkname Fn6678 github.com/syumai/phpwasm2go/p98.Fn6678
func Fn6678(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6680 github.com/syumai/phpwasm2go/p104.Fn6680
func Fn6680(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6914 github.com/syumai/phpwasm2go/p108.Fn6914
func Fn6914(*base.Module, int32, int32, int32) int32

//go:linkname Fn6918 github.com/syumai/phpwasm2go/p69.Fn6918
func Fn6918(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8066 github.com/syumai/phpwasm2go/p141.Fn8066
func Fn8066(*base.Module, int32)

//go:linkname Fn8067 github.com/syumai/phpwasm2go/p140.Fn8067
func Fn8067(*base.Module, int32)

//go:linkname Fn8069 github.com/syumai/phpwasm2go/p131.Fn8069
func Fn8069(*base.Module, int32) int32

//go:linkname Fn8070 github.com/syumai/phpwasm2go/p133.Fn8070
func Fn8070(*base.Module, int32, int32) int32

//go:linkname Fn8082 github.com/syumai/phpwasm2go/p129.Fn8082
func Fn8082(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8083 github.com/syumai/phpwasm2go/p136.Fn8083
func Fn8083(*base.Module, int32, int32) int32

//go:linkname Fn8088 github.com/syumai/phpwasm2go/p126.Fn8088
func Fn8088(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8089 github.com/syumai/phpwasm2go/p129.Fn8089
func Fn8089(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8090 github.com/syumai/phpwasm2go/p134.Fn8090
func Fn8090(*base.Module, int32, int32, int32) int32

//go:linkname Fn8449 github.com/syumai/phpwasm2go/p143.Fn8449
func Fn8449(*base.Module) int32

//go:linkname Fn8450 github.com/syumai/phpwasm2go/p142.Fn8450
func Fn8450(*base.Module, int32)

//go:linkname Fn8451 github.com/syumai/phpwasm2go/p143.Fn8451
func Fn8451(*base.Module, int32, int32, int32) int32

//go:linkname Fn8457 github.com/syumai/phpwasm2go/p79.Fn8457
func Fn8457(*base.Module, int32, int32, int32) int32

//go:linkname Fn8462 github.com/syumai/phpwasm2go/p128.Fn8462
func Fn8462(*base.Module, int32, int32, int32) int32

//go:linkname Fn10045 github.com/syumai/phpwasm2go/p135.Fn10045
func Fn10045(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10048 github.com/syumai/phpwasm2go/p114.Fn10048
func Fn10048(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10052 github.com/syumai/phpwasm2go/p118.Fn10052
func Fn10052(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10056 github.com/syumai/phpwasm2go/p118.Fn10056
func Fn10056(*base.Module, int32, int32, int32)

//go:linkname Fn10130 github.com/syumai/phpwasm2go/p128.Fn10130
func Fn10130(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10131 github.com/syumai/phpwasm2go/p111.Fn10131
func Fn10131(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11753 github.com/syumai/phpwasm2go/p25.Fn11753
func Fn11753(*base.Module)

//go:linkname Fn11754 github.com/syumai/phpwasm2go/p25.Fn11754
func Fn11754(*base.Module, int32, int32, int32)

//go:linkname Fn11755 github.com/syumai/phpwasm2go/p25.Fn11755
func Fn11755(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p25.Fn11757
func Fn11757(*base.Module, int32, int32, int32) int32

//go:linkname Fn11761 github.com/syumai/phpwasm2go/p141.Fn11761
func Fn11761(*base.Module, int32, int32, int32)

//go:linkname Fn11763 github.com/syumai/phpwasm2go/p140.Fn11763
func Fn11763(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12256 github.com/syumai/phpwasm2go/p66.Fn12256
func Fn12256(*base.Module, int32, int32)

//go:linkname Fn12281 github.com/syumai/phpwasm2go/p120.Fn12281
func Fn12281(*base.Module, int32)

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p132.Fn12416
func Fn12416(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12452 github.com/syumai/phpwasm2go/p86.Fn12452
func Fn12452(*base.Module, int32, int32) int32

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p60.Fn12466
func Fn12466(*base.Module, int32, int32, int32) int32

//go:linkname Fn12566 github.com/syumai/phpwasm2go/p100.Fn12566
func Fn12566(*base.Module, int32) int32

//go:linkname Fn12603 github.com/syumai/phpwasm2go/p66.Fn12603
func Fn12603(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12604 github.com/syumai/phpwasm2go/p114.Fn12604
func Fn12604(*base.Module, int32, int32, int32)

//go:linkname Fn12644 github.com/syumai/phpwasm2go/p95.Fn12644
func Fn12644(*base.Module, int32) int32

//go:linkname Fn12698 github.com/syumai/phpwasm2go/p127.Fn12698
func Fn12698(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12911 github.com/syumai/phpwasm2go/p95.Fn12911
func Fn12911(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12916 github.com/syumai/phpwasm2go/p62.Fn12916
func Fn12916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p124.Fn12980
func Fn12980(*base.Module, int32, int32, int32)

//go:linkname Fn13085 github.com/syumai/phpwasm2go/p78.Fn13085
func Fn13085(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14906 github.com/syumai/phpwasm2go/p136.Fn14906
func Fn14906(*base.Module, int32, int32, int32)

//go:linkname Fn14907 github.com/syumai/phpwasm2go/p44.Fn14907
func Fn14907(*base.Module, int32, int32, int32) int32

//go:linkname Fn14908 github.com/syumai/phpwasm2go/p139.Fn14908
func Fn14908(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p143.Fn14910
func Fn14910(*base.Module, int32, int32)

//go:linkname Fn14965 github.com/syumai/phpwasm2go/p143.Fn14965
func Fn14965(*base.Module, int32) int32

//go:linkname Fn14966 github.com/syumai/phpwasm2go/p130.Fn14966
func Fn14966(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14967 github.com/syumai/phpwasm2go/p110.Fn14967
func Fn14967(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15030 github.com/syumai/phpwasm2go/p84.Fn15030
func Fn15030(*base.Module, int32, int32)

//go:linkname Fn15031 github.com/syumai/phpwasm2go/p117.Fn15031
func Fn15031(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16121 github.com/syumai/phpwasm2go/p135.Fn16121
func Fn16121(*base.Module, int32, int32)

//go:linkname Fn16523 github.com/syumai/phpwasm2go/p133.Fn16523
func Fn16523(*base.Module, int32, int32) int32

//go:linkname Fn16530 github.com/syumai/phpwasm2go/p141.Fn16530
func Fn16530(*base.Module, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/phpwasm2go/p141.Fn16531
func Fn16531(*base.Module, int32)

//go:linkname Fn16643 github.com/syumai/phpwasm2go/p113.Fn16643
func Fn16643(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16705 github.com/syumai/phpwasm2go/p65.Fn16705
func Fn16705(*base.Module, int32, int32, int32)

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17128 github.com/syumai/phpwasm2go/p128.Fn17128
func Fn17128(*base.Module, int32, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p139.Fn17175
func Fn17175(*base.Module, int32)

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p130.Fn17188
func Fn17188(*base.Module, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17204 github.com/syumai/phpwasm2go/p142.Fn17204
func Fn17204(*base.Module, int32, int32, int32) int32

//go:linkname Fn17209 github.com/syumai/phpwasm2go/p128.Fn17209
func Fn17209(*base.Module, int32, int32) int32

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17338 github.com/syumai/phpwasm2go/p128.Fn17338
func Fn17338(*base.Module, int32, int32, int32)

//go:linkname Fn17521 github.com/syumai/phpwasm2go/p140.Fn17521
func Fn17521(*base.Module) int32

//go:linkname Fn17523 github.com/syumai/phpwasm2go/p138.Fn17523
func Fn17523(*base.Module, int32) int32

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p4.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17527 github.com/syumai/phpwasm2go/p4.Fn17527
func Fn17527(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17528 github.com/syumai/phpwasm2go/p141.Fn17528
func Fn17528(*base.Module, int32, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p123.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17542 github.com/syumai/phpwasm2go/p4.Fn17542
func Fn17542(*base.Module, int32, int32)

//go:linkname Fn17544 github.com/syumai/phpwasm2go/p121.Fn17544
func Fn17544(*base.Module, int32) int32

//go:linkname Fn17657 github.com/syumai/phpwasm2go/p98.Fn17657
func Fn17657(*base.Module, int32, int32) int32

//go:linkname Fn17698 github.com/syumai/phpwasm2go/p137.Fn17698
func Fn17698(*base.Module, int32, int32)

//go:linkname Fn17850 github.com/syumai/phpwasm2go/p143.Fn17850
func Fn17850(*base.Module, int32) int32

//go:linkname Fn17853 github.com/syumai/phpwasm2go/p130.Fn17853
func Fn17853(*base.Module, int32) int32

//go:linkname Fn18189 github.com/syumai/phpwasm2go/p123.Fn18189
func Fn18189(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18195 github.com/syumai/phpwasm2go/p142.Fn18195
func Fn18195(*base.Module, int32)

//go:linkname Fn18201 github.com/syumai/phpwasm2go/p142.Fn18201
func Fn18201(*base.Module, int32, int32)

//go:linkname Fn18202 github.com/syumai/phpwasm2go/p142.Fn18202
func Fn18202(*base.Module, int32, int32, int32)

//go:linkname Fn18281 github.com/syumai/phpwasm2go/p107.Fn18281
func Fn18281(*base.Module, int32, int32, int32) int32

//go:linkname Fn18456 github.com/syumai/phpwasm2go/p142.Fn18456
func Fn18456(*base.Module, int32) int32

//go:linkname Fn18466 github.com/syumai/phpwasm2go/p76.Fn18466
func Fn18466(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18514 github.com/syumai/phpwasm2go/p95.Fn18514
func Fn18514(*base.Module, int32, int32, int32) int32

//go:linkname Fn18520 github.com/syumai/phpwasm2go/p132.Fn18520
func Fn18520(*base.Module, int32, int32, int32)

//go:linkname Fn18545 github.com/syumai/phpwasm2go/p110.Fn18545
func Fn18545(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19111 github.com/syumai/phpwasm2go/p106.Fn19111
func Fn19111(*base.Module, int32, int32, int32)

//go:linkname Fn19112 github.com/syumai/phpwasm2go/p78.Fn19112
func Fn19112(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn19249 github.com/syumai/phpwasm2go/p119.Fn19249
func Fn19249(*base.Module, int32, int32) int32

//go:linkname Fn19252 github.com/syumai/phpwasm2go/p138.Fn19252
func Fn19252(*base.Module, int32)

//go:linkname Fn19302 github.com/syumai/phpwasm2go/p98.Fn19302
func Fn19302(*base.Module, int32, int32)

//go:linkname Fn19959 github.com/syumai/phpwasm2go/p135.Fn19959
func Fn19959(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19985 github.com/syumai/phpwasm2go/p133.Fn19985
func Fn19985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19987 github.com/syumai/phpwasm2go/p55.Fn19987
func Fn19987(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn20511 github.com/syumai/phpwasm2go/p128.Fn20511
func Fn20511(*base.Module, int32) int32

//go:linkname Fn20771 github.com/syumai/phpwasm2go/p109.Fn20771
func Fn20771(*base.Module, int32, int32, int32) int32

//go:linkname Fn20875 github.com/syumai/phpwasm2go/p123.Fn20875
func Fn20875(*base.Module, int32, int32) int32

//go:linkname Fn20954 github.com/syumai/phpwasm2go/p91.Fn20954
func Fn20954(*base.Module, int32, int32, int32)

//go:linkname Fn20957 github.com/syumai/phpwasm2go/p110.Fn20957
func Fn20957(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21027 github.com/syumai/phpwasm2go/p142.Fn21027
func Fn21027(*base.Module, int32, int32, int32) int32

//go:linkname Fn21154 github.com/syumai/phpwasm2go/p88.Fn21154
func Fn21154(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21249 github.com/syumai/phpwasm2go/p132.Fn21249
func Fn21249(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21250 github.com/syumai/phpwasm2go/p111.Fn21250
func Fn21250(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21857 github.com/syumai/phpwasm2go/p142.Fn21857
func Fn21857(*base.Module) int32

//go:linkname Fn21858 github.com/syumai/phpwasm2go/p139.Fn21858
func Fn21858(*base.Module, int32) int32

//go:linkname Fn21896 github.com/syumai/phpwasm2go/p133.Fn21896
func Fn21896(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22260 github.com/syumai/phpwasm2go/p94.Fn22260
func Fn22260(*base.Module, int32, int32, int32)

//go:linkname Fn24279 github.com/syumai/phpwasm2go/p35.Fn24279
func Fn24279(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32)

//go:linkname Fn24439 github.com/syumai/phpwasm2go/p142.Fn24439
func Fn24439(*base.Module, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24552 github.com/syumai/phpwasm2go/p105.Fn24552
func Fn24552(*base.Module, int32, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24557 github.com/syumai/phpwasm2go/p142.Fn24557
func Fn24557(*base.Module, int32, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
