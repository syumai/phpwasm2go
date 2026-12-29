package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p9"
)

var _consts = [19]uintptr{9415648, 75566016, 75566044, 25437028, 25531712, 25527552, 58504660, 58504616, 58504648, 58504664, 75669900, 75670080, 75669840, 75670096, 75669880, 75669876, 75669916, 75670088, 58504652}

func InitElemSeg_15_0(m *base.Module) {
	m.T0[3060] = Fn4648
	m.T0[6582] = Fn55
	m.T0[7930] = Fn55
	m.T0[8044] = Fn55
	m.T0[10404] = Fn55
	m.T0[10405] = Fn55
}
