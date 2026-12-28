//go:build !arm64 && !amd64

package p22

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn6200 github.com/syumai/phpwasm2go/p146.Fn6200
func Fn6200(*base.Module, int32)

//go:linkname Fn6218 github.com/syumai/phpwasm2go/p124.Fn6218
func Fn6218(*base.Module, int32, int32, int32) int32

//go:linkname Fn6254 github.com/syumai/phpwasm2go/p129.Fn6254
func Fn6254(*base.Module, int32, int32, int32) int32

//go:linkname Fn6257 github.com/syumai/phpwasm2go/p71.Fn6257
func Fn6257(*base.Module, int32, int32) int32

//go:linkname Fn6261 github.com/syumai/phpwasm2go/p136.Fn6261
func Fn6261(*base.Module, int32, int32) int32

//go:linkname Fn6266 github.com/syumai/phpwasm2go/p141.Fn6266
func Fn6266(*base.Module, int32, int32, int32) int32

//go:linkname Fn6270 github.com/syumai/phpwasm2go/p70.Fn6270
func Fn6270(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6282 github.com/syumai/phpwasm2go/p133.Fn6282
func Fn6282(*base.Module, int32, int32, int32)

//go:linkname Fn6284 github.com/syumai/phpwasm2go/p144.Fn6284
func Fn6284(*base.Module, int32, int32, int32) int32

//go:linkname Fn6288 github.com/syumai/phpwasm2go/p74.Fn6288
func Fn6288(*base.Module, int32, int32, int32) int32

//go:linkname Fn6290 github.com/syumai/phpwasm2go/p46.Fn6290
func Fn6290(*base.Module, int32, int32) int32

//go:linkname Fn7691 github.com/syumai/phpwasm2go/p145.Fn7691
func Fn7691(*base.Module, int32, int32, int32) int32

//go:linkname Fn7949 github.com/syumai/phpwasm2go/p145.Fn7949
func Fn7949(*base.Module, int32, int32)

//go:linkname Fn8404 github.com/syumai/phpwasm2go/p135.Fn8404
func Fn8404(*base.Module, int32) int32

//go:linkname Fn8409 github.com/syumai/phpwasm2go/p152.Fn8409
func Fn8409(*base.Module, int32) int32

//go:linkname Fn8410 github.com/syumai/phpwasm2go/p149.Fn8410
func Fn8410(*base.Module, int32, int32)

//go:linkname Fn8411 github.com/syumai/phpwasm2go/p130.Fn8411
func Fn8411(*base.Module, int32, int32) int32

//go:linkname Fn8412 github.com/syumai/phpwasm2go/p113.Fn8412
func Fn8412(*base.Module, int32, int32) int32

//go:linkname Fn8419 github.com/syumai/phpwasm2go/p149.Fn8419
func Fn8419(*base.Module, int32, int32, int32)

//go:linkname Fn8427 github.com/syumai/phpwasm2go/p143.Fn8427
func Fn8427(*base.Module) int32

//go:linkname Fn8428 github.com/syumai/phpwasm2go/p148.Fn8428
func Fn8428(*base.Module, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9339 github.com/syumai/phpwasm2go/p126.Fn9339
func Fn9339(*base.Module, int32, int32, int32) int32

//go:linkname Fn9342 github.com/syumai/phpwasm2go/p149.Fn9342
func Fn9342(*base.Module, int32)

//go:linkname Fn9345 github.com/syumai/phpwasm2go/p147.Fn9345
func Fn9345(*base.Module, int32, int32)

//go:linkname Fn9346 github.com/syumai/phpwasm2go/p101.Fn9346
func Fn9346(*base.Module, int32) int32

//go:linkname Fn9347 github.com/syumai/phpwasm2go/p143.Fn9347
func Fn9347(*base.Module, int32)

//go:linkname Fn9374 github.com/syumai/phpwasm2go/p139.Fn9374
func Fn9374(*base.Module, int32) int32

//go:linkname Fn9425 github.com/syumai/phpwasm2go/p85.Fn9425
func Fn9425(*base.Module, int32, int32) int32

//go:linkname Fn9435 github.com/syumai/phpwasm2go/p144.Fn9435
func Fn9435(*base.Module, int32, int32, int32) int32

//go:linkname Fn9442 github.com/syumai/phpwasm2go/p152.Fn9442
func Fn9442(*base.Module, int32) int32

//go:linkname Fn9444 github.com/syumai/phpwasm2go/p101.Fn9444
func Fn9444(*base.Module, int32, int32, int32) int32

//go:linkname Fn9451 github.com/syumai/phpwasm2go/p108.Fn9451
func Fn9451(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9465 github.com/syumai/phpwasm2go/p77.Fn9465
func Fn9465(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9518 github.com/syumai/phpwasm2go/p147.Fn9518
func Fn9518(*base.Module, int32, int32, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9547 github.com/syumai/phpwasm2go/p139.Fn9547
func Fn9547(*base.Module) int32

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9554 github.com/syumai/phpwasm2go/p138.Fn9554
func Fn9554(*base.Module) int32

//go:linkname Fn9563 github.com/syumai/phpwasm2go/p138.Fn9563
func Fn9563(*base.Module, int32) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9578 github.com/syumai/phpwasm2go/p150.Fn9578
func Fn9578(*base.Module, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p143.Fn9579
func Fn9579(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p145.Fn9580
func Fn9580(*base.Module, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p149.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p149.Fn9584
func Fn9584(*base.Module, int32, int32, int32) int32

//go:linkname Fn9586 github.com/syumai/phpwasm2go/p149.Fn9586
func Fn9586(*base.Module, int32, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p93.Fn9650
func Fn9650(*base.Module, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p109.Fn9657
func Fn9657(*base.Module, int32, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p141.Fn9660
func Fn9660(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9704 github.com/syumai/phpwasm2go/p150.Fn9704
func Fn9704(*base.Module, int32, int32, int32) int32

//go:linkname Fn9706 github.com/syumai/phpwasm2go/p145.Fn9706
func Fn9706(*base.Module, int32, int32, int32)

//go:linkname Fn9716 github.com/syumai/phpwasm2go/p61.Fn9716
func Fn9716(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/phpwasm2go/p101.Fn9729
func Fn9729(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10202 github.com/syumai/phpwasm2go/p150.Fn10202
func Fn10202(*base.Module, int32, int32) int32

//go:linkname Fn10203 github.com/syumai/phpwasm2go/p144.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p84.Fn10210
func Fn10210(*base.Module, int32, int32, int32) int32

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p151.Fn10211
func Fn10211(*base.Module, int32) int32

//go:linkname Fn10271 github.com/syumai/phpwasm2go/p140.Fn10271
func Fn10271(*base.Module, int32, int32)

//go:linkname Fn10276 github.com/syumai/phpwasm2go/p151.Fn10276
func Fn10276(*base.Module, int32, int32, int32) int32

//go:linkname Fn10277 github.com/syumai/phpwasm2go/p134.Fn10277
func Fn10277(*base.Module, int32, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p136.Fn11438
func Fn11438(*base.Module, int32) int32

//go:linkname Fn11442 github.com/syumai/phpwasm2go/p122.Fn11442
func Fn11442(*base.Module, int32, int32, int32) int32

//go:linkname Fn11448 github.com/syumai/phpwasm2go/p87.Fn11448
func Fn11448(*base.Module, int32)

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p117.Fn11465
func Fn11465(*base.Module, int32, int32, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p114.Fn11466
func Fn11466(*base.Module, int32, int32, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p119.Fn11471
func Fn11471(*base.Module, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p115.Fn11472
func Fn11472(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11473 github.com/syumai/phpwasm2go/p111.Fn11473
func Fn11473(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11484 github.com/syumai/phpwasm2go/p97.Fn11484
func Fn11484(*base.Module, int32, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p99.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11490 github.com/syumai/phpwasm2go/p104.Fn11490
func Fn11490(*base.Module, int32, int32) int32

//go:linkname Fn11492 github.com/syumai/phpwasm2go/p88.Fn11492
func Fn11492(*base.Module, int32, int32, int32) int32

//go:linkname Fn11493 github.com/syumai/phpwasm2go/p94.Fn11493
func Fn11493(*base.Module, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p93.Fn11496
func Fn11496(*base.Module, int32)

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p97.Fn11497
func Fn11497(*base.Module, int32)

//go:linkname Fn11499 github.com/syumai/phpwasm2go/p87.Fn11499
func Fn11499(*base.Module, int32, int32)

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p87.Fn11500
func Fn11500(*base.Module, int32, int32, int32)

//go:linkname Fn11506 github.com/syumai/phpwasm2go/p142.Fn11506
func Fn11506(*base.Module, int32, int32) int32

//go:linkname Fn11698 github.com/syumai/phpwasm2go/p150.Fn11698
func Fn11698(*base.Module, int32) int32

//go:linkname Fn11722 github.com/syumai/phpwasm2go/p143.Fn11722
func Fn11722(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p145.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11858 github.com/syumai/phpwasm2go/p83.Fn11858
func Fn11858(*base.Module, int32)

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12004 github.com/syumai/phpwasm2go/p149.Fn12004
func Fn12004(*base.Module, int32, int32) int32

//go:linkname Fn12008 github.com/syumai/phpwasm2go/p35.Fn12008
func Fn12008(*base.Module, int32, int32) float64

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p139.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13986 github.com/syumai/phpwasm2go/p148.Fn13986
func Fn13986(*base.Module, int32)

//go:linkname Fn13996 github.com/syumai/phpwasm2go/p120.Fn13996
func Fn13996(*base.Module, int32) int32

//go:linkname Fn14040 github.com/syumai/phpwasm2go/p133.Fn14040
func Fn14040(*base.Module, int32)

//go:linkname Fn14045 github.com/syumai/phpwasm2go/p147.Fn14045
func Fn14045(*base.Module, int32) int32

//go:linkname Fn14053 github.com/syumai/phpwasm2go/p135.Fn14053
func Fn14053(*base.Module, int32) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p118.Fn14111
func Fn14111(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14120 github.com/syumai/phpwasm2go/p13.Fn14120
func Fn14120(*base.Module, int32, int64) int32

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p144.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14122 github.com/syumai/phpwasm2go/p144.Fn14122
func Fn14122(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p31.Fn14127
func Fn14127(*base.Module, int32, int32)

//go:linkname Fn14144 github.com/syumai/phpwasm2go/p141.Fn14144
func Fn14144(*base.Module, int32, int32) int32

//go:linkname Fn14145 github.com/syumai/phpwasm2go/p91.Fn14145
func Fn14145(*base.Module, int32, int32) int32

//go:linkname Fn14157 github.com/syumai/phpwasm2go/p71.Fn14157
func Fn14157(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14179 github.com/syumai/phpwasm2go/p84.Fn14179
func Fn14179(*base.Module, int32, int32) int32

//go:linkname Fn14394 github.com/syumai/phpwasm2go/p144.Fn14394
func Fn14394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14395 github.com/syumai/phpwasm2go/p144.Fn14395
func Fn14395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14467 github.com/syumai/phpwasm2go/p127.Fn14467
func Fn14467(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p147.Fn14489
func Fn14489(*base.Module, int32, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p130.Fn14527
func Fn14527(*base.Module, int32, int32, int32)

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p145.Fn14533
func Fn14533(*base.Module, int32, int32, int32) int32

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p15.Fn14547
func Fn14547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14558 github.com/syumai/phpwasm2go/p136.Fn14558
func Fn14558(*base.Module, int32, int32, int32) int32

//go:linkname Fn14584 github.com/syumai/phpwasm2go/p130.Fn14584
func Fn14584(*base.Module, int32, int32, int32) int32

//go:linkname Fn14596 github.com/syumai/phpwasm2go/p148.Fn14596
func Fn14596(*base.Module, int32, int32)

//go:linkname Fn14604 github.com/syumai/phpwasm2go/p101.Fn14604
func Fn14604(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14609 github.com/syumai/phpwasm2go/p66.Fn14609
func Fn14609(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14628 github.com/syumai/phpwasm2go/p103.Fn14628
func Fn14628(*base.Module, int32) int32

//go:linkname Fn14635 github.com/syumai/phpwasm2go/p82.Fn14635
func Fn14635(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14654 github.com/syumai/phpwasm2go/p125.Fn14654
func Fn14654(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14670 github.com/syumai/phpwasm2go/p141.Fn14670
func Fn14670(*base.Module, int32, int32, int32)

//go:linkname Fn14673 github.com/syumai/phpwasm2go/p131.Fn14673
func Fn14673(*base.Module, int32, int32, int32)

//go:linkname Fn14695 github.com/syumai/phpwasm2go/p99.Fn14695
func Fn14695(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14696 github.com/syumai/phpwasm2go/p99.Fn14696
func Fn14696(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14698 github.com/syumai/phpwasm2go/p138.Fn14698
func Fn14698(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14699 github.com/syumai/phpwasm2go/p61.Fn14699
func Fn14699(*base.Module, int32, int32) int32

//go:linkname Fn14700 github.com/syumai/phpwasm2go/p121.Fn14700
func Fn14700(*base.Module, int32, int32, int32) int32

//go:linkname Fn14701 github.com/syumai/phpwasm2go/p128.Fn14701
func Fn14701(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14702 github.com/syumai/phpwasm2go/p98.Fn14702
func Fn14702(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14703 github.com/syumai/phpwasm2go/p102.Fn14703
func Fn14703(*base.Module, int32, int32, int32) int32

//go:linkname Fn14704 github.com/syumai/phpwasm2go/p145.Fn14704
func Fn14704(*base.Module, int32, int32, int32)

//go:linkname Fn14705 github.com/syumai/phpwasm2go/p37.Fn14705
func Fn14705(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14706 github.com/syumai/phpwasm2go/p93.Fn14706
func Fn14706(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14707 github.com/syumai/phpwasm2go/p120.Fn14707
func Fn14707(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14708 github.com/syumai/phpwasm2go/p65.Fn14708
func Fn14708(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14710 github.com/syumai/phpwasm2go/p139.Fn14710
func Fn14710(*base.Module, int32) int32

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p105.Fn14711
func Fn14711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14712 github.com/syumai/phpwasm2go/p127.Fn14712
func Fn14712(*base.Module, int32, int32) int32

//go:linkname Fn14740 github.com/syumai/phpwasm2go/p127.Fn14740
func Fn14740(*base.Module, int32, int32, int32) int32

//go:linkname Fn14758 github.com/syumai/phpwasm2go/p139.Fn14758
func Fn14758(*base.Module, int32, int32, int32)

//go:linkname Fn14759 github.com/syumai/phpwasm2go/p104.Fn14759
func Fn14759(*base.Module, int32, int32, int32) int32

//go:linkname Fn14792 github.com/syumai/phpwasm2go/p47.Fn14792
func Fn14792(*base.Module, int32, int32) int64

//go:linkname Fn14806 github.com/syumai/phpwasm2go/p47.Fn14806
func Fn14806(*base.Module, int32, int32) int64

//go:linkname Fn14807 github.com/syumai/phpwasm2go/p120.Fn14807
func Fn14807(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn24845 github.com/syumai/phpwasm2go/p85.Fn24845
func Fn24845(*base.Module, int32, int32) int64

//go:linkname Fn25172 github.com/syumai/phpwasm2go/p145.Fn25172
func Fn25172(*base.Module, int32, int32)

//go:linkname Fn26087 github.com/syumai/phpwasm2go/p151.Fn26087
func Fn26087(*base.Module, int32, int64, int32) int32

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p120.Fn26269
func Fn26269(*base.Module, int32, int32, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
