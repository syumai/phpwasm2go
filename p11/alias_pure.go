//go:build !arm64 && !amd64

package p11

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn266 github.com/syumai/phpwasm2go/p109.Fn266
func Fn266(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn332 github.com/syumai/phpwasm2go/p104.Fn332
func Fn332(*base.Module, int32, int32, int32)

//go:linkname Fn417 github.com/syumai/phpwasm2go/p138.Fn417
func Fn417(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn419 github.com/syumai/phpwasm2go/p142.Fn419
func Fn419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn781 github.com/syumai/phpwasm2go/p142.Fn781
func Fn781(*base.Module, int32, int32, int32) int32

//go:linkname Fn783 github.com/syumai/phpwasm2go/p137.Fn783
func Fn783(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/syumai/phpwasm2go/p45.Fn784
func Fn784(*base.Module, int32) int32

//go:linkname Fn792 github.com/syumai/phpwasm2go/p57.Fn792
func Fn792(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/syumai/phpwasm2go/p96.Fn805
func Fn805(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4554 github.com/syumai/phpwasm2go/p105.Fn4554
func Fn4554(*base.Module, int32, int32, int32) int32

//go:linkname Fn4982 github.com/syumai/phpwasm2go/p140.Fn4982
func Fn4982(*base.Module, int32) int32

//go:linkname Fn4984 github.com/syumai/phpwasm2go/p117.Fn4984
func Fn4984(*base.Module, int32)

//go:linkname Fn5044 github.com/syumai/phpwasm2go/p10.Fn5044
func Fn5044(*base.Module, int32) int32

//go:linkname Fn12651 github.com/syumai/phpwasm2go/p108.Fn12651
func Fn12651(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15752 github.com/syumai/phpwasm2go/p140.Fn15752
func Fn15752(*base.Module, int32, int32) int32

//go:linkname Fn15757 github.com/syumai/phpwasm2go/p140.Fn15757
func Fn15757(*base.Module, int32, int32)

//go:linkname Fn15760 github.com/syumai/phpwasm2go/p108.Fn15760
func Fn15760(*base.Module, int32, int32) int32

//go:linkname Fn15761 github.com/syumai/phpwasm2go/p113.Fn15761
func Fn15761(*base.Module, int32, int32) int32

//go:linkname Fn15762 github.com/syumai/phpwasm2go/p130.Fn15762
func Fn15762(*base.Module, int32)

//go:linkname Fn16111 github.com/syumai/phpwasm2go/p143.Fn16111
func Fn16111(*base.Module, int32, int32, int32) int32

//go:linkname Fn16121 github.com/syumai/phpwasm2go/p135.Fn16121
func Fn16121(*base.Module, int32, int32)

//go:linkname Fn16123 github.com/syumai/phpwasm2go/p141.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16125 github.com/syumai/phpwasm2go/p131.Fn16125
func Fn16125(*base.Module, int32, int32)

//go:linkname Fn16127 github.com/syumai/phpwasm2go/p141.Fn16127
func Fn16127(*base.Module, int32, int32)

//go:linkname Fn16130 github.com/syumai/phpwasm2go/p143.Fn16130
func Fn16130(*base.Module, int32, int32)

//go:linkname Fn16131 github.com/syumai/phpwasm2go/p138.Fn16131
func Fn16131(*base.Module, int32, int32)

//go:linkname Fn16169 github.com/syumai/phpwasm2go/p141.Fn16169
func Fn16169(*base.Module, int32, int32, int32)

//go:linkname Fn16171 github.com/syumai/phpwasm2go/p140.Fn16171
func Fn16171(*base.Module, int32, int32, int32)

//go:linkname Fn16174 github.com/syumai/phpwasm2go/p122.Fn16174
func Fn16174(*base.Module, int32) int32

//go:linkname Fn16175 github.com/syumai/phpwasm2go/p143.Fn16175
func Fn16175(*base.Module, int32, int32)

//go:linkname Fn16176 github.com/syumai/phpwasm2go/p117.Fn16176
func Fn16176(*base.Module, int32, int32, int32) int32

//go:linkname Fn16177 github.com/syumai/phpwasm2go/p88.Fn16177
func Fn16177(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16179 github.com/syumai/phpwasm2go/p78.Fn16179
func Fn16179(*base.Module, int32, int32, int32)

//go:linkname Fn16180 github.com/syumai/phpwasm2go/p50.Fn16180
func Fn16180(*base.Module, int32, int32, int32)

//go:linkname Fn16186 github.com/syumai/phpwasm2go/p94.Fn16186
func Fn16186(*base.Module, int32, int32, int32)

//go:linkname Fn16187 github.com/syumai/phpwasm2go/p114.Fn16187
func Fn16187(*base.Module, int32)

//go:linkname Fn16188 github.com/syumai/phpwasm2go/p22.Fn16188
func Fn16188(*base.Module, int32)

//go:linkname Fn16217 github.com/syumai/phpwasm2go/p121.Fn16217
func Fn16217(*base.Module, int32, int32)

//go:linkname Fn16223 github.com/syumai/phpwasm2go/p86.Fn16223
func Fn16223(*base.Module, int32) int32

//go:linkname Fn16224 github.com/syumai/phpwasm2go/p141.Fn16224
func Fn16224(*base.Module, int32) int32

//go:linkname Fn16233 github.com/syumai/phpwasm2go/p106.Fn16233
func Fn16233(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn17078 github.com/syumai/phpwasm2go/p141.Fn17078
func Fn17078(*base.Module, int32) int32

//go:linkname Fn17093 github.com/syumai/phpwasm2go/p143.Fn17093
func Fn17093(*base.Module, int32)

//go:linkname Fn17146 github.com/syumai/phpwasm2go/p139.Fn17146
func Fn17146(*base.Module, int32, int32, int32) int32

//go:linkname Fn17147 github.com/syumai/phpwasm2go/p116.Fn17147
func Fn17147(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17149 github.com/syumai/phpwasm2go/p130.Fn17149
func Fn17149(*base.Module, int32, int32, int32) int32

//go:linkname Fn17174 github.com/syumai/phpwasm2go/p97.Fn17174
func Fn17174(*base.Module, int32, int32, int32) int32

//go:linkname Fn17175 github.com/syumai/phpwasm2go/p139.Fn17175
func Fn17175(*base.Module, int32)

//go:linkname Fn17184 github.com/syumai/phpwasm2go/p126.Fn17184
func Fn17184(*base.Module, int32, int32, int32) int32

//go:linkname Fn17185 github.com/syumai/phpwasm2go/p115.Fn17185
func Fn17185(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17189 github.com/syumai/phpwasm2go/p72.Fn17189
func Fn17189(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn17192 github.com/syumai/phpwasm2go/p139.Fn17192
func Fn17192(*base.Module, int32) int32

//go:linkname Fn17198 github.com/syumai/phpwasm2go/p143.Fn17198
func Fn17198(*base.Module, int32, int32) int32

//go:linkname Fn17199 github.com/syumai/phpwasm2go/p143.Fn17199
func Fn17199(*base.Module, int32, int32) int32

//go:linkname Fn17200 github.com/syumai/phpwasm2go/p129.Fn17200
func Fn17200(*base.Module, int32, int32) int32

//go:linkname Fn17301 github.com/syumai/phpwasm2go/p127.Fn17301
func Fn17301(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn17308 github.com/syumai/phpwasm2go/p119.Fn17308
func Fn17308(*base.Module, int32, int32) int32

//go:linkname Fn17316 github.com/syumai/phpwasm2go/p140.Fn17316
func Fn17316(*base.Module, int32, int32)

//go:linkname Fn17331 github.com/syumai/phpwasm2go/p138.Fn17331
func Fn17331(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17333 github.com/syumai/phpwasm2go/p138.Fn17333
func Fn17333(*base.Module, int32)

//go:linkname Fn17403 github.com/syumai/phpwasm2go/p133.Fn17403
func Fn17403(*base.Module, int32)

//go:linkname Fn17416 github.com/syumai/phpwasm2go/p4.Fn17416
func Fn17416(*base.Module, int32, int32, int32) int32

//go:linkname Fn17420 github.com/syumai/phpwasm2go/p143.Fn17420
func Fn17420(*base.Module, int32, int32, int32) int32

//go:linkname Fn17422 github.com/syumai/phpwasm2go/p4.Fn17422
func Fn17422(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17426 github.com/syumai/phpwasm2go/p133.Fn17426
func Fn17426(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17428 github.com/syumai/phpwasm2go/p4.Fn17428
func Fn17428(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17430 github.com/syumai/phpwasm2go/p4.Fn17430
func Fn17430(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17519 github.com/syumai/phpwasm2go/p116.Fn17519
func Fn17519(*base.Module, int32, int32) int32

//go:linkname Fn17560 github.com/syumai/phpwasm2go/p143.Fn17560
func Fn17560(*base.Module, int32)

//go:linkname Fn18266 github.com/syumai/phpwasm2go/p84.Fn18266
func Fn18266(*base.Module, int32, int32) int32

//go:linkname Fn20877 github.com/syumai/phpwasm2go/p127.Fn20877
func Fn20877(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn20878 github.com/syumai/phpwasm2go/p104.Fn20878
func Fn20878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20879 github.com/syumai/phpwasm2go/p107.Fn20879
func Fn20879(*base.Module, int32, int32, int32, int32)

//go:linkname Fn20880 github.com/syumai/phpwasm2go/p99.Fn20880
func Fn20880(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn20881 github.com/syumai/phpwasm2go/p123.Fn20881
func Fn20881(*base.Module, int32) int32

//go:linkname Fn24341 github.com/syumai/phpwasm2go/p141.Fn24341
func Fn24341(*base.Module, int32, int32)

//go:linkname Fn24540 github.com/syumai/phpwasm2go/p139.Fn24540
func Fn24540(*base.Module, int32, int32, int32) int32

//go:linkname Fn24556 github.com/syumai/phpwasm2go/p103.Fn24556
func Fn24556(*base.Module, int32, int32, int32) int32

//go:linkname Fn24566 github.com/syumai/phpwasm2go/p62.Fn24566
func Fn24566(*base.Module, int32)
