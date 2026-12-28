package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p1"
)

var _consts = [9]uintptr{46102096, 46099648, 46099712, 45599892, 45599896, 45599900, 11419270, 11419376, 11419440}

func InitElemSeg_7_0(m *base.Module) {
	m.T0[1289] = Fn3020
}
