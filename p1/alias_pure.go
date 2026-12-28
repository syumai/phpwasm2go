//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn980 github.com/syumai/phpwasm2go/p143.Fn980
func Fn980(*base.Module, int64, int64, int64) int64

//go:linkname Fn984 github.com/syumai/phpwasm2go/p140.Fn984
func Fn984(*base.Module, int64, int64) int64

//go:linkname Fn995 github.com/syumai/phpwasm2go/p143.Fn995
func Fn995(*base.Module) int32

//go:linkname Fn1005 github.com/syumai/phpwasm2go/p134.Fn1005
func Fn1005(*base.Module, int32)

//go:linkname Fn1010 github.com/syumai/phpwasm2go/p133.Fn1010
func Fn1010(*base.Module, int32, int32) int32

//go:linkname Fn1013 github.com/syumai/phpwasm2go/p140.Fn1013
func Fn1013(*base.Module, int32) int32

//go:linkname Fn1051 github.com/syumai/phpwasm2go/p93.Fn1051
func Fn1051(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1055 github.com/syumai/phpwasm2go/p132.Fn1055
func Fn1055(*base.Module, int32, int32, int32)

//go:linkname Fn1056 github.com/syumai/phpwasm2go/p131.Fn1056
func Fn1056(*base.Module, int32, int32, int32)

//go:linkname Fn1057 github.com/syumai/phpwasm2go/p139.Fn1057
func Fn1057(*base.Module, int32) int32

//go:linkname Fn1058 github.com/syumai/phpwasm2go/p143.Fn1058
func Fn1058(*base.Module, int32, int32) int64

//go:linkname Fn1059 github.com/syumai/phpwasm2go/p129.Fn1059
func Fn1059(*base.Module, int32, int32, int32) int64

//go:linkname Fn1060 github.com/syumai/phpwasm2go/p111.Fn1060
func Fn1060(*base.Module, int32, int32, int32) int64

//go:linkname Fn1061 github.com/syumai/phpwasm2go/p125.Fn1061
func Fn1061(*base.Module, int32, int32) int64

//go:linkname Fn1063 github.com/syumai/phpwasm2go/p106.Fn1063
func Fn1063(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1064 github.com/syumai/phpwasm2go/p127.Fn1064
func Fn1064(*base.Module, int32) int64

//go:linkname Fn1067 github.com/syumai/phpwasm2go/p132.Fn1067
func Fn1067(*base.Module, int32) int32

//go:linkname Fn1068 github.com/syumai/phpwasm2go/p131.Fn1068
func Fn1068(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p131.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5032 github.com/syumai/phpwasm2go/p44.Fn5032
func Fn5032(*base.Module, int32) int32

//go:linkname Fn24472 github.com/syumai/phpwasm2go/p69.Fn24472
func Fn24472(*base.Module, float64, float64) float64

//go:linkname Fn24539 github.com/syumai/phpwasm2go/p30.Fn24539
func Fn24539(*base.Module, int32, int32, int32) int32
