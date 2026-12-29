//go:build !arm64 && !amd64

package p5

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn8272 github.com/syumai/phpwasm2go/p102.Fn8272
func Fn8272(*base.Module, int32, int32) int32

//go:linkname Fn8284 github.com/syumai/phpwasm2go/p105.Fn8284
func Fn8284(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8289 github.com/syumai/phpwasm2go/p151.Fn8289
func Fn8289(*base.Module, int32) int32

//go:linkname Fn9527 github.com/syumai/phpwasm2go/p124.Fn9527
func Fn9527(*base.Module, int32)

//go:linkname Fn9575 github.com/syumai/phpwasm2go/p127.Fn9575
func Fn9575(*base.Module, int32) int32

//go:linkname Fn9745 github.com/syumai/phpwasm2go/p148.Fn9745
func Fn9745(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9960 github.com/syumai/phpwasm2go/p126.Fn9960
func Fn9960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11500 github.com/syumai/phpwasm2go/p93.Fn11500
func Fn11500(*base.Module, int32)

//go:linkname Fn11806 github.com/syumai/phpwasm2go/p150.Fn11806
func Fn11806(*base.Module, int32, int32) int32

//go:linkname Fn11966 github.com/syumai/phpwasm2go/p136.Fn11966
func Fn11966(*base.Module, int32, int32, int32) int32

//go:linkname Fn11968 github.com/syumai/phpwasm2go/p128.Fn11968
func Fn11968(*base.Module, int32, float64, int32, int32)

//go:linkname Fn12037 github.com/syumai/phpwasm2go/p144.Fn12037
func Fn12037(*base.Module, int32)

//go:linkname Fn12087 github.com/syumai/phpwasm2go/p150.Fn12087
func Fn12087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12106 github.com/syumai/phpwasm2go/p148.Fn12106
func Fn12106(*base.Module, int32, int32, int32)

//go:linkname Fn21835 github.com/syumai/phpwasm2go/p151.Fn21835
func Fn21835(*base.Module, int32)

//go:linkname Fn21870 github.com/syumai/phpwasm2go/p141.Fn21870
func Fn21870(*base.Module, int32, int32)

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p147.Fn21878
func Fn21878(*base.Module, int32, int32, int32) int32

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p123.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p138.Fn21881
func Fn21881(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p144.Fn21882
func Fn21882(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21883 github.com/syumai/phpwasm2go/p149.Fn21883
func Fn21883(*base.Module, int32) int32

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p139.Fn21884
func Fn21884(*base.Module, int32, int32) int32

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p149.Fn21885
func Fn21885(*base.Module, int32)

//go:linkname Fn21935 github.com/syumai/phpwasm2go/p151.Fn21935
func Fn21935(*base.Module, int32) int32

//go:linkname Fn21942 github.com/syumai/phpwasm2go/p149.Fn21942
func Fn21942(*base.Module, int32) int32

//go:linkname Fn21944 github.com/syumai/phpwasm2go/p148.Fn21944
func Fn21944(*base.Module, int32) int32

//go:linkname Fn21946 github.com/syumai/phpwasm2go/p146.Fn21946
func Fn21946(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21970 github.com/syumai/phpwasm2go/p151.Fn21970
func Fn21970(*base.Module, int32) int32

//go:linkname Fn21972 github.com/syumai/phpwasm2go/p94.Fn21972
func Fn21972(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p123.Fn21981
func Fn21981(*base.Module, int32, int32) int32

//go:linkname Fn21985 github.com/syumai/phpwasm2go/p146.Fn21985
func Fn21985(*base.Module, int32) int32

//go:linkname Fn21988 github.com/syumai/phpwasm2go/p143.Fn21988
func Fn21988(*base.Module, int32)

//go:linkname Fn21991 github.com/syumai/phpwasm2go/p149.Fn21991
func Fn21991(*base.Module, int32, int32) int32

//go:linkname Fn21993 github.com/syumai/phpwasm2go/p148.Fn21993
func Fn21993(*base.Module, int32) int32

//go:linkname Fn21997 github.com/syumai/phpwasm2go/p144.Fn21997
func Fn21997(*base.Module, int32, int32, int32) int32

//go:linkname Fn21999 github.com/syumai/phpwasm2go/p74.Fn21999
func Fn21999(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22001 github.com/syumai/phpwasm2go/p120.Fn22001
func Fn22001(*base.Module, int32, int32) int32

//go:linkname Fn22012 github.com/syumai/phpwasm2go/p55.Fn22012
func Fn22012(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22022 github.com/syumai/phpwasm2go/p129.Fn22022
func Fn22022(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22027 github.com/syumai/phpwasm2go/p132.Fn22027
func Fn22027(*base.Module, int32) int32

//go:linkname Fn22029 github.com/syumai/phpwasm2go/p127.Fn22029
func Fn22029(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22030 github.com/syumai/phpwasm2go/p32.Fn22030
func Fn22030(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22038 github.com/syumai/phpwasm2go/p117.Fn22038
func Fn22038(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22040 github.com/syumai/phpwasm2go/p116.Fn22040
func Fn22040(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22041 github.com/syumai/phpwasm2go/p151.Fn22041
func Fn22041(*base.Module, int32)

//go:linkname Fn22042 github.com/syumai/phpwasm2go/p144.Fn22042
func Fn22042(*base.Module, int32, int32) int32

//go:linkname Fn22550 github.com/syumai/phpwasm2go/p140.Fn22550
func Fn22550(*base.Module, int32, int32)

//go:linkname Fn22748 github.com/syumai/phpwasm2go/p149.Fn22748
func Fn22748(*base.Module, int32) int32

//go:linkname Fn22762 github.com/syumai/phpwasm2go/p147.Fn22762
func Fn22762(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22768 github.com/syumai/phpwasm2go/p149.Fn22768
func Fn22768(*base.Module, int32)

//go:linkname Fn22770 github.com/syumai/phpwasm2go/p148.Fn22770
func Fn22770(*base.Module, int32)

//go:linkname Fn22771 github.com/syumai/phpwasm2go/p149.Fn22771
func Fn22771(*base.Module, int32, int32) int32

//go:linkname Fn22775 github.com/syumai/phpwasm2go/p144.Fn22775
func Fn22775(*base.Module, int32, int32, int32) int32

//go:linkname Fn22777 github.com/syumai/phpwasm2go/p151.Fn22777
func Fn22777(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22779 github.com/syumai/phpwasm2go/p95.Fn22779
func Fn22779(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22780 github.com/syumai/phpwasm2go/p134.Fn22780
func Fn22780(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22782 github.com/syumai/phpwasm2go/p135.Fn22782
func Fn22782(*base.Module, int32)

//go:linkname Fn22787 github.com/syumai/phpwasm2go/p126.Fn22787
func Fn22787(*base.Module, int32, int32) int32

//go:linkname Fn22789 github.com/syumai/phpwasm2go/p151.Fn22789
func Fn22789(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22792 github.com/syumai/phpwasm2go/p151.Fn22792
func Fn22792(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22812 github.com/syumai/phpwasm2go/p96.Fn22812
func Fn22812(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22817 github.com/syumai/phpwasm2go/p128.Fn22817
func Fn22817(*base.Module, int32, int32, int32)

//go:linkname Fn22824 github.com/syumai/phpwasm2go/p96.Fn22824
func Fn22824(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn22842 github.com/syumai/phpwasm2go/p133.Fn22842
func Fn22842(*base.Module, int32) int32

//go:linkname Fn22843 github.com/syumai/phpwasm2go/p128.Fn22843
func Fn22843(*base.Module, int32, int32, int32) int32

//go:linkname Fn22844 github.com/syumai/phpwasm2go/p134.Fn22844
func Fn22844(*base.Module, int32, int32) int32

//go:linkname Fn22855 github.com/syumai/phpwasm2go/p94.Fn22855
func Fn22855(*base.Module, int32, int32, int32) int32

//go:linkname Fn22856 github.com/syumai/phpwasm2go/p107.Fn22856
func Fn22856(*base.Module, int32, int32, int32) int32

//go:linkname Fn22857 github.com/syumai/phpwasm2go/p131.Fn22857
func Fn22857(*base.Module, int32, int32, int32) int32

//go:linkname Fn22858 github.com/syumai/phpwasm2go/p130.Fn22858
func Fn22858(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22873 github.com/syumai/phpwasm2go/p140.Fn22873
func Fn22873(*base.Module, int32)

//go:linkname Fn23005 github.com/syumai/phpwasm2go/p147.Fn23005
func Fn23005(*base.Module, int32)

//go:linkname Fn23015 github.com/syumai/phpwasm2go/p122.Fn23015
func Fn23015(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23016 github.com/syumai/phpwasm2go/p150.Fn23016
func Fn23016(*base.Module, int32, int32) int32

//go:linkname Fn23022 github.com/syumai/phpwasm2go/p147.Fn23022
func Fn23022(*base.Module, int32) int32

//go:linkname Fn23024 github.com/syumai/phpwasm2go/p147.Fn23024
func Fn23024(*base.Module, int32, int32)

//go:linkname Fn23061 github.com/syumai/phpwasm2go/p143.Fn23061
func Fn23061(*base.Module, int32, int32)

//go:linkname Fn23075 github.com/syumai/phpwasm2go/p151.Fn23075
func Fn23075(*base.Module, int32)

//go:linkname Fn23139 github.com/syumai/phpwasm2go/p140.Fn23139
func Fn23139(*base.Module, int32)

//go:linkname Fn23140 github.com/syumai/phpwasm2go/p115.Fn23140
func Fn23140(*base.Module, int32, int32, int32) int32

//go:linkname Fn23141 github.com/syumai/phpwasm2go/p138.Fn23141
func Fn23141(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23159 github.com/syumai/phpwasm2go/p115.Fn23159
func Fn23159(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn23184 github.com/syumai/phpwasm2go/p108.Fn23184
func Fn23184(*base.Module, int32, int32, int32)

//go:linkname Fn23185 github.com/syumai/phpwasm2go/p143.Fn23185
func Fn23185(*base.Module, int32)

//go:linkname Fn23192 github.com/syumai/phpwasm2go/p129.Fn23192
func Fn23192(*base.Module, int32, int32, int32) int32

//go:linkname Fn23208 github.com/syumai/phpwasm2go/p97.Fn23208
func Fn23208(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23215 github.com/syumai/phpwasm2go/p112.Fn23215
func Fn23215(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23271 github.com/syumai/phpwasm2go/p150.Fn23271
func Fn23271(*base.Module, int32) int32

//go:linkname Fn23281 github.com/syumai/phpwasm2go/p150.Fn23281
func Fn23281(*base.Module, int32, int32, int32)

//go:linkname Fn23285 github.com/syumai/phpwasm2go/p146.Fn23285
func Fn23285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23369 github.com/syumai/phpwasm2go/p146.Fn23369
func Fn23369(*base.Module, int32, int32) int32

//go:linkname Fn23370 github.com/syumai/phpwasm2go/p144.Fn23370
func Fn23370(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn23372 github.com/syumai/phpwasm2go/p146.Fn23372
func Fn23372(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23373 github.com/syumai/phpwasm2go/p143.Fn23373
func Fn23373(*base.Module, int32) int32

//go:linkname Fn23378 github.com/syumai/phpwasm2go/p137.Fn23378
func Fn23378(*base.Module, int32, int32, int32)

//go:linkname Fn23379 github.com/syumai/phpwasm2go/p136.Fn23379
func Fn23379(*base.Module, int32, int32, int32)

//go:linkname Fn23381 github.com/syumai/phpwasm2go/p144.Fn23381
func Fn23381(*base.Module, int32, int32, int32)

//go:linkname Fn23382 github.com/syumai/phpwasm2go/p124.Fn23382
func Fn23382(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23384 github.com/syumai/phpwasm2go/p141.Fn23384
func Fn23384(*base.Module, int32, int32)

//go:linkname Fn23387 github.com/syumai/phpwasm2go/p134.Fn23387
func Fn23387(*base.Module, int32, int32) int32

//go:linkname Fn23391 github.com/syumai/phpwasm2go/p147.Fn23391
func Fn23391(*base.Module, int32, int32, int32)

//go:linkname Fn26130 github.com/syumai/phpwasm2go/p141.Fn26130
func Fn26130(*base.Module, int32) int32

//go:linkname Fn26176 github.com/syumai/phpwasm2go/p79.Fn26176
func Fn26176(*base.Module, int32, int32) int32

//go:linkname Fn26275 github.com/syumai/phpwasm2go/p149.Fn26275
func Fn26275(*base.Module, int32, int32, int32) int32

//go:linkname Fn26278 github.com/syumai/phpwasm2go/p120.Fn26278
func Fn26278(*base.Module, int32, int32) int32

//go:linkname Fn26279 github.com/syumai/phpwasm2go/p121.Fn26279
func Fn26279(*base.Module, int32, int32) int32

//go:linkname Fn26280 github.com/syumai/phpwasm2go/p146.Fn26280
func Fn26280(*base.Module, int32, int32) int32

//go:linkname Fn26281 github.com/syumai/phpwasm2go/p120.Fn26281
func Fn26281(*base.Module, int32, int32) int32

//go:linkname Fn26287 github.com/syumai/phpwasm2go/p135.Fn26287
func Fn26287(*base.Module, int32) int32

//go:linkname Fn26296 github.com/syumai/phpwasm2go/p72.Fn26296
func Fn26296(*base.Module, int32, int32) int32

//go:linkname Fn26301 github.com/syumai/phpwasm2go/p66.Fn26301
func Fn26301(*base.Module, int32)

//go:linkname Fn26479 github.com/syumai/phpwasm2go/p126.Fn26479
func Fn26479(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26486 github.com/syumai/phpwasm2go/p145.Fn26486
func Fn26486(*base.Module, int32, int32, int32, int32, int32) int32
