//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn108 github.com/syumai/phpwasm2go/p131.Fn108
func Fn108(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/phpwasm2go/p41.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn282 github.com/syumai/phpwasm2go/p116.Fn282
func Fn282(*base.Module, int32, int32, int32) int32

//go:linkname Fn284 github.com/syumai/phpwasm2go/p97.Fn284
func Fn284(*base.Module, int32, int32, int32)

//go:linkname Fn332 github.com/syumai/phpwasm2go/p101.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn342 github.com/syumai/phpwasm2go/p135.Fn342
func Fn342(*base.Module, int32, int32) int32

//go:linkname Fn417 github.com/syumai/phpwasm2go/p134.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p138.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn422 github.com/syumai/phpwasm2go/p134.Fn422
func Fn422(*base.Module, int32, int32, float64, int32)

//go:linkname Fn781 github.com/syumai/phpwasm2go/p137.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p132.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p132.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p55.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p93.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1394 github.com/syumai/phpwasm2go/p131.Fn1394
func Fn1394(*base.Module, int32, int32) int32

//go:linkname Fn1948 github.com/syumai/phpwasm2go/p112.Fn1948
func Fn1948(*base.Module, int32, int32, int32) int32

//go:linkname Fn2104 github.com/syumai/phpwasm2go/p134.Fn2104
func Fn2104(*base.Module, int32, int32) int32

//go:linkname Fn3200 github.com/syumai/phpwasm2go/p129.Fn3200
func Fn3200(*base.Module, int32, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/phpwasm2go/p126.Fn4555
func Fn4555(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4980 github.com/syumai/phpwasm2go/p137.Fn4980
func Fn4980(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn21357 github.com/syumai/phpwasm2go/p133.Fn21357
func Fn21357(*base.Module, int32, int32)

//go:linkname Fn21358 github.com/syumai/phpwasm2go/p10.Fn21358
func Fn21358(*base.Module, int32, int32)

//go:linkname Fn21363 github.com/syumai/phpwasm2go/p114.Fn21363
func Fn21363(*base.Module, int64) int32

//go:linkname Fn21364 github.com/syumai/phpwasm2go/p133.Fn21364
func Fn21364(*base.Module, int32)

//go:linkname Fn21365 github.com/syumai/phpwasm2go/p108.Fn21365
func Fn21365(*base.Module, int32, int64) int32

//go:linkname Fn21373 github.com/syumai/phpwasm2go/p118.Fn21373
func Fn21373(*base.Module, int32)

//go:linkname Fn21374 github.com/syumai/phpwasm2go/p104.Fn21374
func Fn21374(*base.Module, int32, int32) int64

//go:linkname Fn21382 github.com/syumai/phpwasm2go/p124.Fn21382
func Fn21382(*base.Module, int32, int32) int32

//go:linkname Fn21404 github.com/syumai/phpwasm2go/p95.Fn21404
func Fn21404(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21409 github.com/syumai/phpwasm2go/p126.Fn21409
func Fn21409(*base.Module, int32) int32

//go:linkname Fn21419 github.com/syumai/phpwasm2go/p135.Fn21419
func Fn21419(*base.Module, int32)

//go:linkname Fn21431 github.com/syumai/phpwasm2go/p106.Fn21431
func Fn21431(*base.Module, int32) int32

//go:linkname Fn21434 github.com/syumai/phpwasm2go/p102.Fn21434
func Fn21434(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21439 github.com/syumai/phpwasm2go/p106.Fn21439
func Fn21439(*base.Module, int32)

//go:linkname Fn21467 github.com/syumai/phpwasm2go/p88.Fn21467
func Fn21467(*base.Module, int32)

//go:linkname Fn21470 github.com/syumai/phpwasm2go/p121.Fn21470
func Fn21470(*base.Module, int32)

//go:linkname Fn21472 github.com/syumai/phpwasm2go/p119.Fn21472
func Fn21472(*base.Module, int32)

//go:linkname Fn21482 github.com/syumai/phpwasm2go/p87.Fn21482
func Fn21482(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn21488 github.com/syumai/phpwasm2go/p128.Fn21488
func Fn21488(*base.Module, int32)

//go:linkname Fn21507 github.com/syumai/phpwasm2go/p74.Fn21507
func Fn21507(*base.Module, int32, int32) int32

//go:linkname Fn21510 github.com/syumai/phpwasm2go/p91.Fn21510
func Fn21510(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21511 github.com/syumai/phpwasm2go/p43.Fn21511
func Fn21511(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21513 github.com/syumai/phpwasm2go/p137.Fn21513
func Fn21513(*base.Module, int32, int32, int32) int32

//go:linkname Fn21516 github.com/syumai/phpwasm2go/p118.Fn21516
func Fn21516(*base.Module, int32) int32

//go:linkname Fn21517 github.com/syumai/phpwasm2go/p128.Fn21517
func Fn21517(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21519 github.com/syumai/phpwasm2go/p108.Fn21519
func Fn21519(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21523 github.com/syumai/phpwasm2go/p48.Fn21523
func Fn21523(*base.Module, int32, int32, int32) int32

//go:linkname Fn21529 github.com/syumai/phpwasm2go/p132.Fn21529
func Fn21529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21530 github.com/syumai/phpwasm2go/p132.Fn21530
func Fn21530(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21531 github.com/syumai/phpwasm2go/p121.Fn21531
func Fn21531(*base.Module, int32, int32, int32) int32

//go:linkname Fn21535 github.com/syumai/phpwasm2go/p10.Fn21535
func Fn21535(*base.Module, int32, int32)

//go:linkname Fn21551 github.com/syumai/phpwasm2go/p57.Fn21551
func Fn21551(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21559 github.com/syumai/phpwasm2go/p98.Fn21559
func Fn21559(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21560 github.com/syumai/phpwasm2go/p65.Fn21560
func Fn21560(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21580 github.com/syumai/phpwasm2go/p77.Fn21580
func Fn21580(*base.Module, int32, int32) int32

//go:linkname Fn21794 github.com/syumai/phpwasm2go/p132.Fn21794
func Fn21794(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21795 github.com/syumai/phpwasm2go/p132.Fn21795
func Fn21795(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21801 github.com/syumai/phpwasm2go/p120.Fn21801
func Fn21801(*base.Module, int32) int32

//go:linkname Fn21925 github.com/syumai/phpwasm2go/p117.Fn21925
func Fn21925(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21926 github.com/syumai/phpwasm2go/p108.Fn21926
func Fn21926(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21927 github.com/syumai/phpwasm2go/p119.Fn21927
func Fn21927(*base.Module, int32, int32, int32)

//go:linkname Fn21928 github.com/syumai/phpwasm2go/p132.Fn21928
func Fn21928(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21929 github.com/syumai/phpwasm2go/p92.Fn21929
func Fn21929(*base.Module, int32, int32) int32

//go:linkname Fn21931 github.com/syumai/phpwasm2go/p133.Fn21931
func Fn21931(*base.Module, int32, int32, int32)

//go:linkname Fn21932 github.com/syumai/phpwasm2go/p133.Fn21932
func Fn21932(*base.Module, int32, int32) int32

//go:linkname Fn21933 github.com/syumai/phpwasm2go/p132.Fn21933
func Fn21933(*base.Module, int32, int32, int32) int32

//go:linkname Fn21934 github.com/syumai/phpwasm2go/p135.Fn21934
func Fn21934(*base.Module, int32, int32)

//go:linkname Fn21943 github.com/syumai/phpwasm2go/p134.Fn21943
func Fn21943(*base.Module, int32, int32)

//go:linkname Fn21947 github.com/syumai/phpwasm2go/p37.Fn21947
func Fn21947(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21960 github.com/syumai/phpwasm2go/p70.Fn21960
func Fn21960(*base.Module, int32, int32) int32

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p37.Fn21966
func Fn21966(*base.Module, int32, int32, int32) int32

//go:linkname Fn21996 github.com/syumai/phpwasm2go/p135.Fn21996
func Fn21996(*base.Module, int32, int32)

//go:linkname Fn22009 github.com/syumai/phpwasm2go/p60.Fn22009
func Fn22009(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22012 github.com/syumai/phpwasm2go/p136.Fn22012
func Fn22012(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22034 github.com/syumai/phpwasm2go/p116.Fn22034
func Fn22034(*base.Module, int32, int32)

//go:linkname Fn22035 github.com/syumai/phpwasm2go/p75.Fn22035
func Fn22035(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22036 github.com/syumai/phpwasm2go/p96.Fn22036
func Fn22036(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22037 github.com/syumai/phpwasm2go/p110.Fn22037
func Fn22037(*base.Module, int32, int32) int32

//go:linkname Fn22044 github.com/syumai/phpwasm2go/p135.Fn22044
func Fn22044(*base.Module, int32, int32, int32)

//go:linkname Fn22056 github.com/syumai/phpwasm2go/p128.Fn22056
func Fn22056(*base.Module, int32, int32, int32) int32

//go:linkname Fn22063 github.com/syumai/phpwasm2go/p111.Fn22063
func Fn22063(*base.Module, int32, int32)

//go:linkname Fn22064 github.com/syumai/phpwasm2go/p122.Fn22064
func Fn22064(*base.Module, int32, int32)

//go:linkname Fn22065 github.com/syumai/phpwasm2go/p129.Fn22065
func Fn22065(*base.Module, int32, int32)

//go:linkname Fn22066 github.com/syumai/phpwasm2go/p124.Fn22066
func Fn22066(*base.Module, int32, int64)

//go:linkname Fn22068 github.com/syumai/phpwasm2go/p123.Fn22068
func Fn22068(*base.Module, int32, int32)

//go:linkname Fn22069 github.com/syumai/phpwasm2go/p99.Fn22069
func Fn22069(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22070 github.com/syumai/phpwasm2go/p129.Fn22070
func Fn22070(*base.Module, int32, int32, int32)

//go:linkname Fn22071 github.com/syumai/phpwasm2go/p103.Fn22071
func Fn22071(*base.Module, int32, int32, int32) int32

//go:linkname Fn22073 github.com/syumai/phpwasm2go/p120.Fn22073
func Fn22073(*base.Module, int32, int32, int32)

//go:linkname Fn22074 github.com/syumai/phpwasm2go/p58.Fn22074
func Fn22074(*base.Module, int32, int32, int32, int32)

//go:linkname Fn22075 github.com/syumai/phpwasm2go/p79.Fn22075
func Fn22075(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22076 github.com/syumai/phpwasm2go/p71.Fn22076
func Fn22076(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22116 github.com/syumai/phpwasm2go/p108.Fn22116
func Fn22116(*base.Module, int32, int32, int32)

//go:linkname Fn23705 github.com/syumai/phpwasm2go/p110.Fn23705
func Fn23705(*base.Module, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23720 github.com/syumai/phpwasm2go/p123.Fn23720
func Fn23720(*base.Module, int32, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)
