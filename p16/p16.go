package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p10"
)

var _consts = [18]uintptr{45599892, 46103616, 45599896, 45599900, 10764356, 10764344, 43799184, 43799186, 11519984, 43527184, 43523024, 43799418, 43799420, 46126824, 46120648, 46120644, 46126828, 46126816}

func InitElemSeg_16_0(m *base.Module) {
	m.T0[4050] = Fn8686
}
