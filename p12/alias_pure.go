//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3818 github.com/syumai/phpwasm2go/p151.Fn3818
func Fn3818(*base.Module, int32, int32, int32) int32

//go:linkname Fn3839 github.com/syumai/phpwasm2go/p148.Fn3839
func Fn3839(*base.Module, int32, int32) int32

//go:linkname Fn3861 github.com/syumai/phpwasm2go/p148.Fn3861
func Fn3861(*base.Module, int32, int32)

//go:linkname Fn3864 github.com/syumai/phpwasm2go/p114.Fn3864
func Fn3864(*base.Module, int32, int32) int32

//go:linkname Fn3865 github.com/syumai/phpwasm2go/p119.Fn3865
func Fn3865(*base.Module, int32, int32) int32

//go:linkname Fn3866 github.com/syumai/phpwasm2go/p137.Fn3866
func Fn3866(*base.Module, int32)

//go:linkname Fn9525 github.com/syumai/phpwasm2go/p11.Fn9525
func Fn9525(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9587 github.com/syumai/phpwasm2go/p149.Fn9587
func Fn9587(*base.Module, int32) int32

//go:linkname Fn9708 github.com/syumai/phpwasm2go/p150.Fn9708
func Fn9708(*base.Module, int32, int32, int32) int32

//go:linkname Fn9710 github.com/syumai/phpwasm2go/p145.Fn9710
func Fn9710(*base.Module, int32, int32, int32)

//go:linkname Fn9712 github.com/syumai/phpwasm2go/p152.Fn9712
func Fn9712(*base.Module, int32) int32

//go:linkname Fn9720 github.com/syumai/phpwasm2go/p61.Fn9720
func Fn9720(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p101.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9820 github.com/syumai/phpwasm2go/p115.Fn9820
func Fn9820(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10121 github.com/syumai/phpwasm2go/p146.Fn10121
func Fn10121(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10123 github.com/syumai/phpwasm2go/p151.Fn10123
func Fn10123(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11434 github.com/syumai/phpwasm2go/p111.Fn11434
func Fn11434(*base.Module, int32, int32, int32) int32

//go:linkname Fn11609 github.com/syumai/phpwasm2go/p110.Fn11609
func Fn11609(*base.Module, int32, int32, int32)

//go:linkname Fn12323 github.com/syumai/phpwasm2go/p149.Fn12323
func Fn12323(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12344 github.com/syumai/phpwasm2go/p131.Fn12344
func Fn12344(*base.Module, int32, int32) int32

//go:linkname Fn12595 github.com/syumai/phpwasm2go/p111.Fn12595
func Fn12595(*base.Module, int32, int32, int32) int32

//go:linkname Fn12617 github.com/syumai/phpwasm2go/p138.Fn12617
func Fn12617(*base.Module, int32) int32

//go:linkname Fn12666 github.com/syumai/phpwasm2go/p10.Fn12666
func Fn12666(*base.Module, int32, int32) int32

//go:linkname Fn12667 github.com/syumai/phpwasm2go/p10.Fn12667
func Fn12667(*base.Module, int32) int32

//go:linkname Fn13294 github.com/syumai/phpwasm2go/p91.Fn13294
func Fn13294(*base.Module, int32) int32

//go:linkname Fn13295 github.com/syumai/phpwasm2go/p149.Fn13295
func Fn13295(*base.Module, int32) int32

//go:linkname Fn13304 github.com/syumai/phpwasm2go/p111.Fn13304
func Fn13304(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13313 github.com/syumai/phpwasm2go/p142.Fn13313
func Fn13313(*base.Module, int32, int32)

//go:linkname Fn13315 github.com/syumai/phpwasm2go/p150.Fn13315
func Fn13315(*base.Module, int32, int32)

//go:linkname Fn13317 github.com/syumai/phpwasm2go/p138.Fn13317
func Fn13317(*base.Module, int32, int32)

//go:linkname Fn13319 github.com/syumai/phpwasm2go/p149.Fn13319
func Fn13319(*base.Module, int32, int32)

//go:linkname Fn13322 github.com/syumai/phpwasm2go/p151.Fn13322
func Fn13322(*base.Module, int32, int32)

//go:linkname Fn13323 github.com/syumai/phpwasm2go/p146.Fn13323
func Fn13323(*base.Module, int32, int32)

//go:linkname Fn13334 github.com/syumai/phpwasm2go/p128.Fn13334
func Fn13334(*base.Module, int32, int32)

//go:linkname Fn13335 github.com/syumai/phpwasm2go/p150.Fn13335
func Fn13335(*base.Module, int32, int32, int32)

//go:linkname Fn13337 github.com/syumai/phpwasm2go/p148.Fn13337
func Fn13337(*base.Module, int32, int32, int32)

//go:linkname Fn13340 github.com/syumai/phpwasm2go/p129.Fn13340
func Fn13340(*base.Module, int32) int32

//go:linkname Fn13341 github.com/syumai/phpwasm2go/p151.Fn13341
func Fn13341(*base.Module, int32, int32)

//go:linkname Fn13342 github.com/syumai/phpwasm2go/p123.Fn13342
func Fn13342(*base.Module, int32, int32, int32) int32

//go:linkname Fn13343 github.com/syumai/phpwasm2go/p93.Fn13343
func Fn13343(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13345 github.com/syumai/phpwasm2go/p82.Fn13345
func Fn13345(*base.Module, int32, int32, int32)

//go:linkname Fn13346 github.com/syumai/phpwasm2go/p54.Fn13346
func Fn13346(*base.Module, int32, int32, int32)

//go:linkname Fn13352 github.com/syumai/phpwasm2go/p100.Fn13352
func Fn13352(*base.Module, int32, int32, int32)

//go:linkname Fn13353 github.com/syumai/phpwasm2go/p120.Fn13353
func Fn13353(*base.Module, int32)

//go:linkname Fn13354 github.com/syumai/phpwasm2go/p25.Fn13354
func Fn13354(*base.Module, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p147.Fn21878
func Fn21878(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p123.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p138.Fn21881
func Fn21881(*base.Module, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p123.Fn21981
func Fn21981(*base.Module, int32, int32) int32

//go:linkname Fn22780 github.com/syumai/phpwasm2go/p134.Fn22780
func Fn22780(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn22795 github.com/syumai/phpwasm2go/p148.Fn22795
func Fn22795(*base.Module, int32, int32)

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p103.Fn23004
func Fn23004(*base.Module, int32, int32, int32) int32

//go:linkname Fn23005 github.com/syumai/phpwasm2go/p147.Fn23005
func Fn23005(*base.Module, int32)

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p133.Fn23014
func Fn23014(*base.Module, int32, int32, int32) int32

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p122.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23019 github.com/syumai/phpwasm2go/p76.Fn23019
func Fn23019(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23028 github.com/syumai/phpwasm2go/p151.Fn23028
func Fn23028(*base.Module, int32, int32) int32

//go:linkname Fn23029 github.com/syumai/phpwasm2go/p151.Fn23029
func Fn23029(*base.Module, int32, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p137.Fn23030
func Fn23030(*base.Module, int32, int32) int32

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23139 github.com/syumai/phpwasm2go/p140.Fn23139
func Fn23139(*base.Module, int32)

//go:linkname Fn23152 github.com/syumai/phpwasm2go/p5.Fn23152
func Fn23152(*base.Module, int32, int32, int32) int32

//go:linkname Fn23156 github.com/syumai/phpwasm2go/p151.Fn23156
func Fn23156(*base.Module, int32, int32, int32) int32

//go:linkname Fn23158 github.com/syumai/phpwasm2go/p5.Fn23158
func Fn23158(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23162 github.com/syumai/phpwasm2go/p140.Fn23162
func Fn23162(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23164 github.com/syumai/phpwasm2go/p5.Fn23164
func Fn23164(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23166 github.com/syumai/phpwasm2go/p5.Fn23166
func Fn23166(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p146.Fn23372
func Fn23372(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23374 github.com/syumai/phpwasm2go/p146.Fn23374
func Fn23374(*base.Module, int32)

//go:linkname Fn24695 github.com/syumai/phpwasm2go/p89.Fn24695
func Fn24695(*base.Module, int32, int32) int32

//go:linkname Fn25267 github.com/syumai/phpwasm2go/p134.Fn25267
func Fn25267(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25268 github.com/syumai/phpwasm2go/p110.Fn25268
func Fn25268(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25269 github.com/syumai/phpwasm2go/p114.Fn25269
func Fn25269(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25270 github.com/syumai/phpwasm2go/p104.Fn25270
func Fn25270(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25271 github.com/syumai/phpwasm2go/p130.Fn25271
func Fn25271(*base.Module, int32) int32

//go:linkname Fn26063 github.com/syumai/phpwasm2go/p104.Fn26063
func Fn26063(*base.Module, int32, int32)

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p139.Fn26274
func Fn26274(*base.Module, int32, int32, int32) int32

//go:linkname Fn26290 github.com/syumai/phpwasm2go/p109.Fn26290
func Fn26290(*base.Module, int32, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)
