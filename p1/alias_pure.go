//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn982 github.com/syumai/phpwasm2go/p143.Fn982
func Fn982(*base.Module, int64, int64, int64) int64

//go:linkname Fn986 github.com/syumai/phpwasm2go/p140.Fn986
func Fn986(*base.Module, int64, int64) int64

//go:linkname Fn997 github.com/syumai/phpwasm2go/p143.Fn997
func Fn997(*base.Module) int32

//go:linkname Fn1007 github.com/syumai/phpwasm2go/p134.Fn1007
func Fn1007(*base.Module, int32)

//go:linkname Fn1012 github.com/syumai/phpwasm2go/p133.Fn1012
func Fn1012(*base.Module, int32, int32) int32

//go:linkname Fn1015 github.com/syumai/phpwasm2go/p140.Fn1015
func Fn1015(*base.Module, int32) int32

//go:linkname Fn1053 github.com/syumai/phpwasm2go/p74.Fn1053
func Fn1053(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1057 github.com/syumai/phpwasm2go/p132.Fn1057
func Fn1057(*base.Module, int32, int32, int32)

//go:linkname Fn1058 github.com/syumai/phpwasm2go/p131.Fn1058
func Fn1058(*base.Module, int32, int32, int32)

//go:linkname Fn1059 github.com/syumai/phpwasm2go/p139.Fn1059
func Fn1059(*base.Module, int32) int32

//go:linkname Fn1060 github.com/syumai/phpwasm2go/p143.Fn1060
func Fn1060(*base.Module, int32, int32) int64

//go:linkname Fn1061 github.com/syumai/phpwasm2go/p129.Fn1061
func Fn1061(*base.Module, int32, int32, int32) int64

//go:linkname Fn1062 github.com/syumai/phpwasm2go/p111.Fn1062
func Fn1062(*base.Module, int32, int32, int32) int64

//go:linkname Fn1063 github.com/syumai/phpwasm2go/p125.Fn1063
func Fn1063(*base.Module, int32, int32) int64

//go:linkname Fn1065 github.com/syumai/phpwasm2go/p106.Fn1065
func Fn1065(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1066 github.com/syumai/phpwasm2go/p127.Fn1066
func Fn1066(*base.Module, int32) int64

//go:linkname Fn1069 github.com/syumai/phpwasm2go/p132.Fn1069
func Fn1069(*base.Module, int32) int32

//go:linkname Fn1070 github.com/syumai/phpwasm2go/p131.Fn1070
func Fn1070(*base.Module, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn24475 github.com/syumai/phpwasm2go/p69.Fn24475
func Fn24475(*base.Module, float64, float64) float64

//go:linkname Fn24542 github.com/syumai/phpwasm2go/p30.Fn24542
func Fn24542(*base.Module, int32, int32, int32) int32
