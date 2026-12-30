//go:build !arm64 && !amd64

package p38

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn164 github.com/syumai/phpwasm2go/p142.Fn164
func Fn164(*base.Module, int32)

//go:linkname Fn165 github.com/syumai/phpwasm2go/p142.Fn165
func Fn165(*base.Module, int32, int32)

//go:linkname Fn520 github.com/syumai/phpwasm2go/p90.Fn520
func Fn520(*base.Module, int32)

//go:linkname Fn729 github.com/syumai/phpwasm2go/p62.Fn729
func Fn729(*base.Module, int32)

//go:linkname Fn789 github.com/syumai/phpwasm2go/p107.Fn789
func Fn789(*base.Module, int32, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p34.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn905 github.com/syumai/phpwasm2go/p141.Fn905
func Fn905(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3259 github.com/syumai/phpwasm2go/p139.Fn3259
func Fn3259(*base.Module)

//go:linkname Fn3280 github.com/syumai/phpwasm2go/p122.Fn3280
func Fn3280(*base.Module, int32) int32

//go:linkname Fn3298 github.com/syumai/phpwasm2go/p87.Fn3298
func Fn3298(*base.Module, int32)

//go:linkname Fn3302 github.com/syumai/phpwasm2go/p126.Fn3302
func Fn3302(*base.Module, int32)

//go:linkname Fn3314 github.com/syumai/phpwasm2go/p130.Fn3314
func Fn3314(*base.Module, int32, int32)

//go:linkname Fn3325 github.com/syumai/phpwasm2go/p139.Fn3325
func Fn3325(*base.Module, int32, int32)

//go:linkname Fn3334 github.com/syumai/phpwasm2go/p139.Fn3334
func Fn3334(*base.Module, int32)

//go:linkname Fn3337 github.com/syumai/phpwasm2go/p129.Fn3337
func Fn3337(*base.Module, int32)

//go:linkname Fn3339 github.com/syumai/phpwasm2go/p128.Fn3339
func Fn3339(*base.Module, int32, int32, int32) int32

//go:linkname Fn3342 github.com/syumai/phpwasm2go/p141.Fn3342
func Fn3342(*base.Module, int32)

//go:linkname Fn3344 github.com/syumai/phpwasm2go/p87.Fn3344
func Fn3344(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3345 github.com/syumai/phpwasm2go/p72.Fn3345
func Fn3345(*base.Module, int32) int32

//go:linkname Fn3777 github.com/syumai/phpwasm2go/p143.Fn3777
func Fn3777(*base.Module, int32, int32)

//go:linkname Fn4424 github.com/syumai/phpwasm2go/p121.Fn4424
func Fn4424(*base.Module, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p128.Fn4525
func Fn4525(*base.Module, int32, int32, int32)

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p123.Fn4554
func Fn4554(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p105.Fn4556
func Fn4556(*base.Module, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4598 github.com/syumai/phpwasm2go/p69.Fn4598
func Fn4598(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4604 github.com/syumai/phpwasm2go/p142.Fn4604
func Fn4604(*base.Module, int32, int32) int32

//go:linkname Fn4618 github.com/syumai/phpwasm2go/p91.Fn4618
func Fn4618(*base.Module, int32)

//go:linkname Fn4620 github.com/syumai/phpwasm2go/p88.Fn4620
func Fn4620(*base.Module, int32)

//go:linkname Fn4630 github.com/syumai/phpwasm2go/p134.Fn4630
func Fn4630(*base.Module, int32, int32) int32

//go:linkname Fn4685 github.com/syumai/phpwasm2go/p93.Fn4685
func Fn4685(*base.Module, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4702 github.com/syumai/phpwasm2go/p136.Fn4702
func Fn4702(*base.Module, int32)

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5010 github.com/syumai/phpwasm2go/p131.Fn5010
func Fn5010(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5046 github.com/syumai/phpwasm2go/p10.Fn5046
func Fn5046(*base.Module, int32) int32

//go:linkname Fn5047 github.com/syumai/phpwasm2go/p141.Fn5047
func Fn5047(*base.Module, int32, int32) int32

//go:linkname Fn5063 github.com/syumai/phpwasm2go/p93.Fn5063
func Fn5063(*base.Module)

//go:linkname Fn5095 github.com/syumai/phpwasm2go/p116.Fn5095
func Fn5095(*base.Module, int32, int32) int32

//go:linkname Fn5178 github.com/syumai/phpwasm2go/p141.Fn5178
func Fn5178(*base.Module, int32)

//go:linkname Fn5199 github.com/syumai/phpwasm2go/p55.Fn5199
func Fn5199(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5218 github.com/syumai/phpwasm2go/p136.Fn5218
func Fn5218(*base.Module, int32, int32) int32

//go:linkname Fn5297 github.com/syumai/phpwasm2go/p138.Fn5297
func Fn5297(*base.Module, int32)

//go:linkname Fn5312 github.com/syumai/phpwasm2go/p113.Fn5312
func Fn5312(*base.Module, int32, int32, int32) int32

//go:linkname Fn5320 github.com/syumai/phpwasm2go/p116.Fn5320
func Fn5320(*base.Module, int32) int32

//go:linkname Fn5343 github.com/syumai/phpwasm2go/p140.Fn5343
func Fn5343(*base.Module, int32, int32) int32

//go:linkname Fn5350 github.com/syumai/phpwasm2go/p142.Fn5350
func Fn5350(*base.Module, int32, int32) int32

//go:linkname Fn5352 github.com/syumai/phpwasm2go/p130.Fn5352
func Fn5352(*base.Module, int32, int32) int32

//go:linkname Fn5353 github.com/syumai/phpwasm2go/p31.Fn5353
func Fn5353(*base.Module, int32, int32)

//go:linkname Fn5354 github.com/syumai/phpwasm2go/p31.Fn5354
func Fn5354(*base.Module, int32, int32)

//go:linkname Fn5363 github.com/syumai/phpwasm2go/p142.Fn5363
func Fn5363(*base.Module, int32) int32

//go:linkname Fn6062 github.com/syumai/phpwasm2go/p87.Fn6062
func Fn6062(*base.Module)

//go:linkname Fn12231 github.com/syumai/phpwasm2go/p137.Fn12231
func Fn12231(*base.Module, int32, int32)

//go:linkname Fn12237 github.com/syumai/phpwasm2go/p117.Fn12237
func Fn12237(*base.Module, int64) int32

//go:linkname Fn12251 github.com/syumai/phpwasm2go/p12.Fn12251
func Fn12251(*base.Module, int32, int64) int32

//go:linkname Fn12668 github.com/syumai/phpwasm2go/p18.Fn12668
func Fn12668(*base.Module, int32, int32, int32)

//go:linkname Fn12707 github.com/syumai/phpwasm2go/p65.Fn12707
func Fn12707(*base.Module, int32, int32) int32

//go:linkname Fn13035 github.com/syumai/phpwasm2go/p130.Fn13035
func Fn13035(*base.Module, int32, int32) int32

//go:linkname Fn13037 github.com/syumai/phpwasm2go/p133.Fn13037
func Fn13037(*base.Module, int32) int64

//go:linkname Fn13602 github.com/syumai/phpwasm2go/p139.Fn13602
func Fn13602(*base.Module, int32, int32) int32

//go:linkname Fn13714 github.com/syumai/phpwasm2go/p113.Fn13714
func Fn13714(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13716 github.com/syumai/phpwasm2go/p130.Fn13716
func Fn13716(*base.Module, int32)

//go:linkname Fn13717 github.com/syumai/phpwasm2go/p140.Fn13717
func Fn13717(*base.Module, int32, int32) int32

//go:linkname Fn13718 github.com/syumai/phpwasm2go/p140.Fn13718
func Fn13718(*base.Module, int32, int32) int32

//go:linkname Fn13720 github.com/syumai/phpwasm2go/p130.Fn13720
func Fn13720(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13721 github.com/syumai/phpwasm2go/p119.Fn13721
func Fn13721(*base.Module, int32, int32, int32) int32

//go:linkname Fn13723 github.com/syumai/phpwasm2go/p129.Fn13723
func Fn13723(*base.Module, int32, int32) int32

//go:linkname Fn13724 github.com/syumai/phpwasm2go/p139.Fn13724
func Fn13724(*base.Module, int32, int32) int32

//go:linkname Fn14748 github.com/syumai/phpwasm2go/p103.Fn14748
func Fn14748(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14749 github.com/syumai/phpwasm2go/p138.Fn14749
func Fn14749(*base.Module, int32, int32, int32) int32

//go:linkname Fn14750 github.com/syumai/phpwasm2go/p138.Fn14750
func Fn14750(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14751 github.com/syumai/phpwasm2go/p101.Fn14751
func Fn14751(*base.Module, int32, int64)

//go:linkname Fn14754 github.com/syumai/phpwasm2go/p138.Fn14754
func Fn14754(*base.Module, int32, int32) int32

//go:linkname Fn14796 github.com/syumai/phpwasm2go/p82.Fn14796
func Fn14796(*base.Module, int32, int32, int32) int32

//go:linkname Fn14909 github.com/syumai/phpwasm2go/p44.Fn14909
func Fn14909(*base.Module, int32, int32, int32) int32

//go:linkname Fn14910 github.com/syumai/phpwasm2go/p139.Fn14910
func Fn14910(*base.Module, int32, int32, int32) int32

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14915 github.com/syumai/phpwasm2go/p125.Fn14915
func Fn14915(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14925 github.com/syumai/phpwasm2go/p128.Fn14925
func Fn14925(*base.Module, int32, int32)

//go:linkname Fn14927 github.com/syumai/phpwasm2go/p133.Fn14927
func Fn14927(*base.Module, int32, int32) int32

//go:linkname Fn14944 github.com/syumai/phpwasm2go/p135.Fn14944
func Fn14944(*base.Module, int32, int32, int32) int32

//go:linkname Fn14957 github.com/syumai/phpwasm2go/p140.Fn14957
func Fn14957(*base.Module, int32, int32, int32) int32

//go:linkname Fn14962 github.com/syumai/phpwasm2go/p138.Fn14962
func Fn14962(*base.Module, int32, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14969 github.com/syumai/phpwasm2go/p110.Fn14969
func Fn14969(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14975 github.com/syumai/phpwasm2go/p133.Fn14975
func Fn14975(*base.Module, int32, int32, int32) int32

//go:linkname Fn14983 github.com/syumai/phpwasm2go/p135.Fn14983
func Fn14983(*base.Module, int32, int32, int32) int32

//go:linkname Fn14984 github.com/syumai/phpwasm2go/p131.Fn14984
func Fn14984(*base.Module, int32, int32) int32

//go:linkname Fn14985 github.com/syumai/phpwasm2go/p140.Fn14985
func Fn14985(*base.Module, int32, int32) int32

//go:linkname Fn14986 github.com/syumai/phpwasm2go/p138.Fn14986
func Fn14986(*base.Module, int32, int32) int32

//go:linkname Fn14991 github.com/syumai/phpwasm2go/p136.Fn14991
func Fn14991(*base.Module, int32, int32, int32) int32

//go:linkname Fn15004 github.com/syumai/phpwasm2go/p133.Fn15004
func Fn15004(*base.Module, int32, int32) int32

//go:linkname Fn15014 github.com/syumai/phpwasm2go/p135.Fn15014
func Fn15014(*base.Module, int32, int32, int32) int32

//go:linkname Fn15054 github.com/syumai/phpwasm2go/p117.Fn15054
func Fn15054(*base.Module, int32)

//go:linkname Fn15065 github.com/syumai/phpwasm2go/p63.Fn15065
func Fn15065(*base.Module, int32, int32, int32) int32

//go:linkname Fn15176 github.com/syumai/phpwasm2go/p132.Fn15176
func Fn15176(*base.Module, int32, int32, int32) int32

//go:linkname Fn15177 github.com/syumai/phpwasm2go/p58.Fn15177
func Fn15177(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15178 github.com/syumai/phpwasm2go/p103.Fn15178
func Fn15178(*base.Module, int32)

//go:linkname Fn15180 github.com/syumai/phpwasm2go/p102.Fn15180
func Fn15180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15404 github.com/syumai/phpwasm2go/p104.Fn15404
func Fn15404(*base.Module, int32)

//go:linkname Fn15405 github.com/syumai/phpwasm2go/p132.Fn15405
func Fn15405(*base.Module, int32)

//go:linkname Fn15406 github.com/syumai/phpwasm2go/p140.Fn15406
func Fn15406(*base.Module, int32, int32) int32

//go:linkname Fn15687 github.com/syumai/phpwasm2go/p110.Fn15687
func Fn15687(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15688 github.com/syumai/phpwasm2go/p114.Fn15688
func Fn15688(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15754 github.com/syumai/phpwasm2go/p140.Fn15754
func Fn15754(*base.Module, int32, int32) int32

//go:linkname Fn15762 github.com/syumai/phpwasm2go/p108.Fn15762
func Fn15762(*base.Module, int32, int32) int32

//go:linkname Fn15763 github.com/syumai/phpwasm2go/p113.Fn15763
func Fn15763(*base.Module, int32, int32) int32

//go:linkname Fn15764 github.com/syumai/phpwasm2go/p130.Fn15764
func Fn15764(*base.Module, int32)

//go:linkname Fn15776 github.com/syumai/phpwasm2go/p65.Fn15776
func Fn15776(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16107 github.com/syumai/phpwasm2go/p142.Fn16107
func Fn16107(*base.Module, int32, int32) int32

//go:linkname Fn16109 github.com/syumai/phpwasm2go/p140.Fn16109
func Fn16109(*base.Module, int32, int32) int32

//go:linkname Fn16111 github.com/syumai/phpwasm2go/p136.Fn16111
func Fn16111(*base.Module, int32, int32) int32

//go:linkname Fn16113 github.com/syumai/phpwasm2go/p143.Fn16113
func Fn16113(*base.Module, int32, int32, int32) int32

//go:linkname Fn16114 github.com/syumai/phpwasm2go/p143.Fn16114
func Fn16114(*base.Module, int32, int32) int32

//go:linkname Fn16115 github.com/syumai/phpwasm2go/p143.Fn16115
func Fn16115(*base.Module, int32) int32

//go:linkname Fn16346 github.com/syumai/phpwasm2go/p135.Fn16346
func Fn16346(*base.Module, int32, int32, int32) int32

//go:linkname Fn16347 github.com/syumai/phpwasm2go/p129.Fn16347
func Fn16347(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16348 github.com/syumai/phpwasm2go/p139.Fn16348
func Fn16348(*base.Module, int32, int32, int32) int32

//go:linkname Fn16351 github.com/syumai/phpwasm2go/p90.Fn16351
func Fn16351(*base.Module, int32, int32, int32) int32

//go:linkname Fn16352 github.com/syumai/phpwasm2go/p141.Fn16352
func Fn16352(*base.Module, int32) int32

//go:linkname Fn16353 github.com/syumai/phpwasm2go/p142.Fn16353
func Fn16353(*base.Module, int32) int32

//go:linkname Fn16524 github.com/syumai/phpwasm2go/p143.Fn16524
func Fn16524(*base.Module)

//go:linkname Fn16525 github.com/syumai/phpwasm2go/p133.Fn16525
func Fn16525(*base.Module, int32, int32) int32

//go:linkname Fn16532 github.com/syumai/phpwasm2go/p141.Fn16532
func Fn16532(*base.Module, int32, int32) int32

//go:linkname Fn16533 github.com/syumai/phpwasm2go/p141.Fn16533
func Fn16533(*base.Module, int32)

//go:linkname Fn16566 github.com/syumai/phpwasm2go/p7.Fn16566
func Fn16566(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16593 github.com/syumai/phpwasm2go/p7.Fn16593
func Fn16593(*base.Module, int32, int32, int32)

//go:linkname Fn16709 github.com/syumai/phpwasm2go/p22.Fn16709
func Fn16709(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16710 github.com/syumai/phpwasm2go/p78.Fn16710
func Fn16710(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17080 github.com/syumai/phpwasm2go/p141.Fn17080
func Fn17080(*base.Module, int32) int32

//go:linkname Fn17082 github.com/syumai/phpwasm2go/p141.Fn17082
func Fn17082(*base.Module, int32)

//go:linkname Fn17095 github.com/syumai/phpwasm2go/p143.Fn17095
func Fn17095(*base.Module, int32)

//go:linkname Fn17121 github.com/syumai/phpwasm2go/p142.Fn17121
func Fn17121(*base.Module, int32) int32

//go:linkname Fn17151 github.com/syumai/phpwasm2go/p130.Fn17151
func Fn17151(*base.Module, int32, int32, int32) int32

//go:linkname Fn17188 github.com/syumai/phpwasm2go/p142.Fn17188
func Fn17188(*base.Module, int32, int32) int32

//go:linkname Fn17194 github.com/syumai/phpwasm2go/p139.Fn17194
func Fn17194(*base.Module, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p143.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17202 github.com/syumai/phpwasm2go/p129.Fn17202
func Fn17202(*base.Module, int32, int32) int32

//go:linkname Fn17205 github.com/syumai/phpwasm2go/p136.Fn17205
func Fn17205(*base.Module, int32, int32) int32

//go:linkname Fn17206 github.com/syumai/phpwasm2go/p142.Fn17206
func Fn17206(*base.Module, int32, int32, int32) int32

//go:linkname Fn17230 github.com/syumai/phpwasm2go/p137.Fn17230
func Fn17230(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17232 github.com/syumai/phpwasm2go/p137.Fn17232
func Fn17232(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17344 github.com/syumai/phpwasm2go/p141.Fn17344
func Fn17344(*base.Module, int32, int32) int32

//go:linkname Fn17525 github.com/syumai/phpwasm2go/p138.Fn17525
func Fn17525(*base.Module, int32) int32

//go:linkname Fn17530 github.com/syumai/phpwasm2go/p141.Fn17530
func Fn17530(*base.Module, int32, int32) int32

//go:linkname Fn17562 github.com/syumai/phpwasm2go/p143.Fn17562
func Fn17562(*base.Module, int32)

//go:linkname Fn17608 github.com/syumai/phpwasm2go/p136.Fn17608
func Fn17608(*base.Module, int32, int32) int32

//go:linkname Fn17615 github.com/syumai/phpwasm2go/p82.Fn17615
func Fn17615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17616 github.com/syumai/phpwasm2go/p140.Fn17616
func Fn17616(*base.Module, int32, int32) int32

//go:linkname Fn17656 github.com/syumai/phpwasm2go/p105.Fn17656
func Fn17656(*base.Module, int32, int32, int32) int32

//go:linkname Fn17657 github.com/syumai/phpwasm2go/p123.Fn17657
func Fn17657(*base.Module, int32, int32) int32

//go:linkname Fn17659 github.com/syumai/phpwasm2go/p98.Fn17659
func Fn17659(*base.Module, int32, int32) int32

//go:linkname Fn17666 github.com/syumai/phpwasm2go/p126.Fn17666
func Fn17666(*base.Module, int32) int32

//go:linkname Fn17671 github.com/syumai/phpwasm2go/p103.Fn17671
func Fn17671(*base.Module, int32) int32

//go:linkname Fn17675 github.com/syumai/phpwasm2go/p143.Fn17675
func Fn17675(*base.Module, int32) int32

//go:linkname Fn17676 github.com/syumai/phpwasm2go/p142.Fn17676
func Fn17676(*base.Module, int32, int32) int32

//go:linkname Fn17677 github.com/syumai/phpwasm2go/p143.Fn17677
func Fn17677(*base.Module, int32, int32) int32

//go:linkname Fn17716 github.com/syumai/phpwasm2go/p15.Fn17716
func Fn17716(*base.Module, int32)

//go:linkname Fn17755 github.com/syumai/phpwasm2go/p109.Fn17755
func Fn17755(*base.Module, int32, int32, int32) int32

//go:linkname Fn17756 github.com/syumai/phpwasm2go/p139.Fn17756
func Fn17756(*base.Module, int32) int32

//go:linkname Fn17759 github.com/syumai/phpwasm2go/p140.Fn17759
func Fn17759(*base.Module, int32, int32) int32

//go:linkname Fn17899 github.com/syumai/phpwasm2go/p129.Fn17899
func Fn17899(*base.Module, int32, int32) int32

//go:linkname Fn18060 github.com/syumai/phpwasm2go/p142.Fn18060
func Fn18060(*base.Module, int32) int32

//go:linkname Fn18139 github.com/syumai/phpwasm2go/p139.Fn18139
func Fn18139(*base.Module, int32) int32

//go:linkname Fn18428 github.com/syumai/phpwasm2go/p136.Fn18428
func Fn18428(*base.Module, int32, int32) int32

//go:linkname Fn18480 github.com/syumai/phpwasm2go/p90.Fn18480
func Fn18480(*base.Module, int32, int32)

//go:linkname Fn18654 github.com/syumai/phpwasm2go/p113.Fn18654
func Fn18654(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18893 github.com/syumai/phpwasm2go/p112.Fn18893
func Fn18893(*base.Module, int32, int32, int32) int32

//go:linkname Fn18902 github.com/syumai/phpwasm2go/p137.Fn18902
func Fn18902(*base.Module, int32, int32, int32)

//go:linkname Fn18963 github.com/syumai/phpwasm2go/p143.Fn18963
func Fn18963(*base.Module, int32) int32

//go:linkname Fn18964 github.com/syumai/phpwasm2go/p85.Fn18964
func Fn18964(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18965 github.com/syumai/phpwasm2go/p129.Fn18965
func Fn18965(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18967 github.com/syumai/phpwasm2go/p128.Fn18967
func Fn18967(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18969 github.com/syumai/phpwasm2go/p125.Fn18969
func Fn18969(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19003 github.com/syumai/phpwasm2go/p63.Fn19003
func Fn19003(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19004 github.com/syumai/phpwasm2go/p75.Fn19004
func Fn19004(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19005 github.com/syumai/phpwasm2go/p113.Fn19005
func Fn19005(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19009 github.com/syumai/phpwasm2go/p78.Fn19009
func Fn19009(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19010 github.com/syumai/phpwasm2go/p33.Fn19010
func Fn19010(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19011 github.com/syumai/phpwasm2go/p101.Fn19011
func Fn19011(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19012 github.com/syumai/phpwasm2go/p127.Fn19012
func Fn19012(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn19988 github.com/syumai/phpwasm2go/p50.Fn19988
func Fn19988(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19999 github.com/syumai/phpwasm2go/p143.Fn19999
func Fn19999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20001 github.com/syumai/phpwasm2go/p137.Fn20001
func Fn20001(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20025 github.com/syumai/phpwasm2go/p113.Fn20025
func Fn20025(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20028 github.com/syumai/phpwasm2go/p120.Fn20028
func Fn20028(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn20032 github.com/syumai/phpwasm2go/p130.Fn20032
func Fn20032(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20033 github.com/syumai/phpwasm2go/p65.Fn20033
func Fn20033(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn24416 github.com/syumai/phpwasm2go/p132.Fn24416
func Fn24416(*base.Module, int32, int32) int32

//go:linkname Fn24418 github.com/syumai/phpwasm2go/p104.Fn24418
func Fn24418(*base.Module, int64, int32) int32

//go:linkname Fn24419 github.com/syumai/phpwasm2go/p140.Fn24419
func Fn24419(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24442 github.com/syumai/phpwasm2go/p137.Fn24442
func Fn24442(*base.Module, int32) int32

//go:linkname Fn24523 github.com/syumai/phpwasm2go/p141.Fn24523
func Fn24523(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn24548 github.com/syumai/phpwasm2go/p114.Fn24548
func Fn24548(*base.Module, int32, int32) int32

//go:linkname Fn24549 github.com/syumai/phpwasm2go/p138.Fn24549
func Fn24549(*base.Module, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p128.Fn24556
func Fn24556(*base.Module, int32) int32

//go:linkname Fn24564 github.com/syumai/phpwasm2go/p68.Fn24564
func Fn24564(*base.Module, int32, int32) int32

//go:linkname Fn24734 github.com/syumai/phpwasm2go/p137.Fn24734
func Fn24734(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn24865 github.com/syumai/phpwasm2go/p132.Fn24865
func Fn24865(*base.Module, int32, int32, int32) int32
