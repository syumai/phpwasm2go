//go:build !arm64 && !amd64

package p23

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1402 github.com/syumai/phpwasm2go/p142.Fn1402
func Fn1402(*base.Module, int32, int32, int32) int32

//go:linkname Fn1403 github.com/syumai/phpwasm2go/p99.Fn1403
func Fn1403(*base.Module, int32, int32, int32)

//go:linkname Fn1404 github.com/syumai/phpwasm2go/p147.Fn1404
func Fn1404(*base.Module, int32, int32)

//go:linkname Fn1406 github.com/syumai/phpwasm2go/p138.Fn1406
func Fn1406(*base.Module, int32, int32)

//go:linkname Fn1410 github.com/syumai/phpwasm2go/p137.Fn1410
func Fn1410(*base.Module, int32, int32) int32

//go:linkname Fn1414 github.com/syumai/phpwasm2go/p142.Fn1414
func Fn1414(*base.Module, int32, int32)

//go:linkname Fn1450 github.com/syumai/phpwasm2go/p88.Fn1450
func Fn1450(*base.Module, int32, int32, int32)

//go:linkname Fn1452 github.com/syumai/phpwasm2go/p148.Fn1452
func Fn1452(*base.Module, int32, int32) int32

//go:linkname Fn4839 github.com/syumai/phpwasm2go/p141.Fn4839
func Fn4839(*base.Module, int32, int32, int32) int32

//go:linkname Fn4843 github.com/syumai/phpwasm2go/p98.Fn4843
func Fn4843(*base.Module, int32, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p149.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32, int32) int32

//go:linkname Fn12008 github.com/syumai/phpwasm2go/p35.Fn12008
func Fn12008(*base.Module, int32, int32) float64

//go:linkname Fn13919 github.com/syumai/phpwasm2go/p31.Fn13919
func Fn13919(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13923 github.com/syumai/phpwasm2go/p31.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn14103 github.com/syumai/phpwasm2go/p48.Fn14103
func Fn14103(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p129.Fn14108
func Fn14108(*base.Module, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p118.Fn14111
func Fn14111(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14121 github.com/syumai/phpwasm2go/p144.Fn14121
func Fn14121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14122 github.com/syumai/phpwasm2go/p144.Fn14122
func Fn14122(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p77.Fn14125
func Fn14125(*base.Module, int32, int32, int32)

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p31.Fn14127
func Fn14127(*base.Module, int32, int32)

//go:linkname Fn14358 github.com/syumai/phpwasm2go/p31.Fn14358
func Fn14358(*base.Module, int32, int32)

//go:linkname Fn14394 github.com/syumai/phpwasm2go/p144.Fn14394
func Fn14394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14395 github.com/syumai/phpwasm2go/p144.Fn14395
func Fn14395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14489 github.com/syumai/phpwasm2go/p147.Fn14489
func Fn14489(*base.Module, int32, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p130.Fn14527
func Fn14527(*base.Module, int32, int32, int32)

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p144.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p146.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p146.Fn14532
func Fn14532(*base.Module, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p145.Fn14533
func Fn14533(*base.Module, int32, int32, int32) int32

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p129.Fn14538
func Fn14538(*base.Module, int32, int32) int32

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p88.Fn14542
func Fn14542(*base.Module, int32, int32, int32)

//go:linkname Fn14547 github.com/syumai/phpwasm2go/p15.Fn14547
func Fn14547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14558 github.com/syumai/phpwasm2go/p136.Fn14558
func Fn14558(*base.Module, int32, int32, int32) int32

//go:linkname Fn14560 github.com/syumai/phpwasm2go/p76.Fn14560
func Fn14560(*base.Module, int32, int32) int32

//go:linkname Fn14594 github.com/syumai/phpwasm2go/p11.Fn14594
func Fn14594(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14595 github.com/syumai/phpwasm2go/p148.Fn14595
func Fn14595(*base.Module, int32, int32)

//go:linkname Fn14596 github.com/syumai/phpwasm2go/p148.Fn14596
func Fn14596(*base.Module, int32, int32)

//go:linkname Fn14605 github.com/syumai/phpwasm2go/p30.Fn14605
func Fn14605(*base.Module, int32)

//go:linkname Fn14609 github.com/syumai/phpwasm2go/p66.Fn14609
func Fn14609(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14613 github.com/syumai/phpwasm2go/p93.Fn14613
func Fn14613(*base.Module, int32, int32) int32

//go:linkname Fn14630 github.com/syumai/phpwasm2go/p103.Fn14630
func Fn14630(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14632 github.com/syumai/phpwasm2go/p118.Fn14632
func Fn14632(*base.Module, int32, int32, int32) int32

//go:linkname Fn14633 github.com/syumai/phpwasm2go/p111.Fn14633
func Fn14633(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14635 github.com/syumai/phpwasm2go/p82.Fn14635
func Fn14635(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14636 github.com/syumai/phpwasm2go/p105.Fn14636
func Fn14636(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14637 github.com/syumai/phpwasm2go/p120.Fn14637
func Fn14637(*base.Module, int32, int32) int32

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p109.Fn14638
func Fn14638(*base.Module, int32, int32)

//go:linkname Fn14640 github.com/syumai/phpwasm2go/p105.Fn14640
func Fn14640(*base.Module, int32)

//go:linkname Fn14641 github.com/syumai/phpwasm2go/p134.Fn14641
func Fn14641(*base.Module, int32, int32, int32)

//go:linkname Fn14644 github.com/syumai/phpwasm2go/p148.Fn14644
func Fn14644(*base.Module, int32, int32, int32)

//go:linkname Fn14645 github.com/syumai/phpwasm2go/p76.Fn14645
func Fn14645(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14646 github.com/syumai/phpwasm2go/p90.Fn14646
func Fn14646(*base.Module, int32, int32) int32

//go:linkname Fn14647 github.com/syumai/phpwasm2go/p111.Fn14647
func Fn14647(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14648 github.com/syumai/phpwasm2go/p82.Fn14648
func Fn14648(*base.Module, int32, int32, int32)

//go:linkname Fn14649 github.com/syumai/phpwasm2go/p102.Fn14649
func Fn14649(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14650 github.com/syumai/phpwasm2go/p25.Fn14650
func Fn14650(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14651 github.com/syumai/phpwasm2go/p49.Fn14651
func Fn14651(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14652 github.com/syumai/phpwasm2go/p106.Fn14652
func Fn14652(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14653 github.com/syumai/phpwasm2go/p98.Fn14653
func Fn14653(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14824 github.com/syumai/phpwasm2go/p54.Fn14824
func Fn14824(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14827 github.com/syumai/phpwasm2go/p42.Fn14827
func Fn14827(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p139.Fn21880
func Fn21880(*base.Module, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn21986 github.com/syumai/phpwasm2go/p150.Fn21986
func Fn21986(*base.Module, int32, int32) int32

//go:linkname Fn22919 github.com/syumai/phpwasm2go/p125.Fn22919
func Fn22919(*base.Module, int32, int32) int32

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p147.Fn23001
func Fn23001(*base.Module, int32)

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23024 github.com/syumai/phpwasm2go/p151.Fn23024
func Fn23024(*base.Module, int32, int32) int32

//go:linkname Fn23026 github.com/syumai/phpwasm2go/p137.Fn23026
func Fn23026(*base.Module, int32, int32) int32

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23588 github.com/syumai/phpwasm2go/p150.Fn23588
func Fn23588(*base.Module, int32, int32) int32

//go:linkname Fn23653 github.com/syumai/phpwasm2go/p83.Fn23653
func Fn23653(*base.Module, int32) int32

//go:linkname Fn23697 github.com/syumai/phpwasm2go/p112.Fn23697
func Fn23697(*base.Module, int32) int32

//go:linkname Fn24086 github.com/syumai/phpwasm2go/p142.Fn24086
func Fn24086(*base.Module, int32) int32

//go:linkname Fn24143 github.com/syumai/phpwasm2go/p96.Fn24143
func Fn24143(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24147 github.com/syumai/phpwasm2go/p121.Fn24147
func Fn24147(*base.Module, int32, int32, int32) int32

//go:linkname Fn24271 github.com/syumai/phpwasm2go/p121.Fn24271
func Fn24271(*base.Module, int32, int32)

//go:linkname Fn24337 github.com/syumai/phpwasm2go/p133.Fn24337
func Fn24337(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24342 github.com/syumai/phpwasm2go/p84.Fn24342
func Fn24342(*base.Module, int32, int32, int32)

//go:linkname Fn24343 github.com/syumai/phpwasm2go/p115.Fn24343
func Fn24343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24396 github.com/syumai/phpwasm2go/p145.Fn24396
func Fn24396(*base.Module, int32, int32) int32

//go:linkname Fn24399 github.com/syumai/phpwasm2go/p148.Fn24399
func Fn24399(*base.Module, int32, int32)

//go:linkname Fn24400 github.com/syumai/phpwasm2go/p150.Fn24400
func Fn24400(*base.Module, int32)

//go:linkname Fn24402 github.com/syumai/phpwasm2go/p132.Fn24402
func Fn24402(*base.Module, int32, float64)

//go:linkname Fn24403 github.com/syumai/phpwasm2go/p131.Fn24403
func Fn24403(*base.Module, int32, float64, int32)

//go:linkname Fn24474 github.com/syumai/phpwasm2go/p102.Fn24474
func Fn24474(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24592 github.com/syumai/phpwasm2go/p99.Fn24592
func Fn24592(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn24611 github.com/syumai/phpwasm2go/p81.Fn24611
func Fn24611(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24613 github.com/syumai/phpwasm2go/p131.Fn24613
func Fn24613(*base.Module, int32, int32) int32

//go:linkname Fn24622 github.com/syumai/phpwasm2go/p79.Fn24622
func Fn24622(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24628 github.com/syumai/phpwasm2go/p130.Fn24628
func Fn24628(*base.Module, int32, int32) int32

//go:linkname Fn24629 github.com/syumai/phpwasm2go/p122.Fn24629
func Fn24629(*base.Module, int32)

//go:linkname Fn24630 github.com/syumai/phpwasm2go/p130.Fn24630
func Fn24630(*base.Module, int32, int32) int32

//go:linkname Fn24631 github.com/syumai/phpwasm2go/p140.Fn24631
func Fn24631(*base.Module, int32) int32

//go:linkname Fn24653 github.com/syumai/phpwasm2go/p141.Fn24653
func Fn24653(*base.Module, int32, int32) int32

//go:linkname Fn24657 github.com/syumai/phpwasm2go/p151.Fn24657
func Fn24657(*base.Module, int32, int32, int32) int32

//go:linkname Fn24662 github.com/syumai/phpwasm2go/p151.Fn24662
func Fn24662(*base.Module, int32, int32) int32

//go:linkname Fn24665 github.com/syumai/phpwasm2go/p151.Fn24665
func Fn24665(*base.Module, int32, int32) int32

//go:linkname Fn24668 github.com/syumai/phpwasm2go/p151.Fn24668
func Fn24668(*base.Module, int32, int32, int32) int32

//go:linkname Fn25712 github.com/syumai/phpwasm2go/p59.Fn25712
func Fn25712(*base.Module, int32)

//go:linkname Fn25715 github.com/syumai/phpwasm2go/p63.Fn25715
func Fn25715(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25718 github.com/syumai/phpwasm2go/p145.Fn25718
func Fn25718(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25720 github.com/syumai/phpwasm2go/p66.Fn25720
func Fn25720(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25721 github.com/syumai/phpwasm2go/p136.Fn25721
func Fn25721(*base.Module, int32, int32, int32)

//go:linkname Fn25723 github.com/syumai/phpwasm2go/p65.Fn25723
func Fn25723(*base.Module, int32, int32) int32

//go:linkname Fn26267 github.com/syumai/phpwasm2go/p151.Fn26267
func Fn26267(*base.Module, int32, int32, int32) int32

//go:linkname Fn26284 github.com/syumai/phpwasm2go/p142.Fn26284
func Fn26284(*base.Module, int32, int32, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p33.Fn26295
func Fn26295(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
