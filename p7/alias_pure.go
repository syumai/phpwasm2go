//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn5150 github.com/syumai/phpwasm2go/p103.Fn5150
func Fn5150(*base.Module, int32) int32

//go:linkname Fn5160 github.com/syumai/phpwasm2go/p142.Fn5160
func Fn5160(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/phpwasm2go/p102.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5737 github.com/syumai/phpwasm2go/p126.Fn5737
func Fn5737(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5752 github.com/syumai/phpwasm2go/p100.Fn5752
func Fn5752(*base.Module, int32, int32, int32) int32

//go:linkname Fn5753 github.com/syumai/phpwasm2go/p111.Fn5753
func Fn5753(*base.Module, int32, int32) int32

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p18.Fn12230
func Fn12230(*base.Module, int32, int32)

//go:linkname Fn12234 github.com/syumai/phpwasm2go/p12.Fn12234
func Fn12234(*base.Module) int32

//go:linkname Fn12236 github.com/syumai/phpwasm2go/p138.Fn12236
func Fn12236(*base.Module, int32)

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12254 github.com/syumai/phpwasm2go/p129.Fn12254
func Fn12254(*base.Module, int32, int32) int32

//go:linkname Fn12276 github.com/syumai/phpwasm2go/p99.Fn12276
func Fn12276(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12282 github.com/syumai/phpwasm2go/p130.Fn12282
func Fn12282(*base.Module, int32) int32

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12306 github.com/syumai/phpwasm2go/p110.Fn12306
func Fn12306(*base.Module, int32) int32

//go:linkname Fn12310 github.com/syumai/phpwasm2go/p105.Fn12310
func Fn12310(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12315 github.com/syumai/phpwasm2go/p110.Fn12315
func Fn12315(*base.Module, int32)

//go:linkname Fn12344 github.com/syumai/phpwasm2go/p90.Fn12344
func Fn12344(*base.Module, int32)

//go:linkname Fn12347 github.com/syumai/phpwasm2go/p125.Fn12347
func Fn12347(*base.Module, int32)

//go:linkname Fn12363 github.com/syumai/phpwasm2go/p90.Fn12363
func Fn12363(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn12374 github.com/syumai/phpwasm2go/p132.Fn12374
func Fn12374(*base.Module, int32)

//go:linkname Fn12405 github.com/syumai/phpwasm2go/p76.Fn12405
func Fn12405(*base.Module, int32, int32) int32

//go:linkname Fn12408 github.com/syumai/phpwasm2go/p93.Fn12408
func Fn12408(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p45.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p122.Fn12415
func Fn12415(*base.Module, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p132.Fn12416
func Fn12416(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p112.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12422 github.com/syumai/phpwasm2go/p49.Fn12422
func Fn12422(*base.Module, int32, int32, int32) int32

//go:linkname Fn12428 github.com/syumai/phpwasm2go/p136.Fn12428
func Fn12428(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12429 github.com/syumai/phpwasm2go/p136.Fn12429
func Fn12429(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p125.Fn12430
func Fn12430(*base.Module, int32, int32, int32) int32

//go:linkname Fn12434 github.com/syumai/phpwasm2go/p18.Fn12434
func Fn12434(*base.Module, int32, int32)

//go:linkname Fn12453 github.com/syumai/phpwasm2go/p59.Fn12453
func Fn12453(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12463 github.com/syumai/phpwasm2go/p102.Fn12463
func Fn12463(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12464 github.com/syumai/phpwasm2go/p67.Fn12464
func Fn12464(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p136.Fn12701
func Fn12701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12702 github.com/syumai/phpwasm2go/p136.Fn12702
func Fn12702(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12708 github.com/syumai/phpwasm2go/p124.Fn12708
func Fn12708(*base.Module, int32) int32

//go:linkname Fn12832 github.com/syumai/phpwasm2go/p121.Fn12832
func Fn12832(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12833 github.com/syumai/phpwasm2go/p112.Fn12833
func Fn12833(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p123.Fn12834
func Fn12834(*base.Module, int32, int32, int32)

//go:linkname Fn12835 github.com/syumai/phpwasm2go/p136.Fn12835
func Fn12835(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p95.Fn12836
func Fn12836(*base.Module, int32, int32) int32

//go:linkname Fn12838 github.com/syumai/phpwasm2go/p138.Fn12838
func Fn12838(*base.Module, int32, int32, int32)

//go:linkname Fn12839 github.com/syumai/phpwasm2go/p138.Fn12839
func Fn12839(*base.Module, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p137.Fn12840
func Fn12840(*base.Module, int32, int32, int32) int32

//go:linkname Fn12841 github.com/syumai/phpwasm2go/p140.Fn12841
func Fn12841(*base.Module, int32, int32)

//go:linkname Fn12850 github.com/syumai/phpwasm2go/p138.Fn12850
func Fn12850(*base.Module, int32, int32)

//go:linkname Fn12854 github.com/syumai/phpwasm2go/p38.Fn12854
func Fn12854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12867 github.com/syumai/phpwasm2go/p72.Fn12867
func Fn12867(*base.Module, int32, int32) int32

//go:linkname Fn12873 github.com/syumai/phpwasm2go/p38.Fn12873
func Fn12873(*base.Module, int32, int32, int32) int32

//go:linkname Fn12903 github.com/syumai/phpwasm2go/p140.Fn12903
func Fn12903(*base.Module, int32, int32)

//go:linkname Fn12916 github.com/syumai/phpwasm2go/p62.Fn12916
func Fn12916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12919 github.com/syumai/phpwasm2go/p141.Fn12919
func Fn12919(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12941 github.com/syumai/phpwasm2go/p120.Fn12941
func Fn12941(*base.Module, int32, int32)

//go:linkname Fn12942 github.com/syumai/phpwasm2go/p78.Fn12942
func Fn12942(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12943 github.com/syumai/phpwasm2go/p99.Fn12943
func Fn12943(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p113.Fn12944
func Fn12944(*base.Module, int32, int32) int32

//go:linkname Fn12951 github.com/syumai/phpwasm2go/p140.Fn12951
func Fn12951(*base.Module, int32, int32, int32)

//go:linkname Fn12963 github.com/syumai/phpwasm2go/p133.Fn12963
func Fn12963(*base.Module, int32, int32, int32) int32

//go:linkname Fn12970 github.com/syumai/phpwasm2go/p115.Fn12970
func Fn12970(*base.Module, int32, int32)

//go:linkname Fn12971 github.com/syumai/phpwasm2go/p126.Fn12971
func Fn12971(*base.Module, int32, int32)

//go:linkname Fn12972 github.com/syumai/phpwasm2go/p133.Fn12972
func Fn12972(*base.Module, int32, int32)

//go:linkname Fn12973 github.com/syumai/phpwasm2go/p129.Fn12973
func Fn12973(*base.Module, int32, int64)

//go:linkname Fn12975 github.com/syumai/phpwasm2go/p127.Fn12975
func Fn12975(*base.Module, int32, int32)

//go:linkname Fn12976 github.com/syumai/phpwasm2go/p102.Fn12976
func Fn12976(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p133.Fn12977
func Fn12977(*base.Module, int32, int32, int32)

//go:linkname Fn12978 github.com/syumai/phpwasm2go/p106.Fn12978
func Fn12978(*base.Module, int32, int32, int32) int32

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p124.Fn12980
func Fn12980(*base.Module, int32, int32, int32)

//go:linkname Fn12981 github.com/syumai/phpwasm2go/p60.Fn12981
func Fn12981(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p81.Fn12982
func Fn12982(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12983 github.com/syumai/phpwasm2go/p73.Fn12983
func Fn12983(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13023 github.com/syumai/phpwasm2go/p112.Fn13023
func Fn13023(*base.Module, int32, int32, int32)

//go:linkname Fn16525 github.com/syumai/phpwasm2go/p129.Fn16525
func Fn16525(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16526 github.com/syumai/phpwasm2go/p129.Fn16526
func Fn16526(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16529 github.com/syumai/phpwasm2go/p132.Fn16529
func Fn16529(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16530 github.com/syumai/phpwasm2go/p141.Fn16530
func Fn16530(*base.Module, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/phpwasm2go/p141.Fn16531
func Fn16531(*base.Module, int32)

//go:linkname Fn16532 github.com/syumai/phpwasm2go/p131.Fn16532
func Fn16532(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16533 github.com/syumai/phpwasm2go/p125.Fn16533
func Fn16533(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16535 github.com/syumai/phpwasm2go/p82.Fn16535
func Fn16535(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16538 github.com/syumai/phpwasm2go/p85.Fn16538
func Fn16538(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16539 github.com/syumai/phpwasm2go/p59.Fn16539
func Fn16539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16540 github.com/syumai/phpwasm2go/p94.Fn16540
func Fn16540(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16541 github.com/syumai/phpwasm2go/p86.Fn16541
func Fn16541(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16542 github.com/syumai/phpwasm2go/p97.Fn16542
func Fn16542(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16543 github.com/syumai/phpwasm2go/p91.Fn16543
func Fn16543(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16544 github.com/syumai/phpwasm2go/p78.Fn16544
func Fn16544(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16547 github.com/syumai/phpwasm2go/p35.Fn16547
func Fn16547(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16549 github.com/syumai/phpwasm2go/p29.Fn16549
func Fn16549(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16550 github.com/syumai/phpwasm2go/p56.Fn16550
func Fn16550(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16552 github.com/syumai/phpwasm2go/p134.Fn16552
func Fn16552(*base.Module, int32, int32, int32)

//go:linkname Fn16555 github.com/syumai/phpwasm2go/p99.Fn16555
func Fn16555(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16559 github.com/syumai/phpwasm2go/p48.Fn16559
func Fn16559(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16560 github.com/syumai/phpwasm2go/p70.Fn16560
func Fn16560(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16568 github.com/syumai/phpwasm2go/p131.Fn16568
func Fn16568(*base.Module, int32, int32, int32)

//go:linkname Fn16572 github.com/syumai/phpwasm2go/p99.Fn16572
func Fn16572(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16574 github.com/syumai/phpwasm2go/p80.Fn16574
func Fn16574(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16575 github.com/syumai/phpwasm2go/p132.Fn16575
func Fn16575(*base.Module, int32, int32)

//go:linkname Fn16577 github.com/syumai/phpwasm2go/p136.Fn16577
func Fn16577(*base.Module, int32, int32) int32

//go:linkname Fn16578 github.com/syumai/phpwasm2go/p143.Fn16578
func Fn16578(*base.Module, int32, int32) int32

//go:linkname Fn16580 github.com/syumai/phpwasm2go/p83.Fn16580
func Fn16580(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16582 github.com/syumai/phpwasm2go/p57.Fn16582
func Fn16582(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16583 github.com/syumai/phpwasm2go/p80.Fn16583
func Fn16583(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16584 github.com/syumai/phpwasm2go/p82.Fn16584
func Fn16584(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24560 github.com/syumai/phpwasm2go/p127.Fn24560
func Fn24560(*base.Module, int32, int32) int32
