//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1668 github.com/syumai/phpwasm2go/p128.Fn1668
func Fn1668(*base.Module, int32, int32) float64

//go:linkname Fn1675 github.com/syumai/phpwasm2go/p57.Fn1675
func Fn1675(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1703 github.com/syumai/phpwasm2go/p136.Fn1703
func Fn1703(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1707 github.com/syumai/phpwasm2go/p106.Fn1707
func Fn1707(*base.Module, int32, int32, int32)

//go:linkname Fn1711 github.com/syumai/phpwasm2go/p81.Fn1711
func Fn1711(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4266 github.com/syumai/phpwasm2go/p150.Fn4266
func Fn4266(*base.Module, int32)

//go:linkname Fn4277 github.com/syumai/phpwasm2go/p54.Fn4277
func Fn4277(*base.Module, int32, int32)

//go:linkname Fn4389 github.com/syumai/phpwasm2go/p142.Fn4389
func Fn4389(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4608 github.com/syumai/phpwasm2go/p145.Fn4608
func Fn4608(*base.Module, int32, int32, int32)

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32) int32

//go:linkname Fn10158 github.com/syumai/phpwasm2go/p130.Fn10158
func Fn10158(*base.Module, int32, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn14362 github.com/syumai/phpwasm2go/p31.Fn14362
func Fn14362(*base.Module, int32, int32, int32)

//go:linkname Fn14401 github.com/syumai/phpwasm2go/p69.Fn14401
func Fn14401(*base.Module, int32, int32) int32

//go:linkname Fn14729 github.com/syumai/phpwasm2go/p137.Fn14729
func Fn14729(*base.Module, int32, int32) int32

//go:linkname Fn14731 github.com/syumai/phpwasm2go/p141.Fn14731
func Fn14731(*base.Module, int32) int64

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p139.Fn21883
func Fn21883(*base.Module, int32, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn22229 github.com/syumai/phpwasm2go/p114.Fn22229
func Fn22229(*base.Module, int32, int32) int32

//go:linkname Fn22230 github.com/syumai/phpwasm2go/p110.Fn22230
func Fn22230(*base.Module, int32, int32)

//go:linkname Fn22270 github.com/syumai/phpwasm2go/p124.Fn22270
func Fn22270(*base.Module, int32, int32, int32)

//go:linkname Fn22272 github.com/syumai/phpwasm2go/p132.Fn22272
func Fn22272(*base.Module, int32, int32) int32

//go:linkname Fn22273 github.com/syumai/phpwasm2go/p121.Fn22273
func Fn22273(*base.Module, int32) int32

//go:linkname Fn22276 github.com/syumai/phpwasm2go/p139.Fn22276
func Fn22276(*base.Module, int32, int32, int32) int32

//go:linkname Fn22277 github.com/syumai/phpwasm2go/p142.Fn22277
func Fn22277(*base.Module, int32)

//go:linkname Fn22278 github.com/syumai/phpwasm2go/p147.Fn22278
func Fn22278(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22279 github.com/syumai/phpwasm2go/p105.Fn22279
func Fn22279(*base.Module, int32) int32

//go:linkname Fn22282 github.com/syumai/phpwasm2go/p144.Fn22282
func Fn22282(*base.Module, int32, int32) int32

//go:linkname Fn22285 github.com/syumai/phpwasm2go/p122.Fn22285
func Fn22285(*base.Module, int32, int32)

//go:linkname Fn22286 github.com/syumai/phpwasm2go/p137.Fn22286
func Fn22286(*base.Module, int32, int32) int32

//go:linkname Fn22287 github.com/syumai/phpwasm2go/p106.Fn22287
func Fn22287(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22289 github.com/syumai/phpwasm2go/p114.Fn22289
func Fn22289(*base.Module, int32, int32)

//go:linkname Fn22290 github.com/syumai/phpwasm2go/p138.Fn22290
func Fn22290(*base.Module, int32, int32, int32) int32

//go:linkname Fn22291 github.com/syumai/phpwasm2go/p134.Fn22291
func Fn22291(*base.Module, int32, int32, int32)

//go:linkname Fn22292 github.com/syumai/phpwasm2go/p152.Fn22292
func Fn22292(*base.Module, int32) int32

//go:linkname Fn22301 github.com/syumai/phpwasm2go/p138.Fn22301
func Fn22301(*base.Module, int32, int32)

//go:linkname Fn22302 github.com/syumai/phpwasm2go/p137.Fn22302
func Fn22302(*base.Module, int32, int32)

//go:linkname Fn22303 github.com/syumai/phpwasm2go/p135.Fn22303
func Fn22303(*base.Module, int32, int32)

//go:linkname Fn22304 github.com/syumai/phpwasm2go/p134.Fn22304
func Fn22304(*base.Module, int32, int32)

//go:linkname Fn22305 github.com/syumai/phpwasm2go/p100.Fn22305
func Fn22305(*base.Module, int32, int32, int32)

//go:linkname Fn22306 github.com/syumai/phpwasm2go/p147.Fn22306
func Fn22306(*base.Module, int32, int32, int32)

//go:linkname Fn22310 github.com/syumai/phpwasm2go/p117.Fn22310
func Fn22310(*base.Module, int32) int32

//go:linkname Fn22776 github.com/syumai/phpwasm2go/p151.Fn22776
func Fn22776(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22863 github.com/syumai/phpwasm2go/p129.Fn22863
func Fn22863(*base.Module, int32) int32

//go:linkname Fn22867 github.com/syumai/phpwasm2go/p91.Fn22867
func Fn22867(*base.Module, int32, int32) int32

//go:linkname Fn22868 github.com/syumai/phpwasm2go/p20.Fn22868
func Fn22868(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22897 github.com/syumai/phpwasm2go/p111.Fn22897
func Fn22897(*base.Module, int32, int32, int32) int32

//go:linkname Fn22900 github.com/syumai/phpwasm2go/p104.Fn22900
func Fn22900(*base.Module, int32, int32) int32

//go:linkname Fn22901 github.com/syumai/phpwasm2go/p77.Fn22901
func Fn22901(*base.Module, int32, int32) int32

//go:linkname Fn22903 github.com/syumai/phpwasm2go/p151.Fn22903
func Fn22903(*base.Module, int32, int32)

//go:linkname Fn22907 github.com/syumai/phpwasm2go/p133.Fn22907
func Fn22907(*base.Module, int32) int32

//go:linkname Fn22920 github.com/syumai/phpwasm2go/p135.Fn22920
func Fn22920(*base.Module, int32, int32) int32

//go:linkname Fn22922 github.com/syumai/phpwasm2go/p125.Fn22922
func Fn22922(*base.Module, int32, int32) int32

//go:linkname Fn22936 github.com/syumai/phpwasm2go/p146.Fn22936
func Fn22936(*base.Module, int32) int32

//go:linkname Fn22945 github.com/syumai/phpwasm2go/p147.Fn22945
func Fn22945(*base.Module, int32) int32

//go:linkname Fn22980 github.com/syumai/phpwasm2go/p134.Fn22980
func Fn22980(*base.Module, int32, int32, int32) int32

//go:linkname Fn22981 github.com/syumai/phpwasm2go/p136.Fn22981
func Fn22981(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22982 github.com/syumai/phpwasm2go/p142.Fn22982
func Fn22982(*base.Module, int32, int32, int32)

//go:linkname Fn23002 github.com/syumai/phpwasm2go/p86.Fn23002
func Fn23002(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23006 github.com/syumai/phpwasm2go/p108.Fn23006
func Fn23006(*base.Module, int32, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p143.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23027 github.com/syumai/phpwasm2go/p151.Fn23027
func Fn23027(*base.Module, int32, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p137.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23032 github.com/syumai/phpwasm2go/p144.Fn23032
func Fn23032(*base.Module, int32, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p150.Fn23033
func Fn23033(*base.Module, int32, int32, int32) int32

//go:linkname Fn23038 github.com/syumai/phpwasm2go/p135.Fn23038
func Fn23038(*base.Module, int32, int32) int32

//go:linkname Fn23041 github.com/syumai/phpwasm2go/p121.Fn23041
func Fn23041(*base.Module, int32, int32, int32) int32

//go:linkname Fn23055 github.com/syumai/phpwasm2go/p144.Fn23055
func Fn23055(*base.Module, int32, int32, int32)

//go:linkname Fn23060 github.com/syumai/phpwasm2go/p143.Fn23060
func Fn23060(*base.Module, int32, int32)

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn23080 github.com/syumai/phpwasm2go/p149.Fn23080
func Fn23080(*base.Module, int32, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23290 github.com/syumai/phpwasm2go/p52.Fn23290
func Fn23290(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23368 github.com/syumai/phpwasm2go/p146.Fn23368
func Fn23368(*base.Module, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p144.Fn23369
func Fn23369(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p143.Fn23372
func Fn23372(*base.Module, int32) int32

//go:linkname Fn23377 github.com/syumai/phpwasm2go/p137.Fn23377
func Fn23377(*base.Module, int32, int32, int32)

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p136.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p135.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn23382 github.com/syumai/phpwasm2go/p149.Fn23382
func Fn23382(*base.Module, int32, int32) int32

//go:linkname Fn23383 github.com/syumai/phpwasm2go/p141.Fn23383
func Fn23383(*base.Module, int32, int32)

//go:linkname Fn23386 github.com/syumai/phpwasm2go/p134.Fn23386
func Fn23386(*base.Module, int32, int32) int32

//go:linkname Fn23387 github.com/syumai/phpwasm2go/p130.Fn23387
func Fn23387(*base.Module, int32, int32) int32

//go:linkname Fn23394 github.com/syumai/phpwasm2go/p145.Fn23394
func Fn23394(*base.Module, int32, int32, int32) int32

//go:linkname Fn23397 github.com/syumai/phpwasm2go/p135.Fn23397
func Fn23397(*base.Module, int32, int32)

//go:linkname Fn26200 github.com/syumai/phpwasm2go/p102.Fn26200
func Fn26200(*base.Module, float64) float64

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32
