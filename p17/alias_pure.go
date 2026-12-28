//go:build !arm64 && !amd64

package p17

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn70 github.com/syumai/phpwasm2go/p118.Fn70
func Fn70(*base.Module, int32, int32, int32, int32)

//go:linkname Fn73 github.com/syumai/phpwasm2go/p125.Fn73
func Fn73(*base.Module, int32, int32, int32) int32

//go:linkname Fn81 github.com/syumai/phpwasm2go/p145.Fn81
func Fn81(*base.Module, int32) int32

//go:linkname Fn82 github.com/syumai/phpwasm2go/p147.Fn82
func Fn82(*base.Module, int32, int32) int32

//go:linkname Fn497 github.com/syumai/phpwasm2go/p146.Fn497
func Fn497(*base.Module, int32, int32) int32

//go:linkname Fn705 github.com/syumai/phpwasm2go/p144.Fn705
func Fn705(*base.Module, int32, int32) int32

//go:linkname Fn1402 github.com/syumai/phpwasm2go/p142.Fn1402
func Fn1402(*base.Module, int32, int32, int32) int32

//go:linkname Fn1405 github.com/syumai/phpwasm2go/p151.Fn1405
func Fn1405(*base.Module, int32, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9521 github.com/syumai/phpwasm2go/p11.Fn9521
func Fn9521(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9546 github.com/syumai/phpwasm2go/p139.Fn9546
func Fn9546(*base.Module) int32

//go:linkname Fn9548 github.com/syumai/phpwasm2go/p139.Fn9548
func Fn9548(*base.Module) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p143.Fn9579
func Fn9579(*base.Module, int32, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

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

//go:linkname Fn9955 github.com/syumai/phpwasm2go/p141.Fn9955
func Fn9955(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10176 github.com/syumai/phpwasm2go/p144.Fn10176
func Fn10176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10203 github.com/syumai/phpwasm2go/p144.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10206 github.com/syumai/phpwasm2go/p131.Fn10206
func Fn10206(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p93.Fn11496
func Fn11496(*base.Module, int32)

//go:linkname Fn11506 github.com/syumai/phpwasm2go/p142.Fn11506
func Fn11506(*base.Module, int32, int32) int32

//go:linkname Fn11707 github.com/syumai/phpwasm2go/p141.Fn11707
func Fn11707(*base.Module, int32, int32) int32

//go:linkname Fn11802 github.com/syumai/phpwasm2go/p150.Fn11802
func Fn11802(*base.Module, int32, int32) int32

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p145.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11866 github.com/syumai/phpwasm2go/p124.Fn11866
func Fn11866(*base.Module, int32) int32

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12108 github.com/syumai/phpwasm2go/p135.Fn12108
func Fn12108(*base.Module, int32, int32, int32)

//go:linkname Fn12110 github.com/syumai/phpwasm2go/p151.Fn12110
func Fn12110(*base.Module, int32, int32)

//go:linkname Fn13878 github.com/syumai/phpwasm2go/p59.Fn13878
func Fn13878(*base.Module, int32, int32, int32) int32

//go:linkname Fn13894 github.com/syumai/phpwasm2go/p126.Fn13894
func Fn13894(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn22893 github.com/syumai/phpwasm2go/p145.Fn22893
func Fn22893(*base.Module, int32, int32, int32) int32

//go:linkname Fn22897 github.com/syumai/phpwasm2go/p104.Fn22897
func Fn22897(*base.Module, int32, int32) int32

//go:linkname Fn22902 github.com/syumai/phpwasm2go/p146.Fn22902
func Fn22902(*base.Module, int32)

//go:linkname Fn22909 github.com/syumai/phpwasm2go/p109.Fn22909
func Fn22909(*base.Module, int32) int32

//go:linkname Fn22917 github.com/syumai/phpwasm2go/p135.Fn22917
func Fn22917(*base.Module, int32, int32) int32

//go:linkname Fn22939 github.com/syumai/phpwasm2go/p110.Fn22939
func Fn22939(*base.Module, int32, int32) int32

//go:linkname Fn22947 github.com/syumai/phpwasm2go/p133.Fn22947
func Fn22947(*base.Module, int32) int32

//go:linkname Fn22991 github.com/syumai/phpwasm2go/p133.Fn22991
func Fn22991(*base.Module, int32) int32

//go:linkname Fn22995 github.com/syumai/phpwasm2go/p125.Fn22995
func Fn22995(*base.Module, int32, int32, int32) int32

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23287 github.com/syumai/phpwasm2go/p52.Fn23287
func Fn23287(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23370 github.com/syumai/phpwasm2go/p146.Fn23370
func Fn23370(*base.Module, int32)

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)
