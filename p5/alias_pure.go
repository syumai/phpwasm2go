//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn84 github.com/syumai/phpwasm2go/p142.Fn84
func Fn84(*base.Module, int32, int32, int32, int32)

//go:linkname Fn85 github.com/syumai/phpwasm2go/p136.Fn85
func Fn85(*base.Module, int32, int32)

//go:linkname Fn87 github.com/syumai/phpwasm2go/p137.Fn87
func Fn87(*base.Module, int32)

//go:linkname Fn88 github.com/syumai/phpwasm2go/p142.Fn88
func Fn88(*base.Module, int32, int32)

//go:linkname Fn108 github.com/syumai/phpwasm2go/p135.Fn108
func Fn108(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn332 github.com/syumai/phpwasm2go/p104.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn342 github.com/syumai/phpwasm2go/p139.Fn342
func Fn342(*base.Module, int32, int32) int32

//go:linkname Fn417 github.com/syumai/phpwasm2go/p138.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn418 github.com/syumai/phpwasm2go/p139.Fn418
func Fn418(*base.Module, int32, int32, int32, int32)

//go:linkname Fn419 github.com/syumai/phpwasm2go/p142.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn420 github.com/syumai/phpwasm2go/p77.Fn420
func Fn420(*base.Module, int32) int32

//go:linkname Fn422 github.com/syumai/phpwasm2go/p139.Fn422
func Fn422(*base.Module, int32, int32, float64, int32)

//go:linkname Fn565 github.com/syumai/phpwasm2go/p135.Fn565
func Fn565(*base.Module, int32, int32, int32)

//go:linkname Fn574 github.com/syumai/phpwasm2go/p141.Fn574
func Fn574(*base.Module, int32)

//go:linkname Fn766 github.com/syumai/phpwasm2go/p96.Fn766
func Fn766(*base.Module, int32) int32

//go:linkname Fn767 github.com/syumai/phpwasm2go/p53.Fn767
func Fn767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn768 github.com/syumai/phpwasm2go/p104.Fn768
func Fn768(*base.Module, int32, int32, int32, int32)

//go:linkname Fn786 github.com/syumai/phpwasm2go/p134.Fn786
func Fn786(*base.Module, int32, int32)

//go:linkname Fn836 github.com/syumai/phpwasm2go/p136.Fn836
func Fn836(*base.Module, int32)

//go:linkname Fn903 github.com/syumai/phpwasm2go/p141.Fn903
func Fn903(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1377 github.com/syumai/phpwasm2go/p111.Fn1377
func Fn1377(*base.Module)

//go:linkname Fn1378 github.com/syumai/phpwasm2go/p119.Fn1378
func Fn1378(*base.Module)

//go:linkname Fn1379 github.com/syumai/phpwasm2go/p138.Fn1379
func Fn1379(*base.Module)

//go:linkname Fn1437 github.com/syumai/phpwasm2go/p142.Fn1437
func Fn1437(*base.Module)

//go:linkname Fn1441 github.com/syumai/phpwasm2go/p122.Fn1441
func Fn1441(*base.Module, int32, int32) int32

//go:linkname Fn1443 github.com/syumai/phpwasm2go/p143.Fn1443
func Fn1443(*base.Module, int32, int32) int32

//go:linkname Fn1449 github.com/syumai/phpwasm2go/p108.Fn1449
func Fn1449(*base.Module, int32, int32, int32) int32

//go:linkname Fn1458 github.com/syumai/phpwasm2go/p129.Fn1458
func Fn1458(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1468 github.com/syumai/phpwasm2go/p133.Fn1468
func Fn1468(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3225 github.com/syumai/phpwasm2go/p127.Fn3225
func Fn3225(*base.Module, int32, int32, int32)

//go:linkname Fn3228 github.com/syumai/phpwasm2go/p52.Fn3228
func Fn3228(*base.Module, int32, int32, int32) int32

//go:linkname Fn4401 github.com/syumai/phpwasm2go/p116.Fn4401
func Fn4401(*base.Module, int32, int32) int32

//go:linkname Fn4495 github.com/syumai/phpwasm2go/p130.Fn4495
func Fn4495(*base.Module, int32, int32)

//go:linkname Fn4498 github.com/syumai/phpwasm2go/p141.Fn4498
func Fn4498(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p140.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4545 github.com/syumai/phpwasm2go/p97.Fn4545
func Fn4545(*base.Module, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4557 github.com/syumai/phpwasm2go/p130.Fn4557
func Fn4557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4569 github.com/syumai/phpwasm2go/p132.Fn4569
func Fn4569(*base.Module, int32)

//go:linkname Fn4572 github.com/syumai/phpwasm2go/p82.Fn4572
func Fn4572(*base.Module, int32)

//go:linkname Fn4597 github.com/syumai/phpwasm2go/p105.Fn4597
func Fn4597(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4621 github.com/syumai/phpwasm2go/p82.Fn4621
func Fn4621(*base.Module, int32, int32)

//go:linkname Fn4641 github.com/syumai/phpwasm2go/p143.Fn4641
func Fn4641(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4713 github.com/syumai/phpwasm2go/p96.Fn4713
func Fn4713(*base.Module, int32, int32) int32

//go:linkname Fn4749 github.com/syumai/phpwasm2go/p136.Fn4749
func Fn4749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4824 github.com/syumai/phpwasm2go/p135.Fn4824
func Fn4824(*base.Module, int32, int32, int32)

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p58.Fn5033
func Fn5033(*base.Module, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p142.Fn5039
func Fn5039(*base.Module, int32, int32) int32

//go:linkname Fn5041 github.com/syumai/phpwasm2go/p137.Fn5041
func Fn5041(*base.Module, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p136.Fn5043
func Fn5043(*base.Module, int32, int32) int32

//go:linkname Fn5053 github.com/syumai/phpwasm2go/p143.Fn5053
func Fn5053(*base.Module, int32, int32)

//go:linkname Fn12224 github.com/syumai/phpwasm2go/p12.Fn12224
func Fn12224(*base.Module, int32, int32, int32)

//go:linkname Fn12225 github.com/syumai/phpwasm2go/p94.Fn12225
func Fn12225(*base.Module, int32, int32)

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p18.Fn12226
func Fn12226(*base.Module, int32, int32)

//go:linkname Fn12229 github.com/syumai/phpwasm2go/p137.Fn12229
func Fn12229(*base.Module, int32, int32)

//go:linkname Fn12234 github.com/syumai/phpwasm2go/p12.Fn12234
func Fn12234(*base.Module) int32

//go:linkname Fn12235 github.com/syumai/phpwasm2go/p117.Fn12235
func Fn12235(*base.Module, int64) int32

//go:linkname Fn12236 github.com/syumai/phpwasm2go/p138.Fn12236
func Fn12236(*base.Module, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p112.Fn12237
func Fn12237(*base.Module, int32, int64) int32

//go:linkname Fn12240 github.com/syumai/phpwasm2go/p140.Fn12240
func Fn12240(*base.Module, int32) int64

//go:linkname Fn12241 github.com/syumai/phpwasm2go/p12.Fn12241
func Fn12241(*base.Module, int32) float64

//go:linkname Fn12242 github.com/syumai/phpwasm2go/p12.Fn12242
func Fn12242(*base.Module, int32, int32) int32

//go:linkname Fn12245 github.com/syumai/phpwasm2go/p122.Fn12245
func Fn12245(*base.Module, int32)

//go:linkname Fn12249 github.com/syumai/phpwasm2go/p12.Fn12249
func Fn12249(*base.Module, int32, int64) int32

//go:linkname Fn12250 github.com/syumai/phpwasm2go/p12.Fn12250
func Fn12250(*base.Module, int32, int32, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p129.Fn12251
func Fn12251(*base.Module, int32, int32)

//go:linkname Fn12252 github.com/syumai/phpwasm2go/p12.Fn12252
func Fn12252(*base.Module, int32) int32

//go:linkname Fn12255 github.com/syumai/phpwasm2go/p137.Fn12255
func Fn12255(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12256 github.com/syumai/phpwasm2go/p66.Fn12256
func Fn12256(*base.Module, int32, int32)

//go:linkname Fn12280 github.com/syumai/phpwasm2go/p62.Fn12280
func Fn12280(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12281 github.com/syumai/phpwasm2go/p120.Fn12281
func Fn12281(*base.Module, int32)

//go:linkname Fn12288 github.com/syumai/phpwasm2go/p12.Fn12288
func Fn12288(*base.Module, int32, int32, int32)

//go:linkname Fn12289 github.com/syumai/phpwasm2go/p12.Fn12289
func Fn12289(*base.Module, int32, int32, int32) int32

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p123.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12291 github.com/syumai/phpwasm2go/p142.Fn12291
func Fn12291(*base.Module, int32, int64)

//go:linkname Fn12292 github.com/syumai/phpwasm2go/p72.Fn12292
func Fn12292(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn12293 github.com/syumai/phpwasm2go/p140.Fn12293
func Fn12293(*base.Module, int32)

//go:linkname Fn12305 github.com/syumai/phpwasm2go/p123.Fn12305
func Fn12305(*base.Module, int32)

//go:linkname Fn12308 github.com/syumai/phpwasm2go/p54.Fn12308
func Fn12308(*base.Module, int32, int32) int32

//go:linkname Fn12309 github.com/syumai/phpwasm2go/p13.Fn12309
func Fn12309(*base.Module, int32, int32, int32) int32

//go:linkname Fn12310 github.com/syumai/phpwasm2go/p105.Fn12310
func Fn12310(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12311 github.com/syumai/phpwasm2go/p125.Fn12311
func Fn12311(*base.Module, int32, int32) int32

//go:linkname Fn12314 github.com/syumai/phpwasm2go/p128.Fn12314
func Fn12314(*base.Module, int32, int32, int32) int32

//go:linkname Fn12315 github.com/syumai/phpwasm2go/p110.Fn12315
func Fn12315(*base.Module, int32)

//go:linkname Fn12316 github.com/syumai/phpwasm2go/p75.Fn12316
func Fn12316(*base.Module, int32) int32

//go:linkname Fn12317 github.com/syumai/phpwasm2go/p82.Fn12317
func Fn12317(*base.Module, int32) int32

//go:linkname Fn12318 github.com/syumai/phpwasm2go/p61.Fn12318
func Fn12318(*base.Module, int32) int32

//go:linkname Fn12323 github.com/syumai/phpwasm2go/p76.Fn12323
func Fn12323(*base.Module, int32)

//go:linkname Fn12324 github.com/syumai/phpwasm2go/p123.Fn12324
func Fn12324(*base.Module, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p137.Fn12326
func Fn12326(*base.Module, int32) int32

//go:linkname Fn12335 github.com/syumai/phpwasm2go/p131.Fn12335
func Fn12335(*base.Module, int32, int32, int32) int32

//go:linkname Fn12336 github.com/syumai/phpwasm2go/p85.Fn12336
func Fn12336(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12338 github.com/syumai/phpwasm2go/p118.Fn12338
func Fn12338(*base.Module, int32) int32

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p105.Fn12340
func Fn12340(*base.Module, int32, int32, int32) int32

//go:linkname Fn12342 github.com/syumai/phpwasm2go/p102.Fn12342
func Fn12342(*base.Module, int32, int32)

//go:linkname Fn12343 github.com/syumai/phpwasm2go/p125.Fn12343
func Fn12343(*base.Module, int32)

//go:linkname Fn12344 github.com/syumai/phpwasm2go/p90.Fn12344
func Fn12344(*base.Module, int32)

//go:linkname Fn12348 github.com/syumai/phpwasm2go/p36.Fn12348
func Fn12348(*base.Module, int32) int32

//go:linkname Fn12349 github.com/syumai/phpwasm2go/p123.Fn12349
func Fn12349(*base.Module, int32)

//go:linkname Fn12351 github.com/syumai/phpwasm2go/p135.Fn12351
func Fn12351(*base.Module, int32) int32

//go:linkname Fn12352 github.com/syumai/phpwasm2go/p139.Fn12352
func Fn12352(*base.Module, int32) int32

//go:linkname Fn12360 github.com/syumai/phpwasm2go/p128.Fn12360
func Fn12360(*base.Module, int32) int32

//go:linkname Fn12365 github.com/syumai/phpwasm2go/p12.Fn12365
func Fn12365(*base.Module, int32, int32) int32

//go:linkname Fn12376 github.com/syumai/phpwasm2go/p139.Fn12376
func Fn12376(*base.Module, int32, int32) int32

//go:linkname Fn12378 github.com/syumai/phpwasm2go/p48.Fn12378
func Fn12378(*base.Module, int32) int32

//go:linkname Fn12379 github.com/syumai/phpwasm2go/p132.Fn12379
func Fn12379(*base.Module, int32, int32) int32

//go:linkname Fn12380 github.com/syumai/phpwasm2go/p138.Fn12380
func Fn12380(*base.Module, int32)

//go:linkname Fn12381 github.com/syumai/phpwasm2go/p122.Fn12381
func Fn12381(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12406 github.com/syumai/phpwasm2go/p115.Fn12406
func Fn12406(*base.Module, int32, int32)

//go:linkname Fn12408 github.com/syumai/phpwasm2go/p93.Fn12408
func Fn12408(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12412 github.com/syumai/phpwasm2go/p142.Fn12412
func Fn12412(*base.Module, int32, int32, int32) int32

//go:linkname Fn12421 github.com/syumai/phpwasm2go/p57.Fn12421
func Fn12421(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12422 github.com/syumai/phpwasm2go/p49.Fn12422
func Fn12422(*base.Module, int32, int32, int32) int32

//go:linkname Fn12424 github.com/syumai/phpwasm2go/p47.Fn12424
func Fn12424(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12425 github.com/syumai/phpwasm2go/p33.Fn12425
func Fn12425(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12427 github.com/syumai/phpwasm2go/p12.Fn12427
func Fn12427(*base.Module, int32, int64) int32

//go:linkname Fn12437 github.com/syumai/phpwasm2go/p60.Fn12437
func Fn12437(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12445 github.com/syumai/phpwasm2go/p118.Fn12445
func Fn12445(*base.Module, int32, int32, int32)

//go:linkname Fn12466 github.com/syumai/phpwasm2go/p60.Fn12466
func Fn12466(*base.Module, int32, int32, int32) int32

//go:linkname Fn12482 github.com/syumai/phpwasm2go/p71.Fn12482
func Fn12482(*base.Module, int32, int32, int32) int32

//go:linkname Fn12483 github.com/syumai/phpwasm2go/p118.Fn12483
func Fn12483(*base.Module, int32, int32)

//go:linkname Fn12489 github.com/syumai/phpwasm2go/p129.Fn12489
func Fn12489(*base.Module, int32, int32)

//go:linkname Fn12528 github.com/syumai/phpwasm2go/p63.Fn12528
func Fn12528(*base.Module, int32) int32

//go:linkname Fn12533 github.com/syumai/phpwasm2go/p96.Fn12533
func Fn12533(*base.Module, int32)

//go:linkname Fn12534 github.com/syumai/phpwasm2go/p134.Fn12534
func Fn12534(*base.Module, int32, int32, int32) int32

//go:linkname Fn12555 github.com/syumai/phpwasm2go/p109.Fn12555
func Fn12555(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12556 github.com/syumai/phpwasm2go/p43.Fn12556
func Fn12556(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12557 github.com/syumai/phpwasm2go/p139.Fn12557
func Fn12557(*base.Module, int32)

//go:linkname Fn12558 github.com/syumai/phpwasm2go/p49.Fn12558
func Fn12558(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12565 github.com/syumai/phpwasm2go/p101.Fn12565
func Fn12565(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12568 github.com/syumai/phpwasm2go/p136.Fn12568
func Fn12568(*base.Module, int32)

//go:linkname Fn12571 github.com/syumai/phpwasm2go/p125.Fn12571
func Fn12571(*base.Module, int32) int32

//go:linkname Fn12572 github.com/syumai/phpwasm2go/p72.Fn12572
func Fn12572(*base.Module, int32, int32)

//go:linkname Fn12573 github.com/syumai/phpwasm2go/p118.Fn12573
func Fn12573(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12574 github.com/syumai/phpwasm2go/p141.Fn12574
func Fn12574(*base.Module, int32) int32

//go:linkname Fn12575 github.com/syumai/phpwasm2go/p93.Fn12575
func Fn12575(*base.Module, int32, int32) int32

//go:linkname Fn12576 github.com/syumai/phpwasm2go/p110.Fn12576
func Fn12576(*base.Module, int32, int32)

//go:linkname Fn12578 github.com/syumai/phpwasm2go/p79.Fn12578
func Fn12578(*base.Module, int32, int32)

//go:linkname Fn12579 github.com/syumai/phpwasm2go/p105.Fn12579
func Fn12579(*base.Module, int32)

//go:linkname Fn12581 github.com/syumai/phpwasm2go/p82.Fn12581
func Fn12581(*base.Module, int32, int32, int32) int32

//go:linkname Fn12582 github.com/syumai/phpwasm2go/p123.Fn12582
func Fn12582(*base.Module, int32, int32, int32) int32

//go:linkname Fn12583 github.com/syumai/phpwasm2go/p110.Fn12583
func Fn12583(*base.Module, int32, int32) int32

//go:linkname Fn12586 github.com/syumai/phpwasm2go/p134.Fn12586
func Fn12586(*base.Module, int32, int32, int32) int32

//go:linkname Fn12588 github.com/syumai/phpwasm2go/p132.Fn12588
func Fn12588(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12589 github.com/syumai/phpwasm2go/p142.Fn12589
func Fn12589(*base.Module, int32)

//go:linkname Fn12590 github.com/syumai/phpwasm2go/p138.Fn12590
func Fn12590(*base.Module, int32, int32, int32)

//go:linkname Fn12591 github.com/syumai/phpwasm2go/p122.Fn12591
func Fn12591(*base.Module, int32) int32

//go:linkname Fn12592 github.com/syumai/phpwasm2go/p115.Fn12592
func Fn12592(*base.Module, int32, int32, int32)

//go:linkname Fn12593 github.com/syumai/phpwasm2go/p93.Fn12593
func Fn12593(*base.Module, int32, int32, int32) int32

//go:linkname Fn12594 github.com/syumai/phpwasm2go/p11.Fn12594
func Fn12594(*base.Module, int32, int32, int32) int32

//go:linkname Fn12595 github.com/syumai/phpwasm2go/p135.Fn12595
func Fn12595(*base.Module, int32) int32

//go:linkname Fn12596 github.com/syumai/phpwasm2go/p137.Fn12596
func Fn12596(*base.Module, int32) int32

//go:linkname Fn12598 github.com/syumai/phpwasm2go/p100.Fn12598
func Fn12598(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12600 github.com/syumai/phpwasm2go/p126.Fn12600
func Fn12600(*base.Module, int32) int32

//go:linkname Fn12601 github.com/syumai/phpwasm2go/p116.Fn12601
func Fn12601(*base.Module, int32, int64)

//go:linkname Fn12602 github.com/syumai/phpwasm2go/p70.Fn12602
func Fn12602(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12603 github.com/syumai/phpwasm2go/p66.Fn12603
func Fn12603(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12604 github.com/syumai/phpwasm2go/p114.Fn12604
func Fn12604(*base.Module, int32, int32, int32)

//go:linkname Fn12605 github.com/syumai/phpwasm2go/p50.Fn12605
func Fn12605(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn12606 github.com/syumai/phpwasm2go/p18.Fn12606
func Fn12606(*base.Module, int32, int32)

//go:linkname Fn12607 github.com/syumai/phpwasm2go/p102.Fn12607
func Fn12607(*base.Module, int32, int32)

//go:linkname Fn12608 github.com/syumai/phpwasm2go/p86.Fn12608
func Fn12608(*base.Module, int32, int32) int32

//go:linkname Fn12610 github.com/syumai/phpwasm2go/p68.Fn12610
func Fn12610(*base.Module, int32, int32, int32) int32

//go:linkname Fn12611 github.com/syumai/phpwasm2go/p129.Fn12611
func Fn12611(*base.Module, int32, int32, int32) int32

//go:linkname Fn12612 github.com/syumai/phpwasm2go/p51.Fn12612
func Fn12612(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12613 github.com/syumai/phpwasm2go/p54.Fn12613
func Fn12613(*base.Module, int32, int32, int32) int32

//go:linkname Fn12614 github.com/syumai/phpwasm2go/p59.Fn12614
func Fn12614(*base.Module, int32, int32) int32

//go:linkname Fn12615 github.com/syumai/phpwasm2go/p71.Fn12615
func Fn12615(*base.Module, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p40.Fn12616
func Fn12616(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12617 github.com/syumai/phpwasm2go/p93.Fn12617
func Fn12617(*base.Module, int32) int32

//go:linkname Fn12618 github.com/syumai/phpwasm2go/p58.Fn12618
func Fn12618(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p88.Fn12619
func Fn12619(*base.Module, int32) int32

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p82.Fn12620
func Fn12620(*base.Module, int32, int32) int32

//go:linkname Fn12621 github.com/syumai/phpwasm2go/p113.Fn12621
func Fn12621(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p106.Fn12622
func Fn12622(*base.Module, int32, int32, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p104.Fn12623
func Fn12623(*base.Module, int32, int32) int32

//go:linkname Fn12625 github.com/syumai/phpwasm2go/p130.Fn12625
func Fn12625(*base.Module, int32, int32) int32

//go:linkname Fn12626 github.com/syumai/phpwasm2go/p114.Fn12626
func Fn12626(*base.Module, int32, int32, int32)

//go:linkname Fn12629 github.com/syumai/phpwasm2go/p48.Fn12629
func Fn12629(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn12630 github.com/syumai/phpwasm2go/p119.Fn12630
func Fn12630(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12631 github.com/syumai/phpwasm2go/p116.Fn12631
func Fn12631(*base.Module, int32) int32

//go:linkname Fn12633 github.com/syumai/phpwasm2go/p141.Fn12633
func Fn12633(*base.Module, int32) int64

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p112.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12635 github.com/syumai/phpwasm2go/p18.Fn12635
func Fn12635(*base.Module, int32, int32)

//go:linkname Fn12652 github.com/syumai/phpwasm2go/p64.Fn12652
func Fn12652(*base.Module, int32, int32, int32) int32

//go:linkname Fn12653 github.com/syumai/phpwasm2go/p120.Fn12653
func Fn12653(*base.Module, int32, int32, int32)

//go:linkname Fn12659 github.com/syumai/phpwasm2go/p136.Fn12659
func Fn12659(*base.Module, int32, int32) int32

//go:linkname Fn12660 github.com/syumai/phpwasm2go/p137.Fn12660
func Fn12660(*base.Module, int32, int32, int32)

//go:linkname Fn12661 github.com/syumai/phpwasm2go/p123.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12662 github.com/syumai/phpwasm2go/p98.Fn12662
func Fn12662(*base.Module, int32, int32, int32) int32

//go:linkname Fn12664 github.com/syumai/phpwasm2go/p141.Fn12664
func Fn12664(*base.Module, int32) int32

//go:linkname Fn24287 github.com/syumai/phpwasm2go/p143.Fn24287
func Fn24287(*base.Module)

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32)

//go:linkname Fn24343 github.com/syumai/phpwasm2go/p92.Fn24343
func Fn24343(*base.Module, int32) int32

//go:linkname Fn24360 github.com/syumai/phpwasm2go/p142.Fn24360
func Fn24360(*base.Module, int32) int32

//go:linkname Fn24361 github.com/syumai/phpwasm2go/p143.Fn24361
func Fn24361(*base.Module, int32, int64, int32) int32

//go:linkname Fn24362 github.com/syumai/phpwasm2go/p40.Fn24362
func Fn24362(*base.Module, int32, int32) int32

//go:linkname Fn24364 github.com/syumai/phpwasm2go/p142.Fn24364
func Fn24364(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn24366 github.com/syumai/phpwasm2go/p142.Fn24366
func Fn24366(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24370 github.com/syumai/phpwasm2go/p121.Fn24370
func Fn24370(*base.Module, int32, int32, int32) int32

//go:linkname Fn24377 github.com/syumai/phpwasm2go/p88.Fn24377
func Fn24377(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24378 github.com/syumai/phpwasm2go/p142.Fn24378
func Fn24378(*base.Module)

//go:linkname Fn24428 github.com/syumai/phpwasm2go/p141.Fn24428
func Fn24428(*base.Module) int32

//go:linkname Fn24443 github.com/syumai/phpwasm2go/p141.Fn24443
func Fn24443(*base.Module, int32) int32

//go:linkname Fn24446 github.com/syumai/phpwasm2go/p74.Fn24446
func Fn24446(*base.Module, int32, int32) int32

//go:linkname Fn24487 github.com/syumai/phpwasm2go/p117.Fn24487
func Fn24487(*base.Module, int32, int32) int32

//go:linkname Fn24497 github.com/syumai/phpwasm2go/p136.Fn24497
func Fn24497(*base.Module, int32) int32

//go:linkname Fn24509 github.com/syumai/phpwasm2go/p142.Fn24509
func Fn24509(*base.Module, int32, int32, int32)

//go:linkname Fn24517 github.com/syumai/phpwasm2go/p123.Fn24517
func Fn24517(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24533 github.com/syumai/phpwasm2go/p84.Fn24533
func Fn24533(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24536 github.com/syumai/phpwasm2go/p143.Fn24536
func Fn24536(*base.Module, int32, int32, int32) int32

//go:linkname Fn24538 github.com/syumai/phpwasm2go/p143.Fn24538
func Fn24538(*base.Module, int32, int32)

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p30.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32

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

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p128.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p141.Fn24549
func Fn24549(*base.Module, int32) int32

//go:linkname Fn24551 github.com/syumai/phpwasm2go/p141.Fn24551
func Fn24551(*base.Module, int32, int32, int32)

//go:linkname Fn24552 github.com/syumai/phpwasm2go/p105.Fn24552
func Fn24552(*base.Module, int32, int32, int32) int32

//go:linkname Fn24553 github.com/syumai/phpwasm2go/p128.Fn24553
func Fn24553(*base.Module, int32) int32

//go:linkname Fn24555 github.com/syumai/phpwasm2go/p135.Fn24555
func Fn24555(*base.Module, int32, int32, int32) int32

//go:linkname Fn24557 github.com/syumai/phpwasm2go/p142.Fn24557
func Fn24557(*base.Module, int32, int32) int32

//go:linkname Fn24560 github.com/syumai/phpwasm2go/p127.Fn24560
func Fn24560(*base.Module, int32, int32) int32

//go:linkname Fn24565 github.com/syumai/phpwasm2go/p30.Fn24565
func Fn24565(*base.Module, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)

//go:linkname Fn24568 github.com/syumai/phpwasm2go/p76.Fn24568
func Fn24568(*base.Module, int32, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p63.Fn24569
func Fn24569(*base.Module, int32, int32)

//go:linkname Fn24830 github.com/syumai/phpwasm2go/p137.Fn24830
func Fn24830(*base.Module, int32, int32, int32) int32
