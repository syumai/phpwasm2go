//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8268 github.com/syumai/phpwasm2go/p102.Fn8268
func Fn8268(*base.Module, int32, int32) int32

//go:linkname Fn8280 github.com/syumai/phpwasm2go/p105.Fn8280
func Fn8280(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8285 github.com/syumai/phpwasm2go/p151.Fn8285
func Fn8285(*base.Module, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9741 github.com/syumai/phpwasm2go/p145.Fn9741
func Fn9741(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11496 github.com/syumai/phpwasm2go/p93.Fn11496
func Fn11496(*base.Module, int32)

//go:linkname Fn11802 github.com/syumai/phpwasm2go/p150.Fn11802
func Fn11802(*base.Module, int32, int32) int32

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11964 github.com/syumai/phpwasm2go/p128.Fn11964
func Fn11964(*base.Module, int32, float64, int32, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21866 github.com/syumai/phpwasm2go/p141.Fn21866
func Fn21866(*base.Module, int32, int32)

//go:linkname Fn21874 github.com/syumai/phpwasm2go/p147.Fn21874
func Fn21874(*base.Module, int32, int32, int32) int32

//go:linkname Fn21875 github.com/syumai/phpwasm2go/p123.Fn21875
func Fn21875(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p138.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p144.Fn21878
func Fn21878(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p139.Fn21880
func Fn21880(*base.Module, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21931 github.com/syumai/phpwasm2go/p151.Fn21931
func Fn21931(*base.Module, int32) int32

//go:linkname Fn21938 github.com/syumai/phpwasm2go/p149.Fn21938
func Fn21938(*base.Module, int32) int32

//go:linkname Fn21940 github.com/syumai/phpwasm2go/p148.Fn21940
func Fn21940(*base.Module, int32) int32

//go:linkname Fn21942 github.com/syumai/phpwasm2go/p146.Fn21942
func Fn21942(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p151.Fn21966
func Fn21966(*base.Module, int32) int32

//go:linkname Fn21968 github.com/syumai/phpwasm2go/p94.Fn21968
func Fn21968(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21977 github.com/syumai/phpwasm2go/p123.Fn21977
func Fn21977(*base.Module, int32, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p143.Fn21984
func Fn21984(*base.Module, int32)

//go:linkname Fn21987 github.com/syumai/phpwasm2go/p149.Fn21987
func Fn21987(*base.Module, int32, int32) int32

//go:linkname Fn21989 github.com/syumai/phpwasm2go/p148.Fn21989
func Fn21989(*base.Module, int32) int32

//go:linkname Fn21993 github.com/syumai/phpwasm2go/p144.Fn21993
func Fn21993(*base.Module, int32, int32, int32) int32

//go:linkname Fn21995 github.com/syumai/phpwasm2go/p74.Fn21995
func Fn21995(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21997 github.com/syumai/phpwasm2go/p120.Fn21997
func Fn21997(*base.Module, int32, int32) int32

//go:linkname Fn22008 github.com/syumai/phpwasm2go/p55.Fn22008
func Fn22008(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22018 github.com/syumai/phpwasm2go/p129.Fn22018
func Fn22018(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22023 github.com/syumai/phpwasm2go/p132.Fn22023
func Fn22023(*base.Module, int32) int32

//go:linkname Fn22025 github.com/syumai/phpwasm2go/p127.Fn22025
func Fn22025(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22026 github.com/syumai/phpwasm2go/p32.Fn22026
func Fn22026(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22034 github.com/syumai/phpwasm2go/p117.Fn22034
func Fn22034(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22036 github.com/syumai/phpwasm2go/p116.Fn22036
func Fn22036(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22037 github.com/syumai/phpwasm2go/p151.Fn22037
func Fn22037(*base.Module, int32)

//go:linkname Fn22038 github.com/syumai/phpwasm2go/p144.Fn22038
func Fn22038(*base.Module, int32, int32) int32

//go:linkname Fn22546 github.com/syumai/phpwasm2go/p140.Fn22546
func Fn22546(*base.Module, int32, int32)

//go:linkname Fn22744 github.com/syumai/phpwasm2go/p149.Fn22744
func Fn22744(*base.Module, int32) int32

//go:linkname Fn22758 github.com/syumai/phpwasm2go/p147.Fn22758
func Fn22758(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22764 github.com/syumai/phpwasm2go/p149.Fn22764
func Fn22764(*base.Module, int32)

//go:linkname Fn22766 github.com/syumai/phpwasm2go/p148.Fn22766
func Fn22766(*base.Module, int32)

//go:linkname Fn22767 github.com/syumai/phpwasm2go/p149.Fn22767
func Fn22767(*base.Module, int32, int32) int32

//go:linkname Fn22771 github.com/syumai/phpwasm2go/p144.Fn22771
func Fn22771(*base.Module, int32, int32, int32) int32

//go:linkname Fn22773 github.com/syumai/phpwasm2go/p151.Fn22773
func Fn22773(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22775 github.com/syumai/phpwasm2go/p95.Fn22775
func Fn22775(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22776 github.com/syumai/phpwasm2go/p134.Fn22776
func Fn22776(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22778 github.com/syumai/phpwasm2go/p135.Fn22778
func Fn22778(*base.Module, int32)

//go:linkname Fn22783 github.com/syumai/phpwasm2go/p126.Fn22783
func Fn22783(*base.Module, int32, int32) int32

//go:linkname Fn22785 github.com/syumai/phpwasm2go/p151.Fn22785
func Fn22785(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p151.Fn22788
func Fn22788(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22808 github.com/syumai/phpwasm2go/p96.Fn22808
func Fn22808(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22813 github.com/syumai/phpwasm2go/p128.Fn22813
func Fn22813(*base.Module, int32, int32, int32)

//go:linkname Fn22820 github.com/syumai/phpwasm2go/p96.Fn22820
func Fn22820(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22838 github.com/syumai/phpwasm2go/p133.Fn22838
func Fn22838(*base.Module, int32) int32

//go:linkname Fn22839 github.com/syumai/phpwasm2go/p128.Fn22839
func Fn22839(*base.Module, int32, int32, int32) int32

//go:linkname Fn22840 github.com/syumai/phpwasm2go/p134.Fn22840
func Fn22840(*base.Module, int32, int32) int32

//go:linkname Fn22851 github.com/syumai/phpwasm2go/p94.Fn22851
func Fn22851(*base.Module, int32, int32, int32) int32

//go:linkname Fn22852 github.com/syumai/phpwasm2go/p107.Fn22852
func Fn22852(*base.Module, int32, int32, int32) int32

//go:linkname Fn22853 github.com/syumai/phpwasm2go/p131.Fn22853
func Fn22853(*base.Module, int32, int32, int32) int32

//go:linkname Fn22854 github.com/syumai/phpwasm2go/p130.Fn22854
func Fn22854(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22869 github.com/syumai/phpwasm2go/p140.Fn22869
func Fn22869(*base.Module, int32)

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p147.Fn23001
func Fn23001(*base.Module, int32)

//go:linkname Fn23011 github.com/syumai/phpwasm2go/p122.Fn23011
func Fn23011(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23020 github.com/syumai/phpwasm2go/p147.Fn23020
func Fn23020(*base.Module, int32, int32)

//go:linkname Fn23057 github.com/syumai/phpwasm2go/p143.Fn23057
func Fn23057(*base.Module, int32, int32)

//go:linkname Fn23071 github.com/syumai/phpwasm2go/p151.Fn23071
func Fn23071(*base.Module, int32)

//go:linkname Fn23135 github.com/syumai/phpwasm2go/p140.Fn23135
func Fn23135(*base.Module, int32)

//go:linkname Fn23136 github.com/syumai/phpwasm2go/p115.Fn23136
func Fn23136(*base.Module, int32, int32, int32) int32

//go:linkname Fn23137 github.com/syumai/phpwasm2go/p138.Fn23137
func Fn23137(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23155 github.com/syumai/phpwasm2go/p115.Fn23155
func Fn23155(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23180 github.com/syumai/phpwasm2go/p108.Fn23180
func Fn23180(*base.Module, int32, int32, int32)

//go:linkname Fn23181 github.com/syumai/phpwasm2go/p143.Fn23181
func Fn23181(*base.Module, int32)

//go:linkname Fn23188 github.com/syumai/phpwasm2go/p129.Fn23188
func Fn23188(*base.Module, int32, int32, int32) int32

//go:linkname Fn23204 github.com/syumai/phpwasm2go/p97.Fn23204
func Fn23204(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23211 github.com/syumai/phpwasm2go/p112.Fn23211
func Fn23211(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23277 github.com/syumai/phpwasm2go/p150.Fn23277
func Fn23277(*base.Module, int32, int32, int32)

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p146.Fn23281
func Fn23281(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23365 github.com/syumai/phpwasm2go/p146.Fn23365
func Fn23365(*base.Module, int32, int32) int32

//go:linkname Fn23366 github.com/syumai/phpwasm2go/p144.Fn23366
func Fn23366(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23368 github.com/syumai/phpwasm2go/p146.Fn23368
func Fn23368(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p143.Fn23369
func Fn23369(*base.Module, int32) int32

//go:linkname Fn23374 github.com/syumai/phpwasm2go/p137.Fn23374
func Fn23374(*base.Module, int32, int32, int32)

//go:linkname Fn23375 github.com/syumai/phpwasm2go/p136.Fn23375
func Fn23375(*base.Module, int32, int32, int32)

//go:linkname Fn23377 github.com/syumai/phpwasm2go/p144.Fn23377
func Fn23377(*base.Module, int32, int32, int32)

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p124.Fn23378
func Fn23378(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23380 github.com/syumai/phpwasm2go/p141.Fn23380
func Fn23380(*base.Module, int32, int32)

//go:linkname Fn23383 github.com/syumai/phpwasm2go/p134.Fn23383
func Fn23383(*base.Module, int32, int32) int32

//go:linkname Fn23387 github.com/syumai/phpwasm2go/p147.Fn23387
func Fn23387(*base.Module, int32, int32, int32)

//go:linkname Fn26126 github.com/syumai/phpwasm2go/p141.Fn26126
func Fn26126(*base.Module, int32) int32

//go:linkname Fn26172 github.com/syumai/phpwasm2go/p79.Fn26172
func Fn26172(*base.Module, int32, int32) int32

//go:linkname Fn26271 github.com/syumai/phpwasm2go/p139.Fn26271
func Fn26271(*base.Module, int32, int32, int32) int32

//go:linkname Fn26274 github.com/syumai/phpwasm2go/p150.Fn26274
func Fn26274(*base.Module, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p120.Fn26275
func Fn26275(*base.Module, int32, int32) int32

//go:linkname Fn26276 github.com/syumai/phpwasm2go/p146.Fn26276
func Fn26276(*base.Module, int32, int32) int32

//go:linkname Fn26277 github.com/syumai/phpwasm2go/p120.Fn26277
func Fn26277(*base.Module, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26291 github.com/syumai/phpwasm2go/p72.Fn26291
func Fn26291(*base.Module, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26474 github.com/syumai/phpwasm2go/p126.Fn26474
func Fn26474(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26482 github.com/syumai/phpwasm2go/p145.Fn26482
func Fn26482(*base.Module, int32, int32, int32, int32, int32) int32
