//go:build !amd64 && (!arm64 || go1.27)

package p3

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn307 github.com/syumai/phpwasm2go/p32.Fn307
func Fn307(*base.Module, int32, int32) float64

//go:linkname Fn413 github.com/syumai/phpwasm2go/p143.Fn413
func Fn413(*base.Module, int32)

//go:linkname Fn433 github.com/syumai/phpwasm2go/p142.Fn433
func Fn433(*base.Module, int32, int32)

//go:linkname Fn435 github.com/syumai/phpwasm2go/p142.Fn435
func Fn435(*base.Module, int32) int32

//go:linkname Fn436 github.com/syumai/phpwasm2go/p143.Fn436
func Fn436(*base.Module, int32)

//go:linkname Fn524 github.com/syumai/phpwasm2go/p136.Fn524
func Fn524(*base.Module)

//go:linkname Fn526 github.com/syumai/phpwasm2go/p131.Fn526
func Fn526(*base.Module, int32, int32, int32) int32

//go:linkname Fn547 github.com/syumai/phpwasm2go/p137.Fn547
func Fn547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn552 github.com/syumai/phpwasm2go/p142.Fn552
func Fn552(*base.Module)

//go:linkname Fn597 github.com/syumai/phpwasm2go/p135.Fn597
func Fn597(*base.Module, int32) int32

//go:linkname Fn659 github.com/syumai/phpwasm2go/p103.Fn659
func Fn659(*base.Module, int32)

//go:linkname Fn675 github.com/syumai/phpwasm2go/p141.Fn675
func Fn675(*base.Module) int32

//go:linkname Fn676 github.com/syumai/phpwasm2go/p103.Fn676
func Fn676(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn678 github.com/syumai/phpwasm2go/p142.Fn678
func Fn678(*base.Module, int32)

//go:linkname Fn679 github.com/syumai/phpwasm2go/p139.Fn679
func Fn679(*base.Module, int32)

//go:linkname Fn680 github.com/syumai/phpwasm2go/p58.Fn680
func Fn680(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn681 github.com/syumai/phpwasm2go/p132.Fn681
func Fn681(*base.Module, int32) int32

//go:linkname Fn682 github.com/syumai/phpwasm2go/p124.Fn682
func Fn682(*base.Module, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p130.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn4519 github.com/syumai/phpwasm2go/p140.Fn4519
func Fn4519(*base.Module, int32, int32, int32)

//go:linkname Fn4701 github.com/syumai/phpwasm2go/p142.Fn4701
func Fn4701(*base.Module, int32)

//go:linkname Fn4758 github.com/syumai/phpwasm2go/p76.Fn4758
func Fn4758(*base.Module, int32, int32) int32

//go:linkname Fn4789 github.com/syumai/phpwasm2go/p108.Fn4789
func Fn4789(*base.Module, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/phpwasm2go/p117.Fn4986
func Fn4986(*base.Module, int32)

//go:linkname Fn5008 github.com/syumai/phpwasm2go/p131.Fn5008
func Fn5008(*base.Module) int32

//go:linkname Fn5034 github.com/syumai/phpwasm2go/p44.Fn5034
func Fn5034(*base.Module, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p91.Fn5039
func Fn5039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p136.Fn5040
func Fn5040(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p136.Fn5044
func Fn5044(*base.Module, int32, int32) int32

//go:linkname Fn24442 github.com/syumai/phpwasm2go/p137.Fn24442
func Fn24442(*base.Module, int32) int32

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p25.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32
