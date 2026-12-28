package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p9"
)

var _consts = [19]uintptr{9415472, 75565824, 75565852, 25436836, 25531520, 25527360, 58504468, 58504424, 58504456, 58504472, 75669708, 75669888, 75669648, 75669904, 75669688, 75669684, 75669724, 75669896, 58504460}

func InitElemSeg_15_0(m *base.Module) {
	m.T0[3058] = Fn4644
	m.T0[6580] = Fn54
	m.T0[7928] = Fn54
	m.T0[8042] = Fn54
	m.T0[10402] = Fn54
	m.T0[10403] = Fn54
}
