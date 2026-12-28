//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2327 github.com/syumai/phpwasm2go/p147.Fn2327
func Fn2327(*base.Module, int32, int32, int32) int32

//go:linkname Fn2364 github.com/syumai/phpwasm2go/p150.Fn2364
func Fn2364(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2369 github.com/syumai/phpwasm2go/p86.Fn2369
func Fn2369(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7610 github.com/syumai/phpwasm2go/p114.Fn7610
func Fn7610(*base.Module, int32, int32) int32

//go:linkname Fn7905 github.com/syumai/phpwasm2go/p110.Fn7905
func Fn7905(*base.Module, int32, int32) int32

//go:linkname Fn7908 github.com/syumai/phpwasm2go/p147.Fn7908
func Fn7908(*base.Module, int32) int32

//go:linkname Fn7909 github.com/syumai/phpwasm2go/p126.Fn7909
func Fn7909(*base.Module, int32, int32, int32)

//go:linkname Fn7910 github.com/syumai/phpwasm2go/p70.Fn7910
func Fn7910(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7912 github.com/syumai/phpwasm2go/p147.Fn7912
func Fn7912(*base.Module, int32) int32

//go:linkname Fn7913 github.com/syumai/phpwasm2go/p147.Fn7913
func Fn7913(*base.Module, int32) int32

//go:linkname Fn8093 github.com/syumai/phpwasm2go/p55.Fn8093
func Fn8093(*base.Module, int32, int32, int32) int32

//go:linkname Fn8207 github.com/syumai/phpwasm2go/p119.Fn8207
func Fn8207(*base.Module, int32, int32) int32

//go:linkname Fn8440 github.com/syumai/phpwasm2go/p28.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8449 github.com/syumai/phpwasm2go/p100.Fn8449
func Fn8449(*base.Module, int32, int32, int32)

//go:linkname Fn8452 github.com/syumai/phpwasm2go/p96.Fn8452
func Fn8452(*base.Module, int32, int32, int32)

//go:linkname Fn8471 github.com/syumai/phpwasm2go/p148.Fn8471
func Fn8471(*base.Module, int32) int32

//go:linkname Fn8473 github.com/syumai/phpwasm2go/p110.Fn8473
func Fn8473(*base.Module, int32, int32, int32) int32

//go:linkname Fn8474 github.com/syumai/phpwasm2go/p110.Fn8474
func Fn8474(*base.Module, int32)

//go:linkname Fn9301 github.com/syumai/phpwasm2go/p150.Fn9301
func Fn9301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9342 github.com/syumai/phpwasm2go/p149.Fn9342
func Fn9342(*base.Module, int32)

//go:linkname Fn9345 github.com/syumai/phpwasm2go/p147.Fn9345
func Fn9345(*base.Module, int32, int32)

//go:linkname Fn9409 github.com/syumai/phpwasm2go/p146.Fn9409
func Fn9409(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9411 github.com/syumai/phpwasm2go/p120.Fn9411
func Fn9411(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9425 github.com/syumai/phpwasm2go/p85.Fn9425
func Fn9425(*base.Module, int32, int32) int32

//go:linkname Fn9430 github.com/syumai/phpwasm2go/p149.Fn9430
func Fn9430(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9433 github.com/syumai/phpwasm2go/p146.Fn9433
func Fn9433(*base.Module, int32) int32

//go:linkname Fn9434 github.com/syumai/phpwasm2go/p140.Fn9434
func Fn9434(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9435 github.com/syumai/phpwasm2go/p144.Fn9435
func Fn9435(*base.Module, int32, int32, int32) int32

//go:linkname Fn9440 github.com/syumai/phpwasm2go/p66.Fn9440
func Fn9440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9465 github.com/syumai/phpwasm2go/p77.Fn9465
func Fn9465(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9466 github.com/syumai/phpwasm2go/p146.Fn9466
func Fn9466(*base.Module, int32, int32)

//go:linkname Fn9469 github.com/syumai/phpwasm2go/p149.Fn9469
func Fn9469(*base.Module, int32, int32, int32) int32

//go:linkname Fn9470 github.com/syumai/phpwasm2go/p125.Fn9470
func Fn9470(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9471 github.com/syumai/phpwasm2go/p135.Fn9471
func Fn9471(*base.Module, int32)

//go:linkname Fn9477 github.com/syumai/phpwasm2go/p46.Fn9477
func Fn9477(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9478 github.com/syumai/phpwasm2go/p144.Fn9478
func Fn9478(*base.Module, int32, int32, int32) int32

//go:linkname Fn9479 github.com/syumai/phpwasm2go/p144.Fn9479
func Fn9479(*base.Module, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9555 github.com/syumai/phpwasm2go/p138.Fn9555
func Fn9555(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9705 github.com/syumai/phpwasm2go/p125.Fn9705
func Fn9705(*base.Module, int32, int32) int32

//go:linkname Fn10190 github.com/syumai/phpwasm2go/p147.Fn10190
func Fn10190(*base.Module, int32) int32

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p147.Fn11434
func Fn11434(*base.Module) int32

//go:linkname Fn11482 github.com/syumai/phpwasm2go/p97.Fn11482
func Fn11482(*base.Module, int32, int32) int32

//go:linkname Fn11853 github.com/syumai/phpwasm2go/p102.Fn11853
func Fn11853(*base.Module, int32, int32) int32

//go:linkname Fn11865 github.com/syumai/phpwasm2go/p127.Fn11865
func Fn11865(*base.Module, int32) float64

//go:linkname Fn11880 github.com/syumai/phpwasm2go/p134.Fn11880
func Fn11880(*base.Module, int32) int32

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p149.Fn11965
func Fn11965(*base.Module, int32, int32, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12085 github.com/syumai/phpwasm2go/p103.Fn12085
func Fn12085(*base.Module, int32, int32, int32) int32

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p151.Fn12112
func Fn12112(*base.Module, int32, int32)

//go:linkname Fn20717 github.com/syumai/phpwasm2go/p47.Fn20717
func Fn20717(*base.Module, int32, int32, int32) int32

//go:linkname Fn20718 github.com/syumai/phpwasm2go/p147.Fn20718
func Fn20718(*base.Module, int32, int32, int32) int32

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p151.Fn20720
func Fn20720(*base.Module, int32, int32)

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p132.Fn20723
func Fn20723(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p77.Fn20724
func Fn20724(*base.Module, int32, int32, int32) int32

//go:linkname Fn20746 github.com/syumai/phpwasm2go/p112.Fn20746
func Fn20746(*base.Module, int32, int32) int32

//go:linkname Fn20748 github.com/syumai/phpwasm2go/p141.Fn20748
func Fn20748(*base.Module, int32)

//go:linkname Fn21453 github.com/syumai/phpwasm2go/p63.Fn21453
func Fn21453(*base.Module, int32) int32

//go:linkname Fn21470 github.com/syumai/phpwasm2go/p102.Fn21470
func Fn21470(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21471 github.com/syumai/phpwasm2go/p31.Fn21471
func Fn21471(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21874 github.com/syumai/phpwasm2go/p147.Fn21874
func Fn21874(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p151.Fn21966
func Fn21966(*base.Module, int32) int32

//go:linkname Fn22464 github.com/syumai/phpwasm2go/p107.Fn22464
func Fn22464(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22465 github.com/syumai/phpwasm2go/p126.Fn22465
func Fn22465(*base.Module, int32, int32) int32

//go:linkname Fn22737 github.com/syumai/phpwasm2go/p137.Fn22737
func Fn22737(*base.Module, int32, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p144.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23053 github.com/syumai/phpwasm2go/p144.Fn23053
func Fn23053(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23054 github.com/syumai/phpwasm2go/p145.Fn23054
func Fn23054(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn24826 github.com/syumai/phpwasm2go/p120.Fn24826
func Fn24826(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26065 github.com/syumai/phpwasm2go/p107.Fn26065
func Fn26065(*base.Module, int32, int32) int64

//go:linkname Fn26135 github.com/syumai/phpwasm2go/p134.Fn26135
func Fn26135(*base.Module, int32) int32

//go:linkname Fn26165 github.com/syumai/phpwasm2go/p151.Fn26165
func Fn26165(*base.Module, int32) int32

//go:linkname Fn26191 github.com/syumai/phpwasm2go/p91.Fn26191
func Fn26191(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26266 github.com/syumai/phpwasm2go/p151.Fn26266
func Fn26266(*base.Module, int32, int32, int32) int32

//go:linkname Fn26268 github.com/syumai/phpwasm2go/p151.Fn26268
func Fn26268(*base.Module, int32, int32)

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p139.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p120.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p135.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26285 github.com/syumai/phpwasm2go/p143.Fn26285
func Fn26285(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p109.Fn26286
func Fn26286(*base.Module, int32, int32, int32) int32

//go:linkname Fn26291 github.com/syumai/phpwasm2go/p72.Fn26291
func Fn26291(*base.Module, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p74.Fn26301
func Fn26301(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26305 github.com/syumai/phpwasm2go/p57.Fn26305
func Fn26305(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26309 github.com/syumai/phpwasm2go/p71.Fn26309
func Fn26309(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26312 github.com/syumai/phpwasm2go/p146.Fn26312
func Fn26312(*base.Module, int32, int64, int64, int32)
