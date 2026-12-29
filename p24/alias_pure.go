//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1470 github.com/syumai/phpwasm2go/p151.Fn1470
func Fn1470(*base.Module, int32)

//go:linkname Fn2036 github.com/syumai/phpwasm2go/p148.Fn2036
func Fn2036(*base.Module, int32) int32

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p152.Fn2074
func Fn2074(*base.Module) int32

//go:linkname Fn2075 github.com/syumai/phpwasm2go/p150.Fn2075
func Fn2075(*base.Module, int32)

//go:linkname Fn2078 github.com/syumai/phpwasm2go/p152.Fn2078
func Fn2078(*base.Module) int32

//go:linkname Fn2083 github.com/syumai/phpwasm2go/p142.Fn2083
func Fn2083(*base.Module, int32)

//go:linkname Fn2102 github.com/syumai/phpwasm2go/p140.Fn2102
func Fn2102(*base.Module, int32, int32)

//go:linkname Fn2103 github.com/syumai/phpwasm2go/p139.Fn2103
func Fn2103(*base.Module, int32, int32) int64

//go:linkname Fn2104 github.com/syumai/phpwasm2go/p138.Fn2104
func Fn2104(*base.Module, int32, int32) int64

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p140.Fn9571
func Fn9571(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9608 github.com/syumai/phpwasm2go/p142.Fn9608
func Fn9608(*base.Module, int32, int32)

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p5.Fn9610
func Fn9610(*base.Module, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p109.Fn9661
func Fn9661(*base.Module, int32, int32) int32

//go:linkname Fn9684 github.com/syumai/phpwasm2go/p108.Fn9684
func Fn9684(*base.Module, int32, int32, int32) int32

//go:linkname Fn9745 github.com/syumai/phpwasm2go/p148.Fn9745
func Fn9745(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9776 github.com/syumai/phpwasm2go/p140.Fn9776
func Fn9776(*base.Module, int32, int32) int32

//go:linkname Fn9914 github.com/syumai/phpwasm2go/p148.Fn9914
func Fn9914(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9926 github.com/syumai/phpwasm2go/p150.Fn9926
func Fn9926(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10133 github.com/syumai/phpwasm2go/p89.Fn10133
func Fn10133(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10134 github.com/syumai/phpwasm2go/p102.Fn10134
func Fn10134(*base.Module, int32, int32, int32) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p131.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10215 github.com/syumai/phpwasm2go/p150.Fn10215
func Fn10215(*base.Module, int32) int32

//go:linkname Fn10229 github.com/syumai/phpwasm2go/p129.Fn10229
func Fn10229(*base.Module, int32) int32

//go:linkname Fn10230 github.com/syumai/phpwasm2go/p138.Fn10230
func Fn10230(*base.Module, int32, int32)

//go:linkname Fn10239 github.com/syumai/phpwasm2go/p149.Fn10239
func Fn10239(*base.Module, int32)

//go:linkname Fn10257 github.com/syumai/phpwasm2go/p144.Fn10257
func Fn10257(*base.Module, int32, int32) int32

//go:linkname Fn10258 github.com/syumai/phpwasm2go/p151.Fn10258
func Fn10258(*base.Module, int32)

//go:linkname Fn10259 github.com/syumai/phpwasm2go/p135.Fn10259
func Fn10259(*base.Module, int32, int32) int32

//go:linkname Fn10260 github.com/syumai/phpwasm2go/p151.Fn10260
func Fn10260(*base.Module, int32)

//go:linkname Fn10261 github.com/syumai/phpwasm2go/p151.Fn10261
func Fn10261(*base.Module, int32, int32)

//go:linkname Fn10262 github.com/syumai/phpwasm2go/p148.Fn10262
func Fn10262(*base.Module, int32)

//go:linkname Fn10266 github.com/syumai/phpwasm2go/p151.Fn10266
func Fn10266(*base.Module, int32, int32)

//go:linkname Fn10267 github.com/syumai/phpwasm2go/p151.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10268 github.com/syumai/phpwasm2go/p151.Fn10268
func Fn10268(*base.Module, int32)

//go:linkname Fn10269 github.com/syumai/phpwasm2go/p103.Fn10269
func Fn10269(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10270 github.com/syumai/phpwasm2go/p102.Fn10270
func Fn10270(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10284 github.com/syumai/phpwasm2go/p126.Fn10284
func Fn10284(*base.Module, int32) int32

//go:linkname Fn10285 github.com/syumai/phpwasm2go/p126.Fn10285
func Fn10285(*base.Module, int32, int32) int32

//go:linkname Fn10293 github.com/syumai/phpwasm2go/p92.Fn10293
func Fn10293(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11435 github.com/syumai/phpwasm2go/p145.Fn11435
func Fn11435(*base.Module, int32, int32) int32

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11469 github.com/syumai/phpwasm2go/p117.Fn11469
func Fn11469(*base.Module, int32, int32, int32) int32

//go:linkname Fn11470 github.com/syumai/phpwasm2go/p114.Fn11470
func Fn11470(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11475 github.com/syumai/phpwasm2go/p119.Fn11475
func Fn11475(*base.Module, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p104.Fn11485
func Fn11485(*base.Module, int32, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p97.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11490 github.com/syumai/phpwasm2go/p100.Fn11490
func Fn11490(*base.Module, int32, int32) int32

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p93.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11528 github.com/syumai/phpwasm2go/p121.Fn11528
func Fn11528(*base.Module, int32) int32

//go:linkname Fn11529 github.com/syumai/phpwasm2go/p105.Fn11529
func Fn11529(*base.Module, int32, int32) int32

//go:linkname Fn11750 github.com/syumai/phpwasm2go/p119.Fn11750
func Fn11750(*base.Module, int32) int32

//go:linkname Fn11792 github.com/syumai/phpwasm2go/p143.Fn11792
func Fn11792(*base.Module, int32, int32, int32)

//go:linkname Fn11793 github.com/syumai/phpwasm2go/p148.Fn11793
func Fn11793(*base.Module, int32)

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p150.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p128.Fn11809
func Fn11809(*base.Module, int32)

//go:linkname Fn11811 github.com/syumai/phpwasm2go/p145.Fn11811
func Fn11811(*base.Module, int32, int32)

//go:linkname Fn11817 github.com/syumai/phpwasm2go/p143.Fn11817
func Fn11817(*base.Module, int32) int32

//go:linkname Fn11850 github.com/syumai/phpwasm2go/p87.Fn11850
func Fn11850(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11857 github.com/syumai/phpwasm2go/p102.Fn11857
func Fn11857(*base.Module, int32, int32) int32

//go:linkname Fn11860 github.com/syumai/phpwasm2go/p149.Fn11860
func Fn11860(*base.Module, int32)

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p149.Fn11865
func Fn11865(*base.Module, int32) int32

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p127.Fn11869
func Fn11869(*base.Module, int32) float64

//go:linkname Fn11870 github.com/syumai/phpwasm2go/p124.Fn11870
func Fn11870(*base.Module, int32) int32

//go:linkname Fn11871 github.com/syumai/phpwasm2go/p80.Fn11871
func Fn11871(*base.Module, int32, int32, int32) int32

//go:linkname Fn11876 github.com/syumai/phpwasm2go/p83.Fn11876
func Fn11876(*base.Module, int32, int32, int32) int32

//go:linkname Fn11884 github.com/syumai/phpwasm2go/p134.Fn11884
func Fn11884(*base.Module, int32) int32

//go:linkname Fn11913 github.com/syumai/phpwasm2go/p150.Fn11913
func Fn11913(*base.Module, int32, int32, int32) int32

//go:linkname Fn11914 github.com/syumai/phpwasm2go/p150.Fn11914
func Fn11914(*base.Module, int32, int32, int32) int32

//go:linkname Fn11937 github.com/syumai/phpwasm2go/p35.Fn11937
func Fn11937(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12041 github.com/syumai/phpwasm2go/p139.Fn12041
func Fn12041(*base.Module, int32)

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p148.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn13313 github.com/syumai/phpwasm2go/p142.Fn13313
func Fn13313(*base.Module, int32, int32)

//go:linkname Fn13329 github.com/syumai/phpwasm2go/p147.Fn13329
func Fn13329(*base.Module, int32, int32) int32

//go:linkname Fn13330 github.com/syumai/phpwasm2go/p147.Fn13330
func Fn13330(*base.Module, int32, int32) int32

//go:linkname Fn13408 github.com/syumai/phpwasm2go/p87.Fn13408
func Fn13408(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13417 github.com/syumai/phpwasm2go/p124.Fn13417
func Fn13417(*base.Module, int32)

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p115.Fn13928
func Fn13928(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13952 github.com/syumai/phpwasm2go/p145.Fn13952
func Fn13952(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p126.Fn13978
func Fn13978(*base.Module, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn14003 github.com/syumai/phpwasm2go/p116.Fn14003
func Fn14003(*base.Module, int32) int32

//go:linkname Fn14013 github.com/syumai/phpwasm2go/p79.Fn14013
func Fn14013(*base.Module, int32) int32

//go:linkname Fn14014 github.com/syumai/phpwasm2go/p87.Fn14014
func Fn14014(*base.Module, int32) int32

//go:linkname Fn14015 github.com/syumai/phpwasm2go/p65.Fn14015
func Fn14015(*base.Module, int32) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p48.Fn14107
func Fn14107(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p129.Fn14112
func Fn14112(*base.Module, int32) int32

//go:linkname Fn14128 github.com/syumai/phpwasm2go/p140.Fn14128
func Fn14128(*base.Module, int32, int32, int32)

//go:linkname Fn14131 github.com/syumai/phpwasm2go/p31.Fn14131
func Fn14131(*base.Module, int32, int32)

//go:linkname Fn14244 github.com/syumai/phpwasm2go/p115.Fn14244
func Fn14244(*base.Module, int32, int32) int32

//go:linkname Fn14253 github.com/syumai/phpwasm2go/p47.Fn14253
func Fn14253(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14260 github.com/syumai/phpwasm2go/p112.Fn14260
func Fn14260(*base.Module, int32, int32)

//go:linkname Fn14262 github.com/syumai/phpwasm2go/p107.Fn14262
func Fn14262(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14264 github.com/syumai/phpwasm2go/p136.Fn14264
func Fn14264(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14338 github.com/syumai/phpwasm2go/p125.Fn14338
func Fn14338(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14341 github.com/syumai/phpwasm2go/p101.Fn14341
func Fn14341(*base.Module, int32) int32

//go:linkname Fn14343 github.com/syumai/phpwasm2go/p123.Fn14343
func Fn14343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14345 github.com/syumai/phpwasm2go/p76.Fn14345
func Fn14345(*base.Module, int32, int32) int32

//go:linkname Fn14347 github.com/syumai/phpwasm2go/p85.Fn14347
func Fn14347(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14349 github.com/syumai/phpwasm2go/p68.Fn14349
func Fn14349(*base.Module, int32, int32, int32) int32

//go:linkname Fn14362 github.com/syumai/phpwasm2go/p31.Fn14362
func Fn14362(*base.Module, int32, int32)

//go:linkname Fn14363 github.com/syumai/phpwasm2go/p31.Fn14363
func Fn14363(*base.Module, int32, int32, int32)

//go:linkname Fn14380 github.com/syumai/phpwasm2go/p136.Fn14380
func Fn14380(*base.Module, int32, int32, int32)

//go:linkname Fn14381 github.com/syumai/phpwasm2go/p96.Fn14381
func Fn14381(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14382 github.com/syumai/phpwasm2go/p148.Fn14382
func Fn14382(*base.Module, int32, int32) int32

//go:linkname Fn14383 github.com/syumai/phpwasm2go/p112.Fn14383
func Fn14383(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14384 github.com/syumai/phpwasm2go/p115.Fn14384
func Fn14384(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p144.Fn14398
func Fn14398(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14399 github.com/syumai/phpwasm2go/p144.Fn14399
func Fn14399(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14463 github.com/syumai/phpwasm2go/p111.Fn14463
func Fn14463(*base.Module, int32, int32)

//go:linkname Fn14480 github.com/syumai/phpwasm2go/p10.Fn14480
func Fn14480(*base.Module, int32, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p149.Fn14528
func Fn14528(*base.Module, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14530 github.com/syumai/phpwasm2go/p118.Fn14530
func Fn14530(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p144.Fn14532
func Fn14532(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14536 github.com/syumai/phpwasm2go/p146.Fn14536
func Fn14536(*base.Module, int32, int32) int32

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p145.Fn14537
func Fn14537(*base.Module, int32, int32, int32) int32

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p148.Fn14538
func Fn14538(*base.Module, int32, int32)

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p120.Fn14541
func Fn14541(*base.Module, int32, int32) int32

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p129.Fn14542
func Fn14542(*base.Module, int32, int32) int32

//go:linkname Fn14545 github.com/syumai/phpwasm2go/p144.Fn14545
func Fn14545(*base.Module, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p88.Fn14546
func Fn14546(*base.Module, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p146.Fn14547
func Fn14547(*base.Module, int32, int32)

//go:linkname Fn14564 github.com/syumai/phpwasm2go/p76.Fn14564
func Fn14564(*base.Module, int32, int32) int32

//go:linkname Fn14595 github.com/syumai/phpwasm2go/p145.Fn14595
func Fn14595(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14600 github.com/syumai/phpwasm2go/p148.Fn14600
func Fn14600(*base.Module, int32, int32)

//go:linkname Fn14616 github.com/syumai/phpwasm2go/p149.Fn14616
func Fn14616(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14634 github.com/syumai/phpwasm2go/p103.Fn14634
func Fn14634(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14636 github.com/syumai/phpwasm2go/p118.Fn14636
func Fn14636(*base.Module, int32, int32, int32) int32

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p127.Fn14638
func Fn14638(*base.Module, int32, int32)

//go:linkname Fn14640 github.com/syumai/phpwasm2go/p105.Fn14640
func Fn14640(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14642 github.com/syumai/phpwasm2go/p109.Fn14642
func Fn14642(*base.Module, int32, int32)

//go:linkname Fn14644 github.com/syumai/phpwasm2go/p105.Fn14644
func Fn14644(*base.Module, int32)

//go:linkname Fn14645 github.com/syumai/phpwasm2go/p134.Fn14645
func Fn14645(*base.Module, int32, int32, int32)

//go:linkname Fn14652 github.com/syumai/phpwasm2go/p82.Fn14652
func Fn14652(*base.Module, int32, int32, int32)

//go:linkname Fn14653 github.com/syumai/phpwasm2go/p102.Fn14653
func Fn14653(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14654 github.com/syumai/phpwasm2go/p25.Fn14654
func Fn14654(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14655 github.com/syumai/phpwasm2go/p49.Fn14655
func Fn14655(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14657 github.com/syumai/phpwasm2go/p98.Fn14657
func Fn14657(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14659 github.com/syumai/phpwasm2go/p126.Fn14659
func Fn14659(*base.Module, int32, int32, int32) int32

//go:linkname Fn14660 github.com/syumai/phpwasm2go/p140.Fn14660
func Fn14660(*base.Module, int32, int32, int32) int32

//go:linkname Fn14661 github.com/syumai/phpwasm2go/p137.Fn14661
func Fn14661(*base.Module, int32, int32, int32)

//go:linkname Fn14662 github.com/syumai/phpwasm2go/p22.Fn14662
func Fn14662(*base.Module, int32, int32, int32) int32

//go:linkname Fn14663 github.com/syumai/phpwasm2go/p144.Fn14663
func Fn14663(*base.Module, int32, int32, int32)

//go:linkname Fn14712 github.com/syumai/phpwasm2go/p65.Fn14712
func Fn14712(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14743 github.com/syumai/phpwasm2go/p133.Fn14743
func Fn14743(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14841 github.com/syumai/phpwasm2go/p130.Fn14841
func Fn14841(*base.Module, int32, int32, int32)

//go:linkname Fn14843 github.com/syumai/phpwasm2go/p122.Fn14843
func Fn14843(*base.Module, int32, int32) int32

//go:linkname Fn20739 github.com/syumai/phpwasm2go/p141.Fn20739
func Fn20739(*base.Module, int32, int32) int32

//go:linkname Fn20883 github.com/syumai/phpwasm2go/p58.Fn20883
func Fn20883(*base.Module, int32, int32) int32

//go:linkname Fn20888 github.com/syumai/phpwasm2go/p93.Fn20888
func Fn20888(*base.Module, int32, int32)

//go:linkname Fn20889 github.com/syumai/phpwasm2go/p99.Fn20889
func Fn20889(*base.Module, int32, int32)

//go:linkname Fn20905 github.com/syumai/phpwasm2go/p75.Fn20905
func Fn20905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p138.Fn21881
func Fn21881(*base.Module, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21970 github.com/syumai/phpwasm2go/p151.Fn21970
func Fn21970(*base.Module, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p123.Fn21981
func Fn21981(*base.Module, int32, int32) int32

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p146.Fn21985
func Fn21985(*base.Module, int32) int32

//go:linkname Fn21987 github.com/syumai/phpwasm2go/p5.Fn21987
func Fn21987(*base.Module, int32) int32

//go:linkname Fn21991 github.com/syumai/phpwasm2go/p149.Fn21991
func Fn21991(*base.Module, int32, int32) int32

//go:linkname Fn22469 github.com/syumai/phpwasm2go/p126.Fn22469
func Fn22469(*base.Module, int32, int32) int32

//go:linkname Fn22550 github.com/syumai/phpwasm2go/p140.Fn22550
func Fn22550(*base.Module, int32, int32)

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p134.Fn23012
func Fn23012(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23039 github.com/syumai/phpwasm2go/p135.Fn23039
func Fn23039(*base.Module, int32, int32) int32

//go:linkname Fn23061 github.com/syumai/phpwasm2go/p143.Fn23061
func Fn23061(*base.Module, int32, int32)

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23591 github.com/syumai/phpwasm2go/p131.Fn23591
func Fn23591(*base.Module, int32, int32, int32) int32

//go:linkname Fn24081 github.com/syumai/phpwasm2go/p150.Fn24081
func Fn24081(*base.Module, int32, int32) int32

//go:linkname Fn24082 github.com/syumai/phpwasm2go/p99.Fn24082
func Fn24082(*base.Module, int32, int32) int32

//go:linkname Fn24088 github.com/syumai/phpwasm2go/p139.Fn24088
func Fn24088(*base.Module, int32, int32)

//go:linkname Fn24090 github.com/syumai/phpwasm2go/p142.Fn24090
func Fn24090(*base.Module, int32) int32

//go:linkname Fn24230 github.com/syumai/phpwasm2go/p135.Fn24230
func Fn24230(*base.Module, int32)

//go:linkname Fn24283 github.com/syumai/phpwasm2go/p135.Fn24283
func Fn24283(*base.Module, int32, int32, int32)

//go:linkname Fn24401 github.com/syumai/phpwasm2go/p144.Fn24401
func Fn24401(*base.Module, int32, int32)

//go:linkname Fn24403 github.com/syumai/phpwasm2go/p148.Fn24403
func Fn24403(*base.Module, int32, int32)

//go:linkname Fn24404 github.com/syumai/phpwasm2go/p150.Fn24404
func Fn24404(*base.Module, int32)

//go:linkname Fn24481 github.com/syumai/phpwasm2go/p105.Fn24481
func Fn24481(*base.Module, int32, int32, int32)

//go:linkname Fn24502 github.com/syumai/phpwasm2go/p33.Fn24502
func Fn24502(*base.Module, int32)

//go:linkname Fn24504 github.com/syumai/phpwasm2go/p66.Fn24504
func Fn24504(*base.Module, int32, int32, int32)

//go:linkname Fn24510 github.com/syumai/phpwasm2go/p138.Fn24510
func Fn24510(*base.Module, int32, int32)

//go:linkname Fn24512 github.com/syumai/phpwasm2go/p149.Fn24512
func Fn24512(*base.Module, int32)

//go:linkname Fn24513 github.com/syumai/phpwasm2go/p148.Fn24513
func Fn24513(*base.Module, int32, int32)

//go:linkname Fn24516 github.com/syumai/phpwasm2go/p141.Fn24516
func Fn24516(*base.Module, int32, int32)

//go:linkname Fn24519 github.com/syumai/phpwasm2go/p150.Fn24519
func Fn24519(*base.Module, int32)

//go:linkname Fn24544 github.com/syumai/phpwasm2go/p128.Fn24544
func Fn24544(*base.Module, int32, int32, int32)

//go:linkname Fn24547 github.com/syumai/phpwasm2go/p90.Fn24547
func Fn24547(*base.Module, int32)

//go:linkname Fn24696 github.com/syumai/phpwasm2go/p92.Fn24696
func Fn24696(*base.Module, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32
