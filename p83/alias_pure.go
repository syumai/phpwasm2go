//go:build !arm64 && !amd64

package p83

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn101 github.com/syumai/phpwasm2go/p123.Fn101
func Fn101(*base.Module, int32, int32, int32) int32

//go:linkname Fn102 github.com/syumai/phpwasm2go/p123.Fn102
func Fn102(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn312 github.com/syumai/phpwasm2go/p136.Fn312
func Fn312(*base.Module, int32)

//go:linkname Fn323 github.com/syumai/phpwasm2go/p42.Fn323
func Fn323(*base.Module, float64, int32, int32, int32, int32, int32) int32

//go:linkname Fn524 github.com/syumai/phpwasm2go/p63.Fn524
func Fn524(*base.Module, int32, int32, int32) int32

//go:linkname Fn545 github.com/syumai/phpwasm2go/p132.Fn545
func Fn545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn686 github.com/syumai/phpwasm2go/p28.Fn686
func Fn686(*base.Module, int32) int32

//go:linkname Fn690 github.com/syumai/phpwasm2go/p124.Fn690
func Fn690(*base.Module, int32, int32)

//go:linkname Fn691 github.com/syumai/phpwasm2go/p112.Fn691
func Fn691(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn696 github.com/syumai/phpwasm2go/p86.Fn696
func Fn696(*base.Module, int32, int32, int32)

//go:linkname Fn697 github.com/syumai/phpwasm2go/p138.Fn697
func Fn697(*base.Module, int32, int32, int32)

//go:linkname Fn698 github.com/syumai/phpwasm2go/p138.Fn698
func Fn698(*base.Module, int32, int32, int32)

//go:linkname Fn703 github.com/syumai/phpwasm2go/p138.Fn703
func Fn703(*base.Module, int32)

//go:linkname Fn708 github.com/syumai/phpwasm2go/p136.Fn708
func Fn708(*base.Module, int32, int32) int32

//go:linkname Fn712 github.com/syumai/phpwasm2go/p136.Fn712
func Fn712(*base.Module, int32, int32) int32

//go:linkname Fn713 github.com/syumai/phpwasm2go/p136.Fn713
func Fn713(*base.Module, int32, int32) int32

//go:linkname Fn715 github.com/syumai/phpwasm2go/p135.Fn715
func Fn715(*base.Module, int32, int32, int32) int32

//go:linkname Fn718 github.com/syumai/phpwasm2go/p134.Fn718
func Fn718(*base.Module, int32, int32) float64

//go:linkname Fn721 github.com/syumai/phpwasm2go/p136.Fn721
func Fn721(*base.Module, int32, int32) int32

//go:linkname Fn722 github.com/syumai/phpwasm2go/p132.Fn722
func Fn722(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn723 github.com/syumai/phpwasm2go/p138.Fn723
func Fn723(*base.Module, int32, int32, int32) int32

//go:linkname Fn726 github.com/syumai/phpwasm2go/p133.Fn726
func Fn726(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn727 github.com/syumai/phpwasm2go/p129.Fn727
func Fn727(*base.Module, int32)

//go:linkname Fn728 github.com/syumai/phpwasm2go/p138.Fn728
func Fn728(*base.Module, int32, int32, int32) int32

//go:linkname Fn737 github.com/syumai/phpwasm2go/p100.Fn737
func Fn737(*base.Module, int32, int32) int32

//go:linkname Fn750 github.com/syumai/phpwasm2go/p136.Fn750
func Fn750(*base.Module, int32, int32, float64)

//go:linkname Fn755 github.com/syumai/phpwasm2go/p135.Fn755
func Fn755(*base.Module, int32, int32)

//go:linkname Fn800 github.com/syumai/phpwasm2go/p136.Fn800
func Fn800(*base.Module, int32, int32)

//go:linkname Fn972 github.com/syumai/phpwasm2go/p133.Fn972
func Fn972(*base.Module, int64, int32, int32, int32, int32) int32

//go:linkname Fn975 github.com/syumai/phpwasm2go/p129.Fn975
func Fn975(*base.Module, int32, int64)

//go:linkname Fn978 github.com/syumai/phpwasm2go/p136.Fn978
func Fn978(*base.Module, int32, int64)

//go:linkname Fn993 github.com/syumai/phpwasm2go/p62.Fn993
func Fn993(*base.Module, int32, int32)

//go:linkname Fn996 github.com/syumai/phpwasm2go/p137.Fn996
func Fn996(*base.Module, int32)

//go:linkname Fn1054 github.com/syumai/phpwasm2go/p1.Fn1054
func Fn1054(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1146 github.com/syumai/phpwasm2go/p133.Fn1146
func Fn1146(*base.Module, int32)

//go:linkname Fn1154 github.com/syumai/phpwasm2go/p125.Fn1154
func Fn1154(*base.Module, int32)

//go:linkname Fn1414 github.com/syumai/phpwasm2go/p137.Fn1414
func Fn1414(*base.Module)

//go:linkname Fn1416 github.com/syumai/phpwasm2go/p137.Fn1416
func Fn1416(*base.Module)

//go:linkname Fn1417 github.com/syumai/phpwasm2go/p111.Fn1417
func Fn1417(*base.Module, int32, int32)

//go:linkname Fn1440 github.com/syumai/phpwasm2go/p118.Fn1440
func Fn1440(*base.Module, int32, int32) int32

//go:linkname Fn1442 github.com/syumai/phpwasm2go/p138.Fn1442
func Fn1442(*base.Module, int32, int32) int32

//go:linkname Fn1470 github.com/syumai/phpwasm2go/p111.Fn1470
func Fn1470(*base.Module, int32)

//go:linkname Fn1897 github.com/syumai/phpwasm2go/p136.Fn1897
func Fn1897(*base.Module, int32) int32

//go:linkname Fn2904 github.com/syumai/phpwasm2go/p49.Fn2904
func Fn2904(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3101 github.com/syumai/phpwasm2go/p121.Fn3101
func Fn3101(*base.Module)

//go:linkname Fn3102 github.com/syumai/phpwasm2go/p78.Fn3102
func Fn3102(*base.Module, int32)

//go:linkname Fn3104 github.com/syumai/phpwasm2go/p131.Fn3104
func Fn3104(*base.Module, int32)

//go:linkname Fn3108 github.com/syumai/phpwasm2go/p134.Fn3108
func Fn3108(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3153 github.com/syumai/phpwasm2go/p133.Fn3153
func Fn3153(*base.Module, int32, int32) int32

//go:linkname Fn3157 github.com/syumai/phpwasm2go/p64.Fn3157
func Fn3157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3158 github.com/syumai/phpwasm2go/p137.Fn3158
func Fn3158(*base.Module) int32

//go:linkname Fn3171 github.com/syumai/phpwasm2go/p78.Fn3171
func Fn3171(*base.Module, int32, int32) int32

//go:linkname Fn3180 github.com/syumai/phpwasm2go/p129.Fn3180
func Fn3180(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3186 github.com/syumai/phpwasm2go/p109.Fn3186
func Fn3186(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3190 github.com/syumai/phpwasm2go/p92.Fn3190
func Fn3190(*base.Module, int32, int32, int32) int32

//go:linkname Fn3196 github.com/syumai/phpwasm2go/p72.Fn3196
func Fn3196(*base.Module, int32, int32) int32

//go:linkname Fn3211 github.com/syumai/phpwasm2go/p71.Fn3211
func Fn3211(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3214 github.com/syumai/phpwasm2go/p136.Fn3214
func Fn3214(*base.Module) int32

//go:linkname Fn3243 github.com/syumai/phpwasm2go/p137.Fn3243
func Fn3243(*base.Module) int32

//go:linkname Fn3250 github.com/syumai/phpwasm2go/p134.Fn3250
func Fn3250(*base.Module) int32

//go:linkname Fn3254 github.com/syumai/phpwasm2go/p37.Fn3254
func Fn3254(*base.Module, int32, int32) int32

//go:linkname Fn3256 github.com/syumai/phpwasm2go/p120.Fn3256
func Fn3256(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3285 github.com/syumai/phpwasm2go/p138.Fn3285
func Fn3285(*base.Module, int32)

//go:linkname Fn3287 github.com/syumai/phpwasm2go/p124.Fn3287
func Fn3287(*base.Module, int32, int32)

//go:linkname Fn3298 github.com/syumai/phpwasm2go/p122.Fn3298
func Fn3298(*base.Module, int32)

//go:linkname Fn3303 github.com/syumai/phpwasm2go/p138.Fn3303
func Fn3303(*base.Module)

//go:linkname Fn3312 github.com/syumai/phpwasm2go/p136.Fn3312
func Fn3312(*base.Module, int32)

//go:linkname Fn3314 github.com/syumai/phpwasm2go/p138.Fn3314
func Fn3314(*base.Module, int32)

//go:linkname Fn3315 github.com/syumai/phpwasm2go/p138.Fn3315
func Fn3315(*base.Module, int32)

//go:linkname Fn3321 github.com/syumai/phpwasm2go/p134.Fn3321
func Fn3321(*base.Module, int32, int32)

//go:linkname Fn3330 github.com/syumai/phpwasm2go/p135.Fn3330
func Fn3330(*base.Module, int32)

//go:linkname Fn3338 github.com/syumai/phpwasm2go/p137.Fn3338
func Fn3338(*base.Module, int32)

//go:linkname Fn3344 github.com/syumai/phpwasm2go/p122.Fn3344
func Fn3344(*base.Module, int32, int32) int32

//go:linkname Fn3539 github.com/syumai/phpwasm2go/p121.Fn3539
func Fn3539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3571 github.com/syumai/phpwasm2go/p128.Fn3571
func Fn3571(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3578 github.com/syumai/phpwasm2go/p101.Fn3578
func Fn3578(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3579 github.com/syumai/phpwasm2go/p137.Fn3579
func Fn3579(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3582 github.com/syumai/phpwasm2go/p113.Fn3582
func Fn3582(*base.Module, int32, int32, int32) int32

//go:linkname Fn3769 github.com/syumai/phpwasm2go/p138.Fn3769
func Fn3769(*base.Module, int32)

//go:linkname Fn3780 github.com/syumai/phpwasm2go/p138.Fn3780
func Fn3780(*base.Module, int32)

//go:linkname Fn4017 github.com/syumai/phpwasm2go/p105.Fn4017
func Fn4017(*base.Module, int32, int32, int32) int32

//go:linkname Fn4018 github.com/syumai/phpwasm2go/p116.Fn4018
func Fn4018(*base.Module, int32, int32, int32) int32

//go:linkname Fn4019 github.com/syumai/phpwasm2go/p117.Fn4019
func Fn4019(*base.Module, int32, int32, int32) int32

//go:linkname Fn4420 github.com/syumai/phpwasm2go/p117.Fn4420
func Fn4420(*base.Module, int32)

//go:linkname Fn4443 github.com/syumai/phpwasm2go/p134.Fn4443
func Fn4443(*base.Module, int32, int32) int32

//go:linkname Fn4474 github.com/syumai/phpwasm2go/p125.Fn4474
func Fn4474(*base.Module, int32, int32, int32) int32

//go:linkname Fn4515 github.com/syumai/phpwasm2go/p135.Fn4515
func Fn4515(*base.Module, int32, int32, int32)

//go:linkname Fn4517 github.com/syumai/phpwasm2go/p136.Fn4517
func Fn4517(*base.Module, int32, int32, int32)

//go:linkname Fn4521 github.com/syumai/phpwasm2go/p124.Fn4521
func Fn4521(*base.Module, int32, int32, int32)

//go:linkname Fn4523 github.com/syumai/phpwasm2go/p138.Fn4523
func Fn4523(*base.Module, int32, int32)

//go:linkname Fn4525 github.com/syumai/phpwasm2go/p138.Fn4525
func Fn4525(*base.Module, int32, int32)

//go:linkname Fn4536 github.com/syumai/phpwasm2go/p138.Fn4536
func Fn4536(*base.Module, int32) int32

//go:linkname Fn4549 github.com/syumai/phpwasm2go/p132.Fn4549
func Fn4549(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4552 github.com/syumai/phpwasm2go/p102.Fn4552
func Fn4552(*base.Module, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p126.Fn4554
func Fn4554(*base.Module, int32, int32) int32

//go:linkname Fn4556 github.com/syumai/phpwasm2go/p134.Fn4556
func Fn4556(*base.Module) int32

//go:linkname Fn4565 github.com/syumai/phpwasm2go/p132.Fn4565
func Fn4565(*base.Module, int32)

//go:linkname Fn4584 github.com/syumai/phpwasm2go/p31.Fn4584
func Fn4584(*base.Module, int32) int32

//go:linkname Fn4588 github.com/syumai/phpwasm2go/p105.Fn4588
func Fn4588(*base.Module, int32, int32, int32) int32

//go:linkname Fn4590 github.com/syumai/phpwasm2go/p120.Fn4590
func Fn4590(*base.Module, int32, int32, int32) int32

//go:linkname Fn4601 github.com/syumai/phpwasm2go/p96.Fn4601
func Fn4601(*base.Module, int32, int32, int32) int32

//go:linkname Fn4602 github.com/syumai/phpwasm2go/p89.Fn4602
func Fn4602(*base.Module, int32, int32) int32

//go:linkname Fn4603 github.com/syumai/phpwasm2go/p99.Fn4603
func Fn4603(*base.Module, int32, int32) int32

//go:linkname Fn4604 github.com/syumai/phpwasm2go/p89.Fn4604
func Fn4604(*base.Module, int32, int32, int32) int32

//go:linkname Fn4610 github.com/syumai/phpwasm2go/p95.Fn4610
func Fn4610(*base.Module, int32, int32) int32

//go:linkname Fn4613 github.com/syumai/phpwasm2go/p86.Fn4613
func Fn4613(*base.Module, int32, int32) int32

//go:linkname Fn4616 github.com/syumai/phpwasm2go/p85.Fn4616
func Fn4616(*base.Module, int32)

//go:linkname Fn4681 github.com/syumai/phpwasm2go/p90.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4698 github.com/syumai/phpwasm2go/p131.Fn4698
func Fn4698(*base.Module, int32)

//go:linkname Fn4699 github.com/syumai/phpwasm2go/p131.Fn4699
func Fn4699(*base.Module, int32)

//go:linkname Fn4704 github.com/syumai/phpwasm2go/p80.Fn4704
func Fn4704(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4707 github.com/syumai/phpwasm2go/p136.Fn4707
func Fn4707(*base.Module, float64)

//go:linkname Fn4708 github.com/syumai/phpwasm2go/p136.Fn4708
func Fn4708(*base.Module, float64)

//go:linkname Fn4709 github.com/syumai/phpwasm2go/p100.Fn4709
func Fn4709(*base.Module, int32)

//go:linkname Fn4711 github.com/syumai/phpwasm2go/p93.Fn4711
func Fn4711(*base.Module, int32, int32) int32

//go:linkname Fn4714 github.com/syumai/phpwasm2go/p137.Fn4714
func Fn4714(*base.Module, int32)

//go:linkname Fn4716 github.com/syumai/phpwasm2go/p97.Fn4716
func Fn4716(*base.Module, int32)

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p114.Fn4720
func Fn4720(*base.Module, int32) int32

//go:linkname Fn4722 github.com/syumai/phpwasm2go/p116.Fn4722
func Fn4722(*base.Module, int32) float64

//go:linkname Fn4727 github.com/syumai/phpwasm2go/p134.Fn4727
func Fn4727(*base.Module, int32, int32, int32)

//go:linkname Fn4737 github.com/syumai/phpwasm2go/p123.Fn4737
func Fn4737(*base.Module, int32) int32

//go:linkname Fn4738 github.com/syumai/phpwasm2go/p133.Fn4738
func Fn4738(*base.Module, int32) int32

//go:linkname Fn4754 github.com/syumai/phpwasm2go/p74.Fn4754
func Fn4754(*base.Module, int32, int32) int32

//go:linkname Fn4814 github.com/syumai/phpwasm2go/p121.Fn4814
func Fn4814(*base.Module, int32, int32, int32) int32

//go:linkname Fn4815 github.com/syumai/phpwasm2go/p118.Fn4815
func Fn4815(*base.Module, int32, int32) int32

//go:linkname Fn4816 github.com/syumai/phpwasm2go/p122.Fn4816
func Fn4816(*base.Module, int32, int32, int32) int32

//go:linkname Fn4828 github.com/syumai/phpwasm2go/p130.Fn4828
func Fn4828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4873 github.com/syumai/phpwasm2go/p131.Fn4873
func Fn4873(*base.Module, int32)

//go:linkname Fn4880 github.com/syumai/phpwasm2go/p138.Fn4880
func Fn4880(*base.Module, int32)

//go:linkname Fn4881 github.com/syumai/phpwasm2go/p25.Fn4881
func Fn4881(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/phpwasm2go/p130.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4906 github.com/syumai/phpwasm2go/p126.Fn4906
func Fn4906(*base.Module, int32) int32

//go:linkname Fn4935 github.com/syumai/phpwasm2go/p110.Fn4935
func Fn4935(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4936 github.com/syumai/phpwasm2go/p128.Fn4936
func Fn4936(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn5006 github.com/syumai/phpwasm2go/p127.Fn5006
func Fn5006(*base.Module) int32

//go:linkname Fn5015 github.com/syumai/phpwasm2go/p127.Fn5015
func Fn5015(*base.Module) int32

//go:linkname Fn5026 github.com/syumai/phpwasm2go/p128.Fn5026
func Fn5026(*base.Module, int32)

//go:linkname Fn5030 github.com/syumai/phpwasm2go/p116.Fn5030
func Fn5030(*base.Module, int32) int32

//go:linkname Fn5033 github.com/syumai/phpwasm2go/p132.Fn5033
func Fn5033(*base.Module, int32, int32, int32) int32

//go:linkname Fn5035 github.com/syumai/phpwasm2go/p132.Fn5035
func Fn5035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5039 github.com/syumai/phpwasm2go/p92.Fn5039
func Fn5039(*base.Module, int32) int32

//go:linkname Fn5040 github.com/syumai/phpwasm2go/p132.Fn5040
func Fn5040(*base.Module, int32, int32) int32

//go:linkname Fn5063 github.com/syumai/phpwasm2go/p124.Fn5063
func Fn5063(*base.Module, int32, int32, int32) int32

//go:linkname Fn5074 github.com/syumai/phpwasm2go/p134.Fn5074
func Fn5074(*base.Module, int32) int32

//go:linkname Fn5077 github.com/syumai/phpwasm2go/p134.Fn5077
func Fn5077(*base.Module, int32, int32) int32

//go:linkname Fn5088 github.com/syumai/phpwasm2go/p122.Fn5088
func Fn5088(*base.Module, int32, int32) int32

//go:linkname Fn5269 github.com/syumai/phpwasm2go/p110.Fn5269
func Fn5269(*base.Module, int32, int32)

//go:linkname Fn5270 github.com/syumai/phpwasm2go/p102.Fn5270
func Fn5270(*base.Module, int32, int32)

//go:linkname Fn5316 github.com/syumai/phpwasm2go/p113.Fn5316
func Fn5316(*base.Module, int32) int32

//go:linkname Fn5431 github.com/syumai/phpwasm2go/p128.Fn5431
func Fn5431(*base.Module, int32, int32) int32

//go:linkname Fn5532 github.com/syumai/phpwasm2go/p99.Fn5532
func Fn5532(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5554 github.com/syumai/phpwasm2go/p137.Fn5554
func Fn5554(*base.Module, int32, int32, int32) int32

//go:linkname Fn5573 github.com/syumai/phpwasm2go/p117.Fn5573
func Fn5573(*base.Module, int32, int32)

//go:linkname Fn5583 github.com/syumai/phpwasm2go/p132.Fn5583
func Fn5583(*base.Module, int32) int32

//go:linkname Fn5591 github.com/syumai/phpwasm2go/p131.Fn5591
func Fn5591(*base.Module, int32) int32

//go:linkname Fn5868 github.com/syumai/phpwasm2go/p132.Fn5868
func Fn5868(*base.Module, int32, int32, int32)

//go:linkname Fn5870 github.com/syumai/phpwasm2go/p124.Fn5870
func Fn5870(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5871 github.com/syumai/phpwasm2go/p92.Fn5871
func Fn5871(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5873 github.com/syumai/phpwasm2go/p115.Fn5873
func Fn5873(*base.Module, int32, int32) int32

//go:linkname Fn5876 github.com/syumai/phpwasm2go/p91.Fn5876
func Fn5876(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5880 github.com/syumai/phpwasm2go/p79.Fn5880
func Fn5880(*base.Module, int32, int32, int32)

//go:linkname Fn5915 github.com/syumai/phpwasm2go/p128.Fn5915
func Fn5915(*base.Module, int32, int32, int32) int32

//go:linkname Fn6004 github.com/syumai/phpwasm2go/p125.Fn6004
func Fn6004(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6031 github.com/syumai/phpwasm2go/p92.Fn6031
func Fn6031(*base.Module, int32) int32

//go:linkname Fn6115 github.com/syumai/phpwasm2go/p117.Fn6115
func Fn6115(*base.Module, int32, int32, int32) int32

//go:linkname Fn6265 github.com/syumai/phpwasm2go/p137.Fn6265
func Fn6265(*base.Module, int32) int32

//go:linkname Fn6276 github.com/syumai/phpwasm2go/p132.Fn6276
func Fn6276(*base.Module, int32, int32)

//go:linkname Fn6283 github.com/syumai/phpwasm2go/p138.Fn6283
func Fn6283(*base.Module, int32)

//go:linkname Fn6310 github.com/syumai/phpwasm2go/p135.Fn6310
func Fn6310(*base.Module, int32, int32) int32

//go:linkname Fn6322 github.com/syumai/phpwasm2go/p135.Fn6322
func Fn6322(*base.Module) int32

//go:linkname Fn6323 github.com/syumai/phpwasm2go/p111.Fn6323
func Fn6323(*base.Module) int32

//go:linkname Fn6325 github.com/syumai/phpwasm2go/p132.Fn6325
func Fn6325(*base.Module) int32

//go:linkname Fn6342 github.com/syumai/phpwasm2go/p101.Fn6342
func Fn6342(*base.Module, int32, int32) int32

//go:linkname Fn6354 github.com/syumai/phpwasm2go/p137.Fn6354
func Fn6354(*base.Module, int32, int32, int32) int32

//go:linkname Fn6360 github.com/syumai/phpwasm2go/p132.Fn6360
func Fn6360(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6362 github.com/syumai/phpwasm2go/p99.Fn6362
func Fn6362(*base.Module, int32, int32) int32

//go:linkname Fn6420 github.com/syumai/phpwasm2go/p137.Fn6420
func Fn6420(*base.Module, int32, int32)

//go:linkname Fn6430 github.com/syumai/phpwasm2go/p135.Fn6430
func Fn6430(*base.Module, int32)

//go:linkname Fn6432 github.com/syumai/phpwasm2go/p137.Fn6432
func Fn6432(*base.Module, int32) int32

//go:linkname Fn6440 github.com/syumai/phpwasm2go/p135.Fn6440
func Fn6440(*base.Module, int32) int32

//go:linkname Fn6444 github.com/syumai/phpwasm2go/p109.Fn6444
func Fn6444(*base.Module, int32)

//go:linkname Fn6445 github.com/syumai/phpwasm2go/p119.Fn6445
func Fn6445(*base.Module, int32)

//go:linkname Fn6447 github.com/syumai/phpwasm2go/p86.Fn6447
func Fn6447(*base.Module, int32) int32

//go:linkname Fn6469 github.com/syumai/phpwasm2go/p136.Fn6469
func Fn6469(*base.Module, int32, int32, int32) int32

//go:linkname Fn6473 github.com/syumai/phpwasm2go/p69.Fn6473
func Fn6473(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6474 github.com/syumai/phpwasm2go/p100.Fn6474
func Fn6474(*base.Module, int32, int32, int32) int32

//go:linkname Fn6477 github.com/syumai/phpwasm2go/p100.Fn6477
func Fn6477(*base.Module, int32, int32, int32) int32

//go:linkname Fn6490 github.com/syumai/phpwasm2go/p98.Fn6490
func Fn6490(*base.Module, int32, int32) int32

//go:linkname Fn6491 github.com/syumai/phpwasm2go/p98.Fn6491
func Fn6491(*base.Module, int32, int32) int32

//go:linkname Fn6506 github.com/syumai/phpwasm2go/p116.Fn6506
func Fn6506(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6508 github.com/syumai/phpwasm2go/p113.Fn6508
func Fn6508(*base.Module, int32) int32

//go:linkname Fn6509 github.com/syumai/phpwasm2go/p131.Fn6509
func Fn6509(*base.Module, int32)

//go:linkname Fn6511 github.com/syumai/phpwasm2go/p132.Fn6511
func Fn6511(*base.Module, int32)

//go:linkname Fn6515 github.com/syumai/phpwasm2go/p138.Fn6515
func Fn6515(*base.Module, int32, int32) int32

//go:linkname Fn6518 github.com/syumai/phpwasm2go/p135.Fn6518
func Fn6518(*base.Module, int32, int32) int32

//go:linkname Fn6561 github.com/syumai/phpwasm2go/p130.Fn6561
func Fn6561(*base.Module, int32)

//go:linkname Fn6564 github.com/syumai/phpwasm2go/p106.Fn6564
func Fn6564(*base.Module, int32) int32

//go:linkname Fn6571 github.com/syumai/phpwasm2go/p116.Fn6571
func Fn6571(*base.Module, int32) int32

//go:linkname Fn6581 github.com/syumai/phpwasm2go/p118.Fn6581
func Fn6581(*base.Module, int32) int32

//go:linkname Fn6600 github.com/syumai/phpwasm2go/p136.Fn6600
func Fn6600(*base.Module, int32) int32

//go:linkname Fn6623 github.com/syumai/phpwasm2go/p138.Fn6623
func Fn6623(*base.Module, int32, int32, int32) int32

//go:linkname Fn6666 github.com/syumai/phpwasm2go/p132.Fn6666
func Fn6666(*base.Module, int32, int32, int32)

//go:linkname Fn6668 github.com/syumai/phpwasm2go/p125.Fn6668
func Fn6668(*base.Module, int32, int32, int32) int32

//go:linkname Fn6671 github.com/syumai/phpwasm2go/p40.Fn6671
func Fn6671(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6722 github.com/syumai/phpwasm2go/p138.Fn6722
func Fn6722(*base.Module, int32, int32) int32

//go:linkname Fn6757 github.com/syumai/phpwasm2go/p136.Fn6757
func Fn6757(*base.Module, int32) int32

//go:linkname Fn6922 github.com/syumai/phpwasm2go/p120.Fn6922
func Fn6922(*base.Module, int32, int32, int32) int32

//go:linkname Fn6923 github.com/syumai/phpwasm2go/p94.Fn6923
func Fn6923(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6927 github.com/syumai/phpwasm2go/p41.Fn6927
func Fn6927(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7034 github.com/syumai/phpwasm2go/p89.Fn7034
func Fn7034(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7384 github.com/syumai/phpwasm2go/p131.Fn7384
func Fn7384(*base.Module, int32, int32, int32) int32

//go:linkname Fn7402 github.com/syumai/phpwasm2go/p135.Fn7402
func Fn7402(*base.Module, int32)

//go:linkname Fn7411 github.com/syumai/phpwasm2go/p53.Fn7411
func Fn7411(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7432 github.com/syumai/phpwasm2go/p121.Fn7432
func Fn7432(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7607 github.com/syumai/phpwasm2go/p30.Fn7607
func Fn7607(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7612 github.com/syumai/phpwasm2go/p107.Fn7612
func Fn7612(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7710 github.com/syumai/phpwasm2go/p138.Fn7710
func Fn7710(*base.Module, int32)

//go:linkname Fn7713 github.com/syumai/phpwasm2go/p49.Fn7713
func Fn7713(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7788 github.com/syumai/phpwasm2go/p134.Fn7788
func Fn7788(*base.Module, int32, int32) int32

//go:linkname Fn7789 github.com/syumai/phpwasm2go/p137.Fn7789
func Fn7789(*base.Module, int32, int32)

//go:linkname Fn7869 github.com/syumai/phpwasm2go/p138.Fn7869
func Fn7869(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8040 github.com/syumai/phpwasm2go/p138.Fn8040
func Fn8040(*base.Module, int32)

//go:linkname Fn8239 github.com/syumai/phpwasm2go/p130.Fn8239
func Fn8239(*base.Module) int32

//go:linkname Fn8240 github.com/syumai/phpwasm2go/p138.Fn8240
func Fn8240(*base.Module, int32, int32) int32

//go:linkname Fn8243 github.com/syumai/phpwasm2go/p134.Fn8243
func Fn8243(*base.Module, int32)

//go:linkname Fn8296 github.com/syumai/phpwasm2go/p78.Fn8296
func Fn8296(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8446 github.com/syumai/phpwasm2go/p138.Fn8446
func Fn8446(*base.Module) int32

//go:linkname Fn8447 github.com/syumai/phpwasm2go/p137.Fn8447
func Fn8447(*base.Module, int32)

//go:linkname Fn8502 github.com/syumai/phpwasm2go/p75.Fn8502
func Fn8502(*base.Module, int32) int32

//go:linkname Fn8568 github.com/syumai/phpwasm2go/p136.Fn8568
func Fn8568(*base.Module, int32, int32) int32

//go:linkname Fn8575 github.com/syumai/phpwasm2go/p135.Fn8575
func Fn8575(*base.Module, int32, int32) int32

//go:linkname Fn8576 github.com/syumai/phpwasm2go/p125.Fn8576
func Fn8576(*base.Module, int32, int32) int32

//go:linkname Fn8593 github.com/syumai/phpwasm2go/p136.Fn8593
func Fn8593(*base.Module, int32) int32

//go:linkname Fn8852 github.com/syumai/phpwasm2go/p81.Fn8852
func Fn8852(*base.Module, int32) int32

//go:linkname Fn8859 github.com/syumai/phpwasm2go/p89.Fn8859
func Fn8859(*base.Module, int32, int32) int32

//go:linkname Fn9149 github.com/syumai/phpwasm2go/p114.Fn9149
func Fn9149(*base.Module, int32, int32, int32)

//go:linkname Fn9150 github.com/syumai/phpwasm2go/p70.Fn9150
func Fn9150(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9151 github.com/syumai/phpwasm2go/p76.Fn9151
func Fn9151(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9152 github.com/syumai/phpwasm2go/p79.Fn9152
func Fn9152(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9154 github.com/syumai/phpwasm2go/p88.Fn9154
func Fn9154(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn9288 github.com/syumai/phpwasm2go/p30.Fn9288
func Fn9288(*base.Module, int32, int32, int32)

//go:linkname Fn9289 github.com/syumai/phpwasm2go/p31.Fn9289
func Fn9289(*base.Module, int32, int32, int32)

//go:linkname Fn11509 github.com/syumai/phpwasm2go/p110.Fn11509
func Fn11509(*base.Module, int32)

//go:linkname Fn11512 github.com/syumai/phpwasm2go/p136.Fn11512
func Fn11512(*base.Module, int32) int32

//go:linkname Fn11748 github.com/syumai/phpwasm2go/p99.Fn11748
func Fn11748(*base.Module, int32, int32)

//go:linkname Fn11750 github.com/syumai/phpwasm2go/p19.Fn11750
func Fn11750(*base.Module)

//go:linkname Fn11751 github.com/syumai/phpwasm2go/p19.Fn11751
func Fn11751(*base.Module, int32, int32, int32)

//go:linkname Fn11752 github.com/syumai/phpwasm2go/p19.Fn11752
func Fn11752(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11754 github.com/syumai/phpwasm2go/p19.Fn11754
func Fn11754(*base.Module, int32, int32, int32) int32

//go:linkname Fn11755 github.com/syumai/phpwasm2go/p19.Fn11755
func Fn11755(*base.Module, int32, int32, int32) int32

//go:linkname Fn11758 github.com/syumai/phpwasm2go/p137.Fn11758
func Fn11758(*base.Module, int32, int32, int32)

//go:linkname Fn11835 github.com/syumai/phpwasm2go/p60.Fn11835
func Fn11835(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11986 github.com/syumai/phpwasm2go/p137.Fn11986
func Fn11986(*base.Module, int32) int32

//go:linkname Fn11987 github.com/syumai/phpwasm2go/p137.Fn11987
func Fn11987(*base.Module, int32) int32

//go:linkname Fn11988 github.com/syumai/phpwasm2go/p138.Fn11988
func Fn11988(*base.Module, int32)

//go:linkname Fn12039 github.com/syumai/phpwasm2go/p132.Fn12039
func Fn12039(*base.Module)

//go:linkname Fn12093 github.com/syumai/phpwasm2go/p132.Fn12093
func Fn12093(*base.Module, int32, int32, int32) int32

//go:linkname Fn12094 github.com/syumai/phpwasm2go/p134.Fn12094
func Fn12094(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13134 github.com/syumai/phpwasm2go/p132.Fn13134
func Fn13134(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13135 github.com/syumai/phpwasm2go/p32.Fn13135
func Fn13135(*base.Module, int32, int32) int32

//go:linkname Fn13136 github.com/syumai/phpwasm2go/p127.Fn13136
func Fn13136(*base.Module, int32)

//go:linkname Fn13624 github.com/syumai/phpwasm2go/p138.Fn13624
func Fn13624(*base.Module, int32, int32)

//go:linkname Fn13629 github.com/syumai/phpwasm2go/p114.Fn13629
func Fn13629(*base.Module, int32, int32) int32

//go:linkname Fn13680 github.com/syumai/phpwasm2go/p126.Fn13680
func Fn13680(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13696 github.com/syumai/phpwasm2go/p127.Fn13696
func Fn13696(*base.Module, int32, int32) int32

//go:linkname Fn13697 github.com/syumai/phpwasm2go/p135.Fn13697
func Fn13697(*base.Module, int32, int32) int32

//go:linkname Fn13704 github.com/syumai/phpwasm2go/p137.Fn13704
func Fn13704(*base.Module, int32, int32, int32) int32

//go:linkname Fn13705 github.com/syumai/phpwasm2go/p116.Fn13705
func Fn13705(*base.Module, int32, int32) int32

//go:linkname Fn13706 github.com/syumai/phpwasm2go/p136.Fn13706
func Fn13706(*base.Module, int32, int32)

//go:linkname Fn13707 github.com/syumai/phpwasm2go/p136.Fn13707
func Fn13707(*base.Module, int32)

//go:linkname Fn13717 github.com/syumai/phpwasm2go/p95.Fn13717
func Fn13717(*base.Module, int32, int32, int32) int32

//go:linkname Fn14495 github.com/syumai/phpwasm2go/p56.Fn14495
func Fn14495(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn14504 github.com/syumai/phpwasm2go/p79.Fn14504
func Fn14504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14515 github.com/syumai/phpwasm2go/p134.Fn14515
func Fn14515(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15495 github.com/syumai/phpwasm2go/p136.Fn15495
func Fn15495(*base.Module, int32)

//go:linkname Fn15511 github.com/syumai/phpwasm2go/p128.Fn15511
func Fn15511(*base.Module, int32)

//go:linkname Fn15512 github.com/syumai/phpwasm2go/p134.Fn15512
func Fn15512(*base.Module, int32) int32

//go:linkname Fn15513 github.com/syumai/phpwasm2go/p138.Fn15513
func Fn15513(*base.Module, int32)

//go:linkname Fn15514 github.com/syumai/phpwasm2go/p128.Fn15514
func Fn15514(*base.Module, int32, int32)

//go:linkname Fn15521 github.com/syumai/phpwasm2go/p120.Fn15521
func Fn15521(*base.Module, int32, int32, int32)

//go:linkname Fn15544 github.com/syumai/phpwasm2go/p137.Fn15544
func Fn15544(*base.Module, int32, int32, int32)

//go:linkname Fn15548 github.com/syumai/phpwasm2go/p133.Fn15548
func Fn15548(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15549 github.com/syumai/phpwasm2go/p134.Fn15549
func Fn15549(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15556 github.com/syumai/phpwasm2go/p134.Fn15556
func Fn15556(*base.Module, int32, int32, int32)

//go:linkname Fn15562 github.com/syumai/phpwasm2go/p113.Fn15562
func Fn15562(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15588 github.com/syumai/phpwasm2go/p79.Fn15588
func Fn15588(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15590 github.com/syumai/phpwasm2go/p134.Fn15590
func Fn15590(*base.Module, int32)

//go:linkname Fn15601 github.com/syumai/phpwasm2go/p137.Fn15601
func Fn15601(*base.Module, int32, int32) int32

//go:linkname Fn15604 github.com/syumai/phpwasm2go/p70.Fn15604
func Fn15604(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15613 github.com/syumai/phpwasm2go/p138.Fn15613
func Fn15613(*base.Module, int32, int32) int32

//go:linkname Fn15641 github.com/syumai/phpwasm2go/p132.Fn15641
func Fn15641(*base.Module, int32, int32, int32)

//go:linkname Fn15646 github.com/syumai/phpwasm2go/p131.Fn15646
func Fn15646(*base.Module, int32, int32)

//go:linkname Fn15660 github.com/syumai/phpwasm2go/p130.Fn15660
func Fn15660(*base.Module, int32, int32) int32

//go:linkname Fn15692 github.com/syumai/phpwasm2go/p136.Fn15692
func Fn15692(*base.Module, int32)

//go:linkname Fn15693 github.com/syumai/phpwasm2go/p136.Fn15693
func Fn15693(*base.Module, int32, int32) int32

//go:linkname Fn15697 github.com/syumai/phpwasm2go/p132.Fn15697
func Fn15697(*base.Module, int32, int32, int32) int32

//go:linkname Fn15723 github.com/syumai/phpwasm2go/p116.Fn15723
func Fn15723(*base.Module, int32, int32) int32

//go:linkname Fn15725 github.com/syumai/phpwasm2go/p138.Fn15725
func Fn15725(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15769 github.com/syumai/phpwasm2go/p120.Fn15769
func Fn15769(*base.Module, int32, int32)

//go:linkname Fn15773 github.com/syumai/phpwasm2go/p137.Fn15773
func Fn15773(*base.Module, int32)

//go:linkname Fn15775 github.com/syumai/phpwasm2go/p134.Fn15775
func Fn15775(*base.Module, int32) int32

//go:linkname Fn15778 github.com/syumai/phpwasm2go/p115.Fn15778
func Fn15778(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15779 github.com/syumai/phpwasm2go/p96.Fn15779
func Fn15779(*base.Module, int32, int32) int32

//go:linkname Fn15780 github.com/syumai/phpwasm2go/p107.Fn15780
func Fn15780(*base.Module, int32, int32)

//go:linkname Fn15782 github.com/syumai/phpwasm2go/p127.Fn15782
func Fn15782(*base.Module, int32) int32

//go:linkname Fn15815 github.com/syumai/phpwasm2go/p103.Fn15815
func Fn15815(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15818 github.com/syumai/phpwasm2go/p129.Fn15818
func Fn15818(*base.Module, int32)

//go:linkname Fn15841 github.com/syumai/phpwasm2go/p129.Fn15841
func Fn15841(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15861 github.com/syumai/phpwasm2go/p4.Fn15861
func Fn15861(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15880 github.com/syumai/phpwasm2go/p138.Fn15880
func Fn15880(*base.Module, int32) int32

//go:linkname Fn15882 github.com/syumai/phpwasm2go/p86.Fn15882
func Fn15882(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15938 github.com/syumai/phpwasm2go/p133.Fn15938
func Fn15938(*base.Module, int32) int32

//go:linkname Fn15942 github.com/syumai/phpwasm2go/p4.Fn15942
func Fn15942(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15975 github.com/syumai/phpwasm2go/p138.Fn15975
func Fn15975(*base.Module, int32)

//go:linkname Fn16006 github.com/syumai/phpwasm2go/p135.Fn16006
func Fn16006(*base.Module, int32)

//go:linkname Fn16007 github.com/syumai/phpwasm2go/p137.Fn16007
func Fn16007(*base.Module, int32)

//go:linkname Fn16110 github.com/syumai/phpwasm2go/p122.Fn16110
func Fn16110(*base.Module, int32, int32) int32

//go:linkname Fn16881 github.com/syumai/phpwasm2go/p74.Fn16881
func Fn16881(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17050 github.com/syumai/phpwasm2go/p115.Fn17050
func Fn17050(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17052 github.com/syumai/phpwasm2go/p133.Fn17052
func Fn17052(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17064 github.com/syumai/phpwasm2go/p132.Fn17064
func Fn17064(*base.Module, int32) int32

//go:linkname Fn17208 github.com/syumai/phpwasm2go/p67.Fn17208
func Fn17208(*base.Module, int32, int32) int32

//go:linkname Fn17489 github.com/syumai/phpwasm2go/p93.Fn17489
func Fn17489(*base.Module, int32) int32

//go:linkname Fn17539 github.com/syumai/phpwasm2go/p113.Fn17539
func Fn17539(*base.Module, int32)

//go:linkname Fn17668 github.com/syumai/phpwasm2go/p132.Fn17668
func Fn17668(*base.Module, int32)

//go:linkname Fn17670 github.com/syumai/phpwasm2go/p52.Fn17670
func Fn17670(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17673 github.com/syumai/phpwasm2go/p109.Fn17673
func Fn17673(*base.Module, int32, int32) int32

//go:linkname Fn17946 github.com/syumai/phpwasm2go/p137.Fn17946
func Fn17946(*base.Module, int32, int32, int32)

//go:linkname Fn18722 github.com/syumai/phpwasm2go/p135.Fn18722
func Fn18722(*base.Module, int32) int32

//go:linkname Fn19065 github.com/syumai/phpwasm2go/p115.Fn19065
func Fn19065(*base.Module, int32, int32) int32

//go:linkname Fn19371 github.com/syumai/phpwasm2go/p126.Fn19371
func Fn19371(*base.Module, int32, int32) int32

//go:linkname Fn20312 github.com/syumai/phpwasm2go/p129.Fn20312
func Fn20312(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20559 github.com/syumai/phpwasm2go/p106.Fn20559
func Fn20559(*base.Module, int32, int32, int32)

//go:linkname Fn21140 github.com/syumai/phpwasm2go/p135.Fn21140
func Fn21140(*base.Module, int32, int32) int32

//go:linkname Fn21315 github.com/syumai/phpwasm2go/p109.Fn21315
func Fn21315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21316 github.com/syumai/phpwasm2go/p94.Fn21316
func Fn21316(*base.Module, int32, int32)

//go:linkname Fn21357 github.com/syumai/phpwasm2go/p133.Fn21357
func Fn21357(*base.Module, int32, int32)

//go:linkname Fn21362 github.com/syumai/phpwasm2go/p12.Fn21362
func Fn21362(*base.Module) int32

//go:linkname Fn21363 github.com/syumai/phpwasm2go/p114.Fn21363
func Fn21363(*base.Module, int64) int32

//go:linkname Fn21365 github.com/syumai/phpwasm2go/p108.Fn21365
func Fn21365(*base.Module, int32, int64) int32

//go:linkname Fn21370 github.com/syumai/phpwasm2go/p12.Fn21370
func Fn21370(*base.Module, int32, int32) int32

//go:linkname Fn21382 github.com/syumai/phpwasm2go/p124.Fn21382
func Fn21382(*base.Module, int32, int32) int32

//go:linkname Fn21388 github.com/syumai/phpwasm2go/p110.Fn21388
func Fn21388(*base.Module, int32, int32) int32

//go:linkname Fn21417 github.com/syumai/phpwasm2go/p137.Fn21417
func Fn21417(*base.Module, int32, int64)

//go:linkname Fn21418 github.com/syumai/phpwasm2go/p73.Fn21418
func Fn21418(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn21483 github.com/syumai/phpwasm2go/p123.Fn21483
func Fn21483(*base.Module, int32)

//go:linkname Fn21516 github.com/syumai/phpwasm2go/p118.Fn21516
func Fn21516(*base.Module, int32) int32

//go:linkname Fn21529 github.com/syumai/phpwasm2go/p132.Fn21529
func Fn21529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21550 github.com/syumai/phpwasm2go/p84.Fn21550
func Fn21550(*base.Module, int32, int32) int32

//go:linkname Fn22024 github.com/syumai/phpwasm2go/p105.Fn22024
func Fn22024(*base.Module, int32, int32, int32) int32

//go:linkname Fn22318 github.com/syumai/phpwasm2go/p109.Fn22318
func Fn22318(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn22478 github.com/syumai/phpwasm2go/p98.Fn22478
func Fn22478(*base.Module, int32) int32

//go:linkname Fn22646 github.com/syumai/phpwasm2go/p19.Fn22646
func Fn22646(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23127 github.com/syumai/phpwasm2go/p137.Fn23127
func Fn23127(*base.Module, int32, int32) int32

//go:linkname Fn23128 github.com/syumai/phpwasm2go/p133.Fn23128
func Fn23128(*base.Module, int32, int32, int32) int32

//go:linkname Fn23203 github.com/syumai/phpwasm2go/p138.Fn23203
func Fn23203(*base.Module, int32)

//go:linkname Fn23443 github.com/syumai/phpwasm2go/p35.Fn23443
func Fn23443(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23521 github.com/syumai/phpwasm2go/p134.Fn23521
func Fn23521(*base.Module, int32, int64, int32) int64

//go:linkname Fn23547 github.com/syumai/phpwasm2go/p127.Fn23547
func Fn23547(*base.Module, int32, int32, int32) int32

//go:linkname Fn23599 github.com/syumai/phpwasm2go/p138.Fn23599
func Fn23599(*base.Module, int32) int32

//go:linkname Fn23617 github.com/syumai/phpwasm2go/p36.Fn23617
func Fn23617(*base.Module, float64, int32) int32

//go:linkname Fn23619 github.com/syumai/phpwasm2go/p123.Fn23619
func Fn23619(*base.Module, float64) float64

//go:linkname Fn23641 github.com/syumai/phpwasm2go/p123.Fn23641
func Fn23641(*base.Module, float64) float64

//go:linkname Fn23642 github.com/syumai/phpwasm2go/p105.Fn23642
func Fn23642(*base.Module, float64, float64, int32) float64

//go:linkname Fn23681 github.com/syumai/phpwasm2go/p137.Fn23681
func Fn23681(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23697 github.com/syumai/phpwasm2go/p25.Fn23697
func Fn23697(*base.Module, int32, int32, int32) int32

//go:linkname Fn23700 github.com/syumai/phpwasm2go/p135.Fn23700
func Fn23700(*base.Module, int32, int32, int32) int32

//go:linkname Fn23701 github.com/syumai/phpwasm2go/p136.Fn23701
func Fn23701(*base.Module, int32, int32, int32) int32

//go:linkname Fn23705 github.com/syumai/phpwasm2go/p110.Fn23705
func Fn23705(*base.Module, int32, int32) int32

//go:linkname Fn23706 github.com/syumai/phpwasm2go/p133.Fn23706
func Fn23706(*base.Module, int32, int32) int32

//go:linkname Fn23707 github.com/syumai/phpwasm2go/p110.Fn23707
func Fn23707(*base.Module, int32, int32) int32

//go:linkname Fn23709 github.com/syumai/phpwasm2go/p137.Fn23709
func Fn23709(*base.Module, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23726 github.com/syumai/phpwasm2go/p46.Fn23726
func Fn23726(*base.Module, int32)

//go:linkname Fn23735 github.com/syumai/phpwasm2go/p52.Fn23735
func Fn23735(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23739 github.com/syumai/phpwasm2go/p65.Fn23739
func Fn23739(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn23744 github.com/syumai/phpwasm2go/p131.Fn23744
func Fn23744(*base.Module, int32, int64, int64, int64, int64)
