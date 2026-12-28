//go:build !arm64 && !amd64

package p4

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn816 github.com/syumai/phpwasm2go/p140.Fn816
func Fn816(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1649 github.com/syumai/phpwasm2go/p97.Fn1649
func Fn1649(*base.Module, int32, int32) int32

//go:linkname Fn1661 github.com/syumai/phpwasm2go/p99.Fn1661
func Fn1661(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1666 github.com/syumai/phpwasm2go/p142.Fn1666
func Fn1666(*base.Module, int32) int32

//go:linkname Fn4493 github.com/syumai/phpwasm2go/p141.Fn4493
func Fn4493(*base.Module, int32, int32) int32

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p88.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/phpwasm2go/p136.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4821 github.com/syumai/phpwasm2go/p119.Fn4821
func Fn4821(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5065 github.com/syumai/phpwasm2go/p128.Fn5065
func Fn5065(*base.Module, int32, int32, int32) int32

//go:linkname Fn5067 github.com/syumai/phpwasm2go/p121.Fn5067
func Fn5067(*base.Module, int32, float64, int32, int32)

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17079 github.com/syumai/phpwasm2go/p131.Fn17079
func Fn17079(*base.Module, int32, int32) int32

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32)

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17096 github.com/syumai/phpwasm2go/p132.Fn17096
func Fn17096(*base.Module, int32)

//go:linkname Fn17099 github.com/syumai/phpwasm2go/p132.Fn17099
func Fn17099(*base.Module, int32, int32)

//go:linkname Fn17109 github.com/syumai/phpwasm2go/p143.Fn17109
func Fn17109(*base.Module, int32) int32

//go:linkname Fn17116 github.com/syumai/phpwasm2go/p141.Fn17116
func Fn17116(*base.Module, int32) int32

//go:linkname Fn17119 github.com/syumai/phpwasm2go/p142.Fn17119
func Fn17119(*base.Module, int32) int32

//go:linkname Fn17129 github.com/syumai/phpwasm2go/p142.Fn17129
func Fn17129(*base.Module, int32, int32, int32)

//go:linkname Fn17133 github.com/syumai/phpwasm2go/p138.Fn17133
func Fn17133(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17138 github.com/syumai/phpwasm2go/p134.Fn17138
func Fn17138(*base.Module, int32, int32)

//go:linkname Fn17146 github.com/syumai/phpwasm2go/p139.Fn17146
func Fn17146(*base.Module, int32, int32, int32) int32

//go:linkname Fn17147 github.com/syumai/phpwasm2go/p116.Fn17147
func Fn17147(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p130.Fn17149
func Fn17149(*base.Module, int32, int32, int32) int32

//go:linkname Fn17150 github.com/syumai/phpwasm2go/p136.Fn17150
func Fn17150(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p139.Fn17175
func Fn17175(*base.Module, int32)

//go:linkname Fn17185 github.com/syumai/phpwasm2go/p115.Fn17185
func Fn17185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17186 github.com/syumai/phpwasm2go/p142.Fn17186
func Fn17186(*base.Module, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p140.Fn17194
func Fn17194(*base.Module, int32, int32)

//go:linkname Fn17231 github.com/syumai/phpwasm2go/p135.Fn17231
func Fn17231(*base.Module, int32, int32)

//go:linkname Fn17277 github.com/syumai/phpwasm2go/p140.Fn17277
func Fn17277(*base.Module, int32)

//go:linkname Fn17278 github.com/syumai/phpwasm2go/p141.Fn17278
func Fn17278(*base.Module, int32, int32) int32

//go:linkname Fn17282 github.com/syumai/phpwasm2go/p137.Fn17282
func Fn17282(*base.Module, int32, int32, int32) int32

//go:linkname Fn17292 github.com/syumai/phpwasm2go/p89.Fn17292
func Fn17292(*base.Module, int32, int32, int32) int32

//go:linkname Fn17293 github.com/syumai/phpwasm2go/p101.Fn17293
func Fn17293(*base.Module, int32, int32, int32) int32

//go:linkname Fn17294 github.com/syumai/phpwasm2go/p124.Fn17294
func Fn17294(*base.Module, int32, int32, int32) int32

//go:linkname Fn17295 github.com/syumai/phpwasm2go/p123.Fn17295
func Fn17295(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17298 github.com/syumai/phpwasm2go/p143.Fn17298
func Fn17298(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17300 github.com/syumai/phpwasm2go/p90.Fn17300
func Fn17300(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17301 github.com/syumai/phpwasm2go/p127.Fn17301
func Fn17301(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p128.Fn17303
func Fn17303(*base.Module, int32)

//go:linkname Fn17308 github.com/syumai/phpwasm2go/p119.Fn17308
func Fn17308(*base.Module, int32, int32) int32

//go:linkname Fn17310 github.com/syumai/phpwasm2go/p143.Fn17310
func Fn17310(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17313 github.com/syumai/phpwasm2go/p143.Fn17313
func Fn17313(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17328 github.com/syumai/phpwasm2go/p138.Fn17328
func Fn17328(*base.Module, int32, int32) int32

//go:linkname Fn17329 github.com/syumai/phpwasm2go/p136.Fn17329
func Fn17329(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17331 github.com/syumai/phpwasm2go/p138.Fn17331
func Fn17331(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17332 github.com/syumai/phpwasm2go/p135.Fn17332
func Fn17332(*base.Module, int32) int32

//go:linkname Fn17337 github.com/syumai/phpwasm2go/p129.Fn17337
func Fn17337(*base.Module, int32, int32, int32)

//go:linkname Fn17338 github.com/syumai/phpwasm2go/p128.Fn17338
func Fn17338(*base.Module, int32, int32, int32)

//go:linkname Fn17340 github.com/syumai/phpwasm2go/p137.Fn17340
func Fn17340(*base.Module, int32, int32, int32)

//go:linkname Fn17341 github.com/syumai/phpwasm2go/p118.Fn17341
func Fn17341(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17343 github.com/syumai/phpwasm2go/p134.Fn17343
func Fn17343(*base.Module, int32, int32)

//go:linkname Fn17346 github.com/syumai/phpwasm2go/p127.Fn17346
func Fn17346(*base.Module, int32, int32) int32

//go:linkname Fn17350 github.com/syumai/phpwasm2go/p139.Fn17350
func Fn17350(*base.Module, int32, int32, int32)

//go:linkname Fn17353 github.com/syumai/phpwasm2go/p140.Fn17353
func Fn17353(*base.Module, int32) int32

//go:linkname Fn17361 github.com/syumai/phpwasm2go/p141.Fn17361
func Fn17361(*base.Module, int32)

//go:linkname Fn17372 github.com/syumai/phpwasm2go/p139.Fn17372
func Fn17372(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17377 github.com/syumai/phpwasm2go/p122.Fn17377
func Fn17377(*base.Module, int32, int32, int32) int32

//go:linkname Fn17393 github.com/syumai/phpwasm2go/p91.Fn17393
func Fn17393(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17400 github.com/syumai/phpwasm2go/p106.Fn17400
func Fn17400(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17403 github.com/syumai/phpwasm2go/p133.Fn17403
func Fn17403(*base.Module, int32)

//go:linkname Fn17404 github.com/syumai/phpwasm2go/p109.Fn17404
func Fn17404(*base.Module, int32, int32, int32) int32

//go:linkname Fn17405 github.com/syumai/phpwasm2go/p131.Fn17405
func Fn17405(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17423 github.com/syumai/phpwasm2go/p109.Fn17423
func Fn17423(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17448 github.com/syumai/phpwasm2go/p102.Fn17448
func Fn17448(*base.Module, int32, int32, int32)

//go:linkname Fn17449 github.com/syumai/phpwasm2go/p135.Fn17449
func Fn17449(*base.Module, int32)

//go:linkname Fn17455 github.com/syumai/phpwasm2go/p140.Fn17455
func Fn17455(*base.Module, int32) int32

//go:linkname Fn17458 github.com/syumai/phpwasm2go/p111.Fn17458
func Fn17458(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17460 github.com/syumai/phpwasm2go/p110.Fn17460
func Fn17460(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17461 github.com/syumai/phpwasm2go/p143.Fn17461
func Fn17461(*base.Module, int32)

//go:linkname Fn17462 github.com/syumai/phpwasm2go/p136.Fn17462
func Fn17462(*base.Module, int32, int32) int32

//go:linkname Fn17465 github.com/syumai/phpwasm2go/p143.Fn17465
func Fn17465(*base.Module, int32) int32

//go:linkname Fn17467 github.com/syumai/phpwasm2go/p89.Fn17467
func Fn17467(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17478 github.com/syumai/phpwasm2go/p125.Fn17478
func Fn17478(*base.Module, int32) int32

//go:linkname Fn17480 github.com/syumai/phpwasm2go/p120.Fn17480
func Fn17480(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17481 github.com/syumai/phpwasm2go/p66.Fn17481
func Fn17481(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17490 github.com/syumai/phpwasm2go/p122.Fn17490
func Fn17490(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17511 github.com/syumai/phpwasm2go/p126.Fn17511
func Fn17511(*base.Module, int32) int32

//go:linkname Fn17512 github.com/syumai/phpwasm2go/p121.Fn17512
func Fn17512(*base.Module, int32, int32, int32) int32

//go:linkname Fn17513 github.com/syumai/phpwasm2go/p127.Fn17513
func Fn17513(*base.Module, int32, int32) int32

//go:linkname Fn17519 github.com/syumai/phpwasm2go/p116.Fn17519
func Fn17519(*base.Module, int32, int32) int32

//go:linkname Fn17523 github.com/syumai/phpwasm2go/p138.Fn17523
func Fn17523(*base.Module, int32) int32

//go:linkname Fn17526 github.com/syumai/phpwasm2go/p135.Fn17526
func Fn17526(*base.Module, int32)

//go:linkname Fn17529 github.com/syumai/phpwasm2go/p141.Fn17529
func Fn17529(*base.Module, int32, int32) int32

//go:linkname Fn17531 github.com/syumai/phpwasm2go/p140.Fn17531
func Fn17531(*base.Module, int32) int32

//go:linkname Fn17535 github.com/syumai/phpwasm2go/p136.Fn17535
func Fn17535(*base.Module, int32, int32, int32) int32

//go:linkname Fn17537 github.com/syumai/phpwasm2go/p70.Fn17537
func Fn17537(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17539 github.com/syumai/phpwasm2go/p114.Fn17539
func Fn17539(*base.Module, int32, int32) int32

//go:linkname Fn17540 github.com/syumai/phpwasm2go/p138.Fn17540
func Fn17540(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17551 github.com/syumai/phpwasm2go/p52.Fn17551
func Fn17551(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p91.Fn17562
func Fn17562(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17567 github.com/syumai/phpwasm2go/p121.Fn17567
func Fn17567(*base.Module, int32, int32, int32)

//go:linkname Fn17574 github.com/syumai/phpwasm2go/p91.Fn17574
func Fn17574(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24400 github.com/syumai/phpwasm2go/p133.Fn24400
func Fn24400(*base.Module, int32) int32

//go:linkname Fn24446 github.com/syumai/phpwasm2go/p74.Fn24446
func Fn24446(*base.Module, int32, int32) int32

//go:linkname Fn24541 github.com/syumai/phpwasm2go/p97.Fn24541
func Fn24541(*base.Module, int32, int32, int32) int32

//go:linkname Fn24544 github.com/syumai/phpwasm2go/p142.Fn24544
func Fn24544(*base.Module, int32, int32) int32

//go:linkname Fn24545 github.com/syumai/phpwasm2go/p114.Fn24545
func Fn24545(*base.Module, int32, int32) int32

//go:linkname Fn24546 github.com/syumai/phpwasm2go/p138.Fn24546
func Fn24546(*base.Module, int32, int32) int32

//go:linkname Fn24547 github.com/syumai/phpwasm2go/p113.Fn24547
func Fn24547(*base.Module, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24561 github.com/syumai/phpwasm2go/p68.Fn24561
func Fn24561(*base.Module, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24723 github.com/syumai/phpwasm2go/p119.Fn24723
func Fn24723(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24725 github.com/syumai/phpwasm2go/p137.Fn24725
func Fn24725(*base.Module, int32, int32, int32, int32, int32) int32
