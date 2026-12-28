//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn980 github.com/syumai/phpwasm2go/p138.Fn980
func Fn980(*base.Module, int64, int64, int64) int64

//go:linkname Fn984 github.com/syumai/phpwasm2go/p136.Fn984
func Fn984(*base.Module, int64, int64) int64

//go:linkname Fn995 github.com/syumai/phpwasm2go/p138.Fn995
func Fn995(*base.Module) int32

//go:linkname Fn1005 github.com/syumai/phpwasm2go/p130.Fn1005
func Fn1005(*base.Module, int32)

//go:linkname Fn1010 github.com/syumai/phpwasm2go/p129.Fn1010
func Fn1010(*base.Module, int32, int32) int32

//go:linkname Fn1013 github.com/syumai/phpwasm2go/p136.Fn1013
func Fn1013(*base.Module, int32) int32

//go:linkname Fn1051 github.com/syumai/phpwasm2go/p91.Fn1051
func Fn1051(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1055 github.com/syumai/phpwasm2go/p127.Fn1055
func Fn1055(*base.Module, int32, int32, int32)

//go:linkname Fn1056 github.com/syumai/phpwasm2go/p127.Fn1056
func Fn1056(*base.Module, int32, int32, int32)

//go:linkname Fn1057 github.com/syumai/phpwasm2go/p135.Fn1057
func Fn1057(*base.Module, int32) int32

//go:linkname Fn1058 github.com/syumai/phpwasm2go/p138.Fn1058
func Fn1058(*base.Module, int32, int32) int64

//go:linkname Fn1059 github.com/syumai/phpwasm2go/p125.Fn1059
func Fn1059(*base.Module, int32, int32, int32) int64

//go:linkname Fn1060 github.com/syumai/phpwasm2go/p108.Fn1060
func Fn1060(*base.Module, int32, int32, int32) int64

//go:linkname Fn1061 github.com/syumai/phpwasm2go/p121.Fn1061
func Fn1061(*base.Module, int32, int32) int64

//go:linkname Fn1063 github.com/syumai/phpwasm2go/p102.Fn1063
func Fn1063(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1064 github.com/syumai/phpwasm2go/p123.Fn1064
func Fn1064(*base.Module, int32) int64

//go:linkname Fn1067 github.com/syumai/phpwasm2go/p128.Fn1067
func Fn1067(*base.Module, int32) int32

//go:linkname Fn1068 github.com/syumai/phpwasm2go/p127.Fn1068
func Fn1068(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5004 github.com/syumai/phpwasm2go/p127.Fn5004
func Fn5004(*base.Module) int32

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn23636 github.com/syumai/phpwasm2go/p67.Fn23636
func Fn23636(*base.Module, float64, float64) float64

//go:linkname Fn23699 github.com/syumai/phpwasm2go/p110.Fn23699
func Fn23699(*base.Module, int32, int32, int32) int32
