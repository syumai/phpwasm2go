//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn2330 github.com/syumai/phpwasm2go/p147.Fn2330
func Fn2330(*base.Module, int32, int32, int32) int32

//go:linkname Fn2367 github.com/syumai/phpwasm2go/p150.Fn2367
func Fn2367(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2372 github.com/syumai/phpwasm2go/p86.Fn2372
func Fn2372(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7613 github.com/syumai/phpwasm2go/p114.Fn7613
func Fn7613(*base.Module, int32, int32) int32

//go:linkname Fn7908 github.com/syumai/phpwasm2go/p110.Fn7908
func Fn7908(*base.Module, int32, int32) int32

//go:linkname Fn7911 github.com/syumai/phpwasm2go/p147.Fn7911
func Fn7911(*base.Module, int32) int32

//go:linkname Fn7912 github.com/syumai/phpwasm2go/p126.Fn7912
func Fn7912(*base.Module, int32, int32, int32)

//go:linkname Fn7913 github.com/syumai/phpwasm2go/p70.Fn7913
func Fn7913(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7915 github.com/syumai/phpwasm2go/p147.Fn7915
func Fn7915(*base.Module, int32) int32

//go:linkname Fn7916 github.com/syumai/phpwasm2go/p147.Fn7916
func Fn7916(*base.Module, int32) int32

//go:linkname Fn8096 github.com/syumai/phpwasm2go/p55.Fn8096
func Fn8096(*base.Module, int32, int32, int32) int32

//go:linkname Fn8210 github.com/syumai/phpwasm2go/p119.Fn8210
func Fn8210(*base.Module, int32, int32) int32

//go:linkname Fn8443 github.com/syumai/phpwasm2go/p28.Fn8443
func Fn8443(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8452 github.com/syumai/phpwasm2go/p100.Fn8452
func Fn8452(*base.Module, int32, int32, int32)

//go:linkname Fn8455 github.com/syumai/phpwasm2go/p96.Fn8455
func Fn8455(*base.Module, int32, int32, int32)

//go:linkname Fn8474 github.com/syumai/phpwasm2go/p148.Fn8474
func Fn8474(*base.Module, int32) int32

//go:linkname Fn8476 github.com/syumai/phpwasm2go/p110.Fn8476
func Fn8476(*base.Module, int32, int32, int32) int32

//go:linkname Fn8477 github.com/syumai/phpwasm2go/p110.Fn8477
func Fn8477(*base.Module, int32)

//go:linkname Fn9304 github.com/syumai/phpwasm2go/p150.Fn9304
func Fn9304(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9345 github.com/syumai/phpwasm2go/p149.Fn9345
func Fn9345(*base.Module, int32)

//go:linkname Fn9348 github.com/syumai/phpwasm2go/p147.Fn9348
func Fn9348(*base.Module, int32, int32)

//go:linkname Fn9412 github.com/syumai/phpwasm2go/p146.Fn9412
func Fn9412(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9414 github.com/syumai/phpwasm2go/p120.Fn9414
func Fn9414(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9428 github.com/syumai/phpwasm2go/p85.Fn9428
func Fn9428(*base.Module, int32, int32) int32

//go:linkname Fn9433 github.com/syumai/phpwasm2go/p149.Fn9433
func Fn9433(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9436 github.com/syumai/phpwasm2go/p146.Fn9436
func Fn9436(*base.Module, int32) int32

//go:linkname Fn9437 github.com/syumai/phpwasm2go/p140.Fn9437
func Fn9437(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9438 github.com/syumai/phpwasm2go/p144.Fn9438
func Fn9438(*base.Module, int32, int32, int32) int32

//go:linkname Fn9443 github.com/syumai/phpwasm2go/p66.Fn9443
func Fn9443(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9468 github.com/syumai/phpwasm2go/p77.Fn9468
func Fn9468(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9469 github.com/syumai/phpwasm2go/p146.Fn9469
func Fn9469(*base.Module, int32, int32)

//go:linkname Fn9472 github.com/syumai/phpwasm2go/p149.Fn9472
func Fn9472(*base.Module, int32, int32, int32) int32

//go:linkname Fn9473 github.com/syumai/phpwasm2go/p125.Fn9473
func Fn9473(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9474 github.com/syumai/phpwasm2go/p136.Fn9474
func Fn9474(*base.Module, int32)

//go:linkname Fn9480 github.com/syumai/phpwasm2go/p46.Fn9480
func Fn9480(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9481 github.com/syumai/phpwasm2go/p144.Fn9481
func Fn9481(*base.Module, int32, int32, int32) int32

//go:linkname Fn9482 github.com/syumai/phpwasm2go/p144.Fn9482
func Fn9482(*base.Module, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9558 github.com/syumai/phpwasm2go/p138.Fn9558
func Fn9558(*base.Module) int32

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9584 github.com/syumai/phpwasm2go/p144.Fn9584
func Fn9584(*base.Module, int32, int32) int32

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p125.Fn9708
func Fn9708(*base.Module, int32, int32) int32

//go:linkname Fn10193 github.com/syumai/phpwasm2go/p147.Fn10193
func Fn10193(*base.Module, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/syumai/phpwasm2go/p147.Fn11437
func Fn11437(*base.Module) int32

//go:linkname Fn11485 github.com/syumai/phpwasm2go/p97.Fn11485
func Fn11485(*base.Module, int32, int32) int32

//go:linkname Fn11856 github.com/syumai/phpwasm2go/p102.Fn11856
func Fn11856(*base.Module, int32, int32) int32

//go:linkname Fn11868 github.com/syumai/phpwasm2go/p127.Fn11868
func Fn11868(*base.Module, int32) float64

//go:linkname Fn11883 github.com/syumai/phpwasm2go/p134.Fn11883
func Fn11883(*base.Module, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11968 github.com/syumai/phpwasm2go/p149.Fn11968
func Fn11968(*base.Module, int32, int32, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12088 github.com/syumai/phpwasm2go/p103.Fn12088
func Fn12088(*base.Module, int32, int32, int32) int32

//go:linkname Fn12115 github.com/syumai/phpwasm2go/p151.Fn12115
func Fn12115(*base.Module, int32, int32)

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p47.Fn20720
func Fn20720(*base.Module, int32, int32, int32) int32

//go:linkname Fn20721 github.com/syumai/phpwasm2go/p147.Fn20721
func Fn20721(*base.Module, int32, int32, int32) int32

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p151.Fn20723
func Fn20723(*base.Module, int32, int32)

//go:linkname Fn20726 github.com/syumai/phpwasm2go/p132.Fn20726
func Fn20726(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20727 github.com/syumai/phpwasm2go/p77.Fn20727
func Fn20727(*base.Module, int32, int32, int32) int32

//go:linkname Fn20749 github.com/syumai/phpwasm2go/p112.Fn20749
func Fn20749(*base.Module, int32, int32) int32

//go:linkname Fn20751 github.com/syumai/phpwasm2go/p141.Fn20751
func Fn20751(*base.Module, int32)

//go:linkname Fn21456 github.com/syumai/phpwasm2go/p63.Fn21456
func Fn21456(*base.Module, int32) int32

//go:linkname Fn21473 github.com/syumai/phpwasm2go/p102.Fn21473
func Fn21473(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21474 github.com/syumai/phpwasm2go/p31.Fn21474
func Fn21474(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p147.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p151.Fn21969
func Fn21969(*base.Module, int32) int32

//go:linkname Fn22467 github.com/syumai/phpwasm2go/p107.Fn22467
func Fn22467(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22468 github.com/syumai/phpwasm2go/p126.Fn22468
func Fn22468(*base.Module, int32, int32) int32

//go:linkname Fn22740 github.com/syumai/phpwasm2go/p137.Fn22740
func Fn22740(*base.Module, int32, int32) int32

//go:linkname Fn23032 github.com/syumai/phpwasm2go/p144.Fn23032
func Fn23032(*base.Module, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p144.Fn23056
func Fn23056(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p145.Fn23057
func Fn23057(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn24829 github.com/syumai/phpwasm2go/p120.Fn24829
func Fn24829(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26068 github.com/syumai/phpwasm2go/p107.Fn26068
func Fn26068(*base.Module, int32, int32) int64

//go:linkname Fn26138 github.com/syumai/phpwasm2go/p134.Fn26138
func Fn26138(*base.Module, int32) int32

//go:linkname Fn26168 github.com/syumai/phpwasm2go/p151.Fn26168
func Fn26168(*base.Module, int32) int32

//go:linkname Fn26194 github.com/syumai/phpwasm2go/p91.Fn26194
func Fn26194(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26269 github.com/syumai/phpwasm2go/p151.Fn26269
func Fn26269(*base.Module, int32, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p151.Fn26271
func Fn26271(*base.Module, int32, int32)

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p149.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p135.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26288 github.com/syumai/phpwasm2go/p143.Fn26288
func Fn26288(*base.Module, int32, int32, int32) int32

//go:linkname Fn26289 github.com/syumai/phpwasm2go/p109.Fn26289
func Fn26289(*base.Module, int32, int32, int32) int32

//go:linkname Fn26295 github.com/syumai/phpwasm2go/p72.Fn26295
func Fn26295(*base.Module, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26305 github.com/syumai/phpwasm2go/p74.Fn26305
func Fn26305(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26309 github.com/syumai/phpwasm2go/p57.Fn26309
func Fn26309(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26313 github.com/syumai/phpwasm2go/p71.Fn26313
func Fn26313(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn26316 github.com/syumai/phpwasm2go/p146.Fn26316
func Fn26316(*base.Module, int32, int64, int64, int32)
