//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn85 github.com/syumai/phpwasm2go/p145.Fn85
func Fn85(*base.Module, int32) int32

//go:linkname Fn92 github.com/syumai/phpwasm2go/p151.Fn92
func Fn92(*base.Module)

//go:linkname Fn1841 github.com/syumai/phpwasm2go/p147.Fn1841
func Fn1841(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn6724 github.com/syumai/phpwasm2go/p144.Fn6724
func Fn6724(*base.Module, int32)

//go:linkname Fn7898 github.com/syumai/phpwasm2go/p38.Fn7898
func Fn7898(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7953 github.com/syumai/phpwasm2go/p145.Fn7953
func Fn7953(*base.Module, int32, int32)

//go:linkname Fn8349 github.com/syumai/phpwasm2go/p55.Fn8349
func Fn8349(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8369 github.com/syumai/phpwasm2go/p115.Fn8369
func Fn8369(*base.Module, int32, int32) int32

//go:linkname Fn8376 github.com/syumai/phpwasm2go/p117.Fn8376
func Fn8376(*base.Module, int32, int32) int32

//go:linkname Fn8401 github.com/syumai/phpwasm2go/p139.Fn8401
func Fn8401(*base.Module) int32

//go:linkname Fn8402 github.com/syumai/phpwasm2go/p89.Fn8402
func Fn8402(*base.Module, int32)

//go:linkname Fn9114 github.com/syumai/phpwasm2go/p38.Fn9114
func Fn9114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9286 github.com/syumai/phpwasm2go/p148.Fn9286
func Fn9286(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9287 github.com/syumai/phpwasm2go/p62.Fn9287
func Fn9287(*base.Module, int32, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9553 github.com/syumai/phpwasm2go/p139.Fn9553
func Fn9553(*base.Module) int32

//go:linkname Fn9554 github.com/syumai/phpwasm2go/p139.Fn9554
func Fn9554(*base.Module) int32

//go:linkname Fn9555 github.com/syumai/phpwasm2go/p139.Fn9555
func Fn9555(*base.Module) int32

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p62.Fn9576
func Fn9576(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p144.Fn9580
func Fn9580(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9585 github.com/syumai/phpwasm2go/p144.Fn9585
func Fn9585(*base.Module, int32, int32) int32

//go:linkname Fn9654 github.com/syumai/phpwasm2go/p93.Fn9654
func Fn9654(*base.Module, int32) int32

//go:linkname Fn9661 github.com/syumai/phpwasm2go/p109.Fn9661
func Fn9661(*base.Module, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p126.Fn9960
func Fn9960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10127 github.com/syumai/phpwasm2go/p144.Fn10127
func Fn10127(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10129 github.com/syumai/phpwasm2go/p152.Fn10129
func Fn10129(*base.Module, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p150.Fn10206
func Fn10206(*base.Module, int32, int32) int32

//go:linkname Fn10207 github.com/syumai/phpwasm2go/p144.Fn10207
func Fn10207(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10215 github.com/syumai/phpwasm2go/p150.Fn10215
func Fn10215(*base.Module, int32) int32

//go:linkname Fn10275 github.com/syumai/phpwasm2go/p140.Fn10275
func Fn10275(*base.Module, int32, int32)

//go:linkname Fn10280 github.com/syumai/phpwasm2go/p151.Fn10280
func Fn10280(*base.Module, int32, int32, int32) int32

//go:linkname Fn10281 github.com/syumai/phpwasm2go/p134.Fn10281
func Fn10281(*base.Module, int32, int32)

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p137.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11441 github.com/syumai/phpwasm2go/p138.Fn11441
func Fn11441(*base.Module, int32) int32

//go:linkname Fn11457 github.com/syumai/phpwasm2go/p102.Fn11457
func Fn11457(*base.Module, int32, int32, int32)

//go:linkname Fn11472 github.com/syumai/phpwasm2go/p131.Fn11472
func Fn11472(*base.Module, int32, int32, int32) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p104.Fn11485
func Fn11485(*base.Module, int32, int32, int32) int32

//go:linkname Fn11488 github.com/syumai/phpwasm2go/p97.Fn11488
func Fn11488(*base.Module, int32, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p94.Fn11497
func Fn11497(*base.Module, int32, int32) int32

//go:linkname Fn11711 github.com/syumai/phpwasm2go/p141.Fn11711
func Fn11711(*base.Module, int32, int32) int32

//go:linkname Fn11810 github.com/syumai/phpwasm2go/p145.Fn11810
func Fn11810(*base.Module, int32, int32) int32

//go:linkname Fn11863 github.com/syumai/phpwasm2go/p128.Fn11863
func Fn11863(*base.Module, int32) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11997 github.com/syumai/phpwasm2go/p150.Fn11997
func Fn11997(*base.Module, int32) int32

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p150.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn12112 github.com/syumai/phpwasm2go/p135.Fn12112
func Fn12112(*base.Module, int32, int32, int32)

//go:linkname Fn12200 github.com/syumai/phpwasm2go/p108.Fn12200
func Fn12200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12222 github.com/syumai/phpwasm2go/p127.Fn12222
func Fn12222(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12227 github.com/syumai/phpwasm2go/p119.Fn12227
func Fn12227(*base.Module, int32, int32) int32

//go:linkname Fn12623 github.com/syumai/phpwasm2go/p147.Fn12623
func Fn12623(*base.Module, int32, int32) int32

//go:linkname Fn13171 github.com/syumai/phpwasm2go/p99.Fn13171
func Fn13171(*base.Module, int32, int32)

//go:linkname Fn13174 github.com/syumai/phpwasm2go/p149.Fn13174
func Fn13174(*base.Module, int32)

//go:linkname Fn13176 github.com/syumai/phpwasm2go/p120.Fn13176
func Fn13176(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13178 github.com/syumai/phpwasm2go/p128.Fn13178
func Fn13178(*base.Module, int32)

//go:linkname Fn13180 github.com/syumai/phpwasm2go/p128.Fn13180
func Fn13180(*base.Module, int32, int32)

//go:linkname Fn13181 github.com/syumai/phpwasm2go/p89.Fn13181
func Fn13181(*base.Module, int32, int32)

//go:linkname Fn13182 github.com/syumai/phpwasm2go/p127.Fn13182
func Fn13182(*base.Module, int32, int32) float64

//go:linkname Fn13187 github.com/syumai/phpwasm2go/p111.Fn13187
func Fn13187(*base.Module, int32, int32, int32) int32

//go:linkname Fn13188 github.com/syumai/phpwasm2go/p116.Fn13188
func Fn13188(*base.Module, int32, int32) int32

//go:linkname Fn13189 github.com/syumai/phpwasm2go/p92.Fn13189
func Fn13189(*base.Module, int32, int32) int32

//go:linkname Fn13191 github.com/syumai/phpwasm2go/p127.Fn13191
func Fn13191(*base.Module, int32) int32

//go:linkname Fn13193 github.com/syumai/phpwasm2go/p131.Fn13193
func Fn13193(*base.Module, int32, int32, int32) int32

//go:linkname Fn13195 github.com/syumai/phpwasm2go/p131.Fn13195
func Fn13195(*base.Module, int32) int32

//go:linkname Fn13202 github.com/syumai/phpwasm2go/p79.Fn13202
func Fn13202(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13203 github.com/syumai/phpwasm2go/p122.Fn13203
func Fn13203(*base.Module, int32, int32, float64, int32) int32

//go:linkname Fn13204 github.com/syumai/phpwasm2go/p130.Fn13204
func Fn13204(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13205 github.com/syumai/phpwasm2go/p88.Fn13205
func Fn13205(*base.Module, int32, int32, int32) int32

//go:linkname Fn13208 github.com/syumai/phpwasm2go/p85.Fn13208
func Fn13208(*base.Module, int32, int32)

//go:linkname Fn13209 github.com/syumai/phpwasm2go/p60.Fn13209
func Fn13209(*base.Module, int32, int32, int32) int32

//go:linkname Fn13212 github.com/syumai/phpwasm2go/p102.Fn13212
func Fn13212(*base.Module, int32, int32) int32

//go:linkname Fn13213 github.com/syumai/phpwasm2go/p105.Fn13213
func Fn13213(*base.Module, int32, int32)

//go:linkname Fn13226 github.com/syumai/phpwasm2go/p150.Fn13226
func Fn13226(*base.Module, int32)

//go:linkname Fn13227 github.com/syumai/phpwasm2go/p111.Fn13227
func Fn13227(*base.Module, int32, int32) int32

//go:linkname Fn13240 github.com/syumai/phpwasm2go/p134.Fn13240
func Fn13240(*base.Module, int32, int32) int32

//go:linkname Fn13247 github.com/syumai/phpwasm2go/p144.Fn13247
func Fn13247(*base.Module, int32, int32) int32

//go:linkname Fn13280 github.com/syumai/phpwasm2go/p136.Fn13280
func Fn13280(*base.Module, int32)

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21961 github.com/syumai/phpwasm2go/p146.Fn21961
func Fn21961(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p123.Fn21981
func Fn21981(*base.Module, int32, int32) int32

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p146.Fn21985
func Fn21985(*base.Module, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p151.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn26091 github.com/syumai/phpwasm2go/p151.Fn26091
func Fn26091(*base.Module, int32, int64, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p120.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
