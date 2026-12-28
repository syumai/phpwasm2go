//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn84 github.com/syumai/phpwasm2go/p145.Fn84
func Fn84(*base.Module, int32) int32

//go:linkname Fn91 github.com/syumai/phpwasm2go/p151.Fn91
func Fn91(*base.Module)

//go:linkname Fn1840 github.com/syumai/phpwasm2go/p147.Fn1840
func Fn1840(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn6723 github.com/syumai/phpwasm2go/p144.Fn6723
func Fn6723(*base.Module, int32)

//go:linkname Fn7897 github.com/syumai/phpwasm2go/p38.Fn7897
func Fn7897(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7952 github.com/syumai/phpwasm2go/p145.Fn7952
func Fn7952(*base.Module, int32, int32)

//go:linkname Fn8348 github.com/syumai/phpwasm2go/p55.Fn8348
func Fn8348(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8368 github.com/syumai/phpwasm2go/p115.Fn8368
func Fn8368(*base.Module, int32, int32) int32

//go:linkname Fn8375 github.com/syumai/phpwasm2go/p117.Fn8375
func Fn8375(*base.Module, int32, int32) int32

//go:linkname Fn8400 github.com/syumai/phpwasm2go/p139.Fn8400
func Fn8400(*base.Module) int32

//go:linkname Fn8401 github.com/syumai/phpwasm2go/p89.Fn8401
func Fn8401(*base.Module, int32)

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9285 github.com/syumai/phpwasm2go/p148.Fn9285
func Fn9285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9286 github.com/syumai/phpwasm2go/p62.Fn9286
func Fn9286(*base.Module, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9553 github.com/syumai/phpwasm2go/p139.Fn9553
func Fn9553(*base.Module) int32

//go:linkname Fn9554 github.com/syumai/phpwasm2go/p139.Fn9554
func Fn9554(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p62.Fn9575
func Fn9575(*base.Module, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9653 github.com/syumai/phpwasm2go/p93.Fn9653
func Fn9653(*base.Module, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p109.Fn9660
func Fn9660(*base.Module, int32, int32) int32

//go:linkname Fn9819 github.com/syumai/phpwasm2go/p115.Fn9819
func Fn9819(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10126 github.com/syumai/phpwasm2go/p143.Fn10126
func Fn10126(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10128 github.com/syumai/phpwasm2go/p152.Fn10128
func Fn10128(*base.Module, int32, int32) int32

//go:linkname Fn10179 github.com/syumai/phpwasm2go/p144.Fn10179
func Fn10179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10205 github.com/syumai/phpwasm2go/p150.Fn10205
func Fn10205(*base.Module, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p144.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn10274 github.com/syumai/phpwasm2go/p140.Fn10274
func Fn10274(*base.Module, int32, int32)

//go:linkname Fn10279 github.com/syumai/phpwasm2go/p151.Fn10279
func Fn10279(*base.Module, int32, int32, int32) int32

//go:linkname Fn10280 github.com/syumai/phpwasm2go/p134.Fn10280
func Fn10280(*base.Module, int32, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11440 github.com/syumai/phpwasm2go/p138.Fn11440
func Fn11440(*base.Module, int32) int32

//go:linkname Fn11456 github.com/syumai/phpwasm2go/p102.Fn11456
func Fn11456(*base.Module, int32, int32, int32)

//go:linkname Fn11471 github.com/syumai/phpwasm2go/p131.Fn11471
func Fn11471(*base.Module, int32, int32, int32) int32

//go:linkname Fn11484 github.com/syumai/phpwasm2go/p104.Fn11484
func Fn11484(*base.Module, int32, int32, int32) int32

//go:linkname Fn11487 github.com/syumai/phpwasm2go/p97.Fn11487
func Fn11487(*base.Module, int32, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p94.Fn11496
func Fn11496(*base.Module, int32, int32) int32

//go:linkname Fn11710 github.com/syumai/phpwasm2go/p141.Fn11710
func Fn11710(*base.Module, int32, int32) int32

//go:linkname Fn11809 github.com/syumai/phpwasm2go/p145.Fn11809
func Fn11809(*base.Module, int32, int32) int32

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p128.Fn11862
func Fn11862(*base.Module, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12111 github.com/syumai/phpwasm2go/p135.Fn12111
func Fn12111(*base.Module, int32, int32, int32)

//go:linkname Fn12199 github.com/syumai/phpwasm2go/p107.Fn12199
func Fn12199(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12221 github.com/syumai/phpwasm2go/p127.Fn12221
func Fn12221(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12226 github.com/syumai/phpwasm2go/p119.Fn12226
func Fn12226(*base.Module, int32, int32) int32

//go:linkname Fn12622 github.com/syumai/phpwasm2go/p147.Fn12622
func Fn12622(*base.Module, int32, int32) int32

//go:linkname Fn13170 github.com/syumai/phpwasm2go/p99.Fn13170
func Fn13170(*base.Module, int32, int32)

//go:linkname Fn13173 github.com/syumai/phpwasm2go/p149.Fn13173
func Fn13173(*base.Module, int32)

//go:linkname Fn13175 github.com/syumai/phpwasm2go/p120.Fn13175
func Fn13175(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13177 github.com/syumai/phpwasm2go/p128.Fn13177
func Fn13177(*base.Module, int32)

//go:linkname Fn13179 github.com/syumai/phpwasm2go/p128.Fn13179
func Fn13179(*base.Module, int32, int32)

//go:linkname Fn13180 github.com/syumai/phpwasm2go/p89.Fn13180
func Fn13180(*base.Module, int32, int32)

//go:linkname Fn13181 github.com/syumai/phpwasm2go/p127.Fn13181
func Fn13181(*base.Module, int32, int32) float64

//go:linkname Fn13186 github.com/syumai/phpwasm2go/p111.Fn13186
func Fn13186(*base.Module, int32, int32, int32) int32

//go:linkname Fn13187 github.com/syumai/phpwasm2go/p116.Fn13187
func Fn13187(*base.Module, int32, int32) int32

//go:linkname Fn13188 github.com/syumai/phpwasm2go/p92.Fn13188
func Fn13188(*base.Module, int32, int32) int32

//go:linkname Fn13190 github.com/syumai/phpwasm2go/p127.Fn13190
func Fn13190(*base.Module, int32) int32

//go:linkname Fn13192 github.com/syumai/phpwasm2go/p131.Fn13192
func Fn13192(*base.Module, int32, int32, int32) int32

//go:linkname Fn13194 github.com/syumai/phpwasm2go/p131.Fn13194
func Fn13194(*base.Module, int32) int32

//go:linkname Fn13201 github.com/syumai/phpwasm2go/p79.Fn13201
func Fn13201(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13202 github.com/syumai/phpwasm2go/p122.Fn13202
func Fn13202(*base.Module, int32, int32, float64, int32) int32

//go:linkname Fn13203 github.com/syumai/phpwasm2go/p130.Fn13203
func Fn13203(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13204 github.com/syumai/phpwasm2go/p88.Fn13204
func Fn13204(*base.Module, int32, int32, int32) int32

//go:linkname Fn13207 github.com/syumai/phpwasm2go/p85.Fn13207
func Fn13207(*base.Module, int32, int32)

//go:linkname Fn13208 github.com/syumai/phpwasm2go/p60.Fn13208
func Fn13208(*base.Module, int32, int32, int32) int32

//go:linkname Fn13211 github.com/syumai/phpwasm2go/p102.Fn13211
func Fn13211(*base.Module, int32, int32) int32

//go:linkname Fn13212 github.com/syumai/phpwasm2go/p105.Fn13212
func Fn13212(*base.Module, int32, int32)

//go:linkname Fn13225 github.com/syumai/phpwasm2go/p150.Fn13225
func Fn13225(*base.Module, int32)

//go:linkname Fn13226 github.com/syumai/phpwasm2go/p111.Fn13226
func Fn13226(*base.Module, int32, int32) int32

//go:linkname Fn13239 github.com/syumai/phpwasm2go/p134.Fn13239
func Fn13239(*base.Module, int32, int32) int32

//go:linkname Fn13246 github.com/syumai/phpwasm2go/p144.Fn13246
func Fn13246(*base.Module, int32, int32) int32

//go:linkname Fn13279 github.com/syumai/phpwasm2go/p136.Fn13279
func Fn13279(*base.Module, int32)

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21960 github.com/syumai/phpwasm2go/p146.Fn21960
func Fn21960(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21980 github.com/syumai/phpwasm2go/p123.Fn21980
func Fn21980(*base.Module, int32, int32) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23028 github.com/syumai/phpwasm2go/p151.Fn23028
func Fn23028(*base.Module, int32, int32) int32

//go:linkname Fn23074 github.com/syumai/phpwasm2go/p151.Fn23074
func Fn23074(*base.Module, int32)

//go:linkname Fn26090 github.com/syumai/phpwasm2go/p149.Fn26090
func Fn26090(*base.Module, int32, int64, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p146.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p120.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)
