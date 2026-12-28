//go:build !arm64 && !amd64

package p8

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn3321 github.com/syumai/phpwasm2go/p134.Fn3321
func Fn3321(*base.Module, int32, int32)

//go:linkname Fn3571 github.com/syumai/phpwasm2go/p128.Fn3571
func Fn3571(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3590 github.com/syumai/phpwasm2go/p129.Fn3590
func Fn3590(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3591 github.com/syumai/phpwasm2go/p112.Fn3591
func Fn3591(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4697 github.com/syumai/phpwasm2go/p138.Fn4697
func Fn4697(*base.Module, int32)

//go:linkname Fn4720 github.com/syumai/phpwasm2go/p114.Fn4720
func Fn4720(*base.Module, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p113.Fn4982
func Fn4982(*base.Module, int32)

//go:linkname Fn15493 github.com/syumai/phpwasm2go/p136.Fn15493
func Fn15493(*base.Module, int32) int32

//go:linkname Fn15508 github.com/syumai/phpwasm2go/p138.Fn15508
func Fn15508(*base.Module, int32)

//go:linkname Fn15561 github.com/syumai/phpwasm2go/p135.Fn15561
func Fn15561(*base.Module, int32, int32, int32) int32

//go:linkname Fn15562 github.com/syumai/phpwasm2go/p113.Fn15562
func Fn15562(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15564 github.com/syumai/phpwasm2go/p126.Fn15564
func Fn15564(*base.Module, int32, int32, int32) int32

//go:linkname Fn15589 github.com/syumai/phpwasm2go/p94.Fn15589
func Fn15589(*base.Module, int32, int32, int32) int32

//go:linkname Fn15590 github.com/syumai/phpwasm2go/p134.Fn15590
func Fn15590(*base.Module, int32)

//go:linkname Fn15599 github.com/syumai/phpwasm2go/p122.Fn15599
func Fn15599(*base.Module, int32, int32, int32) int32

//go:linkname Fn15600 github.com/syumai/phpwasm2go/p112.Fn15600
func Fn15600(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15604 github.com/syumai/phpwasm2go/p70.Fn15604
func Fn15604(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn15607 github.com/syumai/phpwasm2go/p135.Fn15607
func Fn15607(*base.Module, int32) int32

//go:linkname Fn15613 github.com/syumai/phpwasm2go/p138.Fn15613
func Fn15613(*base.Module, int32, int32) int32

//go:linkname Fn15614 github.com/syumai/phpwasm2go/p138.Fn15614
func Fn15614(*base.Module, int32, int32) int32

//go:linkname Fn15615 github.com/syumai/phpwasm2go/p125.Fn15615
func Fn15615(*base.Module, int32, int32) int32

//go:linkname Fn15716 github.com/syumai/phpwasm2go/p123.Fn15716
func Fn15716(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15723 github.com/syumai/phpwasm2go/p116.Fn15723
func Fn15723(*base.Module, int32, int32) int32

//go:linkname Fn15731 github.com/syumai/phpwasm2go/p136.Fn15731
func Fn15731(*base.Module, int32, int32)

//go:linkname Fn15746 github.com/syumai/phpwasm2go/p133.Fn15746
func Fn15746(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15748 github.com/syumai/phpwasm2go/p133.Fn15748
func Fn15748(*base.Module, int32)

//go:linkname Fn15818 github.com/syumai/phpwasm2go/p129.Fn15818
func Fn15818(*base.Module, int32)

//go:linkname Fn15831 github.com/syumai/phpwasm2go/p4.Fn15831
func Fn15831(*base.Module, int32, int32, int32) int32

//go:linkname Fn15835 github.com/syumai/phpwasm2go/p138.Fn15835
func Fn15835(*base.Module, int32, int32, int32) int32

//go:linkname Fn15837 github.com/syumai/phpwasm2go/p4.Fn15837
func Fn15837(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15841 github.com/syumai/phpwasm2go/p129.Fn15841
func Fn15841(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15843 github.com/syumai/phpwasm2go/p4.Fn15843
func Fn15843(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15845 github.com/syumai/phpwasm2go/p4.Fn15845
func Fn15845(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15934 github.com/syumai/phpwasm2go/p113.Fn15934
func Fn15934(*base.Module, int32, int32) int32

//go:linkname Fn15975 github.com/syumai/phpwasm2go/p138.Fn15975
func Fn15975(*base.Module, int32)

//go:linkname Fn16681 github.com/syumai/phpwasm2go/p82.Fn16681
func Fn16681(*base.Module, int32, int32) int32

//go:linkname Fn19292 github.com/syumai/phpwasm2go/p124.Fn19292
func Fn19292(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19293 github.com/syumai/phpwasm2go/p101.Fn19293
func Fn19293(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn19294 github.com/syumai/phpwasm2go/p104.Fn19294
func Fn19294(*base.Module, int32, int32, int32, int32)

//go:linkname Fn19295 github.com/syumai/phpwasm2go/p96.Fn19295
func Fn19295(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn19296 github.com/syumai/phpwasm2go/p120.Fn19296
func Fn19296(*base.Module, int32) int32

//go:linkname Fn21352 github.com/syumai/phpwasm2go/p12.Fn21352
func Fn21352(*base.Module, int32, int32, int32)

//go:linkname Fn21353 github.com/syumai/phpwasm2go/p91.Fn21353
func Fn21353(*base.Module, int32, int32)

//go:linkname Fn21354 github.com/syumai/phpwasm2go/p10.Fn21354
func Fn21354(*base.Module, int32, int32)

//go:linkname Fn21356 github.com/syumai/phpwasm2go/p99.Fn21356
func Fn21356(*base.Module, int32, int32)

//go:linkname Fn21357 github.com/syumai/phpwasm2go/p133.Fn21357
func Fn21357(*base.Module, int32, int32)

//go:linkname Fn21358 github.com/syumai/phpwasm2go/p10.Fn21358
func Fn21358(*base.Module, int32, int32)

//go:linkname Fn21359 github.com/syumai/phpwasm2go/p105.Fn21359
func Fn21359(*base.Module, int32, int32)

//go:linkname Fn21363 github.com/syumai/phpwasm2go/p114.Fn21363
func Fn21363(*base.Module, int64) int32

//go:linkname Fn21377 github.com/syumai/phpwasm2go/p12.Fn21377
func Fn21377(*base.Module, int32, int64) int32

//go:linkname Fn21378 github.com/syumai/phpwasm2go/p12.Fn21378
func Fn21378(*base.Module, int32, int32, int64) int32

//go:linkname Fn21379 github.com/syumai/phpwasm2go/p125.Fn21379
func Fn21379(*base.Module, int32, int32)

//go:linkname Fn21414 github.com/syumai/phpwasm2go/p12.Fn21414
func Fn21414(*base.Module, int32, int32, int32)

//go:linkname Fn21431 github.com/syumai/phpwasm2go/p106.Fn21431
func Fn21431(*base.Module, int32) int32

//go:linkname Fn21470 github.com/syumai/phpwasm2go/p121.Fn21470
func Fn21470(*base.Module, int32)

//go:linkname Fn21490 github.com/syumai/phpwasm2go/p134.Fn21490
func Fn21490(*base.Module, int32, int32) int32

//go:linkname Fn21499 github.com/syumai/phpwasm2go/p136.Fn21499
func Fn21499(*base.Module, int32, int64) int32

//go:linkname Fn21511 github.com/syumai/phpwasm2go/p43.Fn21511
func Fn21511(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21513 github.com/syumai/phpwasm2go/p137.Fn21513
func Fn21513(*base.Module, int32, int32, int32) int32

//go:linkname Fn21515 github.com/syumai/phpwasm2go/p62.Fn21515
func Fn21515(*base.Module, int32, int32) int32

//go:linkname Fn21516 github.com/syumai/phpwasm2go/p118.Fn21516
func Fn21516(*base.Module, int32) int32

//go:linkname Fn21517 github.com/syumai/phpwasm2go/p128.Fn21517
func Fn21517(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21518 github.com/syumai/phpwasm2go/p105.Fn21518
func Fn21518(*base.Module, int32) int32

//go:linkname Fn21519 github.com/syumai/phpwasm2go/p108.Fn21519
func Fn21519(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21520 github.com/syumai/phpwasm2go/p65.Fn21520
func Fn21520(*base.Module, int32, int32)

//go:linkname Fn21522 github.com/syumai/phpwasm2go/p55.Fn21522
func Fn21522(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21523 github.com/syumai/phpwasm2go/p48.Fn21523
func Fn21523(*base.Module, int32, int32, int32) int32

//go:linkname Fn21524 github.com/syumai/phpwasm2go/p105.Fn21524
func Fn21524(*base.Module, int32, int32, int32)

//go:linkname Fn21529 github.com/syumai/phpwasm2go/p132.Fn21529
func Fn21529(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21530 github.com/syumai/phpwasm2go/p132.Fn21530
func Fn21530(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21533 github.com/syumai/phpwasm2go/p70.Fn21533
func Fn21533(*base.Module, int32, int32, int32)

//go:linkname Fn21535 github.com/syumai/phpwasm2go/p10.Fn21535
func Fn21535(*base.Module, int32, int32)

//go:linkname Fn21547 github.com/syumai/phpwasm2go/p121.Fn21547
func Fn21547(*base.Module, int32, int64, int32) int32

//go:linkname Fn21548 github.com/syumai/phpwasm2go/p108.Fn21548
func Fn21548(*base.Module, int32, int32, int32)

//go:linkname Fn21551 github.com/syumai/phpwasm2go/p57.Fn21551
func Fn21551(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21562 github.com/syumai/phpwasm2go/p58.Fn21562
func Fn21562(*base.Module, int32, int32, int32) int32

//go:linkname Fn21572 github.com/syumai/phpwasm2go/p84.Fn21572
func Fn21572(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21758 github.com/syumai/phpwasm2go/p10.Fn21758
func Fn21758(*base.Module, int32, int32)

//go:linkname Fn21759 github.com/syumai/phpwasm2go/p10.Fn21759
func Fn21759(*base.Module, int32, int32, int32)

//go:linkname Fn21760 github.com/syumai/phpwasm2go/p10.Fn21760
func Fn21760(*base.Module, int32, int32)

//go:linkname Fn21794 github.com/syumai/phpwasm2go/p132.Fn21794
func Fn21794(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21795 github.com/syumai/phpwasm2go/p132.Fn21795
func Fn21795(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21798 github.com/syumai/phpwasm2go/p62.Fn21798
func Fn21798(*base.Module, int32, int32) int32

//go:linkname Fn21801 github.com/syumai/phpwasm2go/p120.Fn21801
func Fn21801(*base.Module, int32) int32

//go:linkname Fn21859 github.com/syumai/phpwasm2go/p101.Fn21859
func Fn21859(*base.Module, int32, int32)

//go:linkname Fn21860 github.com/syumai/phpwasm2go/p62.Fn21860
func Fn21860(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21862 github.com/syumai/phpwasm2go/p100.Fn21862
func Fn21862(*base.Module, int32, int32, int32)

//go:linkname Fn21863 github.com/syumai/phpwasm2go/p52.Fn21863
func Fn21863(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21864 github.com/syumai/phpwasm2go/p28.Fn21864
func Fn21864(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21865 github.com/syumai/phpwasm2go/p50.Fn21865
func Fn21865(*base.Module, int32, int32, int32)

//go:linkname Fn21866 github.com/syumai/phpwasm2go/p82.Fn21866
func Fn21866(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21867 github.com/syumai/phpwasm2go/p116.Fn21867
func Fn21867(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21868 github.com/syumai/phpwasm2go/p113.Fn21868
func Fn21868(*base.Module, int32, int32, int32) int32

//go:linkname Fn21870 github.com/syumai/phpwasm2go/p85.Fn21870
func Fn21870(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21871 github.com/syumai/phpwasm2go/p30.Fn21871
func Fn21871(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21872 github.com/syumai/phpwasm2go/p111.Fn21872
func Fn21872(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21873 github.com/syumai/phpwasm2go/p61.Fn21873
func Fn21873(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21874 github.com/syumai/phpwasm2go/p77.Fn21874
func Fn21874(*base.Module, int32, int32, int32)

//go:linkname Fn21875 github.com/syumai/phpwasm2go/p36.Fn21875
func Fn21875(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21876 github.com/syumai/phpwasm2go/p9.Fn21876
func Fn21876(*base.Module, int32, int32, int32) int32

//go:linkname Fn21877 github.com/syumai/phpwasm2go/p137.Fn21877
func Fn21877(*base.Module, int32, int32, int32) int32

//go:linkname Fn21878 github.com/syumai/phpwasm2go/p120.Fn21878
func Fn21878(*base.Module, int32, int32)

//go:linkname Fn21879 github.com/syumai/phpwasm2go/p96.Fn21879
func Fn21879(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21880 github.com/syumai/phpwasm2go/p88.Fn21880
func Fn21880(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21881 github.com/syumai/phpwasm2go/p132.Fn21881
func Fn21881(*base.Module, int32, int32, int32) int32

//go:linkname Fn21882 github.com/syumai/phpwasm2go/p119.Fn21882
func Fn21882(*base.Module, int32, int32, int32)

//go:linkname Fn21884 github.com/syumai/phpwasm2go/p117.Fn21884
func Fn21884(*base.Module, int32, int32, int32)

//go:linkname Fn21885 github.com/syumai/phpwasm2go/p86.Fn21885
func Fn21885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21886 github.com/syumai/phpwasm2go/p109.Fn21886
func Fn21886(*base.Module, int32, int32, int32)

//go:linkname Fn21887 github.com/syumai/phpwasm2go/p125.Fn21887
func Fn21887(*base.Module, int32, int32) int32

//go:linkname Fn21888 github.com/syumai/phpwasm2go/p84.Fn21888
func Fn21888(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21889 github.com/syumai/phpwasm2go/p134.Fn21889
func Fn21889(*base.Module, int32, int32) int32

//go:linkname Fn21890 github.com/syumai/phpwasm2go/p43.Fn21890
func Fn21890(*base.Module, int32, int32, int32)

//go:linkname Fn21891 github.com/syumai/phpwasm2go/p81.Fn21891
func Fn21891(*base.Module, int32, int32)

//go:linkname Fn21892 github.com/syumai/phpwasm2go/p115.Fn21892
func Fn21892(*base.Module, int32, int32, int32) int32

//go:linkname Fn21893 github.com/syumai/phpwasm2go/p21.Fn21893
func Fn21893(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21894 github.com/syumai/phpwasm2go/p96.Fn21894
func Fn21894(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21895 github.com/syumai/phpwasm2go/p21.Fn21895
func Fn21895(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21896 github.com/syumai/phpwasm2go/p102.Fn21896
func Fn21896(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21897 github.com/syumai/phpwasm2go/p87.Fn21897
func Fn21897(*base.Module, int32, int32, int32) int32

//go:linkname Fn21898 github.com/syumai/phpwasm2go/p114.Fn21898
func Fn21898(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21899 github.com/syumai/phpwasm2go/p131.Fn21899
func Fn21899(*base.Module, int32, int32) int32

//go:linkname Fn21900 github.com/syumai/phpwasm2go/p133.Fn21900
func Fn21900(*base.Module, int32, int32, int32)

//go:linkname Fn21901 github.com/syumai/phpwasm2go/p123.Fn21901
func Fn21901(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21902 github.com/syumai/phpwasm2go/p115.Fn21902
func Fn21902(*base.Module, int32, int32, int32)

//go:linkname Fn21903 github.com/syumai/phpwasm2go/p133.Fn21903
func Fn21903(*base.Module, int32, int32, int32)

//go:linkname Fn21904 github.com/syumai/phpwasm2go/p122.Fn21904
func Fn21904(*base.Module, int32, int32, int32) int32

//go:linkname Fn21905 github.com/syumai/phpwasm2go/p101.Fn21905
func Fn21905(*base.Module, int32, int32, int32) int32

//go:linkname Fn21906 github.com/syumai/phpwasm2go/p135.Fn21906
func Fn21906(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21907 github.com/syumai/phpwasm2go/p102.Fn21907
func Fn21907(*base.Module, int32, int32)

//go:linkname Fn21910 github.com/syumai/phpwasm2go/p136.Fn21910
func Fn21910(*base.Module, int32, int32, int32)

//go:linkname Fn21911 github.com/syumai/phpwasm2go/p126.Fn21911
func Fn21911(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21912 github.com/syumai/phpwasm2go/p86.Fn21912
func Fn21912(*base.Module, int32, int32, int32)

//go:linkname Fn21913 github.com/syumai/phpwasm2go/p12.Fn21913
func Fn21913(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn21914 github.com/syumai/phpwasm2go/p63.Fn21914
func Fn21914(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21915 github.com/syumai/phpwasm2go/p56.Fn21915
func Fn21915(*base.Module, int32, int32, int32)

//go:linkname Fn21916 github.com/syumai/phpwasm2go/p58.Fn21916
func Fn21916(*base.Module, int32, int32, int32)

//go:linkname Fn21917 github.com/syumai/phpwasm2go/p84.Fn21917
func Fn21917(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21918 github.com/syumai/phpwasm2go/p79.Fn21918
func Fn21918(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn21919 github.com/syumai/phpwasm2go/p67.Fn21919
func Fn21919(*base.Module, int32, int32)

//go:linkname Fn21920 github.com/syumai/phpwasm2go/p72.Fn21920
func Fn21920(*base.Module, int32, int32, int32) int32

//go:linkname Fn21921 github.com/syumai/phpwasm2go/p99.Fn21921
func Fn21921(*base.Module, int32, int32, int32)

//go:linkname Fn21922 github.com/syumai/phpwasm2go/p129.Fn21922
func Fn21922(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21923 github.com/syumai/phpwasm2go/p99.Fn21923
func Fn21923(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn21924 github.com/syumai/phpwasm2go/p136.Fn21924
func Fn21924(*base.Module, int32) int32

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

//go:linkname Fn21930 github.com/syumai/phpwasm2go/p84.Fn21930
func Fn21930(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn21931 github.com/syumai/phpwasm2go/p133.Fn21931
func Fn21931(*base.Module, int32, int32, int32)

//go:linkname Fn21932 github.com/syumai/phpwasm2go/p133.Fn21932
func Fn21932(*base.Module, int32, int32) int32

//go:linkname Fn21933 github.com/syumai/phpwasm2go/p132.Fn21933
func Fn21933(*base.Module, int32, int32, int32) int32

//go:linkname Fn21934 github.com/syumai/phpwasm2go/p135.Fn21934
func Fn21934(*base.Module, int32, int32)

//go:linkname Fn21935 github.com/syumai/phpwasm2go/p124.Fn21935
func Fn21935(*base.Module, int32)

//go:linkname Fn21936 github.com/syumai/phpwasm2go/p98.Fn21936
func Fn21936(*base.Module, int32, int32, int32) int32

//go:linkname Fn21944 github.com/syumai/phpwasm2go/p108.Fn21944
func Fn21944(*base.Module, int32, int32, int32)

//go:linkname Fn21945 github.com/syumai/phpwasm2go/p130.Fn21945
func Fn21945(*base.Module, int32, int32)

//go:linkname Fn21946 github.com/syumai/phpwasm2go/p108.Fn21946
func Fn21946(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21947 github.com/syumai/phpwasm2go/p37.Fn21947
func Fn21947(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn21951 github.com/syumai/phpwasm2go/p105.Fn21951
func Fn21951(*base.Module, int32, int32) int32

//go:linkname Fn21956 github.com/syumai/phpwasm2go/p122.Fn21956
func Fn21956(*base.Module, int32, int32)

//go:linkname Fn21959 github.com/syumai/phpwasm2go/p120.Fn21959
func Fn21959(*base.Module, int32, int32, int32)

//go:linkname Fn21960 github.com/syumai/phpwasm2go/p70.Fn21960
func Fn21960(*base.Module, int32, int32) int32

//go:linkname Fn21961 github.com/syumai/phpwasm2go/p107.Fn21961
func Fn21961(*base.Module, int32, int32, int32, int32)

//go:linkname Fn21963 github.com/syumai/phpwasm2go/p82.Fn21963
func Fn21963(*base.Module, int32, int32)

//go:linkname Fn21964 github.com/syumai/phpwasm2go/p109.Fn21964
func Fn21964(*base.Module, int32, int32, int32)

//go:linkname Fn21965 github.com/syumai/phpwasm2go/p37.Fn21965
func Fn21965(*base.Module, int32, int32, int32) int32

//go:linkname Fn21966 github.com/syumai/phpwasm2go/p37.Fn21966
func Fn21966(*base.Module, int32, int32, int32) int32

//go:linkname Fn21969 github.com/syumai/phpwasm2go/p97.Fn21969
func Fn21969(*base.Module, int32, int32, int32) int32

//go:linkname Fn21981 github.com/syumai/phpwasm2go/p109.Fn21981
func Fn21981(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22004 github.com/syumai/phpwasm2go/p92.Fn22004
func Fn22004(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22028 github.com/syumai/phpwasm2go/p94.Fn22028
func Fn22028(*base.Module, int32) int32

//go:linkname Fn22029 github.com/syumai/phpwasm2go/p132.Fn22029
func Fn22029(*base.Module, int32, int32)

//go:linkname Fn22035 github.com/syumai/phpwasm2go/p75.Fn22035
func Fn22035(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22070 github.com/syumai/phpwasm2go/p129.Fn22070
func Fn22070(*base.Module, int32, int32, int32)

//go:linkname Fn22077 github.com/syumai/phpwasm2go/p85.Fn22077
func Fn22077(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22078 github.com/syumai/phpwasm2go/p37.Fn22078
func Fn22078(*base.Module, int32, int32, int32) int32

//go:linkname Fn22082 github.com/syumai/phpwasm2go/p97.Fn22082
func Fn22082(*base.Module, int32, int32, int32) int32

//go:linkname Fn22083 github.com/syumai/phpwasm2go/p98.Fn22083
func Fn22083(*base.Module, int32, int32) int32

//go:linkname Fn22084 github.com/syumai/phpwasm2go/p126.Fn22084
func Fn22084(*base.Module, int32, int32, int32)

//go:linkname Fn22085 github.com/syumai/phpwasm2go/p130.Fn22085
func Fn22085(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn22086 github.com/syumai/phpwasm2go/p108.Fn22086
func Fn22086(*base.Module, int32, int32, int32) int32

//go:linkname Fn22087 github.com/syumai/phpwasm2go/p115.Fn22087
func Fn22087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn22088 github.com/syumai/phpwasm2go/p135.Fn22088
func Fn22088(*base.Module, int32, int32, int32)

//go:linkname Fn22090 github.com/syumai/phpwasm2go/p94.Fn22090
func Fn22090(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn23713 github.com/syumai/phpwasm2go/p124.Fn23713
func Fn23713(*base.Module, int32) int32

//go:linkname Fn23716 github.com/syumai/phpwasm2go/p100.Fn23716
func Fn23716(*base.Module, int32, int32, int32) int32
