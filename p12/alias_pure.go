//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3814 github.com/syumai/phpwasm2go/p151.Fn3814
func Fn3814(*base.Module, int32, int32, int32) int32

//go:linkname Fn3835 github.com/syumai/phpwasm2go/p148.Fn3835
func Fn3835(*base.Module, int32, int32) int32

//go:linkname Fn3857 github.com/syumai/phpwasm2go/p148.Fn3857
func Fn3857(*base.Module, int32, int32)

//go:linkname Fn3860 github.com/syumai/phpwasm2go/p114.Fn3860
func Fn3860(*base.Module, int32, int32) int32

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p119.Fn3861
func Fn3861(*base.Module, int32, int32) int32

//go:linkname Fn3862 github.com/syumai/phpwasm2go/p137.Fn3862
func Fn3862(*base.Module, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p149.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9704 github.com/syumai/phpwasm2go/p150.Fn9704
func Fn9704(*base.Module, int32, int32, int32) int32

//go:linkname Fn9706 github.com/syumai/phpwasm2go/p145.Fn9706
func Fn9706(*base.Module, int32, int32, int32)

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p152.Fn9708
func Fn9708(*base.Module, int32) int32

//go:linkname Fn9716 github.com/syumai/phpwasm2go/p61.Fn9716
func Fn9716(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/phpwasm2go/p101.Fn9729
func Fn9729(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9816 github.com/syumai/phpwasm2go/p111.Fn9816
func Fn9816(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10117 github.com/syumai/phpwasm2go/p146.Fn10117
func Fn10117(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10119 github.com/syumai/phpwasm2go/p151.Fn10119
func Fn10119(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11605 github.com/syumai/phpwasm2go/p110.Fn11605
func Fn11605(*base.Module, int32, int32, int32)

//go:linkname Fn12319 github.com/syumai/phpwasm2go/p149.Fn12319
func Fn12319(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12340 github.com/syumai/phpwasm2go/p131.Fn12340
func Fn12340(*base.Module, int32, int32) int32

//go:linkname Fn12591 github.com/syumai/phpwasm2go/p111.Fn12591
func Fn12591(*base.Module, int32, int32, int32) int32

//go:linkname Fn12613 github.com/syumai/phpwasm2go/p138.Fn12613
func Fn12613(*base.Module, int32) int32

//go:linkname Fn12662 github.com/syumai/phpwasm2go/p10.Fn12662
func Fn12662(*base.Module, int32, int32) int32

//go:linkname Fn12663 github.com/syumai/phpwasm2go/p10.Fn12663
func Fn12663(*base.Module, int32) int32

//go:linkname Fn13290 github.com/syumai/phpwasm2go/p91.Fn13290
func Fn13290(*base.Module, int32) int32

//go:linkname Fn13291 github.com/syumai/phpwasm2go/p149.Fn13291
func Fn13291(*base.Module, int32) int32

//go:linkname Fn13300 github.com/syumai/phpwasm2go/p111.Fn13300
func Fn13300(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13309 github.com/syumai/phpwasm2go/p142.Fn13309
func Fn13309(*base.Module, int32, int32)

//go:linkname Fn13311 github.com/syumai/phpwasm2go/p150.Fn13311
func Fn13311(*base.Module, int32, int32)

//go:linkname Fn13313 github.com/syumai/phpwasm2go/p138.Fn13313
func Fn13313(*base.Module, int32, int32)

//go:linkname Fn13315 github.com/syumai/phpwasm2go/p149.Fn13315
func Fn13315(*base.Module, int32, int32)

//go:linkname Fn13318 github.com/syumai/phpwasm2go/p151.Fn13318
func Fn13318(*base.Module, int32, int32)

//go:linkname Fn13319 github.com/syumai/phpwasm2go/p146.Fn13319
func Fn13319(*base.Module, int32, int32)

//go:linkname Fn13330 github.com/syumai/phpwasm2go/p128.Fn13330
func Fn13330(*base.Module, int32, int32)

//go:linkname Fn13331 github.com/syumai/phpwasm2go/p150.Fn13331
func Fn13331(*base.Module, int32, int32, int32)

//go:linkname Fn13333 github.com/syumai/phpwasm2go/p148.Fn13333
func Fn13333(*base.Module, int32, int32, int32)

//go:linkname Fn13336 github.com/syumai/phpwasm2go/p129.Fn13336
func Fn13336(*base.Module, int32) int32

//go:linkname Fn13337 github.com/syumai/phpwasm2go/p151.Fn13337
func Fn13337(*base.Module, int32, int32)

//go:linkname Fn13338 github.com/syumai/phpwasm2go/p123.Fn13338
func Fn13338(*base.Module, int32, int32, int32) int32

//go:linkname Fn13339 github.com/syumai/phpwasm2go/p93.Fn13339
func Fn13339(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13341 github.com/syumai/phpwasm2go/p82.Fn13341
func Fn13341(*base.Module, int32, int32, int32)

//go:linkname Fn13342 github.com/syumai/phpwasm2go/p54.Fn13342
func Fn13342(*base.Module, int32, int32, int32)

//go:linkname Fn13348 github.com/syumai/phpwasm2go/p100.Fn13348
func Fn13348(*base.Module, int32, int32, int32)

//go:linkname Fn13349 github.com/syumai/phpwasm2go/p120.Fn13349
func Fn13349(*base.Module, int32)

//go:linkname Fn13350 github.com/syumai/phpwasm2go/p25.Fn13350
func Fn13350(*base.Module, int32)

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21874 github.com/syumai/phpwasm2go/p147.Fn21874
func Fn21874(*base.Module, int32, int32, int32) int32

//go:linkname Fn21875 github.com/syumai/phpwasm2go/p123.Fn21875
func Fn21875(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p138.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21977 github.com/syumai/phpwasm2go/p123.Fn21977
func Fn21977(*base.Module, int32, int32) int32

//go:linkname Fn22776 github.com/syumai/phpwasm2go/p134.Fn22776
func Fn22776(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22783 github.com/syumai/phpwasm2go/p126.Fn22783
func Fn22783(*base.Module, int32, int32) int32

//go:linkname Fn22791 github.com/syumai/phpwasm2go/p148.Fn22791
func Fn22791(*base.Module, int32, int32)

//go:linkname Fn23000 github.com/syumai/phpwasm2go/p103.Fn23000
func Fn23000(*base.Module, int32, int32, int32) int32

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p147.Fn23001
func Fn23001(*base.Module, int32)

//go:linkname Fn23010 github.com/syumai/phpwasm2go/p133.Fn23010
func Fn23010(*base.Module, int32, int32, int32) int32

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p122.Fn23011
func Fn23011(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p76.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23024 github.com/syumai/phpwasm2go/p151.Fn23024
func Fn23024(*base.Module, int32, int32) int32

//go:linkname Fn23025 github.com/syumai/phpwasm2go/p151.Fn23025
func Fn23025(*base.Module, int32, int32) int32

//go:linkname Fn23026 github.com/syumai/phpwasm2go/p137.Fn23026
func Fn23026(*base.Module, int32, int32) int32

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23135 github.com/syumai/phpwasm2go/p140.Fn23135
func Fn23135(*base.Module, int32)

//go:linkname Fn23148 github.com/syumai/phpwasm2go/p5.Fn23148
func Fn23148(*base.Module, int32, int32, int32) int32

//go:linkname Fn23152 github.com/syumai/phpwasm2go/p151.Fn23152
func Fn23152(*base.Module, int32, int32, int32) int32

//go:linkname Fn23154 github.com/syumai/phpwasm2go/p5.Fn23154
func Fn23154(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p140.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23160 github.com/syumai/phpwasm2go/p5.Fn23160
func Fn23160(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p5.Fn23162
func Fn23162(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23368 github.com/syumai/phpwasm2go/p146.Fn23368
func Fn23368(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23370 github.com/syumai/phpwasm2go/p146.Fn23370
func Fn23370(*base.Module, int32)

//go:linkname Fn24691 github.com/syumai/phpwasm2go/p89.Fn24691
func Fn24691(*base.Module, int32, int32) int32

//go:linkname Fn25263 github.com/syumai/phpwasm2go/p134.Fn25263
func Fn25263(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25264 github.com/syumai/phpwasm2go/p110.Fn25264
func Fn25264(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25265 github.com/syumai/phpwasm2go/p114.Fn25265
func Fn25265(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25266 github.com/syumai/phpwasm2go/p104.Fn25266
func Fn25266(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25267 github.com/syumai/phpwasm2go/p130.Fn25267
func Fn25267(*base.Module, int32) int32

//go:linkname Fn26059 github.com/syumai/phpwasm2go/p104.Fn26059
func Fn26059(*base.Module, int32, int32)

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p109.Fn26286
func Fn26286(*base.Module, int32, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
