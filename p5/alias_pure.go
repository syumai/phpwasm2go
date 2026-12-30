//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn86 github.com/syumai/phpwasm2go/p142.Fn86
func Fn86(*base.Module, int32, int32, int32, int32)

//go:linkname Fn87 github.com/syumai/phpwasm2go/p136.Fn87
func Fn87(*base.Module, int32, int32)

//go:linkname Fn89 github.com/syumai/phpwasm2go/p137.Fn89
func Fn89(*base.Module, int32)

//go:linkname Fn90 github.com/syumai/phpwasm2go/p142.Fn90
func Fn90(*base.Module, int32, int32)

//go:linkname Fn110 github.com/syumai/phpwasm2go/p135.Fn110
func Fn110(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn334 github.com/syumai/phpwasm2go/p104.Fn334
func Fn334(*base.Module, int32, int32, int32)

//go:linkname Fn344 github.com/syumai/phpwasm2go/p139.Fn344
func Fn344(*base.Module, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn420 github.com/syumai/phpwasm2go/p139.Fn420
func Fn420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn421 github.com/syumai/phpwasm2go/p142.Fn421
func Fn421(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn422 github.com/syumai/phpwasm2go/p77.Fn422
func Fn422(*base.Module, int32) int32

//go:linkname Fn424 github.com/syumai/phpwasm2go/p139.Fn424
func Fn424(*base.Module, int32, int32, float64, int32)

//go:linkname Fn567 github.com/syumai/phpwasm2go/p135.Fn567
func Fn567(*base.Module, int32, int32, int32)

//go:linkname Fn576 github.com/syumai/phpwasm2go/p141.Fn576
func Fn576(*base.Module, int32)

//go:linkname Fn768 github.com/syumai/phpwasm2go/p96.Fn768
func Fn768(*base.Module, int32) int32

//go:linkname Fn769 github.com/syumai/phpwasm2go/p53.Fn769
func Fn769(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn770 github.com/syumai/phpwasm2go/p104.Fn770
func Fn770(*base.Module, int32, int32, int32, int32)

//go:linkname Fn788 github.com/syumai/phpwasm2go/p134.Fn788
func Fn788(*base.Module, int32, int32)

//go:linkname Fn838 github.com/syumai/phpwasm2go/p136.Fn838
func Fn838(*base.Module, int32)

//go:linkname Fn905 github.com/syumai/phpwasm2go/p141.Fn905
func Fn905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1379 github.com/syumai/phpwasm2go/p111.Fn1379
func Fn1379(*base.Module)

//go:linkname Fn1380 github.com/syumai/phpwasm2go/p119.Fn1380
func Fn1380(*base.Module)

//go:linkname Fn1381 github.com/syumai/phpwasm2go/p138.Fn1381
func Fn1381(*base.Module)

//go:linkname Fn1439 github.com/syumai/phpwasm2go/p142.Fn1439
func Fn1439(*base.Module)

//go:linkname Fn1443 github.com/syumai/phpwasm2go/p122.Fn1443
func Fn1443(*base.Module, int32, int32) int32

//go:linkname Fn1445 github.com/syumai/phpwasm2go/p143.Fn1445
func Fn1445(*base.Module, int32, int32) int32

//go:linkname Fn1451 github.com/syumai/phpwasm2go/p108.Fn1451
func Fn1451(*base.Module, int32, int32, int32) int32

//go:linkname Fn1460 github.com/syumai/phpwasm2go/p129.Fn1460
func Fn1460(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1470 github.com/syumai/phpwasm2go/p133.Fn1470
func Fn1470(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3227 github.com/syumai/phpwasm2go/p127.Fn3227
func Fn3227(*base.Module, int32, int32, int32)

//go:linkname Fn3230 github.com/syumai/phpwasm2go/p52.Fn3230
func Fn3230(*base.Module, int32, int32, int32) int32

//go:linkname Fn4403 github.com/syumai/phpwasm2go/p116.Fn4403
func Fn4403(*base.Module, int32, int32) int32

//go:linkname Fn4497 github.com/syumai/phpwasm2go/p130.Fn4497
func Fn4497(*base.Module, int32, int32)

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4547 github.com/syumai/phpwasm2go/p97.Fn4547
func Fn4547(*base.Module, int32, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4571 github.com/syumai/phpwasm2go/p132.Fn4571
func Fn4571(*base.Module, int32)

//go:linkname Fn4574 github.com/syumai/phpwasm2go/p82.Fn4574
func Fn4574(*base.Module, int32)

//go:linkname Fn4599 github.com/syumai/phpwasm2go/p105.Fn4599
func Fn4599(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4623 github.com/syumai/phpwasm2go/p82.Fn4623
func Fn4623(*base.Module, int32, int32)

//go:linkname Fn4643 github.com/syumai/phpwasm2go/p143.Fn4643
func Fn4643(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4715 github.com/syumai/phpwasm2go/p96.Fn4715
func Fn4715(*base.Module, int32, int32) int32

//go:linkname Fn4751 github.com/syumai/phpwasm2go/p136.Fn4751
func Fn4751(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4826 github.com/syumai/phpwasm2go/p135.Fn4826
func Fn4826(*base.Module, int32, int32, int32)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p58.Fn5035
func Fn5035(*base.Module, int32, int32) int32

//go:linkname Fn5041 github.com/syumai/phpwasm2go/p142.Fn5041
func Fn5041(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p137.Fn5043
func Fn5043(*base.Module, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p136.Fn5044
func Fn5044(*base.Module, int32, int32) int32

//go:linkname Fn5045 github.com/syumai/phpwasm2go/p136.Fn5045
func Fn5045(*base.Module, int32, int32) int32

//go:linkname Fn5055 github.com/syumai/phpwasm2go/p143.Fn5055
func Fn5055(*base.Module, int32, int32)

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p12.Fn12226
func Fn12226(*base.Module, int32, int32, int32)

//go:linkname Fn12227 github.com/syumai/phpwasm2go/p94.Fn12227
func Fn12227(*base.Module, int32, int32)

//go:linkname Fn12228 github.com/syumai/phpwasm2go/p18.Fn12228
func Fn12228(*base.Module, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12236 github.com/syumai/phpwasm2go/p12.Fn12236
func Fn12236(*base.Module) int32

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12238 github.com/syumai/phpwasm2go/p138.Fn12238
func Fn12238(*base.Module, int32)

//go:linkname Fn12239 github.com/syumai/phpwasm2go/p112.Fn12239
func Fn12239(*base.Module, int32, int64) int32

//go:linkname Fn12242 github.com/syumai/phpwasm2go/p140.Fn12242
func Fn12242(*base.Module, int32) int64

//go:linkname Fn12243 github.com/syumai/phpwasm2go/p12.Fn12243
func Fn12243(*base.Module, int32) float64

//go:linkname Fn12244 github.com/syumai/phpwasm2go/p12.Fn12244
func Fn12244(*base.Module, int32, int32) int32

//go:linkname Fn12247 github.com/syumai/phpwasm2go/p122.Fn12247
func Fn12247(*base.Module, int32)

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12252 github.com/syumai/phpwasm2go/p12.Fn12252
func Fn12252(*base.Module, int32, int32, int64) int32

//go:linkname Fn12253 github.com/syumai/phpwasm2go/p129.Fn12253
func Fn12253(*base.Module, int32, int32)

//go:linkname Fn12254 github.com/syumai/phpwasm2go/p12.Fn12254
func Fn12254(*base.Module, int32) int32

//go:linkname Fn12257 github.com/syumai/phpwasm2go/p137.Fn12257
func Fn12257(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12258 github.com/syumai/phpwasm2go/p66.Fn12258
func Fn12258(*base.Module, int32, int32)

//go:linkname Fn12282 github.com/syumai/phpwasm2go/p62.Fn12282
func Fn12282(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12283 github.com/syumai/phpwasm2go/p120.Fn12283
func Fn12283(*base.Module, int32)

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12291 github.com/syumai/phpwasm2go/p12.Fn12291
func Fn12291(*base.Module, int32, int32, int32) int32

//go:linkname Fn12292 github.com/syumai/phpwasm2go/p123.Fn12292
func Fn12292(*base.Module, int32, int32, int32)

//go:linkname Fn12293 github.com/syumai/phpwasm2go/p142.Fn12293
func Fn12293(*base.Module, int32, int64)

//go:linkname Fn12294 github.com/syumai/phpwasm2go/p76.Fn12294
func Fn12294(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn12295 github.com/syumai/phpwasm2go/p140.Fn12295
func Fn12295(*base.Module, int32)

//go:linkname Fn12307 github.com/syumai/phpwasm2go/p123.Fn12307
func Fn12307(*base.Module, int32)

//go:linkname Fn12310 github.com/syumai/phpwasm2go/p54.Fn12310
func Fn12310(*base.Module, int32, int32) int32

//go:linkname Fn12311 github.com/syumai/phpwasm2go/p13.Fn12311
func Fn12311(*base.Module, int32, int32, int32) int32

//go:linkname Fn12312 github.com/syumai/phpwasm2go/p105.Fn12312
func Fn12312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12313 github.com/syumai/phpwasm2go/p125.Fn12313
func Fn12313(*base.Module, int32, int32) int32

//go:linkname Fn12316 github.com/syumai/phpwasm2go/p128.Fn12316
func Fn12316(*base.Module, int32, int32, int32) int32

//go:linkname Fn12317 github.com/syumai/phpwasm2go/p110.Fn12317
func Fn12317(*base.Module, int32)

//go:linkname Fn12318 github.com/syumai/phpwasm2go/p75.Fn12318
func Fn12318(*base.Module, int32) int32

//go:linkname Fn12319 github.com/syumai/phpwasm2go/p82.Fn12319
func Fn12319(*base.Module, int32) int32

//go:linkname Fn12320 github.com/syumai/phpwasm2go/p61.Fn12320
func Fn12320(*base.Module, int32) int32

//go:linkname Fn12325 github.com/syumai/phpwasm2go/p76.Fn12325
func Fn12325(*base.Module, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p123.Fn12326
func Fn12326(*base.Module, int32)

//go:linkname Fn12328 github.com/syumai/phpwasm2go/p137.Fn12328
func Fn12328(*base.Module, int32) int32

//go:linkname Fn12337 github.com/syumai/phpwasm2go/p131.Fn12337
func Fn12337(*base.Module, int32, int32, int32) int32

//go:linkname Fn12338 github.com/syumai/phpwasm2go/p85.Fn12338
func Fn12338(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p118.Fn12340
func Fn12340(*base.Module, int32) int32

//go:linkname Fn12342 github.com/syumai/phpwasm2go/p105.Fn12342
func Fn12342(*base.Module, int32, int32, int32) int32

//go:linkname Fn12344 github.com/syumai/phpwasm2go/p102.Fn12344
func Fn12344(*base.Module, int32, int32)

//go:linkname Fn12345 github.com/syumai/phpwasm2go/p125.Fn12345
func Fn12345(*base.Module, int32)

//go:linkname Fn12346 github.com/syumai/phpwasm2go/p90.Fn12346
func Fn12346(*base.Module, int32)

//go:linkname Fn12350 github.com/syumai/phpwasm2go/p36.Fn12350
func Fn12350(*base.Module, int32) int32

//go:linkname Fn12351 github.com/syumai/phpwasm2go/p123.Fn12351
func Fn12351(*base.Module, int32)

//go:linkname Fn12353 github.com/syumai/phpwasm2go/p135.Fn12353
func Fn12353(*base.Module, int32) int32

//go:linkname Fn12354 github.com/syumai/phpwasm2go/p139.Fn12354
func Fn12354(*base.Module, int32) int32

//go:linkname Fn12362 github.com/syumai/phpwasm2go/p128.Fn12362
func Fn12362(*base.Module, int32) int32

//go:linkname Fn12367 github.com/syumai/phpwasm2go/p12.Fn12367
func Fn12367(*base.Module, int32, int32) int32

//go:linkname Fn12378 github.com/syumai/phpwasm2go/p139.Fn12378
func Fn12378(*base.Module, int32, int32) int32

//go:linkname Fn12380 github.com/syumai/phpwasm2go/p48.Fn12380
func Fn12380(*base.Module, int32) int32

//go:linkname Fn12381 github.com/syumai/phpwasm2go/p132.Fn12381
func Fn12381(*base.Module, int32, int32) int32

//go:linkname Fn12382 github.com/syumai/phpwasm2go/p138.Fn12382
func Fn12382(*base.Module, int32)

//go:linkname Fn12383 github.com/syumai/phpwasm2go/p122.Fn12383
func Fn12383(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12408 github.com/syumai/phpwasm2go/p115.Fn12408
func Fn12408(*base.Module, int32, int32)

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p94.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12414 github.com/syumai/phpwasm2go/p142.Fn12414
func Fn12414(*base.Module, int32, int32, int32) int32

//go:linkname Fn12423 github.com/syumai/phpwasm2go/p57.Fn12423
func Fn12423(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12424 github.com/syumai/phpwasm2go/p49.Fn12424
func Fn12424(*base.Module, int32, int32, int32) int32

//go:linkname Fn12426 github.com/syumai/phpwasm2go/p47.Fn12426
func Fn12426(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12427 github.com/syumai/phpwasm2go/p33.Fn12427
func Fn12427(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12429 github.com/syumai/phpwasm2go/p12.Fn12429
func Fn12429(*base.Module, int32, int64) int32

//go:linkname Fn12439 github.com/syumai/phpwasm2go/p60.Fn12439
func Fn12439(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12447 github.com/syumai/phpwasm2go/p118.Fn12447
func Fn12447(*base.Module, int32, int32, int32)

//go:linkname Fn12468 github.com/syumai/phpwasm2go/p60.Fn12468
func Fn12468(*base.Module, int32, int32, int32) int32

//go:linkname Fn12484 github.com/syumai/phpwasm2go/p71.Fn12484
func Fn12484(*base.Module, int32, int32, int32) int32

//go:linkname Fn12485 github.com/syumai/phpwasm2go/p118.Fn12485
func Fn12485(*base.Module, int32, int32)

//go:linkname Fn12491 github.com/syumai/phpwasm2go/p129.Fn12491
func Fn12491(*base.Module, int32, int32)

//go:linkname Fn12530 github.com/syumai/phpwasm2go/p63.Fn12530
func Fn12530(*base.Module, int32) int32

//go:linkname Fn12535 github.com/syumai/phpwasm2go/p96.Fn12535
func Fn12535(*base.Module, int32)

//go:linkname Fn12536 github.com/syumai/phpwasm2go/p134.Fn12536
func Fn12536(*base.Module, int32, int32, int32) int32

//go:linkname Fn12557 github.com/syumai/phpwasm2go/p109.Fn12557
func Fn12557(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12558 github.com/syumai/phpwasm2go/p43.Fn12558
func Fn12558(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12559 github.com/syumai/phpwasm2go/p139.Fn12559
func Fn12559(*base.Module, int32)

//go:linkname Fn12560 github.com/syumai/phpwasm2go/p49.Fn12560
func Fn12560(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12567 github.com/syumai/phpwasm2go/p101.Fn12567
func Fn12567(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12570 github.com/syumai/phpwasm2go/p136.Fn12570
func Fn12570(*base.Module, int32)

//go:linkname Fn12573 github.com/syumai/phpwasm2go/p125.Fn12573
func Fn12573(*base.Module, int32) int32

//go:linkname Fn12574 github.com/syumai/phpwasm2go/p72.Fn12574
func Fn12574(*base.Module, int32, int32)

//go:linkname Fn12575 github.com/syumai/phpwasm2go/p118.Fn12575
func Fn12575(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12576 github.com/syumai/phpwasm2go/p141.Fn12576
func Fn12576(*base.Module, int32) int32

//go:linkname Fn12577 github.com/syumai/phpwasm2go/p93.Fn12577
func Fn12577(*base.Module, int32, int32) int32

//go:linkname Fn12578 github.com/syumai/phpwasm2go/p110.Fn12578
func Fn12578(*base.Module, int32, int32)

//go:linkname Fn12580 github.com/syumai/phpwasm2go/p79.Fn12580
func Fn12580(*base.Module, int32, int32)

//go:linkname Fn12581 github.com/syumai/phpwasm2go/p106.Fn12581
func Fn12581(*base.Module, int32)

//go:linkname Fn12583 github.com/syumai/phpwasm2go/p82.Fn12583
func Fn12583(*base.Module, int32, int32, int32) int32

//go:linkname Fn12584 github.com/syumai/phpwasm2go/p123.Fn12584
func Fn12584(*base.Module, int32, int32, int32) int32

//go:linkname Fn12585 github.com/syumai/phpwasm2go/p110.Fn12585
func Fn12585(*base.Module, int32, int32) int32

//go:linkname Fn12588 github.com/syumai/phpwasm2go/p134.Fn12588
func Fn12588(*base.Module, int32, int32, int32) int32

//go:linkname Fn12590 github.com/syumai/phpwasm2go/p132.Fn12590
func Fn12590(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12591 github.com/syumai/phpwasm2go/p142.Fn12591
func Fn12591(*base.Module, int32)

//go:linkname Fn12592 github.com/syumai/phpwasm2go/p138.Fn12592
func Fn12592(*base.Module, int32, int32, int32)

//go:linkname Fn12593 github.com/syumai/phpwasm2go/p122.Fn12593
func Fn12593(*base.Module, int32) int32

//go:linkname Fn12594 github.com/syumai/phpwasm2go/p115.Fn12594
func Fn12594(*base.Module, int32, int32, int32)

//go:linkname Fn12595 github.com/syumai/phpwasm2go/p93.Fn12595
func Fn12595(*base.Module, int32, int32, int32) int32

//go:linkname Fn12596 github.com/syumai/phpwasm2go/p11.Fn12596
func Fn12596(*base.Module, int32, int32, int32) int32

//go:linkname Fn12597 github.com/syumai/phpwasm2go/p135.Fn12597
func Fn12597(*base.Module, int32) int32

//go:linkname Fn12598 github.com/syumai/phpwasm2go/p137.Fn12598
func Fn12598(*base.Module, int32) int32

//go:linkname Fn12600 github.com/syumai/phpwasm2go/p100.Fn12600
func Fn12600(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12602 github.com/syumai/phpwasm2go/p126.Fn12602
func Fn12602(*base.Module, int32) int32

//go:linkname Fn12603 github.com/syumai/phpwasm2go/p116.Fn12603
func Fn12603(*base.Module, int32, int64)

//go:linkname Fn12604 github.com/syumai/phpwasm2go/p70.Fn12604
func Fn12604(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12605 github.com/syumai/phpwasm2go/p66.Fn12605
func Fn12605(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12606 github.com/syumai/phpwasm2go/p114.Fn12606
func Fn12606(*base.Module, int32, int32, int32)

//go:linkname Fn12607 github.com/syumai/phpwasm2go/p50.Fn12607
func Fn12607(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn12608 github.com/syumai/phpwasm2go/p18.Fn12608
func Fn12608(*base.Module, int32, int32)

//go:linkname Fn12609 github.com/syumai/phpwasm2go/p102.Fn12609
func Fn12609(*base.Module, int32, int32)

//go:linkname Fn12610 github.com/syumai/phpwasm2go/p86.Fn12610
func Fn12610(*base.Module, int32, int32) int32

//go:linkname Fn12612 github.com/syumai/phpwasm2go/p68.Fn12612
func Fn12612(*base.Module, int32, int32, int32) int32

//go:linkname Fn12613 github.com/syumai/phpwasm2go/p129.Fn12613
func Fn12613(*base.Module, int32, int32, int32) int32

//go:linkname Fn12614 github.com/syumai/phpwasm2go/p51.Fn12614
func Fn12614(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12615 github.com/syumai/phpwasm2go/p54.Fn12615
func Fn12615(*base.Module, int32, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p59.Fn12616
func Fn12616(*base.Module, int32, int32) int32

//go:linkname Fn12617 github.com/syumai/phpwasm2go/p71.Fn12617
func Fn12617(*base.Module, int32) int32

//go:linkname Fn12618 github.com/syumai/phpwasm2go/p40.Fn12618
func Fn12618(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p93.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p58.Fn12620
func Fn12620(*base.Module, int32, int32) int32

//go:linkname Fn12621 github.com/syumai/phpwasm2go/p88.Fn12621
func Fn12621(*base.Module, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p82.Fn12622
func Fn12622(*base.Module, int32, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p113.Fn12623
func Fn12623(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12624 github.com/syumai/phpwasm2go/p106.Fn12624
func Fn12624(*base.Module, int32, int32, int32) int32

//go:linkname Fn12625 github.com/syumai/phpwasm2go/p104.Fn12625
func Fn12625(*base.Module, int32, int32) int32

//go:linkname Fn12627 github.com/syumai/phpwasm2go/p130.Fn12627
func Fn12627(*base.Module, int32, int32) int32

//go:linkname Fn12628 github.com/syumai/phpwasm2go/p114.Fn12628
func Fn12628(*base.Module, int32, int32, int32)

//go:linkname Fn12631 github.com/syumai/phpwasm2go/p48.Fn12631
func Fn12631(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn12632 github.com/syumai/phpwasm2go/p119.Fn12632
func Fn12632(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p116.Fn12633
func Fn12633(*base.Module, int32) int32

//go:linkname Fn12635 github.com/syumai/phpwasm2go/p141.Fn12635
func Fn12635(*base.Module, int32) int64

//go:linkname Fn12636 github.com/syumai/phpwasm2go/p112.Fn12636
func Fn12636(*base.Module, int32, int32) int32

//go:linkname Fn12637 github.com/syumai/phpwasm2go/p18.Fn12637
func Fn12637(*base.Module, int32, int32)

//go:linkname Fn12654 github.com/syumai/phpwasm2go/p64.Fn12654
func Fn12654(*base.Module, int32, int32, int32) int32

//go:linkname Fn12655 github.com/syumai/phpwasm2go/p120.Fn12655
func Fn12655(*base.Module, int32, int32, int32)

//go:linkname Fn12661 github.com/syumai/phpwasm2go/p136.Fn12661
func Fn12661(*base.Module, int32, int32) int32

//go:linkname Fn12662 github.com/syumai/phpwasm2go/p137.Fn12662
func Fn12662(*base.Module, int32, int32, int32)

//go:linkname Fn12663 github.com/syumai/phpwasm2go/p123.Fn12663
func Fn12663(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12664 github.com/syumai/phpwasm2go/p98.Fn12664
func Fn12664(*base.Module, int32, int32, int32) int32

//go:linkname Fn12666 github.com/syumai/phpwasm2go/p141.Fn12666
func Fn12666(*base.Module, int32) int32

//go:linkname Fn24289 github.com/syumai/phpwasm2go/p143.Fn24289
func Fn24289(*base.Module)

//go:linkname Fn24344 github.com/syumai/phpwasm2go/p142.Fn24344
func Fn24344(*base.Module, int32, int32)

//go:linkname Fn24346 github.com/syumai/phpwasm2go/p92.Fn24346
func Fn24346(*base.Module, int32) int32

//go:linkname Fn24363 github.com/syumai/phpwasm2go/p142.Fn24363
func Fn24363(*base.Module, int32) int32

//go:linkname Fn24364 github.com/syumai/phpwasm2go/p143.Fn24364
func Fn24364(*base.Module, int32, int64, int32) int32

//go:linkname Fn24365 github.com/syumai/phpwasm2go/p40.Fn24365
func Fn24365(*base.Module, int32, int32) int32

//go:linkname Fn24367 github.com/syumai/phpwasm2go/p142.Fn24367
func Fn24367(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn24369 github.com/syumai/phpwasm2go/p142.Fn24369
func Fn24369(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24373 github.com/syumai/phpwasm2go/p121.Fn24373
func Fn24373(*base.Module, int32, int32, int32) int32

//go:linkname Fn24380 github.com/syumai/phpwasm2go/p88.Fn24380
func Fn24380(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24381 github.com/syumai/phpwasm2go/p142.Fn24381
func Fn24381(*base.Module)

//go:linkname Fn24431 github.com/syumai/phpwasm2go/p141.Fn24431
func Fn24431(*base.Module) int32

//go:linkname Fn24446 github.com/syumai/phpwasm2go/p141.Fn24446
func Fn24446(*base.Module, int32) int32

//go:linkname Fn24449 github.com/syumai/phpwasm2go/p74.Fn24449
func Fn24449(*base.Module, int32, int32) int32

//go:linkname Fn24490 github.com/syumai/phpwasm2go/p117.Fn24490
func Fn24490(*base.Module, int32, int32) int32

//go:linkname Fn24500 github.com/syumai/phpwasm2go/p136.Fn24500
func Fn24500(*base.Module, int32) int32

//go:linkname Fn24512 github.com/syumai/phpwasm2go/p142.Fn24512
func Fn24512(*base.Module, int32, int32, int32)

//go:linkname Fn24520 github.com/syumai/phpwasm2go/p123.Fn24520
func Fn24520(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24536 github.com/syumai/phpwasm2go/p84.Fn24536
func Fn24536(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p143.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32

//go:linkname Fn24541 github.com/syumai/phpwasm2go/p143.Fn24541
func Fn24541(*base.Module, int32, int32)

//go:linkname Fn24542 github.com/syumai/phpwasm2go/p30.Fn24542
func Fn24542(*base.Module, int32, int32, int32) int32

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

//go:linkname Fn24551 github.com/syumai/phpwasm2go/p128.Fn24551
func Fn24551(*base.Module, int32, int32) int32

//go:linkname Fn24552 github.com/syumai/phpwasm2go/p141.Fn24552
func Fn24552(*base.Module, int32) int32

//go:linkname Fn24554 github.com/syumai/phpwasm2go/p141.Fn24554
func Fn24554(*base.Module, int32, int32, int32)

//go:linkname Fn24555 github.com/syumai/phpwasm2go/p105.Fn24555
func Fn24555(*base.Module, int32, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24558 github.com/syumai/phpwasm2go/p135.Fn24558
func Fn24558(*base.Module, int32, int32, int32) int32

//go:linkname Fn24560 github.com/syumai/phpwasm2go/p142.Fn24560
func Fn24560(*base.Module, int32, int32) int32

//go:linkname Fn24563 github.com/syumai/phpwasm2go/p127.Fn24563
func Fn24563(*base.Module, int32, int32) int32

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p30.Fn24568
func Fn24568(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24571 github.com/syumai/phpwasm2go/p76.Fn24571
func Fn24571(*base.Module, int32, int32) int32

//go:linkname Fn24572 github.com/syumai/phpwasm2go/p63.Fn24572
func Fn24572(*base.Module, int32, int32)

//go:linkname Fn24833 github.com/syumai/phpwasm2go/p137.Fn24833
func Fn24833(*base.Module, int32, int32, int32) int32
