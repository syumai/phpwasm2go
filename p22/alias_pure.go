//go:build !arm64 && !amd64

package p22

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn6204 github.com/syumai/phpwasm2go/p146.Fn6204
func Fn6204(*base.Module, int32)

//go:linkname Fn6222 github.com/syumai/phpwasm2go/p124.Fn6222
func Fn6222(*base.Module, int32, int32, int32) int32

//go:linkname Fn6258 github.com/syumai/phpwasm2go/p129.Fn6258
func Fn6258(*base.Module, int32, int32, int32) int32

//go:linkname Fn6261 github.com/syumai/phpwasm2go/p71.Fn6261
func Fn6261(*base.Module, int32, int32) int32

//go:linkname Fn6265 github.com/syumai/phpwasm2go/p136.Fn6265
func Fn6265(*base.Module, int32, int32) int32

//go:linkname Fn6270 github.com/syumai/phpwasm2go/p141.Fn6270
func Fn6270(*base.Module, int32, int32, int32) int32

//go:linkname Fn6274 github.com/syumai/phpwasm2go/p70.Fn6274
func Fn6274(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6286 github.com/syumai/phpwasm2go/p133.Fn6286
func Fn6286(*base.Module, int32, int32, int32)

//go:linkname Fn6288 github.com/syumai/phpwasm2go/p144.Fn6288
func Fn6288(*base.Module, int32, int32, int32) int32

//go:linkname Fn6292 github.com/syumai/phpwasm2go/p74.Fn6292
func Fn6292(*base.Module, int32, int32, int32) int32

//go:linkname Fn6294 github.com/syumai/phpwasm2go/p46.Fn6294
func Fn6294(*base.Module, int32, int32) int32

//go:linkname Fn7695 github.com/syumai/phpwasm2go/p145.Fn7695
func Fn7695(*base.Module, int32, int32, int32) int32

//go:linkname Fn7953 github.com/syumai/phpwasm2go/p145.Fn7953
func Fn7953(*base.Module, int32, int32)

//go:linkname Fn8408 github.com/syumai/phpwasm2go/p135.Fn8408
func Fn8408(*base.Module, int32) int32

//go:linkname Fn8413 github.com/syumai/phpwasm2go/p152.Fn8413
func Fn8413(*base.Module, int32) int32

//go:linkname Fn8414 github.com/syumai/phpwasm2go/p149.Fn8414
func Fn8414(*base.Module, int32, int32)

//go:linkname Fn8415 github.com/syumai/phpwasm2go/p130.Fn8415
func Fn8415(*base.Module, int32, int32) int32

//go:linkname Fn8416 github.com/syumai/phpwasm2go/p113.Fn8416
func Fn8416(*base.Module, int32, int32) int32

//go:linkname Fn8423 github.com/syumai/phpwasm2go/p149.Fn8423
func Fn8423(*base.Module, int32, int32, int32)

//go:linkname Fn8431 github.com/syumai/phpwasm2go/p143.Fn8431
func Fn8431(*base.Module) int32

//go:linkname Fn8432 github.com/syumai/phpwasm2go/p148.Fn8432
func Fn8432(*base.Module, int32)

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9343 github.com/syumai/phpwasm2go/p126.Fn9343
func Fn9343(*base.Module, int32, int32, int32) int32

//go:linkname Fn9346 github.com/syumai/phpwasm2go/p149.Fn9346
func Fn9346(*base.Module, int32)

//go:linkname Fn9349 github.com/syumai/phpwasm2go/p147.Fn9349
func Fn9349(*base.Module, int32, int32)

//go:linkname Fn9350 github.com/syumai/phpwasm2go/p101.Fn9350
func Fn9350(*base.Module, int32) int32

//go:linkname Fn9351 github.com/syumai/phpwasm2go/p143.Fn9351
func Fn9351(*base.Module, int32)

//go:linkname Fn9378 github.com/syumai/phpwasm2go/p139.Fn9378
func Fn9378(*base.Module, int32) int32

//go:linkname Fn9429 github.com/syumai/phpwasm2go/p85.Fn9429
func Fn9429(*base.Module, int32, int32) int32

//go:linkname Fn9439 github.com/syumai/phpwasm2go/p144.Fn9439
func Fn9439(*base.Module, int32, int32, int32) int32

//go:linkname Fn9446 github.com/syumai/phpwasm2go/p152.Fn9446
func Fn9446(*base.Module, int32) int32

//go:linkname Fn9448 github.com/syumai/phpwasm2go/p101.Fn9448
func Fn9448(*base.Module, int32, int32, int32) int32

//go:linkname Fn9455 github.com/syumai/phpwasm2go/p108.Fn9455
func Fn9455(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9469 github.com/syumai/phpwasm2go/p77.Fn9469
func Fn9469(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9522 github.com/syumai/phpwasm2go/p147.Fn9522
func Fn9522(*base.Module, int32, int32, int32)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9553 github.com/syumai/phpwasm2go/p139.Fn9553
func Fn9553(*base.Module) int32

//go:linkname Fn9558 github.com/syumai/phpwasm2go/p138.Fn9558
func Fn9558(*base.Module) int32

//go:linkname Fn9567 github.com/syumai/phpwasm2go/p98.Fn9567
func Fn9567(*base.Module, int32) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p150.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p143.Fn9583
func Fn9583(*base.Module, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p145.Fn9584
func Fn9584(*base.Module, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32) int32

//go:linkname Fn9588 github.com/syumai/phpwasm2go/p149.Fn9588
func Fn9588(*base.Module, int32, int32, int32) int32

//go:linkname Fn9590 github.com/syumai/phpwasm2go/p149.Fn9590
func Fn9590(*base.Module, int32, int32, int32) int32

//go:linkname Fn9654 github.com/syumai/phpwasm2go/p93.Fn9654
func Fn9654(*base.Module, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p109.Fn9661
func Fn9661(*base.Module, int32, int32) int32

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p141.Fn9664
func Fn9664(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p150.Fn9708
func Fn9708(*base.Module, int32, int32, int32) int32

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p145.Fn9710
func Fn9710(*base.Module, int32, int32, int32)

//go:linkname Fn9720 github.com/syumai/phpwasm2go/p61.Fn9720
func Fn9720(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p101.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p126.Fn9960
func Fn9960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p150.Fn10206
func Fn10206(*base.Module, int32, int32) int32

//go:linkname Fn10207 github.com/syumai/phpwasm2go/p144.Fn10207
func Fn10207(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p84.Fn10214
func Fn10214(*base.Module, int32, int32, int32) int32

//go:linkname Fn10215 github.com/syumai/phpwasm2go/p150.Fn10215
func Fn10215(*base.Module, int32) int32

//go:linkname Fn10275 github.com/syumai/phpwasm2go/p140.Fn10275
func Fn10275(*base.Module, int32, int32)

//go:linkname Fn10280 github.com/syumai/phpwasm2go/p151.Fn10280
func Fn10280(*base.Module, int32, int32, int32) int32

//go:linkname Fn10281 github.com/syumai/phpwasm2go/p134.Fn10281
func Fn10281(*base.Module, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11442 github.com/syumai/phpwasm2go/p136.Fn11442
func Fn11442(*base.Module, int32) int32

//go:linkname Fn11446 github.com/syumai/phpwasm2go/p122.Fn11446
func Fn11446(*base.Module, int32, int32, int32) int32

//go:linkname Fn11452 github.com/syumai/phpwasm2go/p87.Fn11452
func Fn11452(*base.Module, int32)

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p117.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11470 github.com/syumai/phpwasm2go/p114.Fn11470
func Fn11470(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p119.Fn11475
func Fn11475(*base.Module, int32, int32) int32

//go:linkname Fn11476 github.com/syumai/phpwasm2go/p115.Fn11476
func Fn11476(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11477 github.com/syumai/phpwasm2go/p111.Fn11477
func Fn11477(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11488 github.com/syumai/phpwasm2go/p97.Fn11488
func Fn11488(*base.Module, int32, int32, int32) int32

//go:linkname Fn11490 github.com/syumai/phpwasm2go/p100.Fn11490
func Fn11490(*base.Module, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p104.Fn11494
func Fn11494(*base.Module, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p88.Fn11496
func Fn11496(*base.Module, int32, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p94.Fn11497
func Fn11497(*base.Module, int32, int32) int32

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p93.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11501 github.com/syumai/phpwasm2go/p97.Fn11501
func Fn11501(*base.Module, int32)

//go:linkname Fn11503 github.com/syumai/phpwasm2go/p87.Fn11503
func Fn11503(*base.Module, int32, int32)

//go:linkname Fn11504 github.com/syumai/phpwasm2go/p87.Fn11504
func Fn11504(*base.Module, int32, int32, int32)

//go:linkname Fn11510 github.com/syumai/phpwasm2go/p138.Fn11510
func Fn11510(*base.Module, int32, int32) int32

//go:linkname Fn11702 github.com/syumai/phpwasm2go/p149.Fn11702
func Fn11702(*base.Module, int32) int32

//go:linkname Fn11726 github.com/syumai/phpwasm2go/p143.Fn11726
func Fn11726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11810 github.com/syumai/phpwasm2go/p145.Fn11810
func Fn11810(*base.Module, int32, int32) int32

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p83.Fn11862
func Fn11862(*base.Module, int32)

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12008 github.com/syumai/phpwasm2go/p149.Fn12008
func Fn12008(*base.Module, int32, int32) int32

//go:linkname Fn12012 github.com/syumai/phpwasm2go/p35.Fn12012
func Fn12012(*base.Module, int32, int32) float64

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12041 github.com/syumai/phpwasm2go/p139.Fn12041
func Fn12041(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn13990 github.com/syumai/phpwasm2go/p148.Fn13990
func Fn13990(*base.Module, int32)

//go:linkname Fn14000 github.com/syumai/phpwasm2go/p120.Fn14000
func Fn14000(*base.Module, int32) int32

//go:linkname Fn14044 github.com/syumai/phpwasm2go/p133.Fn14044
func Fn14044(*base.Module, int32)

//go:linkname Fn14049 github.com/syumai/phpwasm2go/p147.Fn14049
func Fn14049(*base.Module, int32) int32

//go:linkname Fn14057 github.com/syumai/phpwasm2go/p135.Fn14057
func Fn14057(*base.Module, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p118.Fn14115
func Fn14115(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p13.Fn14124
func Fn14124(*base.Module, int32, int64) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14126 github.com/syumai/phpwasm2go/p144.Fn14126
func Fn14126(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14131 github.com/syumai/phpwasm2go/p31.Fn14131
func Fn14131(*base.Module, int32, int32)

//go:linkname Fn14148 github.com/syumai/phpwasm2go/p141.Fn14148
func Fn14148(*base.Module, int32, int32) int32

//go:linkname Fn14149 github.com/syumai/phpwasm2go/p91.Fn14149
func Fn14149(*base.Module, int32, int32) int32

//go:linkname Fn14161 github.com/syumai/phpwasm2go/p71.Fn14161
func Fn14161(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14183 github.com/syumai/phpwasm2go/p84.Fn14183
func Fn14183(*base.Module, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14399 github.com/syumai/phpwasm2go/p144.Fn14399
func Fn14399(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p127.Fn14471
func Fn14471(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p147.Fn14493
func Fn14493(*base.Module, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p145.Fn14537
func Fn14537(*base.Module, int32, int32, int32) int32

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14562 github.com/syumai/phpwasm2go/p136.Fn14562
func Fn14562(*base.Module, int32, int32, int32) int32

//go:linkname Fn14588 github.com/syumai/phpwasm2go/p130.Fn14588
func Fn14588(*base.Module, int32, int32, int32) int32

//go:linkname Fn14600 github.com/syumai/phpwasm2go/p148.Fn14600
func Fn14600(*base.Module, int32, int32)

//go:linkname Fn14608 github.com/syumai/phpwasm2go/p101.Fn14608
func Fn14608(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14613 github.com/syumai/phpwasm2go/p66.Fn14613
func Fn14613(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14632 github.com/syumai/phpwasm2go/p103.Fn14632
func Fn14632(*base.Module, int32) int32

//go:linkname Fn14639 github.com/syumai/phpwasm2go/p82.Fn14639
func Fn14639(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14658 github.com/syumai/phpwasm2go/p125.Fn14658
func Fn14658(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14674 github.com/syumai/phpwasm2go/p141.Fn14674
func Fn14674(*base.Module, int32, int32, int32)

//go:linkname Fn14677 github.com/syumai/phpwasm2go/p131.Fn14677
func Fn14677(*base.Module, int32, int32, int32)

//go:linkname Fn14699 github.com/syumai/phpwasm2go/p99.Fn14699
func Fn14699(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14700 github.com/syumai/phpwasm2go/p99.Fn14700
func Fn14700(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14702 github.com/syumai/phpwasm2go/p138.Fn14702
func Fn14702(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14703 github.com/syumai/phpwasm2go/p61.Fn14703
func Fn14703(*base.Module, int32, int32) int32

//go:linkname Fn14704 github.com/syumai/phpwasm2go/p121.Fn14704
func Fn14704(*base.Module, int32, int32, int32) int32

//go:linkname Fn14705 github.com/syumai/phpwasm2go/p128.Fn14705
func Fn14705(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14706 github.com/syumai/phpwasm2go/p98.Fn14706
func Fn14706(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14707 github.com/syumai/phpwasm2go/p102.Fn14707
func Fn14707(*base.Module, int32, int32, int32) int32

//go:linkname Fn14708 github.com/syumai/phpwasm2go/p145.Fn14708
func Fn14708(*base.Module, int32, int32, int32)

//go:linkname Fn14709 github.com/syumai/phpwasm2go/p37.Fn14709
func Fn14709(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14710 github.com/syumai/phpwasm2go/p93.Fn14710
func Fn14710(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p120.Fn14711
func Fn14711(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14712 github.com/syumai/phpwasm2go/p65.Fn14712
func Fn14712(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14714 github.com/syumai/phpwasm2go/p139.Fn14714
func Fn14714(*base.Module, int32) int32

//go:linkname Fn14715 github.com/syumai/phpwasm2go/p105.Fn14715
func Fn14715(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14716 github.com/syumai/phpwasm2go/p127.Fn14716
func Fn14716(*base.Module, int32, int32) int32

//go:linkname Fn14744 github.com/syumai/phpwasm2go/p127.Fn14744
func Fn14744(*base.Module, int32, int32, int32) int32

//go:linkname Fn14762 github.com/syumai/phpwasm2go/p139.Fn14762
func Fn14762(*base.Module, int32, int32, int32)

//go:linkname Fn14763 github.com/syumai/phpwasm2go/p104.Fn14763
func Fn14763(*base.Module, int32, int32, int32) int32

//go:linkname Fn14796 github.com/syumai/phpwasm2go/p47.Fn14796
func Fn14796(*base.Module, int32, int32) int64

//go:linkname Fn14810 github.com/syumai/phpwasm2go/p47.Fn14810
func Fn14810(*base.Module, int32, int32) int64

//go:linkname Fn14811 github.com/syumai/phpwasm2go/p120.Fn14811
func Fn14811(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn24849 github.com/syumai/phpwasm2go/p85.Fn24849
func Fn24849(*base.Module, int32, int32) int64

//go:linkname Fn25176 github.com/syumai/phpwasm2go/p145.Fn25176
func Fn25176(*base.Module, int32, int32)

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int64, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p120.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
