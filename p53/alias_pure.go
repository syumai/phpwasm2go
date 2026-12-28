//go:build !arm64 && !amd64

package p53

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn118 github.com/syumai/phpwasm2go/p67.Fn118
func Fn118(*base.Module, int32, int32, int32) int32

//go:linkname Fn4260 github.com/syumai/phpwasm2go/p130.Fn4260
func Fn4260(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4266 github.com/syumai/phpwasm2go/p150.Fn4266
func Fn4266(*base.Module, int32)

//go:linkname Fn4272 github.com/syumai/phpwasm2go/p151.Fn4272
func Fn4272(*base.Module, int32, int32)

//go:linkname Fn4273 github.com/syumai/phpwasm2go/p150.Fn4273
func Fn4273(*base.Module, int32, int32, int32)

//go:linkname Fn4278 github.com/syumai/phpwasm2go/p150.Fn4278
func Fn4278(*base.Module) int32

//go:linkname Fn4279 github.com/syumai/phpwasm2go/p147.Fn4279
func Fn4279(*base.Module, int32) int32

//go:linkname Fn4410 github.com/syumai/phpwasm2go/p118.Fn4410
func Fn4410(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4461 github.com/syumai/phpwasm2go/p94.Fn4461
func Fn4461(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5593 github.com/syumai/phpwasm2go/p141.Fn5593
func Fn5593(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5630 github.com/syumai/phpwasm2go/p100.Fn5630
func Fn5630(*base.Module, int32, int32, int32)

//go:linkname Fn8275 github.com/syumai/phpwasm2go/p105.Fn8275
func Fn8275(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8276 github.com/syumai/phpwasm2go/p75.Fn8276
func Fn8276(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9108 github.com/syumai/phpwasm2go/p124.Fn9108
func Fn9108(*base.Module, int32, int32)

//go:linkname Fn9110 github.com/syumai/phpwasm2go/p148.Fn9110
func Fn9110(*base.Module, int32, int32) int32

//go:linkname Fn9112 github.com/syumai/phpwasm2go/p38.Fn9112
func Fn9112(*base.Module, int32, int32) int32

//go:linkname Fn9113 github.com/syumai/phpwasm2go/p38.Fn9113
func Fn9113(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9121 github.com/syumai/phpwasm2go/p151.Fn9121
func Fn9121(*base.Module)

//go:linkname Fn9175 github.com/syumai/phpwasm2go/p111.Fn9175
func Fn9175(*base.Module, int32) int32

//go:linkname Fn9286 github.com/syumai/phpwasm2go/p62.Fn9286
func Fn9286(*base.Module, int32, int32) int32

//go:linkname Fn9526 github.com/syumai/phpwasm2go/p124.Fn9526
func Fn9526(*base.Module, int32)

//go:linkname Fn9552 github.com/syumai/phpwasm2go/p139.Fn9552
func Fn9552(*base.Module) int32

//go:linkname Fn9571 github.com/syumai/phpwasm2go/p140.Fn9571
func Fn9571(*base.Module, int32)

//go:linkname Fn9574 github.com/syumai/phpwasm2go/p127.Fn9574
func Fn9574(*base.Module, int32) int32

//go:linkname Fn9579 github.com/syumai/phpwasm2go/p144.Fn9579
func Fn9579(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9582 github.com/syumai/phpwasm2go/p143.Fn9582
func Fn9582(*base.Module, int32, int32) int32

//go:linkname Fn9583 github.com/syumai/phpwasm2go/p145.Fn9583
func Fn9583(*base.Module, int32) int32

//go:linkname Fn9591 github.com/syumai/phpwasm2go/p131.Fn9591
func Fn9591(*base.Module, int32) int32

//go:linkname Fn9613 github.com/syumai/phpwasm2go/p136.Fn9613
func Fn9613(*base.Module, int32, int32)

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p123.Fn9614
func Fn9614(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9621 github.com/syumai/phpwasm2go/p151.Fn9621
func Fn9621(*base.Module, int32, int32, int32)

//go:linkname Fn9631 github.com/syumai/phpwasm2go/p148.Fn9631
func Fn9631(*base.Module, int32, int32) int32

//go:linkname Fn9638 github.com/syumai/phpwasm2go/p148.Fn9638
func Fn9638(*base.Module, int32, int32, int32) int32

//go:linkname Fn9660 github.com/syumai/phpwasm2go/p109.Fn9660
func Fn9660(*base.Module, int32, int32) int32

//go:linkname Fn9735 github.com/syumai/phpwasm2go/p148.Fn9735
func Fn9735(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9736 github.com/syumai/phpwasm2go/p139.Fn9736
func Fn9736(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9939 github.com/syumai/phpwasm2go/p139.Fn9939
func Fn9939(*base.Module)

//go:linkname Fn9958 github.com/syumai/phpwasm2go/p141.Fn9958
func Fn9958(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9959 github.com/syumai/phpwasm2go/p126.Fn9959
func Fn9959(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10173 github.com/syumai/phpwasm2go/p49.Fn10173
func Fn10173(*base.Module, int32, int32) int32

//go:linkname Fn10180 github.com/syumai/phpwasm2go/p144.Fn10180
func Fn10180(*base.Module, int32, int32, int32)

//go:linkname Fn10207 github.com/syumai/phpwasm2go/p41.Fn10207
func Fn10207(*base.Module, int32, int32) int32

//go:linkname Fn10214 github.com/syumai/phpwasm2go/p151.Fn10214
func Fn10214(*base.Module, int32) int32

//go:linkname Fn11380 github.com/syumai/phpwasm2go/p99.Fn11380
func Fn11380(*base.Module, int32)

//go:linkname Fn11433 github.com/syumai/phpwasm2go/p111.Fn11433
func Fn11433(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/syumai/phpwasm2go/p137.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11468 github.com/syumai/phpwasm2go/p117.Fn11468
func Fn11468(*base.Module, int32, int32, int32) int32

//go:linkname Fn11497 github.com/syumai/phpwasm2go/p96.Fn11497
func Fn11497(*base.Module, int32)

//go:linkname Fn11618 github.com/syumai/phpwasm2go/p147.Fn11618
func Fn11618(*base.Module, int32, int32) int32

//go:linkname Fn11773 github.com/syumai/phpwasm2go/p50.Fn11773
func Fn11773(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11862 github.com/syumai/phpwasm2go/p128.Fn11862
func Fn11862(*base.Module, int32) int32

//go:linkname Fn11869 github.com/syumai/phpwasm2go/p124.Fn11869
func Fn11869(*base.Module, int32) int32

//go:linkname Fn11965 github.com/syumai/phpwasm2go/p136.Fn11965
func Fn11965(*base.Module, int32, int32, int32) int32

//go:linkname Fn11975 github.com/syumai/phpwasm2go/p150.Fn11975
func Fn11975(*base.Module, int32, int32)

//go:linkname Fn11996 github.com/syumai/phpwasm2go/p150.Fn11996
func Fn11996(*base.Module, int32) int32

//go:linkname Fn12035 github.com/syumai/phpwasm2go/p150.Fn12035
func Fn12035(*base.Module, int32)

//go:linkname Fn12036 github.com/syumai/phpwasm2go/p144.Fn12036
func Fn12036(*base.Module, int32)

//go:linkname Fn12086 github.com/syumai/phpwasm2go/p150.Fn12086
func Fn12086(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12096 github.com/syumai/phpwasm2go/p144.Fn12096
func Fn12096(*base.Module)

//go:linkname Fn12105 github.com/syumai/phpwasm2go/p148.Fn12105
func Fn12105(*base.Module, int32, int32, int32)

//go:linkname Fn12830 github.com/syumai/phpwasm2go/p64.Fn12830
func Fn12830(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn13925 github.com/syumai/phpwasm2go/p145.Fn13925
func Fn13925(*base.Module, int32, int32)

//go:linkname Fn13931 github.com/syumai/phpwasm2go/p124.Fn13931
func Fn13931(*base.Module, int64) int32

//go:linkname Fn13945 github.com/syumai/phpwasm2go/p13.Fn13945
func Fn13945(*base.Module, int32, int64) int32

//go:linkname Fn13952 github.com/syumai/phpwasm2go/p70.Fn13952
func Fn13952(*base.Module, int32, int32)

//go:linkname Fn13984 github.com/syumai/phpwasm2go/p13.Fn13984
func Fn13984(*base.Module, int32, int32, int32)

//go:linkname Fn14108 github.com/syumai/phpwasm2go/p150.Fn14108
func Fn14108(*base.Module, int32, int32, int32) int32

//go:linkname Fn14162 github.com/syumai/phpwasm2go/p64.Fn14162
func Fn14162(*base.Module, int32, int32, int32) int32

//go:linkname Fn15023 github.com/syumai/phpwasm2go/p104.Fn15023
func Fn15023(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15040 github.com/syumai/phpwasm2go/p100.Fn15040
func Fn15040(*base.Module, int32, int32, int32) int32

//go:linkname Fn15062 github.com/syumai/phpwasm2go/p144.Fn15062
func Fn15062(*base.Module, int32, int32, int32)

//go:linkname Fn15077 github.com/syumai/phpwasm2go/p136.Fn15077
func Fn15077(*base.Module, int32, int32, int32) int32

//go:linkname Fn15080 github.com/syumai/phpwasm2go/p148.Fn15080
func Fn15080(*base.Module, int32)

//go:linkname Fn15081 github.com/syumai/phpwasm2go/p150.Fn15081
func Fn15081(*base.Module, int32, int32, int32)

//go:linkname Fn15082 github.com/syumai/phpwasm2go/p150.Fn15082
func Fn15082(*base.Module, int32) int32

//go:linkname Fn15111 github.com/syumai/phpwasm2go/p104.Fn15111
func Fn15111(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15113 github.com/syumai/phpwasm2go/p109.Fn15113
func Fn15113(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15127 github.com/syumai/phpwasm2go/p148.Fn15127
func Fn15127(*base.Module, int32) int32

//go:linkname Fn15152 github.com/syumai/phpwasm2go/p151.Fn15152
func Fn15152(*base.Module, int32)

//go:linkname Fn15404 github.com/syumai/phpwasm2go/p122.Fn15404
func Fn15404(*base.Module, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p114.Fn15607
func Fn15607(*base.Module, int32, int32, int32) int32

//go:linkname Fn15906 github.com/syumai/phpwasm2go/p149.Fn15906
func Fn15906(*base.Module, int32)

//go:linkname Fn15907 github.com/syumai/phpwasm2go/p148.Fn15907
func Fn15907(*base.Module, int32)

//go:linkname Fn15909 github.com/syumai/phpwasm2go/p139.Fn15909
func Fn15909(*base.Module, int32) int32

//go:linkname Fn15910 github.com/syumai/phpwasm2go/p140.Fn15910
func Fn15910(*base.Module, int32, int32) int32

//go:linkname Fn15920 github.com/syumai/phpwasm2go/p137.Fn15920
func Fn15920(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15921 github.com/syumai/phpwasm2go/p144.Fn15921
func Fn15921(*base.Module, int32, int32) int32

//go:linkname Fn15926 github.com/syumai/phpwasm2go/p133.Fn15926
func Fn15926(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15927 github.com/syumai/phpwasm2go/p137.Fn15927
func Fn15927(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15928 github.com/syumai/phpwasm2go/p141.Fn15928
func Fn15928(*base.Module, int32, int32, int32) int32

//go:linkname Fn15938 github.com/syumai/phpwasm2go/p73.Fn15938
func Fn15938(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16182 github.com/syumai/phpwasm2go/p27.Fn16182
func Fn16182(*base.Module)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module, int32, int32, int32)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16239 github.com/syumai/phpwasm2go/p151.Fn16239
func Fn16239(*base.Module) int32

//go:linkname Fn16240 github.com/syumai/phpwasm2go/p150.Fn16240
func Fn16240(*base.Module, int32)

//go:linkname Fn16241 github.com/syumai/phpwasm2go/p151.Fn16241
func Fn16241(*base.Module, int32, int32, int32) int32

//go:linkname Fn16247 github.com/syumai/phpwasm2go/p84.Fn16247
func Fn16247(*base.Module, int32, int32, int32) int32

//go:linkname Fn16252 github.com/syumai/phpwasm2go/p136.Fn16252
func Fn16252(*base.Module, int32, int32, int32) int32

//go:linkname Fn17006 github.com/syumai/phpwasm2go/p27.Fn17006
func Fn17006(*base.Module, int32, int32, int32) int32

//go:linkname Fn17010 github.com/syumai/phpwasm2go/p149.Fn17010
func Fn17010(*base.Module, int32, int32, int32)

//go:linkname Fn17012 github.com/syumai/phpwasm2go/p148.Fn17012
func Fn17012(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17013 github.com/syumai/phpwasm2go/p150.Fn17013
func Fn17013(*base.Module, int32, int32)

//go:linkname Fn18885 github.com/syumai/phpwasm2go/p135.Fn18885
func Fn18885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18886 github.com/syumai/phpwasm2go/p117.Fn18886
func Fn18886(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18908 github.com/syumai/phpwasm2go/p142.Fn18908
func Fn18908(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18911 github.com/syumai/phpwasm2go/p120.Fn18911
func Fn18911(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18915 github.com/syumai/phpwasm2go/p125.Fn18915
func Fn18915(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn18919 github.com/syumai/phpwasm2go/p124.Fn18919
func Fn18919(*base.Module, int32, int32, int32)

//go:linkname Fn20719 github.com/syumai/phpwasm2go/p144.Fn20719
func Fn20719(*base.Module, int32, int32, int32)

//go:linkname Fn20720 github.com/syumai/phpwasm2go/p47.Fn20720
func Fn20720(*base.Module, int32, int32, int32) int32

//go:linkname Fn20721 github.com/syumai/phpwasm2go/p147.Fn20721
func Fn20721(*base.Module, int32, int32, int32) int32

//go:linkname Fn20723 github.com/syumai/phpwasm2go/p151.Fn20723
func Fn20723(*base.Module, int32, int32)

//go:linkname Fn20778 github.com/syumai/phpwasm2go/p151.Fn20778
func Fn20778(*base.Module, int32) int32

//go:linkname Fn20779 github.com/syumai/phpwasm2go/p138.Fn20779
func Fn20779(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20780 github.com/syumai/phpwasm2go/p116.Fn20780
func Fn20780(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20875 github.com/syumai/phpwasm2go/p89.Fn20875
func Fn20875(*base.Module, int32, int32)

//go:linkname Fn20876 github.com/syumai/phpwasm2go/p123.Fn20876
func Fn20876(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21605 github.com/syumai/phpwasm2go/p149.Fn21605
func Fn21605(*base.Module, int32, int32) int32

//go:linkname Fn21606 github.com/syumai/phpwasm2go/p150.Fn21606
func Fn21606(*base.Module, int32)

//go:linkname Fn21647 github.com/syumai/phpwasm2go/p141.Fn21647
func Fn21647(*base.Module, int32, int32) int32

//go:linkname Fn21737 github.com/syumai/phpwasm2go/p119.Fn21737
func Fn21737(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21809 github.com/syumai/phpwasm2go/p69.Fn21809
func Fn21809(*base.Module, int32, int32, int32)

//go:linkname Fn21834 github.com/syumai/phpwasm2go/p151.Fn21834
func Fn21834(*base.Module, int32)

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p149.Fn21882
func Fn21882(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p149.Fn21884
func Fn21884(*base.Module, int32)

//go:linkname Fn21887 github.com/syumai/phpwasm2go/p101.Fn21887
func Fn21887(*base.Module, int32, int32)

//go:linkname Fn21888 github.com/syumai/phpwasm2go/p75.Fn21888
func Fn21888(*base.Module, int32, int32, int32)

//go:linkname Fn21979 github.com/syumai/phpwasm2go/p5.Fn21979
func Fn21979(*base.Module, int32, int32, int32) int32

//go:linkname Fn21980 github.com/syumai/phpwasm2go/p123.Fn21980
func Fn21980(*base.Module, int32, int32) int32

//go:linkname Fn21982 github.com/syumai/phpwasm2go/p148.Fn21982
func Fn21982(*base.Module) int32

//go:linkname Fn21984 github.com/syumai/phpwasm2go/p146.Fn21984
func Fn21984(*base.Module, int32) int32

//go:linkname Fn21986 github.com/syumai/phpwasm2go/p5.Fn21986
func Fn21986(*base.Module, int32) int32

//go:linkname Fn21988 github.com/syumai/phpwasm2go/p5.Fn21988
func Fn21988(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21989 github.com/syumai/phpwasm2go/p150.Fn21989
func Fn21989(*base.Module, int32, int32) int32

//go:linkname Fn21991 github.com/syumai/phpwasm2go/p130.Fn21991
func Fn21991(*base.Module, int32, int32) int32

//go:linkname Fn21999 github.com/syumai/phpwasm2go/p5.Fn21999
func Fn21999(*base.Module, int32, int32)

//go:linkname Fn22002 github.com/syumai/phpwasm2go/p5.Fn22002
func Fn22002(*base.Module, int32, int32)

//go:linkname Fn22004 github.com/syumai/phpwasm2go/p128.Fn22004
func Fn22004(*base.Module, int32) int32

//go:linkname Fn22009 github.com/syumai/phpwasm2go/p151.Fn22009
func Fn22009(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22022 github.com/syumai/phpwasm2go/p58.Fn22022
func Fn22022(*base.Module, int32, int32, int32)

//go:linkname Fn22023 github.com/syumai/phpwasm2go/p123.Fn22023
func Fn22023(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22069 github.com/syumai/phpwasm2go/p152.Fn22069
func Fn22069(*base.Module, int32) int32

//go:linkname Fn22072 github.com/syumai/phpwasm2go/p138.Fn22072
func Fn22072(*base.Module, int32) int32

//go:linkname Fn22438 github.com/syumai/phpwasm2go/p113.Fn22438
func Fn22438(*base.Module, int32, int32, int32) int32

//go:linkname Fn22439 github.com/syumai/phpwasm2go/p151.Fn22439
func Fn22439(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22576 github.com/syumai/phpwasm2go/p125.Fn22576
func Fn22576(*base.Module, int32, int32) int32

//go:linkname Fn22579 github.com/syumai/phpwasm2go/p146.Fn22579
func Fn22579(*base.Module, int32)

//go:linkname Fn22716 github.com/syumai/phpwasm2go/p112.Fn22716
func Fn22716(*base.Module, int32, int32, int32)

//go:linkname Fn22717 github.com/syumai/phpwasm2go/p88.Fn22717
func Fn22717(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22791 github.com/syumai/phpwasm2go/p151.Fn22791
func Fn22791(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22798 github.com/syumai/phpwasm2go/p125.Fn22798
func Fn22798(*base.Module, int32, int32) int32

//go:linkname Fn22900 github.com/syumai/phpwasm2go/p104.Fn22900
func Fn22900(*base.Module, int32, int32) int32

//go:linkname Fn22940 github.com/syumai/phpwasm2go/p145.Fn22940
func Fn22940(*base.Module, int32, int32)

//go:linkname Fn23004 github.com/syumai/phpwasm2go/p147.Fn23004
func Fn23004(*base.Module, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p150.Fn23015
func Fn23015(*base.Module, int32, int32) int32

//go:linkname Fn23017 github.com/syumai/phpwasm2go/p137.Fn23017
func Fn23017(*base.Module, int32, int32, int32) int32

//go:linkname Fn23021 github.com/syumai/phpwasm2go/p147.Fn23021
func Fn23021(*base.Module, int32) int32

//go:linkname Fn23033 github.com/syumai/phpwasm2go/p150.Fn23033
func Fn23033(*base.Module, int32, int32, int32) int32

//go:linkname Fn23038 github.com/syumai/phpwasm2go/p135.Fn23038
func Fn23038(*base.Module, int32, int32) int32

//go:linkname Fn23059 github.com/syumai/phpwasm2go/p145.Fn23059
func Fn23059(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23138 github.com/syumai/phpwasm2go/p140.Fn23138
func Fn23138(*base.Module, int32)

//go:linkname Fn23155 github.com/syumai/phpwasm2go/p151.Fn23155
func Fn23155(*base.Module, int32, int32, int32) int32

//go:linkname Fn23157 github.com/syumai/phpwasm2go/p5.Fn23157
func Fn23157(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23163 github.com/syumai/phpwasm2go/p5.Fn23163
func Fn23163(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23176 github.com/syumai/phpwasm2go/p5.Fn23176
func Fn23176(*base.Module, int32, int32, int32) int32

//go:linkname Fn23244 github.com/syumai/phpwasm2go/p103.Fn23244
func Fn23244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn23270 github.com/syumai/phpwasm2go/p150.Fn23270
func Fn23270(*base.Module, int32) int32

//go:linkname Fn23279 github.com/syumai/phpwasm2go/p135.Fn23279
func Fn23279(*base.Module, int32, int32) int32

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p136.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23440 github.com/syumai/phpwasm2go/p116.Fn23440
func Fn23440(*base.Module, int32, int32, int32) int32

//go:linkname Fn23623 github.com/syumai/phpwasm2go/p150.Fn23623
func Fn23623(*base.Module, int32, int32, int32) int32

//go:linkname Fn23859 github.com/syumai/phpwasm2go/p150.Fn23859
func Fn23859(*base.Module, int32) int32

//go:linkname Fn24191 github.com/syumai/phpwasm2go/p100.Fn24191
func Fn24191(*base.Module, int32, int32, int32) int32

//go:linkname Fn24197 github.com/syumai/phpwasm2go/p139.Fn24197
func Fn24197(*base.Module, int32, int32, int32)

//go:linkname Fn24222 github.com/syumai/phpwasm2go/p116.Fn24222
func Fn24222(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24473 github.com/syumai/phpwasm2go/p103.Fn24473
func Fn24473(*base.Module, int32, int32)

//go:linkname Fn24532 github.com/syumai/phpwasm2go/p80.Fn24532
func Fn24532(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25011 github.com/syumai/phpwasm2go/p143.Fn25011
func Fn25011(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25039 github.com/syumai/phpwasm2go/p141.Fn25039
func Fn25039(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25041 github.com/syumai/phpwasm2go/p59.Fn25041
func Fn25041(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn25264 github.com/syumai/phpwasm2go/p130.Fn25264
func Fn25264(*base.Module, int32, int32) int32

//go:linkname Fn25299 github.com/syumai/phpwasm2go/p96.Fn25299
func Fn25299(*base.Module, int32, int32, int32)

//go:linkname Fn25302 github.com/syumai/phpwasm2go/p116.Fn25302
func Fn25302(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn25378 github.com/syumai/phpwasm2go/p135.Fn25378
func Fn25378(*base.Module, int32) int32

//go:linkname Fn25642 github.com/syumai/phpwasm2go/p140.Fn25642
func Fn25642(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26062 github.com/syumai/phpwasm2go/p104.Fn26062
func Fn26062(*base.Module, int32, int32)

//go:linkname Fn26136 github.com/syumai/phpwasm2go/p108.Fn26136
func Fn26136(*base.Module, int32)

//go:linkname Fn26240 github.com/syumai/phpwasm2go/p138.Fn26240
func Fn26240(*base.Module, int32, int32, int32)

//go:linkname Fn26248 github.com/syumai/phpwasm2go/p130.Fn26248
func Fn26248(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26273 github.com/syumai/phpwasm2go/p109.Fn26273
func Fn26273(*base.Module, int32, int32, int32) int32

//go:linkname Fn26286 github.com/syumai/phpwasm2go/p135.Fn26286
func Fn26286(*base.Module, int32) int32

//go:linkname Fn26289 github.com/syumai/phpwasm2go/p109.Fn26289
func Fn26289(*base.Module, int32, int32, int32) int32

//go:linkname Fn26300 github.com/syumai/phpwasm2go/p66.Fn26300
func Fn26300(*base.Module, int32)

//go:linkname Fn26472 github.com/syumai/phpwasm2go/p137.Fn26472
func Fn26472(*base.Module, int32, int32) int32
