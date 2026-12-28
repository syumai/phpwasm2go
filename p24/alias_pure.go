//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1466 github.com/syumai/phpwasm2go/p151.Fn1466
func Fn1466(*base.Module, int32)

//go:linkname Fn2032 github.com/syumai/phpwasm2go/p148.Fn2032
func Fn2032(*base.Module, int32) int32

//go:linkname Fn2070 github.com/syumai/phpwasm2go/p151.Fn2070
func Fn2070(*base.Module) int32

//go:linkname Fn2071 github.com/syumai/phpwasm2go/p150.Fn2071
func Fn2071(*base.Module, int32)

//go:linkname Fn2074 github.com/syumai/phpwasm2go/p151.Fn2074
func Fn2074(*base.Module) int32

//go:linkname Fn2079 github.com/syumai/phpwasm2go/p142.Fn2079
func Fn2079(*base.Module, int32)

//go:linkname Fn2098 github.com/syumai/phpwasm2go/p140.Fn2098
func Fn2098(*base.Module, int32, int32)

//go:linkname Fn2099 github.com/syumai/phpwasm2go/p139.Fn2099
func Fn2099(*base.Module, int32, int32) int64

//go:linkname Fn2100 github.com/syumai/phpwasm2go/p138.Fn2100
func Fn2100(*base.Module, int32, int32) int64

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9545 github.com/syumai/phpwasm2go/p139.Fn9545
func Fn9545(*base.Module) int32

//go:linkname Fn9567 github.com/syumai/phpwasm2go/p140.Fn9567
func Fn9567(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9604 github.com/syumai/phpwasm2go/p142.Fn9604
func Fn9604(*base.Module, int32, int32)

//go:linkname Fn9606 github.com/syumai/phpwasm2go/p5.Fn9606
func Fn9606(*base.Module, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p109.Fn9657
func Fn9657(*base.Module, int32, int32) int32

//go:linkname Fn9680 github.com/syumai/phpwasm2go/p108.Fn9680
func Fn9680(*base.Module, int32, int32, int32) int32

//go:linkname Fn9741 github.com/syumai/phpwasm2go/p145.Fn9741
func Fn9741(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9772 github.com/syumai/phpwasm2go/p140.Fn9772
func Fn9772(*base.Module, int32, int32) int32

//go:linkname Fn9910 github.com/syumai/phpwasm2go/p148.Fn9910
func Fn9910(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9922 github.com/syumai/phpwasm2go/p150.Fn9922
func Fn9922(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10129 github.com/syumai/phpwasm2go/p89.Fn10129
func Fn10129(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10130 github.com/syumai/phpwasm2go/p102.Fn10130
func Fn10130(*base.Module, int32, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p131.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p151.Fn10211
func Fn10211(*base.Module, int32) int32

//go:linkname Fn10225 github.com/syumai/phpwasm2go/p129.Fn10225
func Fn10225(*base.Module, int32) int32

//go:linkname Fn10226 github.com/syumai/phpwasm2go/p138.Fn10226
func Fn10226(*base.Module, int32, int32)

//go:linkname Fn10235 github.com/syumai/phpwasm2go/p149.Fn10235
func Fn10235(*base.Module, int32)

//go:linkname Fn10253 github.com/syumai/phpwasm2go/p144.Fn10253
func Fn10253(*base.Module, int32, int32) int32

//go:linkname Fn10254 github.com/syumai/phpwasm2go/p151.Fn10254
func Fn10254(*base.Module, int32)

//go:linkname Fn10255 github.com/syumai/phpwasm2go/p135.Fn10255
func Fn10255(*base.Module, int32, int32) int32

//go:linkname Fn10256 github.com/syumai/phpwasm2go/p151.Fn10256
func Fn10256(*base.Module, int32)

//go:linkname Fn10257 github.com/syumai/phpwasm2go/p151.Fn10257
func Fn10257(*base.Module, int32, int32)

//go:linkname Fn10258 github.com/syumai/phpwasm2go/p148.Fn10258
func Fn10258(*base.Module, int32)

//go:linkname Fn10262 github.com/syumai/phpwasm2go/p151.Fn10262
func Fn10262(*base.Module, int32, int32)

//go:linkname Fn10263 github.com/syumai/phpwasm2go/p151.Fn10263
func Fn10263(*base.Module, int32)

//go:linkname Fn10264 github.com/syumai/phpwasm2go/p151.Fn10264
func Fn10264(*base.Module, int32)

//go:linkname Fn10265 github.com/syumai/phpwasm2go/p103.Fn10265
func Fn10265(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10266 github.com/syumai/phpwasm2go/p102.Fn10266
func Fn10266(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10280 github.com/syumai/phpwasm2go/p126.Fn10280
func Fn10280(*base.Module, int32) int32

//go:linkname Fn10281 github.com/syumai/phpwasm2go/p126.Fn10281
func Fn10281(*base.Module, int32, int32) int32

//go:linkname Fn10289 github.com/syumai/phpwasm2go/p92.Fn10289
func Fn10289(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11431 github.com/syumai/phpwasm2go/p135.Fn11431
func Fn11431(*base.Module, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p138.Fn11437
func Fn11437(*base.Module, int32) int32

//go:linkname Fn11462 github.com/syumai/phpwasm2go/p34.Fn11462
func Fn11462(*base.Module, int32) int32

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p117.Fn11465
func Fn11465(*base.Module, int32, int32, int32) int32

//go:linkname Fn11466 github.com/syumai/phpwasm2go/p114.Fn11466
func Fn11466(*base.Module, int32, int32, int32) int32

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p119.Fn11471
func Fn11471(*base.Module, int32, int32) int32

//go:linkname Fn11481 github.com/syumai/phpwasm2go/p104.Fn11481
func Fn11481(*base.Module, int32, int32, int32) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p97.Fn11482
func Fn11482(*base.Module, int32, int32) int32

//go:linkname Fn11486 github.com/syumai/phpwasm2go/p99.Fn11486
func Fn11486(*base.Module, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p93.Fn11496
func Fn11496(*base.Module, int32)

//go:linkname Fn11524 github.com/syumai/phpwasm2go/p100.Fn11524
func Fn11524(*base.Module, int32) int32

//go:linkname Fn11525 github.com/syumai/phpwasm2go/p105.Fn11525
func Fn11525(*base.Module, int32, int32) int32

//go:linkname Fn11746 github.com/syumai/phpwasm2go/p119.Fn11746
func Fn11746(*base.Module, int32) int32

//go:linkname Fn11788 github.com/syumai/phpwasm2go/p143.Fn11788
func Fn11788(*base.Module, int32, int32, int32)

//go:linkname Fn11789 github.com/syumai/phpwasm2go/p148.Fn11789
func Fn11789(*base.Module, int32)

//go:linkname Fn11802 github.com/syumai/phpwasm2go/p150.Fn11802
func Fn11802(*base.Module, int32, int32) int32

//go:linkname Fn11805 github.com/syumai/phpwasm2go/p128.Fn11805
func Fn11805(*base.Module, int32)

//go:linkname Fn11807 github.com/syumai/phpwasm2go/p145.Fn11807
func Fn11807(*base.Module, int32, int32)

//go:linkname Fn11813 github.com/syumai/phpwasm2go/p143.Fn11813
func Fn11813(*base.Module, int32) int32

//go:linkname Fn11846 github.com/syumai/phpwasm2go/p87.Fn11846
func Fn11846(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11853 github.com/syumai/phpwasm2go/p102.Fn11853
func Fn11853(*base.Module, int32, int32) int32

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p149.Fn11856
func Fn11856(*base.Module, int32)

//go:linkname Fn11861 github.com/syumai/phpwasm2go/p149.Fn11861
func Fn11861(*base.Module, int32) int32

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p127.Fn11865
func Fn11865(*base.Module, int32) float64

//go:linkname Fn11866 github.com/syumai/phpwasm2go/p124.Fn11866
func Fn11866(*base.Module, int32) int32

//go:linkname Fn11867 github.com/syumai/phpwasm2go/p80.Fn11867
func Fn11867(*base.Module, int32, int32, int32) int32

//go:linkname Fn11872 github.com/syumai/phpwasm2go/p83.Fn11872
func Fn11872(*base.Module, int32, int32, int32) int32

//go:linkname Fn11880 github.com/syumai/phpwasm2go/p134.Fn11880
func Fn11880(*base.Module, int32) int32

//go:linkname Fn11909 github.com/syumai/phpwasm2go/p150.Fn11909
func Fn11909(*base.Module, int32, int32, int32) int32

//go:linkname Fn11910 github.com/syumai/phpwasm2go/p150.Fn11910
func Fn11910(*base.Module, int32, int32, int32) int32

//go:linkname Fn11933 github.com/syumai/phpwasm2go/p35.Fn11933
func Fn11933(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p139.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12104 github.com/syumai/phpwasm2go/p148.Fn12104
func Fn12104(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn13309 github.com/syumai/phpwasm2go/p142.Fn13309
func Fn13309(*base.Module, int32, int32)

//go:linkname Fn13325 github.com/syumai/phpwasm2go/p147.Fn13325
func Fn13325(*base.Module, int32, int32) int32

//go:linkname Fn13326 github.com/syumai/phpwasm2go/p147.Fn13326
func Fn13326(*base.Module, int32, int32) int32

//go:linkname Fn13404 github.com/syumai/phpwasm2go/p87.Fn13404
func Fn13404(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13413 github.com/syumai/phpwasm2go/p124.Fn13413
func Fn13413(*base.Module, int32)

//go:linkname Fn13917 github.com/syumai/phpwasm2go/p13.Fn13917
func Fn13917(*base.Module, int32, int32, int32)

//go:linkname Fn13919 github.com/syumai/phpwasm2go/p31.Fn13919
func Fn13919(*base.Module, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13924 github.com/syumai/phpwasm2go/p115.Fn13924
func Fn13924(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13948 github.com/syumai/phpwasm2go/p145.Fn13948
func Fn13948(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13974 github.com/syumai/phpwasm2go/p126.Fn13974
func Fn13974(*base.Module, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn13999 github.com/syumai/phpwasm2go/p116.Fn13999
func Fn13999(*base.Module, int32) int32

//go:linkname Fn14009 github.com/syumai/phpwasm2go/p79.Fn14009
func Fn14009(*base.Module, int32) int32

//go:linkname Fn14010 github.com/syumai/phpwasm2go/p87.Fn14010
func Fn14010(*base.Module, int32) int32

//go:linkname Fn14011 github.com/syumai/phpwasm2go/p65.Fn14011
func Fn14011(*base.Module, int32) int32

//go:linkname Fn14103 github.com/syumai/phpwasm2go/p48.Fn14103
func Fn14103(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14107 github.com/syumai/phpwasm2go/p69.Fn14107
func Fn14107(*base.Module, int32, int32) int32

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p129.Fn14108
func Fn14108(*base.Module, int32) int32

//go:linkname Fn14124 github.com/syumai/phpwasm2go/p140.Fn14124
func Fn14124(*base.Module, int32, int32, int32)

//go:linkname Fn14127 github.com/syumai/phpwasm2go/p31.Fn14127
func Fn14127(*base.Module, int32, int32)

//go:linkname Fn14240 github.com/syumai/phpwasm2go/p115.Fn14240
func Fn14240(*base.Module, int32, int32) int32

//go:linkname Fn14249 github.com/syumai/phpwasm2go/p47.Fn14249
func Fn14249(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14256 github.com/syumai/phpwasm2go/p112.Fn14256
func Fn14256(*base.Module, int32, int32)

//go:linkname Fn14258 github.com/syumai/phpwasm2go/p107.Fn14258
func Fn14258(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14260 github.com/syumai/phpwasm2go/p136.Fn14260
func Fn14260(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14334 github.com/syumai/phpwasm2go/p125.Fn14334
func Fn14334(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14337 github.com/syumai/phpwasm2go/p101.Fn14337
func Fn14337(*base.Module, int32) int32

//go:linkname Fn14339 github.com/syumai/phpwasm2go/p123.Fn14339
func Fn14339(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14341 github.com/syumai/phpwasm2go/p76.Fn14341
func Fn14341(*base.Module, int32, int32) int32

//go:linkname Fn14343 github.com/syumai/phpwasm2go/p85.Fn14343
func Fn14343(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14345 github.com/syumai/phpwasm2go/p68.Fn14345
func Fn14345(*base.Module, int32, int32, int32) int32

//go:linkname Fn14358 github.com/syumai/phpwasm2go/p31.Fn14358
func Fn14358(*base.Module, int32, int32)

//go:linkname Fn14359 github.com/syumai/phpwasm2go/p31.Fn14359
func Fn14359(*base.Module, int32, int32, int32)

//go:linkname Fn14376 github.com/syumai/phpwasm2go/p136.Fn14376
func Fn14376(*base.Module, int32, int32, int32)

//go:linkname Fn14377 github.com/syumai/phpwasm2go/p76.Fn14377
func Fn14377(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14378 github.com/syumai/phpwasm2go/p148.Fn14378
func Fn14378(*base.Module, int32, int32) int32

//go:linkname Fn14379 github.com/syumai/phpwasm2go/p112.Fn14379
func Fn14379(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14380 github.com/syumai/phpwasm2go/p115.Fn14380
func Fn14380(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14394 github.com/syumai/phpwasm2go/p144.Fn14394
func Fn14394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14395 github.com/syumai/phpwasm2go/p144.Fn14395
func Fn14395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14459 github.com/syumai/phpwasm2go/p111.Fn14459
func Fn14459(*base.Module, int32, int32)

//go:linkname Fn14476 github.com/syumai/phpwasm2go/p10.Fn14476
func Fn14476(*base.Module, int32, int32, int32) int32

//go:linkname Fn14524 github.com/syumai/phpwasm2go/p149.Fn14524
func Fn14524(*base.Module, int32) int32

//go:linkname Fn14525 github.com/syumai/phpwasm2go/p128.Fn14525
func Fn14525(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14526 github.com/syumai/phpwasm2go/p118.Fn14526
func Fn14526(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14527 github.com/syumai/phpwasm2go/p130.Fn14527
func Fn14527(*base.Module, int32, int32, int32)

//go:linkname Fn14528 github.com/syumai/phpwasm2go/p144.Fn14528
func Fn14528(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14532 github.com/syumai/phpwasm2go/p146.Fn14532
func Fn14532(*base.Module, int32, int32) int32

//go:linkname Fn14533 github.com/syumai/phpwasm2go/p145.Fn14533
func Fn14533(*base.Module, int32, int32, int32) int32

//go:linkname Fn14534 github.com/syumai/phpwasm2go/p148.Fn14534
func Fn14534(*base.Module, int32, int32)

//go:linkname Fn14537 github.com/syumai/phpwasm2go/p120.Fn14537
func Fn14537(*base.Module, int32, int32) int32

//go:linkname Fn14538 github.com/syumai/phpwasm2go/p129.Fn14538
func Fn14538(*base.Module, int32, int32) int32

//go:linkname Fn14541 github.com/syumai/phpwasm2go/p144.Fn14541
func Fn14541(*base.Module, int32, int32)

//go:linkname Fn14542 github.com/syumai/phpwasm2go/p88.Fn14542
func Fn14542(*base.Module, int32, int32, int32)

//go:linkname Fn14543 github.com/syumai/phpwasm2go/p146.Fn14543
func Fn14543(*base.Module, int32, int32)

//go:linkname Fn14560 github.com/syumai/phpwasm2go/p76.Fn14560
func Fn14560(*base.Module, int32, int32) int32

//go:linkname Fn14591 github.com/syumai/phpwasm2go/p145.Fn14591
func Fn14591(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14596 github.com/syumai/phpwasm2go/p148.Fn14596
func Fn14596(*base.Module, int32, int32)

//go:linkname Fn14612 github.com/syumai/phpwasm2go/p149.Fn14612
func Fn14612(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn14630 github.com/syumai/phpwasm2go/p103.Fn14630
func Fn14630(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14632 github.com/syumai/phpwasm2go/p118.Fn14632
func Fn14632(*base.Module, int32, int32, int32) int32

//go:linkname Fn14634 github.com/syumai/phpwasm2go/p127.Fn14634
func Fn14634(*base.Module, int32, int32)

//go:linkname Fn14636 github.com/syumai/phpwasm2go/p105.Fn14636
func Fn14636(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14638 github.com/syumai/phpwasm2go/p109.Fn14638
func Fn14638(*base.Module, int32, int32)

//go:linkname Fn14640 github.com/syumai/phpwasm2go/p105.Fn14640
func Fn14640(*base.Module, int32)

//go:linkname Fn14641 github.com/syumai/phpwasm2go/p134.Fn14641
func Fn14641(*base.Module, int32, int32, int32)

//go:linkname Fn14648 github.com/syumai/phpwasm2go/p82.Fn14648
func Fn14648(*base.Module, int32, int32, int32)

//go:linkname Fn14649 github.com/syumai/phpwasm2go/p102.Fn14649
func Fn14649(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14650 github.com/syumai/phpwasm2go/p25.Fn14650
func Fn14650(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14651 github.com/syumai/phpwasm2go/p49.Fn14651
func Fn14651(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14653 github.com/syumai/phpwasm2go/p98.Fn14653
func Fn14653(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14655 github.com/syumai/phpwasm2go/p126.Fn14655
func Fn14655(*base.Module, int32, int32, int32) int32

//go:linkname Fn14656 github.com/syumai/phpwasm2go/p140.Fn14656
func Fn14656(*base.Module, int32, int32, int32) int32

//go:linkname Fn14657 github.com/syumai/phpwasm2go/p137.Fn14657
func Fn14657(*base.Module, int32, int32, int32)

//go:linkname Fn14658 github.com/syumai/phpwasm2go/p22.Fn14658
func Fn14658(*base.Module, int32, int32, int32) int32

//go:linkname Fn14659 github.com/syumai/phpwasm2go/p144.Fn14659
func Fn14659(*base.Module, int32, int32, int32)

//go:linkname Fn14708 github.com/syumai/phpwasm2go/p65.Fn14708
func Fn14708(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14739 github.com/syumai/phpwasm2go/p132.Fn14739
func Fn14739(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14837 github.com/syumai/phpwasm2go/p130.Fn14837
func Fn14837(*base.Module, int32, int32, int32)

//go:linkname Fn14839 github.com/syumai/phpwasm2go/p122.Fn14839
func Fn14839(*base.Module, int32, int32) int32

//go:linkname Fn20735 github.com/syumai/phpwasm2go/p141.Fn20735
func Fn20735(*base.Module, int32, int32) int32

//go:linkname Fn20879 github.com/syumai/phpwasm2go/p58.Fn20879
func Fn20879(*base.Module, int32, int32) int32

//go:linkname Fn20884 github.com/syumai/phpwasm2go/p93.Fn20884
func Fn20884(*base.Module, int32, int32)

//go:linkname Fn20885 github.com/syumai/phpwasm2go/p99.Fn20885
func Fn20885(*base.Module, int32, int32)

//go:linkname Fn20901 github.com/syumai/phpwasm2go/p75.Fn20901
func Fn20901(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p138.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p151.Fn21966
func Fn21966(*base.Module, int32) int32

//go:linkname Fn21977 github.com/syumai/phpwasm2go/p123.Fn21977
func Fn21977(*base.Module, int32, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn21983 github.com/syumai/phpwasm2go/p5.Fn21983
func Fn21983(*base.Module, int32) int32

//go:linkname Fn21987 github.com/syumai/phpwasm2go/p149.Fn21987
func Fn21987(*base.Module, int32, int32) int32

//go:linkname Fn22465 github.com/syumai/phpwasm2go/p126.Fn22465
func Fn22465(*base.Module, int32, int32) int32

//go:linkname Fn22546 github.com/syumai/phpwasm2go/p140.Fn22546
func Fn22546(*base.Module, int32, int32)

//go:linkname Fn22999 github.com/syumai/phpwasm2go/p86.Fn22999
func Fn22999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23008 github.com/syumai/phpwasm2go/p134.Fn23008
func Fn23008(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23035 github.com/syumai/phpwasm2go/p135.Fn23035
func Fn23035(*base.Module, int32, int32) int32

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p143.Fn23057
func Fn23057(*base.Module, int32, int32)

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23587 github.com/syumai/phpwasm2go/p130.Fn23587
func Fn23587(*base.Module, int32, int32, int32) int32

//go:linkname Fn24077 github.com/syumai/phpwasm2go/p150.Fn24077
func Fn24077(*base.Module, int32, int32) int32

//go:linkname Fn24078 github.com/syumai/phpwasm2go/p99.Fn24078
func Fn24078(*base.Module, int32, int32) int32

//go:linkname Fn24084 github.com/syumai/phpwasm2go/p139.Fn24084
func Fn24084(*base.Module, int32, int32)

//go:linkname Fn24086 github.com/syumai/phpwasm2go/p142.Fn24086
func Fn24086(*base.Module, int32) int32

//go:linkname Fn24226 github.com/syumai/phpwasm2go/p135.Fn24226
func Fn24226(*base.Module, int32)

//go:linkname Fn24279 github.com/syumai/phpwasm2go/p135.Fn24279
func Fn24279(*base.Module, int32, int32, int32)

//go:linkname Fn24397 github.com/syumai/phpwasm2go/p144.Fn24397
func Fn24397(*base.Module, int32, int32)

//go:linkname Fn24399 github.com/syumai/phpwasm2go/p148.Fn24399
func Fn24399(*base.Module, int32, int32)

//go:linkname Fn24400 github.com/syumai/phpwasm2go/p150.Fn24400
func Fn24400(*base.Module, int32)

//go:linkname Fn24477 github.com/syumai/phpwasm2go/p105.Fn24477
func Fn24477(*base.Module, int32, int32, int32)

//go:linkname Fn24498 github.com/syumai/phpwasm2go/p33.Fn24498
func Fn24498(*base.Module, int32)

//go:linkname Fn24500 github.com/syumai/phpwasm2go/p66.Fn24500
func Fn24500(*base.Module, int32, int32, int32)

//go:linkname Fn24506 github.com/syumai/phpwasm2go/p138.Fn24506
func Fn24506(*base.Module, int32, int32)

//go:linkname Fn24508 github.com/syumai/phpwasm2go/p149.Fn24508
func Fn24508(*base.Module, int32)

//go:linkname Fn24509 github.com/syumai/phpwasm2go/p148.Fn24509
func Fn24509(*base.Module, int32, int32)

//go:linkname Fn24512 github.com/syumai/phpwasm2go/p141.Fn24512
func Fn24512(*base.Module, int32, int32)

//go:linkname Fn24515 github.com/syumai/phpwasm2go/p150.Fn24515
func Fn24515(*base.Module, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p128.Fn24540
func Fn24540(*base.Module, int32, int32, int32)

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p90.Fn24543
func Fn24543(*base.Module, int32)

//go:linkname Fn24692 github.com/syumai/phpwasm2go/p92.Fn24692
func Fn24692(*base.Module, int32, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32
