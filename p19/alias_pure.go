//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn81 github.com/syumai/phpwasm2go/p145.Fn81
func Fn81(*base.Module, int32) int32

//go:linkname Fn88 github.com/syumai/phpwasm2go/p151.Fn88
func Fn88(*base.Module)

//go:linkname Fn1837 github.com/syumai/phpwasm2go/p147.Fn1837
func Fn1837(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn6720 github.com/syumai/phpwasm2go/p144.Fn6720
func Fn6720(*base.Module, int32)

//go:linkname Fn7894 github.com/syumai/phpwasm2go/p38.Fn7894
func Fn7894(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7949 github.com/syumai/phpwasm2go/p145.Fn7949
func Fn7949(*base.Module, int32, int32)

//go:linkname Fn8345 github.com/syumai/phpwasm2go/p55.Fn8345
func Fn8345(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8365 github.com/syumai/phpwasm2go/p115.Fn8365
func Fn8365(*base.Module, int32, int32) int32

//go:linkname Fn8372 github.com/syumai/phpwasm2go/p117.Fn8372
func Fn8372(*base.Module, int32, int32) int32

//go:linkname Fn8397 github.com/syumai/phpwasm2go/p139.Fn8397
func Fn8397(*base.Module) int32

//go:linkname Fn8398 github.com/syumai/phpwasm2go/p89.Fn8398
func Fn8398(*base.Module, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9282 github.com/syumai/phpwasm2go/p148.Fn9282
func Fn9282(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9283 github.com/syumai/phpwasm2go/p62.Fn9283
func Fn9283(*base.Module, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9547 github.com/syumai/phpwasm2go/p139.Fn9547
func Fn9547(*base.Module) int32

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9550 github.com/syumai/phpwasm2go/p139.Fn9550
func Fn9550(*base.Module) int32

//go:linkname Fn9551 github.com/syumai/phpwasm2go/p139.Fn9551
func Fn9551(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9572 github.com/syumai/phpwasm2go/p62.Fn9572
func Fn9572(*base.Module, int32, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9581 github.com/syumai/phpwasm2go/p144.Fn9581
func Fn9581(*base.Module, int32, int32) int32

//go:linkname Fn9650 github.com/syumai/phpwasm2go/p93.Fn9650
func Fn9650(*base.Module, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p109.Fn9657
func Fn9657(*base.Module, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p143.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10125 github.com/syumai/phpwasm2go/p152.Fn10125
func Fn10125(*base.Module, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10202 github.com/syumai/phpwasm2go/p150.Fn10202
func Fn10202(*base.Module, int32, int32) int32

//go:linkname Fn10203 github.com/syumai/phpwasm2go/p144.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p151.Fn10211
func Fn10211(*base.Module, int32) int32

//go:linkname Fn10271 github.com/syumai/phpwasm2go/p140.Fn10271
func Fn10271(*base.Module, int32, int32)

//go:linkname Fn10276 github.com/syumai/phpwasm2go/p151.Fn10276
func Fn10276(*base.Module, int32, int32, int32) int32

//go:linkname Fn10277 github.com/syumai/phpwasm2go/p134.Fn10277
func Fn10277(*base.Module, int32, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p138.Fn11437
func Fn11437(*base.Module, int32) int32

//go:linkname Fn11453 github.com/syumai/phpwasm2go/p102.Fn11453
func Fn11453(*base.Module, int32, int32, int32)

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p108.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11481 github.com/syumai/phpwasm2go/p104.Fn11481
func Fn11481(*base.Module, int32, int32, int32) int32

//go:linkname Fn11484 github.com/syumai/phpwasm2go/p97.Fn11484
func Fn11484(*base.Module, int32, int32, int32) int32

//go:linkname Fn11493 github.com/syumai/phpwasm2go/p94.Fn11493
func Fn11493(*base.Module, int32, int32) int32

//go:linkname Fn11707 github.com/syumai/phpwasm2go/p141.Fn11707
func Fn11707(*base.Module, int32, int32) int32

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p145.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11859 github.com/syumai/phpwasm2go/p116.Fn11859
func Fn11859(*base.Module, int32) int32

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12196 github.com/syumai/phpwasm2go/p107.Fn12196
func Fn12196(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn12218 github.com/syumai/phpwasm2go/p127.Fn12218
func Fn12218(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12223 github.com/syumai/phpwasm2go/p119.Fn12223
func Fn12223(*base.Module, int32, int32) int32

//go:linkname Fn12619 github.com/syumai/phpwasm2go/p147.Fn12619
func Fn12619(*base.Module, int32, int32) int32

//go:linkname Fn13167 github.com/syumai/phpwasm2go/p99.Fn13167
func Fn13167(*base.Module, int32, int32)

//go:linkname Fn13170 github.com/syumai/phpwasm2go/p149.Fn13170
func Fn13170(*base.Module, int32)

//go:linkname Fn13172 github.com/syumai/phpwasm2go/p120.Fn13172
func Fn13172(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13174 github.com/syumai/phpwasm2go/p128.Fn13174
func Fn13174(*base.Module, int32)

//go:linkname Fn13176 github.com/syumai/phpwasm2go/p128.Fn13176
func Fn13176(*base.Module, int32, int32)

//go:linkname Fn13177 github.com/syumai/phpwasm2go/p89.Fn13177
func Fn13177(*base.Module, int32, int32)

//go:linkname Fn13178 github.com/syumai/phpwasm2go/p127.Fn13178
func Fn13178(*base.Module, int32, int32) float64

//go:linkname Fn13183 github.com/syumai/phpwasm2go/p111.Fn13183
func Fn13183(*base.Module, int32, int32, int32) int32

//go:linkname Fn13184 github.com/syumai/phpwasm2go/p116.Fn13184
func Fn13184(*base.Module, int32, int32) int32

//go:linkname Fn13185 github.com/syumai/phpwasm2go/p92.Fn13185
func Fn13185(*base.Module, int32, int32) int32

//go:linkname Fn13187 github.com/syumai/phpwasm2go/p127.Fn13187
func Fn13187(*base.Module, int32) int32

//go:linkname Fn13189 github.com/syumai/phpwasm2go/p131.Fn13189
func Fn13189(*base.Module, int32, int32, int32) int32

//go:linkname Fn13191 github.com/syumai/phpwasm2go/p131.Fn13191
func Fn13191(*base.Module, int32) int32

//go:linkname Fn13198 github.com/syumai/phpwasm2go/p79.Fn13198
func Fn13198(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13199 github.com/syumai/phpwasm2go/p122.Fn13199
func Fn13199(*base.Module, int32, int32, float64, int32) int32

//go:linkname Fn13200 github.com/syumai/phpwasm2go/p130.Fn13200
func Fn13200(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13201 github.com/syumai/phpwasm2go/p88.Fn13201
func Fn13201(*base.Module, int32, int32, int32) int32

//go:linkname Fn13204 github.com/syumai/phpwasm2go/p85.Fn13204
func Fn13204(*base.Module, int32, int32)

//go:linkname Fn13205 github.com/syumai/phpwasm2go/p60.Fn13205
func Fn13205(*base.Module, int32, int32, int32) int32

//go:linkname Fn13208 github.com/syumai/phpwasm2go/p102.Fn13208
func Fn13208(*base.Module, int32, int32) int32

//go:linkname Fn13209 github.com/syumai/phpwasm2go/p105.Fn13209
func Fn13209(*base.Module, int32, int32)

//go:linkname Fn13222 github.com/syumai/phpwasm2go/p150.Fn13222
func Fn13222(*base.Module, int32)

//go:linkname Fn13223 github.com/syumai/phpwasm2go/p111.Fn13223
func Fn13223(*base.Module, int32, int32) int32

//go:linkname Fn13236 github.com/syumai/phpwasm2go/p134.Fn13236
func Fn13236(*base.Module, int32, int32) int32

//go:linkname Fn13243 github.com/syumai/phpwasm2go/p144.Fn13243
func Fn13243(*base.Module, int32, int32) int32

//go:linkname Fn13276 github.com/syumai/phpwasm2go/p136.Fn13276
func Fn13276(*base.Module, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21957 github.com/syumai/phpwasm2go/p146.Fn21957
func Fn21957(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21977 github.com/syumai/phpwasm2go/p123.Fn21977
func Fn21977(*base.Module, int32, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23025 github.com/syumai/phpwasm2go/p151.Fn23025
func Fn23025(*base.Module, int32, int32) int32

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn26087 github.com/syumai/phpwasm2go/p151.Fn26087
func Fn26087(*base.Module, int32, int64, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p146.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26277 github.com/syumai/phpwasm2go/p120.Fn26277
func Fn26277(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
