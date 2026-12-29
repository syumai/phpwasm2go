//go:build !arm64 && !amd64

package p59

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2200 github.com/syumai/phpwasm2go/p144.Fn2200
func Fn2200(*base.Module)

//go:linkname Fn2291 github.com/syumai/phpwasm2go/p65.Fn2291
func Fn2291(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2311 github.com/syumai/phpwasm2go/p149.Fn2311
func Fn2311(*base.Module, int32) int32

//go:linkname Fn2313 github.com/syumai/phpwasm2go/p151.Fn2313
func Fn2313(*base.Module, int32)

//go:linkname Fn2832 github.com/syumai/phpwasm2go/p146.Fn2832
func Fn2832(*base.Module, int32, int32)

//go:linkname Fn2833 github.com/syumai/phpwasm2go/p151.Fn2833
func Fn2833(*base.Module, int32)

//go:linkname Fn3483 github.com/syumai/phpwasm2go/p149.Fn3483
func Fn3483(*base.Module, int32, int32) int32

//go:linkname Fn3619 github.com/syumai/phpwasm2go/p132.Fn3619
func Fn3619(*base.Module, int32, int32) int32

//go:linkname Fn3791 github.com/syumai/phpwasm2go/p136.Fn3791
func Fn3791(*base.Module, int32, int32, int32) int32

//go:linkname Fn3800 github.com/syumai/phpwasm2go/p144.Fn3800
func Fn3800(*base.Module, int32, int32) int32

//go:linkname Fn3811 github.com/syumai/phpwasm2go/p151.Fn3811
func Fn3811(*base.Module, int32) int32

//go:linkname Fn3817 github.com/syumai/phpwasm2go/p151.Fn3817
func Fn3817(*base.Module, int32, int32, int32) int32

//go:linkname Fn3818 github.com/syumai/phpwasm2go/p151.Fn3818
func Fn3818(*base.Module, int32, int32, int32) int32

//go:linkname Fn3819 github.com/syumai/phpwasm2go/p151.Fn3819
func Fn3819(*base.Module, int32, int32) int32

//go:linkname Fn3820 github.com/syumai/phpwasm2go/p151.Fn3820
func Fn3820(*base.Module, int32) int32

//go:linkname Fn3835 github.com/syumai/phpwasm2go/p20.Fn3835
func Fn3835(*base.Module, int32, int32, int32) int32

//go:linkname Fn3836 github.com/syumai/phpwasm2go/p145.Fn3836
func Fn3836(*base.Module, int32) int32

//go:linkname Fn3839 github.com/syumai/phpwasm2go/p148.Fn3839
func Fn3839(*base.Module, int32, int32) int32

//go:linkname Fn3843 github.com/syumai/phpwasm2go/p148.Fn3843
func Fn3843(*base.Module, int32)

//go:linkname Fn3845 github.com/syumai/phpwasm2go/p128.Fn3845
func Fn3845(*base.Module, int32, int32, int32) int32

//go:linkname Fn3852 github.com/syumai/phpwasm2go/p123.Fn3852
func Fn3852(*base.Module, int32)

//go:linkname Fn3853 github.com/syumai/phpwasm2go/p128.Fn3853
func Fn3853(*base.Module, int32)

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p148.Fn3861
func Fn3861(*base.Module, int32, int32)

//go:linkname Fn3862 github.com/syumai/phpwasm2go/p148.Fn3862
func Fn3862(*base.Module, int32, int32, int32)

//go:linkname Fn3865 github.com/syumai/phpwasm2go/p119.Fn3865
func Fn3865(*base.Module, int32, int32) int32

//go:linkname Fn3875 github.com/syumai/phpwasm2go/p121.Fn3875
func Fn3875(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3878 github.com/syumai/phpwasm2go/p69.Fn3878
func Fn3878(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3880 github.com/syumai/phpwasm2go/p144.Fn3880
func Fn3880(*base.Module, int32, int32, int32) int32

//go:linkname Fn3902 github.com/syumai/phpwasm2go/p85.Fn3902
func Fn3902(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4267 github.com/syumai/phpwasm2go/p150.Fn4267
func Fn4267(*base.Module, int32)

//go:linkname Fn4273 github.com/syumai/phpwasm2go/p151.Fn4273
func Fn4273(*base.Module, int32, int32)

//go:linkname Fn4279 github.com/syumai/phpwasm2go/p150.Fn4279
func Fn4279(*base.Module) int32

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p73.Fn4701
func Fn4701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5930 github.com/syumai/phpwasm2go/p119.Fn5930
func Fn5930(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5975 github.com/syumai/phpwasm2go/p132.Fn5975
func Fn5975(*base.Module, int32, int32, int32) int32

//go:linkname Fn5976 github.com/syumai/phpwasm2go/p97.Fn5976
func Fn5976(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5977 github.com/syumai/phpwasm2go/p148.Fn5977
func Fn5977(*base.Module, int32, int32, int32) int32

//go:linkname Fn6704 github.com/syumai/phpwasm2go/p115.Fn6704
func Fn6704(*base.Module)

//go:linkname Fn6729 github.com/syumai/phpwasm2go/p82.Fn6729
func Fn6729(*base.Module) int32

//go:linkname Fn6734 github.com/syumai/phpwasm2go/p103.Fn6734
func Fn6734(*base.Module, int32) int32

//go:linkname Fn6767 github.com/syumai/phpwasm2go/p141.Fn6767
func Fn6767(*base.Module, int32)

//go:linkname Fn6777 github.com/syumai/phpwasm2go/p138.Fn6777
func Fn6777(*base.Module, int32, int32) int32

//go:linkname Fn6778 github.com/syumai/phpwasm2go/p105.Fn6778
func Fn6778(*base.Module, int32, int32)

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9298 github.com/syumai/phpwasm2go/p139.Fn9298
func Fn9298(*base.Module) float64

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9560 github.com/syumai/phpwasm2go/p138.Fn9560
func Fn9560(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p62.Fn9576
func Fn9576(*base.Module, int32, int32) int32

//go:linkname Fn9578 github.com/syumai/phpwasm2go/p144.Fn9578
func Fn9578(*base.Module, int32, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p143.Fn9583
func Fn9583(*base.Module, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p5.Fn9610
func Fn9610(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p143.Fn9613
func Fn9613(*base.Module)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9621 github.com/syumai/phpwasm2go/p151.Fn9621
func Fn9621(*base.Module, int32, int32, int32)

//go:linkname Fn9622 github.com/syumai/phpwasm2go/p151.Fn9622
func Fn9622(*base.Module, int32, int32, int32)

//go:linkname Fn9627 github.com/syumai/phpwasm2go/p151.Fn9627
func Fn9627(*base.Module, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9636 github.com/syumai/phpwasm2go/p148.Fn9636
func Fn9636(*base.Module, int32, int32) int32

//go:linkname Fn9639 github.com/syumai/phpwasm2go/p148.Fn9639
func Fn9639(*base.Module, int32, int32, int32) int32

//go:linkname Fn9652 github.com/syumai/phpwasm2go/p151.Fn9652
func Fn9652(*base.Module, int32, int32, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p109.Fn9661
func Fn9661(*base.Module, int32, int32) int32

//go:linkname Fn9663 github.com/syumai/phpwasm2go/p150.Fn9663
func Fn9663(*base.Module, int32)

//go:linkname Fn9664 github.com/syumai/phpwasm2go/p141.Fn9664
func Fn9664(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9665 github.com/syumai/phpwasm2go/p142.Fn9665
func Fn9665(*base.Module, int32, int32, int32)

//go:linkname Fn9666 github.com/syumai/phpwasm2go/p141.Fn9666
func Fn9666(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9669 github.com/syumai/phpwasm2go/p133.Fn9669
func Fn9669(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9671 github.com/syumai/phpwasm2go/p143.Fn9671
func Fn9671(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9683 github.com/syumai/phpwasm2go/p143.Fn9683
func Fn9683(*base.Module, int32, int32, int32)

//go:linkname Fn9728 github.com/syumai/phpwasm2go/p148.Fn9728
func Fn9728(*base.Module, int32, int32)

//go:linkname Fn9731 github.com/syumai/phpwasm2go/p149.Fn9731
func Fn9731(*base.Module, int32, int32) int32

//go:linkname Fn9736 github.com/syumai/phpwasm2go/p148.Fn9736
func Fn9736(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9753 github.com/syumai/phpwasm2go/p143.Fn9753
func Fn9753(*base.Module, int32) int32

//go:linkname Fn10210 github.com/syumai/phpwasm2go/p131.Fn10210
func Fn10210(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10215 github.com/syumai/phpwasm2go/p150.Fn10215
func Fn10215(*base.Module, int32) int32

//go:linkname Fn10225 github.com/syumai/phpwasm2go/p151.Fn10225
func Fn10225(*base.Module, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11438 github.com/syumai/phpwasm2go/p147.Fn11438
func Fn11438(*base.Module) int32

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p34.Fn11466
func Fn11466(*base.Module, int32) int32

//go:linkname Fn11470 github.com/syumai/phpwasm2go/p114.Fn11470
func Fn11470(*base.Module, int32, int32, int32) int32

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p98.Fn11482
func Fn11482(*base.Module, int32, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p97.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p108.Fn11487
func Fn11487(*base.Module, int32, int32) int32

//go:linkname Fn11488 github.com/syumai/phpwasm2go/p97.Fn11488
func Fn11488(*base.Module, int32, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p104.Fn11494
func Fn11494(*base.Module, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p94.Fn11497
func Fn11497(*base.Module, int32, int32) int32

//go:linkname Fn11619 github.com/syumai/phpwasm2go/p147.Fn11619
func Fn11619(*base.Module, int32, int32) int32

//go:linkname Fn11811 github.com/syumai/phpwasm2go/p145.Fn11811
func Fn11811(*base.Module, int32, int32)

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p83.Fn11862
func Fn11862(*base.Module, int32)

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11975 github.com/syumai/phpwasm2go/p84.Fn11975
func Fn11975(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12038 github.com/syumai/phpwasm2go/p143.Fn12038
func Fn12038(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn12116 github.com/syumai/phpwasm2go/p151.Fn12116
func Fn12116(*base.Module, int32, int32)

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12217 github.com/syumai/phpwasm2go/p132.Fn12217
func Fn12217(*base.Module, int32, int32)

//go:linkname Fn12230 github.com/syumai/phpwasm2go/p127.Fn12230
func Fn12230(*base.Module, int32, int32, int32)

//go:linkname Fn12242 github.com/syumai/phpwasm2go/p104.Fn12242
func Fn12242(*base.Module, int32, int32) int32

//go:linkname Fn12281 github.com/syumai/phpwasm2go/p88.Fn12281
func Fn12281(*base.Module, int32, int32, int32)

//go:linkname Fn12321 github.com/syumai/phpwasm2go/p141.Fn12321
func Fn12321(*base.Module, int32)

//go:linkname Fn12326 github.com/syumai/phpwasm2go/p139.Fn12326
func Fn12326(*base.Module, int32, int32, int32)

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p144.Fn12340
func Fn12340(*base.Module, int32)

//go:linkname Fn12352 github.com/syumai/phpwasm2go/p87.Fn12352
func Fn12352(*base.Module, int32)

//go:linkname Fn12354 github.com/syumai/phpwasm2go/p148.Fn12354
func Fn12354(*base.Module, int32, int32) int32

//go:linkname Fn12394 github.com/syumai/phpwasm2go/p92.Fn12394
func Fn12394(*base.Module)

//go:linkname Fn12407 github.com/syumai/phpwasm2go/p131.Fn12407
func Fn12407(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12415 github.com/syumai/phpwasm2go/p140.Fn12415
func Fn12415(*base.Module, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p51.Fn12416
func Fn12416(*base.Module, int32)

//go:linkname Fn12421 github.com/syumai/phpwasm2go/p122.Fn12421
func Fn12421(*base.Module, int32, int32, int32) int32

//go:linkname Fn12512 github.com/syumai/phpwasm2go/p54.Fn12512
func Fn12512(*base.Module, int32, int32, int32) int32

//go:linkname Fn12515 github.com/syumai/phpwasm2go/p149.Fn12515
func Fn12515(*base.Module, int32) int32

//go:linkname Fn12533 github.com/syumai/phpwasm2go/p133.Fn12533
func Fn12533(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12568 github.com/syumai/phpwasm2go/p73.Fn12568
func Fn12568(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12570 github.com/syumai/phpwasm2go/p61.Fn12570
func Fn12570(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12575 github.com/syumai/phpwasm2go/p45.Fn12575
func Fn12575(*base.Module, int32, int32, int32) int32

//go:linkname Fn12577 github.com/syumai/phpwasm2go/p120.Fn12577
func Fn12577(*base.Module, int32, int32) int32

//go:linkname Fn12581 github.com/syumai/phpwasm2go/p136.Fn12581
func Fn12581(*base.Module, int32, int32) int32

//go:linkname Fn12585 github.com/syumai/phpwasm2go/p86.Fn12585
func Fn12585(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12586 github.com/syumai/phpwasm2go/p119.Fn12586
func Fn12586(*base.Module, int32, int32, int32) int32

//go:linkname Fn12615 github.com/syumai/phpwasm2go/p148.Fn12615
func Fn12615(*base.Module, int32, int32) int32

//go:linkname Fn12616 github.com/syumai/phpwasm2go/p127.Fn12616
func Fn12616(*base.Module, int32, int32)

//go:linkname Fn12620 github.com/syumai/phpwasm2go/p146.Fn12620
func Fn12620(*base.Module, int32) int32

//go:linkname Fn12626 github.com/syumai/phpwasm2go/p146.Fn12626
func Fn12626(*base.Module, int32, int32) int32

//go:linkname Fn12634 github.com/syumai/phpwasm2go/p134.Fn12634
func Fn12634(*base.Module, int32, int32) int32

//go:linkname Fn12640 github.com/syumai/phpwasm2go/p128.Fn12640
func Fn12640(*base.Module, int32) int32

//go:linkname Fn12672 github.com/syumai/phpwasm2go/p150.Fn12672
func Fn12672(*base.Module, int32) int32

//go:linkname Fn12694 github.com/syumai/phpwasm2go/p107.Fn12694
func Fn12694(*base.Module, int32, int32) int32

//go:linkname Fn12696 github.com/syumai/phpwasm2go/p135.Fn12696
func Fn12696(*base.Module, int32, int32) int32

//go:linkname Fn12699 github.com/syumai/phpwasm2go/p98.Fn12699
func Fn12699(*base.Module, int32, int32)

//go:linkname Fn12701 github.com/syumai/phpwasm2go/p134.Fn12701
func Fn12701(*base.Module, int32, int32, int32)

//go:linkname Fn12977 github.com/syumai/phpwasm2go/p138.Fn12977
func Fn12977(*base.Module, int32, int32) int32

//go:linkname Fn12987 github.com/syumai/phpwasm2go/p125.Fn12987
func Fn12987(*base.Module, int32, int32) int32

//go:linkname Fn13883 github.com/syumai/phpwasm2go/p151.Fn13883
func Fn13883(*base.Module, int32, int32, int32) int32

//go:linkname Fn13921 github.com/syumai/phpwasm2go/p13.Fn13921
func Fn13921(*base.Module, int32, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13939 github.com/syumai/phpwasm2go/p13.Fn13939
func Fn13939(*base.Module, int32, int32) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn13978 github.com/syumai/phpwasm2go/p126.Fn13978
func Fn13978(*base.Module, int32)

//go:linkname Fn13985 github.com/syumai/phpwasm2go/p13.Fn13985
func Fn13985(*base.Module, int32, int32, int32)

//go:linkname Fn14013 github.com/syumai/phpwasm2go/p79.Fn14013
func Fn14013(*base.Module, int32) int32

//go:linkname Fn14014 github.com/syumai/phpwasm2go/p87.Fn14014
func Fn14014(*base.Module, int32) int32

//go:linkname Fn14015 github.com/syumai/phpwasm2go/p65.Fn14015
func Fn14015(*base.Module, int32) int32

//go:linkname Fn14017 github.com/syumai/phpwasm2go/p145.Fn14017
func Fn14017(*base.Module, int32, int32) int32

//go:linkname Fn14024 github.com/syumai/phpwasm2go/p98.Fn14024
func Fn14024(*base.Module, int32, int32) int32

//go:linkname Fn14025 github.com/syumai/phpwasm2go/p109.Fn14025
func Fn14025(*base.Module, int32, int32) int32

//go:linkname Fn14026 github.com/syumai/phpwasm2go/p129.Fn14026
func Fn14026(*base.Module, int32, int32) int32

//go:linkname Fn14059 github.com/syumai/phpwasm2go/p126.Fn14059
func Fn14059(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p99.Fn14105
func Fn14105(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p150.Fn14109
func Fn14109(*base.Module, int32, int32, int32) int32

//go:linkname Fn14131 github.com/syumai/phpwasm2go/p31.Fn14131
func Fn14131(*base.Module, int32, int32)

//go:linkname Fn14471 github.com/syumai/phpwasm2go/p127.Fn14471
func Fn14471(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14493 github.com/syumai/phpwasm2go/p147.Fn14493
func Fn14493(*base.Module, int32, int32) int32

//go:linkname Fn14508 github.com/syumai/phpwasm2go/p134.Fn14508
func Fn14508(*base.Module, int32, int32, int32) int32

//go:linkname Fn14511 github.com/syumai/phpwasm2go/p112.Fn14511
func Fn14511(*base.Module, int32, int32)

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14562 github.com/syumai/phpwasm2go/p136.Fn14562
func Fn14562(*base.Module, int32, int32, int32) int32

//go:linkname Fn14922 github.com/syumai/phpwasm2go/p119.Fn14922
func Fn14922(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14923 github.com/syumai/phpwasm2go/p78.Fn14923
func Fn14923(*base.Module, int32, int32) int32

//go:linkname Fn14924 github.com/syumai/phpwasm2go/p128.Fn14924
func Fn14924(*base.Module, int32, int32, int32)

//go:linkname Fn15081 github.com/syumai/phpwasm2go/p148.Fn15081
func Fn15081(*base.Module, int32)

//go:linkname Fn15083 github.com/syumai/phpwasm2go/p150.Fn15083
func Fn15083(*base.Module, int32) int32

//go:linkname Fn15103 github.com/syumai/phpwasm2go/p151.Fn15103
func Fn15103(*base.Module, int32, int32, int32) int32

//go:linkname Fn15118 github.com/syumai/phpwasm2go/p151.Fn15118
func Fn15118(*base.Module, int32, int32, int32) int32

//go:linkname Fn15285 github.com/syumai/phpwasm2go/p148.Fn15285
func Fn15285(*base.Module, int32) int32

//go:linkname Fn15289 github.com/syumai/phpwasm2go/p118.Fn15289
func Fn15289(*base.Module, int32)

//go:linkname Fn15290 github.com/syumai/phpwasm2go/p130.Fn15290
func Fn15290(*base.Module, int32)

//go:linkname Fn15292 github.com/syumai/phpwasm2go/p94.Fn15292
func Fn15292(*base.Module, int32) int32

//go:linkname Fn15323 github.com/syumai/phpwasm2go/p112.Fn15323
func Fn15323(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15665 github.com/syumai/phpwasm2go/p120.Fn15665
func Fn15665(*base.Module, int32, int32, int32) int32

//go:linkname Fn15822 github.com/syumai/phpwasm2go/p139.Fn15822
func Fn15822(*base.Module, int32, int32) int32

//go:linkname Fn15827 github.com/syumai/phpwasm2go/p95.Fn15827
func Fn15827(*base.Module, int32, int32) int32

//go:linkname Fn15830 github.com/syumai/phpwasm2go/p103.Fn15830
func Fn15830(*base.Module, int32, int32) int32

//go:linkname Fn15874 github.com/syumai/phpwasm2go/p140.Fn15874
func Fn15874(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15875 github.com/syumai/phpwasm2go/p149.Fn15875
func Fn15875(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15905 github.com/syumai/phpwasm2go/p128.Fn15905
func Fn15905(*base.Module, int32, int32, int32) int32

//go:linkname Fn15906 github.com/syumai/phpwasm2go/p138.Fn15906
func Fn15906(*base.Module, int32)

//go:linkname Fn15907 github.com/syumai/phpwasm2go/p149.Fn15907
func Fn15907(*base.Module, int32)

//go:linkname Fn15909 github.com/syumai/phpwasm2go/p100.Fn15909
func Fn15909(*base.Module, int32, int32) int32

//go:linkname Fn15910 github.com/syumai/phpwasm2go/p139.Fn15910
func Fn15910(*base.Module, int32) int32

//go:linkname Fn15913 github.com/syumai/phpwasm2go/p96.Fn15913
func Fn15913(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15916 github.com/syumai/phpwasm2go/p145.Fn15916
func Fn15916(*base.Module, int32, int32, int32) int32

//go:linkname Fn15919 github.com/syumai/phpwasm2go/p148.Fn15919
func Fn15919(*base.Module, int32) int32

//go:linkname Fn15925 github.com/syumai/phpwasm2go/p136.Fn15925
func Fn15925(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15930 github.com/syumai/phpwasm2go/p122.Fn15930
func Fn15930(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15936 github.com/syumai/phpwasm2go/p120.Fn15936
func Fn15936(*base.Module, int32, int32) int32

//go:linkname Fn15943 github.com/syumai/phpwasm2go/p75.Fn15943
func Fn15943(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32)

//go:linkname Fn16185 github.com/syumai/phpwasm2go/p27.Fn16185
func Fn16185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16203 github.com/syumai/phpwasm2go/p152.Fn16203
func Fn16203(*base.Module, int32) int32

//go:linkname Fn16208 github.com/syumai/phpwasm2go/p110.Fn16208
func Fn16208(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p149.Fn16236
func Fn16236(*base.Module, int32)

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p151.Fn16240
func Fn16240(*base.Module) int32

//go:linkname Fn16241 github.com/syumai/phpwasm2go/p150.Fn16241
func Fn16241(*base.Module, int32)

//go:linkname Fn16246 github.com/syumai/phpwasm2go/p151.Fn16246
func Fn16246(*base.Module, int32, int32) int32

//go:linkname Fn16247 github.com/syumai/phpwasm2go/p45.Fn16247
func Fn16247(*base.Module, int32, int32, int32) int32

//go:linkname Fn16248 github.com/syumai/phpwasm2go/p84.Fn16248
func Fn16248(*base.Module, int32, int32, int32) int32

//go:linkname Fn16249 github.com/syumai/phpwasm2go/p151.Fn16249
func Fn16249(*base.Module, int32, int32, int32) int32

//go:linkname Fn16258 github.com/syumai/phpwasm2go/p150.Fn16258
func Fn16258(*base.Module, int32, int32, int32) int32

//go:linkname Fn16338 github.com/syumai/phpwasm2go/p131.Fn16338
func Fn16338(*base.Module, int32) int32

//go:linkname Fn16340 github.com/syumai/phpwasm2go/p150.Fn16340
func Fn16340(*base.Module) int32

//go:linkname Fn16341 github.com/syumai/phpwasm2go/p150.Fn16341
func Fn16341(*base.Module, int32)

//go:linkname Fn16342 github.com/syumai/phpwasm2go/p60.Fn16342
func Fn16342(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16349 github.com/syumai/phpwasm2go/p119.Fn16349
func Fn16349(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16353 github.com/syumai/phpwasm2go/p106.Fn16353
func Fn16353(*base.Module, int32, int32, int32) int32

//go:linkname Fn16355 github.com/syumai/phpwasm2go/p151.Fn16355
func Fn16355(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16362 github.com/syumai/phpwasm2go/p147.Fn16362
func Fn16362(*base.Module, int32, int32) int32

//go:linkname Fn16390 github.com/syumai/phpwasm2go/p130.Fn16390
func Fn16390(*base.Module, int32) int32

//go:linkname Fn16399 github.com/syumai/phpwasm2go/p140.Fn16399
func Fn16399(*base.Module, int32) int32

//go:linkname Fn16401 github.com/syumai/phpwasm2go/p147.Fn16401
func Fn16401(*base.Module, int32, int32) int32

//go:linkname Fn16402 github.com/syumai/phpwasm2go/p150.Fn16402
func Fn16402(*base.Module, int32) int32

//go:linkname Fn16404 github.com/syumai/phpwasm2go/p149.Fn16404
func Fn16404(*base.Module, int32) int32

//go:linkname Fn16633 github.com/syumai/phpwasm2go/p146.Fn16633
func Fn16633(*base.Module, int32)

//go:linkname Fn16655 github.com/syumai/phpwasm2go/p145.Fn16655
func Fn16655(*base.Module, int32) int32

//go:linkname Fn16699 github.com/syumai/phpwasm2go/p132.Fn16699
func Fn16699(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16715 github.com/syumai/phpwasm2go/p140.Fn16715
func Fn16715(*base.Module, int32)

//go:linkname Fn16716 github.com/syumai/phpwasm2go/p151.Fn16716
func Fn16716(*base.Module, int32, int32, int32) int32

//go:linkname Fn16772 github.com/syumai/phpwasm2go/p150.Fn16772
func Fn16772(*base.Module, int32, int32, int32) int32

//go:linkname Fn16833 github.com/syumai/phpwasm2go/p151.Fn16833
func Fn16833(*base.Module, int32) int32

//go:linkname Fn16838 github.com/syumai/phpwasm2go/p151.Fn16838
func Fn16838(*base.Module, int32, int32, int32) int32

//go:linkname Fn16840 github.com/syumai/phpwasm2go/p139.Fn16840
func Fn16840(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p27.Fn17007
func Fn17007(*base.Module, int32, int32, int32) int32

//go:linkname Fn17008 github.com/syumai/phpwasm2go/p27.Fn17008
func Fn17008(*base.Module, int32, int32, int32) int32

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p149.Fn17011
func Fn17011(*base.Module, int32, int32, int32)

//go:linkname Fn17012 github.com/syumai/phpwasm2go/p119.Fn17012
func Fn17012(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p148.Fn17013
func Fn17013(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17014 github.com/syumai/phpwasm2go/p150.Fn17014
func Fn17014(*base.Module, int32, int32)

//go:linkname Fn17021 github.com/syumai/phpwasm2go/p149.Fn17021
func Fn17021(*base.Module, int32) int32

//go:linkname Fn17070 github.com/syumai/phpwasm2go/p112.Fn17070
func Fn17070(*base.Module, int32, int32) int32

//go:linkname Fn17085 github.com/syumai/phpwasm2go/p134.Fn17085
func Fn17085(*base.Module, int32, int32) int32

//go:linkname Fn17096 github.com/syumai/phpwasm2go/p151.Fn17096
func Fn17096(*base.Module, int32, int32) int32

//go:linkname Fn17187 github.com/syumai/phpwasm2go/p150.Fn17187
func Fn17187(*base.Module, int32, int32) int32

//go:linkname Fn17461 github.com/syumai/phpwasm2go/p139.Fn17461
func Fn17461(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17725 github.com/syumai/phpwasm2go/p135.Fn17725
func Fn17725(*base.Module) int32

//go:linkname Fn17727 github.com/syumai/phpwasm2go/p146.Fn17727
func Fn17727(*base.Module, int32)

//go:linkname Fn17728 github.com/syumai/phpwasm2go/p144.Fn17728
func Fn17728(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17730 github.com/syumai/phpwasm2go/p144.Fn17730
func Fn17730(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17731 github.com/syumai/phpwasm2go/p108.Fn17731
func Fn17731(*base.Module, int32) int32

//go:linkname Fn17733 github.com/syumai/phpwasm2go/p148.Fn17733
func Fn17733(*base.Module, int32)

//go:linkname Fn18260 github.com/syumai/phpwasm2go/p150.Fn18260
func Fn18260(*base.Module, int32, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p151.Fn20724
func Fn20724(*base.Module, int32, int32)

//go:linkname Fn20727 github.com/syumai/phpwasm2go/p132.Fn20727
func Fn20727(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20895 github.com/syumai/phpwasm2go/p55.Fn20895
func Fn20895(*base.Module, int32, int32) int32

//go:linkname Fn20913 github.com/syumai/phpwasm2go/p110.Fn20913
func Fn20913(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21405 github.com/syumai/phpwasm2go/p130.Fn21405
func Fn21405(*base.Module, int32, int32) int32

//go:linkname Fn21444 github.com/syumai/phpwasm2go/p46.Fn21444
func Fn21444(*base.Module, int32, int32) int32

//go:linkname Fn21457 github.com/syumai/phpwasm2go/p63.Fn21457
func Fn21457(*base.Module, int32) int32

//go:linkname Fn21458 github.com/syumai/phpwasm2go/p71.Fn21458
func Fn21458(*base.Module, int32, int32) int32

//go:linkname Fn21606 github.com/syumai/phpwasm2go/p149.Fn21606
func Fn21606(*base.Module, int32, int32) int32

//go:linkname Fn21607 github.com/syumai/phpwasm2go/p150.Fn21607
func Fn21607(*base.Module, int32)

//go:linkname Fn21647 github.com/syumai/phpwasm2go/p142.Fn21647
func Fn21647(*base.Module, int32, int32, int32)

//go:linkname Fn21648 github.com/syumai/phpwasm2go/p141.Fn21648
func Fn21648(*base.Module, int32, int32) int32

//go:linkname Fn21680 github.com/syumai/phpwasm2go/p8.Fn21680
func Fn21680(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21682 github.com/syumai/phpwasm2go/p8.Fn21682
func Fn21682(*base.Module, int32, int32, int32)

//go:linkname Fn21751 github.com/syumai/phpwasm2go/p91.Fn21751
func Fn21751(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21752 github.com/syumai/phpwasm2go/p87.Fn21752
func Fn21752(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21753 github.com/syumai/phpwasm2go/p63.Fn21753
func Fn21753(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21756 github.com/syumai/phpwasm2go/p102.Fn21756
func Fn21756(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21757 github.com/syumai/phpwasm2go/p83.Fn21757
func Fn21757(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21758 github.com/syumai/phpwasm2go/p97.Fn21758
func Fn21758(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21759 github.com/syumai/phpwasm2go/p99.Fn21759
func Fn21759(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21762 github.com/syumai/phpwasm2go/p37.Fn21762
func Fn21762(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21763 github.com/syumai/phpwasm2go/p32.Fn21763
func Fn21763(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21787 github.com/syumai/phpwasm2go/p93.Fn21787
func Fn21787(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21790 github.com/syumai/phpwasm2go/p105.Fn21790
func Fn21790(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21793 github.com/syumai/phpwasm2go/p115.Fn21793
func Fn21793(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p147.Fn21878
func Fn21878(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p123.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn22816 github.com/syumai/phpwasm2go/p5.Fn22816
func Fn22816(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22823 github.com/syumai/phpwasm2go/p5.Fn22823
func Fn22823(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22901 github.com/syumai/phpwasm2go/p104.Fn22901
func Fn22901(*base.Module, int32, int32) int32

//go:linkname Fn22967 github.com/syumai/phpwasm2go/p142.Fn22967
func Fn22967(*base.Module, int32, int32, int32) int32

//go:linkname Fn22968 github.com/syumai/phpwasm2go/p150.Fn22968
func Fn22968(*base.Module, int32)

//go:linkname Fn22969 github.com/syumai/phpwasm2go/p84.Fn22969
func Fn22969(*base.Module, int32, int32) int32

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p133.Fn23014
func Fn23014(*base.Module, int32, int32, int32) int32

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p76.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23028 github.com/syumai/phpwasm2go/p151.Fn23028
func Fn23028(*base.Module, int32, int32) int32

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p144.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p145.Fn23060
func Fn23060(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23064 github.com/syumai/phpwasm2go/p120.Fn23064
func Fn23064(*base.Module, int32, int32)

//go:linkname Fn23139 github.com/syumai/phpwasm2go/p140.Fn23139
func Fn23139(*base.Module, int32)

//go:linkname Fn23156 github.com/syumai/phpwasm2go/p151.Fn23156
func Fn23156(*base.Module, int32, int32, int32) int32

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p5.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p140.Fn23162
func Fn23162(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23180 github.com/syumai/phpwasm2go/p49.Fn23180
func Fn23180(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23280 github.com/syumai/phpwasm2go/p135.Fn23280
func Fn23280(*base.Module, int32, int32) int32

//go:linkname Fn23286 github.com/syumai/phpwasm2go/p146.Fn23286
func Fn23286(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23295 github.com/syumai/phpwasm2go/p135.Fn23295
func Fn23295(*base.Module, int32) int32

//go:linkname Fn23298 github.com/syumai/phpwasm2go/p133.Fn23298
func Fn23298(*base.Module, int32, int64)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p136.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn23664 github.com/syumai/phpwasm2go/p79.Fn23664
func Fn23664(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23678 github.com/syumai/phpwasm2go/p69.Fn23678
func Fn23678(*base.Module, int32)

//go:linkname Fn23679 github.com/syumai/phpwasm2go/p95.Fn23679
func Fn23679(*base.Module, int32, int32, int32)

//go:linkname Fn24695 github.com/syumai/phpwasm2go/p89.Fn24695
func Fn24695(*base.Module, int32, int32) int32

//go:linkname Fn24849 github.com/syumai/phpwasm2go/p85.Fn24849
func Fn24849(*base.Module, int32, int32) int64

//go:linkname Fn24951 github.com/syumai/phpwasm2go/p147.Fn24951
func Fn24951(*base.Module, int32, int32) int32

//go:linkname Fn25040 github.com/syumai/phpwasm2go/p141.Fn25040
func Fn25040(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25043 github.com/syumai/phpwasm2go/p125.Fn25043
func Fn25043(*base.Module, int32, int64, int32) int32

//go:linkname Fn25045 github.com/syumai/phpwasm2go/p117.Fn25045
func Fn25045(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25046 github.com/syumai/phpwasm2go/p117.Fn25046
func Fn25046(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25722 github.com/syumai/phpwasm2go/p145.Fn25722
func Fn25722(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int64, int32) int32

//go:linkname Fn26169 github.com/syumai/phpwasm2go/p151.Fn26169
func Fn26169(*base.Module, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26290 github.com/syumai/phpwasm2go/p109.Fn26290
func Fn26290(*base.Module, int32, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26394 github.com/syumai/phpwasm2go/p146.Fn26394
func Fn26394(*base.Module, int32, int64, int64, int64, int64, int64, int64, int64, int64, int64) int32
