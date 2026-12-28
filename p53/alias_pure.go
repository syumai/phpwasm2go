//go:build !arm64 && !amd64

package p53

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn115 github.com/syumai/phpwasm2go/p67.Fn115
func Fn115(*base.Module, int32, int32, int32) int32

//go:linkname Fn4257 github.com/syumai/phpwasm2go/p130.Fn4257
func Fn4257(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4263 github.com/syumai/phpwasm2go/p150.Fn4263
func Fn4263(*base.Module, int32)

//go:linkname Fn4269 github.com/syumai/phpwasm2go/p151.Fn4269
func Fn4269(*base.Module, int32, int32)

//go:linkname Fn4270 github.com/syumai/phpwasm2go/p150.Fn4270
func Fn4270(*base.Module, int32, int32, int32)

//go:linkname Fn4275 github.com/syumai/phpwasm2go/p150.Fn4275
func Fn4275(*base.Module) int32

//go:linkname Fn4276 github.com/syumai/phpwasm2go/p147.Fn4276
func Fn4276(*base.Module, int32) int32

//go:linkname Fn4407 github.com/syumai/phpwasm2go/p118.Fn4407
func Fn4407(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4458 github.com/syumai/phpwasm2go/p94.Fn4458
func Fn4458(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5590 github.com/syumai/phpwasm2go/p141.Fn5590
func Fn5590(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5627 github.com/syumai/phpwasm2go/p100.Fn5627
func Fn5627(*base.Module, int32, int32, int32)

//go:linkname Fn8272 github.com/syumai/phpwasm2go/p105.Fn8272
func Fn8272(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8273 github.com/syumai/phpwasm2go/p75.Fn8273
func Fn8273(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9105 github.com/syumai/phpwasm2go/p124.Fn9105
func Fn9105(*base.Module, int32, int32)

//go:linkname Fn9107 github.com/syumai/phpwasm2go/p148.Fn9107
func Fn9107(*base.Module, int32, int32) int32

//go:linkname Fn9109 github.com/syumai/phpwasm2go/p38.Fn9109
func Fn9109(*base.Module, int32, int32) int32

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p38.Fn9110
func Fn9110(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9118 github.com/syumai/phpwasm2go/p151.Fn9118
func Fn9118(*base.Module)

//go:linkname Fn9172 github.com/syumai/phpwasm2go/p111.Fn9172
func Fn9172(*base.Module, int32) int32

//go:linkname Fn9283 github.com/syumai/phpwasm2go/p62.Fn9283
func Fn9283(*base.Module, int32, int32) int32

//go:linkname Fn9523 github.com/syumai/phpwasm2go/p124.Fn9523
func Fn9523(*base.Module, int32)

//go:linkname Fn9549 github.com/syumai/phpwasm2go/p139.Fn9549
func Fn9549(*base.Module) int32

//go:linkname Fn9568 github.com/syumai/phpwasm2go/p140.Fn9568
func Fn9568(*base.Module, int32)

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p127.Fn9571
func Fn9571(*base.Module, int32) int32

//go:linkname Fn9576 github.com/syumai/phpwasm2go/p144.Fn9576
func Fn9576(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p143.Fn9579
func Fn9579(*base.Module, int32, int32) int32

//go:linkname Fn9580 github.com/syumai/phpwasm2go/p145.Fn9580
func Fn9580(*base.Module, int32) int32

//go:linkname Fn9588 github.com/syumai/phpwasm2go/p131.Fn9588
func Fn9588(*base.Module, int32) int32

//go:linkname Fn9610 github.com/syumai/phpwasm2go/p136.Fn9610
func Fn9610(*base.Module, int32, int32)

//go:linkname Fn9611 github.com/syumai/phpwasm2go/p123.Fn9611
func Fn9611(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9618 github.com/syumai/phpwasm2go/p151.Fn9618
func Fn9618(*base.Module, int32, int32, int32)

//go:linkname Fn9628 github.com/syumai/phpwasm2go/p148.Fn9628
func Fn9628(*base.Module, int32, int32) int32

//go:linkname Fn9635 github.com/syumai/phpwasm2go/p148.Fn9635
func Fn9635(*base.Module, int32, int32, int32) int32

//go:linkname Fn9657 github.com/syumai/phpwasm2go/p109.Fn9657
func Fn9657(*base.Module, int32, int32) int32

//go:linkname Fn9732 github.com/syumai/phpwasm2go/p148.Fn9732
func Fn9732(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9733 github.com/syumai/phpwasm2go/p139.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9936 github.com/syumai/phpwasm2go/p139.Fn9936
func Fn9936(*base.Module)

//go:linkname Fn9955 github.com/syumai/phpwasm2go/p141.Fn9955
func Fn9955(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9956 github.com/syumai/phpwasm2go/p126.Fn9956
func Fn9956(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10170 github.com/syumai/phpwasm2go/p49.Fn10170
func Fn10170(*base.Module, int32, int32) int32

//go:linkname Fn10177 github.com/syumai/phpwasm2go/p144.Fn10177
func Fn10177(*base.Module, int32, int32, int32)

//go:linkname Fn10204 github.com/syumai/phpwasm2go/p41.Fn10204
func Fn10204(*base.Module, int32, int32) int32

//go:linkname Fn10211 github.com/syumai/phpwasm2go/p151.Fn10211
func Fn10211(*base.Module, int32) int32

//go:linkname Fn11377 github.com/syumai/phpwasm2go/p99.Fn11377
func Fn11377(*base.Module, int32)

//go:linkname Fn11430 github.com/syumai/phpwasm2go/p111.Fn11430
func Fn11430(*base.Module, int32, int32, int32) int32

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p137.Fn11433
func Fn11433(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11465 github.com/syumai/phpwasm2go/p117.Fn11465
func Fn11465(*base.Module, int32, int32, int32) int32

//go:linkname Fn11494 github.com/syumai/phpwasm2go/p96.Fn11494
func Fn11494(*base.Module, int32)

//go:linkname Fn11615 github.com/syumai/phpwasm2go/p147.Fn11615
func Fn11615(*base.Module, int32, int32) int32

//go:linkname Fn11770 github.com/syumai/phpwasm2go/p50.Fn11770
func Fn11770(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11859 github.com/syumai/phpwasm2go/p116.Fn11859
func Fn11859(*base.Module, int32) int32

//go:linkname Fn11866 github.com/syumai/phpwasm2go/p124.Fn11866
func Fn11866(*base.Module, int32) int32

//go:linkname Fn11962 github.com/syumai/phpwasm2go/p136.Fn11962
func Fn11962(*base.Module, int32, int32, int32) int32

//go:linkname Fn11972 github.com/syumai/phpwasm2go/p150.Fn11972
func Fn11972(*base.Module, int32, int32)

//go:linkname Fn11993 github.com/syumai/phpwasm2go/p150.Fn11993
func Fn11993(*base.Module, int32) int32

//go:linkname Fn12032 github.com/syumai/phpwasm2go/p150.Fn12032
func Fn12032(*base.Module, int32)

//go:linkname Fn12033 github.com/syumai/phpwasm2go/p144.Fn12033
func Fn12033(*base.Module, int32)

//go:linkname Fn12083 github.com/syumai/phpwasm2go/p150.Fn12083
func Fn12083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12093 github.com/syumai/phpwasm2go/p144.Fn12093
func Fn12093(*base.Module)

//go:linkname Fn12102 github.com/syumai/phpwasm2go/p148.Fn12102
func Fn12102(*base.Module, int32, int32, int32)

//go:linkname Fn12827 github.com/syumai/phpwasm2go/p64.Fn12827
func Fn12827(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13922 github.com/syumai/phpwasm2go/p145.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/syumai/phpwasm2go/p124.Fn13928
func Fn13928(*base.Module, int64) int32

//go:linkname Fn13942 github.com/syumai/phpwasm2go/p13.Fn13942
func Fn13942(*base.Module, int32, int64) int32

//go:linkname Fn13949 github.com/syumai/phpwasm2go/p70.Fn13949
func Fn13949(*base.Module, int32, int32)

//go:linkname Fn13981 github.com/syumai/phpwasm2go/p13.Fn13981
func Fn13981(*base.Module, int32, int32, int32)

//go:linkname Fn14105 github.com/syumai/phpwasm2go/p150.Fn14105
func Fn14105(*base.Module, int32, int32, int32) int32

//go:linkname Fn14159 github.com/syumai/phpwasm2go/p64.Fn14159
func Fn14159(*base.Module, int32, int32, int32) int32

//go:linkname Fn15020 github.com/syumai/phpwasm2go/p104.Fn15020
func Fn15020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15037 github.com/syumai/phpwasm2go/p100.Fn15037
func Fn15037(*base.Module, int32, int32, int32) int32

//go:linkname Fn15059 github.com/syumai/phpwasm2go/p144.Fn15059
func Fn15059(*base.Module, int32, int32, int32)

//go:linkname Fn15074 github.com/syumai/phpwasm2go/p136.Fn15074
func Fn15074(*base.Module, int32, int32, int32) int32

//go:linkname Fn15077 github.com/syumai/phpwasm2go/p148.Fn15077
func Fn15077(*base.Module, int32)

//go:linkname Fn15078 github.com/syumai/phpwasm2go/p150.Fn15078
func Fn15078(*base.Module, int32, int32, int32)

//go:linkname Fn15079 github.com/syumai/phpwasm2go/p150.Fn15079
func Fn15079(*base.Module, int32) int32

//go:linkname Fn15108 github.com/syumai/phpwasm2go/p104.Fn15108
func Fn15108(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15110 github.com/syumai/phpwasm2go/p109.Fn15110
func Fn15110(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15124 github.com/syumai/phpwasm2go/p148.Fn15124
func Fn15124(*base.Module, int32) int32

//go:linkname Fn15149 github.com/syumai/phpwasm2go/p151.Fn15149
func Fn15149(*base.Module, int32)

//go:linkname Fn15401 github.com/syumai/phpwasm2go/p122.Fn15401
func Fn15401(*base.Module, int32, int32) int32

//go:linkname Fn15604 github.com/syumai/phpwasm2go/p114.Fn15604
func Fn15604(*base.Module, int32, int32, int32) int32

//go:linkname Fn15903 github.com/syumai/phpwasm2go/p149.Fn15903
func Fn15903(*base.Module, int32)

//go:linkname Fn15904 github.com/syumai/phpwasm2go/p148.Fn15904
func Fn15904(*base.Module, int32)

//go:linkname Fn15906 github.com/syumai/phpwasm2go/p139.Fn15906
func Fn15906(*base.Module, int32) int32

//go:linkname Fn15907 github.com/syumai/phpwasm2go/p140.Fn15907
func Fn15907(*base.Module, int32, int32) int32

//go:linkname Fn15917 github.com/syumai/phpwasm2go/p137.Fn15917
func Fn15917(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15918 github.com/syumai/phpwasm2go/p144.Fn15918
func Fn15918(*base.Module, int32, int32) int32

//go:linkname Fn15923 github.com/syumai/phpwasm2go/p133.Fn15923
func Fn15923(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15924 github.com/syumai/phpwasm2go/p137.Fn15924
func Fn15924(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15925 github.com/syumai/phpwasm2go/p141.Fn15925
func Fn15925(*base.Module, int32, int32, int32) int32

//go:linkname Fn15935 github.com/syumai/phpwasm2go/p73.Fn15935
func Fn15935(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16179 github.com/syumai/phpwasm2go/p27.Fn16179
func Fn16179(*base.Module)

//go:linkname Fn16180 github.com/syumai/phpwasm2go/p27.Fn16180
func Fn16180(*base.Module, int32, int32, int32)

//go:linkname Fn16181 github.com/syumai/phpwasm2go/p27.Fn16181
func Fn16181(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16236 github.com/syumai/phpwasm2go/p151.Fn16236
func Fn16236(*base.Module) int32

//go:linkname Fn16237 github.com/syumai/phpwasm2go/p150.Fn16237
func Fn16237(*base.Module, int32)

//go:linkname Fn16238 github.com/syumai/phpwasm2go/p151.Fn16238
func Fn16238(*base.Module, int32, int32, int32) int32

//go:linkname Fn16244 github.com/syumai/phpwasm2go/p84.Fn16244
func Fn16244(*base.Module, int32, int32, int32) int32

//go:linkname Fn16249 github.com/syumai/phpwasm2go/p136.Fn16249
func Fn16249(*base.Module, int32, int32, int32) int32

//go:linkname Fn17003 github.com/syumai/phpwasm2go/p27.Fn17003
func Fn17003(*base.Module, int32, int32, int32) int32

//go:linkname Fn17007 github.com/syumai/phpwasm2go/p149.Fn17007
func Fn17007(*base.Module, int32, int32, int32)

//go:linkname Fn17009 github.com/syumai/phpwasm2go/p148.Fn17009
func Fn17009(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p150.Fn17010
func Fn17010(*base.Module, int32, int32)

//go:linkname Fn18882 github.com/syumai/phpwasm2go/p135.Fn18882
func Fn18882(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18883 github.com/syumai/phpwasm2go/p117.Fn18883
func Fn18883(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18905 github.com/syumai/phpwasm2go/p142.Fn18905
func Fn18905(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18908 github.com/syumai/phpwasm2go/p120.Fn18908
func Fn18908(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18912 github.com/syumai/phpwasm2go/p125.Fn18912
func Fn18912(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18916 github.com/syumai/phpwasm2go/p124.Fn18916
func Fn18916(*base.Module, int32, int32, int32)

//go:linkname Fn20716 github.com/syumai/phpwasm2go/p144.Fn20716
func Fn20716(*base.Module, int32, int32, int32)

//go:linkname Fn20717 github.com/syumai/phpwasm2go/p47.Fn20717
func Fn20717(*base.Module, int32, int32, int32) int32

//go:linkname Fn20718 github.com/syumai/phpwasm2go/p147.Fn20718
func Fn20718(*base.Module, int32, int32, int32) int32

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p151.Fn20720
func Fn20720(*base.Module, int32, int32)

//go:linkname Fn20775 github.com/syumai/phpwasm2go/p151.Fn20775
func Fn20775(*base.Module, int32) int32

//go:linkname Fn20776 github.com/syumai/phpwasm2go/p138.Fn20776
func Fn20776(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20777 github.com/syumai/phpwasm2go/p116.Fn20777
func Fn20777(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20872 github.com/syumai/phpwasm2go/p89.Fn20872
func Fn20872(*base.Module, int32, int32)

//go:linkname Fn20873 github.com/syumai/phpwasm2go/p123.Fn20873
func Fn20873(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21602 github.com/syumai/phpwasm2go/p149.Fn21602
func Fn21602(*base.Module, int32, int32) int32

//go:linkname Fn21603 github.com/syumai/phpwasm2go/p150.Fn21603
func Fn21603(*base.Module, int32)

//go:linkname Fn21644 github.com/syumai/phpwasm2go/p141.Fn21644
func Fn21644(*base.Module, int32, int32) int32

//go:linkname Fn21734 github.com/syumai/phpwasm2go/p119.Fn21734
func Fn21734(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21806 github.com/syumai/phpwasm2go/p69.Fn21806
func Fn21806(*base.Module, int32, int32, int32)

//go:linkname Fn21831 github.com/syumai/phpwasm2go/p151.Fn21831
func Fn21831(*base.Module, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p149.Fn21879
func Fn21879(*base.Module, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p149.Fn21881
func Fn21881(*base.Module, int32)

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p101.Fn21884
func Fn21884(*base.Module, int32, int32)

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p75.Fn21885
func Fn21885(*base.Module, int32, int32, int32)

//go:linkname Fn21976 github.com/syumai/phpwasm2go/p5.Fn21976
func Fn21976(*base.Module, int32, int32, int32) int32

//go:linkname Fn21977 github.com/syumai/phpwasm2go/p123.Fn21977
func Fn21977(*base.Module, int32, int32) int32

//go:linkname Fn21979 github.com/syumai/phpwasm2go/p148.Fn21979
func Fn21979(*base.Module) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p146.Fn21981
func Fn21981(*base.Module, int32) int32

//go:linkname Fn21983 github.com/syumai/phpwasm2go/p5.Fn21983
func Fn21983(*base.Module, int32) int32

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p5.Fn21985
func Fn21985(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21986 github.com/syumai/phpwasm2go/p150.Fn21986
func Fn21986(*base.Module, int32, int32) int32

//go:linkname Fn21988 github.com/syumai/phpwasm2go/p130.Fn21988
func Fn21988(*base.Module, int32, int32) int32

//go:linkname Fn21996 github.com/syumai/phpwasm2go/p5.Fn21996
func Fn21996(*base.Module, int32, int32)

//go:linkname Fn21999 github.com/syumai/phpwasm2go/p5.Fn21999
func Fn21999(*base.Module, int32, int32)

//go:linkname Fn22001 github.com/syumai/phpwasm2go/p128.Fn22001
func Fn22001(*base.Module, int32) int32

//go:linkname Fn22006 github.com/syumai/phpwasm2go/p151.Fn22006
func Fn22006(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22019 github.com/syumai/phpwasm2go/p58.Fn22019
func Fn22019(*base.Module, int32, int32, int32)

//go:linkname Fn22020 github.com/syumai/phpwasm2go/p123.Fn22020
func Fn22020(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22066 github.com/syumai/phpwasm2go/p151.Fn22066
func Fn22066(*base.Module, int32) int32

//go:linkname Fn22069 github.com/syumai/phpwasm2go/p138.Fn22069
func Fn22069(*base.Module, int32) int32

//go:linkname Fn22435 github.com/syumai/phpwasm2go/p113.Fn22435
func Fn22435(*base.Module, int32, int32, int32) int32

//go:linkname Fn22436 github.com/syumai/phpwasm2go/p151.Fn22436
func Fn22436(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22573 github.com/syumai/phpwasm2go/p125.Fn22573
func Fn22573(*base.Module, int32, int32) int32

//go:linkname Fn22576 github.com/syumai/phpwasm2go/p146.Fn22576
func Fn22576(*base.Module, int32)

//go:linkname Fn22713 github.com/syumai/phpwasm2go/p112.Fn22713
func Fn22713(*base.Module, int32, int32, int32)

//go:linkname Fn22714 github.com/syumai/phpwasm2go/p88.Fn22714
func Fn22714(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p151.Fn22788
func Fn22788(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22795 github.com/syumai/phpwasm2go/p125.Fn22795
func Fn22795(*base.Module, int32, int32) int32

//go:linkname Fn22897 github.com/syumai/phpwasm2go/p104.Fn22897
func Fn22897(*base.Module, int32, int32) int32

//go:linkname Fn22937 github.com/syumai/phpwasm2go/p145.Fn22937
func Fn22937(*base.Module, int32, int32)

//go:linkname Fn23001 github.com/syumai/phpwasm2go/p147.Fn23001
func Fn23001(*base.Module, int32)

//go:linkname Fn23012 github.com/syumai/phpwasm2go/p150.Fn23012
func Fn23012(*base.Module, int32, int32) int32

//go:linkname Fn23014 github.com/syumai/phpwasm2go/p137.Fn23014
func Fn23014(*base.Module, int32, int32, int32) int32

//go:linkname Fn23018 github.com/syumai/phpwasm2go/p147.Fn23018
func Fn23018(*base.Module, int32) int32

//go:linkname Fn23030 github.com/syumai/phpwasm2go/p150.Fn23030
func Fn23030(*base.Module, int32, int32, int32) int32

//go:linkname Fn23035 github.com/syumai/phpwasm2go/p135.Fn23035
func Fn23035(*base.Module, int32, int32) int32

//go:linkname Fn23056 github.com/syumai/phpwasm2go/p145.Fn23056
func Fn23056(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23135 github.com/syumai/phpwasm2go/p140.Fn23135
func Fn23135(*base.Module, int32)

//go:linkname Fn23152 github.com/syumai/phpwasm2go/p151.Fn23152
func Fn23152(*base.Module, int32, int32, int32) int32

//go:linkname Fn23154 github.com/syumai/phpwasm2go/p5.Fn23154
func Fn23154(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23160 github.com/syumai/phpwasm2go/p5.Fn23160
func Fn23160(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23173 github.com/syumai/phpwasm2go/p5.Fn23173
func Fn23173(*base.Module, int32, int32, int32) int32

//go:linkname Fn23241 github.com/syumai/phpwasm2go/p103.Fn23241
func Fn23241(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23267 github.com/syumai/phpwasm2go/p150.Fn23267
func Fn23267(*base.Module, int32) int32

//go:linkname Fn23276 github.com/syumai/phpwasm2go/p135.Fn23276
func Fn23276(*base.Module, int32, int32) int32

//go:linkname Fn23375 github.com/syumai/phpwasm2go/p136.Fn23375
func Fn23375(*base.Module, int32, int32, int32)

//go:linkname Fn23437 github.com/syumai/phpwasm2go/p116.Fn23437
func Fn23437(*base.Module, int32, int32, int32) int32

//go:linkname Fn23620 github.com/syumai/phpwasm2go/p150.Fn23620
func Fn23620(*base.Module, int32, int32, int32) int32

//go:linkname Fn23856 github.com/syumai/phpwasm2go/p150.Fn23856
func Fn23856(*base.Module, int32) int32

//go:linkname Fn24188 github.com/syumai/phpwasm2go/p100.Fn24188
func Fn24188(*base.Module, int32, int32, int32) int32

//go:linkname Fn24194 github.com/syumai/phpwasm2go/p139.Fn24194
func Fn24194(*base.Module, int32, int32, int32)

//go:linkname Fn24219 github.com/syumai/phpwasm2go/p116.Fn24219
func Fn24219(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24470 github.com/syumai/phpwasm2go/p103.Fn24470
func Fn24470(*base.Module, int32, int32)

//go:linkname Fn24529 github.com/syumai/phpwasm2go/p80.Fn24529
func Fn24529(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25008 github.com/syumai/phpwasm2go/p143.Fn25008
func Fn25008(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25036 github.com/syumai/phpwasm2go/p141.Fn25036
func Fn25036(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25038 github.com/syumai/phpwasm2go/p59.Fn25038
func Fn25038(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25261 github.com/syumai/phpwasm2go/p130.Fn25261
func Fn25261(*base.Module, int32, int32) int32

//go:linkname Fn25296 github.com/syumai/phpwasm2go/p96.Fn25296
func Fn25296(*base.Module, int32, int32, int32)

//go:linkname Fn25299 github.com/syumai/phpwasm2go/p116.Fn25299
func Fn25299(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25375 github.com/syumai/phpwasm2go/p135.Fn25375
func Fn25375(*base.Module, int32) int32

//go:linkname Fn25639 github.com/syumai/phpwasm2go/p140.Fn25639
func Fn25639(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26059 github.com/syumai/phpwasm2go/p104.Fn26059
func Fn26059(*base.Module, int32, int32)

//go:linkname Fn26133 github.com/syumai/phpwasm2go/p108.Fn26133
func Fn26133(*base.Module, int32)

//go:linkname Fn26237 github.com/syumai/phpwasm2go/p150.Fn26237
func Fn26237(*base.Module, int32, int32, int32)

//go:linkname Fn26245 github.com/syumai/phpwasm2go/p130.Fn26245
func Fn26245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26270 github.com/syumai/phpwasm2go/p147.Fn26270
func Fn26270(*base.Module, int32, int32, int32) int32

//go:linkname Fn26283 github.com/syumai/phpwasm2go/p135.Fn26283
func Fn26283(*base.Module, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p109.Fn26286
func Fn26286(*base.Module, int32, int32, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p66.Fn26296
func Fn26296(*base.Module, int32)

//go:linkname Fn26468 github.com/syumai/phpwasm2go/p137.Fn26468
func Fn26468(*base.Module, int32, int32) int32
