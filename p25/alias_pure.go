//go:build !arm64 && !amd64

package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4269 github.com/syumai/phpwasm2go/p128.Fn4269
func Fn4269(*base.Module, int32, int32)

//go:linkname Fn4273 github.com/syumai/phpwasm2go/p151.Fn4273
func Fn4273(*base.Module, int32, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9614 github.com/syumai/phpwasm2go/p136.Fn9614
func Fn9614(*base.Module, int32, int32)

//go:linkname Fn9615 github.com/syumai/phpwasm2go/p123.Fn9615
func Fn9615(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn9632 github.com/syumai/phpwasm2go/p148.Fn9632
func Fn9632(*base.Module, int32, int32) int32

//go:linkname Fn13311 github.com/syumai/phpwasm2go/p118.Fn13311
func Fn13311(*base.Module, int32)

//go:linkname Fn13312 github.com/syumai/phpwasm2go/p118.Fn13312
func Fn13312(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13313 github.com/syumai/phpwasm2go/p142.Fn13313
func Fn13313(*base.Module, int32, int32)

//go:linkname Fn13315 github.com/syumai/phpwasm2go/p150.Fn13315
func Fn13315(*base.Module, int32, int32)

//go:linkname Fn13328 github.com/syumai/phpwasm2go/p149.Fn13328
func Fn13328(*base.Module, int32, int32)

//go:linkname Fn13329 github.com/syumai/phpwasm2go/p147.Fn13329
func Fn13329(*base.Module, int32, int32) int32

//go:linkname Fn13330 github.com/syumai/phpwasm2go/p147.Fn13330
func Fn13330(*base.Module, int32, int32) int32

//go:linkname Fn13355 github.com/syumai/phpwasm2go/p114.Fn13355
func Fn13355(*base.Module, int32, int32) int32

//go:linkname Fn13926 github.com/syumai/phpwasm2go/p145.Fn13926
func Fn13926(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/syumai/phpwasm2go/p31.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13932 github.com/syumai/phpwasm2go/p124.Fn13932
func Fn13932(*base.Module, int64) int32

//go:linkname Fn13946 github.com/syumai/phpwasm2go/p13.Fn13946
func Fn13946(*base.Module, int32, int64) int32

//go:linkname Fn14109 github.com/syumai/phpwasm2go/p150.Fn14109
func Fn14109(*base.Module, int32, int32, int32) int32

//go:linkname Fn14111 github.com/syumai/phpwasm2go/p69.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14112 github.com/syumai/phpwasm2go/p129.Fn14112
func Fn14112(*base.Module, int32) int32

//go:linkname Fn14113 github.com/syumai/phpwasm2go/p140.Fn14113
func Fn14113(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14115 github.com/syumai/phpwasm2go/p118.Fn14115
func Fn14115(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14125 github.com/syumai/phpwasm2go/p144.Fn14125
func Fn14125(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14174 github.com/syumai/phpwasm2go/p92.Fn14174
func Fn14174(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14464 github.com/syumai/phpwasm2go/p68.Fn14464
func Fn14464(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14529 github.com/syumai/phpwasm2go/p128.Fn14529
func Fn14529(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn14531 github.com/syumai/phpwasm2go/p130.Fn14531
func Fn14531(*base.Module, int32, int32, int32)

//go:linkname Fn14546 github.com/syumai/phpwasm2go/p88.Fn14546
func Fn14546(*base.Module, int32, int32, int32)

//go:linkname Fn14551 github.com/syumai/phpwasm2go/p15.Fn14551
func Fn14551(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14613 github.com/syumai/phpwasm2go/p66.Fn14613
func Fn14613(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14634 github.com/syumai/phpwasm2go/p103.Fn14634
func Fn14634(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14643 github.com/syumai/phpwasm2go/p57.Fn14643
func Fn14643(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14652 github.com/syumai/phpwasm2go/p82.Fn14652
func Fn14652(*base.Module, int32, int32, int32)

//go:linkname Fn14656 github.com/syumai/phpwasm2go/p106.Fn14656
func Fn14656(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14677 github.com/syumai/phpwasm2go/p131.Fn14677
func Fn14677(*base.Module, int32, int32, int32)

//go:linkname Fn14678 github.com/syumai/phpwasm2go/p64.Fn14678
func Fn14678(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14757 github.com/syumai/phpwasm2go/p94.Fn14757
func Fn14757(*base.Module, int32, int32, int32)

//go:linkname Fn14841 github.com/syumai/phpwasm2go/p130.Fn14841
func Fn14841(*base.Module, int32, int32, int32)

//go:linkname Fn14842 github.com/syumai/phpwasm2go/p71.Fn14842
func Fn14842(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15023 github.com/syumai/phpwasm2go/p148.Fn15023
func Fn15023(*base.Module, int32, int32) int32

//go:linkname Fn15057 github.com/syumai/phpwasm2go/p140.Fn15057
func Fn15057(*base.Module, int32, int32) int32

//go:linkname Fn15064 github.com/syumai/phpwasm2go/p144.Fn15064
func Fn15064(*base.Module, int32, int32) int32

//go:linkname Fn15248 github.com/syumai/phpwasm2go/p150.Fn15248
func Fn15248(*base.Module, int32)

//go:linkname Fn16183 github.com/syumai/phpwasm2go/p27.Fn16183
func Fn16183(*base.Module)

//go:linkname Fn16184 github.com/syumai/phpwasm2go/p27.Fn16184
func Fn16184(*base.Module, int32, int32, int32)

//go:linkname Fn16185 github.com/syumai/phpwasm2go/p27.Fn16185
func Fn16185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16621 github.com/syumai/phpwasm2go/p145.Fn16621
func Fn16621(*base.Module, int32) int32

//go:linkname Fn16650 github.com/syumai/phpwasm2go/p145.Fn16650
func Fn16650(*base.Module, int32, int32) int32

//go:linkname Fn17011 github.com/syumai/phpwasm2go/p149.Fn17011
func Fn17011(*base.Module, int32, int32, int32)

//go:linkname Fn17281 github.com/syumai/phpwasm2go/p128.Fn17281
func Fn17281(*base.Module, int32) int32

//go:linkname Fn17289 github.com/syumai/phpwasm2go/p149.Fn17289
func Fn17289(*base.Module, int32, int32) int32

//go:linkname Fn17702 github.com/syumai/phpwasm2go/p134.Fn17702
func Fn17702(*base.Module, int32) int32

//go:linkname Fn17706 github.com/syumai/phpwasm2go/p150.Fn17706
func Fn17706(*base.Module, int32) int32

//go:linkname Fn17710 github.com/syumai/phpwasm2go/p144.Fn17710
func Fn17710(*base.Module, int32, int32) int32

//go:linkname Fn17711 github.com/syumai/phpwasm2go/p151.Fn17711
func Fn17711(*base.Module, int32, int32) int32

//go:linkname Fn17714 github.com/syumai/phpwasm2go/p27.Fn17714
func Fn17714(*base.Module, int32, int32) int32

//go:linkname Fn17718 github.com/syumai/phpwasm2go/p151.Fn17718
func Fn17718(*base.Module, int32) int32

//go:linkname Fn17719 github.com/syumai/phpwasm2go/p149.Fn17719
func Fn17719(*base.Module, int32, int32) int32

//go:linkname Fn17720 github.com/syumai/phpwasm2go/p138.Fn17720
func Fn17720(*base.Module, int32, int32, int32) int32

//go:linkname Fn17721 github.com/syumai/phpwasm2go/p148.Fn17721
func Fn17721(*base.Module, int32)

//go:linkname Fn17787 github.com/syumai/phpwasm2go/p151.Fn17787
func Fn17787(*base.Module, int32)

//go:linkname Fn17845 github.com/syumai/phpwasm2go/p96.Fn17845
func Fn17845(*base.Module, int32) int32

//go:linkname Fn17858 github.com/syumai/phpwasm2go/p109.Fn17858
func Fn17858(*base.Module, int32) int32

//go:linkname Fn17925 github.com/syumai/phpwasm2go/p113.Fn17925
func Fn17925(*base.Module, int32, int32) int32

//go:linkname Fn17946 github.com/syumai/phpwasm2go/p139.Fn17946
func Fn17946(*base.Module, int32, int32, int32) int32

//go:linkname Fn17947 github.com/syumai/phpwasm2go/p52.Fn17947
func Fn17947(*base.Module, int32) int32

//go:linkname Fn18043 github.com/syumai/phpwasm2go/p137.Fn18043
func Fn18043(*base.Module, int32, int32) int32

//go:linkname Fn18048 github.com/syumai/phpwasm2go/p100.Fn18048
func Fn18048(*base.Module, int32, int32) int32

//go:linkname Fn18049 github.com/syumai/phpwasm2go/p147.Fn18049
func Fn18049(*base.Module, int32, int32, int32) int32

//go:linkname Fn18050 github.com/syumai/phpwasm2go/p133.Fn18050
func Fn18050(*base.Module, int32, int32, int32) int32

//go:linkname Fn18051 github.com/syumai/phpwasm2go/p146.Fn18051
func Fn18051(*base.Module, int32, int32) int32

//go:linkname Fn18054 github.com/syumai/phpwasm2go/p151.Fn18054
func Fn18054(*base.Module, int32) int32

//go:linkname Fn18057 github.com/syumai/phpwasm2go/p104.Fn18057
func Fn18057(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18065 github.com/syumai/phpwasm2go/p151.Fn18065
func Fn18065(*base.Module, int32, int32, int32) int32

//go:linkname Fn18085 github.com/syumai/phpwasm2go/p152.Fn18085
func Fn18085(*base.Module, int32) int32

//go:linkname Fn18094 github.com/syumai/phpwasm2go/p137.Fn18094
func Fn18094(*base.Module, int32, int32, int32) int32

//go:linkname Fn18108 github.com/syumai/phpwasm2go/p147.Fn18108
func Fn18108(*base.Module, int32) int32

//go:linkname Fn18111 github.com/syumai/phpwasm2go/p98.Fn18111
func Fn18111(*base.Module, int32, int32, int32) int32

//go:linkname Fn18112 github.com/syumai/phpwasm2go/p136.Fn18112
func Fn18112(*base.Module, int32) int32

//go:linkname Fn18113 github.com/syumai/phpwasm2go/p104.Fn18113
func Fn18113(*base.Module, int32) int32

//go:linkname Fn18117 github.com/syumai/phpwasm2go/p127.Fn18117
func Fn18117(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18119 github.com/syumai/phpwasm2go/p147.Fn18119
func Fn18119(*base.Module, int32, int32, int32) int32

//go:linkname Fn18132 github.com/syumai/phpwasm2go/p99.Fn18132
func Fn18132(*base.Module, int32) int32

//go:linkname Fn18137 github.com/syumai/phpwasm2go/p100.Fn18137
func Fn18137(*base.Module, int32, int32) int32

//go:linkname Fn18147 github.com/syumai/phpwasm2go/p145.Fn18147
func Fn18147(*base.Module, int32, int32, int32) int32

//go:linkname Fn18153 github.com/syumai/phpwasm2go/p148.Fn18153
func Fn18153(*base.Module, int32, int32) int32

//go:linkname Fn18173 github.com/syumai/phpwasm2go/p151.Fn18173
func Fn18173(*base.Module, int32)

//go:linkname Fn18177 github.com/syumai/phpwasm2go/p151.Fn18177
func Fn18177(*base.Module, int32)

//go:linkname Fn18178 github.com/syumai/phpwasm2go/p151.Fn18178
func Fn18178(*base.Module, int32) int32

//go:linkname Fn18216 github.com/syumai/phpwasm2go/p151.Fn18216
func Fn18216(*base.Module, int32)

//go:linkname Fn20722 github.com/syumai/phpwasm2go/p147.Fn20722
func Fn20722(*base.Module, int32, int32, int32) int32

//go:linkname Fn20724 github.com/syumai/phpwasm2go/p151.Fn20724
func Fn20724(*base.Module, int32, int32)

//go:linkname Fn20727 github.com/syumai/phpwasm2go/p132.Fn20727
func Fn20727(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20780 github.com/syumai/phpwasm2go/p138.Fn20780
func Fn20780(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20781 github.com/syumai/phpwasm2go/p116.Fn20781
func Fn20781(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20787 github.com/syumai/phpwasm2go/p141.Fn20787
func Fn20787(*base.Module, int32, int32, int32) int32

//go:linkname Fn20796 github.com/syumai/phpwasm2go/p139.Fn20796
func Fn20796(*base.Module, int32, int32) int32

//go:linkname Fn20797 github.com/syumai/phpwasm2go/p148.Fn20797
func Fn20797(*base.Module, int32, int32) int32

//go:linkname Fn20798 github.com/syumai/phpwasm2go/p146.Fn20798
func Fn20798(*base.Module, int32, int32) int32

//go:linkname Fn20800 github.com/syumai/phpwasm2go/p138.Fn20800
func Fn20800(*base.Module, int32, int32) int32

//go:linkname Fn20804 github.com/syumai/phpwasm2go/p150.Fn20804
func Fn20804(*base.Module, int32, int32, int32) int32

//go:linkname Fn20805 github.com/syumai/phpwasm2go/p127.Fn20805
func Fn20805(*base.Module, int32, int32) int32

//go:linkname Fn20806 github.com/syumai/phpwasm2go/p148.Fn20806
func Fn20806(*base.Module, int32, int32)

//go:linkname Fn20807 github.com/syumai/phpwasm2go/p149.Fn20807
func Fn20807(*base.Module, int32)

//go:linkname Fn20813 github.com/syumai/phpwasm2go/p142.Fn20813
func Fn20813(*base.Module, int32, int32) int32

//go:linkname Fn20817 github.com/syumai/phpwasm2go/p103.Fn20817
func Fn20817(*base.Module, int32, int32, int32) int32

//go:linkname Fn20826 github.com/syumai/phpwasm2go/p143.Fn20826
func Fn20826(*base.Module, int32, int32, int32) int32

//go:linkname Fn20952 github.com/syumai/phpwasm2go/p146.Fn20952
func Fn20952(*base.Module, int32, int32) int32

//go:linkname Fn20953 github.com/syumai/phpwasm2go/p139.Fn20953
func Fn20953(*base.Module, int32, int32) int32

//go:linkname Fn20956 github.com/syumai/phpwasm2go/p133.Fn20956
func Fn20956(*base.Module, int32, int32)

//go:linkname Fn21020 github.com/syumai/phpwasm2go/p105.Fn21020
func Fn21020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21021 github.com/syumai/phpwasm2go/p86.Fn21021
func Fn21021(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21022 github.com/syumai/phpwasm2go/p93.Fn21022
func Fn21022(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21581 github.com/syumai/phpwasm2go/p116.Fn21581
func Fn21581(*base.Module, int32, int32) int32

//go:linkname Fn21606 github.com/syumai/phpwasm2go/p149.Fn21606
func Fn21606(*base.Module, int32, int32) int32

//go:linkname Fn21607 github.com/syumai/phpwasm2go/p150.Fn21607
func Fn21607(*base.Module, int32)

//go:linkname Fn21631 github.com/syumai/phpwasm2go/p123.Fn21631
func Fn21631(*base.Module, int32, int32, int32) int32

//go:linkname Fn21638 github.com/syumai/phpwasm2go/p152.Fn21638
func Fn21638(*base.Module)

//go:linkname Fn21648 github.com/syumai/phpwasm2go/p141.Fn21648
func Fn21648(*base.Module, int32, int32) int32

//go:linkname Fn21667 github.com/syumai/phpwasm2go/p136.Fn21667
func Fn21667(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21669 github.com/syumai/phpwasm2go/p136.Fn21669
func Fn21669(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21671 github.com/syumai/phpwasm2go/p140.Fn21671
func Fn21671(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21672 github.com/syumai/phpwasm2go/p138.Fn21672
func Fn21672(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21674 github.com/syumai/phpwasm2go/p132.Fn21674
func Fn21674(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21680 github.com/syumai/phpwasm2go/p8.Fn21680
func Fn21680(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21681 github.com/syumai/phpwasm2go/p8.Fn21681
func Fn21681(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21682 github.com/syumai/phpwasm2go/p8.Fn21682
func Fn21682(*base.Module, int32, int32, int32)

//go:linkname Fn21716 github.com/syumai/phpwasm2go/p34.Fn21716
func Fn21716(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21738 github.com/syumai/phpwasm2go/p119.Fn21738
func Fn21738(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21765 github.com/syumai/phpwasm2go/p111.Fn21765
func Fn21765(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21778 github.com/syumai/phpwasm2go/p145.Fn21778
func Fn21778(*base.Module, int32) int32

//go:linkname Fn21814 github.com/syumai/phpwasm2go/p122.Fn21814
func Fn21814(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21815 github.com/syumai/phpwasm2go/p114.Fn21815
func Fn21815(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21816 github.com/syumai/phpwasm2go/p53.Fn21816
func Fn21816(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p123.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21950 github.com/syumai/phpwasm2go/p144.Fn21950
func Fn21950(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21953 github.com/syumai/phpwasm2go/p107.Fn21953
func Fn21953(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21976 github.com/syumai/phpwasm2go/p55.Fn21976
func Fn21976(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p146.Fn21985
func Fn21985(*base.Module, int32) int32

//go:linkname Fn21989 github.com/syumai/phpwasm2go/p5.Fn21989
func Fn21989(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21990 github.com/syumai/phpwasm2go/p150.Fn21990
func Fn21990(*base.Module, int32, int32) int32

//go:linkname Fn21993 github.com/syumai/phpwasm2go/p148.Fn21993
func Fn21993(*base.Module, int32) int32

//go:linkname Fn22031 github.com/syumai/phpwasm2go/p5.Fn22031
func Fn22031(*base.Module, int32) int32

//go:linkname Fn22032 github.com/syumai/phpwasm2go/p5.Fn22032
func Fn22032(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22041 github.com/syumai/phpwasm2go/p151.Fn22041
func Fn22041(*base.Module, int32)

//go:linkname Fn22042 github.com/syumai/phpwasm2go/p144.Fn22042
func Fn22042(*base.Module, int32, int32) int32

//go:linkname Fn22051 github.com/syumai/phpwasm2go/p132.Fn22051
func Fn22051(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22053 github.com/syumai/phpwasm2go/p95.Fn22053
func Fn22053(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22152 github.com/syumai/phpwasm2go/p143.Fn22152
func Fn22152(*base.Module, int32, int32) int32

//go:linkname Fn22411 github.com/syumai/phpwasm2go/p117.Fn22411
func Fn22411(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22550 github.com/syumai/phpwasm2go/p140.Fn22550
func Fn22550(*base.Module, int32, int32)

//go:linkname Fn22770 github.com/syumai/phpwasm2go/p148.Fn22770
func Fn22770(*base.Module, int32)

//go:linkname Fn22775 github.com/syumai/phpwasm2go/p144.Fn22775
func Fn22775(*base.Module, int32, int32, int32) int32

//go:linkname Fn22779 github.com/syumai/phpwasm2go/p95.Fn22779
func Fn22779(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22782 github.com/syumai/phpwasm2go/p135.Fn22782
func Fn22782(*base.Module, int32)

//go:linkname Fn22788 github.com/syumai/phpwasm2go/p125.Fn22788
func Fn22788(*base.Module, int32, int32, int32) int32

//go:linkname Fn22794 github.com/syumai/phpwasm2go/p151.Fn22794
func Fn22794(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22798 github.com/syumai/phpwasm2go/p125.Fn22798
func Fn22798(*base.Module, int32, int32) int32

//go:linkname Fn22873 github.com/syumai/phpwasm2go/p140.Fn22873
func Fn22873(*base.Module, int32)

//go:linkname Fn23043 github.com/syumai/phpwasm2go/p142.Fn23043
func Fn23043(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23179 github.com/syumai/phpwasm2go/p134.Fn23179
func Fn23179(*base.Module, int32, int32) int32

//go:linkname Fn23288 github.com/syumai/phpwasm2go/p147.Fn23288
func Fn23288(*base.Module, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p146.Fn23372
func Fn23372(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p136.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn26203 github.com/syumai/phpwasm2go/p73.Fn26203
func Fn26203(*base.Module, float64, float64) float64

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32
