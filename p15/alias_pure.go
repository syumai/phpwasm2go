//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1669 github.com/syumai/phpwasm2go/p128.Fn1669
func Fn1669(*base.Module, int32, int32) float64

//go:linkname Fn1676 github.com/syumai/phpwasm2go/p57.Fn1676
func Fn1676(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1704 github.com/syumai/phpwasm2go/p136.Fn1704
func Fn1704(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1708 github.com/syumai/phpwasm2go/p106.Fn1708
func Fn1708(*base.Module, int32, int32, int32)

//go:linkname Fn1712 github.com/syumai/phpwasm2go/p81.Fn1712
func Fn1712(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4267 github.com/syumai/phpwasm2go/p150.Fn4267
func Fn4267(*base.Module, int32)

//go:linkname Fn4278 github.com/syumai/phpwasm2go/p54.Fn4278
func Fn4278(*base.Module, int32, int32)

//go:linkname Fn4390 github.com/syumai/phpwasm2go/p142.Fn4390
func Fn4390(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4609 github.com/syumai/phpwasm2go/p145.Fn4609
func Fn4609(*base.Module, int32, int32, int32)

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn9636 github.com/syumai/phpwasm2go/p148.Fn9636
func Fn9636(*base.Module, int32, int32) int32

//go:linkname Fn10159 github.com/syumai/phpwasm2go/p118.Fn10159
func Fn10159(*base.Module, int32, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn14363 github.com/syumai/phpwasm2go/p31.Fn14363
func Fn14363(*base.Module, int32, int32, int32)

//go:linkname Fn14402 github.com/syumai/phpwasm2go/p69.Fn14402
func Fn14402(*base.Module, int32, int32) int32

//go:linkname Fn14730 github.com/syumai/phpwasm2go/p137.Fn14730
func Fn14730(*base.Module, int32, int32) int32

//go:linkname Fn14732 github.com/syumai/phpwasm2go/p141.Fn14732
func Fn14732(*base.Module, int32) int64

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p139.Fn21884
func Fn21884(*base.Module, int32, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn22230 github.com/syumai/phpwasm2go/p114.Fn22230
func Fn22230(*base.Module, int32, int32) int32

//go:linkname Fn22231 github.com/syumai/phpwasm2go/p110.Fn22231
func Fn22231(*base.Module, int32, int32)

//go:linkname Fn22271 github.com/syumai/phpwasm2go/p124.Fn22271
func Fn22271(*base.Module, int32, int32, int32)

//go:linkname Fn22273 github.com/syumai/phpwasm2go/p132.Fn22273
func Fn22273(*base.Module, int32, int32) int32

//go:linkname Fn22274 github.com/syumai/phpwasm2go/p121.Fn22274
func Fn22274(*base.Module, int32) int32

//go:linkname Fn22277 github.com/syumai/phpwasm2go/p139.Fn22277
func Fn22277(*base.Module, int32, int32, int32) int32

//go:linkname Fn22278 github.com/syumai/phpwasm2go/p142.Fn22278
func Fn22278(*base.Module, int32)

//go:linkname Fn22279 github.com/syumai/phpwasm2go/p147.Fn22279
func Fn22279(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22280 github.com/syumai/phpwasm2go/p105.Fn22280
func Fn22280(*base.Module, int32) int32

//go:linkname Fn22283 github.com/syumai/phpwasm2go/p144.Fn22283
func Fn22283(*base.Module, int32, int32) int32

//go:linkname Fn22286 github.com/syumai/phpwasm2go/p122.Fn22286
func Fn22286(*base.Module, int32, int32)

//go:linkname Fn22287 github.com/syumai/phpwasm2go/p137.Fn22287
func Fn22287(*base.Module, int32, int32) int32

//go:linkname Fn22288 github.com/syumai/phpwasm2go/p106.Fn22288
func Fn22288(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22290 github.com/syumai/phpwasm2go/p114.Fn22290
func Fn22290(*base.Module, int32, int32)

//go:linkname Fn22291 github.com/syumai/phpwasm2go/p138.Fn22291
func Fn22291(*base.Module, int32, int32, int32) int32

//go:linkname Fn22292 github.com/syumai/phpwasm2go/p134.Fn22292
func Fn22292(*base.Module, int32, int32, int32)

//go:linkname Fn22293 github.com/syumai/phpwasm2go/p152.Fn22293
func Fn22293(*base.Module, int32) int32

//go:linkname Fn22302 github.com/syumai/phpwasm2go/p138.Fn22302
func Fn22302(*base.Module, int32, int32)

//go:linkname Fn22303 github.com/syumai/phpwasm2go/p137.Fn22303
func Fn22303(*base.Module, int32, int32)

//go:linkname Fn22304 github.com/syumai/phpwasm2go/p135.Fn22304
func Fn22304(*base.Module, int32, int32)

//go:linkname Fn22305 github.com/syumai/phpwasm2go/p134.Fn22305
func Fn22305(*base.Module, int32, int32)

//go:linkname Fn22306 github.com/syumai/phpwasm2go/p100.Fn22306
func Fn22306(*base.Module, int32, int32, int32)

//go:linkname Fn22307 github.com/syumai/phpwasm2go/p147.Fn22307
func Fn22307(*base.Module, int32, int32, int32)

//go:linkname Fn22311 github.com/syumai/phpwasm2go/p117.Fn22311
func Fn22311(*base.Module, int32) int32

//go:linkname Fn22777 github.com/syumai/phpwasm2go/p151.Fn22777
func Fn22777(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22864 github.com/syumai/phpwasm2go/p129.Fn22864
func Fn22864(*base.Module, int32) int32

//go:linkname Fn22868 github.com/syumai/phpwasm2go/p91.Fn22868
func Fn22868(*base.Module, int32, int32) int32

//go:linkname Fn22869 github.com/syumai/phpwasm2go/p20.Fn22869
func Fn22869(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22898 github.com/syumai/phpwasm2go/p111.Fn22898
func Fn22898(*base.Module, int32, int32, int32) int32

//go:linkname Fn22901 github.com/syumai/phpwasm2go/p104.Fn22901
func Fn22901(*base.Module, int32, int32) int32

//go:linkname Fn22902 github.com/syumai/phpwasm2go/p77.Fn22902
func Fn22902(*base.Module, int32, int32) int32

//go:linkname Fn22904 github.com/syumai/phpwasm2go/p151.Fn22904
func Fn22904(*base.Module, int32, int32)

//go:linkname Fn22908 github.com/syumai/phpwasm2go/p133.Fn22908
func Fn22908(*base.Module, int32) int32

//go:linkname Fn22921 github.com/syumai/phpwasm2go/p135.Fn22921
func Fn22921(*base.Module, int32, int32) int32

//go:linkname Fn22923 github.com/syumai/phpwasm2go/p125.Fn22923
func Fn22923(*base.Module, int32, int32) int32

//go:linkname Fn22937 github.com/syumai/phpwasm2go/p146.Fn22937
func Fn22937(*base.Module, int32) int32

//go:linkname Fn22946 github.com/syumai/phpwasm2go/p147.Fn22946
func Fn22946(*base.Module, int32) int32

//go:linkname Fn22981 github.com/syumai/phpwasm2go/p134.Fn22981
func Fn22981(*base.Module, int32, int32, int32) int32

//go:linkname Fn22982 github.com/syumai/phpwasm2go/p136.Fn22982
func Fn22982(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22983 github.com/syumai/phpwasm2go/p142.Fn22983
func Fn22983(*base.Module, int32, int32, int32)

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p86.Fn23003
func Fn23003(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23007 github.com/syumai/phpwasm2go/p108.Fn23007
func Fn23007(*base.Module, int32, int32, int32) int32

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23020 github.com/syumai/phpwasm2go/p143.Fn23020
func Fn23020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23028 github.com/syumai/phpwasm2go/p151.Fn23028
func Fn23028(*base.Module, int32, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p137.Fn23030
func Fn23030(*base.Module, int32, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p144.Fn23033
func Fn23033(*base.Module, int32, int32) int32

//go:linkname Fn23034 github.com/syumai/phpwasm2go/p150.Fn23034
func Fn23034(*base.Module, int32, int32, int32) int32

//go:linkname Fn23039 github.com/syumai/phpwasm2go/p135.Fn23039
func Fn23039(*base.Module, int32, int32) int32

//go:linkname Fn23042 github.com/syumai/phpwasm2go/p121.Fn23042
func Fn23042(*base.Module, int32, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32)

//go:linkname Fn23061 github.com/syumai/phpwasm2go/p143.Fn23061
func Fn23061(*base.Module, int32, int32)

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23081 github.com/syumai/phpwasm2go/p149.Fn23081
func Fn23081(*base.Module, int32, int32) int32

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23291 github.com/syumai/phpwasm2go/p52.Fn23291
func Fn23291(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p146.Fn23369
func Fn23369(*base.Module, int32, int32) int32

//go:linkname Fn23370 github.com/syumai/phpwasm2go/p144.Fn23370
func Fn23370(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23373 github.com/syumai/phpwasm2go/p143.Fn23373
func Fn23373(*base.Module, int32) int32

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p137.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p136.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn23380 github.com/syumai/phpwasm2go/p135.Fn23380
func Fn23380(*base.Module, int32, int32, int32)

//go:linkname Fn23383 github.com/syumai/phpwasm2go/p149.Fn23383
func Fn23383(*base.Module, int32, int32) int32

//go:linkname Fn23384 github.com/syumai/phpwasm2go/p141.Fn23384
func Fn23384(*base.Module, int32, int32)

//go:linkname Fn23387 github.com/syumai/phpwasm2go/p134.Fn23387
func Fn23387(*base.Module, int32, int32) int32

//go:linkname Fn23388 github.com/syumai/phpwasm2go/p130.Fn23388
func Fn23388(*base.Module, int32, int32) int32

//go:linkname Fn23395 github.com/syumai/phpwasm2go/p145.Fn23395
func Fn23395(*base.Module, int32, int32, int32) int32

//go:linkname Fn23398 github.com/syumai/phpwasm2go/p135.Fn23398
func Fn23398(*base.Module, int32, int32)

//go:linkname Fn26201 github.com/syumai/phpwasm2go/p102.Fn26201
func Fn26201(*base.Module, float64) float64

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32
