//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn268 github.com/syumai/phpwasm2go/p109.Fn268
func Fn268(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p119.Fn284
func Fn284(*base.Module, int32, int32, int32) int32

//go:linkname Fn286 github.com/syumai/phpwasm2go/p100.Fn286
func Fn286(*base.Module, int32, int32, int32)

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p142.Fn783
func Fn783(*base.Module, int32, int32, int32) int32

//go:linkname Fn785 github.com/syumai/phpwasm2go/p137.Fn785
func Fn785(*base.Module, int32, int32, int32)

//go:linkname Fn786 github.com/syumai/phpwasm2go/p143.Fn786
func Fn786(*base.Module, int32) int32

//go:linkname Fn787 github.com/syumai/phpwasm2go/p111.Fn787
func Fn787(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn794 github.com/syumai/phpwasm2go/p57.Fn794
func Fn794(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn807 github.com/syumai/phpwasm2go/p96.Fn807
func Fn807(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/phpwasm2go/p130.Fn4559
func Fn4559(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4594 github.com/syumai/phpwasm2go/p124.Fn4594
func Fn4594(*base.Module, int32, int32, int32) int32

//go:linkname Fn4628 github.com/syumai/phpwasm2go/p68.Fn4628
func Fn4628(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p142.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn6233 github.com/syumai/phpwasm2go/p139.Fn6233
func Fn6233(*base.Module, int32, int32)

//go:linkname Fn14684 github.com/syumai/phpwasm2go/p137.Fn14684
func Fn14684(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14686 github.com/syumai/phpwasm2go/p141.Fn14686
func Fn14686(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14912 github.com/syumai/phpwasm2go/p143.Fn14912
func Fn14912(*base.Module, int32, int32)

//go:linkname Fn14917 github.com/syumai/phpwasm2go/p118.Fn14917
func Fn14917(*base.Module, int32, int32) int32

//go:linkname Fn14927 github.com/syumai/phpwasm2go/p133.Fn14927
func Fn14927(*base.Module, int32, int32) int32

//go:linkname Fn14957 github.com/syumai/phpwasm2go/p140.Fn14957
func Fn14957(*base.Module, int32, int32, int32) int32

//go:linkname Fn14968 github.com/syumai/phpwasm2go/p130.Fn14968
func Fn14968(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15496 github.com/syumai/phpwasm2go/p141.Fn15496
func Fn15496(*base.Module, int32, int32) int32

//go:linkname Fn15497 github.com/syumai/phpwasm2go/p100.Fn15497
func Fn15497(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15498 github.com/syumai/phpwasm2go/p83.Fn15498
func Fn15498(*base.Module, int32, int32, int32)

//go:linkname Fn15499 github.com/syumai/phpwasm2go/p83.Fn15499
func Fn15499(*base.Module, int32, int32, int32)

//go:linkname Fn15500 github.com/syumai/phpwasm2go/p90.Fn15500
func Fn15500(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15501 github.com/syumai/phpwasm2go/p54.Fn15501
func Fn15501(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15502 github.com/syumai/phpwasm2go/p83.Fn15502
func Fn15502(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15506 github.com/syumai/phpwasm2go/p124.Fn15506
func Fn15506(*base.Module, int32, int32, int32) int32

//go:linkname Fn15507 github.com/syumai/phpwasm2go/p44.Fn15507
func Fn15507(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15510 github.com/syumai/phpwasm2go/p134.Fn15510
func Fn15510(*base.Module, int32, int32) int32

//go:linkname Fn15511 github.com/syumai/phpwasm2go/p132.Fn15511
func Fn15511(*base.Module, int32, int32, int32) int32

//go:linkname Fn24569 github.com/syumai/phpwasm2go/p62.Fn24569
func Fn24569(*base.Module, int32)

//go:linkname Fn24694 github.com/syumai/phpwasm2go/p138.Fn24694
func Fn24694(*base.Module, int32, int32, int32)
