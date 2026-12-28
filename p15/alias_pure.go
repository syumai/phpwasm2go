//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn1665 github.com/syumai/phpwasm2go/p128.Fn1665
func Fn1665(*base.Module, int32, int32) float64

//go:linkname Fn1672 github.com/syumai/phpwasm2go/p57.Fn1672
func Fn1672(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1700 github.com/syumai/phpwasm2go/p136.Fn1700
func Fn1700(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1704 github.com/syumai/phpwasm2go/p106.Fn1704
func Fn1704(*base.Module, int32, int32, int32)

//go:linkname Fn1708 github.com/syumai/phpwasm2go/p81.Fn1708
func Fn1708(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4263 github.com/syumai/phpwasm2go/p150.Fn4263
func Fn4263(*base.Module, int32)

//go:linkname Fn4274 github.com/syumai/phpwasm2go/p54.Fn4274
func Fn4274(*base.Module, int32, int32)

//go:linkname Fn4386 github.com/syumai/phpwasm2go/p142.Fn4386
func Fn4386(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4605 github.com/syumai/phpwasm2go/p145.Fn4605
func Fn4605(*base.Module, int32, int32, int32)

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn10155 github.com/syumai/phpwasm2go/p139.Fn10155
func Fn10155(*base.Module, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn14359 github.com/syumai/phpwasm2go/p31.Fn14359
func Fn14359(*base.Module, int32, int32, int32)

//go:linkname Fn14398 github.com/syumai/phpwasm2go/p69.Fn14398
func Fn14398(*base.Module, int32, int32) int32

//go:linkname Fn14726 github.com/syumai/phpwasm2go/p137.Fn14726
func Fn14726(*base.Module, int32, int32) int32

//go:linkname Fn14728 github.com/syumai/phpwasm2go/p141.Fn14728
func Fn14728(*base.Module, int32) int64

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p139.Fn21880
func Fn21880(*base.Module, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn22226 github.com/syumai/phpwasm2go/p114.Fn22226
func Fn22226(*base.Module, int32, int32) int32

//go:linkname Fn22227 github.com/syumai/phpwasm2go/p110.Fn22227
func Fn22227(*base.Module, int32, int32)

//go:linkname Fn22267 github.com/syumai/phpwasm2go/p124.Fn22267
func Fn22267(*base.Module, int32, int32, int32)

//go:linkname Fn22269 github.com/syumai/phpwasm2go/p132.Fn22269
func Fn22269(*base.Module, int32, int32) int32

//go:linkname Fn22270 github.com/syumai/phpwasm2go/p121.Fn22270
func Fn22270(*base.Module, int32) int32

//go:linkname Fn22273 github.com/syumai/phpwasm2go/p139.Fn22273
func Fn22273(*base.Module, int32, int32, int32) int32

//go:linkname Fn22274 github.com/syumai/phpwasm2go/p142.Fn22274
func Fn22274(*base.Module, int32)

//go:linkname Fn22275 github.com/syumai/phpwasm2go/p147.Fn22275
func Fn22275(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22276 github.com/syumai/phpwasm2go/p105.Fn22276
func Fn22276(*base.Module, int32) int32

//go:linkname Fn22279 github.com/syumai/phpwasm2go/p144.Fn22279
func Fn22279(*base.Module, int32, int32) int32

//go:linkname Fn22282 github.com/syumai/phpwasm2go/p122.Fn22282
func Fn22282(*base.Module, int32, int32)

//go:linkname Fn22283 github.com/syumai/phpwasm2go/p137.Fn22283
func Fn22283(*base.Module, int32, int32) int32

//go:linkname Fn22284 github.com/syumai/phpwasm2go/p106.Fn22284
func Fn22284(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22286 github.com/syumai/phpwasm2go/p114.Fn22286
func Fn22286(*base.Module, int32, int32)

//go:linkname Fn22287 github.com/syumai/phpwasm2go/p138.Fn22287
func Fn22287(*base.Module, int32, int32, int32) int32

//go:linkname Fn22288 github.com/syumai/phpwasm2go/p134.Fn22288
func Fn22288(*base.Module, int32, int32, int32)

//go:linkname Fn22289 github.com/syumai/phpwasm2go/p151.Fn22289
func Fn22289(*base.Module, int32) int32

//go:linkname Fn22298 github.com/syumai/phpwasm2go/p138.Fn22298
func Fn22298(*base.Module, int32, int32)

//go:linkname Fn22299 github.com/syumai/phpwasm2go/p137.Fn22299
func Fn22299(*base.Module, int32, int32)

//go:linkname Fn22300 github.com/syumai/phpwasm2go/p135.Fn22300
func Fn22300(*base.Module, int32, int32)

//go:linkname Fn22301 github.com/syumai/phpwasm2go/p134.Fn22301
func Fn22301(*base.Module, int32, int32)

//go:linkname Fn22302 github.com/syumai/phpwasm2go/p100.Fn22302
func Fn22302(*base.Module, int32, int32, int32)

//go:linkname Fn22303 github.com/syumai/phpwasm2go/p147.Fn22303
func Fn22303(*base.Module, int32, int32, int32)

//go:linkname Fn22307 github.com/syumai/phpwasm2go/p117.Fn22307
func Fn22307(*base.Module, int32) int32

//go:linkname Fn22773 github.com/syumai/phpwasm2go/p151.Fn22773
func Fn22773(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22860 github.com/syumai/phpwasm2go/p129.Fn22860
func Fn22860(*base.Module, int32) int32

//go:linkname Fn22864 github.com/syumai/phpwasm2go/p91.Fn22864
func Fn22864(*base.Module, int32, int32) int32

//go:linkname Fn22865 github.com/syumai/phpwasm2go/p20.Fn22865
func Fn22865(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22894 github.com/syumai/phpwasm2go/p111.Fn22894
func Fn22894(*base.Module, int32, int32, int32) int32

//go:linkname Fn22897 github.com/syumai/phpwasm2go/p104.Fn22897
func Fn22897(*base.Module, int32, int32) int32

//go:linkname Fn22898 github.com/syumai/phpwasm2go/p77.Fn22898
func Fn22898(*base.Module, int32, int32) int32

//go:linkname Fn22900 github.com/syumai/phpwasm2go/p151.Fn22900
func Fn22900(*base.Module, int32, int32)

//go:linkname Fn22904 github.com/syumai/phpwasm2go/p133.Fn22904
func Fn22904(*base.Module, int32) int32

//go:linkname Fn22917 github.com/syumai/phpwasm2go/p135.Fn22917
func Fn22917(*base.Module, int32, int32) int32

//go:linkname Fn22919 github.com/syumai/phpwasm2go/p125.Fn22919
func Fn22919(*base.Module, int32, int32) int32

//go:linkname Fn22933 github.com/syumai/phpwasm2go/p146.Fn22933
func Fn22933(*base.Module, int32) int32

//go:linkname Fn22942 github.com/syumai/phpwasm2go/p147.Fn22942
func Fn22942(*base.Module, int32) int32

//go:linkname Fn22977 github.com/syumai/phpwasm2go/p134.Fn22977
func Fn22977(*base.Module, int32, int32, int32) int32

//go:linkname Fn22978 github.com/syumai/phpwasm2go/p136.Fn22978
func Fn22978(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22979 github.com/syumai/phpwasm2go/p142.Fn22979
func Fn22979(*base.Module, int32, int32, int32)

//go:linkname Fn22999 github.com/syumai/phpwasm2go/p86.Fn22999
func Fn22999(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23003 github.com/syumai/phpwasm2go/p108.Fn23003
func Fn23003(*base.Module, int32, int32, int32) int32

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p143.Fn23016
func Fn23016(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23024 github.com/syumai/phpwasm2go/p151.Fn23024
func Fn23024(*base.Module, int32, int32) int32

//go:linkname Fn23026 github.com/syumai/phpwasm2go/p137.Fn23026
func Fn23026(*base.Module, int32, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p144.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p150.Fn23030
func Fn23030(*base.Module, int32, int32, int32) int32

//go:linkname Fn23035 github.com/syumai/phpwasm2go/p135.Fn23035
func Fn23035(*base.Module, int32, int32) int32

//go:linkname Fn23038 github.com/syumai/phpwasm2go/p121.Fn23038
func Fn23038(*base.Module, int32, int32, int32) int32

//go:linkname Fn23052 github.com/syumai/phpwasm2go/p144.Fn23052
func Fn23052(*base.Module, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p143.Fn23057
func Fn23057(*base.Module, int32, int32)

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23077 github.com/syumai/phpwasm2go/p149.Fn23077
func Fn23077(*base.Module, int32, int32) int32

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23287 github.com/syumai/phpwasm2go/p52.Fn23287
func Fn23287(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23365 github.com/syumai/phpwasm2go/p146.Fn23365
func Fn23365(*base.Module, int32, int32) int32

//go:linkname Fn23366 github.com/syumai/phpwasm2go/p144.Fn23366
func Fn23366(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p143.Fn23369
func Fn23369(*base.Module, int32) int32

//go:linkname Fn23374 github.com/syumai/phpwasm2go/p137.Fn23374
func Fn23374(*base.Module, int32, int32, int32)

//go:linkname Fn23375 github.com/syumai/phpwasm2go/p136.Fn23375
func Fn23375(*base.Module, int32, int32, int32)

//go:linkname Fn23376 github.com/syumai/phpwasm2go/p135.Fn23376
func Fn23376(*base.Module, int32, int32, int32)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p149.Fn23379
func Fn23379(*base.Module, int32, int32) int32

//go:linkname Fn23380 github.com/syumai/phpwasm2go/p141.Fn23380
func Fn23380(*base.Module, int32, int32)

//go:linkname Fn23383 github.com/syumai/phpwasm2go/p134.Fn23383
func Fn23383(*base.Module, int32, int32) int32

//go:linkname Fn23384 github.com/syumai/phpwasm2go/p130.Fn23384
func Fn23384(*base.Module, int32, int32) int32

//go:linkname Fn23391 github.com/syumai/phpwasm2go/p145.Fn23391
func Fn23391(*base.Module, int32, int32, int32) int32

//go:linkname Fn23394 github.com/syumai/phpwasm2go/p135.Fn23394
func Fn23394(*base.Module, int32, int32)

//go:linkname Fn26197 github.com/syumai/phpwasm2go/p102.Fn26197
func Fn26197(*base.Module, float64) float64

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32
