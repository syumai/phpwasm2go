//go:build !arm64 && !amd64

package p74

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn104 github.com/syumai/phpwasm2go/p127.Fn104
func Fn104(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn332 github.com/syumai/phpwasm2go/p142.Fn332
func Fn332(*base.Module)

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn421 github.com/syumai/phpwasm2go/p142.Fn421
func Fn421(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn692 github.com/syumai/phpwasm2go/p128.Fn692
func Fn692(*base.Module, int32, int32)

//go:linkname Fn693 github.com/syumai/phpwasm2go/p116.Fn693
func Fn693(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn710 github.com/syumai/phpwasm2go/p140.Fn710
func Fn710(*base.Module, int32, int32) int32

//go:linkname Fn714 github.com/syumai/phpwasm2go/p140.Fn714
func Fn714(*base.Module, int32, int32) int32

//go:linkname Fn725 github.com/syumai/phpwasm2go/p143.Fn725
func Fn725(*base.Module, int32, int32, int32) int32

//go:linkname Fn730 github.com/syumai/phpwasm2go/p143.Fn730
func Fn730(*base.Module, int32, int32, int32) int32

//go:linkname Fn735 github.com/syumai/phpwasm2go/p59.Fn735
func Fn735(*base.Module, int32) int32

//go:linkname Fn742 github.com/syumai/phpwasm2go/p133.Fn742
func Fn742(*base.Module, int32, int32, int32, int32)

//go:linkname Fn743 github.com/syumai/phpwasm2go/p134.Fn743
func Fn743(*base.Module, int32, int32, int32)

//go:linkname Fn744 github.com/syumai/phpwasm2go/p134.Fn744
func Fn744(*base.Module, int32, int32, int32, int32)

//go:linkname Fn746 github.com/syumai/phpwasm2go/p132.Fn746
func Fn746(*base.Module, int32, int32, int32, int32)

//go:linkname Fn747 github.com/syumai/phpwasm2go/p126.Fn747
func Fn747(*base.Module, int32, int32, int32, int32)

//go:linkname Fn748 github.com/syumai/phpwasm2go/p127.Fn748
func Fn748(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn783 github.com/syumai/phpwasm2go/p142.Fn783
func Fn783(*base.Module, int32, int32, int32) int32

//go:linkname Fn789 github.com/syumai/phpwasm2go/p107.Fn789
func Fn789(*base.Module, int32, int32) int32

//go:linkname Fn793 github.com/syumai/phpwasm2go/p119.Fn793
func Fn793(*base.Module, int32, int32)

//go:linkname Fn847 github.com/syumai/phpwasm2go/p107.Fn847
func Fn847(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn848 github.com/syumai/phpwasm2go/p139.Fn848
func Fn848(*base.Module, int32, int32, int32) int32

//go:linkname Fn849 github.com/syumai/phpwasm2go/p137.Fn849
func Fn849(*base.Module, int32, int32, int32) int32

//go:linkname Fn861 github.com/syumai/phpwasm2go/p111.Fn861
func Fn861(*base.Module, int32)

//go:linkname Fn1004 github.com/syumai/phpwasm2go/p137.Fn1004
func Fn1004(*base.Module, int32, int32)

//go:linkname Fn1011 github.com/syumai/phpwasm2go/p135.Fn1011
func Fn1011(*base.Module, int32, int32) int32

//go:linkname Fn1054 github.com/syumai/phpwasm2go/p107.Fn1054
func Fn1054(*base.Module, int32, int32) int32

//go:linkname Fn1122 github.com/syumai/phpwasm2go/p142.Fn1122
func Fn1122(*base.Module, int32)

//go:linkname Fn1135 github.com/syumai/phpwasm2go/p143.Fn1135
func Fn1135(*base.Module, int32, int32, int32) int32

//go:linkname Fn3112 github.com/syumai/phpwasm2go/p137.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3113 github.com/syumai/phpwasm2go/p113.Fn3113
func Fn3113(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p111.Fn3180
func Fn3180(*base.Module, int32, int32, int32) int32

//go:linkname Fn3182 github.com/syumai/phpwasm2go/p138.Fn3182
func Fn3182(*base.Module, int32) int32

//go:linkname Fn3187 github.com/syumai/phpwasm2go/p138.Fn3187
func Fn3187(*base.Module, int32, int32) int32

//go:linkname Fn3247 github.com/syumai/phpwasm2go/p141.Fn3247
func Fn3247(*base.Module) int32

//go:linkname Fn3260 github.com/syumai/phpwasm2go/p113.Fn3260
func Fn3260(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3292 github.com/syumai/phpwasm2go/p134.Fn3292
func Fn3292(*base.Module, int32, int32, int32) int32

//go:linkname Fn3301 github.com/syumai/phpwasm2go/p133.Fn3301
func Fn3301(*base.Module)

//go:linkname Fn3307 github.com/syumai/phpwasm2go/p143.Fn3307
func Fn3307(*base.Module)

//go:linkname Fn3315 github.com/syumai/phpwasm2go/p143.Fn3315
func Fn3315(*base.Module)

//go:linkname Fn3318 github.com/syumai/phpwasm2go/p143.Fn3318
func Fn3318(*base.Module, int32)

//go:linkname Fn3321 github.com/syumai/phpwasm2go/p97.Fn3321
func Fn3321(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3322 github.com/syumai/phpwasm2go/p121.Fn3322
func Fn3322(*base.Module, int32) int32

//go:linkname Fn3325 github.com/syumai/phpwasm2go/p139.Fn3325
func Fn3325(*base.Module, int32, int32)

//go:linkname Fn3328 github.com/syumai/phpwasm2go/p87.Fn3328
func Fn3328(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3329 github.com/syumai/phpwasm2go/p137.Fn3329
func Fn3329(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3342 github.com/syumai/phpwasm2go/p141.Fn3342
func Fn3342(*base.Module, int32)

//go:linkname Fn3513 github.com/syumai/phpwasm2go/p137.Fn3513
func Fn3513(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3515 github.com/syumai/phpwasm2go/p143.Fn3515
func Fn3515(*base.Module)

//go:linkname Fn3520 github.com/syumai/phpwasm2go/p119.Fn3520
func Fn3520(*base.Module, int32, int32, int32) int32

//go:linkname Fn3524 github.com/syumai/phpwasm2go/p143.Fn3524
func Fn3524(*base.Module)

//go:linkname Fn3543 github.com/syumai/phpwasm2go/p125.Fn3543
func Fn3543(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3544 github.com/syumai/phpwasm2go/p103.Fn3544
func Fn3544(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4406 github.com/syumai/phpwasm2go/p115.Fn4406
func Fn4406(*base.Module, int32, int32, int32) int32

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4433 github.com/syumai/phpwasm2go/p52.Fn4433
func Fn4433(*base.Module, int32) int32

//go:linkname Fn4438 github.com/syumai/phpwasm2go/p115.Fn4438
func Fn4438(*base.Module, int32) int32

//go:linkname Fn4477 github.com/syumai/phpwasm2go/p141.Fn4477
func Fn4477(*base.Module, int32)

//go:linkname Fn4486 github.com/syumai/phpwasm2go/p104.Fn4486
func Fn4486(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4500 github.com/syumai/phpwasm2go/p141.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p128.Fn4525
func Fn4525(*base.Module, int32, int32, int32)

//go:linkname Fn4527 github.com/syumai/phpwasm2go/p143.Fn4527
func Fn4527(*base.Module, int32, int32)

//go:linkname Fn4529 github.com/syumai/phpwasm2go/p143.Fn4529
func Fn4529(*base.Module, int32, int32)

//go:linkname Fn4540 github.com/syumai/phpwasm2go/p142.Fn4540
func Fn4540(*base.Module, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4560 github.com/syumai/phpwasm2go/p139.Fn4560
func Fn4560(*base.Module) int32

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p32.Fn4588
func Fn4588(*base.Module, int32) int32

//go:linkname Fn4592 github.com/syumai/phpwasm2go/p108.Fn4592
func Fn4592(*base.Module, int32, int32, int32) int32

//go:linkname Fn4594 github.com/syumai/phpwasm2go/p124.Fn4594
func Fn4594(*base.Module, int32, int32, int32) int32

//go:linkname Fn4597 github.com/syumai/phpwasm2go/p112.Fn4597
func Fn4597(*base.Module, int32, int32) int32

//go:linkname Fn4606 github.com/syumai/phpwasm2go/p92.Fn4606
func Fn4606(*base.Module, int32, int32) int32

//go:linkname Fn4608 github.com/syumai/phpwasm2go/p92.Fn4608
func Fn4608(*base.Module, int32, int32, int32) int32

//go:linkname Fn4610 github.com/syumai/phpwasm2go/p95.Fn4610
func Fn4610(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p83.Fn4616
func Fn4616(*base.Module, int32, int32, int32) int32

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4685 github.com/syumai/phpwasm2go/p93.Fn4685
func Fn4685(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4723 github.com/syumai/phpwasm2go/p140.Fn4723
func Fn4723(*base.Module, int32) int32

//go:linkname Fn4724 github.com/syumai/phpwasm2go/p117.Fn4724
func Fn4724(*base.Module, int32) int32

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p118.Fn4727
func Fn4727(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5019 github.com/syumai/phpwasm2go/p131.Fn5019
func Fn5019(*base.Module) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p132.Fn5030
func Fn5030(*base.Module, int32)

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p58.Fn5035
func Fn5035(*base.Module, int32, int32) int32

//go:linkname Fn5037 github.com/syumai/phpwasm2go/p136.Fn5037
func Fn5037(*base.Module, int32, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/phpwasm2go/p136.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5043 github.com/syumai/phpwasm2go/p137.Fn5043
func Fn5043(*base.Module, int32) int32

//go:linkname Fn5046 github.com/syumai/phpwasm2go/p10.Fn5046
func Fn5046(*base.Module, int32) int32

//go:linkname Fn5051 github.com/syumai/phpwasm2go/p117.Fn5051
func Fn5051(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5291 github.com/syumai/phpwasm2go/p92.Fn5291
func Fn5291(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5294 github.com/syumai/phpwasm2go/p134.Fn5294
func Fn5294(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5297 github.com/syumai/phpwasm2go/p138.Fn5297
func Fn5297(*base.Module, int32)

//go:linkname Fn5316 github.com/syumai/phpwasm2go/p122.Fn5316
func Fn5316(*base.Module, int32) int32

//go:linkname Fn5475 github.com/syumai/phpwasm2go/p121.Fn5475
func Fn5475(*base.Module, int32, int32) int32

//go:linkname Fn5486 github.com/syumai/phpwasm2go/p125.Fn5486
func Fn5486(*base.Module, int32)

//go:linkname Fn5487 github.com/syumai/phpwasm2go/p122.Fn5487
func Fn5487(*base.Module, int32, int32) int32

//go:linkname Fn6067 github.com/syumai/phpwasm2go/p140.Fn6067
func Fn6067(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6072 github.com/syumai/phpwasm2go/p122.Fn6072
func Fn6072(*base.Module, int32) int32

//go:linkname Fn6078 github.com/syumai/phpwasm2go/p119.Fn6078
func Fn6078(*base.Module, int32, int32)

//go:linkname Fn6080 github.com/syumai/phpwasm2go/p131.Fn6080
func Fn6080(*base.Module, int32, int32)

//go:linkname Fn6088 github.com/syumai/phpwasm2go/p124.Fn6088
func Fn6088(*base.Module, int32, int32) int32

//go:linkname Fn6091 github.com/syumai/phpwasm2go/p89.Fn6091
func Fn6091(*base.Module, int32, int32) int32

//go:linkname Fn6217 github.com/syumai/phpwasm2go/p143.Fn6217
func Fn6217(*base.Module, int32, int32, int32)

//go:linkname Fn6220 github.com/syumai/phpwasm2go/p143.Fn6220
func Fn6220(*base.Module, int32) int32

//go:linkname Fn6269 github.com/syumai/phpwasm2go/p142.Fn6269
func Fn6269(*base.Module, int32) int32

//go:linkname Fn6274 github.com/syumai/phpwasm2go/p143.Fn6274
func Fn6274(*base.Module, int32, int32) int32

//go:linkname Fn6277 github.com/syumai/phpwasm2go/p25.Fn6277
func Fn6277(*base.Module, int32, int32) int32

//go:linkname Fn6280 github.com/syumai/phpwasm2go/p137.Fn6280
func Fn6280(*base.Module, int32, int32)

//go:linkname Fn6284 github.com/syumai/phpwasm2go/p140.Fn6284
func Fn6284(*base.Module, int32)

//go:linkname Fn6287 github.com/syumai/phpwasm2go/p143.Fn6287
func Fn6287(*base.Module, int32)

//go:linkname Fn6319 github.com/syumai/phpwasm2go/p128.Fn6319
func Fn6319(*base.Module, int32, int32) int32

//go:linkname Fn6358 github.com/syumai/phpwasm2go/p142.Fn6358
func Fn6358(*base.Module, int32, int32, int32) int32

//go:linkname Fn6424 github.com/syumai/phpwasm2go/p142.Fn6424
func Fn6424(*base.Module, int32, int32)

//go:linkname Fn6434 github.com/syumai/phpwasm2go/p140.Fn6434
func Fn6434(*base.Module, int32)

//go:linkname Fn6435 github.com/syumai/phpwasm2go/p142.Fn6435
func Fn6435(*base.Module, int32, int32, int32)

//go:linkname Fn6444 github.com/syumai/phpwasm2go/p140.Fn6444
func Fn6444(*base.Module, int32) int32

//go:linkname Fn6448 github.com/syumai/phpwasm2go/p112.Fn6448
func Fn6448(*base.Module, int32)

//go:linkname Fn6473 github.com/syumai/phpwasm2go/p140.Fn6473
func Fn6473(*base.Module, int32, int32, int32) int32

//go:linkname Fn6482 github.com/syumai/phpwasm2go/p137.Fn6482
func Fn6482(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6515 github.com/syumai/phpwasm2go/p137.Fn6515
func Fn6515(*base.Module, int32)

//go:linkname Fn6517 github.com/syumai/phpwasm2go/p122.Fn6517
func Fn6517(*base.Module, int32) int32

//go:linkname Fn6518 github.com/syumai/phpwasm2go/p135.Fn6518
func Fn6518(*base.Module, int32, int32) int32

//go:linkname Fn6519 github.com/syumai/phpwasm2go/p142.Fn6519
func Fn6519(*base.Module, int32, int32) int32

//go:linkname Fn6532 github.com/syumai/phpwasm2go/p131.Fn6532
func Fn6532(*base.Module, int32, int32) int32

//go:linkname Fn6571 github.com/syumai/phpwasm2go/p136.Fn6571
func Fn6571(*base.Module, int32, int32) int32

//go:linkname Fn6575 github.com/syumai/phpwasm2go/p120.Fn6575
func Fn6575(*base.Module, int32) int32

//go:linkname Fn6578 github.com/syumai/phpwasm2go/p142.Fn6578
func Fn6578(*base.Module, int32) int32

//go:linkname Fn6584 github.com/syumai/phpwasm2go/p86.Fn6584
func Fn6584(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6585 github.com/syumai/phpwasm2go/p122.Fn6585
func Fn6585(*base.Module, int32) int32

//go:linkname Fn6599 github.com/syumai/phpwasm2go/p143.Fn6599
func Fn6599(*base.Module, int32, int32, int32) int32

//go:linkname Fn6642 github.com/syumai/phpwasm2go/p139.Fn6642
func Fn6642(*base.Module, int32) int32

//go:linkname Fn6745 github.com/syumai/phpwasm2go/p140.Fn6745
func Fn6745(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6845 github.com/syumai/phpwasm2go/p127.Fn6845
func Fn6845(*base.Module, int32, int32) int32

//go:linkname Fn7032 github.com/syumai/phpwasm2go/p141.Fn7032
func Fn7032(*base.Module, int32)

//go:linkname Fn7266 github.com/syumai/phpwasm2go/p140.Fn7266
func Fn7266(*base.Module, int32, int32, int32)

//go:linkname Fn7268 github.com/syumai/phpwasm2go/p121.Fn7268
func Fn7268(*base.Module, int32, int32) int32

//go:linkname Fn7269 github.com/syumai/phpwasm2go/p82.Fn7269
func Fn7269(*base.Module, int32) int32

//go:linkname Fn7270 github.com/syumai/phpwasm2go/p116.Fn7270
func Fn7270(*base.Module, int32, int32) int32

//go:linkname Fn7271 github.com/syumai/phpwasm2go/p142.Fn7271
func Fn7271(*base.Module, int32, int32, int32) int32

//go:linkname Fn7285 github.com/syumai/phpwasm2go/p136.Fn7285
func Fn7285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7475 github.com/syumai/phpwasm2go/p143.Fn7475
func Fn7475(*base.Module, int32, int32, int32) int32

//go:linkname Fn7502 github.com/syumai/phpwasm2go/p92.Fn7502
func Fn7502(*base.Module, int32, int32) int32

//go:linkname Fn7582 github.com/syumai/phpwasm2go/p143.Fn7582
func Fn7582(*base.Module, int32)

//go:linkname Fn7586 github.com/syumai/phpwasm2go/p123.Fn7586
func Fn7586(*base.Module, int32, int32, int32) int32

//go:linkname Fn7617 github.com/syumai/phpwasm2go/p110.Fn7617
func Fn7617(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7647 github.com/syumai/phpwasm2go/p140.Fn7647
func Fn7647(*base.Module, int32)

//go:linkname Fn7648 github.com/syumai/phpwasm2go/p127.Fn7648
func Fn7648(*base.Module, int32, int32, int32) int32

//go:linkname Fn7742 github.com/syumai/phpwasm2go/p109.Fn7742
func Fn7742(*base.Module, int32, int32, int32) int32

//go:linkname Fn8043 github.com/syumai/phpwasm2go/p143.Fn8043
func Fn8043(*base.Module, int32, int32, int32) int32

//go:linkname Fn8046 github.com/syumai/phpwasm2go/p135.Fn8046
func Fn8046(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8433 github.com/syumai/phpwasm2go/p142.Fn8433
func Fn8433(*base.Module, int32, int32) int32

//go:linkname Fn8435 github.com/syumai/phpwasm2go/p49.Fn8435
func Fn8435(*base.Module, int32, int32) int32

//go:linkname Fn8437 github.com/syumai/phpwasm2go/p49.Fn8437
func Fn8437(*base.Module, int32, int32) int32

//go:linkname Fn8441 github.com/syumai/phpwasm2go/p49.Fn8441
func Fn8441(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8445 github.com/syumai/phpwasm2go/p139.Fn8445
func Fn8445(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8671 github.com/syumai/phpwasm2go/p131.Fn8671
func Fn8671(*base.Module, int32) int32

//go:linkname Fn8672 github.com/syumai/phpwasm2go/p134.Fn8672
func Fn8672(*base.Module, int32) int32

//go:linkname Fn8674 github.com/syumai/phpwasm2go/p142.Fn8674
func Fn8674(*base.Module, int32, int32, int32) int32

//go:linkname Fn8675 github.com/syumai/phpwasm2go/p143.Fn8675
func Fn8675(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8677 github.com/syumai/phpwasm2go/p142.Fn8677
func Fn8677(*base.Module, int32, int32) int32

//go:linkname Fn8717 github.com/syumai/phpwasm2go/p143.Fn8717
func Fn8717(*base.Module, int32, int32) int32

//go:linkname Fn8722 github.com/syumai/phpwasm2go/p128.Fn8722
func Fn8722(*base.Module, int32, int32, int32) int32

//go:linkname Fn8723 github.com/syumai/phpwasm2go/p143.Fn8723
func Fn8723(*base.Module, int32, int32) int32

//go:linkname Fn8724 github.com/syumai/phpwasm2go/p129.Fn8724
func Fn8724(*base.Module, int32, int32) int32

//go:linkname Fn9726 github.com/syumai/phpwasm2go/p89.Fn9726
func Fn9726(*base.Module, int32, int32) int32

//go:linkname Fn9772 github.com/syumai/phpwasm2go/p112.Fn9772
func Fn9772(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9773 github.com/syumai/phpwasm2go/p129.Fn9773
func Fn9773(*base.Module, int32, int32, int32)

//go:linkname Fn10229 github.com/syumai/phpwasm2go/p75.Fn10229
func Fn10229(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10650 github.com/syumai/phpwasm2go/p90.Fn10650
func Fn10650(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10651 github.com/syumai/phpwasm2go/p125.Fn10651
func Fn10651(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11569 github.com/syumai/phpwasm2go/p119.Fn11569
func Fn11569(*base.Module, int32, int32) int32

//go:linkname Fn11755 github.com/syumai/phpwasm2go/p25.Fn11755
func Fn11755(*base.Module)

//go:linkname Fn11756 github.com/syumai/phpwasm2go/p25.Fn11756
func Fn11756(*base.Module, int32, int32, int32)

//go:linkname Fn11757 github.com/syumai/phpwasm2go/p25.Fn11757
func Fn11757(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11759 github.com/syumai/phpwasm2go/p25.Fn11759
func Fn11759(*base.Module, int32, int32, int32) int32

//go:linkname Fn11760 github.com/syumai/phpwasm2go/p25.Fn11760
func Fn11760(*base.Module, int32, int32, int32) int32

//go:linkname Fn11762 github.com/syumai/phpwasm2go/p25.Fn11762
func Fn11762(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11763 github.com/syumai/phpwasm2go/p141.Fn11763
func Fn11763(*base.Module, int32, int32, int32)

//go:linkname Fn11765 github.com/syumai/phpwasm2go/p140.Fn11765
func Fn11765(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p12.Fn12226
func Fn12226(*base.Module, int32, int32, int32)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12244 github.com/syumai/phpwasm2go/p12.Fn12244
func Fn12244(*base.Module, int32, int32) int32

//go:linkname Fn12246 github.com/syumai/phpwasm2go/p12.Fn12246
func Fn12246(*base.Module, int32, int32, int32)

//go:linkname Fn12250 github.com/syumai/phpwasm2go/p139.Fn12250
func Fn12250(*base.Module, int32, int32, int32)

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12252 github.com/syumai/phpwasm2go/p12.Fn12252
func Fn12252(*base.Module, int32, int32, int64) int32

//go:linkname Fn12255 github.com/syumai/phpwasm2go/p112.Fn12255
func Fn12255(*base.Module, int32) int32

//go:linkname Fn12290 github.com/syumai/phpwasm2go/p12.Fn12290
func Fn12290(*base.Module, int32, int32, int32)

//go:linkname Fn12293 github.com/syumai/phpwasm2go/p142.Fn12293
func Fn12293(*base.Module, int32, int64)

//go:linkname Fn12349 github.com/syumai/phpwasm2go/p125.Fn12349
func Fn12349(*base.Module, int32)

//go:linkname Fn12352 github.com/syumai/phpwasm2go/p126.Fn12352
func Fn12352(*base.Module, int32) int32

//go:linkname Fn12356 github.com/syumai/phpwasm2go/p142.Fn12356
func Fn12356(*base.Module, int32, int32) int32

//go:linkname Fn12361 github.com/syumai/phpwasm2go/p105.Fn12361
func Fn12361(*base.Module, int32) int32

//go:linkname Fn12364 github.com/syumai/phpwasm2go/p119.Fn12364
func Fn12364(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12366 github.com/syumai/phpwasm2go/p127.Fn12366
func Fn12366(*base.Module, int32)

//go:linkname Fn12377 github.com/syumai/phpwasm2go/p120.Fn12377
func Fn12377(*base.Module, int32, int32, int32)

//go:linkname Fn12387 github.com/syumai/phpwasm2go/p132.Fn12387
func Fn12387(*base.Module, int32, int32) int32

//go:linkname Fn12410 github.com/syumai/phpwasm2go/p94.Fn12410
func Fn12410(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12416 github.com/syumai/phpwasm2go/p65.Fn12416
func Fn12416(*base.Module, int32, int32) int32

//go:linkname Fn12454 github.com/syumai/phpwasm2go/p86.Fn12454
func Fn12454(*base.Module, int32, int32) int32

//go:linkname Fn12586 github.com/syumai/phpwasm2go/p120.Fn12586
func Fn12586(*base.Module, int32, int32, int64) int32

//go:linkname Fn12670 github.com/syumai/phpwasm2go/p18.Fn12670
func Fn12670(*base.Module, int32, int32)

//go:linkname Fn12732 github.com/syumai/phpwasm2go/p141.Fn12732
func Fn12732(*base.Module, int32, int32, int32)

//go:linkname Fn12761 github.com/syumai/phpwasm2go/p93.Fn12761
func Fn12761(*base.Module, int32, int32, int32)

//go:linkname Fn12764 github.com/syumai/phpwasm2go/p113.Fn12764
func Fn12764(*base.Module, int32)

//go:linkname Fn12868 github.com/syumai/phpwasm2go/p124.Fn12868
func Fn12868(*base.Module, int32, int32, int32)

//go:linkname Fn12935 github.com/syumai/phpwasm2go/p99.Fn12935
func Fn12935(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12937 github.com/syumai/phpwasm2go/p97.Fn12937
func Fn12937(*base.Module, int32) int32

//go:linkname Fn13059 github.com/syumai/phpwasm2go/p112.Fn13059
func Fn13059(*base.Module, int32) int32

//go:linkname Fn13060 github.com/syumai/phpwasm2go/p109.Fn13060
func Fn13060(*base.Module, int32, int32) int32

//go:linkname Fn13477 github.com/syumai/phpwasm2go/p143.Fn13477
func Fn13477(*base.Module, int32, int32) int32

//go:linkname Fn13478 github.com/syumai/phpwasm2go/p140.Fn13478
func Fn13478(*base.Module, int32)

//go:linkname Fn13485 github.com/syumai/phpwasm2go/p137.Fn13485
func Fn13485(*base.Module, int32, int32) int32

//go:linkname Fn13491 github.com/syumai/phpwasm2go/p141.Fn13491
func Fn13491(*base.Module, int32) int32

//go:linkname Fn13498 github.com/syumai/phpwasm2go/p129.Fn13498
func Fn13498(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13500 github.com/syumai/phpwasm2go/p52.Fn13500
func Fn13500(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13509 github.com/syumai/phpwasm2go/p129.Fn13509
func Fn13509(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13623 github.com/syumai/phpwasm2go/p138.Fn13623
func Fn13623(*base.Module, int32, int32, int32)

//go:linkname Fn13624 github.com/syumai/phpwasm2go/p141.Fn13624
func Fn13624(*base.Module, int32, int32)

//go:linkname Fn14282 github.com/syumai/phpwasm2go/p136.Fn14282
func Fn14282(*base.Module, int32, int32) int32

//go:linkname Fn14346 github.com/syumai/phpwasm2go/p135.Fn14346
func Fn14346(*base.Module, int32, int32)

//go:linkname Fn14350 github.com/syumai/phpwasm2go/p123.Fn14350
func Fn14350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14662 github.com/syumai/phpwasm2go/p98.Fn14662
func Fn14662(*base.Module, int32, int32, int32)

//go:linkname Fn14711 github.com/syumai/phpwasm2go/p142.Fn14711
func Fn14711(*base.Module, int32, int32)

//go:linkname Fn14713 github.com/syumai/phpwasm2go/p141.Fn14713
func Fn14713(*base.Module, int32, int32, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17156 github.com/syumai/phpwasm2go/p142.Fn17156
func Fn17156(*base.Module, float64) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p81.Fn17175
func Fn17175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17176 github.com/syumai/phpwasm2go/p97.Fn17176
func Fn17176(*base.Module, int32, int32, int32) int32

//go:linkname Fn17182 github.com/syumai/phpwasm2go/p142.Fn17182
func Fn17182(*base.Module, int32, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17191 github.com/syumai/phpwasm2go/p72.Fn17191
func Fn17191(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p143.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p129.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17224 github.com/syumai/phpwasm2go/p97.Fn17224
func Fn17224(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17232 github.com/syumai/phpwasm2go/p137.Fn17232
func Fn17232(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17233 github.com/syumai/phpwasm2go/p135.Fn17233
func Fn17233(*base.Module, int32, int32)

//go:linkname Fn17279 github.com/syumai/phpwasm2go/p140.Fn17279
func Fn17279(*base.Module, int32)

//go:linkname Fn17303 github.com/syumai/phpwasm2go/p127.Fn17303
func Fn17303(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17315 github.com/syumai/phpwasm2go/p143.Fn17315
func Fn17315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17344 github.com/syumai/phpwasm2go/p141.Fn17344
func Fn17344(*base.Module, int32, int32) int32

//go:linkname Fn17405 github.com/syumai/phpwasm2go/p133.Fn17405
func Fn17405(*base.Module, int32)

//go:linkname Fn17415 github.com/syumai/phpwasm2go/p124.Fn17415
func Fn17415(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17420 github.com/syumai/phpwasm2go/p122.Fn17420
func Fn17420(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17430 github.com/syumai/phpwasm2go/p4.Fn17430
func Fn17430(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17443 github.com/syumai/phpwasm2go/p4.Fn17443
func Fn17443(*base.Module, int32, int32, int32) int32

//go:linkname Fn17494 github.com/syumai/phpwasm2go/p117.Fn17494
func Fn17494(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17529 github.com/syumai/phpwasm2go/p4.Fn17529
func Fn17529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17544 github.com/syumai/phpwasm2go/p4.Fn17544
func Fn17544(*base.Module, int32, int32)

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17666 github.com/syumai/phpwasm2go/p126.Fn17666
func Fn17666(*base.Module, int32) int32

//go:linkname Fn17675 github.com/syumai/phpwasm2go/p143.Fn17675
func Fn17675(*base.Module, int32) int32

//go:linkname Fn17676 github.com/syumai/phpwasm2go/p142.Fn17676
func Fn17676(*base.Module, int32, int32) int32

//go:linkname Fn17677 github.com/syumai/phpwasm2go/p143.Fn17677
func Fn17677(*base.Module, int32, int32) int32

//go:linkname Fn17679 github.com/syumai/phpwasm2go/p128.Fn17679
func Fn17679(*base.Module, int32, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p126.Fn17710
func Fn17710(*base.Module, int32) int32

//go:linkname Fn17726 github.com/syumai/phpwasm2go/p121.Fn17726
func Fn17726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17745 github.com/syumai/phpwasm2go/p48.Fn17745
func Fn17745(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17760 github.com/syumai/phpwasm2go/p19.Fn17760
func Fn17760(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17773 github.com/syumai/phpwasm2go/p114.Fn17773
func Fn17773(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17777 github.com/syumai/phpwasm2go/p104.Fn17777
func Fn17777(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17828 github.com/syumai/phpwasm2go/p141.Fn17828
func Fn17828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17829 github.com/syumai/phpwasm2go/p140.Fn17829
func Fn17829(*base.Module, int32) int32

//go:linkname Fn17831 github.com/syumai/phpwasm2go/p137.Fn17831
func Fn17831(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17922 github.com/syumai/phpwasm2go/p131.Fn17922
func Fn17922(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17923 github.com/syumai/phpwasm2go/p140.Fn17923
func Fn17923(*base.Module, int32)

//go:linkname Fn18060 github.com/syumai/phpwasm2go/p142.Fn18060
func Fn18060(*base.Module, int32) int32

//go:linkname Fn18193 github.com/syumai/phpwasm2go/p129.Fn18193
func Fn18193(*base.Module, int32, int32, int32) int32

//go:linkname Fn18197 github.com/syumai/phpwasm2go/p142.Fn18197
func Fn18197(*base.Module, int32)

//go:linkname Fn18203 github.com/syumai/phpwasm2go/p142.Fn18203
func Fn18203(*base.Module, int32, int32)

//go:linkname Fn18317 github.com/syumai/phpwasm2go/p135.Fn18317
func Fn18317(*base.Module, int32) int32

//go:linkname Fn18412 github.com/syumai/phpwasm2go/p127.Fn18412
func Fn18412(*base.Module, int32, int32, int32) int32

//go:linkname Fn18414 github.com/syumai/phpwasm2go/p134.Fn18414
func Fn18414(*base.Module, int32, int32, int32)

//go:linkname Fn18967 github.com/syumai/phpwasm2go/p128.Fn18967
func Fn18967(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19346 github.com/syumai/phpwasm2go/p142.Fn19346
func Fn19346(*base.Module, int32, int32, int32) int32

//go:linkname Fn19351 github.com/syumai/phpwasm2go/p142.Fn19351
func Fn19351(*base.Module, int32, int32) int32

//go:linkname Fn19354 github.com/syumai/phpwasm2go/p142.Fn19354
func Fn19354(*base.Module, int32, int32) int32

//go:linkname Fn19357 github.com/syumai/phpwasm2go/p142.Fn19357
func Fn19357(*base.Module, int32, int32, int32) int32

//go:linkname Fn19361 github.com/syumai/phpwasm2go/p94.Fn19361
func Fn19361(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn19402 github.com/syumai/phpwasm2go/p123.Fn19402
func Fn19402(*base.Module, int32, int32) int32

//go:linkname Fn19950 github.com/syumai/phpwasm2go/p107.Fn19950
func Fn19950(*base.Module, int32, int32, int32, int32)

//go:linkname Fn20786 github.com/syumai/phpwasm2go/p130.Fn20786
func Fn20786(*base.Module, int32, int32, int32) int32

//go:linkname Fn21114 github.com/syumai/phpwasm2go/p133.Fn21114
func Fn21114(*base.Module, int32, int32)

//go:linkname Fn21859 github.com/syumai/phpwasm2go/p142.Fn21859
func Fn21859(*base.Module) int32

//go:linkname Fn21898 github.com/syumai/phpwasm2go/p133.Fn21898
func Fn21898(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22140 github.com/syumai/phpwasm2go/p123.Fn22140
func Fn22140(*base.Module, int32, int32) int32

//go:linkname Fn22145 github.com/syumai/phpwasm2go/p110.Fn22145
func Fn22145(*base.Module, int32, int32, int32)

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p66.Fn23001
func Fn23001(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p69.Fn23004
func Fn23004(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23147 github.com/syumai/phpwasm2go/p86.Fn23147
func Fn23147(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23173 github.com/syumai/phpwasm2go/p143.Fn23173
func Fn23173(*base.Module, int32, int32) int32

//go:linkname Fn23190 github.com/syumai/phpwasm2go/p143.Fn23190
func Fn23190(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23965 github.com/syumai/phpwasm2go/p143.Fn23965
func Fn23965(*base.Module, int32) int32

//go:linkname Fn23978 github.com/syumai/phpwasm2go/p135.Fn23978
func Fn23978(*base.Module, int32, int32) int32

//go:linkname Fn23980 github.com/syumai/phpwasm2go/p104.Fn23980
func Fn23980(*base.Module, int32, int32) int32

//go:linkname Fn23987 github.com/syumai/phpwasm2go/p134.Fn23987
func Fn23987(*base.Module, int32, int32, int64, int32) int64

//go:linkname Fn23990 github.com/syumai/phpwasm2go/p124.Fn23990
func Fn23990(*base.Module, int32, int32, int64) int64

//go:linkname Fn24281 github.com/syumai/phpwasm2go/p35.Fn24281
func Fn24281(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24347 github.com/syumai/phpwasm2go/p123.Fn24347
func Fn24347(*base.Module, int32, int32, int32) int32

//go:linkname Fn24348 github.com/syumai/phpwasm2go/p67.Fn24348
func Fn24348(*base.Module, int32, int32, int32) int32

//go:linkname Fn24353 github.com/syumai/phpwasm2go/p137.Fn24353
func Fn24353(*base.Module, int32) int32

//go:linkname Fn24364 github.com/syumai/phpwasm2go/p143.Fn24364
func Fn24364(*base.Module, int32, int64, int32) int32

//go:linkname Fn24400 github.com/syumai/phpwasm2go/p136.Fn24400
func Fn24400(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24401 github.com/syumai/phpwasm2go/p136.Fn24401
func Fn24401(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24448 github.com/syumai/phpwasm2go/p85.Fn24448
func Fn24448(*base.Module, int32, int32) int32

//go:linkname Fn24471 github.com/syumai/phpwasm2go/p98.Fn24471
func Fn24471(*base.Module, float64) float64

//go:linkname Fn24543 github.com/syumai/phpwasm2go/p139.Fn24543
func Fn24543(*base.Module, int32, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24738 github.com/syumai/phpwasm2go/p130.Fn24738
func Fn24738(*base.Module, int32, int32) int32
