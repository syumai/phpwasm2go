//go:build !arm64 && !amd64

package p4

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn818 github.com/syumai/phpwasm2go/p140.Fn818
func Fn818(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1651 github.com/syumai/phpwasm2go/p97.Fn1651
func Fn1651(*base.Module, int32, int32) int32

//go:linkname Fn1663 github.com/syumai/phpwasm2go/p99.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1668 github.com/syumai/phpwasm2go/p142.Fn1668
func Fn1668(*base.Module, int32) int32

//go:linkname Fn4495 github.com/syumai/phpwasm2go/p141.Fn4495
func Fn4495(*base.Module, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4823 github.com/syumai/phpwasm2go/p119.Fn4823
func Fn4823(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p128.Fn5067
func Fn5067(*base.Module, int32, int32, int32) int32

//go:linkname Fn5069 github.com/syumai/phpwasm2go/p121.Fn5069
func Fn5069(*base.Module, int32, float64, int32, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17081 github.com/syumai/phpwasm2go/p131.Fn17081
func Fn17081(*base.Module, int32, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17098 github.com/syumai/phpwasm2go/p132.Fn17098
func Fn17098(*base.Module, int32)

//go:linkname Fn17101 github.com/syumai/phpwasm2go/p132.Fn17101
func Fn17101(*base.Module, int32, int32)

//go:linkname Fn17111 github.com/syumai/phpwasm2go/p143.Fn17111
func Fn17111(*base.Module, int32) int32

//go:linkname Fn17118 github.com/syumai/phpwasm2go/p141.Fn17118
func Fn17118(*base.Module, int32) int32

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17131 github.com/syumai/phpwasm2go/p142.Fn17131
func Fn17131(*base.Module, int32, int32, int32)

//go:linkname Fn17135 github.com/syumai/phpwasm2go/p138.Fn17135
func Fn17135(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17140 github.com/syumai/phpwasm2go/p134.Fn17140
func Fn17140(*base.Module, int32, int32)

//go:linkname Fn17148 github.com/syumai/phpwasm2go/p139.Fn17148
func Fn17148(*base.Module, int32, int32, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p116.Fn17149
func Fn17149(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17151 github.com/syumai/phpwasm2go/p130.Fn17151
func Fn17151(*base.Module, int32, int32, int32) int32

//go:linkname Fn17152 github.com/syumai/phpwasm2go/p136.Fn17152
func Fn17152(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17177 github.com/syumai/phpwasm2go/p139.Fn17177
func Fn17177(*base.Module, int32)

//go:linkname Fn17187 github.com/syumai/phpwasm2go/p115.Fn17187
func Fn17187(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17196 github.com/syumai/phpwasm2go/p140.Fn17196
func Fn17196(*base.Module, int32, int32)

//go:linkname Fn17233 github.com/syumai/phpwasm2go/p135.Fn17233
func Fn17233(*base.Module, int32, int32)

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p140.Fn17279
func Fn17279(*base.Module, int32)

//go:linkname Fn17280 github.com/syumai/phpwasm2go/p141.Fn17280
func Fn17280(*base.Module, int32, int32) int32

//go:linkname Fn17284 github.com/syumai/phpwasm2go/p137.Fn17284
func Fn17284(*base.Module, int32, int32, int32) int32

//go:linkname Fn17294 github.com/syumai/phpwasm2go/p89.Fn17294
func Fn17294(*base.Module, int32, int32, int32) int32

//go:linkname Fn17295 github.com/syumai/phpwasm2go/p101.Fn17295
func Fn17295(*base.Module, int32, int32, int32) int32

//go:linkname Fn17296 github.com/syumai/phpwasm2go/p124.Fn17296
func Fn17296(*base.Module, int32, int32, int32) int32

//go:linkname Fn17297 github.com/syumai/phpwasm2go/p123.Fn17297
func Fn17297(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17300 github.com/syumai/phpwasm2go/p143.Fn17300
func Fn17300(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17302 github.com/syumai/phpwasm2go/p90.Fn17302
func Fn17302(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p127.Fn17303
func Fn17303(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17305 github.com/syumai/phpwasm2go/p128.Fn17305
func Fn17305(*base.Module, int32)

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p119.Fn17310
func Fn17310(*base.Module, int32, int32) int32

//go:linkname Fn17312 github.com/syumai/phpwasm2go/p143.Fn17312
func Fn17312(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17315 github.com/syumai/phpwasm2go/p143.Fn17315
func Fn17315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17330 github.com/syumai/phpwasm2go/p138.Fn17330
func Fn17330(*base.Module, int32, int32) int32

//go:linkname Fn17331 github.com/syumai/phpwasm2go/p136.Fn17331
func Fn17331(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17334 github.com/syumai/phpwasm2go/p135.Fn17334
func Fn17334(*base.Module, int32) int32

//go:linkname Fn17339 github.com/syumai/phpwasm2go/p129.Fn17339
func Fn17339(*base.Module, int32, int32, int32)

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p128.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17342 github.com/syumai/phpwasm2go/p137.Fn17342
func Fn17342(*base.Module, int32, int32, int32)

//go:linkname Fn17343 github.com/syumai/phpwasm2go/p118.Fn17343
func Fn17343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17345 github.com/syumai/phpwasm2go/p134.Fn17345
func Fn17345(*base.Module, int32, int32)

//go:linkname Fn17348 github.com/syumai/phpwasm2go/p127.Fn17348
func Fn17348(*base.Module, int32, int32) int32

//go:linkname Fn17352 github.com/syumai/phpwasm2go/p139.Fn17352
func Fn17352(*base.Module, int32, int32, int32)

//go:linkname Fn17355 github.com/syumai/phpwasm2go/p140.Fn17355
func Fn17355(*base.Module, int32) int32

//go:linkname Fn17363 github.com/syumai/phpwasm2go/p141.Fn17363
func Fn17363(*base.Module, int32)

//go:linkname Fn17374 github.com/syumai/phpwasm2go/p139.Fn17374
func Fn17374(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17379 github.com/syumai/phpwasm2go/p122.Fn17379
func Fn17379(*base.Module, int32, int32, int32) int32

//go:linkname Fn17395 github.com/syumai/phpwasm2go/p91.Fn17395
func Fn17395(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17402 github.com/syumai/phpwasm2go/p106.Fn17402
func Fn17402(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17405 github.com/syumai/phpwasm2go/p133.Fn17405
func Fn17405(*base.Module, int32)

//go:linkname Fn17406 github.com/syumai/phpwasm2go/p109.Fn17406
func Fn17406(*base.Module, int32, int32, int32) int32

//go:linkname Fn17407 github.com/syumai/phpwasm2go/p131.Fn17407
func Fn17407(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17425 github.com/syumai/phpwasm2go/p109.Fn17425
func Fn17425(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17450 github.com/syumai/phpwasm2go/p102.Fn17450
func Fn17450(*base.Module, int32, int32, int32)

//go:linkname Fn17451 github.com/syumai/phpwasm2go/p135.Fn17451
func Fn17451(*base.Module, int32)

//go:linkname Fn17457 github.com/syumai/phpwasm2go/p140.Fn17457
func Fn17457(*base.Module, int32) int32

//go:linkname Fn17460 github.com/syumai/phpwasm2go/p111.Fn17460
func Fn17460(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17462 github.com/syumai/phpwasm2go/p110.Fn17462
func Fn17462(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17463 github.com/syumai/phpwasm2go/p143.Fn17463
func Fn17463(*base.Module, int32)

//go:linkname Fn17464 github.com/syumai/phpwasm2go/p136.Fn17464
func Fn17464(*base.Module, int32, int32) int32

//go:linkname Fn17467 github.com/syumai/phpwasm2go/p143.Fn17467
func Fn17467(*base.Module, int32) int32

//go:linkname Fn17469 github.com/syumai/phpwasm2go/p89.Fn17469
func Fn17469(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17480 github.com/syumai/phpwasm2go/p125.Fn17480
func Fn17480(*base.Module, int32) int32

//go:linkname Fn17482 github.com/syumai/phpwasm2go/p120.Fn17482
func Fn17482(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17483 github.com/syumai/phpwasm2go/p66.Fn17483
func Fn17483(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17492 github.com/syumai/phpwasm2go/p122.Fn17492
func Fn17492(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17513 github.com/syumai/phpwasm2go/p126.Fn17513
func Fn17513(*base.Module, int32) int32

//go:linkname Fn17514 github.com/syumai/phpwasm2go/p121.Fn17514
func Fn17514(*base.Module, int32, int32, int32) int32

//go:linkname Fn17515 github.com/syumai/phpwasm2go/p127.Fn17515
func Fn17515(*base.Module, int32, int32) int32

//go:linkname Fn17521 github.com/syumai/phpwasm2go/p116.Fn17521
func Fn17521(*base.Module, int32, int32) int32

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17528 github.com/syumai/phpwasm2go/p135.Fn17528
func Fn17528(*base.Module, int32)

//go:linkname Fn17531 github.com/syumai/phpwasm2go/p141.Fn17531
func Fn17531(*base.Module, int32, int32) int32

//go:linkname Fn17533 github.com/syumai/phpwasm2go/p140.Fn17533
func Fn17533(*base.Module, int32) int32

//go:linkname Fn17537 github.com/syumai/phpwasm2go/p136.Fn17537
func Fn17537(*base.Module, int32, int32, int32) int32

//go:linkname Fn17539 github.com/syumai/phpwasm2go/p70.Fn17539
func Fn17539(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17541 github.com/syumai/phpwasm2go/p114.Fn17541
func Fn17541(*base.Module, int32, int32) int32

//go:linkname Fn17542 github.com/syumai/phpwasm2go/p138.Fn17542
func Fn17542(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17553 github.com/syumai/phpwasm2go/p52.Fn17553
func Fn17553(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17564 github.com/syumai/phpwasm2go/p91.Fn17564
func Fn17564(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17569 github.com/syumai/phpwasm2go/p121.Fn17569
func Fn17569(*base.Module, int32, int32, int32)

//go:linkname Fn17576 github.com/syumai/phpwasm2go/p91.Fn17576
func Fn17576(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24403 github.com/syumai/phpwasm2go/p133.Fn24403
func Fn24403(*base.Module, int32) int32

//go:linkname Fn24449 github.com/syumai/phpwasm2go/p74.Fn24449
func Fn24449(*base.Module, int32, int32) int32

//go:linkname Fn24544 github.com/syumai/phpwasm2go/p135.Fn24544
func Fn24544(*base.Module, int32, int32, int32) int32

//go:linkname Fn24547 github.com/syumai/phpwasm2go/p142.Fn24547
func Fn24547(*base.Module, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p138.Fn24549
func Fn24549(*base.Module, int32, int32) int32

//go:linkname Fn24550 github.com/syumai/phpwasm2go/p113.Fn24550
func Fn24550(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24564 github.com/syumai/phpwasm2go/p68.Fn24564
func Fn24564(*base.Module, int32, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24726 github.com/syumai/phpwasm2go/p119.Fn24726
func Fn24726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24728 github.com/syumai/phpwasm2go/p137.Fn24728
func Fn24728(*base.Module, int32, int32, int32, int32, int32) int32
