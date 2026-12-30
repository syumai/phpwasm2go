//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn5152 github.com/syumai/phpwasm2go/p103.Fn5152
func Fn5152(*base.Module, int32) int32

//go:linkname Fn5162 github.com/syumai/phpwasm2go/p142.Fn5162
func Fn5162(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5536 github.com/syumai/phpwasm2go/p102.Fn5536
func Fn5536(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5739 github.com/syumai/phpwasm2go/p126.Fn5739
func Fn5739(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5754 github.com/syumai/phpwasm2go/p100.Fn5754
func Fn5754(*base.Module, int32, int32, int32) int32

//go:linkname Fn5755 github.com/syumai/phpwasm2go/p111.Fn5755
func Fn5755(*base.Module, int32, int32) int32

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12232 github.com/syumai/phpwasm2go/p18.Fn12232
func Fn12232(*base.Module, int32, int32)

//go:linkname Fn12236 github.com/syumai/phpwasm2go/p12.Fn12236
func Fn12236(*base.Module) int32

//go:linkname Fn12238 github.com/syumai/phpwasm2go/p138.Fn12238
func Fn12238(*base.Module, int32)

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12256 github.com/syumai/phpwasm2go/p129.Fn12256
func Fn12256(*base.Module, int32, int32) int32

//go:linkname Fn12278 github.com/syumai/phpwasm2go/p99.Fn12278
func Fn12278(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12284 github.com/syumai/phpwasm2go/p130.Fn12284
func Fn12284(*base.Module, int32) int32

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12308 github.com/syumai/phpwasm2go/p110.Fn12308
func Fn12308(*base.Module, int32) int32

//go:linkname Fn12312 github.com/syumai/phpwasm2go/p105.Fn12312
func Fn12312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12317 github.com/syumai/phpwasm2go/p110.Fn12317
func Fn12317(*base.Module, int32)

//go:linkname Fn12346 github.com/syumai/phpwasm2go/p90.Fn12346
func Fn12346(*base.Module, int32)

//go:linkname Fn12349 github.com/syumai/phpwasm2go/p125.Fn12349
func Fn12349(*base.Module, int32)

//go:linkname Fn12365 github.com/syumai/phpwasm2go/p90.Fn12365
func Fn12365(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn12376 github.com/syumai/phpwasm2go/p132.Fn12376
func Fn12376(*base.Module, int32)

//go:linkname Fn12407 github.com/syumai/phpwasm2go/p76.Fn12407
func Fn12407(*base.Module, int32, int32) int32

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p94.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p45.Fn12412
func Fn12412(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p142.Fn12414
func Fn12414(*base.Module, int32, int32, int32) int32

//go:linkname Fn12417 github.com/syumai/phpwasm2go/p122.Fn12417
func Fn12417(*base.Module, int32) int32

//go:linkname Fn12418 github.com/syumai/phpwasm2go/p132.Fn12418
func Fn12418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12420 github.com/syumai/phpwasm2go/p112.Fn12420
func Fn12420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12424 github.com/syumai/phpwasm2go/p49.Fn12424
func Fn12424(*base.Module, int32, int32, int32) int32

//go:linkname Fn12430 github.com/syumai/phpwasm2go/p136.Fn12430
func Fn12430(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12431 github.com/syumai/phpwasm2go/p136.Fn12431
func Fn12431(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12432 github.com/syumai/phpwasm2go/p125.Fn12432
func Fn12432(*base.Module, int32, int32, int32) int32

//go:linkname Fn12436 github.com/syumai/phpwasm2go/p18.Fn12436
func Fn12436(*base.Module, int32, int32)

//go:linkname Fn12455 github.com/syumai/phpwasm2go/p59.Fn12455
func Fn12455(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12465 github.com/syumai/phpwasm2go/p102.Fn12465
func Fn12465(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p67.Fn12466
func Fn12466(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12703 github.com/syumai/phpwasm2go/p136.Fn12703
func Fn12703(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12704 github.com/syumai/phpwasm2go/p136.Fn12704
func Fn12704(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12710 github.com/syumai/phpwasm2go/p124.Fn12710
func Fn12710(*base.Module, int32) int32

//go:linkname Fn12834 github.com/syumai/phpwasm2go/p121.Fn12834
func Fn12834(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12835 github.com/syumai/phpwasm2go/p112.Fn12835
func Fn12835(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12836 github.com/syumai/phpwasm2go/p123.Fn12836
func Fn12836(*base.Module, int32, int32, int32)

//go:linkname Fn12837 github.com/syumai/phpwasm2go/p136.Fn12837
func Fn12837(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12838 github.com/syumai/phpwasm2go/p95.Fn12838
func Fn12838(*base.Module, int32, int32) int32

//go:linkname Fn12840 github.com/syumai/phpwasm2go/p138.Fn12840
func Fn12840(*base.Module, int32, int32, int32)

//go:linkname Fn12841 github.com/syumai/phpwasm2go/p138.Fn12841
func Fn12841(*base.Module, int32, int32) int32

//go:linkname Fn12842 github.com/syumai/phpwasm2go/p137.Fn12842
func Fn12842(*base.Module, int32, int32, int32) int32

//go:linkname Fn12843 github.com/syumai/phpwasm2go/p140.Fn12843
func Fn12843(*base.Module, int32, int32)

//go:linkname Fn12852 github.com/syumai/phpwasm2go/p138.Fn12852
func Fn12852(*base.Module, int32, int32)

//go:linkname Fn12856 github.com/syumai/phpwasm2go/p38.Fn12856
func Fn12856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12869 github.com/syumai/phpwasm2go/p72.Fn12869
func Fn12869(*base.Module, int32, int32) int32

//go:linkname Fn12875 github.com/syumai/phpwasm2go/p38.Fn12875
func Fn12875(*base.Module, int32, int32, int32) int32

//go:linkname Fn12905 github.com/syumai/phpwasm2go/p140.Fn12905
func Fn12905(*base.Module, int32, int32)

//go:linkname Fn12918 github.com/syumai/phpwasm2go/p62.Fn12918
func Fn12918(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12921 github.com/syumai/phpwasm2go/p141.Fn12921
func Fn12921(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12943 github.com/syumai/phpwasm2go/p120.Fn12943
func Fn12943(*base.Module, int32, int32)

//go:linkname Fn12944 github.com/syumai/phpwasm2go/p78.Fn12944
func Fn12944(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12945 github.com/syumai/phpwasm2go/p99.Fn12945
func Fn12945(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12946 github.com/syumai/phpwasm2go/p113.Fn12946
func Fn12946(*base.Module, int32, int32) int32

//go:linkname Fn12953 github.com/syumai/phpwasm2go/p140.Fn12953
func Fn12953(*base.Module, int32, int32, int32)

//go:linkname Fn12965 github.com/syumai/phpwasm2go/p133.Fn12965
func Fn12965(*base.Module, int32, int32, int32) int32

//go:linkname Fn12972 github.com/syumai/phpwasm2go/p115.Fn12972
func Fn12972(*base.Module, int32, int32)

//go:linkname Fn12973 github.com/syumai/phpwasm2go/p126.Fn12973
func Fn12973(*base.Module, int32, int32)

//go:linkname Fn12974 github.com/syumai/phpwasm2go/p133.Fn12974
func Fn12974(*base.Module, int32, int32)

//go:linkname Fn12975 github.com/syumai/phpwasm2go/p129.Fn12975
func Fn12975(*base.Module, int32, int64)

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p127.Fn12977
func Fn12977(*base.Module, int32, int32)

//go:linkname Fn12978 github.com/syumai/phpwasm2go/p102.Fn12978
func Fn12978(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12979 github.com/syumai/phpwasm2go/p133.Fn12979
func Fn12979(*base.Module, int32, int32, int32)

//go:linkname Fn12980 github.com/syumai/phpwasm2go/p106.Fn12980
func Fn12980(*base.Module, int32, int32, int32) int32

//go:linkname Fn12982 github.com/syumai/phpwasm2go/p124.Fn12982
func Fn12982(*base.Module, int32, int32, int32)

//go:linkname Fn12983 github.com/syumai/phpwasm2go/p60.Fn12983
func Fn12983(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12984 github.com/syumai/phpwasm2go/p81.Fn12984
func Fn12984(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12985 github.com/syumai/phpwasm2go/p73.Fn12985
func Fn12985(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13025 github.com/syumai/phpwasm2go/p112.Fn13025
func Fn13025(*base.Module, int32, int32, int32)

//go:linkname Fn16527 github.com/syumai/phpwasm2go/p129.Fn16527
func Fn16527(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16528 github.com/syumai/phpwasm2go/p129.Fn16528
func Fn16528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/phpwasm2go/p132.Fn16531
func Fn16531(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16532 github.com/syumai/phpwasm2go/p141.Fn16532
func Fn16532(*base.Module, int32, int32) int32

//go:linkname Fn16533 github.com/syumai/phpwasm2go/p141.Fn16533
func Fn16533(*base.Module, int32)

//go:linkname Fn16534 github.com/syumai/phpwasm2go/p131.Fn16534
func Fn16534(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16535 github.com/syumai/phpwasm2go/p125.Fn16535
func Fn16535(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16537 github.com/syumai/phpwasm2go/p82.Fn16537
func Fn16537(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16540 github.com/syumai/phpwasm2go/p85.Fn16540
func Fn16540(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16541 github.com/syumai/phpwasm2go/p59.Fn16541
func Fn16541(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16542 github.com/syumai/phpwasm2go/p94.Fn16542
func Fn16542(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16543 github.com/syumai/phpwasm2go/p86.Fn16543
func Fn16543(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16544 github.com/syumai/phpwasm2go/p97.Fn16544
func Fn16544(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16545 github.com/syumai/phpwasm2go/p91.Fn16545
func Fn16545(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16546 github.com/syumai/phpwasm2go/p78.Fn16546
func Fn16546(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16549 github.com/syumai/phpwasm2go/p35.Fn16549
func Fn16549(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16551 github.com/syumai/phpwasm2go/p29.Fn16551
func Fn16551(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16552 github.com/syumai/phpwasm2go/p56.Fn16552
func Fn16552(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16554 github.com/syumai/phpwasm2go/p134.Fn16554
func Fn16554(*base.Module, int32, int32, int32)

//go:linkname Fn16557 github.com/syumai/phpwasm2go/p99.Fn16557
func Fn16557(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16561 github.com/syumai/phpwasm2go/p48.Fn16561
func Fn16561(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16562 github.com/syumai/phpwasm2go/p70.Fn16562
func Fn16562(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16570 github.com/syumai/phpwasm2go/p131.Fn16570
func Fn16570(*base.Module, int32, int32, int32)

//go:linkname Fn16574 github.com/syumai/phpwasm2go/p99.Fn16574
func Fn16574(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16576 github.com/syumai/phpwasm2go/p80.Fn16576
func Fn16576(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16577 github.com/syumai/phpwasm2go/p132.Fn16577
func Fn16577(*base.Module, int32, int32)

//go:linkname Fn16579 github.com/syumai/phpwasm2go/p136.Fn16579
func Fn16579(*base.Module, int32, int32) int32

//go:linkname Fn16580 github.com/syumai/phpwasm2go/p143.Fn16580
func Fn16580(*base.Module, int32, int32) int32

//go:linkname Fn16582 github.com/syumai/phpwasm2go/p83.Fn16582
func Fn16582(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16584 github.com/syumai/phpwasm2go/p57.Fn16584
func Fn16584(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16585 github.com/syumai/phpwasm2go/p80.Fn16585
func Fn16585(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16586 github.com/syumai/phpwasm2go/p82.Fn16586
func Fn16586(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24563 github.com/syumai/phpwasm2go/p127.Fn24563
func Fn24563(*base.Module, int32, int32) int32
