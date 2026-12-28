package p140

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p134"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, n, d, o, p, e, q, f, r, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	j = Fn9648(m, i, 8389961, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn96(m, b+16, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	g = 6
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o)+16)) = uint8(p)
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto f
	}
	f = 262
g:
	g = f
	goto e
f:
	f = 6
	goto g
}
func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var f, b, g, i, j, c, k, h, d int32
	if l1 == l2 {
		d = l0
		goto a
	}
	if l3 <= l1 {
		goto b
	}
	f = l3 - l1
	b = l0 + l1<<4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	g = b + 8
	i = int32(*(*uint8)(unsafe.Add(e, uint32(g))))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12033(m, b)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(e, uint32(g))) = 0
c:
	f = f - 1
	b = b + 16
	goto e
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	c = Fn9572(m, l0, l1<<4)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if l1 <= l2 {
		d = c
		goto a
	}
	h = (l1 - l2) << 4
	if h == 0 {
		d = c
		goto a
	}
	base.MemoryFill(m, c+l2<<4, int32(0), h)
	d = c
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, k, l, n, f, g, o, p, h, i, q, r, s, t int32
	var u, v, d int32
	_ = q
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k != 8 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn26374(m, l0, 75551916)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != 8 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if g != p {
		d = e
		goto a
	}
	h = 1
	i = 0
	m.StepsLeft = a - 1
	q = Fn11631(m, f, g, i, 8500927, 6, c, h, l1, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch s - 2 {
	case 0:
		goto d
	case 1:
		d = h
		goto a
	default:
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
d:
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	u = Fn11903(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = u
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn202(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, d int32
	var l, n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = 2
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	m.StepsLeft = c - 1
	h = Fn10204(m, 75551840, 75551888)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	Fn11852(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k
	goto c
}
func Fn204(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, d int32
	var l, n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[1])) = 2
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	m.StepsLeft = c - 1
	h = Fn10204(m, 75551840, 75551888)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	Fn11852(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k
	goto c
}
func Fn319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, o, e, p, f, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8389961, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn215(m, l, n, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn340(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, j, k, l, n, o, c, e, p, f, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = n + o<<4
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn166(m, k, 8687093, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = 0
	goto d
}
func Fn347(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, o, e, p, f, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8637996, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn238(m, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn363(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, r, d, e, s int32
	var t, u int32
	_ = t
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	i = Fn9648(m, h, 9005037, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k-8)))
	m.StepsLeft = a - 1
	Fn228(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o-8)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = q
	e = r
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	t = Fn209(m, s, e, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = d - 1
	e = e + 16
	goto d
}
func Fn364(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, o, e, p, f, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8637996, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn261(m, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	d = 0
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	g = Fn9648(m, f, 8389586, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn166(m, s, 8774238, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	m.StepsLeft = b - 1
	Fn228(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn258(m, p, 1, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, d, e, j, k, l, n, g, h, o, c, p, q, r, s int32
	var t int32
	_ = s
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn9549(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	Fn11433(m, e, l, 278, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	c = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(h+o<<5) {
		goto d
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if p != 0 {
		goto e
	}
b:
	c = c + 32
	goto c
e:
	m.StepsLeft = a - 1
	q = Fn456(m, c, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = q
	m.StepsLeft = a - 1
	s = Fn11482(m, e, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, f, g, e, k, l, n, h, o int32
	var p, q int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 1
	m.StepsLeft = b - 1
	c = Fn445(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(f)
	if f != 1 {
	} else {
		g = c - 72
		base.MemoryCopy(m, g, l0+8, int32(48))
		e = c - 24
		k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
		p = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		*(*int64)(unsafe.Add(a, uint32(e))) = q
		l = *(*int32)(unsafe.Add(a, uint32(g)))
		if l == 0 {
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(c-55))))
			if n == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c+-64)))
				o = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, h, e, c, f, i, n, o, d, p, q int32
	var j, k, g, r int64
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch l - 36 {
	case 0, 7, 9:
		goto d
	default:
	case 6:
		goto e
	}
a:
	m.StepsLeft = a - 1
	Fn9523(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if e == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	if j <= 0 {
		d = e
		goto b
	}
	c = e
	f = 0
	k = j
	g = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= g {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+f)))
	if i == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn481(m, i, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	r = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	c = o
	f = f + 4
	k = r
	g = g + 1
	goto f
d:
	if l1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	d = h
	goto b
c:
	m.StepsLeft = a
	return
}
func Fn574(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, d, g, k, h, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
h:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, d, l, n, o, p, q int32
	var e, r, s int64
	_ = p
	f = m.G0
	b = f - 32
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	m.StepsLeft = c - 1
	g = Fn601(m, l2, b+28)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = -1
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if l == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	p = Fn11483(m, o, b+8)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 0
b:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn646(m, l2, b+8, i, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		d = 0
		goto d
	}
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	goto f
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, f, d, g, p, q, r, s, t, u, v int32
	var h, i, e int64
	_, _ = q, u
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn602(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = 0
	if h < l2 {
		goto c
	}
	i = h
d:
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(e == 0) == 0 {
		goto f
	}
	f = 0
g:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	i = l2
	goto d
h:
	d = c + 16
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn602(m, d, base.I64_extend_i32_s(g))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn603(m, l0, d, g, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.B2i32(l != 17) == 0 {
		goto i
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	u = Fn11482(m, t, c+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e - 1
	goto e
f:
	m.StepsLeft = a - 1
	n = Fn601(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto h
	}
	f = -1
	goto g
i:
	m.StepsLeft = a - 1
	Fn647(m, d, 2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn727(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d + -64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn7953(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8798651
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8433987
	m.StepsLeft = a - 1
	Fn7954(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8995027
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8603828
	m.StepsLeft = a - 1
	Fn7956(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8995219
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8603934
	m.StepsLeft = a - 1
	Fn7956(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8581961
	*(*int32)(unsafe.Add(b, uint32(c))) = 8487284
	m.StepsLeft = a - 1
	Fn7956(m, 2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7955(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9210(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn760(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, f, c, l, e, g, h, n, o, p, q, r, d int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if k == 8 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = a - 1
	c = Fn728(m, f, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	d = 2
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
f:
	e = 2
	g = int32(*(*uint16)(unsafe.Add(b, uint32(c)+128)))
	if g&e != 0 {
		goto h
	}
	if g&1 == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn741(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
i:
	m.StepsLeft = a - 1
	Fn590(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+128)) = uint16(r)
	d = 3
	goto b
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 16
	goto e
h:
	h = *(*int32)(unsafe.Add(b, uint32(c)+144))
	if h != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(b, uint32(c)+148)) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn9523(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 0
	goto k
}
func Fn774(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, e, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(l)
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, g, e+16, c)
	goto f
}
func Fn787(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, f, j, e, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn729(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+80))
	if e == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, g, e+16, c)
	goto f
}
func Fn1109(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, G, H, c, I, J, l, K, n, L, o, N, p, O, q, P int32
	var r, Q, s, t, u, v, R, w, S, T, x, h, U, d, e, y int32
	var V, i, z, A, W, B, X, C, D, f, g, E, j, F int32
	var Y, Z int64
	k = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn9579(m, k, (G-int32(uint32(H^-1)>>30)&k)<<4+83360)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint16(J)
	m.StepsLeft = b - 1
	l = Fn9579(m, 1, 184)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	n = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	o = 0
	m.StepsLeft = b - 1
	Fn11433(m, n, o, 839, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = p
	q = 0
	m.StepsLeft = b - 1
	Fn11433(m, p, q, 840, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = c + 83312
	m.StepsLeft = b - 1
	Fn11807(m, r, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == s {
		goto b
	}
	u = c + 83344
	v = t << 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if R&2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if w == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(S+w)))
	x = T
d:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U != 1 {
		goto e
	}
	f = h
	g = u
	E = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Z
	j = 16
	F = E - j
	if F != 0 {
		f = f + j
		g = g + j
		E = F
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 75552884
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return 0
c:
	x = l0 + 32
	goto d
e:
	d = h
	e = u
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	V = *(*int32)(unsafe.Add(a, uint32(d+y)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(d+z)))
	*(*int32)(unsafe.Add(a, uint32(e+z))) = A
	*(*int32)(unsafe.Add(a, uint32(e+y))) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if A&65280 != 0 {
		goto h
	}
i:
	B = 12
	X = *(*int32)(unsafe.Add(a, uint32(d+B)))
	*(*int32)(unsafe.Add(a, uint32(e+B))) = X
	C = 16
	D = d + C
	if D != h+v {
		d = D
		e = e + C
		goto g
	}
	goto b
h:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	goto i
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, q, h, r, s, t, i, j, u, k, l, e, n, f int32
	var v, w, x, y, z, o, A, B, d int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn704(m, g, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		e = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 2 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn494(m, s, t)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l == 65535 {
		goto e
	}
	e = base.B2i32(k == l)
c:
	n = e
f:
	if n == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1403(m, l0, x, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 1
	if h == 0 {
		d = o
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9523(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	Fn1403(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = 1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	n = 1
	goto f
g:
	f = 0
	if h == f {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9523(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, r, h, d, e, i, j, k, s, l, n, o, p, t, u int32
	var c, q, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	d = 0
	if f == d {
		c = d
		goto a
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto e
	}
	j = 1
	if i == j {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn9628(m, e, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != 0 {
		c = k
		goto a
	}
	l = 9
	n = e
	o = j
	p = 5
f:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	q = Fn1402(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
c:
	m.StepsLeft = a
	return q
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	c = u
	goto a
d:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, 0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		h = 0
		l = g
		n = h
		o = 0
		p = h
		goto f
	}
b:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn1405(m, q, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, p, c, g, q, h, i, j, k, r, l, s, d, t int32
	var u, v, n, w, x int32
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto b
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto c
	}
	h = g
	i = 1
	j = 9
	k = 6
d:
	m.StepsLeft = a - 1
	Fn9611(m, j, i, 0, k, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	s = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if s == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1476(m, d, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	n = 0
	m.StepsLeft = a - 1
	Fn9110(m, n, 2, 9051808, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, d, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = 0
		h = c
		i = c
		j = e
		k = c
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return d
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, g, j, k, h int32
	var l float64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if d == 4 {
		goto b
	}
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(d != 5) == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if l1 != 0 {
		goto d
	}
	g = 8442649
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8528009, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	h = -1
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	h = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l1 == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_convert_i32_s(e)
	goto a
c:
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
d:
	g = 8468673
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn1556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, i, y, z, A, k, B, l, C, n, o, f, D, E, d int32
	var F, p, e, j, G, H, I, q, J, r, K, s, t, g, L, N int32
	var h, O, P, u, v, Q, w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 4 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	}
a:
	v = 0
	m.StepsLeft = b - 1
	Fn9110(m, v, 2, 8683063, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	w = -1
i:
	m.StepsLeft = b
	return w
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	m.StepsLeft = b
	return 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = l + (C|i)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto b
	}
	f = o + l
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if i == D {
		goto l
	}
m:
	n = f + 12
	goto k
n:
	if d != 0 {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G&4 != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = r + (K|j)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto c
	}
	g = t + r
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if j == L {
		goto s
	}
t:
	s = g + 12
	goto r
d:
	goto n
b:
	d = 0
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) <= uint32(i) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = A + 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 0 {
		d = k
		goto d
	}
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E == 0 {
		d = f
		goto d
	}
	goto m
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 4 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	goto p
u:
	if h == 0 {
		w = 0
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn11880(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(O)
	m.StepsLeft = b
	return 0
e:
	goto u
c:
	h = 0
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) <= uint32(j) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = I + 16
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		h = q
		goto e
	}
	goto c
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if N == 0 {
		h = g
		goto e
	}
	goto t
f:
	m.StepsLeft = b
	return 0
}
func Fn1603(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, n, o, f, c, d, g, p, h, q, r int32
	var s, t, i float64
	j = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	e = Fn9579(m, 1, j<<2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	f = o
	c = n
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1403(m, l0, e, d<<2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if g != 0 {
		goto d
	}
	h = d
e:
	f = f - 1
	c = c + (l<<1&8 ^ 24)
	d = h
	goto b
d:
	if g == 5 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn11865(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = t
g:
	*(*float32)(unsafe.Add(b, uint32(e+d<<2))) = base.F32_demote_f64(i)
	h = d + 1
	goto e
f:
	s = *(*float64)(unsafe.Add(b, uint32(c)))
	i = s
	goto g
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, f, g, c, h, i, j, n, o, d, e, k int32
	l = m.G0
	f = l + -64
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	g = l0
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l1 + g<<3
	i = int32(*(*int16)(unsafe.Add(b, uint32(h)+4)))
	if 0 <= i {
		goto b
	}
	o = int32(*(*int16)(unsafe.Add(b, uint32(h)+6)))
	*(*uint8)(unsafe.Add(b, uint32(l2+o))) = uint8(c)
	d = f + c<<2
	e = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = -1
	g = k
	c = e
	goto a
b:
	if !(l3 <= c) {
		j = c + 1
		n = int32(*(*int16)(unsafe.Add(b, uint32(h)+6)))
		*(*int32)(unsafe.Add(b, uint32(f+j<<2))) = n
		g = i
		c = j
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
e:
	d = d - 4
	e = e - 1
	goto c
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, c, k, l, n, o, p, q, r, s, f, t, g int32
	var u, v, d int32
	h = m.G0
	e = h - 16
	m.G0 = e
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	p = Fn11801(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	r = Fn11747(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn11462(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l0 - 8
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	if u == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1873(m, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+228))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn11750(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		d = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	d = c
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, f, c, d, g, h, i, e, j, k, r, s, t, l, n int32
	var o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch p - 1 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	m.StepsLeft = a - 1
	s = Fn11779(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	o = s
g:
	m.StepsLeft = a
	return o
b:
	l = 0
	if l3 == l {
		o = l
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if r == 1937334628 {
		goto b
	}
	goto a
e:
	c = l1 + 16
	d = 8435431
	g = 6
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h == i {
		goto i
	}
	k = h - i
j:
	if k != 0 {
		goto a
	}
	goto b
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	f = q - 100
	if 21 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&2130485 != 0 {
		goto b
	}
	goto a
i:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto h
	}
	k = 0
	goto j
f:
	m.StepsLeft = a
	return 0
}
func Fn1874(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn11747(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	p = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = o
	c = p
	i = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q&4 != 0 {
		goto f
	}
	j = c + 24
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r != 12 {
		d = c
		h = j
		e = k
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	d = s
	h = j
	e = k
c:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn11465(m, l0, e, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if w == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = x + 1
a:
	g = g - 1
	c = h
	i = e
	goto d
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
f:
	d = c
	h = c + 16
	e = i
	goto c
}
func Fn1952(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, c, n, o, p, q, r, s, t, e, f, u, v, g int32
	var h, w, x, y, z, i, j, A int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d - 32
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d-28)))
	m.StepsLeft = b - 1
	r = Fn9657(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn2070(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, v, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1863(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	w = Fn9580(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = j
	goto g
}
func Fn2011(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, e, l, c, f, g, h, d, i, j int64
	var k, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	k = 10331936
c:
	l = int64(*(*int32)(unsafe.Add(o, uint32(k+base.I32_wrap_i64(l1)<<2))))
	c = 63
	f = a>>(uint(c)%64)&100 + a
	n = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	g = 7
	h = base.I64_rem_s(l+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(n<<1))+6, g)
	d = h>>(uint(c)%64)&g + h
	if d == 0 {
		goto d
	}
	i = d
e:
	if l3 != 0 {
		goto f
	}
	j = d
g:
	return j
a:
	e = 0
	if base.B2i32(b == e)|base.B2i32(a != e) != 0 {
		k = 10331872
		goto c
	}
	goto b
d:
	i = 7
	goto e
f:
	j = i
	goto g
}
func Fn2043(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, x, r, s, d, y, e, g, f, h, i, t, j, k int32
	var l, n, z, A, u, v, o, B, w, C int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if uint32((x&223-65)&255) <= 25 {
		goto d
	}
	s = 1
	m.StepsLeft = a - 1
	d = Fn9579(m, s, c+s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	e = 10351616
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
d:
	r = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + r
	c = c + r
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, p, c)
	goto f
h:
	m.StepsLeft = a - 1
	h = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn26283(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto i
	}
	if uint32(h) < uint32(i) {
		goto j
	}
	t = i
k:
	j = d
	k = f
	l = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	n = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[11]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[11]))))
	if u == v {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
	o = u - v
b:
	if o == 0 {
		goto n
	}
	w = g
o:
	e = e + 12
	g = w
	goto g
i:
	o = 0
	goto b
j:
	t = h
	goto k
m:
	o = h - i
	goto b
n:
	B = *(*int32)(unsafe.Add(b, uint32(e+8)))
	w = B
	goto o
}
func Fn2048(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1970
	} else {
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	} else {
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if d == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	} else {
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	} else {
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if f == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	} else {
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if g == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if h == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
	}
	return
}
func Fn2084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, j, f, g, h, i, r, s, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == l1 {
		goto a
	}
	if uint32(c) < uint32(d) {
		goto b
	}
	e = d
c:
	if 2 < uint32(e) {
		goto d
	}
	j = e
e:
	f = l0
	g = l1
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto g
	}
	i = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[11]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[11]))))
	if k == l {
		f = f + i
		g = g + i
		h = h - i
		goto f
	}
	m.StepsLeft = a
	return k - l
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
d:
	j = 2
	goto e
g:
	n = 2
	if uint32(n) < uint32(c) {
		goto h
	}
	o = c
i:
	p = 2
	if uint32(p) < uint32(d) {
		goto j
	}
	q = d
k:
	m.StepsLeft = a
	return o - q
h:
	o = n
	goto i
j:
	q = p
	goto k
}
func Fn2098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, o, p, q, r, h, s, e, i, f, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	e = c
	i = g
c:
	if i <= 16 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn2031(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	m.StepsLeft = b - 1
	q = Fn9580(m, 8790349)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		e = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	f = Fn2031(m, e, e+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn9580(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, h, n, f, o, p, q, r, c, s, i, t, u, v, j int32
	var w, g, k, x, y, z, d int32
	_ = y
	e = 0
	if l0 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn26291(m, l0, 8994414)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn12502(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p != 0 {
		goto e
	}
	c = 0
f:
	m.StepsLeft = a - 1
	Fn12491(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn2156(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto g
	}
c:
	m.StepsLeft = a - 1
	j = Fn2156(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		d = e
		goto b
	}
	g = j
g:
	m.StepsLeft = a - 1
	k = Fn12598(m, 1389, 1388, g, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn2134(m, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	h = 0
	m.StepsLeft = a - 1
	Fn9110(m, h, 2, 8507669, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	q = Fn12499(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto f
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, d, e, g, h, i int32
	f = m.G0
	a = f - 48
	m.G0 = a
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l1)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l2
	m.StepsLeft = b - 1
	Fn9110(m, 0, l0, 8818263, a+16)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(c, uint32(a))) = l2
	m.StepsLeft = b - 1
	Fn9110(m, 0, 2, 8534156, a)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
d:
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = l2
	m.StepsLeft = b - 1
	Fn9110(m, 0, l0, 8818286, a+32)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
}
func Fn2213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, B, s, C, h, c, D, E, e, F, t, u, i, j, v int32
	var w, G, H, x, f, y, g, z, I, k, A, J, l, n, o, p int32
	var q, K int32
	d = 0
	r = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != r {
		goto d
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[13]))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 8 {
		goto e
	}
	k = c
f:
	A = 1
	if k == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = 3
	n = h
	o = A
	p = J + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, p, q, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	s = 1
	m.StepsLeft = a - 1
	Fn9610(m, s, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = r
		n = d
		o = d
		p = d
		q = 0
		goto c
	}
h:
	m.StepsLeft = a
	return
e:
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = *(*int32)(unsafe.Add(b, uint32(E)+16))
	if e == c {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if F&1 != 0 {
		goto i
	}
	x = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto b
	}
	if f != 0 {
		x = f
		goto j
	}
	g = y
b:
	z = g
k:
	if z != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[13]))
	k = I
	goto f
i:
	t = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if t == 0 {
		goto l
	}
	u = t + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = u - 1
	v = 0
	w = base.B2i32(j != v)
	if j == v {
		g = w
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+i)))
	if H != c {
		u = j
		i = i + 4
		goto m
	}
	g = w
	goto b
l:
	z = 0
	goto k
g:
	l = 9
	n = h
	o = A
	p = d
	q = 18
	goto c
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, d, ax, ay, c, h, i, j, az, L, aA, k, g, N, O, P int32
	var l, Q, R, n, o, S, T, p, q, U, r, s, V, t, u, W int32
	var X, Y, Z, aa, ab, ac, ad, aB, v, ae, af, w, ag, x, y, ah int32
	var z, A, ai, B, C, aj, ak, D, E, e, aC, F, G, H, I, al int32
	var am, an, aD, ao, J, ap, K, f, aq, aE, aF, ar, as, at, au, av int32
	var aG, aH, aI, aJ, aK int32
	aw = m.G0
	d = aw - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	ax = Fn16652(m, l1, l2, d+12)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 < ax {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c != 0 {
		goto f
	}
g:
	aJ = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn15308(m, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
f:
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = i - 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if az&4 != 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(aB+j<<2)))
	ae = 0
	af = 16
	w = int32(uint32(v) >> (uint(af) % 32))
	if w != 0 {
		goto j
	}
	ag = ae
k:
	if w != 0 {
		goto l
	}
	x = v
m:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto n
	}
	ah = 0
o:
	if y != 0 {
		goto p
	}
	z = x
q:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto r
	}
	ai = 0
s:
	if A != 0 {
		goto t
	}
	B = z
u:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto v
	}
	aj = 0
w:
	if C != 0 {
		goto x
	}
	ak = B
y:
	D = j<<5 | base.B2i32(v != ae) | ag | ah | ai | aj + base.B2i32(1 < uint32(ak))
c:
	E = base.I32_div_s(D+7, int32(8))
	m.StepsLeft = a - 1
	e = Fn9571(m, E&-8+24)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = E
	F = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	G = e + 16
	m.StepsLeft = a - 1
	H = Fn15305(m, c)
	b = m.M
	a = m.StepsLeft
	I = base.I32_div_s(H+7, int32(8))
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if al == F {
		goto z
	}
	if uint32(H+14) < 15 {
		goto a
	}
	am = 1
	an = 0
	aD = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ao = 2
	J = an - aD<<(uint(ao)%32)
	ap = an
	K = I
	f = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 31
	aE = *(*int32)(unsafe.Add(b, uint32(c)))
	aF = *(*int32)(unsafe.Add(b, uint32(aE+f&-4)))
	ar = 255
	as = J >> (uint(aq) % 32) & int32(uint32(aF)>>(uint(f<<3)%32)) & ar
	at = as + ap
	*(*uint8)(unsafe.Add(b, uint32(K+(G-am)))) = uint8(at)
	au = 1
	av = K - au
	if av != 0 {
		J = J + au
		ap = base.B2i32(uint32(at&ar) < uint32(as))
		K = av
		f = int32(uint32(f+(am-al<<(uint(ao)%32)))>>(uint(aq)%32)) + f
		goto A
	}
a:
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(G+E))) = uint8(aG)
	m.StepsLeft = a - 1
	aH = Fn26283(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9664(m, l0, l3, aH, e)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto g
h:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < L {
		goto B
	}
	ac = h
C:
	if i != 0 {
		goto D
	}
	ad = 0
E:
	D = ad
	goto c
B:
	aA = *(*int32)(unsafe.Add(b, uint32(c)))
	k = aA
	g = j
	N = h
	O = L
	P = h
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto G
	}
	l = -1
H:
	Q = 0
	R = 16
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	o = int32(uint32(n) >> (uint(R) % 32))
	if o != 0 {
		goto I
	}
	S = Q
J:
	T = 0
	if o != 0 {
		goto K
	}
	p = n
L:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto M
	}
	U = T
N:
	if q != 0 {
		goto O
	}
	r = p
P:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto Q
	}
	V = 0
R:
	if s != 0 {
		goto S
	}
	t = r
T:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto U
	}
	W = 0
V:
	if u != 0 {
		goto W
	}
	X = t
X:
	if g != 0 {
		goto Y
	}
	Y = S | base.B2i32(n != T) | U | V | W + base.B2i32(1 < uint32(X))
Z:
	Z = (l^-1)&32 + N + Y
	aa = 1
	ab = O - aa
	if ab != 0 {
		k = k + 4
		g = g - aa
		N = Z
		O = ab
		P = l
		goto F
	}
	ac = Z
	goto C
G:
	l = P
	goto H
I:
	S = R
	goto J
K:
	p = o
	goto L
M:
	U = 8
	goto N
O:
	r = q
	goto P
Q:
	V = 4
	goto R
S:
	t = s
	goto T
U:
	W = 2
	goto V
W:
	X = u
	goto X
Y:
	Y = Q
	goto Z
D:
	ad = ac
	goto E
i:
	D = 0
	goto c
j:
	ag = af
	goto k
l:
	x = w
	goto m
n:
	ah = 8
	goto o
p:
	z = y
	goto q
r:
	ai = 4
	goto s
t:
	B = A
	goto u
v:
	aj = 2
	goto w
x:
	ak = C
	goto y
z:
	if uint32(H+14) < 15 {
		goto a
	}
	if I == 0 {
		goto a
	}
	base.MemoryFill(m, G, int32(0), I)
	goto a
	goto a
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, j, k, g, d, l, h, e, n, o, p int32
	i = m.G0
	c = i - 80
	m.G0 = c
	f = c + 16
	m.StepsLeft = a - 1
	j = Fn16648(m, l1, l2, f, 64, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto b
	}
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn9571(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(h+e))) = uint8(n)
	m.StepsLeft = a - 1
	o = Fn26283(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9664(m, l0, l3, o, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	base.MemoryCopy(m, h, f, e)
	goto e
}
func Fn2338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[14]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10724288
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != h {
		goto d
	}
	d = h
e:
	e = l0
	f = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < f {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[15])))
	o = n | e
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	m.StepsLeft = a
	return d + 1
a:
	h = j
	goto b
h:
	c = c + 1
	i = i + 4
	goto c
d:
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	if k < l0 {
		goto h
	}
	d = c
	goto e
g:
	l = e&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(l)
	e = int32(uint32(e) >> 6)
	f = f - 1
	goto f
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, c, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto b
	}
c:
	if l2 == 0 {
		goto d
	}
	if base.B2i32(b == 0)|base.B2i32(b != l3-16) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 255 {
		goto a
	}
	d = l3
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 - j
	e = d
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 - (g + h)
	goto c
d:
	e = l3
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2147090432
	d = l3 + 16
	c = l3
	goto e
}
func Fn2445(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, e, f, n, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	k = Fn9648(m, j, 8824648, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d-72))))
	if o != 1 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if p != 0 {
		goto e
	}
	g = 255
f:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8787467, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	g = -1
	goto f
}
func Fn2495(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, j, k, l, n, c, o, f, g, p, q, r, s int32
	d = l0 - 4
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if k == 1 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+72))
	f = o - 1
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = f
	g = c + 72
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11377(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11811(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn11494(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn9568(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	m.StepsLeft = a - 1
	Fn11728(m, l+40, l0-16, 1556)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn11805(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, j, k, l, c, n, g, h, o, p, q, d, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == o {
		goto d
	}
	d = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 16
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == j {
		goto f
	}
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 16
	goto c
f:
	m.StepsLeft = b - 1
	Fn11390(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = l
		goto g
	}
h:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn11390(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q
	goto e
}
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k == l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn2628(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn2637(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn2638(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn2640(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn2638(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = r
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k != l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn2628(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn2637(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn2638(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn2640(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn2638(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = base.B2i32(r == 0)
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn2670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2671(m, f, l1, 1734, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 26) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2673(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, c, o, f, p, g, h, i, d, j, k, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 1 {
		goto b
	}
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 6 {
		goto c
	}
	k = 0
	m.StepsLeft = a - 1
	Fn2671(m, f, l1, 1736, k, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == 127)|base.B2i32(uint32(j) < 32) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, j, r, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 1 {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn2671(m, f, l1, 1741, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(j-33) <= 93 {
		goto g
	}
	k = 1
h:
	if k == 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	r = Fn26155(m, j)
	b = m.M
	a = m.StepsLeft
	k = r
	goto h
}
func Fn2681(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2671(m, f, l1, 1744, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, O, w, P, Q, R, S, T, x, y, i, c, j, d, k, z int32
	var U, V, l, A, B, C, n, o, W, X, Y, D, E, p, e, q int32
	var f, r, F, Z, aa, s, G, H, I, t, u, ab, ac, ad, J, K int32
	var L, h, ae, af, ag, ah, N, v, ai int32
	m.StepsLeft = a - 1
	g = Fn12492(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn12507(m, l0, 8949227)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12503(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)))
	if T == 0 {
		h = l0
		goto b
	}
	x = 8999714
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y != 0 {
		goto g
	}
	C = x
h:
	n = C
	o = 0
c:
	m.StepsLeft = a - 1
	W = Fn26165(m, o)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	Y = Fn26165(m, X)
	b = m.M
	a = m.StepsLeft
	if W-Y == 0 {
		goto i
	}
	D = 8996874
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if E != 0 {
		goto j
	}
	I = D
k:
	t = I
	u = 0
d:
	m.StepsLeft = a - 1
	ab = Fn26165(m, u)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	ad = Fn26165(m, ac)
	b = m.M
	a = m.StepsLeft
	J = ab - ad
	if J != 0 {
		goto l
	}
	K = 16
m:
	L = l0 + K
	if J != 0 {
		v = L
		goto e
	}
	h = L
b:
	m.StepsLeft = a - 1
	ae = Fn12044(m, h, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ag = Fn9093(m, h, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto o
	}
	N = 0
p:
	v = N
e:
	m.StepsLeft = a - 1
	Fn12491(m, g)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return v
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	i = l0 + 1
	c = x
	j = 7
	d = y
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	z = 0
	if base.B2i32(k == z)|base.B2i32(j == z) != 0 {
		n = c
		o = d
		goto c
	}
	if d != k {
		goto r
	}
s:
	l = 1
	A = c + l
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B != 0 {
		i = i + l
		c = A
		j = j - l
		d = B
		goto q
	}
	C = A
	goto h
r:
	m.StepsLeft = a - 1
	U = Fn26165(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn26165(m, k)
	b = m.M
	a = m.StepsLeft
	if U != V {
		n = c
		o = d
		goto c
	}
	goto s
i:
	h = l0 + 7
	goto b
j:
	p = l0 + 1
	e = D
	q = 16
	f = E
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = 0
	if base.B2i32(r == F)|base.B2i32(q == F) != 0 {
		t = e
		u = f
		goto d
	}
	if f != r {
		goto u
	}
v:
	s = 1
	G = e + s
	H = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if H != 0 {
		p = p + s
		e = G
		q = q - s
		f = H
		goto t
	}
	I = G
	goto k
u:
	m.StepsLeft = a - 1
	Z = Fn26165(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn26165(m, r)
	b = m.M
	a = m.StepsLeft
	if Z != aa {
		t = e
		u = f
		goto d
	}
	goto v
l:
	K = 0
	goto m
n:
	v = l1
	goto e
o:
	N = l1
	goto p
}
func Fn2914(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, d, e, f, l, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	m.StepsLeft = c - 1
	j = Fn9648(m, i, 8534176, b+16)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	s = Fn2885(m, e, p, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn12108(m, 0, 8860010, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	g = 3
	goto e
}
func Fn2945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, e, k, f, l, n, c, d, o, i, p, q, r int32
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	e = j
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn12451(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn26283(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn2683(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2683(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	base.MemoryCopy(m, i, f, c)
	goto f
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, i, q, r, e, j, s, c, d, t, k, u int32
	var f, l, v, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if o&255 == 2 {
		goto f
	}
	h = 75560884
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
h:
	m.StepsLeft = b - 1
	q = Fn2969(m, l1, l2, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	e = 0
	if l0 == e {
		c = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	c = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = t + 1
	if k == 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u
d:
	m.StepsLeft = b - 1
	l = Fn2958(m, f, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2967(m, w, l, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	i = n
	goto h
f:
	h = 75560932
	goto g
a:
	m.StepsLeft = b
	return
i:
	f = 0
	goto d
}
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, l, e, n, i, g, c, d, o, j, k int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	e = l
a:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, g, c)
	goto f
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, e, i, j, k, f, g, l, n, o, p, q int32
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn3073(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, q, g, r, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y, z int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn9635(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = d
	k = 9
	l = i
f:
	n = 0
	m.StepsLeft = a - 1
	Fn9611(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x-16)))
	m.StepsLeft = a - 1
	Fn2728(m, y, o, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn3150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn3153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, c, l, n, g, d, e, o, i, j int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n == 3 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	d = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g != 0 {
		goto f
	}
	goto d
g:
	base.MemoryCopy(m, i, g, d)
	goto h
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, x, o, p, y, z, g, h, A, q, i, r, d, e, B int32
	var s, C, D, t, j, u, k, l, E, f, F, v, G, H, I, w int32
	var J, K int32
	_ = y
	n = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != c {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		v = o
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto h
	}
	g = p
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h+(A|g)<<2)))
	if q == -1 {
		goto c
	}
	i = q + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == l1 {
		k = i
		goto d
	}
	d = i
	e = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != g) != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != C {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn26270(m, e+16, l1+16, s)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		k = d
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == -1 {
		goto c
	}
	j = t + h
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != l1 {
		d = j
		e = u
		goto j
	}
	k = j
d:
	l = k
k:
	if l != 0 {
		goto l
	}
	f = 0
m:
	if l3 != 0 {
		goto n
	}
o:
	if f == 0 {
		goto a
	}
	v = f
g:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0-16, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	if H != 0 {
		goto p
	}
	w = l4
q:
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b - 1
	J = Fn11761(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	m.StepsLeft = b
	return J
h:
	m.StepsLeft = b - 1
	y = Fn11993(m, l1)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = z
	goto i
c:
	l = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	f = E
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	goto o
f:
	m.StepsLeft = b
	return 0
p:
	w = 75657784
	goto q
}
func Fn3199(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, n, c, o, i, d, p, j, e, k, l, q, f, r, s int32
	var t, u, v, w int32
	g = 0
	h = l0 - 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn3203(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = l0 - 24
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		f = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	f = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	t = Fn3216(m, f, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3213(m, h, e, c-16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn11815(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c-24))) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p + 1
	goto e
}
func Fn3278(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, q, g, r, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn9635(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = d
	k = 9
	l = i
f:
	n = 0
	m.StepsLeft = a - 1
	Fn9611(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn3272(m, x-72, l1, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, l, d, n, g, o, p, h, q, i, r int32
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn9549(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn11433(m, e, 8, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 28
	m.StepsLeft = a - 1
	Fn3310(m, d, 8630014, 0, 8753212, 36)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	o = Fn3311(m, c+12, d, l2, 0, c+24, l3-g, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	i = q - 1
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	if i == 0 {
		goto c
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn3312(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3325(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, c, l, n, d, f, o, h, p, q, i, r, s, g int32
	var t, u int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	Fn11494(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = n
	f = l * 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11494(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9568(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if o != 0 {
		goto j
	}
k:
	i = 24
	d = d + i
	f = f - i
	goto h
j:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn11494(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	Fn11494(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9568(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, l, n, s, e, t, u, v, c, f, w, x, o, p, y, g int32
	var z, A, B, d, h, C, q, i, j, k int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch r - 7 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		k = 0
	}
c:
	m.StepsLeft = b
	return k
a:
	k = 0
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = u
	f = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if w != 0 {
		goto i
	}
j:
	c = c + (t<<1&8 ^ 24)
	f = f - 1
	goto h
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s != l1 {
		goto a
	}
	m.StepsLeft = b
	return l - 16
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		i = 0
	}
d:
	j = i
m:
	if j != 0 {
		k = j
		goto c
	}
	goto j
b:
	i = 0
	goto d
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = A
	h = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if C != 0 {
		goto o
	}
e:
	d = d + (z<<1&8 ^ 24)
	h = h - 1
	goto n
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if p == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y != l1 {
		goto b
	}
	j = o - 16
	goto m
o:
	m.StepsLeft = b - 1
	q = Fn3358(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		i = q
		goto d
	}
	goto e
	goto e
}
func Fn3396(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, k, l, n, o, d, f, p, q int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if i == 8 {
		goto d
	}
	e = 0
e:
	m.StepsLeft = c - 1
	k = Fn9649(m, h, e, 8637888, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
d:
	e = l0 + 16
	goto e
a:
	m.StepsLeft = c
	return
f:
	f = 0
	m.StepsLeft = c - 1
	Fn12108(m, f, 8465868, f)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if c != 0 {
		goto b
	}
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if e != 0 {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	if g != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	if i != 0 {
		goto h
	}
i:
	k = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn12033(m, 75563120)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(b, _consts[18])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12033(m, 75563104)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[19])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn12033(m, 75563136)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn12033(m, 75563168)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[21])) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn12033(m, 75563152)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[22])) = 0
	goto k
}
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	h := m.M
	var c, d, f, a, g, e int32
	c = l0
	d = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(uint32(l0+l1) <= uint32(c))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(h, uint32(l2))) = d
a:
	m.StepsLeft = b
	return f
d:
	a = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	g = a - 48
	if uint32(g&255) < 10 {
		e = g
		goto b
	}
	if uint32((a-97)&255) <= 5 {
		goto e
	}
	if 5 < uint32((a-65)&255) {
		goto a
	}
	e = a - 55
b:
	if 268435455 < uint32(d) {
		goto a
	}
	c = c + 1
	d = e&255 + d<<4
	goto c
e:
	e = a - 87
	goto b
}
func Fn3768(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c float64
	b = base.F64_mul(l0, l0)
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1)) != 0 {
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(b, base.F64_sub(float64(2), l1))), base.F64_mul(b, base.F64_sub(float64(3), l1))), float64(1))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		c = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, base.F64_mul(b, base.F64_neg(l1))), base.F64_mul(b, base.F64_mul(l1, float64(5)))), base.F64_mul(a, base.F64_mul(l1, float64(-8)))), base.F64_mul(l1, float64(4)))
	} else {
		c = float64(0)
	}
	return c
}
func Fn3770(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a float64
	b = float64(0)
	if base.F64_lt(l0, float64(-1)) != 0 {
		a = b
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(1)) == 0 {
		a = b
		goto a
	}
	a = base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_add(base.F64_add(l0, l0), float64(-3)), float64(0.9200000166893005)))), float64(1))
a:
	return a
b:
	return base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_sub(float64(-3), base.F64_add(l0, l0)), float64(0.9200000166893005)))), float64(1))
}
func Fn3948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g int32
	if l0 <= 0 {
		goto b
	}
	switch l1&3 - 2 {
	case 0:
		c = -1
		goto c
	case 1:
		goto d
	default:
	}
	c = 1
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	switch int32(uint32(l1)>>2) & 7 {
	case 0, 4:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	m.StepsLeft = a - 1
	Fn9618(m, 3, 8493950, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn9618(m, 2, 8991271, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn9618(m, 3, 8493911, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return 1
g:
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	m.StepsLeft = a
	return d
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = -1
	m.StepsLeft = a
	return 1
}
func Fn3951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, j, z, k, d, A, B, l, C, n, o, D, p, f int32
	var E, F, G, H, q, e, I, g, h, r, J, s, K, t, u, i int32
	var v, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = b - 1
	A = Fn3950(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	l = 1
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	if C != 0 {
		g = d
		h = l
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto g
	}
	p = d
	f = n
h:
	switch f {
	case 0:
		q = 8631063
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn9606(m, f)
	a = m.M
	b = m.StepsLeft
	e = H
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8609092, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = d
	h = l
c:
	r = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, h, r, r, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < u {
		goto m
	}
	i = 0
	if u < i {
		goto n
	}
	v = i
o:
	w = v
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto l
e:
	j = 1
	m.StepsLeft = b - 1
	Fn9610(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		k = 0
		g = k
		h = k
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	f = D
	goto h
d:
	e = q
	goto b
j:
	q = 8679681
	goto d
i:
	e = 8694079
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = G + 16
	goto b
m:
	w = t & 2147483647
	goto p
n:
	v = i - t | -2147483648
	goto o
}
func Fn3960(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, i, t, j, d, u, v, k, w, l, n, x, o, f int32
	var y, z, A, B, p, e, C, g, h, q, D, E, F, G, H int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = a - 1
	u = Fn3950(m, d, c+12, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	k = 1
	w = *(*int32)(unsafe.Add(b, _consts[23]))
	if w != 0 {
		g = d
		h = k
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 10 {
		goto g
	}
	o = d
	f = l
h:
	switch f {
	case 0:
		p = 8631063
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = a - 1
	B = Fn9606(m, f)
	b = m.M
	a = m.StepsLeft
	e = B
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8609092, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = d
	h = k
c:
	q = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, h, q, q, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3939(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn21615(m, F, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9610(m, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = 0
		g = j
		h = j
		goto c
	}
a:
	m.StepsLeft = a
	return
g:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	o = n + 8
	f = x
	goto h
d:
	e = p
	goto b
j:
	p = 8679681
	goto d
i:
	e = 8694079
	goto b
k:
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+16))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	e = A + 16
	goto b
}
func Fn3989(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, j, f, k, l, n, o, g, e, p, c, q, r int32
	var s int64
	h = m.G0
	d = h - 16
	m.G0 = d
	i = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	if i == 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn21827(m, 75565476)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a - 1
	k = Fn6292(m, d+12, 4, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn6334(m, 75568766)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	e = g
e:
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.B2i32(e != 0)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c
	m.StepsLeft = a - 1
	Fn21829(m, c+4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		r = 1
		*(*uint8)(unsafe.Add(b, _consts[24])) = uint8(r)
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = n
	goto e
}
func Fn4136(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var f, h, c, g int32
	var d, i, j, k, e int64
	f = 0
	if l0 == f {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if i == l1 {
		goto c
	}
d:
	c = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 192 {
		goto f
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != e)
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 1
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 21764864
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if h == 0 {
		goto g
	}
	goto d
f:
	g = c + (l0 - -64)
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = j - l1
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(g))) = k + l1
	c = c + 16
	goto e
}
func Fn4168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, j, k, u, v, w, d, e, h, x, l, y, z, A, B int32
	var n, o, C, p, q, D, E, f, g, i, F, r, G, H, I, J int32
	var s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	k = 2
	u = int32(uint32(j) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	w = v<<3&56 | j<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(w)
	d = c + 8
	e = l1 + 32
	h = k
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto c
	}
	o = 118
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(uint32(C)>>3) & 127
	if uint32(p) < uint32(o) {
		goto d
	}
	q = 246
e:
	m.StepsLeft = b - 1
	Fn4158(m, l1, 21767168, q-p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4158(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = l0
	g = l1
	i = 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(z)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(B)
	n = 4
	d = d + n
	e = e + n
	h = h - l
	goto b
d:
	q = o
	goto e
a:
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	r = 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(J)
	s = 4
	f = f + s
	g = g + s
	i = i - r
	goto f
}
func Fn4225(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p, q, r int32
	e = m.G0
	c = e - 48
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn10125(m, 8890063, 10)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn10125(m, 8884546, 13)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7953(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8798651
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8433469
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8593197
	d = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l + d
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8602846
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o + 16
	m.StepsLeft = a - 1
	Fn7956(m, 2, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7955(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9210(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.G0 = c + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, c, e, l, n, o, p, q, r, f, s, g, d int32
	var t, u int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	i = Fn9657(m, l1, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = k - 8
	m.StepsLeft = b - 1
	e = Fn9554(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn11658(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(o)+48)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(p)+56)) = 13
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(q)+64)) = 21785376
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(r)+68)) = f
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(s)+104)) = 2933
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
		*(*int32)(unsafe.Add(a, uint32(g)+96)) = 776
		*(*int32)(unsafe.Add(a, uint32(g)+88)) = d
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(u)+80)) = f
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn4628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, f, o, d, p, g, q int32
	m.StepsLeft = b - 1
	Fn4263(m, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4263(m, c-40)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if l == 0 {
		goto c
	}
	f = c - 16
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-24)))
	p = *(*int32)(unsafe.Add(a, uint32(c-20)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	e = 0
	m.StepsLeft = b - 1
	Fn12108(m, e, 8539449, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	goto f
}
func Fn4634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, k, l, d, n int32
	var f, g int64
	h = m.G0
	c = h - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) <= 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9610(m, 0, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
	f = 4294967348
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = f
	m.StepsLeft = a - 1
	Fn4631(m, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	g = 4294967368
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = g
	m.StepsLeft = a - 1
	Fn4635(m, c+16, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i != 1 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn4669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, e, o, p, f, q, r, s, c, g, h, t, u int32
	var v, w, i int32
	var x, y, j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	l = Fn23289(m, k, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = i
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if e < o {
		goto c
	}
d:
	m.StepsLeft = b - 1
	q = Fn23296(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	c = s
	g = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h <= t {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	m.StepsLeft = b - 1
	y = m.T0[v].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = y
g:
	m.StepsLeft = b
	return base.I32_wrap_i64(j)
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(p+e<<1))))
	if uint32(f) <= 55295 {
		c = d
		g = f
		goto e
	}
	goto d
f:
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	j = x + base.I64_extend_i32_u(h)
	goto g
}
func Fn4744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, e, c, n, o, f, p, q, g, h, r, s, i, j, t int32
	var k int32
	if l2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn9554(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11658(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e - 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 21801632
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	g = e - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	s = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>28))+uint32(_consts[28]))))
	i = s
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(base.B2i32(i == 2))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+108))
	k = t
f:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	m.StepsLeft = b
	return c
b:
	d = 0
	m.StepsLeft = b - 1
	Fn12108(m, d, 8750452, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	i = -1
	goto d
e:
	k = 0
	goto f
}
func Fn4774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, o, f, p, g, q, e, r, s, h, t, u, i, j int32
	var k, l, v int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4263(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != f {
		goto c
	}
	e = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn9635(m, e, c+12, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	i = e
	j = 9
	k = h
e:
	l = 0
	m.StepsLeft = a - 1
	Fn9611(m, j, k, l, l, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = d
	j = f
	k = d
	goto e
d:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	goto b
}
func Fn5148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, e, i, j, k, f, g, l, h int32
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b) {
		h = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= i {
		goto d
	}
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = k | 63232
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l+g<<2))) = f
	goto c
a:
	m.StepsLeft = c
	return h
f:
	h = 15
	goto a
b:
	goto f
d:
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = j
	goto e
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, f, g, h, d, e, i, j, x, y, k, z, l, n, A, o int32
	var B, C, c, p, q, D, E, r, F, s, t, G, u, H, I, J int32
	var v int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = w
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= 65535 {
		goto d
	}
	if uint32(g) < uint32(h+4) {
		goto a
	}
	e = int32(uint32(d-65536)>>10) | 55296
	if l1 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+B))) = uint8(C)
f:
	c = d&1023 | 56320
g:
	if l1 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+G))) = uint8(c)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + t
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u+H))) = uint8(I)
i:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = J + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	f = v
	goto b
j:
	m.StepsLeft = b
	return 15
c:
	m.StepsLeft = b
	return 0
a:
	goto j
d:
	if uint32(h+2) <= uint32(g) {
		c = d
		goto g
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(k+z))) = uint8(e)
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p+D))) = uint8(E)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(c)
	goto i
}
func Fn5290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, e int32
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	switch g - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	}
	m.StepsLeft = a - 1
	z = Fn5093(m, c, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
j:
	m.StepsLeft = a
	return e
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = f
	goto c
i:
	m.StepsLeft = a - 1
	x = Fn5081(m, c, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
h:
	m.StepsLeft = a - 1
	v = Fn5090(m, c, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
g:
	m.StepsLeft = a - 1
	t = Fn5078(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
f:
	m.StepsLeft = a - 1
	r = Fn5103(m, c, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
e:
	m.StepsLeft = a - 1
	p = Fn5106(m, c, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	d = Fn5289(m, c, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	k = Fn5070(m, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto j
	}
	m.StepsLeft = a - 1
	n = Fn5071(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var c, e, a, d, f, g, h, i, j int32
	c = l0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 4
	if uint32(l1) < uint32(e) {
		j = c
		goto b
	}
	a = *(*int32)(unsafe.Add(k, uint32(c)))
	d = 16843009
	f = -1
	g = a ^ l2*16843009
	h = ((a^640034342-d|(a^218959117-d|(a-d)))&(a^f) | (g-d)&(g^f)) & -2139062144
	if h == 0 {
		c = e
		goto a
	}
	i = 16843009
	j = e + int32(uint32((h-1)&i*i)>>24) - 5
b:
	m.StepsLeft = b
	return j
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, l, n, d, o, p, e, f, g, q, r int32
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto c
	}
	e = c
d:
	m.StepsLeft = a
	return e
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(f) <= 1114111 {
		goto f
	}
g:
	c = c + 1
	goto b
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[29]))))
	if i != 255 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 59 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn5051(m, l, c, 28)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
i:
	m.StepsLeft = a - 1
	o = Fn5439(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto d
h:
	d = c + 1
	goto i
a:
	m.StepsLeft = a
	return 0
f:
	g = f << 4
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g | r
	goto g
}
func Fn5500(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, s, t, e, l, n, o, p, u, v int32
	var w, f, q, r int32
	_ = w
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c = base.B2i32(i == g)
	j = h
	d = g
	k = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	e = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = l - 179
	if int32(1)<<(uint(n)%32)&165 != 0 {
		goto e
	}
	o = 0
f:
	p = 0
	if base.B2i32(o == p)&base.B2i32(l != 101) == p {
		goto g
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	w = Fn4878(m, v)
	b = m.M
	a = m.StepsLeft
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if r == f {
		e = f
		goto d
	}
	c = 0
	j = q
	d = f
	k = r
	goto a
c:
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = *(*int32)(unsafe.Add(b, uint32(s+k<<2-4)))
	c = 1
	d = t
	goto a
h:
	m.StepsLeft = a
	return
e:
	o = base.B2i32(uint32(n) <= 7)
	goto f
g:
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if u == 2 {
		goto h
	}
	goto b
	goto b
}
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	c = Fn5656(m, 7, l1+16, h, l4, 22933712, 4, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	d = Fn5656(m, 7, l2+16, j, l4, 22933712, 4, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5568(m, c, d, 22933712, l3, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	if f&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g&64 == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if g&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn26296(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn5641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, k, l, n, f, g, o, p, q, r, d int32
	_, _ = i, o
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	e = -1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	l = Fn5556(m, l1+16, k, c+12, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		d = e
		goto a
	}
	g = 0
	o = 75567692
	p = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	Fn26296(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[31])) = f
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[30])) = q
	if l5 != 16 {
		d = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn5538(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	i = 75567692
	j = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	Fn26296(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[30])) = 0
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, e, f, n, o, g, h, p int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	j = *(*int32)(unsafe.Add(b, _consts[32]))
	k = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	c = Fn5876(m, l2, l3, l5, l4, j, k, d+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	f = Fn9571(m, e+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = o + 1
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return l3
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, f, c+16, g)
	goto d
e:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5698(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, b, f, g, h int32
	if uint32(l0-10434) <= 281 {
		goto a
	}
	h = 0
b:
	return h
a:
	if base.B2i32(l0 != 10596)&base.B2i32(9 < uint32(l0-10598)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[34]))))
	if 57344 < uint32(b) {
		goto d
	}
	f = b
e:
	if 61440 < uint32(b) {
		goto f
	}
	g = f
g:
	h = g
	goto b
c:
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[34]))))
	if 57344 < uint32(a) {
		goto h
	}
	d = a
i:
	if 61440 < uint32(a) {
		goto j
	}
	e = d
k:
	*(*int32)(unsafe.Add(c, uint32(l1))) = e
	return 8419
h:
	d = a | 983040
	goto i
j:
	e = a | 65536
	goto k
d:
	f = b | 983040
	goto e
f:
	g = b | 65536
	goto g
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, i, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	d = 0
	e = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(f+g) <= uint32(b) {
			break
		}
		h = l2 + d
		if uint32(l2+l3<<2) <= uint32(h) {
			break
		}
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		j = i & 255
		if i <= -97 {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[35]))))
			if k != 0 {
				l = k
			} else {
				l = -1
			}
			n = l
		} else {
			n = j
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		b = b + 1
		d = d + 4
		e = e - 1
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn5951(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, c, k, l, g, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn26296(m, e)
	b = m.M
	a = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn26296(m, j)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if o&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn11831(m, d, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a - 1
		Fn26296(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, e, f, j, k, l, g, n, o, r, s, t, u int32
	var v, w, x, y, z, h, i int32
	p = m.G0
	c = p - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 1
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if q != 11 {
		goto b
	}
	e = l1 + 16
	f = 8663245
	j = 11
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == l {
		goto e
	}
	o = k - l
f:
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn11761(m, d+88, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = r
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	t = Fn11915(m, l1, c+12, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 4 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn6013(m, d, l1, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
h:
	if h != 0 {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 1
	i = l4
	goto c
e:
	g = 1
	n = j - g
	if n != 0 {
		e = e + g
		f = f + g
		j = n
		goto d
	}
	o = 0
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	w = Fn6012(m, d, v, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto h
}
func Fn6157(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, e, l, n, f, o, p, g, q, r, s int32
	var t, u int32
	_ = q
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	j = Fn9648(m, i, 8865180, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = e - n
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn6153(m, f, s, t, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	g = 0
	m.StepsLeft = c - 1
	q = Fn10176(m, p, g, 8465438, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6171(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, l, c, n, e, o, p, f, q, g, r, s, t int32
	var u, h, v, w int32
	_, _, _ = o, r, v
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	c = *(*int32)(unsafe.Add(b, uint32(d-l)))
	if c == 0 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(c)+106)))
	if f&8 != 0 {
		goto d
	}
	if f&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, _consts[36]))
	h = 0
	m.StepsLeft = a - 1
	v = Fn10176(m, u, h, 8798906, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, _consts[36]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn10176(m, n, e, 8465889, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, _consts[36]))
	g = 0
	m.StepsLeft = a - 1
	r = Fn10176(m, q, g, 8921755, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	m.StepsLeft = a
	return
}
func Fn6197(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, p, q, h, r, i, s, j, k, g, t, u, f int32
	var l, n, v, w, x, y, z, A, B, C, D, E, F int32
	_, _ = w, E
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if e == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o&4 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = i + (s|c)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		goto b
	}
	g = k + i
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == t {
		goto i
	}
j:
	j = g + 12
	goto h
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	E = Fn9425(m, c, 3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if c == A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if c == D {
		goto a
	}
	goto e
k:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l - n
	if n < l {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	w = Fn11493(m, v, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if c == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c != z {
		goto e
	}
	goto a
c:
	goto k
b:
	f = 0
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 0 {
		f = h
		goto c
	}
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if u == 0 {
		f = g
		goto c
	}
	goto j
f:
	m.StepsLeft = b
	return
}
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, f, j, k, l, n, c, o, g, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2 != 0 {
		goto a
	}
	d = 0
b:
	if d != 0 {
		goto c
	}
	e = h
d:
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if g&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = i
	goto b
c:
	e = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn8430(m, l1, f+16, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12033(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	goto g
}
func Fn6204(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, c, k, d, e, l, g, n, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto g
	}
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(n)
	h = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto d
e:
	h = c
	goto i
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, g, c+16, d)
	goto h
}
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, g, d, e, c, n, o, p, q, f, r, s int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if h == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn9574(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = l0
	e = l1
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(u)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	i = Fn9575(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		g = i
		goto c
	}
b:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(q+c+f))) = uint8(s)
	d = d + f
	e = e - f
	c = c + 2
	goto d
}
func Fn6317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, D, d, o, E, F, G, p, H, q, I, r, s, h, J, K int32
	var f, L, k, N, t, u, O, v, g, i, l, w, x, y, z, n int32
	var A, B, C, P, j, c int32
	var Q, R, S, T int64
	e = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != 4 {
		c = e
		goto a
	}
	d = e
	o = l0 - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 4 {
		goto f
	}
	j = 1
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		c = j
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		c = j
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		c = j
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		c = j
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (I|d)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	h = s + q
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == J {
		goto i
	}
j:
	r = h + 12
	goto h
k:
	if f == 0 {
		c = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 16 {
		c = e
		goto a
	}
	t = 1
	u = o + 8
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(O) >> (uint(t) % 32))
	g = 0
	i = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	P = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(P)
	g = g + 1
	i = i + 2
	goto l
d:
	goto k
b:
	f = 0
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(F) <= uint32(d) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if H != 0 {
		f = p
		goto d
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if K == 0 {
		f = h
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(g) {
		d = d + t
		o = u
		goto e
	}
	c = e
	goto a
c:
	goto m
}
func Fn6318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, k, l, n, d, e, f, g, h, w, x, y, z, A, p int64
	var q, r, s, t, B, u, o, C, v int64
	var i int32
	c = 0
	j = c
	k = c
	l = c
	n = c
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 4 {
			d = 0
			e = j
			f = k
			g = l
			h = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if d == 64 {
					break
				}
				w = *(*int64)(unsafe.Add(a, uint32(l1+i<<3)))
				if base.B2i32(int64(uint64(w)>>(uint(d)%64))&1 == 0) == 0 {
					x = *(*int64)(unsafe.Add(a, uint32(l0)))
					y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					p = A ^ e
					q = x ^ f
					r = y ^ g
					s = z ^ h
				} else {
					p = e
					q = f
					r = g
					s = h
				}
				t = *(*int64)(unsafe.Add(a, uint32(l0)))
				B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				u = t ^ B
				o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ o
				C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				v = o ^ C
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(v, int64(45))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ o<<17
				*(*int64)(unsafe.Add(a, uint32(l0))) = t ^ v
				d = d + 1
				e = p
				f = q
				g = r
				h = s
				continue
				break
			}
			j = e
			k = f
			l = g
			n = h
			i = i + 1
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = b
	return
}
func Fn6360(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, l, d, n, o, p, q, f, r int32
	var g, s, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-12)))
	l = *(*int32)(unsafe.Add(b, uint32(e-16)))
	d = 0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[23]))
	if p != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	h = s<<(uint(base.I64_extend_i32_u(d<<3))%64) | g
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = q + d
	if uint32(f) < 8 {
		d = f
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(h)>>11)), float64(1.1102230246251565e-16))
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn6389(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[39]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, g, c, d, l, h, n int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	j = Fn9657(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e-16))) = l1
	*(*int64)(unsafe.Add(a, uint32(e-12))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	c = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto b
	}
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	base.MemoryCopy(m, h, g, c)
	goto c
}
func Fn6424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[39]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, g, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p&33554431 == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn6431(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if l == n {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn6449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, f, c, h, i, j, k, l, n, o, e int32
	var p, q int64
	g = m.G0
	d = g - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&2097152 != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	m.StepsLeft = b - 1
	n = Fn9954(m, d+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = n
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	if f&2 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[43]))
		l = *(*int32)(unsafe.Add(a, uint32(k)+228))
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(i)
		p = *(*int64)(unsafe.Add(a, _consts[41]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
		j = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(j)
		e = c
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn6451(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, f, n, o, g, p, d, h, q, i, e int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&2097152 != 0 {
		goto d
	}
	h = 2
	if d&31457279 == 0 {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q != 0 {
		e = h
		goto a
	}
	if d&32768 != 0 {
		goto e
	}
	i = 3
f:
	e = i
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
h:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, _consts[23]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = a - 1
	Fn12108(m, g, 8466016, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[39]))
	if n == o {
		goto g
	}
	goto j
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	i = 2
	goto f
}
func Fn6519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[39]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6609(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, f, l, n, g, o, d, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8466016, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if l == n {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn6431(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p&33554431 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, d, l, f, n, o, p, g, e, c, h, q, r, s int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k-32)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+72))
	switch l {
	case 0, 3:
		goto a
	default:
	}
	o = *(*int32)(unsafe.Add(b, _consts[44]))
	if d != o {
		goto d
	}
	g = l0
e:
	e = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		e = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == 1 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
a:
	f = 0
	m.StepsLeft = a - 1
	Fn12108(m, f, 8780706, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(d)+180))
	g = p
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn12108(m, c, 8617926, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[45]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6720(m, 8444651)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6722(m, 2, 8676386)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn11620(m, l1, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if !(d < 0) {
		*(*int32)(unsafe.Add(b, uint32(l2+l3))) = d
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	Fn9110(m, 8393365, 2, 8995559, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn12108(m, c, 8617926, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[45]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6720(m, 8444651)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6722(m, 2, 8676386)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn11620(m, l1, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if !(d <= 0) {
		*(*int32)(unsafe.Add(b, uint32(l2+l3))) = d
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	Fn9110(m, 8541150, 2, 8996394, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, n, o, p, q, f, g, r, s, d, h, t, u, i int32
	var j, v, w, c, x int32
	if l5 != 16 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8617926, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[45]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6720(m, 8444651)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6722(m, 2, 8676386)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 4 {
		goto i
	}
	d = f
j:
	if d == 3 {
		goto k
	}
	i = d
l:
	if i == 2 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	w = Fn26257(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(w != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	if c == 0 {
		goto o
	}
f:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto e
b:
	c = 1
	goto e
i:
	g = 4
	m.StepsLeft = a - 1
	r = Fn11890(m, l1+16, g, 8679681, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = s
	goto j
k:
	h = 3
	m.StepsLeft = a - 1
	t = Fn11890(m, l1+16, h, 8505045, h)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = u
	goto l
m:
	j = 2
	m.StepsLeft = a - 1
	v = Fn11890(m, l1+16, j, 8605744, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn9110(m, 8594827, 8192, 8783602, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if f == 1 {
		goto c
	}
	h = 1
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn10203(m, 0, l0, l3, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
b:
	n = 0
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(n)
e:
	d = l1
	e = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	c = 0
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = c
	m.StepsLeft = a - 1
	Fn9110(m, c, 2, 8553563, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12033(m, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 0
	goto b
g:
	m.StepsLeft = a - 1
	Fn12033(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = d - 1
	e = e + 16
	goto f
}
func Fn6812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, e, n, f, g, d, o, p, h, q, i int32
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	m.StepsLeft = c - 1
	Fn6809(m, 75572248, 1, b+16, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 0 {
		goto d
	}
	i = f
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	e = 6
	goto c
a:
	m.StepsLeft = c
	return 0
d:
	if g == 6 {
		goto f
	}
	h = f
g:
	m.StepsLeft = c - 1
	Fn12033(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = h
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	h = 0
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto i
}
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, f, n, o, p, q int32
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if l != 0 {
		goto f
	}
	f = 75572264
g:
	m.StepsLeft = b - 1
	Fn6809(m, f, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn6810(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return o
b:
	d = 6
	goto c
d:
	e = 6
	goto e
f:
	f = 75572344
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn6851(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, g, p, h, q, d, i, j, k, r, e, l, s, c int32
	var t int32
	var u int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto c
	}
	d = f - 40
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i&65280 == 0 {
		c = d
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	e = d
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	c = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8792367, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if r == 0 {
		c = k
		goto a
	}
	e = k
	goto e
}
func Fn6856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, g, o, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d-44)))
	if p == 3 {
		goto a
	}
	e = d - 40
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		c = e
		goto b
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto b
	}
	f = j
	goto e
}
func Fn6893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, p, q, i, j, g, k, l, n, c, d, r, o, s, e int32
	f = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if p == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(q-72)))
	if i == 0 {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	l = 0
	if l < k {
		goto c
	}
	n = l
d:
	c = n
e:
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(s)
	e = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.StepsLeft = b
	return
b:
	c = 0
	goto e
c:
	n = k
	goto d
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, o, g, c)
	goto h
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, e, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn11798(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&64 != 0 {
		goto f
	}
	e = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = Fn6927(m, l0-56, n, c, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn11779(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	e = 6
	goto g
}
func Fn7076(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, d, l, n, o, p, q, r, s, t int32
	var g, u int32
	_ = s
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if j == 0 {
		goto e
	}
	f = l0 + 16
	d = c - 4168
	l = *(*int32)(unsafe.Add(b, uint32(c-4096)))
	if l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c-4104))))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn7066(m, f, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn7065(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c-4144))))
	if r&2 != 0 {
		goto g
	}
c:
	g = c - 4088
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = u + 1
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8769851, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	s = Fn7066(m, f, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, e, k, f, l, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8627637, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = d - 4128
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7065(m, d-4168)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	r = Fn9444(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8769851, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, e, l, f, n, o, p, d, q, g, r, h, s, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 4128
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7065(m, c-4168)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn9437(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 10 {
		goto d
	}
	g = c - 4088
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = r + 1
e:
	h = *(*int32)(unsafe.Add(b, uint32(d&255<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if s&64 != 0 {
		goto f
	}
	i = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn12108(m, f, 8769851, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if d != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	i = 6
	goto g
}
func Fn7129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, f, g, d, h, p, q, r, i int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn9648(m, k, 8637996, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = o - 12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f & 4
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(g == d)|base.B2i32((f^h)&2 == d) == d {
		goto c
	}
	i = h&3 | g
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	q = Fn10155(m, p, 8608355, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, e, g, h, i, p, f, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-20)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto f
	}
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = f
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 0 {
		goto e
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	f = i
	goto g
}
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = 75659008
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	e = j
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn11747(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = b
	return s
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if k != 0 {
		goto d
	}
e:
	e = c + 4
	goto a
d:
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	if f == l {
		goto f
	}
	d = f
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = q + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn11390(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[53]))
		d = o
		goto g
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn7177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, e, o, f, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8389961, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn7178(m, k-16, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	goto a
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, f, o, g, p, h, i, q, r, j, s, t int32
	var e int32
	k = m.G0
	c = k - 16
	m.G0 = c
	if l2 != 3 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn7191(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 75657784
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[55]))
	if d == f {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+248))
	g = *(*int32)(unsafe.Add(b, uint32(o)))
	p = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if f == p {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	h = c
f:
	i = 0
	m.StepsLeft = a - 1
	Fn10206(m, g, l0, d, l3, 1, h, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if r != 0 {
		goto g
	}
	j = 75657784
h:
	e = j
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn7178(m, l0-16, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
e:
	h = l1
	goto f
g:
	j = l3
	goto h
}
func Fn7282(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, d, p, g, h, q, e, i, r, s, c, t int32
	var u, v, w, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k+l*40)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	d = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto c
	}
	e = d
	i = g
d:
	switch i - 6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	v = Fn11866(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
g:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		j = c
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return c
f:
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+208))
	m.StepsLeft = b
	return s
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	e = h + 8
	i = q
	goto d
}
func Fn7343(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	_ = p
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if i == -1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d-39))))
	if k&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn12108(m, e, 8792987, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	p = Fn10176(m, o, 0, 9007946, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7354(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, g, l, c, n, h, e, o, p, q, r, s, t int32
	var u, f, v, w, x, y, z, A int32
	_, _ = s, z
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto e
	}
	c = d - 120
	m.StepsLeft = a - 1
	Fn7300(m, c, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = d - 96
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+64))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn7294(m, c, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	g = 0
	m.StepsLeft = a - 1
	Fn12108(m, g, 8792987, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn7293(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+64))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn7294(m, c, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
}
func Fn7365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if o == -1 {
		goto c
	}
	e = d - 40
	h = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8792987, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn7373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, n, d, o, p, e, q, r, f, s, t, g int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if n&4 == 0 {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, p, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	f = d
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = 0
	m.StepsLeft = b - 1
	Fn10206(m, f, s, t, c, g, g, l, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn11880(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 16
	if v != 0 {
		goto c
	}
	i = 2
d:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = 0
	goto d
}
func Fn7385(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, c, l, e, g, h, n, o, p, q, r, s, t, i int32
	var j, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = f - 88
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn12033(m, l0+48)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = f - 84
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if e <= 0 {
		goto e
	}
	h = g + e*40
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if n != 0 {
		goto f
	}
	i = e
g:
	j = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	e = j
	goto d
e:
	m.StepsLeft = a - 1
	u = Fn9572(m, g, 40)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	goto c
f:
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn11659(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn12033(m, q+r*40+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)))
		i = t
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn7472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, v, i, w, j, k, x, y, l, n, o, p, q int32
	var r, s int32
	var t, u, z, c, d float64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn12008(m, f+16, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto c
	}
	k = j
	u = t
d:
	m.StepsLeft = b - 1
	z = Fn12008(m, k+16, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = u
	d = z
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	l = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	n = 0
i:
	o = n
j:
	p = e - o
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
l:
	m.StepsLeft = b
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = t
	d = base.F64_convert_i32_s(y)
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		k = h
		u = base.F64_convert_i32_s(g)
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v < g {
		goto m
	}
	i = -1
n:
	o = i
	goto j
m:
	i = 1
	goto n
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto g
h:
	n = l
	goto i
k:
	s = p
	goto l
}
func Fn7496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, u, f, g, j, v, h, w, k, l, n, x, i, o int32
	var y, c, d, p, z, A, q, B, C, D, E, F, G, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 7 {
		goto e
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[56]))
	if g == f {
		i = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == 1 {
		n = j
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn10190(m, g)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 1 {
	case 0:
		n = h
		goto d
	case 1:
		goto f
	default:
		i = f
	}
c:
	o = i
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	Fn9110(m, 0, 8192, 8782342, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(p) < 2 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p - 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = A
i:
	m.StepsLeft = b - 1
	B = Fn11462(m, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = u
	goto j
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = x + 16
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k != 0 {
		goto k
	}
	l = 8607164
l:
	o = l
	goto g
k:
	l = k + 16
	goto l
a:
	m.StepsLeft = b
	return 0
h:
	q = d
	goto i
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, d, f, k, h, e, l, n, o, i, p, q, r int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g << 3
	f = g
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if !(uint32(f) < uint32(k)) {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h+d+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(d+i)))
	m.StepsLeft = b - 1
	q = Fn11465(m, l2, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = d + 8
	f = f + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	i = h
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn7710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, f, h, o, p, i, g, d, e, q, j, r int32
	k = m.G0
	c = k - 4096
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[57]))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn26283(m, f)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(o+1) {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn26277(m, c, f)
	b = m.M
	a = m.StepsLeft
	i = p
f:
	g = i
a:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	h = Fn26279(m, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[58])) = 48
	g = 0
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[58])) = 68
	g = 0
	goto a
g:
	m.StepsLeft = a - 1
	d = Fn26283(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn9571(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(r)
	goto b
i:
	base.MemoryCopy(m, j, c, d)
	goto j
}
func Fn7974(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, f, l, e, n, g, h, o, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = j
	f = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11494(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if q&1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+33)) = uint8(n)
	g = 0
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = g
	h = *(*int32)(unsafe.Add(b, uint32(e)+40))
	if h == g {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7975(m, h, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = d + (i<<1&8 ^ 24)
	f = f - 1
	goto c
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, o, p, q, g, f, r, s int32
	var t, u, v int32
	_ = u
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	d = -20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[59])))
	m.StepsLeft = a - 1
	n = Fn9313(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	d = d + 4
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, _consts[60]))
	if uint32(e) <= 4 {
		goto g
	}
	g = 8572854
h:
	m.StepsLeft = a - 1
	f = Fn10143(m, p, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = s + 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	u = Fn11482(m, t, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[61])))
	g = q
	goto h
}
func Fn7992(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, y, k, e, z, l, n, o, p, A, B, f, C, D, E int32
	var c, g, d, q, r, s, t, u, F, G, v, H, w, h, I, x int32
	var J, K, L, N int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 7 {
		goto f
	}
	l = 9
	n = e
	o = 1
	p = 6
g:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if B != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(f)+8))
	D = *(*int32)(unsafe.Add(b, uint32(f)+16))
	E = *(*int32)(unsafe.Add(b, uint32(f)+20))
	c = D
	g = E
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto i
	}
	q = 8
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+q))))
	if r != q {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	u = *(*int32)(unsafe.Add(b, _consts[62]))
	if t != u {
		goto k
	}
	v = s
l:
	H = *(*int32)(unsafe.Add(b, uint32(v-8)))
	w = int32(int64(d) | int64(int32(1)<<(uint(H-1)%32)))
m:
	c = c + (C<<1&8 ^ 24)
	g = g - 1
	d = w
	goto h
e:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		l = j
		n = k
		o = 0
		p = k
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8497089, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	goto c
i:
	h = d
	goto c
j:
	if r == 0 {
		w = d
		goto m
	}
	goto b
k:
	m.StepsLeft = a - 1
	F = Fn11912(m, t, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	v = G
	goto l
n:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = I - 56
	m.StepsLeft = a - 1
	J = Fn7994(m, x, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J|base.B2i32(i == 1) == 0 {
		goto o
	}
d:
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn7995(m, x, l0 - -64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8060(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, c, r, h, s, i, j, k, l, t, n int32
	var u, d, o float64
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn9638(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		o = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn9611(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if uint64(base.I64_reinterpret_f64(o)&9223372036854775807) < 9218868437227405312 {
		goto f
	}
	n = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*float64)(unsafe.Add(b, uint32(c)))
	o = u
	goto b
f:
	n = 3
	goto g
}
func Fn8163(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, i, d, p, j, e, f, g, q, c, r, s, t int32
	var h int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	i = *(*int32)(unsafe.Add(b, _consts[63]))
	if i != 0 {
		goto e
	}
	d = 75656880
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+20))
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = p * 24
	f = j
	g = j + 20
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if r&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn9677(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto g
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	d = i
	goto f
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 1
	goto i
}
func Fn8525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, j, k, c, l, d, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i-4)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch k - e {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		c = 8966675
		goto a
	case 3:
		goto e
	case 4:
		goto f
	default:
		f = e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	d = Fn10143(m, l, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
	goto g
d:
	c = 8679777
	goto a
f:
	c = 8391615
	goto a
c:
	c = 8607162
	goto a
e:
	c = 8956646
	goto a
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n, o, p, q, r, s int32
	var t, u, v int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, s, l3, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[65])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn10233(m, n+16, q+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, h, i, o, p, q, c, j, r, s, d, e, t int32
	var u, v, f int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = h + 16
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	p = Fn8796(m, l0, i, i+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	j = 75654064
	switch c {
	case 0:
		f = c
		goto b
	case 1:
		goto f
	default:
	}
	if c != 12 {
		goto g
	}
	d = j
	e = 8427064
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn10155(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = -1
b:
	m.StepsLeft = a
	return f
d:
	g = 0
	m.StepsLeft = a - 1
	l = Fn8796(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	r = Fn8572(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = -1
		goto b
	}
	d = 75654040
	e = 8575220
	goto c
f:
	d = j
	e = 8792575
	goto c
}
func Fn8689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 9104265
	e = 0
e:
	m.StepsLeft = b - 1
	Fn8632(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	k = l0 + 32
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn8645(m, c, c+e, k, y, 23967104, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 9104265
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4908(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn8682(m, l2, 8713625)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn8690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 9104265
	e = 0
e:
	m.StepsLeft = b - 1
	Fn8632(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	k = l0 + 40
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn8645(m, c, c+e, k, y, 23967104, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 9104265
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4908(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn8682(m, l2, 8756172)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, k, l, c, n, g, h, i, o, j int32
	var p int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	j = 1
c:
	m.StepsLeft = b
	return j
a:
	d = 0
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 23214960
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, 16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		d = c
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	g = 0
	if d == g {
		j = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	goto h
}
func Fn8727(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, k, l, n, o, p, q, f int32
	var r int64
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	h = 23214960
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9004372
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9004371
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = 0
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	n = Fn8717(m, d, c+8, 23214960)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, 23214960, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		d = b
	}
d:
	m.StepsLeft = a
	return d
e:
	d = 0
	goto d
b:
	m.StepsLeft = a
	return l2
c:
	m.StepsLeft = a - 1
	c = Fn8774(m, l0, b, l2)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, u, v, w, x, y, z, A, B, l, g, c, n, d, r int32
	var C, h, s, f, i, D, j, E, t, k, F, G, e, H, I, J int32
	var K, L, o int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = l1
	x = 23214960
	y = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x, 4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		o = p
		goto c
	}
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	r = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if base.B2i32(g == r)|base.B2i32(n == r)|base.B2i32(uint32(d) <= uint32(n)) != 0 {
		e = c
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(s)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn8752(m, f, n, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == s)|base.B2i32(uint32(d) <= uint32(i)) != 0 {
		e = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn8749(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn8752(m, f, i+1, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(d) <= uint32(j)) != 0 {
		e = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 46 {
		e = c
		goto a
	}
	t = 1
	m.StepsLeft = b - 1
	Fn8749(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn8752(m, f, j+t, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(d) <= uint32(k)) != 0 {
		e = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn8749(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn8752(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn8749(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = h + 16
	if e == 0 {
		o = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 23214960, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 0
	o = c
c:
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return 0
}
func Fn8809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, c, d, j, f, k int32
	if l1 == 0 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if g&64 != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
		}
		m.StepsLeft = b
		return l0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(l1) {
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		m.StepsLeft = b
		return i
	}
	c = e - l1
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		base.MemoryCopy(m, f, l0+l1+16, c)
	} else {
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(k)
	m.StepsLeft = b
	return d
}
func Fn8832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+52, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 6212
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8834(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+72, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 6213
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+92, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 6214
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+112, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 6215
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+132, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 6216
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8838(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+152, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 6217
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8839(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+172, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = 6218
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn8833(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8831(m, d+192, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 6219
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9647(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8659797, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8881(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, n, d, o, p, q, r, s, t, u int32
	var e, v, w, f int32
	_, _, _ = h, j, l
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if g != -1 {
		goto a
	}
b:
	l = 75654740
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	d = 44
	m.StepsLeft = b - 1
	o = Fn11430(m, n+d, 8615292, 4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, _consts[72])) = q
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	s = Fn11430(m, r+d, 8630014, 3)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, _consts[73])) = u
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	if e != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b
	return f
a:
	h = 75654892
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[69])) = i + c
	j = 75654984
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = k + c
	goto b
c:
	m.StepsLeft = b - 1
	v = m.T0[e].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = v
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn9059(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, e, f, o, p, q, g, r, s, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn9648(m, j, 8637996, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = n - 32
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn12112(m, 8465832, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	p = Fn9015(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn13438(m, f, base.I64_extend_i32_u(g))
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	h = 2
	goto h
}
func Fn9063(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, d, e, f, o, p, q, r, s, g int32
	var t int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn9648(m, i, 8637996, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = n - 32
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn12112(m, 8465832, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = a - 1
	p = Fn9015(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	t = int64(*(*int32)(unsafe.Add(b, uint32(c)+12)))
	m.StepsLeft = a - 1
	r = Fn13590(m, f, t)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto b
d:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto f
	}
	goto e
g:
	g = 2
	goto h
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, r, s, t, u, i, j, v, w, k, e, d, x, y int32
	var z, l, n, A, B, o int32
	var p, q, f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c == 0 {
		goto f
	}
	h = 255
	if c == 0 {
		e = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		e = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	t = Fn13568(m, s, base.I64_extend_i32_s(l1), l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if 0 <= t {
		e = 0
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn13539(m, i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
d:
	e = 255
a:
	p = -1
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if d == 0 {
		f = p
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		f = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	q = Fn13573(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if 0 <= q {
		f = q
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn13539(m, l)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = B
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
e:
	f = -1
b:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(f)
	m.StepsLeft = b
	return base.I32_extend8_s(e)
f:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
g:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	k = 0
	goto h
i:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	o = 0
	goto j
}
func Fn9100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, j, k, A, B, c, C, s, D, l, E, n, o, t, F int32
	var p, u, v, G, H, g, w, I, q, d, h, i, J, K, L, e int32
	var f, N, x, O, P, r int32
	_, _, _ = C, I, K
	m.StepsLeft = a - 1
	y = Fn9096(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		r = 0
		goto b
	}
	j = 0
	k = 8566388
	A = int32(*(*int8)(unsafe.Add(b, _consts[75])))
	m.StepsLeft = a - 1
	B = Fn26269(m, 8828043, A, 4)
	b = m.M
	a = m.StepsLeft
	if B == j {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(b, _consts[75])))
	C = base.B2i32(c == 114)
	if c == 114 {
		goto e
	}
	s = 268435456
f:
	m.StepsLeft = a - 1
	D = Fn26274(m, k, 43)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto g
	}
	l = s
h:
	m.StepsLeft = a - 1
	E = Fn26274(m, k, 120)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto i
	}
	n = l
j:
	if c == 114 {
		goto k
	}
	o = n | 4096
l:
	if c == 119 {
		goto m
	}
	t = o
n:
	F = m.G0
	p = F - 16
	m.G0 = p
	m.StepsLeft = a - 1
	u = Fn26103(m, l0, p+12, 75681264, 75681268, 1)
	b = m.M
	a = m.StepsLeft
	v = -1
	if u == v {
		goto o
	}
	G = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	H = Fn26096(m, u, G, t|base.B2i32(c == 97))
	b = m.M
	a = m.StepsLeft
	g = H
p:
	m.G0 = p + 16
	if g < 0 {
		q = j
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn26215(m, g, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		q = w
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn26086(m, g)
	b = m.M
	a = m.StepsLeft
	q = 0
c:
	d = q
q:
	if base.B2i32(l1 == j)|base.B2i32(d == 0) != 0 {
		r = d
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn9101(m, l0, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	e = Fn26283(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn9571(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	x = f + 16
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(e+x))) = uint8(O)
	m.StepsLeft = a - 1
	Fn9523(m, i)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = d
b:
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, _consts[58])) = 28
	d = 0
	goto q
e:
	s = 67108864
	goto f
g:
	l = 335544320
	goto h
i:
	n = l | 16384
	goto j
k:
	o = n
	goto l
m:
	t = o | 32768
	goto n
o:
	*(*int32)(unsafe.Add(b, _consts[58])) = 44
	g = v
	goto p
r:
	m.StepsLeft = a - 1
	K = Fn26225(m, d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
s:
	base.MemoryCopy(m, x, i, e)
	goto t
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, f, k, l, t, u, v, n, o, w int32
	var p, q, r, s int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	n = l2 + l3
	if l1 != 0 {
		o = n
		goto b
	}
	q = n
	r = 0
d:
	*(*int32)(unsafe.Add(b, uint32(q))) = r
	s = 0
e:
	m.StepsLeft = a
	return s
b:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w != 0 {
		goto f
	}
	p = 0
g:
	q = o
	r = p
	goto d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 6 {
		goto h
	}
i:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[77]))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn9096(m, l1+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	if u != 0 {
		s = -1
		goto e
	}
a:
	o = l2 + l3
	goto b
h:
	d = l1 + 16
	e = 8655508
	h = 6
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto l
	}
	l = i - j
m:
	if l == 0 {
		goto a
	}
	goto i
l:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto k
	}
	l = 0
	goto m
j:
	m.StepsLeft = a
	return 0
f:
	p = l1
	goto g
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, P, s, t, f, g, u, v, w, h, x, y, i, j, z, A int32
	var B, k, C, D, l, n, E, F, G, o, H, I, p, q, J, K int32
	var L, r, N, O, e, c int32
	d = -1
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch P - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, _consts[78])) = e
	c = 0
	goto a
f:
	p = t
	q = 8418480
	J = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if K == L {
		goto h
	}
	O = K - L
i:
	if O != 0 {
		c = d
		goto a
	}
	e = s
	goto b
d:
	l = l1 + 16
	n = 8645252
	E = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == G {
		goto k
	}
	I = F - G
l:
	if I != 0 {
		c = d
		goto a
	}
	e = 2
	goto b
e:
	i = l1 + 16
	j = 8628498
	z = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto n
	}
	D = A - B
o:
	if D != 0 {
		c = d
		goto a
	}
	e = 1
	goto b
c:
	s = 3
	t = l1 + 16
	f = t
	g = 8632806
	u = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v == w {
		goto q
	}
	y = v - w
r:
	if y != 0 {
		goto f
	}
	e = 0
	goto b
q:
	h = 1
	x = u - h
	if x != 0 {
		f = f + h
		g = g + h
		u = x
		goto p
	}
	y = 0
	goto r
n:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto m
	}
	D = 0
	goto o
k:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto j
	}
	I = 0
	goto l
h:
	r = 1
	N = J - r
	if N != 0 {
		p = p + r
		q = q + r
		J = N
		goto g
	}
	O = 0
	goto i
}
func Fn9175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, d, l, f, n, o, g, h, i, j int32
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	g = o
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	i = h
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return j
a:
	i = 1
	j = -1
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto f
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(n)
	g = d
	h = 262
	goto c
e:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, f, k, c)
	goto g
}
func Fn9197(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[79]))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn9175(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn9174(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[79]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn9110(m, 8629044, 8, 9015452, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	m.StepsLeft = a - 1
	Fn9110(m, 8629044, 8, 8686247, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn9203(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, q, r int32
	_ = q
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	h = Fn9648(m, g, 8824648, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[79]))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn9205(m, d, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto b
d:
	m.StepsLeft = a - 1
	n = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	Fn11978(m, 1, 6550, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, h, p, q, r, s, i, j, k, t, e, u, f, l int32
	var n, v, c int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = -1
	m.StepsLeft = a - 1
	p = Fn9327(m, l0, 0, d+12, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		c = h
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn9382(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	if i != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(g)+4))
	e = t
d:
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn26080(m, e)
	b = m.M
	a = m.StepsLeft
	c = v
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	if j < 0 {
		goto f
	}
	k = j
g:
	e = k
	goto d
f:
	*(*int32)(unsafe.Add(b, _consts[58])) = 8
	k = -1
	goto g
e:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	b = m.M
	a = m.StepsLeft
	f = u & 65535
	if f != 0 {
		goto h
	}
	n = 0
i:
	c = n
	goto a
h:
	if f == 76 {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(b, _consts[58])) = l
	n = -1
	goto i
j:
	l = 8
	goto k
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, g, l, h, i, j, d, e, c int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(k)+32))
	if f != 0 {
		goto b
	}
c:
	switch l1 - 2 {
	case 0:
		goto d
	default:
		c = -2
	case 3:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if g != -2 {
		c = g
		goto a
	}
	goto c
f:
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if l2 == 0 {
		goto g
	}
	e = 0
	if d&2 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d & -3
	c = e
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	*(*int32)(unsafe.Add(b, uint32(l0)+124)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto h
	}
	j = h
i:
	m.StepsLeft = a
	return j
h:
	j = i
	goto i
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d | 2
	m.StepsLeft = a
	return 0
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, c, j, n, f, g, o, d, k, p, q, r, e, h int32
	i = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	j = l2 + 2
	base.MemoryFill(m, j, i, int32(108))
	n = 3
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(n)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == i {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		goto c
	}
	d = 108
d:
	if uint32(g) <= uint32(d) {
		e = g
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = 0
	m.StepsLeft = b - 1
	Fn9410(m, l0, k, 8, k, 19, 8781544, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = q
	h = r
a:
	if e != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 0
	h = f
	goto a
c:
	d = 107
	goto d
e:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, j, h, e)
	goto g
}
func Fn9566(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9520(m, 8777327)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9520(m, 9013341)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k ^ (l0 + 4 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b
	return
}
func Fn9567(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9520(m, 8777327)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9520(m, 9013341)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 32
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k ^ (l0 + 28 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b
	return
}
func Fn9568(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9520(m, 8777327)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9520(m, 9013341)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 48
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k ^ (l0 + 44 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	m.StepsLeft = b
	return
}
func Fn9569(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9520(m, 8777327)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9520(m, 9013341)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 160
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = k ^ (l0 + 156 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	m.StepsLeft = b
	return
}
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, k, l, h, t, n, f, u, i, j, o, p, d, g int32
	var v, w, q, e, x, y, z, A, B int32
	_, _ = y, A
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s&64 != 0 {
		goto e
	}
	k = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(u == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	if l2 == g {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (w - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 6
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	A = Fn11473(m, l, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((t-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	y = Fn11484(m, l, x, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = b
	return
}
func Fn9756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, f, g, h, i, b, j int32
	e = l0
	m.StepsLeft = c - 1
	d = Fn9749(m, 16)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	} else {
		if l2 == 0 {
			b = 75657368
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	m.StepsLeft = c
	return d
}
func Fn9761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, e, h, f, o, i, p, g, q, j int32
	k = l0
	m.StepsLeft = a - 1
	c = Fn9749(m, 32)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(k)
	n = 1536
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(n)
	d = -1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 24 {
			h = *(*int32)(unsafe.Add(b, uint32(l1)))
			*(*int32)(unsafe.Add(b, uint32(l1))) = h + 4
			f = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(c+e+8))) = f
			if d != -1 {
				g = d
			} else {
				if f == 0 {
					g = -1
				} else {
					o = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
					if o&65534 == 64 {
						i = 20
					} else {
						i = 4
					}
					p = *(*int32)(unsafe.Add(b, uint32(f+i)))
					g = p
				}
			}
			d = g
			e = e + 4
			continue
		}
		break
		break
	}
	q = *(*int32)(unsafe.Add(b, _consts[81]))
	if d == -1 {
		j = q
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a
	return c
}
func Fn9772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, j, k, g, l, n, h, o, p, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	c = int32(uint32(i)>>2) | 512
	switch c&15 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	h = Fn10210(m, f, 0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn10219(m, f, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
b:
	e = d
c:
	m.StepsLeft = a
	return e
e:
	if l1 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn10218(m, c, 8445197, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = n
	goto c
d:
	if l1 != 0 {
		d = l1
		goto b
	}
	m.StepsLeft = a - 1
	Fn10218(m, c, 8677018, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn10218(m, c, 8676818, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn10074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, f, e, j, d, k, l, n, o, p, g int32
	var q, r, s int64
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	c = h + l0*28
	f = 0
	e = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		*(*int32)(unsafe.Add(a, _consts[83])) = l0
		m.StepsLeft = b
		return f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if j != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+68))
	p = *(*int32)(unsafe.Add(a, uint32(c+16)))
	g = o + p*28
c:
	c = c + 28
	f = g
	e = e - 1
	goto a
b:
	m.StepsLeft = b - 1
	d = Fn9967(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
		q = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
		r = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(d))) = s
		g = d
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn10080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, g, e, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 173 {
		b = 1
	} else {
		b = 3
	}
	switch l2 - 1 {
	case 0:
		f = b + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
		return
	case 1:
		g = b<<1 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
		return
	case 2:
		e = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		i = h + b*3
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
		return
	case 3:
		j = b<<2 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
		return
	case 4:
		k = b*5 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
		return
	default:
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
		return
	}
}
func Fn10095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, t, u, v, i, w, h, j, x, f, d int32
	var y, k, l, n, g, o, z, A, B, C, D int32
	_, _ = u, C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	m.StepsLeft = b - 1
	q = Fn10001(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn11924(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn10001(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn26271(m, i, 92, w)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
b:
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i + x - j
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn9571(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	l = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + g
	if uint32(o) < uint32(n+f) {
		goto g
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f))) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn10001(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto f
}
func Fn10097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, e, i, r, j, k int32
	l = *(*int32)(unsafe.Add(b, _consts[86]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 3 < uint32(d) {
		goto a
	}
	c = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if uint32(h) < uint32(d) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if uint32(d) < uint32(o) {
		goto b
	}
	if d != h {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[87]))
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = e + q
	if i == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if g == r {
		goto c
	}
	e = e + 4
	goto i
d:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto d
b:
	c = c + 8
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p&16384 != 0 {
		goto b
	}
	goto h
e:
	if j != -1 {
		k = c
		goto d
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	goto k
c:
	j = e >> 2
	goto e
j:
	j = -1
	goto e
	goto c
}
func Fn10162(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[88]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn9741(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn11866(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn11912(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 75659728
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 75659604
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn10164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[88]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	m.StepsLeft = b - 1
	g = Fn9741(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn11866(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn11912(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 75659728
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 75659604
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn10271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, o, p, c, h, j, k, q, r, d, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto b
	}
	n = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return
b:
	i = 1
	if f&i == 0 {
		goto d
	}
	c = f & -2
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != j {
		d = c
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h << 1
	m.StepsLeft = b - 1
	k = Fn9572(m, c, h<<3+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	d = k
	e = r
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e + l
	*(*int32)(unsafe.Add(a, uint32(d+e<<2)+8)) = l1
	n = d | l
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
		d = g
		e = i
		goto a
	}
e:
	m.StepsLeft = b
	return
}
func Fn10315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn11876(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn10360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn11873(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn10373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn11879(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn10520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v int64
	_, _ = i, l
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if d != 8 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 6 {
		goto b
	}
	e = l0 + 8
	m.StepsLeft = a - 1
	i = Fn11889(m, e, e, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	f = l0 + 8
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[89])))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = Fn10272(m, l0, c, int32(uint32(p)>>31))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12033(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = t
	v = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	goto c
}
func Fn10580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, l, n, g, o, c, p, q, h, r, s, d, t, i int32
	var u, j, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10270(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 75657784
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn10564(m, k+l0, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
}
func Fn10590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f + 1
		if d < f {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			h = 1105199104
			i = 0
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn10589(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn10596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f - 1
		if f <= d {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			h = -1042284544
			i = 2097152
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn10595(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn10645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, q, r, d, s, f, t, g int32
	var u, v, w, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	o = Fn11866(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+q<<2))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = w
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = n
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn10666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, c, o, p, e, f, q, g, r, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn10289(m, l0+4, k, d+12, l+n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = p
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		if g&65280 != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		} else {
		}
		h = l1 + 28
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn10828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, n, e, o, f, p, q, r, d, s, g, t int32
	var h, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10824(m, l0+i, l0+j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn10931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, c, i, j, f, k, g, l, n, o, p int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn12102(m, 8, 8750609, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if k == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
b:
	m.StepsLeft = b - 1
	Fn10932(m, l0, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn10659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, d, k, l, n, f, o, p, g, q int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = h + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + j
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	m.StepsLeft = b
	return l1 + 28
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto a
c:
	m.StepsLeft = b - 1
	Fn9567(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn11012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, f, g, j, t, u, v, w, k, e, h, x int32
	var y, l, z, n, A, o, B, p, C, D, E, i int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 7 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		i = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		i = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E
a:
	m.StepsLeft = b
	return i + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto h
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n == 0 {
		goto f
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	f = s + d*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if j == 255 {
		goto c
	}
	t = j - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(t)
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d != u {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	if v-1 == d {
		goto l
	}
m:
	goto i
j:
	m.StepsLeft = b - 1
	Fn11460(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	k = 12
	e = d
	h = w + d*k - k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto d
	}
	e = e - 1
	h = h - 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[91])) = e
	goto m
d:
	goto o
g:
	m.StepsLeft = b
	return 0
}
func Fn11042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, f, s, h, i int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, g, 2, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11039(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 15 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn10604(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if s&33554431 != 0 {
		goto g
	}
	h = 0
h:
	i = h
	goto f
g:
	h = f
	goto h
}
func Fn11065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, n, z, c, f, o, A, p, g, q, d, e, B, r int32
	var C, D, s, h, t, i, u, j, E, F, G, H, v, I, J, K int32
	var k, L, N, w, O, P int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if l == 0 {
		goto d
	}
	w = l
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O))) = w
	m.StepsLeft = b
	return l1 + 28
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
d:
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(o|A)<<2)))
	if p == -1 {
		goto a
	}
	g = p + f
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == c {
		i = g
		goto b
	}
	d = g
	e = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != C {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn26270(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		i = d
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto a
	}
	h = s + f
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != c {
		d = h
		e = t
		goto g
	}
	i = h
b:
	u = i
h:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E&8 == 0 {
		goto i
	}
	k = j
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	w = k
	goto e
a:
	u = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if F == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	I = Fn11566(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	if K != 0 {
		goto f
	}
	k = I
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	v = H
	goto l
m:
	m.StepsLeft = b
	return 0
}
func Fn11142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn11896(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn11170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, j, v, k, l, n, w, c, e, x, y, z, o, A, p int32
	var B, q, r, f, C, D, g, E, s, F, G, t, H, u, I, J int32
	var i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (B|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == C {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	I = Fn10293(m, l0, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	i = I
	goto b
m:
	if g != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if H != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) <= uint32(e) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = z + e<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A != 0 {
		g = o
		goto c
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		g = f
		goto c
	}
	goto k
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if F == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn11171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, h, j, w, k, l, n, x, c, e, y, z, A, o, B int32
	var p, C, q, r, f, D, E, g, F, s, G, H, t, I, u, J int32
	var K, i int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (C|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == D {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = w
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	J = Fn10293(m, l0, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	i = J
	goto b
m:
	if g != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if I != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) <= uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = A + e<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B != 0 {
		g = o
		goto c
	}
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E == 0 {
		g = f
		goto c
	}
	goto k
n:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if G == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn11180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, c, q, r, g, s, t, e, u, v, k, l, w, n, h int32
	var x, y, z, A, o, f, B, C, i, j, D int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 8 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto e
	}
	n = c
	h = k
f:
	switch h {
	case 0:
		o = 8631063
		goto b
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn9606(m, h)
	a = m.M
	b = m.StepsLeft
	f = A
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn12110(m, 8609995, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + C
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return D + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		i = g
		j = 6
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = g
	j = 262
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = w
	goto f
b:
	f = o
	goto a
h:
	o = 8679681
	goto b
g:
	f = 8694079
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = z + 16
	goto a
j:
	m.StepsLeft = b
	return 0
}
func Fn11211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, d, c, j, k, f, l, g, n, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn10194(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	if k != 0 {
		goto c
	}
	f = 8589740
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	m.StepsLeft = a - 1
	Fn12110(m, 8580552, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
c:
	f = 8758034
	goto d
e:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn11358(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, f, e, j, k, l, n, o, g, p int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[94]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 3 {
		goto a
	}
b:
	f = 75662864
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	f = e
	goto c
a:
	m.StepsLeft = b - 1
	Fn11824(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
f:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == g {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, _consts[96])) = l0
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto f
d:
	j = 75658116
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, _consts[95])) = l
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	goto h
}
func Fn11378(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, k, f, d, e, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[97]))
	if uint32(c) < 1073741824 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12102(m, 2, 9098886, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[99])) = uint8(i)
	j = 257
	*(*uint16)(unsafe.Add(b, _consts[100])) = uint16(j)
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, _consts[98]))
	f = 131072
	if uint32(c) < uint32(f) {
		goto c
	}
	d = c + f
d:
	if 1073741824 <= uint32(d) {
		goto e
	}
	e = d
f:
	m.StepsLeft = a - 1
	l = Fn9578(m, k, e<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, _consts[97])) = e
		*(*int32)(unsafe.Add(b, _consts[98])) = l
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	d = c << 1
	goto d
e:
	e = 1073741824
	goto f
}
func Fn11505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, p, y, q, f, r, c, d, z, g, A, h, i, j, s, t int32
	var u, k, v, l, w, n, x, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e+(p|y)<<2)))
	if q == -1 {
		goto a
	}
	f = q + e
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == l1 {
		o = f
		goto b
	}
	c = f
	d = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(z != p) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != A {
		goto c
	}
	h = 0
	if g == h {
		l = h
		goto d
	}
	i = d + 16
	j = l1 + 16
	s = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto g
	}
	l = t - u
d:
	if l == 0 {
		o = c
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == -1 {
		goto a
	}
	n = w + e
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != l1 {
		c = n
		d = x
		goto e
	}
	o = n
b:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
g:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto f
	}
	l = h
	goto d
}
func Fn11511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, n, d, e, j, o, p, f, g, k, q, r, h, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(c) < uint32(i) {
		goto c
	}
	l = -1
d:
	m.StepsLeft = a
	return l
c:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&4 != 0 {
		goto e
	}
	f = c
	g = c*24 - 16
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	k = f - 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+g))))
	if r == 0 {
		f = k
		g = g - 24
		goto f
	}
	h = k
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	l = 0
	goto d
a:
	h = i
	goto b
e:
	d = c
	e = c<<4 - 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = d - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	if p == 0 {
		d = j
		e = e - 16
		goto g
	}
	h = j
	goto b
}
func Fn11526(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _, _ = g, i, k, n, p
	d = l0
	f = m.G0
	e = f - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(d)
	c = *(*int32)(unsafe.Add(b, _consts[101]))
	switch d - 60 {
	case 0:
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if d == 9 {
		goto f
	}
	if d != 38 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8947875, 5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = m.T0[c].(func(*base.Module, int32, int32) int32)(m, e+15, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 9061853, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8947823, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8947818, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn11542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, j, k, x, l, n, d, o, y, c, z, p, g, A int32
	var q, B, h, C, D, r, i, E, s, F, t, G, f, H, I, u int32
	var J int64
	_ = H
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w&64 != 0 {
		goto e
	}
	l = l1
	n = l1 + 8
f:
	d = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o&4194304 != 0 {
		goto h
	}
	if o&16777216 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+264))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn11890(m, c+q, g, p+q, g)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C&2 != 0 {
		t = h
		goto d
	}
	f = h
b:
	m.StepsLeft = b - 1
	H = Fn11577(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
c:
	u = d + 8
	if uint32(u) < uint32(n) {
		d = u
		goto g
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k
	n = k + x<<3
	goto f
h:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	m.StepsLeft = b - 1
	Fn11542(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto c
	}
i:
	m.StepsLeft = b
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = G
	goto b
a:
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+260))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn11890(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn11553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, h, i, s, j, t, u, c, v, w, x, k, y, l, z int32
	var n, o, e, A, B, f, C, g, D, p, E, F, G, H, I, q int32
	_ = G
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn11433(m, i, j, 7876, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	c = u
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v&4 != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = l + (z|l0)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto b
	}
	e = o + l
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == A {
		goto i
	}
j:
	n = e + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
e:
	c = h
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	if f != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11433(m, g, p, 7877, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn11481(m, F, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I | 524288
	q = g
	goto d
c:
	goto k
b:
	f = 0
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) <= uint32(l0) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = x + l0<<4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if y != 0 {
		f = k
		goto c
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B == 0 {
		f = e
		goto c
	}
	goto j
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	q = C
	goto d
}
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, d, i, j, k, l, n, o int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if g&2 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn12104(m, 64, 8477590, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	e = l2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	Fn12104(m, 64, 8859202, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == l1 {
		goto e
	}
	e = e + 4
	d = d + 1
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn11599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, e, c, f, n, g int32
	if 3 <= uint32(l1-270) {
		goto a
	}
	g = 273 - l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	m.StepsLeft = b
	return
a:
	d = l3&-8 + 24
	h = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if h == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn9571(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = 22
	c = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	f = c + 16
	if l3 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(n)
	g = 262
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn9521(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 150
		c = i
		goto e
	}
d:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, f, l2, l3)
	goto g
}
func Fn11691(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, p, q, e, d, h, r, s, t int32
	var u, f int32
	_, _, _ = l, o, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j == 0 {
		goto b
	}
	o = 75662512
	g = *(*int32)(unsafe.Add(a, _consts[104]))
	if g <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	e = p + q*(g-1)
d:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 0
	if base.B2i32(base.B2i32(d == 123)&base.B2i32(l0 != 125)|base.B2i32(d == 91)&base.B2i32(l0 != 93) == h)&(base.B2i32(l0 == 41)|base.B2i32(d != 40)) == h {
		goto e
	}
	t = 75662512
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = u - 1
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	l = Fn10176(m, k, 0, 9037977, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = -1
		goto a
	}
f:
	m.StepsLeft = b
	return 0
c:
	e = 0
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn11694(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	f = -1
	goto a
}
func Fn11773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, d, k, l, n, o, p int32
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn12102(m, 8192, 8785252, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11805(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8857252, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(d != 0)
a:
	m.StepsLeft = b
	return 0
}
func Fn11868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, f, j, k, l, n, g, o, d, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn11462(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn11504(m, d, p, 2447, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == h {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(i) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn11462(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto b
e:
	d = c
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn12052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, n, e, o, p, q, f, r, s, g, h int32
	var t int32
	i = 75659008
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = l
	d = k * 24
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		t = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 4
		m.StepsLeft = b
		return
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if n != 0 {
		goto b
	}
c:
	g = 24
	c = c + g
	d = d - g
	goto a
b:
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	if e == o {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = s + 16
	goto c
d:
	m.StepsLeft = b - 1
	Fn11390(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[53]))
		f = q
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn12143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, f, l, n, o, g, p, q, h, i, r, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if j&7 != 0 {
		goto c
	}
	if c == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(k-f) < uint32(c) {
		goto d
	}
	g = f
e:
	if c != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = q + c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	i = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*uint8)(unsafe.Add(b, uint32(r+h))) = uint8(i)
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	l = Fn12135(m, l0, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l < 0 {
		d = -1
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = o
	goto e
h:
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, p+g, l1, c)
	goto g
}
func Fn12148(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, f, k, l, d, n, e int32
	var g int64
	_, _ = k, l
	m.StepsLeft = b - 1
	Fn12390(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	k = 75668764
	l = 75668760
	d = *(*int32)(unsafe.Add(a, _consts[109]))
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	e = d ^ n
	*(*int32)(unsafe.Add(a, _consts[110])) = base.I32_rotl(e, int32(13))
	*(*int32)(unsafe.Add(a, _consts[109])) = e<<9 ^ base.I32_rotl(d, int32(26)) ^ e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (d*-957401248 | int32(uint32(d*-1640531525)>>27)) * 5
	goto c
}
func Fn12160(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, g, e, n, h, o, i, j, p, d, q int32
	var k, r, s int64
	_ = q
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn26094(m, 75668728, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[58])) = f
	g = -1
c:
	if g == 0 {
		goto a
	}
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, _consts[58]))
	if e != 27 {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn26094(m, 75668728, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[58])) = i
	j = -1
g:
	if j != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	g = 0
	goto c
h:
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
	k = 1000000000
	m.StepsLeft = a - 1
	q = Fn26087(m, 0, k, d+8)
	b = m.M
	a = m.StepsLeft
	r = *(*int64)(unsafe.Add(b, uint32(d)+8))
	s = base.I64_div_u_s(r, k)
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, _consts[111])) = base.I32_rotl(c+12, int32(24)) ^ -1661729662
	*(*int32)(unsafe.Add(b, _consts[112])) = base.I32_wrap_i64(s) ^ 2059776
	goto a
e:
	if e == 52 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	n = m.G0
	h = n - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = c
	m.StepsLeft = a - 1
	Fn12209(m, 9084976, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = a
	return
f:
	j = 0
	goto g
}
func Fn12164(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, J, u, j, k, v, K, w, e, x, l, n, y, L, z, f int32
	var A, o, p, B, N, C, g, D, q, r, E, O, F, h, G, s int32
	var t, H, P, I, i, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch J - 97 {
	case 0:
		goto g
	default:
		d = c
	case 6:
		goto h
	case 11:
		goto i
	case 16:
		goto j
	}
a:
	m.StepsLeft = a
	return d
j:
	G = 8438759
	if l0 == G {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	s = l0
	t = G
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if H != P {
		goto n
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto m
	}
	i = 1
b:
	if i == 0 {
		d = c
		goto a
	}
	d = 58503496
	goto a
g:
	A = 8569888
	if l0 == A {
		goto o
	}
	if l0 == 0 {
		goto p
	}
	o = l0
	p = A
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != N {
		goto r
	}
	C = 1
	if B != 0 {
		o = o + C
		p = p + C
		goto q
	}
	g = 1
c:
	if g != 0 {
		goto s
	}
	D = 8493046
	if l0 == D {
		goto t
	}
	if l0 == 0 {
		goto u
	}
	q = l0
	r = D
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if E != O {
		goto w
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto v
	}
	h = 1
d:
	if h == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 58503416
h:
	x = 8457753
	if l0 == x {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	l = l0
	n = x
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != L {
		goto A
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto z
	}
	f = 1
e:
	if f == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 58503256
i:
	u = 8453147
	if l0 == u {
		goto B
	}
	if l0 == 0 {
		goto C
	}
	j = l0
	k = u
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v != K {
		goto E
	}
	w = 1
	if v != 0 {
		j = j + w
		k = k + w
		goto D
	}
	e = 1
f:
	if e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 58503176
B:
	e = 1
	goto f
C:
	e = 0
	goto f
E:
	e = 0
	goto f
x:
	f = 1
	goto e
y:
	f = 0
	goto e
A:
	f = 0
	goto e
o:
	g = 1
	goto c
p:
	g = 0
	goto c
r:
	g = 0
	goto c
s:
	m.StepsLeft = a
	return 58503336
t:
	h = 1
	goto d
u:
	h = 0
	goto d
w:
	h = 0
	goto d
k:
	i = 1
	goto b
l:
	i = 0
	goto b
n:
	i = 0
	goto b
}
func Fn12188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, f, d, k, e, c, h, i, j int32
	_ = k
	if l3 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = base.B2i32(f < d)
	if f < d {
		goto b
	}
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	if 0 < e {
		goto d
	}
e:
	if f < d {
		goto f
	}
	j = d
g:
	m.StepsLeft = b
	return j
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	m.StepsLeft = b
	return g
b:
	e = f
	goto c
d:
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(c+l3))))
	if h < 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c+l1))) = uint8(h)
	i = c + 1
	if uint32(l3+i) < uint32(e+l3) {
		c = i
		goto h
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	m.StepsLeft = b
	return -2
f:
	j = -3
	goto g
}
func Fn12305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, c, f, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(j)+72)) = 8098
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn12152(m, e, 0)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		m.StepsLeft = b
		return
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & c
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 133921791
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn12392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, j, l, k, n, f, h, o, p, g int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l3 < c) != 0 {
		g = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(-2-e) <= uint32(d) {
		g = c
		goto a
	}
	i = d + e + 2
	if uint32(i) <= uint32(l3) {
		goto c
	}
	j = 0
d:
	if j == 0 {
		goto e
	}
	f = l2
f:
	if e != 0 {
		goto g
	}
h:
	h = f + e
	o = 58
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(o)
	if d != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(h+d+1))) = uint8(p)
	g = f
a:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return l0
c:
	j = l2
	goto d
e:
	l = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	k = m.T0[l].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto k
	}
	if k == 0 {
		g = c
		goto a
	}
	f = k
	goto f
k:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, f, l1, e)
	goto h
i:
	base.MemoryCopy(m, h+1, l0, d)
	goto j
}
func Fn12411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, j, a, k, e, f, l, n, o, g, h, p, q, i int32
	d = 0
	j = *(*int32)(unsafe.Add(c, _consts[108]))
	m.StepsLeft = b - 1
	a = m.T0[j].(func(*base.Module, int32) int32)(m, 96)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	i = d
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
b:
	base.MemoryFill(m, a, int32(0), int32(96))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = 9
	if l0 != 0 {
		goto d
	}
	e = 8995219
e:
	m.StepsLeft = b - 1
	f = Fn12616(m, e)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(a)+56)) = f
	if f != 0 {
		goto f
	}
	g = d
	h = 58503576
g:
	p = *(*int32)(unsafe.Add(c, uint32(h)))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, a)
	c = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = g
	goto c
d:
	e = l0
	goto e
f:
	*(*int64)(unsafe.Add(c, uint32(a)+36)) = -1
	*(*int64)(unsafe.Add(c, uint32(a)+88)) = 137438953472
	*(*int32)(unsafe.Add(c, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = a
	n = *(*int32)(unsafe.Add(c, _consts[113]))
	if n == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(c, _consts[114]))
	if o == 0 {
		goto i
	}
	g = a
	h = 75668872
	goto g
h:
	m.StepsLeft = b
	return a
i:
	m.StepsLeft = b
	return a
}
func Fn12463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, f, t, n, g, c, h, i, j, o, u, p, d, q, e, v int32
	var r, s, k int32
	_ = v
	l = 0
	if l0 == l1 {
		goto d
	}
	f = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch t - 1 {
	case 0:
		goto f
	default:
	case 4, 16:
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(f)+20))
	v = base.B2i32(e != l1)
	if e != l1 {
		goto h
	}
	r = 0
i:
	if r != 0 {
		f = e
		goto e
	}
	if e != l1 {
		goto j
	}
	s = 1
k:
	m.StepsLeft = a
	return s
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return k
g:
	k = -1
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if n == 0 {
		goto c
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if l2|c == 0 {
		k = l
		goto b
	}
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(c == h) == h {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q != 0 {
		g = q
		goto l
	}
	goto c
m:
	if c == l2 {
		goto o
	}
	if c == 0 {
		goto p
	}
	if l2 == 0 {
		goto q
	}
	i = c
	j = l2
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != u {
		goto s
	}
	p = 1
	if o != 0 {
		i = i + p
		j = j + p
		goto r
	}
	d = 1
a:
	if d != 0 {
		k = l
		goto b
	}
	goto n
o:
	d = 1
	goto a
p:
	d = 0
	goto a
q:
	d = 0
	goto a
s:
	d = 0
	goto a
h:
	r = e
	goto i
j:
	s = -1
	goto k
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, l, f, g, h, i, n, v, o, d, p, j, q, w, r int32
	var x, s, y, t, z, k, A, e int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u != 1 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if l != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j == 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if q == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn12560(m, q, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if r == 0 {
		goto g
	}
	k = r
h:
	A = *(*int32)(unsafe.Add(b, uint32(k)+48))
	if A != 0 {
		e = k
		goto a
	}
c:
	e = 0
a:
	m.StepsLeft = a
	return e
e:
	f = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g == l1 {
		goto j
	}
	if g == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	h = g
	i = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if n != v {
		goto n
	}
	o = 1
	if n != 0 {
		h = h + o
		i = i + o
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if p != 0 {
		f = p
		goto i
	}
	goto f
j:
	d = 1
	goto b
k:
	d = 0
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
o:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(j)+48))
	if s == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn12560(m, s, y, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if t == 0 {
		goto c
	}
	k = t
	goto h
}
func Fn12512(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, a, f, g, i, h, b, c int32
	e = 1
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if 9 < uint32((f-48)&255) {
		c = e
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 9 < uint32((g-48)&255) {
		b = a + 1
		goto a
	}
	if f == 48 {
		c = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	if 9 < uint32((i-48)&255) {
		b = a + 2
		goto a
	}
	switch f - 49 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	}
b:
	return c
a:
	*(*int32)(unsafe.Add(d, uint32(l0))) = b
	c = 0
	goto b
d:
	h = a + 3
	if uint32(g) <= 52 {
		b = h
		goto a
	}
	if g != 53 {
		c = e
		goto b
	}
	b = h
	goto a
c:
	b = a + 3
	goto a
}
func Fn12671(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = c - 1
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	base.MemoryFill(m, a+16, d, int32(76))
	*(*int64)(unsafe.Add(b, uint32(a))) = 55834574848
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = 160
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a
	h = *(*int32)(unsafe.Add(b, _consts[113]))
	if h == d {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[114]))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = a
	goto c
d:
	m.StepsLeft = c
	return a
e:
	m.StepsLeft = c
	return a
}
func Fn12757(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, q, j, k, r, l, d, s, n, o, t, u int32
	var v, p, e int32
	f = 0
	if l0 == f {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	h = c
e:
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	switch i - 1 {
	case 0:
		goto f
	case 1, 17:
		e = 2
		goto a
	case 2:
		goto g
	case 3, 4, 5, 6, 7, 10, 11:
		goto h
	case 8, 12:
		goto i
	case 9, 13:
		goto j
	case 14, 15, 16, 18, 19:
		goto k
	default:
	}
c:
	e = -1
a:
	m.StepsLeft = a
	return e
k:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 10
i:
	m.StepsLeft = a
	return 9
h:
	m.StepsLeft = a
	return i
g:
	if c == 0 {
		goto b
	}
	k = 1
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if uint32(k) < uint32(r-3) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if l == 0 {
		n = k
		goto l
	}
	d = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch s {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto o
	}
b:
	n = 0
l:
	o = n
p:
	if o == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	u = Fn12465(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto r
	}
	if u != 0 {
		goto s
	}
	p = 13
t:
	m.StepsLeft = a
	return p
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if (q-2)&-3 != 0 {
		goto u
	}
	j = 15
v:
	m.StepsLeft = a
	return j
d:
	h = g
	goto e
u:
	j = 1
	goto v
n:
	o = 1
	goto p
o:
	d = d + 1
	goto m
q:
	m.StepsLeft = a
	return 3
r:
	m.StepsLeft = a
	return 0
s:
	p = 14
	goto t
}
func Fn12886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, f, g, j, h, e, k, i, d int32
	if l1 != 0 {
		goto c
	}
d:
	d = 0
b:
	m.StepsLeft = a
	return d
c:
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if 20 < uint32(f) {
		d = b
		goto b
	}
	g = int32(1) << (uint(f) % 32)
	if g&1573248 != 0 {
		goto a
	}
	if g&24 == 0 {
		d = b
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+28)))
	if j&4 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if h == 0 {
		goto a
	}
	e = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	switch k {
	case 0:
		goto a
	default:
		d = b
		goto b
	case 9, 10, 13, 32:
		goto g
	}
h:
	goto d
a:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if i != 0 {
		b = i
		goto e
	}
	goto h
g:
	e = e + 1
	goto f
}
func Fn12976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, t, u, ah, bv, ai, r, aj, bw, v, w, x, ak, bx, al, n int32
	var o, f, am, an, ao, ap, aq, ar, as, y, at, z, au, av, A, aw int32
	var ax, ay, az, B, C, D, E, aA, aB, F, aC, aD, aE, c, G, aF int32
	var by, aG, bz, bA, bB, bC, bD, aH, H, I, aI, bE, g, aJ, bF, aK int32
	var p, k, h, aL, aM, aN, aO, aP, aQ, aR, J, aS, K, aT, aU, L int32
	var aV, aW, aX, aY, N, O, P, Q, aZ, a0, R, a1, a2, a3, d, S int32
	var a4, bG, a5, bH, bI, bJ, bK, bL, a6, T, U, a7, bM, i, bN, q int32
	var j, a8, a9, ba, bb, bc, bd, be, V, bf, W, bg, bh, X, bi, bj int32
	var bk, bl, Y, Z, aa, ab, bm, bn, ac, bo, bp, bq, e, ad, br, bO int32
	var bs, bP, bQ, bR, bS, bT, bt, ae, af, bu, bU, l, s int32
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		goto j
	}
	ag = 8835485
	if l2 == ag {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	t = l2
	u = ag
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ah != bv {
		goto u
	}
	ai = 1
	if ah != 0 {
		t = t + ai
		u = u + ai
		goto t
	}
	r = 1
e:
	if r == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn13097(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto v
	}
	if aj|base.B2i32(l0 == 0) != 0 {
		s = aj
		goto f
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == v {
		goto x
	}
	if l2 == 0 {
		goto y
	}
	if v == 0 {
		goto z
	}
	w = l2
	x = v
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != bx {
		goto B
	}
	al = 1
	if ak != 0 {
		w = w + al
		x = x + al
		goto A
	}
	n = 1
d:
	if n != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ == 0 {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = bF
F:
	if aK < 2 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto H
	}
	k = 9040260
I:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aL == 0 {
		i = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aN = base.I32_rotl(aM, int32(15))
	aO = aM ^ 15104
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aP != 0 {
		goto J
	}
	L = aO
	aV = aN
K:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = L * 81
	aY = 7
	N = 5
	O = base.I32_rotl(aX+base.I32_rotl(aV+L*9, aY)*N, aY) * N
	P = O ^ aX + base.I32_rotl(O, int32(14))
	Q = P ^ O + base.I32_rotl(P, int32(26))
	aZ = Q ^ P + base.I32_rotl(Q, N)
	a0 = aZ ^ Q + base.I32_rotl(aZ, int32(24))
	R = aL - 1
	a1 = a0 & R
	a2 = aW + a1*20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		i = h
		goto a
	}
	d = a2
	S = 0
	a4 = a3
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != a0|-2147483648 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bG == 0)|base.B2i32(a5 != k) != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bH != 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bI == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bJ = Fn26276(m, a5, k)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK != 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bL == 0 {
		goto l
	}
g:
	a6 = S + (a1 + 1)
	if a6&R != 0 {
		goto M
	}
	T = aW
N:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		i = h
		goto a
	}
	a7 = S + 1
	if uint32(a7) <= uint32((a6-U)&R) {
		d = T
		S = a7
		a4 = U
		goto L
	}
	i = h
a:
	if i == 0 {
		s = 0
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a8 == 0 {
		l = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ba = base.I32_rotl(a9, int32(15))
	bb = a9 ^ 15104
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc != 0 {
		goto O
	}
	X = bb
	bi = ba
P:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = X * 81
	bl = 7
	Y = 5
	Z = base.I32_rotl(bk+base.I32_rotl(bi+X*9, bl)*Y, bl) * Y
	aa = Z ^ bk + base.I32_rotl(Z, int32(14))
	ab = aa ^ Z + base.I32_rotl(aa, int32(26))
	bm = ab ^ aa + base.I32_rotl(ab, Y)
	bn = bm ^ ab + base.I32_rotl(bm, int32(24))
	ac = a8 - 1
	bo = bn & ac
	bp = bj + bo*20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		l = j
		goto b
	}
	e = bp
	ad = 0
	br = bq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != bn|-2147483648 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bO == 0)|base.B2i32(bs != l1) != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bP != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bQ == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bR = Fn26276(m, bs, l1)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bS != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bT == 0 {
		goto n
	}
h:
	bt = ad + (bo + 1)
	if bt&ac != 0 {
		goto R
	}
	ae = bj
S:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		l = j
		goto b
	}
	bu = ad + 1
	if uint32(bu) <= uint32((bt-af)&ac) {
		e = ae
		ad = bu
		br = af
		goto Q
	}
	l = j
b:
	s = l
f:
	m.StepsLeft = b
	return s
q:
	m.StepsLeft = b
	return 0
j:
	if l0 != 0 {
		goto w
	}
	m.StepsLeft = b
	return 0
r:
	r = 1
	goto e
s:
	r = 0
	goto e
u:
	r = 0
	goto e
v:
	m.StepsLeft = b
	return 0
x:
	n = 1
	goto d
y:
	n = 0
	goto d
z:
	n = 0
	goto d
B:
	n = 0
	goto d
C:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if am == 0 {
		g = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = base.I32_rotl(an, int32(15))
	ap = an ^ 15104
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aq != 0 {
		goto T
	}
	A = ap
	aw = ao
U:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = A * 81
	az = 7
	B = 5
	C = base.I32_rotl(ay+base.I32_rotl(aw+A*9, az)*B, az) * B
	D = C ^ ay + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	aA = E ^ D + base.I32_rotl(E, B)
	aB = aA ^ E + base.I32_rotl(aA, int32(24))
	F = am - 1
	aC = aB & F
	aD = ax + aC*20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		g = f
		goto c
	}
	c = aD
	G = 0
	aF = aE
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != aB|-2147483648 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(by == 0)|base.B2i32(aG != l1) != 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA == 0 {
		goto p
	}
o:
	m.StepsLeft = b - 1
	bB = Fn26276(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD == 0 {
		goto p
	}
i:
	aH = G + (aC + 1)
	if aH&F != 0 {
		goto W
	}
	H = ax
X:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		g = f
		goto c
	}
	aI = G + 1
	if uint32(aI) <= uint32((aH-I)&F) {
		c = H
		G = aI
		aF = I
		goto V
	}
	g = f
c:
	if g != 0 {
		s = g
		goto f
	}
	goto D
T:
	ar = aq
	as = ap
	y = l1 + 1
	at = ao
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = (as + ar&255) * 9
	au = base.I32_rotl(z+at, int32(7)) * 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		ar = av
		as = z
		y = y + 1
		at = au
		goto Y
	}
	A = z
	aw = au
	goto U
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bE
	goto c
p:
	goto Z
W:
	H = c + 20
	goto X
E:
	aK = -1
	goto F
G:
	m.StepsLeft = b
	return 0
H:
	k = l2
	goto I
J:
	aQ = aP
	aR = aO
	J = k + 1
	aS = aN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = (aR + aQ&255) * 9
	aT = base.I32_rotl(K+aS, int32(7)) * 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 0 {
		aQ = aU
		aR = K
		J = J + 1
		aS = aT
		goto aa
	}
	L = K
	aV = aT
	goto K
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bM
	goto a
l:
	goto ab
M:
	T = d + 20
	goto N
O:
	bd = bc
	be = bb
	V = l1 + 1
	bf = ba
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = (be + bd&255) * 9
	bg = base.I32_rotl(W+bf, int32(7)) * 5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bh != 0 {
		bd = bh
		be = W
		V = V + 1
		bf = bg
		goto ac
	}
	X = W
	bi = bg
	goto P
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bU
	goto b
n:
	goto ad
R:
	ae = e + 20
	goto S
}
func Fn13036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, N, O, c, P, Q, R, t, u, k, l, v, S, w, e, x int32
	var n, o, y, T, z, f, A, p, q, B, U, C, g, D, E, r int32
	var s, F, V, G, h, H, I, d, W, X, Y, J, K, Z, aa, L int32
	var ab, i int32
	m.StepsLeft = a - 1
	j = Fn12481(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	c = Fn12155(m, O, j, -1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	t = 1
	u = 8679681
	if c == u {
		goto k
	}
	if c == 0 {
		goto l
	}
	k = c
	l = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v != S {
		goto n
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto m
	}
	e = 1
c:
	if e != 0 {
		i = t
		goto d
	}
	x = 8694079
	if c == x {
		goto o
	}
	if c == 0 {
		goto p
	}
	n = c
	o = x
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if y != T {
		goto r
	}
	z = 1
	if y != 0 {
		n = n + z
		o = o + z
		goto q
	}
	f = 1
e:
	if f != 0 {
		goto s
	}
	A = 8991704
	if c == A {
		goto t
	}
	if c == 0 {
		goto u
	}
	p = c
	q = A
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != U {
		goto w
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto v
	}
	g = 1
f:
	if g != 0 {
		i = t
		goto d
	}
	D = 0
	E = 8996854
	if c == E {
		goto x
	}
	if c == 0 {
		goto y
	}
	r = c
	s = E
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F != V {
		goto A
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto z
	}
	h = 1
g:
	if h != 0 {
		i = D
		goto d
	}
	H = 0
	if base.B2i32(l1 == H)|base.B2i32(l2 == H) != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if I == 0 {
		goto b
	}
	d = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if W != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Y = Fn12619(m, X, l2)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto h
	}
	K = d
C:
	m.StepsLeft = a - 1
	Z = Fn13092(m, 15)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn12952(m, l0, 1714, K, Z, L, c, L)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = D
d:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
k:
	e = 1
	goto c
l:
	e = 0
	goto c
n:
	e = 0
	goto c
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	m.StepsLeft = a
	return 0
t:
	g = 1
	goto f
u:
	g = 0
	goto f
w:
	g = 0
	goto f
x:
	h = 1
	goto g
y:
	h = 0
	goto g
A:
	h = 0
	goto g
b:
	K = 0
	goto C
h:
	J = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if J != 0 {
		d = J
		goto B
	}
	goto b
	goto b
}
func Fn13085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, n, e, f, g, o, p, q, r int32
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 24 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	if l1 != 0 {
		goto d
	}
	e = d
	f = d
	g = 0
e:
	m.StepsLeft = b - 1
	Fn12196(m, f, g, e, 17, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = n
	f = k
	g = l
	goto e
}
func Fn13096(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	switch g - 1 {
	case 0, 1, 2, 15, 16, 17, 18, 19, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto a
	default:
	case 20, 27:
		goto g
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		c = f
		goto f
	}
	goto e
a:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
}
func Fn13098(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, l, e, n, h, o, d, f, i, p, j, k int32
	g = 0
	if l0 == g {
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	switch l {
	case 0:
		goto a
	default:
	case 9, 10, 13:
		goto d
	}
	c = c + 1
	goto c
b:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto b
d:
	m.StepsLeft = a - 1
	e = Fn12616(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	h = c + e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	d = h + 1
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(int32(1)<<(uint(f)%32)&9728 == i)|base.B2i32(13 < uint32(f)) == i {
		goto g
	}
h:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j != 0 {
		d = d + 1
		f = j
		goto f
	}
	k = e
	goto b
e:
	m.StepsLeft = a
	return 0
g:
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(d-1))) = uint8(p)
	goto h
}
func Fn13114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var g, d, e, b, f, h, i, j, k, o, l, n int32
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g != 0 {
		goto d
	}
	k = l1
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o == 0 {
		goto f
	}
b:
	if l2 != 0 {
		goto g
	}
	n = -1
h:
	m.StepsLeft = a
	return n
a:
	if l2 != 0 {
		goto i
	}
	l = 1
j:
	m.StepsLeft = a
	return l
d:
	d = l0 + 1
	e = l1
	b = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	switch f {
	case 0:
		goto a
	default:
	case 9, 10, 13:
		goto l
	}
	if uint32(b) < uint32(f) {
		goto b
	}
	if b == f {
		goto c
	}
	goto a
m:
	k = i
	goto e
c:
	h = 1
	i = e + h
	j = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if j != 0 {
		d = d + h
		e = i
		b = j
		goto k
	}
	goto m
l:
	if b == 32 {
		goto c
	}
	if uint32(b) <= 31 {
		goto b
	}
	goto a
f:
	m.StepsLeft = a
	return 0
i:
	l = -1
	goto j
g:
	n = 1
	goto h
}
func Fn13150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, g, l, h, i, n, o, c, p, e, q, r, j, s, t int32
	var u, f int32
	m.StepsLeft = a - 1
	d = Fn13149(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	h = d
e:
	if l0 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	c = o
h:
	if c == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = p
k:
	if e == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if q != 6 {
		goto m
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn12611(m, r, 8946929)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j < 0 {
		f = -1
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12521(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = j + h
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn13139(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == -1 {
		f = -1
		goto b
	}
	h = g + d
	goto e
f:
	m.StepsLeft = a
	return -1
g:
	c = 0
	goto h
i:
	m.StepsLeft = a
	return -1
j:
	e = 0
	goto k
l:
	m.StepsLeft = a
	return -1
m:
	m.StepsLeft = a
	return -1
}
func Fn13193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, k, l, E, al, F, i, am, G, j, H, I, an, J, n int32
	var o, p, K, ao, L, f, ap, q, N, g, d, O, P, Q, R, S int32
	var T, U, r, V, s, W, X, t, Y, Z, aa, ab, u, v, w, x int32
	var ac, ad, y, ae, af, ag, c, z, ah, aq, ai, ar, as, at, au, av int32
	var aj, A, B, ak, aw, e, C, ax, ay, az int32
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		C = h
		goto e
	}
	D = 8630014
	if l1 == D {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	k = l1
	l = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != al {
		goto l
	}
	F = 1
	if E != 0 {
		k = k + F
		l = l + F
		goto k
	}
	i = 1
c:
	if i != 0 {
		C = 8753212
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if G <= 0 {
		goto f
	}
	j = 0
	H = G
	I = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(an+j)))
	if J != 0 {
		goto n
	}
	q = H
o:
	N = I + 1
	if N < q {
		j = j + 4
		H = q
		I = N
		goto m
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = 0
	if base.B2i32(g == d)|base.B2i32(l1 == d) != 0 {
		e = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O == 0 {
		e = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = base.I32_rotl(P, int32(15))
	R = P ^ 15104
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if S != 0 {
		goto p
	}
	t = R
	Y = Q
q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = t * 81
	ab = 7
	u = 5
	v = base.I32_rotl(aa+base.I32_rotl(Y+t*9, ab)*u, ab) * u
	w = v ^ aa + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	ac = x ^ w + base.I32_rotl(x, u)
	ad = ac ^ x + base.I32_rotl(ac, int32(24))
	y = O - 1
	ae = ad & y
	af = Z + ae*20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		e = d
		goto a
	}
	c = af
	z = 0
	ah = ag
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != ad|-2147483648 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aq == 0)|base.B2i32(ai != l1) != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	at = Fn26276(m, ai, l1)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		goto h
	}
d:
	aj = z + (ae + 1)
	if aj&y != 0 {
		goto s
	}
	A = Z
t:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		e = d
		goto a
	}
	ak = z + 1
	if uint32(ak) <= uint32((aj-B)&y) {
		c = A
		z = ak
		ah = B
		goto r
	}
	e = d
a:
	C = e
e:
	m.StepsLeft = b
	return C
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+j)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b
	return az
i:
	i = 1
	goto c
j:
	i = 0
	goto c
l:
	i = 0
	goto c
n:
	n = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if n == l1 {
		goto v
	}
	if n == 0 {
		goto w
	}
	if l1 == 0 {
		goto x
	}
	o = n
	p = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != ao {
		goto z
	}
	L = 1
	if K != 0 {
		o = o + L
		p = p + L
		goto y
	}
	f = 1
b:
	if f != 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = ap
	goto o
v:
	f = 1
	goto b
w:
	f = 0
	goto b
x:
	f = 0
	goto b
z:
	f = 0
	goto b
p:
	T = S
	U = R
	r = l1 + 1
	V = Q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = (U + T&255) * 9
	W = base.I32_rotl(s+V, int32(7)) * 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		T = X
		U = s
		r = r + 1
		V = W
		goto A
	}
	t = s
	Y = W
	goto q
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = aw
	goto a
h:
	goto B
s:
	A = c + 20
	goto t
}
func Fn13471(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, b, d, g, h, e, l, j, f, i int32
	k = 0
	if l0 == k {
		goto c
	}
	b = l0
	d = l0
	g = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)))
	e = int32(*(*uint16)(unsafe.Add(c, uint32(b)+4)))
	if uint32(e) <= 28788 {
		goto e
	}
	if base.B2i32(e == 39169)|base.B2i32(e == 28789) != 0 {
		goto b
	}
	f = d
	i = b
a:
	if h != 0 {
		b = h
		d = f
		g = i
		goto d
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(c, uint32(b))) = 0
	l = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn26296(m, l)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn26296(m, b)
	c = m.M
	a = m.StepsLeft
	if b == d {
		goto f
	}
	j = d
g:
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(c, uint32(g))) = h
	f = j
	i = g
	goto a
e:
	if base.B2i32(e == 1)|base.B2i32(e == 25461) != 0 {
		goto b
	}
	f = d
	i = b
	goto a
f:
	j = h
	goto g
h:
	f = j
	i = 0
	goto a
}
func Fn13556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, j, k, b, e, f int32
	var l, h, n, g int64
	_ = n
	i = m.G0
	d = i - 16
	m.G0 = d
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	m.StepsLeft = c - 1
	h = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, d+8, 8, 14)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	m.StepsLeft = c - 1
	b = Fn26295(m, 72)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	m.StepsLeft = c - 1
	Fn3323(m, b+12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(e)
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h & 9223372036854726911
	f = b
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	n = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, l3, 12, 4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto h
d:
	m.StepsLeft = c - 1
	Fn13460(m, l3, 14, 0)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	f = 0
	goto b
}
func Fn13648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, d, e, l, f, g, h, i, n, o, j, k, c int32
	a = l2
	d = -1
	if a&-2048 == 55296 {
		c = d
		goto a
	}
	if uint32(a) <= 65535 {
		goto b
	}
	if 1114111 < uint32(a) {
		c = d
		goto a
	}
	f = 4
	if uint32(l3) < uint32(f) {
		goto c
	}
	g = int32(uint32(a-65536) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(g)
	h = 8
	i = 3
	n = int32(uint32(a)>>(uint(h)%32))&i | 220
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(n)
	o = int32(uint32(g+55296) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	j = f
	k = i
d:
	*(*uint8)(unsafe.Add(b, uint32(k+l1))) = uint8(a)
	c = j
a:
	return c
b:
	e = 2
	if !(uint32(l3) < uint32(e)) {
		l = int32(uint32(a) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(l)
		j = e
		k = 1
		goto d
	}
	return -2
c:
	return -2
}
func Fn13886(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn14067(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, d, n, e, o, f, g, c, p, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if j != 0 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < l {
		goto b
	}
c:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(d)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = n + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if e == d {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13981(m, e, 8395940, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	g = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if g == 0 {
		goto a
	}
	c = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if h != 0 {
		c = h
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn14072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, n, o, p, q, f, r, g, s, h, i, j, t int32
	var e int32
	m.StepsLeft = a - 1
	d = Fn14312(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+56))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+64))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+70)))
	f = p + q<<1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = 8
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	h = *(*int32)(unsafe.Add(b, uint32(n+o&(r<<(uint(g)%32)|s))))
	i = 16711935
	m.StepsLeft = a - 1
	j = Fn14327(m, l0, base.I32_rotr(h&i, g)|base.I32_rotr(h, int32(24))&i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	e = j
c:
	m.StepsLeft = a
	return e
b:
	e = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if d == 16 {
		goto d
	}
	e = d
	goto c
	goto d
}
func Fn14078(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, i, e, j, k, l, n, f, d, o, p, q int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j < l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = f
c:
	o = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if d == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c
	return q
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g&144 != 0 {
		goto g
	}
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	m.StepsLeft = c
	return e
g:
	m.StepsLeft = c - 1
	Fn13986(m, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	k = Fn13982(m, b, l1, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = n
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryFill(m, d, int32(0), l1)
	goto f
}
func Fn14109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, i, j, k, l, b, e, f, n, o, p, h, q int32
	g = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = l + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	f = d
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c - 1
	j = Fn14121(m, l0, g, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto b
	}
	m.StepsLeft = c
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = p + f*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l5
	q = 253
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(q)
	goto d
}
func Fn14124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d, j, k, l, n int32
	c = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = h + (i-1)*20
	if c < 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn14111(m, l0, d, l1, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	if c == -12 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14125(m, e, c, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	if c == -3 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	if c != -12 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n + 1
	goto a
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j == 0 {
		goto f
	}
	goto d
g:
	l = 253
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b
	return
}
func Fn14158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _, _ = k, r, t
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	d = Fn13947(m, 8424186, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn13985(m, j, d, -1, e, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	if n != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
d:
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 75669648
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = s - p
	t = 75669684
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = u - 1
	goto e
}
func Fn14217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, l, n, h int32
	var o, f, i, p, e int64
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 36 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	if i <= f {
		goto c
	}
	if 0 <= f {
		e = i
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = p
a:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l2))) = e
d:
	h = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	g = 12
	if l1 != g {
		h = g
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	l = Fn13947(m, 9013877, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = l
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	e = f
	goto a
}
func Fn14281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, e, i, j, d, k, l, n int32
	f = m.G0
	b = f - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h == 0 {
		d = 9104265
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e == 0 {
		d = 9061195
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 3
	m.StepsLeft = c - 1
	i = Fn13948(m, 100, b+32, 9061185, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = i
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = base.I32_div_s(l2-l3, int32(20))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn13917(m, l1, 8838138, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 144
		m.StepsLeft = c
		return
	}
b:
	m.StepsLeft = c
	return
}
func Fn14393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, b, o, p, f, c, q, r, d, g, h int32
	var s, i, j, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 != 0 {
		if l1 < 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+36))
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			s = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(o+p))
			f = base.I32_wrap_i64(s)
		} else {
			f = l1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		i = 1000000000
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		j = base.I64_div_s(0-base.I64_extend_i32_s(c)<<10, base.I64_extend_i32_s(q+r))
		if i <= j {
			k = i
		} else {
			k = j
		}
		d = base.I32_wrap_i64(k)
	} else {
		d = c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g < d {
		h = d
	} else {
		h = g
	}
	return h
}
func Fn14599(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, c, g, h, d, i, j, k, o, p, q, e, l int32
	_ = o
	f = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	if l1 == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g <= 0 {
		goto a
	}
	h = g
	d = l1 + 8
	i = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8629
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 8630
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8639
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if j != 0 {
		goto c
	}
	e = h
d:
	l = i + 1
	if l < e {
		h = e
		d = d + 16
		i = l
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	o = Fn14107(m, c+4, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l1)))
		e = q
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn14656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, j, b, f, k, g, l, n, c, o, p, h, q, r int32
	var i int64
	_ = q
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if f == e {
		c = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if k != 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < f {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+f<<4-8)))
	c = n
a:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if p == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if c == h {
		goto b
	}
	m.StepsLeft = d - 1
	q = Fn14107(m, b+4, c)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	m.StepsLeft = d
	return c
c:
	m.StepsLeft = d
	return 0
}
func Fn14747(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, l, i, c, f, j, n, o, p, q, r, s, d, k int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g | 128
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	c = e + 52
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-36)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	if n&64 == 0 {
		d = f
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-31))))
	if o&4 == 0 {
		d = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn14731(m, l, j, q, 64)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	d = s
b:
	k = i + 1
	if k < d {
		i = k
		c = c + 48
		f = d
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
}
func Fn14783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, e, f, k, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h - 168 {
	case 0, 11:
		b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i <= b {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+b<<2+4)))
			if d <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
			}
		}
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&3 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k <= e {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f+e<<2+4)))
			if g <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
			}
		}
	}
	return 0
}
func Fn14916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, h, d, c, l, g, e, n, f, i, o, p, q int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 118 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&128 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == l {
		goto b
	}
	g = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != l1 {
		g = e
		goto c
	}
	f = e
	i = g + 12
d:
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(i))) = o
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 1
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = d
	i = h + 300
	goto d
}
func Fn15024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, b, i, d, j, e, f, k, l, r, s int32
	var n, g, o, h, p int64
	q = m.G0
	b = q - 16
	m.G0 = b
	n = base.I64_extend_i32_s(l1)
	if 0 <= l1 {
		i = 8
		g = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = i - 1
			*(*uint8)(unsafe.Add(c, uint32(d+(b+8)))) = uint8(g)
			o = int64(uint64(g) >> 8)
			if o != 0 {
				i = d
				g = o
				continue
			}
			break
			break
		}
		f = d
		k = 2
	} else {
		j = 8
		h = 0 - n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = j - 1
			*(*uint8)(unsafe.Add(c, uint32(e+(b+8)))) = uint8(h)
			p = int64(uint64(h) >> 8)
			if base.B2i32(p == 0) == 0 {
				j = e
				h = p
				continue
			}
			break
			break
		}
		f = e
		k = 258
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = k
	l = 8
	m.StepsLeft = a - 1
	r = Fn15074(m, l0, b+l+f, l-f)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return r
}
func Fn15053(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, e, i, j, k, g, l, n, o, d int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	f = -1
	if l1 == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(30 < uint32(e))|int32(1)<<(uint(e)%32)&706998271 != 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	g = Fn15040(m, b+12, j, k, i|4096, 8192)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g < 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = o
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
}
func Fn15112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, g, h, d, k, e, l, n, o, p, q, f int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto b
	}
	g = -1
	h = c + 12
	m.StepsLeft = a - 1
	d = Fn15113(m, h, 0, l2, g, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < d {
		goto d
	}
e:
	f = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	p = Fn15113(m, c+12, l1, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = p
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn17003(m, d, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	n = Fn15113(m, h, c+8, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto e
}
func Fn15326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, f, l, n, o, p, d, i, q, j, r, k, s, g int32
	e = 0
	if l1 < e {
		g = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(uint32(l1) >> 5)
	if h <= c {
		goto c
	}
d:
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r + c<<2
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = int32(int64(s) | int64(j<<(uint(l1)%32)))
	g = j
a:
	m.StepsLeft = b
	return g
c:
	f = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l <= c {
		goto e
	}
	d = h
f:
	if c < d {
		goto b
	}
	i = (f - d) << 2
	if i == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, q+d<<2, int32(0), i)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto d
e:
	m.StepsLeft = b - 1
	n = Fn15309(m, l0, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if n == 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = p
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn15455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, f, c, k, l, h, n, g, o, p, q, r, s, t, i int32
	var u, e int32
	_ = r
	d = 0
	j = m.G0
	f = j - 16
	m.G0 = f
	if l3 == d {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = Fn15111(m, k, 0, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if h < 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn17003(m, h, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	r = Fn15111(m, p, f+12, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - u
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn15532(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, f, g, o, h, c, i, j, p, q, r, s, t, u int32
	var k, v, w, l, x int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n
d:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == f {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	h = o
f:
	c = -56
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[124])))
	j = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[125])))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	q = Fn15533(m, i, j, 1, p, base.B2i32(f < e))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	t = Fn15533(m, i, j, 2, s, base.B2i32(0 < h))
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	k = c + 8
	if k != 0 {
		c = k
		goto g
	}
	m.StepsLeft = a
	return 1
c:
	e = -1
	goto d
e:
	h = -1
	goto f
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8507949)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 161, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn15533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, k, l, n, g, h, o, p, q, i, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn18029(m, l3, l0, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn18030(m, l3, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	n = Fn17714(m, l)
	b = m.M
	a = m.StepsLeft
	g = n
g:
	if l1&l2 == 0 {
		goto h
	}
	if l1&32 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn18029(m, l3, l0, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn18030(m, l3, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = d
		goto b
	}
e:
	if int32(uint32(l1)>>6)&base.B2i32(g != 1) != 0 {
		goto i
	}
	if g != 0 {
		goto c
	}
	c = d
b:
	m.StepsLeft = a
	return c
c:
	c = 1
	goto b
d:
	i = 0
	if base.B2i32(l1&l2 == i)|base.B2i32(l1&16 == i) != 0 {
		goto c
	}
	if l4 != 0 {
		c = d
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
}
func Fn15566(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, g, b, h, i, j, k, l, n, r, o, s, t, p, c, q int32
	var e int32
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if f < 0 {
		e = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l1
	h = f
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = g + h&255<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if j&32 != 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if s&775 == 0 {
		goto f
	}
b:
	c = b + 1
c:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= q {
		b = c
		h = q
		goto d
	}
	e = c
a:
	m.StepsLeft = d
	return e
e:
	k = b + 2
	l = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if l < 0 {
		c = k
		goto c
	}
	n = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g+l<<(uint(n)%32)))))
	if r&8 != 0 {
		goto g
	}
	o = k
h:
	c = o
	goto c
g:
	o = b + n
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if base.B2i32(t == p)|base.B2i32(j&4096 == p) != 0 {
		e = b
		goto a
	}
	goto b
	goto b
}
func Fn15820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, d, k, l, n, o, p, q, f, r, s, t, u, v int32
	var w, g, x, y, h, z, A, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	d = c + 12
	if d != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	f = Fn15819(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b - 1
	Fn15874(m, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = e
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = A
	goto h
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn15800(m, c+4, d, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8951235)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 16, 142, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = y
	goto g
}
func Fn15870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, fh, b0, fi, c, T, U, fj, fk, n, o, h, aZ, a0, b1, b2 int32
	var x, y, b3, b4, a1, b5, b6, a2, b7, b8, b9, ca, cb, a3, fl, cc int32
	var cd, a4, ce, a5, cf, cg, ch, ci, cj, V, ck, fm, W, cl, cm, a6 int32
	var a7, X, cn, co, fn, Y, cp, cq, fo, Z, cr, cs, ct, cu, z, cv int32
	var fp, aa, cw, a8, a9, ab, cx, cy, fq, ac, cz, cA, fr, ad, cB, cC int32
	var cD, A, ba, fs, bb, cE, ft, d, ae, af, fu, fv, p, q, i, bc int32
	var bd, cF, cG, B, C, cH, cI, be, cJ, cK, bf, cL, cM, cN, cO, cP int32
	var bg, fw, cQ, cR, bh, cS, bi, cT, cU, cV, cW, cX, ag, cY, fx, ah int32
	var cZ, c0, bj, bk, ai, c1, c2, fy, aj, c3, c4, fz, ak, c5, c6, c7 int32
	var c8, D, c9, fA, al, da, bl, bm, am, db, dc, fB, an, dd, de, fC int32
	var ao, df, dg, dh, E, bn, fD, bo, di, fE, e, ap, aq, fF, fG, r int32
	var s, j, bp, bq, dj, dk, F, G, dl, dm, br, dn, do, bs, dp, dq int32
	var dr, ds, dt, bt, fH, du, dv, bu, dw, bv, dx, dy, dz, dA, dB, ar int32
	var dC, fI, as, dD, dE, bw, bx, at, dF, dG, fJ, au, dH, dI, fK, av int32
	var dJ, dK, dL, dM, H, dN, fL, aw, dO, by, bz, ax, dP, dQ, fM, ay int32
	var dR, dS, fN, az, dT, dU, dV, I, bA, fO, bB, dW, fP, f, aA, aB int32
	var fQ, fR, t, u, k, bC, bD, dX, dY, J, K, dZ, d0, bE, d1, d2 int32
	var bF, d3, d4, d5, d6, d7, bG, fS, d8, d9, bH, ea, bI, eb, ec, ed int32
	var ee, ef, aC, eg, fT, aD, eh, ei, bJ, bK, aE, ej, ek, fU, aF, el int32
	var em, fV, aG, en, eo, ep, eq, L, er, fW, aH, es, bL, bM, aI, et int32
	var eu, fX, aJ, ev, ew, fY, aK, ex, ey, ez, N, bN, aL, fZ, eA, f0 int32
	var g, aM, aN, f1, f2, v, w, l, bO, bP, eB, eC, O, P, eD, eE int32
	var bQ, eF, eG, bR, eH, eI, eJ, eK, eL, bS, f3, eM, eN, bT, eO, bU int32
	var eP, eQ, eR, eS, eT, aO, eU, f4, aP, eV, eW, bV, bW, aQ, eX, eY int32
	var f5, aR, eZ, e0, f6, aS, e1, e2, e3, e4, Q, e5, f7, aT, e6, bX int32
	var bY, aU, e7, e8, f8, aV, e9, fa, f9, aW, fb, fc, fd, R, bZ, fe int32
	var S, ff, ga, fg, aX, gb, gc, gd, ge int32
	aY = 0
	fh = 58534752
	if l0 != 0 {
		goto r
	}
	b0 = aY
s:
	if b0 == 0 {
		goto t
	}
	fi = m.G0
	c = fi - 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, _consts[126]))
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if fj&4 == 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		goto w
	}
	h = o
x:
	if h <= 0 {
		V = aY
		goto y
	}
	aZ = U
	a0 = T
	b1 = h
	b2 = aY
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = x ^ y
	b4 = 31
	a1 = (x - y ^ y | b3 ^ x) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	b5 = -1
	b6 = a1 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	a2 = (y ^ (x ^ (y - x) | b3)) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	b7 = a2 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	b8 = 1
	b9 = b7&(a1|b2&b6) | a2&b8
	ca = 4
	cb = b1 - b8
	if cb != 0 {
		aZ = aZ + ca
		a0 = a0 + ca
		b1 = cb
		b2 = b9
		goto z
	}
	V = b9
y:
	if n <= o {
		z = V
		goto h
	}
	ck = n - h
	if ck&1 != 0 {
		goto A
	}
	a6 = V
	a7 = h
B:
	if ck == 1 {
		z = a6
		goto h
	}
	X = U + a7<<2
	cn = n - a7
	co = a6
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	if fn != 0 {
		goto D
	}
	Y = -1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	cp = -1
	cq = Y ^ cp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	fo = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if fo != 0 {
		goto F
	}
	Z = cp
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	cr = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = 1
	ct = cr&cs | Z&(cq&cs|co&Y)
	cu = cn - 2
	if cu != 0 {
		X = X + 8
		cn = cu
		co = ct
		goto C
	}
	z = ct
h:
	if o <= n {
		A = z
		goto a
	}
	cv = o - h
	if cv&1 != 0 {
		goto H
	}
	a8 = h
	a9 = z
I:
	if cv == 1 {
		A = a9
		goto a
	}
	ab = T + a8<<2
	cx = o - a8
	cy = a9
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fq != 0 {
		goto K
	}
	ac = -1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	cz = -1
	cA = ac ^ cz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	fr = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fr != 0 {
		goto M
	}
	ad = cz
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cB = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
	cC = cB | ad&(cA|cy&ac)
	cD = cx - 2
	if cD != 0 {
		ab = ab + 8
		cx = cD
		cy = cC
		goto J
	}
	A = cC
a:
	ba = A
i:
	if ba == 0 {
		S = 9224
		goto b
	}
	fs = 58534772
	bb = 0
	if l0 != 0 {
		goto O
	}
	cE = bb
P:
	if cE == 0 {
		goto Q
	}
	ft = m.G0
	d = ft - 16
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, _consts[129]))
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if fu&4 == 0 {
		goto R
	}
S:
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < q {
		goto T
	}
	i = q
U:
	if i <= 0 {
		ag = bb
		goto V
	}
	bc = af
	bd = ae
	cF = i
	cG = bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	cH = B ^ C
	cI = 31
	be = (B - C ^ C | cH ^ B) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	cJ = -1
	cK = be ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	bf = (C ^ (B ^ (C - B) | cH)) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	cL = bf ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	cM = 1
	cN = cL&(be|cG&cK) | bf&cM
	cO = 4
	cP = cF - cM
	if cP != 0 {
		bc = bc + cO
		bd = bd + cO
		cF = cP
		cG = cN
		goto W
	}
	ag = cN
V:
	if p <= q {
		D = ag
		goto j
	}
	cY = p - i
	if cY&1 != 0 {
		goto X
	}
	bj = ag
	bk = i
Y:
	if cY == 1 {
		D = bj
		goto j
	}
	ai = af + bk<<2
	c1 = p - bk
	c2 = bj
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fy != 0 {
		goto aa
	}
	aj = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	c3 = -1
	c4 = aj ^ c3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c4
	fz = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if fz != 0 {
		goto ac
	}
	ak = c3
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	c5 = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c5
	c6 = 1
	c7 = c5&c6 | ak&(c4&c6|c2&aj)
	c8 = c1 - 2
	if c8 != 0 {
		ai = ai + 8
		c1 = c8
		c2 = c7
		goto Z
	}
	D = c7
j:
	if q <= p {
		E = D
		goto c
	}
	c9 = q - i
	if c9&1 != 0 {
		goto ae
	}
	bl = i
	bm = D
af:
	if c9 == 1 {
		E = bm
		goto c
	}
	am = ae + bl<<2
	db = q - bl
	dc = bm
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if fB != 0 {
		goto ah
	}
	an = -1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dd = -1
	de = an ^ dd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	fC = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if fC != 0 {
		goto aj
	}
	ao = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	df = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df
	dg = df | ao&(de|dc&an)
	dh = db - 2
	if dh != 0 {
		am = am + 8
		db = dh
		dc = dg
		goto ag
	}
	E = dg
c:
	bn = E
k:
	if bn == 0 {
		S = 9225
		goto b
	}
	fD = 58534792
	bo = 0
	if l0 != 0 {
		goto al
	}
	di = bo
am:
	if di == 0 {
		goto an
	}
	fE = m.G0
	e = fE - 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if fF&4 == 0 {
		goto ao
	}
ap:
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto aq
	}
	j = s
ar:
	if j <= 0 {
		ar = bo
		goto as
	}
	bp = aq
	bq = ap
	dj = j
	dk = bo
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	dl = F ^ G
	dm = 31
	br = (F - G ^ G | dl ^ F) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	dn = -1
	do = br ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	bs = (G ^ (F ^ (G - F) | dl)) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	dp = bs ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dp
	dq = 1
	dr = dp&(br|dk&do) | bs&dq
	ds = 4
	dt = dj - dq
	if dt != 0 {
		bp = bp + ds
		bq = bq + ds
		dj = dt
		dk = dr
		goto at
	}
	ar = dr
as:
	if r <= s {
		H = ar
		goto l
	}
	dC = r - j
	if dC&1 != 0 {
		goto au
	}
	bw = ar
	bx = j
av:
	if dC == 1 {
		H = bw
		goto l
	}
	at = aq + bx<<2
	dF = r - bx
	dG = bw
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if fJ != 0 {
		goto ax
	}
	au = -1
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	dH = -1
	dI = au ^ dH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dI
	fK = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fK != 0 {
		goto az
	}
	av = dH
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	dJ = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dJ
	dK = 1
	dL = dJ&dK | av&(dI&dK|dG&au)
	dM = dF - 2
	if dM != 0 {
		at = at + 8
		dF = dM
		dG = dL
		goto aw
	}
	H = dL
l:
	if s <= r {
		I = H
		goto d
	}
	dN = s - j
	if dN&1 != 0 {
		goto aB
	}
	by = j
	bz = H
aC:
	if dN == 1 {
		I = bz
		goto d
	}
	ax = ap + by<<2
	dP = s - by
	dQ = bz
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fM != 0 {
		goto aE
	}
	ay = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	dR = -1
	dS = ay ^ dR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dS
	fN = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fN != 0 {
		goto aG
	}
	az = dR
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	dT = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dT
	dU = dT | az&(dS|dQ&ay)
	dV = dP - 2
	if dV != 0 {
		ax = ax + 8
		dP = dV
		dQ = dU
		goto aD
	}
	I = dU
d:
	bA = I
m:
	if bA == 0 {
		S = 9226
		goto b
	}
	fO = 58534812
	bB = 0
	if l0 != 0 {
		goto aI
	}
	dW = bB
aJ:
	if dW == 0 {
		goto aK
	}
	fP = m.G0
	f = fP - 16
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, _consts[135]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if fQ&4 == 0 {
		goto aL
	}
aM:
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < u {
		goto aN
	}
	k = u
aO:
	if k <= 0 {
		aC = bB
		goto aP
	}
	bC = aB
	bD = aA
	dX = k
	dY = bB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bC)))
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	dZ = J ^ K
	d0 = 31
	bE = (J - K ^ K | dZ ^ J) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bE
	d1 = -1
	d2 = bE ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d2
	bF = (K ^ (J ^ (K - J) | dZ)) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bF
	d3 = bF ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d3
	d4 = 1
	d5 = d3&(bE|dY&d2) | bF&d4
	d6 = 4
	d7 = dX - d4
	if d7 != 0 {
		bC = bC + d6
		bD = bD + d6
		dX = d7
		dY = d5
		goto aQ
	}
	aC = d5
aP:
	if t <= u {
		L = aC
		goto n
	}
	eg = t - k
	if eg&1 != 0 {
		goto aR
	}
	bJ = aC
	bK = k
aS:
	if eg == 1 {
		L = bJ
		goto n
	}
	aE = aB + bK<<2
	ej = t - bK
	ek = bJ
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fU != 0 {
		goto aU
	}
	aF = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	el = -1
	em = aF ^ el
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = em
	fV = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if fV != 0 {
		goto aW
	}
	aG = el
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	en = aG ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = en
	eo = 1
	ep = en&eo | aG&(em&eo|ek&aF)
	eq = ej - 2
	if eq != 0 {
		aE = aE + 8
		ej = eq
		ek = ep
		goto aT
	}
	L = ep
n:
	if u <= t {
		N = L
		goto e
	}
	er = u - k
	if er&1 != 0 {
		goto aY
	}
	bL = k
	bM = L
aZ:
	if er == 1 {
		N = bM
		goto e
	}
	aI = aA + bL<<2
	et = u - bL
	eu = bM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fX != 0 {
		goto a1
	}
	aJ = -1
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	ev = -1
	ew = aJ ^ ev
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ew
	fY = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if fY != 0 {
		goto a3
	}
	aK = ev
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	ex = aK ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ex
	ey = ex | aK&(ew|eu&aJ)
	ez = et - 2
	if ez != 0 {
		aI = aI + 8
		et = ez
		eu = ey
		goto a0
	}
	N = ey
e:
	bN = N
o:
	if bN == 0 {
		S = 9227
		goto b
	}
	aL = 0
	fZ = 58534832
	if l0 != 0 {
		goto a5
	}
	eA = aL
a6:
	if eA == 0 {
		goto a7
	}
	f0 = m.G0
	g = f0 - 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, _consts[138]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if f1&4 == 0 {
		goto a8
	}
a9:
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < w {
		goto ba
	}
	l = w
bb:
	if l <= 0 {
		aO = aL
		goto bc
	}
	bO = aN
	bP = aM
	eB = l
	eC = aL
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = *(*int32)(unsafe.Add(a, uint32(bP)))
	eD = O ^ P
	eE = 31
	bQ = (O - P ^ P | eD ^ O) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bQ
	eF = -1
	eG = bQ ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eG
	bR = (P ^ (O ^ (P - O) | eD)) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bR
	eH = bR ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eH
	eI = 1
	eJ = eH&(bQ|eC&eG) | bR&eI
	eK = 4
	eL = eB - eI
	if eL != 0 {
		bO = bO + eK
		bP = bP + eK
		eB = eL
		eC = eJ
		goto bd
	}
	aO = eJ
bc:
	if v <= w {
		Q = aO
		goto p
	}
	eU = v - l
	if eU&1 != 0 {
		goto be
	}
	bV = aO
	bW = l
bf:
	if eU == 1 {
		Q = bV
		goto p
	}
	aQ = aN + bW<<2
	eX = v - bW
	eY = bV
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f5 != 0 {
		goto bh
	}
	aR = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	eZ = -1
	e0 = aR ^ eZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e0
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if f6 != 0 {
		goto bj
	}
	aS = eZ
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	e1 = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e1
	e2 = 1
	e3 = e1&e2 | aS&(e0&e2|eY&aR)
	e4 = eX - 2
	if e4 != 0 {
		aQ = aQ + 8
		eX = e4
		eY = e3
		goto bg
	}
	Q = e3
p:
	if w <= v {
		R = Q
		goto f
	}
	e5 = w - l
	if e5&1 != 0 {
		goto bl
	}
	bX = l
	bY = Q
bm:
	if e5 == 1 {
		R = bY
		goto f
	}
	aU = aM + bX<<2
	e7 = w - bX
	e8 = bY
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f8 != 0 {
		goto bo
	}
	aV = -1
bp:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	e9 = -1
	fa = aV ^ e9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	f9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if f9 != 0 {
		goto bq
	}
	aW = e9
br:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	fb = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fb
	fc = fb | aW&(fa|e8&aV)
	fd = e7 - 2
	if fd != 0 {
		aU = aU + 8
		e7 = fd
		e8 = fc
		goto bn
	}
	R = fc
f:
	bZ = R
q:
	if bZ != 0 {
		goto bs
	}
	fe = 9228
bt:
	S = fe
b:
	if S != 0 {
		goto bu
	}
	ff = 58535244
bv:
	if l3 == 0 {
		goto bw
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fg = ga
bx:
	m.StepsLeft = b - 1
	aX = Fn15901(m, fg, 0, ff)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto g
	}
	if aX != 0 {
		goto by
	}
bz:
	m.StepsLeft = b
	return 0
r:
	b0 = fh
	goto s
t:
	ba = base.B2i32(l0 == 0) - 0
	goto i
bA:
	a3 = *(*int32)(unsafe.Add(a, _consts[128]))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = a3 - fl
	if cc != 0 {
		A = cc
		goto a
	}
	cd = a3<<2 - 4
	a4 = cd + T
	ce = a3 + 1
	a5 = U + cd
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce - 1
	if cf <= 0 {
		goto bC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	ci = 4
	if ch == cg {
		a4 = a4 - ci
		ce = cf
		a5 = a5 - ci
		goto bB
	}
	if uint32(cg) < uint32(ch) {
		goto bD
	}
	cj = -1
bE:
	A = cj
	goto a
u:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fk&4 == 0 {
		goto bA
	}
	goto v
w:
	h = n
	goto x
bC:
	ba = 0
	goto i
bD:
	cj = 1
	goto bE
A:
	fm = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	if fm != 0 {
		goto bF
	}
	W = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cl = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = 1
	a6 = cl&cm | W&V
	a7 = h + cm
	goto B
bF:
	W = 0
	goto bG
D:
	Y = 0
	goto E
F:
	Z = 0
	goto G
H:
	fp = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	if fp != 0 {
		goto bH
	}
	aa = -1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	cw = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	a8 = h + 1
	a9 = cw | aa&z
	goto I
bH:
	aa = 0
	goto bI
K:
	ac = 0
	goto L
M:
	ad = 0
	goto N
O:
	cE = fs
	goto P
Q:
	bn = base.B2i32(l0 == 0) - 0
	goto k
bJ:
	bg = *(*int32)(unsafe.Add(a, _consts[131]))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = bg - fw
	if cQ != 0 {
		E = cQ
		goto c
	}
	cR = bg<<2 - 4
	bh = cR + ae
	cS = bg + 1
	bi = af + cR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS - 1
	if cT <= 0 {
		goto bL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	cW = 4
	if cV == cU {
		bh = bh - cW
		cS = cT
		bi = bi - cW
		goto bK
	}
	if uint32(cU) < uint32(cV) {
		goto bM
	}
	cX = -1
bN:
	E = cX
	goto c
R:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fv&4 == 0 {
		goto bJ
	}
	goto S
T:
	i = p
	goto U
bL:
	bn = 0
	goto k
bM:
	cX = 1
	goto bN
X:
	fx = *(*int32)(unsafe.Add(a, uint32(af+i<<2)))
	if fx != 0 {
		goto bO
	}
	ah = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cZ = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	c0 = 1
	bj = cZ&c0 | ah&ag
	bk = i + c0
	goto Y
bO:
	ah = 0
	goto bP
aa:
	aj = 0
	goto ab
ac:
	ak = 0
	goto ad
ae:
	fA = *(*int32)(unsafe.Add(a, uint32(ae+i<<2)))
	if fA != 0 {
		goto bQ
	}
	al = -1
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	da = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = da
	bl = i + 1
	bm = da | al&D
	goto af
bQ:
	al = 0
	goto bR
ah:
	an = 0
	goto ai
aj:
	ao = 0
	goto ak
al:
	di = fD
	goto am
an:
	bA = base.B2i32(l0 == 0) - 0
	goto m
bS:
	bt = *(*int32)(unsafe.Add(a, _consts[134]))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = bt - fH
	if du != 0 {
		I = du
		goto d
	}
	dv = bt<<2 - 4
	bu = dv + ap
	dw = bt + 1
	bv = aq + dv
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = dw - 1
	if dx <= 0 {
		goto bU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	dz = *(*int32)(unsafe.Add(a, uint32(bv)))
	dA = 4
	if dz == dy {
		bu = bu - dA
		dw = dx
		bv = bv - dA
		goto bT
	}
	if uint32(dy) < uint32(dz) {
		goto bV
	}
	dB = -1
bW:
	I = dB
	goto d
ao:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fG&4 == 0 {
		goto bS
	}
	goto ap
aq:
	j = r
	goto ar
bU:
	bA = 0
	goto m
bV:
	dB = 1
	goto bW
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aq+j<<2)))
	if fI != 0 {
		goto bX
	}
	as = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	dD = as ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dD
	dE = 1
	bw = dD&dE | as&ar
	bx = j + dE
	goto av
bX:
	as = 0
	goto bY
ax:
	au = 0
	goto ay
az:
	av = 0
	goto aA
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(ap+j<<2)))
	if fL != 0 {
		goto bZ
	}
	aw = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	dO = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dO
	by = j + 1
	bz = dO | aw&H
	goto aC
bZ:
	aw = 0
	goto b0
aE:
	ay = 0
	goto aF
aG:
	az = 0
	goto aH
aI:
	dW = fO
	goto aJ
aK:
	bN = base.B2i32(l0 == 0) - 0
	goto o
b1:
	bG = *(*int32)(unsafe.Add(a, _consts[137]))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = bG - fS
	if d8 != 0 {
		N = d8
		goto e
	}
	d9 = bG<<2 - 4
	bH = d9 + aA
	ea = bG + 1
	bI = aB + d9
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = ea - 1
	if eb <= 0 {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	ed = *(*int32)(unsafe.Add(a, uint32(bI)))
	ee = 4
	if ed == ec {
		bH = bH - ee
		ea = eb
		bI = bI - ee
		goto b2
	}
	if uint32(ec) < uint32(ed) {
		goto b4
	}
	ef = -1
b5:
	N = ef
	goto e
aL:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fR&4 == 0 {
		goto b1
	}
	goto aM
aN:
	k = t
	goto aO
b3:
	bN = 0
	goto o
b4:
	ef = 1
	goto b5
aR:
	fT = *(*int32)(unsafe.Add(a, uint32(aB+k<<2)))
	if fT != 0 {
		goto b6
	}
	aD = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	eh = aD ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eh
	ei = 1
	bJ = eh&ei | aD&aC
	bK = k + ei
	goto aS
b6:
	aD = 0
	goto b7
aU:
	aF = 0
	goto aV
aW:
	aG = 0
	goto aX
aY:
	fW = *(*int32)(unsafe.Add(a, uint32(aA+k<<2)))
	if fW != 0 {
		goto b8
	}
	aH = -1
b9:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	es = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = es
	bL = k + 1
	bM = es | aH&L
	goto aZ
b8:
	aH = 0
	goto b9
a1:
	aJ = 0
	goto a2
a3:
	aK = 0
	goto a4
a5:
	eA = fZ
	goto a6
a7:
	bZ = base.B2i32(l0 == 0) - 0
	goto q
ca:
	bS = *(*int32)(unsafe.Add(a, _consts[140]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = bS - f3
	if eM != 0 {
		R = eM
		goto f
	}
	eN = bS<<2 - 4
	bT = eN + aM
	eO = bS + 1
	bU = aN + eN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = eO - 1
	if eP <= 0 {
		goto cc
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	eR = *(*int32)(unsafe.Add(a, uint32(bU)))
	eS = 4
	if eR == eQ {
		bT = bT - eS
		eO = eP
		bU = bU - eS
		goto cb
	}
	if uint32(eQ) < uint32(eR) {
		goto cd
	}
	eT = -1
ce:
	R = eT
	goto f
a8:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f2&4 == 0 {
		goto ca
	}
	goto a9
ba:
	l = v
	goto bb
cc:
	bZ = 0
	goto q
cd:
	eT = 1
	goto ce
be:
	f4 = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	if f4 != 0 {
		goto cf
	}
	aP = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	eV = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eV
	eW = 1
	bV = eV&eW | aP&aO
	bW = l + eW
	goto bf
cf:
	aP = 0
	goto cg
bh:
	aR = 0
	goto bi
bj:
	aS = 0
	goto bk
bl:
	f7 = *(*int32)(unsafe.Add(a, uint32(aM+l<<2)))
	if f7 != 0 {
		goto ch
	}
	aT = -1
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	e6 = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e6
	bX = l + 1
	bY = e6 | aT&Q
	goto bm
ch:
	aT = 0
	goto ci
bo:
	aV = 0
	goto bp
bq:
	aW = 0
	goto br
bs:
	fe = aL
	goto bt
bu:
	ff = 58535472
	goto bv
bw:
	fg = 0
	goto bx
g:
	m.StepsLeft = b
	return 0
by:
	m.StepsLeft = b - 1
	gc = Fn15913(m, aX, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto g
	}
	if gc != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn15902(m, aX)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto g
	}
	goto bz
cj:
	m.StepsLeft = b
	return aX
}
func Fn15907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8399010)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 101, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8399010)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786689, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l0 == l1 {
		goto f
	}
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
d:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a
	return 1
}
func Fn15919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, k, l, n, o, c, p, q, i, r int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if e == 0 {
		goto d
	}
	f = 101
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d != j {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h == 0 {
		goto c
	}
	if g != h {
		c = f
		goto b
	}
c:
	m.StepsLeft = a - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	n = Fn15920(m, l0, l1, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto f
	}
	c = 107
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8508692)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, c, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	c = 786689
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 1
}
func Fn15928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, s, C, D, E, i, F, c, t, G, d, H, I, J, K int32
	var L, N, O, P, Q, R, f, u, S, v, j, T, g, k, h, l int32
	var w, n, x, U, V, o, p, y, q, W, X, r, Y, Z, z, A int32
	var aa int32
	e = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if s != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E == 0 {
		goto h
	}
	if l3 != 0 {
		c = l3
		t = e
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn15284(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		c = i
		t = i
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	C = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return C
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn15286(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15288(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn15315(m, d, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	L = Fn15350(m, d, K, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Q = Fn15301(m, l1, l2, d, O, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = base.B2i32(Q != 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn15285(m, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(T+v<<2)))
	if uint32(j) <= uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto f
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	o = x
	p = 15
f:
	if j == g+l {
		goto e
	}
	y = o
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	z = 15
o:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - 1
	goto d
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn15931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, k, l, d, n, o, p int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 407 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8502025)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = b - 1
	Fn16181(m, 16, 786689, d, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
h:
	if l3 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto j
}
func Fn16045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k, l int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 84, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = g&254 | l2&1
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(h)
	if uint32(l1) <= 3 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l1
	if l3 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn17017(m, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn17007(m, e, 9104265, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = i
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn16273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn16393(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+252))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn17222(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+252))
	m.StepsLeft = a - 1
	Fn17223(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16356(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, f, b, j, h, k, d, l, n, o, p, i int32
	var e int64
	g = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = j&-257 | 256
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == g {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if k != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return i
a:
	d = f + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8668296
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	o = Fn16446(m, l, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = base.B2i32(o != 0)
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn16395(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, g, o, d, j, p, q, r, s, k, t, u, l int32
	var e int32
	var n int64
	h = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		e = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 < g {
		e = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if o == 0 {
		e = g
		goto a
	}
	d = f + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8615427
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	j = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	r = Fn16445(m, p, q, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		e = j
		goto a
	}
	k = l0 + 88
	m.StepsLeft = b - 1
	t = Fn17066(m, d, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		e = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	e = l
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn16460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, e, o, f, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		f = c
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn16479(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8434491)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 524294, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	g = Fn16484(m, q, f, r, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g|c != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn16480(m, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = h
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
d:
	i = base.B2i32(g != 0)
	goto e
}
func Fn16564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, A, B, C, e, c, f, l, n, o, D, p, q, r, s, t int32
	var g, u, v, w, x, E, y, h, i, F, G, d, H, I, z, J int32
	var K, L, N, j int32
	m.StepsLeft = a - 1
	k = Fn16556(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k <= 0 {
		j = k
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if B != 2 {
		j = 0
		goto b
	}
	if l0 == 4 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
b:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	e = C
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	l = f & 255
	if base.B2i32(l == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = c
		goto f
	}
	n = 1
	switch l - 43 {
	case 0:
		o = n
		goto c
	default:
	case 2:
		goto g
	}
	p = c - 1
	q = f
	r = n
h:
	s = 0
	t = q - 48
	if uint32(t) <= 9 {
		goto i
	}
	h = s
j:
	if r != 0 {
		goto k
	}
	i = h
l:
	if uint32(i) <= 3 {
		goto m
	}
	d = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = d
	if d == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	K = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = K
	goto e
c:
	D = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	p = c
	q = D
	r = o
	goto h
g:
	o = 0
	goto c
i:
	g = p + 1
	u = t
	v = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 10
	x = v*w - u
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	y = E - 48
	if uint32(y) < uint32(w) {
		g = g + 1
		u = y
		v = x
		goto p
	}
	h = x
	goto j
k:
	i = 0 - h
	goto l
m:
	F = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[142])))
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	d = G
	goto n
o:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701002)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 222, z, z)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if n != 0 {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if n != 0 {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn16638(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn17714(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn16638(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn17714(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn17715(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn16615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, e, n, f, g, o, c, p, q, h, r, s, t, i int32
	var u, v, w, x, y, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	k = Fn16638(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 408 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499199)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 224, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if w == 1 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn16553(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	if e == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if g == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+24))
	c = o
b:
	if 0 <= c {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499199)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 163, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = c
	m.StepsLeft = a - 1
	x = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
	goto f
}
func Fn16648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, o, i, p, j, q, f, g, r, h, k int32
	var l, s, t int64
	n = m.G0
	b = n - 80
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	k = 0
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return k
b:
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	m.StepsLeft = c - 1
	i = Fn16646(m, l0, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	j = b + 32
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = base.B2i32(q != -1)
g:
	g = 0
	if base.B2i32(l4 == g)|base.B2i32(f == g) != 0 {
		h = base.B2i32(f != g)
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	h = 1
a:
	k = i & h
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	h = 0
	goto a
f:
	f = 0
	goto g
}
func Fn16663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, c, j, v, k, f, l, w, n, o, g, x, y, p, h int32
	var q, z, r, s, i, A, B, t, C, D, E, F, G, d int32
	e = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	j = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	v = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if v == e {
		goto e
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		goto c
	}
	f = l0
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26276(m, 8637194, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto g
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto f
	}
c:
	g = 0
h:
	if g == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17066(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = e
		goto a
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto d
	}
	h = l0
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26276(m, 8595108, q)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	r = h + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		h = r
		q = s
		goto i
	}
d:
	i = 0
k:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn17066(m, i, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(t))) = C
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = D
	E = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = F
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	d = 1
	goto a
g:
	g = f
	goto h
b:
	m.StepsLeft = a
	return 0
j:
	i = h
	goto k
}
func Fn16680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, g, n, o, p, q, r, e, s, t, u int32
	var v, h, w, x, y, z, A, B, f int32
	_ = u
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(b, uint32(i)+24))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j == c {
		goto d
	}
	if d == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	o = Fn15675(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
g:
	if e == 0 {
		f = c
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn16631(m, l1, t, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	y = Fn16637(m, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn15681(m, y)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	q = Fn15689(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto g
d:
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8616319)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 5, 107, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	w = Fn16618(m, l1, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto b
	}
	goto c
	goto c
}
func Fn16711(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn16713(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn17007(m, g, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn17007(m, i, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn16474(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17007(m, n, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn16629(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn16629(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn15308(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, l0, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn16814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, h, i, j, s, t, u, f, c, v, w, k, e, l int32
	var x, y, z, n, A, o, B, p, C, g int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 <= d) != 0 {
		g = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		g = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = l1 - 1
	j = 0
	if base.B2i32(h == j)|base.B2i32(i < j) != 0 {
		f = j
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	if s <= i {
		f = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+i<<2)))
	f = u
c:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn17698(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		g = d
		goto a
	}
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	k = w
g:
	if 0 < k {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn15244(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = base.B2i32(0 < k)
a:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
f:
	k = -1
	goto g
h:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(e < l) != 0 {
		n = l
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	if x <= e {
		n = 0
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	z = *(*int32)(unsafe.Add(b, uint32(y+e<<2)))
	n = z
d:
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, n, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = e + 1
	if c == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	p = B
l:
	if o < p {
		e = o
		goto j
	}
	goto i
k:
	p = -1
	goto l
}
func Fn16882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn16393(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+132))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	Fn17222(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+132))
	m.StepsLeft = a - 1
	Fn17223(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, d, l, n, f, g, h, i, o, j, b, k, r, s, t, u int32
	var v, w, x, e, p int32
	q = m.G0
	d = q - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 1073741824
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn16393(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = r
	t = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17219(m, h, f, b, t, l0+32, d+12, u, 9752)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, w)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto g
	}
	p = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = p
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = e
	goto h
}
func Fn16923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, d, l, n, f, g, h, i, o, j, b, k, s, t, u, p int32
	var v, w, x, y, z, e, q int32
	r = m.G0
	d = r - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 134217728
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn16393(m, l0)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = s
	u = *(*int32)(unsafe.Add(c, uint32(l0)+96))
	if u&8192 != 0 {
		goto g
	}
	p = b << 3
h:
	v = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	w = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17220(m, h, f, p, v, l0+32, w, 9752)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, y)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto i
	}
	q = b
j:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = q
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = b
	goto h
i:
	q = e
	goto j
}
func Fn16944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn16393(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+284))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn17222(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+284))
	m.StepsLeft = a - 1
	Fn17223(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	} else {
	}
	if l2 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
		o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	return 1
}
func Fn17084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, c, s, t, d, k, e, l, f, u, n, o, g, h, v int32
	var p, w, q, x, y, z, i int32
	j = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	m.StepsLeft = a - 1
	s = Fn17085(m, l0, l1, c+12, j, 4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = j
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(k) <= uint32(d) {
		goto d
	}
	h = d
e:
	if uint32(k) <= uint32(h) {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(y+h))) = uint8(z)
	i = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		g = e
		goto c
	}
	l = d
	f = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if u == 0 {
		g = f
		goto c
	}
	n = 1
	o = l - n
	if o != 0 {
		l = o
		f = f + n
		goto g
	}
	g = d + e
c:
	h = g - e
	goto e
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, p, 8660647)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 128, q, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn17243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, d, o, e, p, f, F, g, G, q, H, I int32
	var r, J, K, s, L, N, h, i, j, t, k, l, u, v, O, P int32
	var w, n, x, y, z, A int32
	var Q, R, S, T, U, V, W, X, Y, Z int64
	B = m.G0
	c = B - 16
	m.G0 = c
	if 4294967280 <= uint32(l2-17) {
		goto a
	}
	A = -1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
a:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q ^ (R ^ S)
	T = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T ^ (U ^ V)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, c, c, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = W ^ X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y ^ Z
	d = 0
	if l2 == d {
		goto d
	}
	o = l2 & 3
	if 4 <= uint32(l2) {
		goto e
	}
	j = d
	t = d
f:
	k = c + j
	l = l1 + j
	u = t
	v = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = O ^ P | u
	n = 1
	x = v - n
	if x != 0 {
		k = k + n
		l = l + n
		u = w
		v = x
		goto g
	}
	y = w
h:
	z = y & 255
i:
	A = z
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	z = 0
	goto i
e:
	e = d
	p = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = l1 + e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	r = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	s = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	h = p | (F ^ G) | (H ^ I) | (J ^ K) | (L ^ N)
	i = e + 4
	if l2&-4 != i {
		e = i
		p = h
		goto j
	}
	if o == 0 {
		y = h
		goto h
	}
	j = i
	t = h
	goto f
}
func Fn17244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, d int32
	var i, j, k, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 16
	m.G0 = b
	if 4294967280 <= uint32(l2-17) {
		goto a
	}
	d = -1
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
a:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = i ^ (j ^ k)
	l = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l ^ (n ^ o)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, b, b, f)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p ^ q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r ^ s
	if l2 != 0 {
		goto d
	}
e:
	d = 1
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	base.MemoryCopy(m, l1, b, l2)
	goto e
}
func Fn17261(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, e, j, k, l, n, o, c int32
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[144])) = l0
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	Fn16781(m, h, 9925)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if l0 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	goto c
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn16776(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	Fn17713(m, k, 9926)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	Fn17182(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	*(*int32)(unsafe.Add(a, _consts[146])) = c
	m.StepsLeft = b
	return
}
func Fn17389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, i, j, b, k, l int32
	var d int64
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = 268435452
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j & b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k & b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l & b
	return
}
func Fn17453(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, l, e, n, f, o, p, g, h, i, b int32
	d = 0
	m.StepsLeft = c - 1
	j = Fn17183(m, 75673612, 10022)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if j == 0 {
		b = d
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[147]))
		if l == 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[148]))
			if e == 0 {
				b = d
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if base.B2i32(n == 1) == 0 {
					b = d
				} else {
					f = *(*int32)(unsafe.Add(a, _consts[149]))
					if f != 0 {
						b = f
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[148]))
						p = *(*int32)(unsafe.Add(a, uint32(o)))
						if base.B2i32(p == 1) == 0 {
							b = 0
						} else {
							g = *(*int32)(unsafe.Add(a, _consts[149]))
							if g == 0 {
								h = 58621056
								*(*int32)(unsafe.Add(a, _consts[149])) = h
								i = h
							} else {
								i = g
							}
							b = i
						}
					}
				}
			}
		}
	}
	m.StepsLeft = c
	return b
}
func Fn17540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, c, e, s, t, g, u, v, h, w, i, x, y, j, z int32
	var k, l, n, A, B, o, C, p, q, f int32
	var D, E int64
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	e = c + 12
	if e == d {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	D = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	E = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
c:
	if l0 == 0 {
		f = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn15172(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g == 0 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn15172(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h == 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto d
	}
	j = c + 12
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = z
f:
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto h
	}
	o = c + 12
	if o == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = C
j:
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	f = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	x = Fn15025(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto g
e:
	k = 20
	goto f
h:
	m.StepsLeft = b - 1
	A = Fn15025(m, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
	goto k
i:
	p = 1
	goto j
}
func Fn17676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, g, l, n, c, o, V, p, W, X, q, h, r, d, e, s int32
	var i, t, u, v, w, x, y, z, A, B, C, D, E, j, F, G int32
	var H, I, J, K, f, L, N, O, P, Q, R, S, T, k int32
	var Y int64
	if l2 == 0 {
		k = 1
	} else {
		U = *(*int32)(unsafe.Add(b, uint32(l0)+396))
		if U&-2 == 2 {
			k = 0
		} else {
			g = l0 + 200
			l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
			n = g + l
			c = *(*int32)(unsafe.Add(b, uint32(l0)+368))
			o = c - l
			if o != 0 {
				base.MemoryFill(m, n, int32(0), o)
			} else {
			}
			V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+380)))
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(V)
			p = c + g - 1
			W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
			X = W | 128
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(X)
			if uint32(c) <= uint32(c) {
				q = int32(uint32(c) >> 3)
				h = g
				r = c
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if q != 0 {
						d = h
						e = l0
						s = q
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							Y = *(*int64)(unsafe.Add(b, uint32(e)))
							i = 4
							t = *(*int32)(unsafe.Add(b, uint32(d+i)))
							u = -1431655766
							v = 3
							w = -858993460
							x = 5
							y = -252645136
							z = t & u * v & w * x & y
							A = 17
							B = *(*int32)(unsafe.Add(b, uint32(d)))
							C = 16
							D = 1431655765
							E = B & D
							j = 1
							F = 858993459
							G = (int32(uint32(E)>>(uint(j)%32)) | E) & F
							H = 2
							I = 252645135
							J = (int32(uint32(G)>>(uint(H)%32)) | G) & I
							K = int32(uint32(J)>>(uint(i)%32)) | J
							f = 8
							L = t & D
							N = (int32(uint32(L)>>(uint(j)%32)) | L) & F
							O = (int32(uint32(N)>>(uint(H)%32)) | N) & I
							P = (int32(uint32(O)>>(uint(i)%32)) | O) & 16711935
							*(*int64)(unsafe.Add(b, uint32(e))) = Y ^ (base.I64_extend_i32_u(z*A&-16777216|int32(uint32(B&u*v&w*x&y*A&-16711936*257)>>(uint(C)%32))|z*4352&16711680)<<32 | base.I64_extend_i32_u(K&255|int32(uint32(K)>>(uint(f)%32))&65280|(int32(uint32(P)>>(uint(f)%32))|P)<<(uint(C)%32)))
							Q = d + f
							R = s - j
							if R != 0 {
								d = Q
								e = e + f
								s = R
								continue
							}
							break
							break
						}
						S = Q
					} else {
						S = h
					}
					m.StepsLeft = a - 1
					Fn17670(m, l0)
					b = m.M
					a = m.StepsLeft
					T = r - c
					if uint32(c) <= uint32(T) {
						h = S
						r = T
						continue
					}
					break
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+396)) = 2
			m.StepsLeft = a - 1
			Fn17672(m, l0, l1, l2, c, 0)
			b = m.M
			a = m.StepsLeft
			k = 1
		}
	}
	m.StepsLeft = a
	return k
}
func Fn17725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, f int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(3 < uint32(l1))|l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17004(m, 36, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8438074)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 40, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8438074)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 40, 105, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = c
	goto e
}
func Fn17751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, l, f, s, g, n, h, i, t, o, u, p, c, j, q int32
	var v, w, x, y, r, z, A, B, C, D, k int32
	if l1 != 1 {
		k = 0
		goto c
	}
	switch l3 - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn17748(m, l0, l2, l3, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = base.B2i32(C != 0)
c:
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	A = Fn17749(m, l0, l2, l5, l6)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(A != 0)
e:
	d = 8912219
	e = 0
	m.StepsLeft = a - 1
	Fn26104(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn26275(m, d, 61)
	b = m.M
	a = m.StepsLeft
	if d == l {
		goto f
	}
	f = l - d
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[153]))))
	if s != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[154]))
	if g == 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	if n == 0 {
		c = e
		goto b
	}
	h = n
	i = g + 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn26285(m, d, h, f)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	if p != 0 {
		h = p
		i = i + 4
		goto g
	}
	c = e
b:
	j = c
j:
	if j == 0 {
		goto k
	}
	q = j
l:
	m.StepsLeft = a - 1
	v = Fn17749(m, l0, q, l5, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		k = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8414545)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 104, r, r)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	j = 0
	goto j
m:
	c = o + 1
	goto b
h:
	o = h + f
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if u == 61 {
		goto m
	}
	goto i
k:
	q = 8625098
	goto l
a:
	m.StepsLeft = a
	return 0
}
func Fn17834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, e, n, o, i, j, c, p, h, q, k, d int32
	f = 0
	m.StepsLeft = b - 1
	g = Fn17833(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	switch n {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	j = 0
	m.StepsLeft = b - 1
	c = Fn17702(m, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		d = j
		goto a
	}
	switch l1 - 1 {
	case 0:
		h = 10167
		goto d
	case 1:
		goto g
	default:
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	d = c
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		d = i
		goto a
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto c
	}
	d = f
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != q {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto h
g:
	h = 10168
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto j
}
func Fn17956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, h, b, i, e, j, k, f, g int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	d = a & 2
	if l2 != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l1)+136))
	f = 1
	g = int32(uint32(k)>>(uint(f)%32)) & f
d:
	return g
b:
	if d == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if h&4 == 0 {
		return 0
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	i = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if d|i != 0 {
		g = e
		goto d
	}
	if a&8 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if j&7 == 0 {
		goto a
	}
	return 5
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
a:
	return 0
c:
	return 1
}
func Fn18018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, d, l, n, o, p, q, e, c, f, g, h, r, s, t, i int32
	var u, j, v int32
	if l4&32768 == 0 {
		goto a
	}
	if uint32(l1) <= uint32(l3) {
		p = l0
		q = l1
		goto b
	}
	b = l0
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	if base.B2i32(l == 0)|base.B2i32(l4&16 != 0)&base.B2i32(l == 46) != 0 {
		p = b
		q = d
		goto b
	}
	n = 1
	o = d - n
	if uint32(l3) < uint32(o) {
		b = b + n
		d = o
		goto e
	}
	e = l0 + (l1 - l3)
	c = l3
c:
	f = 0
	if c == f {
		j = f
		goto d
	}
	g = e
	h = l2
	r = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(k, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(k, uint32(h))))
	if s == t {
		goto g
	}
	j = s - t
d:
	v = base.B2i32(j == 0)
h:
	m.StepsLeft = a
	return v
a:
	if l1 != l3 {
		v = 0
		goto h
	}
	e = l0
	c = l1
	goto c
b:
	if l3 != q {
		goto a
	}
	e = p
	c = l3
	goto c
g:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto f
	}
	j = f
	goto d
}
func Fn18049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, j, k, e, h, w, x, y, d, l, z, n, i int32
	var A, o, p, q, r, B, C, D, E, s, F, t, f int32
	var G, H int64
	g = 0
	u = m.G0
	c = u - 224
	m.G0 = c
	if l0 == g {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	if l0 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = v
e:
	if j <= 0 {
		f = g
		goto a
	}
	k = c + 4
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(e < h) != 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= e {
		d = 0
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	d = y
b:
	if d == 0 {
		goto c
	}
	l = d + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 256
	i = z & n
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != A&n {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn15081(m, l, k)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto h
	}
	q = p
i:
	r = q
j:
	if r != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	D = Fn18039(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	if D == 0 {
		f = d
		goto a
	}
c:
	s = e + 1
	if l0 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
m:
	if s < t {
		e = s
		goto f
	}
	f = 0
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return f
d:
	j = -1
	goto e
g:
	if i != 0 {
		goto n
	}
	o = 1
o:
	r = o
	goto j
n:
	o = -1
	goto o
h:
	q = 0 - p
	goto i
k:
	m.StepsLeft = b
	return 0
l:
	t = -1
	goto m
}
func Fn18102(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, c, d, l, n, o, p, q, r, e, s int32
	var t, u, v, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn15244(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17713(m, h, 10348)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < j {
		goto e
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17713(m, t, 10346)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17007(m, v, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, l0, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = k
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn18212(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a - 1
	Fn17713(m, o, 10349)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	Fn16323(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d + 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e < s {
		c = c + 16
		d = e
		goto f
	}
	goto b
	goto b
}
func Fn18120(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l, n, o, p, q int32
	_ = e
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn18102(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn17754(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	m.StepsLeft = a - 1
	Fn16837(m, 5, l0, l0+124)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+124)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, l0, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	e = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if g == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn18135(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18353(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, j, e, f, k, g, l, n, o, p, q, r, h, s int32
	var t, u int32
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn17020(m, l0, 416)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = r
f:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn17009(m, h, s, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn17020(m, f, (k+15)&-16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		h = d
		goto f
	}
	goto d
e:
	m.StepsLeft = a
	return c
}
func Fn18376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, P, aG, aH, e, Q, R, f, n, o, p, S, v, T, w int32
	var U, x, y, z, V, g, aI, l, A, aJ, aK, W, aL, aM, B, aN int32
	var X, aO, Y, Z, aa, q, ab, ac, ad, ae, r, i, af, ag, ah, ai int32
	var C, h, aP, D, aQ, aR, aS, aT, E, F, G, H, aU, aj, ak, al int32
	var s, am, an, ao, ap, aq, t, j, ar, as, at, au, I, d, aV, J int32
	var aW, aX, aY, aZ, K, L, N, k, a0, a1, O, a2, a3, a4, av, a5 int32
	var aw, a6, ax, ay, u, az, aA, aB, a7, aC, a8, a9, aD, ba, aE int32
	c = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = 1
	if uint32(P) < uint32(aF-P) {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aG&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn16262(m, l1, l2<<3, c)
	a = m.M
	b = m.StepsLeft
	aA = 9442
	aB = aH
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a7 == 2 {
		goto h
	}
	aC = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC
	if aB < 0 {
		goto j
	}
	aE = 1
k:
	m.StepsLeft = b
	return aE
b:
	e = l2 << 3
	Q = 0
	if base.B2i32(l1 == Q)|base.B2i32(c == Q) != 0 {
		u = -1
		goto a
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto l
	}
	if e == 128 {
		goto m
	}
	if e == 192 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(R&f, n) | base.I32_rotr(R, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(S&f, n) | base.I32_rotr(S, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(T&f, n) | base.I32_rotr(T, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ab = 8
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(aa&q, ab) | base.I32_rotr(aa, ac)&q
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = base.I32_rotr(ad&q, ab) | base.I32_rotr(ad, ac)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	if e == 192 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	am = 8
	an = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(al&s, am) | base.I32_rotr(al, an)&s
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ap = base.I32_rotr(ao&s, am) | base.I32_rotr(ao, an)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	aq = 0
	if e != 256 {
		u = aq
		goto a
	}
	t = -192
	j = ap
	ar = v
	as = w
	at = p
	au = x
	I = 25114512
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[158]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[155]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[156]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[157]))))
	K = aV ^ (aW ^ (aX<<24 ^ at ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		u = aq
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[158]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[155]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[156]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[157]))))
	av = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	a5 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = a5 ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	a6 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = a6 ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ax
	ay = j ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+252))) = ay
	t = t + 32
	j = ay
	ar = L
	as = N
	at = K
	au = k
	I = I + 4
	goto q
d:
	aA = 9441
	aB = az
	goto g
a:
	az = u
	goto d
l:
	az = -2
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto c
e:
	u = 0
	goto a
o:
	y = 25114512
	z = -160
	V = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[155]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[156]))))
	W = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[157]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[158]))))
	B = aI ^ (aJ<<24 ^ V ^ aK<<(uint(W)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(g+164)))
	X = aN ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = X
	aO = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Y = aO ^ X
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Y
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ Y
	Z = z + W
	if Z != 0 {
		y = y + 4
		z = Z
		V = B
		goto r
	}
	goto e
p:
	r = -168
	i = ae
	af = v
	ag = w
	ah = p
	ai = x
	C = 25114512
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[158]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[155]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[156]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[157]))))
	E = aP ^ (aQ ^ (aR<<24 ^ ah ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = af ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ag
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ ai
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if r == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+184)))
	aj = aU ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = aj
	ak = i ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+212))) = ak
	r = r + 24
	i = ak
	af = F
	ag = G
	ah = E
	ai = H
	C = C + 4
	goto s
h:
	aC = 9443
	goto i
j:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8402811)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 101, aD, aD)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba == 0 {
		aE = 0
		goto k
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn18532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var aQ, b, aR, x, c8, E, c9, F, aj, da, db, G, y, dc, dd, ak int32
	var de, df, z, dg, dh, al, di, dj, A, dk, dl, am, dm, dn, B, aS int32
	var H, aT, aU, an, aV, ao, aW, aX, aY, I, aZ, a0, a1, a2, a3, ap int32
	var a4, aq, ar, a5, J, l, e, do, n, o, dp, p, dq, q, dr, a6 int32
	var K, ds, dt, du, dv, a7, a8, L, dw, dx, dy, dz, a9, N, ba, O int32
	var dA, dB, dC, dD, bb, bc, P, dE, dF, dG, dH, bd, Q, dI, dJ, dK int32
	var dL, be, bf, v, R, dM, dN, dO, dP, bg, w, S, dQ, dR, dS, dT int32
	var bh, C, D, c, bi, d, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, r, bM, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, as, b0, b1, b2, b3, at, T, b4, b5, b6, b7, au, U int32
	var b8, b9, av, ca, cb, aw, cc, V, W, k, dU, X, f, dV, Y, dW int32
	var Z, dX, cd, ax, ce, aa, dY, dZ, d0, d1, cf, ay, ab, az, cg, ac int32
	var ch, g, ci, cj, ck, cl, ad, d2, d3, d4, d5, cm, ae, d6, d7, d8 int32
	var d9, cn, aA, aB, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, t int32
	var u, h, cz, i, cA, cB, cC, aC, cD, cE, cF, aD, cG, cH, cI, aE int32
	var cJ, cK, aF, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aG, cU, aH, cV int32
	var aI, cW, aJ, aK, af, aL, ag, aM, ah, aN, ai, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, aO, ea, eb, c6, ec, aP, ed, c7 int32
	aQ = 0
	b = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = l2 << 3
	if base.B2i32(l1 == aQ)|base.B2i32(b == aQ) != 0 {
		aO = -1
		goto a
	}
	if base.B2i32(x == 128)|base.B2i32(x == 256) == 0 {
		goto c
	}
d:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	E = 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 24
	aj = c8<<(uint(E)%32) | c9<<(uint(F)%32)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	G = 8
	y = aj | (da | db<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = dc<<(uint(E)%32) | dd<<(uint(F)%32)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	z = ak | (de | df<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	al = dg<<(uint(E)%32) | dh<<(uint(F)%32)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = al | (di | dj<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = dk<<(uint(E)%32) | dl<<(uint(F)%32)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	B = am | (dm | dn<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if x != 128 {
		goto e
	}
	a4 = A
	aq = y
	ar = z
	a5 = B
f:
	J = aq ^ -1600231809
	l = 6
	e = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32))&e)+uint32(_consts[159])))
	n = 255
	o = 2
	dp = *(*int32)(unsafe.Add(a, uint32(J&n<<(uint(o)%32))+uint32(_consts[160])))
	p = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[161])))
	q = 22
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(q)%32))&e)+uint32(_consts[162])))
	a6 = do ^ dp ^ dq ^ dr
	K = ar ^ 1003262091
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(l)%32))&e)+uint32(_consts[160])))
	dt = *(*int32)(unsafe.Add(a, uint32(K&n<<(uint(o)%32))+uint32(_consts[162])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[159])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(q)%32))&e)+uint32(_consts[161])))
	a7 = a6 ^ (ds ^ dt ^ du ^ dv)
	a8 = a4 ^ a7
	L = a8 ^ -1233459112
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&e)+uint32(_consts[159])))
	dx = *(*int32)(unsafe.Add(a, uint32(L&n<<(uint(o)%32))+uint32(_consts[160])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(p)%32))&e)+uint32(_consts[161])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(q)%32))&e)+uint32(_consts[162])))
	a9 = dw ^ dx ^ dy ^ dz
	N = 24
	ba = base.I32_rotl(a6, N) ^ a5 ^ a7
	O = ba ^ 1286239154
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&e)+uint32(_consts[160])))
	dB = *(*int32)(unsafe.Add(a, uint32(O&n<<(uint(o)%32))+uint32(_consts[162])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[159])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(q)%32))&e)+uint32(_consts[161])))
	bb = a9 ^ (dA ^ dB ^ dC ^ dD)
	bc = ar ^ (z ^ base.I32_rotl(a9, N)) ^ bb
	P = bc ^ -380665154
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&e)+uint32(_consts[160])))
	dF = *(*int32)(unsafe.Add(a, uint32(P&n<<(uint(o)%32))+uint32(_consts[162])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[159])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(q)%32))&e)+uint32(_consts[161])))
	bd = aq ^ y ^ bb
	Q = bd ^ -957401297
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32))&e)+uint32(_consts[159])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q&n<<(uint(o)%32))+uint32(_consts[160])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[161])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(q)%32))&e)+uint32(_consts[162])))
	be = dI ^ dJ ^ dK ^ dL
	bf = dE ^ dF ^ dG ^ dH ^ be
	v = a8 ^ A ^ bf
	R = v ^ 1426019237
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(l)%32))&e)+uint32(_consts[159])))
	dN = *(*int32)(unsafe.Add(a, uint32(R&n<<(uint(o)%32))+uint32(_consts[160])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[161])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(q)%32))&e)+uint32(_consts[162])))
	bg = dM ^ dN ^ dO ^ dP
	w = B ^ base.I32_rotl(be, N) ^ ba ^ bf
	S = w ^ -237801700
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(l)%32))&e)+uint32(_consts[160])))
	dR = *(*int32)(unsafe.Add(a, uint32(S&n<<(uint(o)%32))+uint32(_consts[162])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&e)+uint32(_consts[159])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(q)%32))&e)+uint32(_consts[161])))
	bh = bg ^ (dQ ^ dR ^ dS ^ dT)
	C = base.I32_rotl(bg, N) ^ bc ^ bh
	D = bh ^ bd
	if x == 128 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = aw ^ D
	V = cc ^ 283453434
	W = 6
	k = 1020
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&k)+uint32(_consts[159])))
	X = 255
	f = 2
	dV = *(*int32)(unsafe.Add(a, uint32(V&X<<(uint(f)%32))+uint32(_consts[160])))
	Y = 14
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&k)+uint32(_consts[161])))
	Z = 22
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Z)%32))&k)+uint32(_consts[162])))
	cd = dU ^ dV ^ dW ^ dX
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = ax ^ C
	aa = ce ^ -563598051
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[160])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(f)%32))+uint32(_consts[162])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Y)%32))&k)+uint32(_consts[159])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&k)+uint32(_consts[161])))
	cf = cd ^ (dY ^ dZ ^ d0 ^ d1)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = cf ^ (ay ^ v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = 24
	ac = cf ^ (az ^ (w ^ base.I32_rotl(cd, cg)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ch = int32(uint32(ac) >> (uint(f) % 32))
	g = 30
	ci = ch | ab<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = int32(uint32(ci) >> (uint(f) % 32))
	ck = int32(uint32(ab) >> (uint(f) % 32))
	cl = cj | ck<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	ad = ab ^ -1336506174
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(W)%32))&k)+uint32(_consts[159])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad&X<<(uint(f)%32))+uint32(_consts[160])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&k)+uint32(_consts[161])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Z)%32))&k)+uint32(_consts[162])))
	cm = d2 ^ d3 ^ d4 ^ d5
	ae = ac ^ -1276722691
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(W)%32))&k)+uint32(_consts[160])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ae&X<<(uint(f)%32))+uint32(_consts[162])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Y)%32))&k)+uint32(_consts[159])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&k)+uint32(_consts[161])))
	cn = cm ^ (d6 ^ d7 ^ d8 ^ d9)
	aA = ce ^ base.I32_rotl(cm, cg) ^ cn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = cn ^ cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	co = int32(uint32(aB) >> (uint(f) % 32))
	cp = co | ac<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cp
	cq = aA<<(uint(g)%32) | ck
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = int32(uint32(aA) >> (uint(f) % 32))
	cs = cr | aB<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = int32(uint32(cs) >> (uint(f) % 32))
	cu = ct | co<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	cv = int32(uint32(cp) >> (uint(f) % 32))
	cw = cv | ch<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = int32(uint32(cq) >> (uint(f) % 32))
	cy = cx | cr<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	t = 19
	u = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cx<<(uint(t)%32) | int32(uint32(cl)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ct<<(uint(t)%32) | int32(uint32(cy)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv<<(uint(t)%32) | int32(uint32(cu)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj<<(uint(t)%32) | int32(uint32(cw)>>(uint(u)%32))
	h = 15
	cz = ay << (uint(h) % 32)
	i = 17
	cA = int32(uint32(cz) >> (uint(i) % 32))
	cB = ax << (uint(h) % 32)
	cC = cB | int32(uint32(ay)>>(uint(i)%32))
	aC = cA | cC<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	cD = int32(uint32(cB) >> (uint(i) % 32))
	cE = aw << (uint(h) % 32)
	cF = cE | int32(uint32(ax)>>(uint(i)%32))
	aD = cD | cF<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	cG = int32(uint32(cE) >> (uint(i) % 32))
	cH = az << (uint(h) % 32)
	cI = cH | int32(uint32(aw)>>(uint(i)%32))
	aE = cG | cI<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	cJ = int32(uint32(cH) >> (uint(i) % 32))
	cK = cz | int32(uint32(az)>>(uint(i)%32))
	aF = cJ | cK<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG<<(uint(g)%32) | int32(uint32(aD)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ<<(uint(g)%32) | int32(uint32(aE)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA<<(uint(g)%32) | int32(uint32(aF)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cD<<(uint(g)%32) | int32(uint32(aC)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	cL = int32(uint32(C) >> (uint(i) % 32))
	cM = cL | D<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = int32(uint32(v) >> (uint(i) % 32))
	cO = cN | C<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	cP = int32(uint32(w) >> (uint(i) % 32))
	cQ = cP | v<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = int32(uint32(D) >> (uint(i) % 32))
	cS = cR | w<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = int32(uint32(cO) >> (uint(f) % 32))
	aG = cT | cL<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cU = int32(uint32(cQ) >> (uint(f) % 32))
	aH = cU | cN<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cV = int32(uint32(cS) >> (uint(f) % 32))
	aI = cV | cP<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cW = int32(uint32(cM) >> (uint(f) % 32))
	aJ = cW | cR<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cU<<(uint(i)%32) | int32(uint32(aI)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cV<<(uint(i)%32) | int32(uint32(aJ)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW<<(uint(i)%32) | int32(uint32(aG)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cT<<(uint(i)%32) | int32(uint32(aH)>>(uint(h)%32))
	aK = z << (uint(u) % 32)
	af = aK | int32(uint32(al)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	aL = y << (uint(u) % 32)
	ag = aL | int32(uint32(ak)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	aM = B << (uint(u) % 32)
	ah = aM | int32(uint32(aj)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	aN = A << (uint(u) % 32)
	ai = aN | int32(uint32(am)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag<<(uint(h)%32) | int32(uint32(aK)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah<<(uint(h)%32) | int32(uint32(aL)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai<<(uint(h)%32) | int32(uint32(aM)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af<<(uint(h)%32) | int32(uint32(aN)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	cX = af<<(uint(f)%32) | int32(uint32(aN)>>(uint(g)%32))
	cY = ag<<(uint(f)%32) | int32(uint32(aK)>>(uint(g)%32))
	cZ = 244
	c0 = ah<<(uint(f)%32) | int32(uint32(aL)>>(uint(g)%32))
	c1 = 240
	c2 = 248
	c3 = ai<<(uint(f)%32) | int32(uint32(aM)>>(uint(g)%32))
	c4 = 252
	c5 = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+c1))) = c0
	*(*int32)(unsafe.Add(a, uint32(b+cZ))) = cY
	*(*int32)(unsafe.Add(a, uint32(b+c2))) = cX
	*(*int32)(unsafe.Add(a, uint32(b+c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	aO = 0
a:
	if aO < 0 {
		goto i
	}
	if aR == 2 {
		goto j
	}
	aP = 0
k:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	c7 = 0
	if base.B2i32(ed&2 == c7)&base.B2i32(4294967293 < uint32(aR-3)) == c7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 9781
	m.StepsLeft = j
	return 1
c:
	if x != 192 {
		aO = -2
		goto a
	}
	goto d
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = 16711935
	aT = 8
	aU = 24
	an = base.I32_rotr(aS&H, aT) | base.I32_rotr(aS, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = base.I32_rotr(aV&H, aT) | base.I32_rotr(aV, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if x == 192 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&I, aZ) | base.I32_rotr(aY, a0)&I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = a1
	ap = base.I32_rotr(a2&I, aZ) | base.I32_rotr(a2, a0)&I
n:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	a4 = a3 ^ A
	aq = an ^ y
	ar = ao ^ z
	a5 = ap ^ B
	goto f
m:
	aW = -1
	aX = an ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	a3 = aX
	ap = ao ^ aW
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	c = 15
	bi = w << (uint(c) % 32)
	d = 17
	bj = bi | int32(uint32(D)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = v << (uint(c) % 32)
	bl = bk | int32(uint32(w)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = C << (uint(c) % 32)
	bn = bm | int32(uint32(v)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = D << (uint(c) % 32)
	bp = bo | int32(uint32(C)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = bj << (uint(c) % 32)
	br = bq | int32(uint32(bo)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = bl << (uint(c) % 32)
	bt = bs | int32(uint32(bi)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = bn << (uint(c) % 32)
	bv = bu | int32(uint32(bk)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = bp << (uint(c) % 32)
	bx = bw | int32(uint32(bm)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = bv << (uint(c) % 32)
	bz = by | int32(uint32(bs)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = bx << (uint(c) % 32)
	bB = bA | int32(uint32(bu)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = br << (uint(c) % 32)
	bD = (bC | int32(uint32(bw)>>(uint(d)%32))) << (uint(c) % 32)
	bE = bD | int32(uint32(bA)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = bt << (uint(c) % 32)
	bG = (bF | int32(uint32(bq)>>(uint(d)%32))) << (uint(c) % 32)
	bH = bG | int32(uint32(bC)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = bz << (uint(c) % 32)
	bJ = bI | int32(uint32(bF)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = bB << (uint(c) % 32)
	bL = bK | int32(uint32(by)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	r = 2
	bM = bL << (uint(r) % 32)
	s = 30
	bN = bM | int32(uint32(bI)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bN
	bO = bE << (uint(r) % 32)
	bP = bO | int32(uint32(bK)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = bH << (uint(r) % 32)
	bR = bQ | int32(uint32(bD)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR
	bS = bJ << (uint(r) % 32)
	bT = bS | int32(uint32(bG)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN<<(uint(d)%32) | int32(uint32(bS)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP<<(uint(d)%32) | int32(uint32(bM)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bR<<(uint(d)%32) | int32(uint32(bO)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT<<(uint(d)%32) | int32(uint32(bQ)>>(uint(c)%32))
	bU = int32(uint32(al) >> (uint(d) % 32))
	bV = bU | z<<(uint(c)%32)
	bW = int32(uint32(bV) >> (uint(r) % 32))
	bX = int32(uint32(am) >> (uint(d) % 32))
	bY = bX | A<<(uint(c)%32)
	bZ = int32(uint32(bY) >> (uint(r) % 32))
	as = bZ | bU<<(uint(s)%32)
	b0 = int32(uint32(as) >> (uint(c) % 32))
	b1 = bW<<(uint(d)%32) | b0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	b2 = int32(uint32(ak) >> (uint(d) % 32))
	b3 = b2 | y<<(uint(c)%32)
	at = int32(uint32(b3) >> (uint(r) % 32))
	T = bW | b2<<(uint(s)%32)
	b4 = int32(uint32(T) >> (uint(c) % 32))
	b5 = at<<(uint(d)%32) | b4
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = int32(uint32(aj) >> (uint(d) % 32))
	b7 = b6 | B<<(uint(c)%32)
	au = int32(uint32(b7) >> (uint(r) % 32))
	U = at | b6<<(uint(s)%32)
	b8 = int32(uint32(U) >> (uint(c) % 32))
	b9 = au<<(uint(d)%32) | b8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	av = au | bX<<(uint(s)%32)
	ca = int32(uint32(av) >> (uint(c) % 32))
	cb = ca | bZ<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at<<(uint(c)%32) | int32(uint32(T)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au<<(uint(c)%32) | int32(uint32(U)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	cX = b4<<(uint(d)%32) | int32(uint32(b1)>>(uint(c)%32))
	cY = b8<<(uint(d)%32) | int32(uint32(b5)>>(uint(c)%32))
	cZ = 180
	c0 = ca<<(uint(d)%32) | int32(uint32(b9)>>(uint(c)%32))
	c1 = 176
	c2 = 184
	c3 = b0<<(uint(d)%32) | int32(uint32(cb)>>(uint(c)%32))
	c4 = 188
	c5 = 3
	goto h
i:
	m.StepsLeft = j - 1
	Fn16179(m)
	a = m.M
	j = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	m.StepsLeft = j - 1
	Fn16180(m, 9104265, 0, 8402856)
	a = m.M
	j = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	c6 = 0
	m.StepsLeft = j - 1
	Fn16181(m, 57, 101, c6, c6)
	a = m.M
	j = m.StepsLeft
	ec = m.ExcPending
	if ec == 0 {
		m.StepsLeft = j
		return 0
	}
b:
	m.StepsLeft = j
	return 0
j:
	aP = 9782
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 9780
	m.StepsLeft = j
	return 1
}
func Fn18665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, d, l, n, o, p, q, r, s, e int32
	var t int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if f&8 == 0 {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8557251)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 114, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8557251)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 106, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8557251)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 102, e, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, d, f, h, e, g, p, q, r, i, j, s, t int32
	var u, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	n = Fn17033(m, l1, 128, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	if n != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = 1
			h = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = h + f
			e = l0 + d
			g = 4
			p = *(*int32)(unsafe.Add(b, uint32(e+g)))
			q = *(*int32)(unsafe.Add(b, uint32(e)))
			r = p<<(uint(g)%32) | q
			*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
			i = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = i + f
			j = 8
			s = *(*int32)(unsafe.Add(b, uint32(e+j)))
			t = *(*int32)(unsafe.Add(b, uint32(e+12)))
			u = s | t<<(uint(g)%32)
			*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
			if uint32(d+j) < 1016 {
				d = d + 16
				continue
			}
			break
			break
		}
		k = f
	} else {
		k = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return k
}
func Fn19012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15093(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn17277(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn15820(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn15095(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn17277(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn19016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15093(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn17277(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn16053(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn15095(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn17277(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn19035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, l, d, n, o, p, q, r, e, s, h, t, i, u int32
	var j, v, w, x, f int32
	_ = q
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn18249(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn15441(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn15218(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if o < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn17007(m, e, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = u
e:
	m.StepsLeft = a - 1
	v = Fn19033(m, h, s, l3, l4, l5, l6, j, l0+4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, h, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = v
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = 1
	goto b
d:
	j = 0
	goto e
}
func Fn19170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, l, g, n, o, h, p, q, r, i, s, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, f, 8561247)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	h = Fn15132(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= h {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8561247)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524301, i, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn19635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, n, g, o, h, p, i, q, d, r, j, c, s, t int32
	var u, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn15281(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	c = Fn17702(m, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(d == j)|(base.B2i32(i == j)|base.B2i32(c == 0)) != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn15298(m, 0, c, f, i, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = h
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = base.B2i32(base.B2i32(v == 0) == 0)
b:
	m.StepsLeft = a - 1
	Fn15308(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15285(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8641078)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 220, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return l1 ^ 1
}
func Fn19695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8637194
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8595108
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+68))
	k = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn19704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, q, h, T, i, z, j, A, B, U, C, V int32
	var D, E, k, r, s, e, F, f, G, H, t, l, W, n, I, o int32
	var J, K, X, L, Y, N, O, p, u, g, P, Q, R, Z, aa, ab int32
	var ac, ad, ae, v, S int32
	if l2&3 == 0 {
		goto h
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if base.B2i32(c == w)|base.B2i32(d == w) != 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
	x = 0
j:
	if x == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto l
	}
	h = 1
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != T {
		k = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z < i {
		k = h
		goto b
	}
	if z <= i {
		goto n
	}
o:
	if q != 0 {
		goto p
	}
	E = -1
q:
	k = E
b:
	r = k
e:
	g = base.B2i32(r == 0)
a:
	if l2&4 == 0 {
		goto r
	}
	P = l0 + 8
	Q = l1 + 8
	if g != 0 {
		goto s
	}
	S = 0
t:
	m.StepsLeft = b
	return S
h:
	g = 1
	goto a
d:
	s = 0
	if l2&1 == s {
		g = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if base.B2i32(e == F)|base.B2i32(f == F) != 0 {
		g = s
		goto a
	}
	if f != 0 {
		goto u
	}
	G = 0
v:
	if G == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto x
	}
	l = 1
y:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != W {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I < n {
		p = l
		goto c
	}
	if I <= n {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
	O = -1
C:
	p = O
c:
	u = p
f:
	g = base.B2i32(u == 0)
	goto a
i:
	x = c
	goto j
k:
	if c != 0 {
		goto D
	}
	y = base.B2i32(d != 0)
E:
	r = y
	goto e
D:
	y = -1
	goto E
l:
	h = -1
	goto m
n:
	j = i<<2 - 4
	A = i + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if uint32(D) < uint32(C) {
		k = h
		goto b
	}
	if uint32(D) <= uint32(C) {
		j = j - 4
		A = B
		goto F
	}
	goto o
G:
	r = 0
	goto e
p:
	E = 1
	goto q
u:
	G = e
	goto v
w:
	if e != 0 {
		goto H
	}
	H = base.B2i32(f != 0)
I:
	u = H
	goto f
H:
	H = -1
	goto I
x:
	l = -1
	goto y
z:
	o = n<<2 - 4
	J = n + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(X+o)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if uint32(N) < uint32(L) {
		p = l
		goto c
	}
	if uint32(N) <= uint32(L) {
		o = o - 4
		J = K
		goto J
	}
	goto A
K:
	u = 0
	goto f
B:
	O = 1
	goto C
r:
	m.StepsLeft = b
	return g
s:
	R = 0
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	ab = Fn15325(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn15325(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		v = R
		goto g
	}
	v = 1
g:
	S = base.B2i32(v != 0)
	goto t
}
func Fn19722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8637194
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8595108
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+56))
	k = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn19728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, q, h, T, i, z, j, A, B, U, C, V int32
	var D, E, k, r, s, e, F, f, G, H, t, l, W, n, I, o int32
	var J, K, X, L, Y, N, O, p, u, g, P, Q, R, Z, aa, ab int32
	var ac, ad, ae, v, S int32
	if l2&3 == 0 {
		goto h
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if base.B2i32(c == w)|base.B2i32(d == w) != 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
	x = 0
j:
	if x == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto l
	}
	h = 1
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != T {
		k = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z < i {
		k = h
		goto b
	}
	if z <= i {
		goto n
	}
o:
	if q != 0 {
		goto p
	}
	E = -1
q:
	k = E
b:
	r = k
e:
	g = base.B2i32(r == 0)
a:
	if l2&4 == 0 {
		goto r
	}
	P = l0 + 8
	Q = l1 + 8
	if g != 0 {
		goto s
	}
	S = 0
t:
	m.StepsLeft = b
	return S
h:
	g = 1
	goto a
d:
	s = 0
	if l2&1 == s {
		g = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if base.B2i32(e == F)|base.B2i32(f == F) != 0 {
		g = s
		goto a
	}
	if f != 0 {
		goto u
	}
	G = 0
v:
	if G == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto x
	}
	l = 1
y:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != W {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I < n {
		p = l
		goto c
	}
	if I <= n {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
	O = -1
C:
	p = O
c:
	u = p
f:
	g = base.B2i32(u == 0)
	goto a
i:
	x = c
	goto j
k:
	if c != 0 {
		goto D
	}
	y = base.B2i32(d != 0)
E:
	r = y
	goto e
D:
	y = -1
	goto E
l:
	h = -1
	goto m
n:
	j = i<<2 - 4
	A = i + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if uint32(D) < uint32(C) {
		k = h
		goto b
	}
	if uint32(D) <= uint32(C) {
		j = j - 4
		A = B
		goto F
	}
	goto o
G:
	r = 0
	goto e
p:
	E = 1
	goto q
u:
	G = e
	goto v
w:
	if e != 0 {
		goto H
	}
	H = base.B2i32(f != 0)
I:
	u = H
	goto f
H:
	H = -1
	goto I
x:
	l = -1
	goto y
z:
	o = n<<2 - 4
	J = n + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(X+o)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if uint32(N) < uint32(L) {
		p = l
		goto c
	}
	if uint32(N) <= uint32(L) {
		o = o - 4
		J = K
		goto J
	}
	goto A
K:
	u = 0
	goto f
B:
	O = 1
	goto C
r:
	m.StepsLeft = b
	return g
s:
	R = 0
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	ab = Fn15325(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn15325(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		v = R
		goto g
	}
	v = 1
g:
	S = base.B2i32(v != 0)
	goto t
}
func Fn19822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, o, j, k, c, p, q, r, l, s, n, t, e, u int32
	var f, v, g int32
	if l0 == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto b
	}
	d = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn26276(m, 8419352, i)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	j = d + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		d = j
		i = k
		goto e
	}
b:
	c = 0
g:
	if c == 0 {
		g = 1
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != 5 {
		goto h
	}
	n = 0
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn17011(m, t, 9104265, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	if e == 0 {
		g = n
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	g = 1
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
f:
	c = d
	goto g
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499417)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	base.MemoryCopy(m, e, v, f)
	goto j
}
func Fn19829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
c:
	m.StepsLeft = a - 1
	c = Fn17004(m, 28, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	h = Fn19822(m, c, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17014(m, q, r, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18251(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn18253(m, c+16, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499416)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a
	return c
}
func Fn19870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, j, k, l, b, n, o, p, q, e, r, s, f, t, u int32
	var v, g, h, w int32
	var x, y, z, A, B, C, D, E int64
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&3 == 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	b = Fn19855(m, j, k, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o&3 == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	e = 0
	if b == e {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r|0 != 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 56
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	f = b
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn18879(m, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17010(m, d, 64)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = t
g:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	if g == h {
		goto d
	}
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c
	return b
d:
	m.StepsLeft = c - 1
	Fn18870(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	p = Fn18879(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
}
func Fn19915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8637194
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8595108
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+52))
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn19926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, j, d, o, k, p, q, l, r, s, e, t, u, n, h int32
	var v, w, x, y, f, z, i int32
	var A, B, C, D int64
	c = 0
	g = l0 + 52
	j = 0
	if base.B2i32(l1&131 == j)|base.B2i32(l0 == j) != 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17048(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		i = c
		goto c
	}
	k = 1
	if l1&128 == 0 {
		e = k
		goto d
	}
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	q = *(*int32)(unsafe.Add(b, _consts[163]))
	A = *(*int64)(unsafe.Add(b, uint32(g)))
	B = *(*int64)(unsafe.Add(b, _consts[164]))
	C = *(*int64)(unsafe.Add(b, _consts[165]))
	D = *(*int64)(unsafe.Add(b, uint32(l0+60)))
	l = base.B2i32(base.I64_extend_i32_u(p^q)|(A^B|(C^D)) == 0)
f:
	if l != 0 {
		e = k
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn17536(m, g, d, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r != 0)
d:
	if l1&3 != 0 {
		goto g
	}
	n = e
h:
	if n == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn17058(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, h, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17104(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = w
b:
	m.StepsLeft = a - 1
	Fn17049(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = 1
	goto f
g:
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn17535(m, l0, d, 0, l1&1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = base.B2i32(t != 0)
	goto h
}
func Fn19937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, h, R, w, x, y, i, j, k, z, A, B, l, C, n, S int32
	var T, d, c, D, e, E, f, U, g, V, F, W, X, G, Y, Z int32
	var H, aa, ab, o, p, q, I, r, s, J, K, ac, ad, L, t, N int32
	var O, P, u, Q int32
	v = 0
	if base.B2i32(l1 == v)|base.B2i32(l0 == v) != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if h != R {
		goto a
	}
	if l2&3 == 0 {
		u = 1
		goto c
	}
	if l2&2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+44))
	i = 0
	if y == i {
		n = i
		goto d
	}
	j = w
	k = x
	z = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A == B {
		goto g
	}
	n = A - B
d:
	if n != 0 {
		goto a
	}
h:
	u = 1
c:
	Q = u
i:
	m.StepsLeft = b
	return Q
e:
	Q = 0
	goto i
a:
	u = 0
	goto c
b:
	if l2&1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if T == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c = 0
	if d == c {
		goto j
	}
	D = d & 3
	if 4 <= uint32(d) {
		goto k
	}
	q = c
	I = c
l:
	r = l0 + q
	s = l1 + q
	J = I
	K = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = ac ^ ad | J
	t = 1
	N = K - t
	if N != 0 {
		r = r + t
		s = s + t
		J = L
		K = N
		goto m
	}
	O = L
n:
	P = O & 255
o:
	if P == 0 {
		goto h
	}
	goto a
g:
	l = 1
	C = z - l
	if C != 0 {
		j = j + l
		k = k + l
		z = C
		goto f
	}
	n = i
	goto d
j:
	P = 0
	goto o
k:
	e = c
	E = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + e
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = l1 + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	G = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+G))))
	H = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+H))))
	o = E | (U ^ V) | (W ^ X) | (Y ^ Z) | (aa ^ ab)
	p = e + 4
	if d&-4 != p {
		e = p
		E = o
		goto p
	}
	if D == 0 {
		O = o
		goto n
	}
	q = p
	I = o
	goto l
}
func Fn20020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, g, c, l, h, i, n, o, p, q, r, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
e:
	f = 1
	if uint32(l2) <= uint32(f) {
		goto f
	}
	g = l2
g:
	m.StepsLeft = a - 1
	c = Fn17003(m, g, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c == 0 {
		d = 0
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2
	h = l0 + 8
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 == 0 {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	q = Fn16767(m, o, l1, l2, i, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17009(m, e, j, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	g = f
	goto g
h:
	base.MemoryCopy(m, c, l1, l2)
	goto i
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n|base.B2i32(i == 0) != 0 {
		d = 1
		goto b
	}
	goto c
	goto c
}
func Fn20111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, k, c, e, f, l, n, o, p, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = 0
	f = base.B2i32(c == e)
	if f == e {
		goto c
	}
d:
	if f == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	l = Fn20112(m, l0, 0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	g = 0
h:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454614)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 150, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryFill(m, l0+20, int32(0), c)
	goto d
e:
	base.MemoryFill(m, l0+84, int32(1), c)
	goto f
g:
	if l2|l4|l6 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn20112(m, l0, 1, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto h
i:
	m.StepsLeft = a
	return 1
}
func Fn20149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, B, n, o, d, C, D, E, p, e, q, F, r, s int32
	var f, G, H, I, t, g, u, J, v, w, h, K, L, N, x, i int32
	var y, O, z, A, j, P, Q, R int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto b
	}
	c = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26276(m, 8687616, l)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto j
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
		goto i
	}
b:
	d = 0
k:
	if d == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	D = Fn17068(m, d, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		m.StepsLeft = a
		return 0
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	e = l1
	q = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26276(m, 8646944, q)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto n
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto m
	}
c:
	f = 0
o:
	if f == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	H = Fn17068(m, f, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
j:
	d = c
	goto k
a:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto e
	}
	g = l1
	u = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn26276(m, 8431344, u)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto q
	}
	v = g + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		g = v
		u = w
		goto p
	}
e:
	h = 0
r:
	if h == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	L = Fn17074(m, h, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
n:
	f = e
	goto o
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto g
	}
	i = l1
	y = x
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn26276(m, 8687738, y)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto t
	}
	z = i + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		i = z
		y = A
		goto s
	}
g:
	j = 0
u:
	if j == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Q = Fn17074(m, j, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
q:
	h = g
	goto r
h:
	m.StepsLeft = a
	return 1
t:
	j = i
	goto u
}
func Fn20158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, p, g, q, h, i, r, j, k, e, l, s, t, u int32
	var v, w, x, y, n, f int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	g = Fn15756(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if h != 0 {
		goto c
	}
	e = d
d:
	if l1 != 0 {
		goto e
	}
	n = g
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	f = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn16400(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	if j < i {
		goto g
	}
	k = j
h:
	e = k
	goto d
g:
	k = i
	goto h
e:
	if l5 != e {
		goto i
	}
	l = 0
j:
	if base.B2i32(uint32(l3) < uint32(g))|l != 0 {
		f = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	w = Fn15758(m, l4, l5, l1, c+12, s, t, l0+284, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		f = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = y
	goto f
i:
	l = e
	goto j
}
func Fn20578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn16843(m, e, d, 8, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn16843(m, o, n, 8, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, k, a, f, g, l, n, o, h, i, j int32
	var d int64
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = e
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	if l0 == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 6
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	m.StepsLeft = c - 1
	l = m.T0[g].(func(*base.Module, int32, int32) int32)(m, f, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+16))
	h = base.B2i32(o != -1)
d:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if i != 0 {
		j = i
		goto e
	}
a:
	j = l2
e:
	m.G0 = a + 48
	m.StepsLeft = c
	return j
b:
	m.StepsLeft = c
	return 0
c:
	h = 0
	goto d
}
func Fn20709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, o, p, v, f, g, h, i, j, k, c, l, q, n, w int32
	var x, r, y, z, s, e, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	if l3 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	o = 1073741824
	if uint32(o) <= uint32(l3) {
		goto c
	}
	p = l3
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	g = l1
	i = l2
	k = l3
	l = p
	n = v
	f = g
	h = i
	j = k
	c = l
	q = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = q
	w = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	r = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn17221(m, h, f, j, w, l0+32, int32(uint32(x)>>(uint(r)%32))&r, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = s
	e = j - c
	if uint32(e) < uint32(c) {
		goto g
	}
	t = c
h:
	if e != 0 {
		g = f + c
		i = h + c
		k = e
		l = t
		n = s
		f = g
		h = i
		j = k
		c = l
		q = n
		goto e
	}
	goto b
c:
	p = o
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	t = e
	goto h
}
func Fn20810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, d, h, r, c, i, j, s, t, u, k, l, n, v, o int32
	var p, e, f int32
	g = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	h = 85
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(c+1) {
		e = h
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = c
	n = k + c
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	o = l
	p = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 2
	e = 0
	f = p
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f & 65535
c:
	o = c
	p = 0
	goto e
b:
	j = d + 14
	m.StepsLeft = b - 1
	s = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 2 {
		e = h
		f = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = u
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn20812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, d, h, r, c, i, j, s, t, u, k, l, n, v, o int32
	var p, e, f int32
	g = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	h = 85
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(c+3) {
		e = h
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = c
	n = k + c
d:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l
	p = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 4
	e = 0
	f = p
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	o = c
	p = 0
	goto e
b:
	j = d + 12
	m.StepsLeft = b - 1
	s = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 4 {
		e = h
		f = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = u
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn20839(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, d, b, e, f, g int32
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 2333
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 1181116008067
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 1181116007400
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 1717986918900
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = m.G0
	d = i - 16
	b = h ^ (d + 8 ^ (d + 12))
	e = int32(uint32(b)>>10) ^ int32(uint32(b)>>20)
	f = e ^ b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	if b < 0 {
		goto a
	}
	if b != e {
		goto b
	}
	g = 123456789
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
b:
	return 0
a:
	g = 0 - f
	goto c
}
func Fn20862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, f, l, n, e, o, g, p, q, h, r, s, t int32
	var u, c int32
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn20793(m, l1, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = d
		goto a
	}
	f = l0 + 4
	m.StepsLeft = a - 1
	l = Fn20813(m, l1, 25207824, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = d
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if e|256 != 768 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 768 {
		goto c
	}
	g = 118
d:
	if uint32(o) < uint32(g) {
		c = d
		goto a
	}
	if e == 512 {
		goto e
	}
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if p&1 != 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn20793(m, l1, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn20800(m, l1, s, l0+160)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = t
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	g = 148
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+132)) = 0
	goto f
}
func Fn20924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, e, j, k, l, g, n, h, o, i, p, q, b int32
	f = 0
	d = 6
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(e == f)|base.B2i32(l1 == f) != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if j == 0 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+88))
	m.StepsLeft = c - 1
	g = Fn20735(m, l1, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g == 0 {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if h == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	i = h + o<<4
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch p - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		b = d
	}
a:
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c
	return 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn20928(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, c, n, d, i, e, j, f, k, o, l, p, g int32
	h = 0
	c = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c&248)>>3))+uint32(_consts[166]))))
	if int32(uint32(n)>>(uint(c&7)%32))&1 == h {
		g = h
		goto a
	}
	d = 0
	i = c
	e = l0 + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 65535
	if 6551 < uint32(d&j) {
		g = j
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	k = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[167]))))
	l = o + d*10
	p = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(f&248)>>3))+uint32(_consts[166]))))
	if int32(uint32(p)>>(uint(f&7)%32))&k != 0 {
		d = l
		i = f
		e = e + k
		goto b
	}
	g = l
a:
	m.StepsLeft = a
	return g & 65535
}
func Fn21080(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ab, au, g, s, L, l, av, n, ac, aw, N, O, P, c, ad, t int32
	var u, o, v, ae, Q, ax, w, af, x, h, e, p, R, S, ag, y int32
	var z, ah, A, B, C, ai, aj, T, ak, d, i, ay, al, j, D, am int32
	var U, az, E, an, F, k, f, q, V, W, ao, G, H, ap, I, J int32
	var K, aq, ar, X, as, r, at, Y, Z, aa int32
	ab = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(s) <= uint32(L) {
		P = L
		goto f
	}
	l = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch av {
	case 0, 9, 10, 12, 13, 32:
		N = l
		goto b
	default:
		P = l
	case 37:
		goto l
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	t = g + 12
	u = 10
	o = 0
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(v) {
		d = o
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch ae - 43 {
	case 0, 2:
		goto m
	default:
		w = v
		af = 1
	}
n:
	x = base.I32_div_u_s(int32(2147483647), u)
	if uint32(c) <= uint32(w) {
		goto o
	}
	h = w
	e = o
	p = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch R {
	case 0, 9, 10, 12, 13, 32:
		A = h
		B = e
		C = p
		goto d
	default:
	}
	if base.I32_extend8_s(R) < 0 {
		A = h
		B = e
		C = p
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[168]))))
	if uint32(u) <= uint32(S) {
		A = h
		B = e
		C = p
		goto d
	}
	ag = 1
	if x < e {
		y = ag
		z = e
		goto g
	}
	if e == x {
		goto q
	}
r:
	y = p
	z = u*e + S
g:
	ah = h + 1
	if ah != c {
		h = ah
		e = z
		p = y
		goto p
	}
	A = c
	B = z
	C = y
d:
	if C&255 != 0 {
		goto s
	}
	ai = B
t:
	aj = A
	T = ai
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if af != 0 {
		goto v
	}
	ak = 0 - T
w:
	d = ak
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad == i {
		aa = ab
		goto h
	}
	if uint32(c) <= uint32(i) {
		Y = i
		Z = d
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ay != 35 {
		Y = i
		Z = d
		goto i
	}
	al = i + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	j = 0
	if uint32(d-37) < 4294967261 {
		r = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(D) {
		r = j
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch am - 43 {
	case 0, 2:
		goto x
	default:
		E = D
		an = 1
	}
y:
	F = base.I32_div_u_s(int32(2147483647), d)
	if uint32(c) <= uint32(E) {
		goto z
	}
	k = E
	f = j
	q = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch V {
	case 0, 9, 10, 12, 13, 32:
		I = k
		J = f
		K = q
		goto e
	default:
	}
	if base.I32_extend8_s(V) < 0 {
		I = k
		J = f
		K = q
		goto e
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[168]))))
	if uint32(d) <= uint32(W) {
		I = k
		J = f
		K = q
		goto e
	}
	ao = 1
	if F < f {
		G = ao
		H = f
		goto j
	}
	if f == F {
		goto B
	}
C:
	G = q
	H = d*f + W
j:
	ap = k + 1
	if ap != c {
		k = ap
		f = H
		q = G
		goto A
	}
	I = c
	J = H
	K = G
e:
	if K&255 != 0 {
		goto D
	}
	aq = J
E:
	ar = I
	X = aq
F:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if an != 0 {
		goto G
	}
	as = 0 - X
H:
	r = as
a:
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if al == at {
		aa = ab
		goto h
	}
	Y = at
	Z = r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	aa = Z
h:
	m.G0 = g + 16
	m.StepsLeft = b
	return aa
I:
	P = O
	goto f
b:
	O = N + 1
	if uint32(O) < uint32(s) {
		l = O
		goto k
	}
	goto I
l:
	n = l + 1
	ac = 37
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ac - 10 {
	case 0, 3:
		goto K
	default:
	}
	if s != n {
		goto L
	}
	N = s
	goto b
K:
	N = n - 1
	goto b
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	n = n + 1
	ac = aw
	goto J
m:
	Q = v + 1
	if Q == c {
		d = o
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch ax - 43 {
	case 0, 2:
		d = o
		goto c
	default:
		w = Q
		af = base.B2i32(ae != 45)
		goto n
	}
o:
	aj = w
	T = 0
	goto u
q:
	if u*x^2147483647 < S {
		y = ag
		z = x
		goto g
	}
	goto r
s:
	ai = 2147483647
	goto t
v:
	ak = T
	goto w
x:
	U = D + 1
	if U == c {
		r = j
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch az - 43 {
	case 0, 2:
		r = j
		goto a
	default:
		E = U
		an = base.B2i32(am != 45)
		goto y
	}
z:
	ar = E
	X = 0
	goto F
B:
	if d*F^2147483647 < W {
		G = ao
		H = F
		goto j
	}
	goto C
D:
	aq = 2147483647
	goto E
G:
	as = X
	goto H
}
func Fn21300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, j, k, l, n, o, p, q, r, s, t, f, g, u int32
	var v, h, w, x, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(v)+20))
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
d:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch j {
	case 0:
	case 1:
		goto f
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn21362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, g, h, i, j, k, f, l, n, o, p, d int32
	e = 6
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(b+5) {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(h)
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
		j = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(k)
		f = b + 8
		if uint32(l2) < uint32(f) {
			d = e
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
			*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(l)
			n = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
			*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(n)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
			p = 1
			*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
			*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(o)
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			d = 0
		}
	}
	return d
}
func Fn21404(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, e, b, l, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	d = c + 10
	k = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d) <= uint32(k) {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		b = 8
		l = e<<(uint(b)%32) | int32(uint32(e)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(l)
		f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_extend16_s(f<<(uint(b)%32) | int32(uint32(f)>>(uint(b)%32)))
		g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = base.I32_extend16_s(g<<(uint(b)%32) | int32(uint32(g)>>(uint(b)%32)))
		h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = base.I32_extend16_s(h<<(uint(b)%32) | int32(uint32(h)>>(uint(b)%32)))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = base.I32_extend16_s(i<<(uint(b)%32) | int32(uint32(i)>>(uint(b)%32)))
		j = 0
	} else {
		j = 20
	}
	return j
}
func Fn21566(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, l, g, n, o, h, p, q, i, j, r, s int32
	var k int64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 + 20
	if base.B2i32(f == e)|base.B2i32(c == e) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if l&1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, d, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
d:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, d, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn21652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, p, q, r, s, c, J, K, L, N, g, O, t, u, h int32
	var i, v, j, w, x, y, z, e, A, B, k, C, D, E, l, F int32
	var G, n, H, I, o int32
	f = 0
	if l2 == f {
		o = f
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d == 0 {
		o = f
		goto a
	}
	p = 31
	q = l2 >> (uint(p) % 32)
	r = l2 ^ q - q
	s = d >> (uint(p) % 32)
	c = d ^ s - s
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	if J <= c {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = N
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = int32(uint32(r) >> 16)
	u = r & 65535
	h = g
	i = O
	v = c
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	x = 65535
	y = w & x
	z = y * u
	e = 16
	A = int32(uint32(w) >> (uint(e) % 32))
	B = A * u
	k = B + y*t + int32(uint32(z)>>(uint(e)%32))
	C = z&x + j + k<<(uint(e)%32)
	*(*int32)(unsafe.Add(b, uint32(h))) = C
	D = A * t
	if uint32(k) < uint32(B) {
		goto e
	}
	E = D
f:
	l = int32(uint32(k)>>(uint(e)%32)) + E + base.B2i32(uint32(C) < uint32(j))
	F = 4
	G = v - 1
	if G != 0 {
		h = h + F
		i = i + F
		v = G
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g+c<<2))) = l
	n = 0
	H = c + base.B2i32(l != n)
	if l2^d < n {
		goto g
	}
	I = H
h:
	o = I
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = o
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	K = Fn21644(m, l0, c+1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		g = K
		goto c
	}
	m.StepsLeft = a
	return
e:
	E = D + 65536
	goto f
g:
	I = n - H
	goto h
}
func Fn21667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	w := m.M
	var g, h, c, d, i, e, j, k, l, n, b, o, p, f, q, r int32
	var s, t, u, v int32
	g = int32(uint32(l3) >> 16)
	h = l3 & 65535
	c = l0
	d = l1
	i = l2
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = *(*int32)(unsafe.Add(w, uint32(d)))
		k = 65535
		l = j & k
		n = l * h
		b = 16
		o = int32(uint32(j) >> (uint(b) % 32))
		p = o * h
		f = p + l*g + int32(uint32(n)>>(uint(b)%32))
		q = n&k + e + f<<(uint(b)%32)
		*(*int32)(unsafe.Add(w, uint32(c))) = q
		r = o * g
		if uint32(f) < uint32(p) {
			s = r + 65536
		} else {
			s = r
		}
		t = int32(uint32(f)>>(uint(b)%32)) + s + base.B2i32(uint32(q) < uint32(e))
		u = 4
		v = i - 1
		if v != 0 {
			c = c + u
			d = d + u
			i = v
			e = t
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return t
}
func Fn21780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, c, f, g, k, h, i, d, l, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e - 1
	if e == 0 {
		c = l0 + 4
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
			if f == 0 {
				c = c + 4
				continue
			}
			break
			break
		}
	} else {
	}
	g = l0 + l1<<2
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h + (1 - k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if uint32(i) < uint32(h) {
		d = l0 + 4
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			j = l + 1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j == 0 {
				d = d + 4
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn21797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var c, i, a, g, j, w, x, k, y, d, f, l, n, z, A, o int32
	var e, p, h, q, r, s, t, u, v int32
	c = l0 - l1
	i = c + 1
	if i < l1 {
		goto c
	}
	a = l1
d:
	if l1 < c {
		goto e
	}
	if c*3 <= a {
		d = c
		goto b
	}
	k = 1
	y = base.I32_div_s(c-k, int32(2))
	d = y + k
b:
	f = a + 1
	if 16 <= f {
		goto f
	}
	o = f
g:
	e = o
a:
	p = 1
	h = e >> (uint(p) % 32)
	if h < d {
		goto h
	}
	q = h
i:
	if h < a {
		goto j
	}
	r = 0
k:
	s = 4
	t = a + e<<(uint(p)%32) + r + s
	u = d + d<<1 + s
	if u < t {
		goto l
	}
	v = u
m:
	m.StepsLeft = b
	return d + v
c:
	a = i
	goto d
e:
	g = 1
	j = c - g
	w = base.I32_div_s(j, a)
	x = base.I32_div_s(j, w+g)
	d = x + g
	goto b
f:
	if uint32(f) <= 60 {
		goto n
	}
	if uint32(f) <= 120 {
		goto o
	}
	if uint32(f) <= 598 {
		goto p
	}
	l = 1
	n = int32(uint32(a+2) >> (uint(l) % 32))
	m.StepsLeft = b - 1
	z = Fn21763(m, n, 0)
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn21764(m, n, z)
	b = m.StepsLeft
	o = A << (uint(l) % 32)
	goto g
n:
	e = (a + 2) & 126
	goto a
o:
	e = (a + 4) & 252
	goto a
p:
	e = (a + 8) & 2040
	goto a
h:
	q = e
	goto i
j:
	r = q
	goto k
l:
	v = t
	goto m
}
func Fn21863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, i, j, c, d, k, b, l, h, n, e, f int32
	if 0 < l2 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(g^2147483647) < uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = j - c
	if l2 <= d {
		b = l2
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(k)
	if 0 < d {
		b = d
		goto a
	}
	e = d
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + f
	goto d
e:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2147483647
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = l + c
	if l1 == h {
		e = b
		f = c
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = b
	f = n
	goto b
f:
	base.MemoryCopy(m, h, l1, b)
	goto g
}
func Fn21900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, j, k, l, n, o, p, q, f, g, r, s, t, u int32
	var h, v, w, x, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		d = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, g, q, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if h != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = t
	m.StepsLeft = b - 1
	w = Fn21894(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w ^ 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn23302(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, d, n, o, e, f, p, b, g, h, i, j, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, k, D, E, F int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto a
	}
	m.StepsLeft = c - 1
	d = Fn22758(m, 0, 8621264, l1, 14297, l0, l2)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto a
	}
	e = 0
	if d == e {
		b = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		b = e
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn22744(m, f)
	a = m.M
	c = m.StepsLeft
	b = p + f
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g <= 75 {
		goto d
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	j = Fn22735(m, h, h, b+g, i-g, l2)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < r) {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		t = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
		u = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(u)
		v = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(w)
		x = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(x)
		y = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(y)
		z = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(z)
		A = *(*int32)(unsafe.Add(a, uint32(b)+64))
		*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(A)
		B = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(B)
		C = *(*int32)(unsafe.Add(a, uint32(b)+48))
		*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + i
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + s
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(k)
		D = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(D)
		E = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(E)
		F = int32(uint32(k)>>3) - 65
		*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(F)
	}
a:
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	m.StepsLeft = c
	return
}
func Fn21937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	p := m.M
	var g, d, e, h, b, c, i, j, k, l, f, n, o int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	o = 0
e:
	m.StepsLeft = a
	return o
a:
	if l1 != 0 {
		goto f
	}
	g = 0
g:
	m.StepsLeft = a
	return g
f:
	g = -1
	goto g
b:
	m.StepsLeft = a
	return 1
c:
	d = l0
	e = l1
	h = l2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(p, uint32(e))))
	c = int32(*(*uint8)(unsafe.Add(p, uint32(d))))
	if c == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	if uint32((c-65)&255) < 26 {
		goto k
	}
	j = c
l:
	if uint32((b-65)&255) < 26 {
		goto m
	}
	k = b
n:
	l = j - k&255
	if l != 0 {
		o = l
		goto e
	}
	f = 1
	n = h - f
	if n != 0 {
		d = d + f
		e = e + f
		h = n
		goto h
	}
	goto d
i:
	if b != 0 {
		goto o
	}
	i = 0
p:
	m.StepsLeft = a
	return i
o:
	i = -1
	goto p
j:
	m.StepsLeft = a
	return 1
k:
	j = c | 32
	goto l
m:
	k = b | 32
	goto n
}
func Fn21967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, d, h int32
	if l1 <= 80 {
		return l1 - 16
	}
	if uint32(l1) <= 107 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return e | l1<<8 - 20736
	}
	if uint32(l1) <= 125 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return f | (l1<<16 | g<<8) - 7077888
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 126 {
		return c<<8 | d<<16 | b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	return h | (c<<16 | d<<24 | b<<8)
}
func Fn22035(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, j, g, h, k, i, l, a int32
	b = 0
	d = int32(*(*int8)(unsafe.Add(c, uint32(l0))))
	if uint32((d-48)&255) <= 9 {
		goto b
	}
	h = d - 65
	if 25 < uint32(h) {
		a = b
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	i = k - 65
	if 25 < uint32(i) {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if l != 0 {
		a = b
		goto a
	}
	a = h*26 + i + 1001
a:
	return a
b:
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((e-58)&255) < 246 {
		a = b
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if uint32((f-58)&255) < 246 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if j != 0 {
		a = b
		goto a
	}
	g = 10
	return (d*g+e)*g + f - 5327
}
func Fn22059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, e, k, l, n, o, p, q, r, s, t int32
	var f int64
	_, _, _ = n, q, s
	g = m.G0
	c = g - 144
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < h {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(c))) = f
	d = c + 80
	m.StepsLeft = a - 1
	Fn23020(m, d, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 25677624
	e = c + 8
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, e, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23044(m, e, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23018(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23018(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 16
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn22075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, e, l, n, o, f, p, g, h, q, r, s, t int32
	var u, i int32
	_ = q
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = c + 24
	m.StepsLeft = b - 1
	e = Fn22133(m, k, l1, d, c+20)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
b:
	if d == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn23011(m, l2, 0, c+16, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
e:
	i = 1
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if n&1 != 0 {
		goto f
	}
g:
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if g < f {
		goto h
	}
	h = g >> 5
i:
	m.StepsLeft = b - 1
	q = Fn23015(m, l2, f, h, d, 0, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(o)
	goto g
h:
	h = p
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn22327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, n, g, o, h, d, p, e, i, q, j, r, s, k int32
	var t, u, v, w int32
	_ = u
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 0 {
		goto a
	}
	c = l0 + 8
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if f&1 != 0 {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if g&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = base.I32_extend16_s(f)
	if h < 0 {
		goto d
	}
	d = h >> 5
e:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = base.I32_extend16_s(g)
	if e < 0 {
		goto f
	}
	i = e >> 5
g:
	if d != i {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if e&2 != 0 {
		goto h
	}
	j = q
i:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	if s&2 != 0 {
		goto j
	}
	k = r
k:
	m.StepsLeft = a - 1
	t = Fn26270(m, k, j, d<<1)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(t == 0) == 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	u = Fn23024(m, l3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a
	return l3
a:
	m.StepsLeft = a - 1
	Fn23001(m, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a
	return l3
c:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if n&1 != 0 {
		goto l
	}
	goto a
d:
	d = o
	goto e
f:
	i = p
	goto g
h:
	j = l1 + 6
	goto i
j:
	k = l0 + 14
	goto k
b:
	m.StepsLeft = a
	return 0
}
func Fn22379(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, d, b, i, j, k, g, l, n, o, p, q, r, s, t int32
	var f int32
	e = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	m.StepsLeft = c - 1
	b = Fn21879(m, 144)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25697528
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25677624
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 25438632
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	g = d + 12
	m.StepsLeft = c - 1
	l = Fn23368(m, b+116, 14262, 0, g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	Fn22333(m, o, l, g)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = e
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	f = b
	goto b
}
func Fn22513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, l, n, o, p, e, f, g, h, q, r, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	d = k - l1
	if d <= 64511 {
		goto a
	}
	e = int32(uint32(d) >> 16)
	if uint32(d) <= 67043327 {
		goto b
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(e)
	f = c + 14
	g = 3
	h = 65535
c:
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(h)
	m.StepsLeft = a - 1
	q = Fn22507(m, l0, c+10, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	i = q
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+60))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = o
		goto e
	}
d:
	m.StepsLeft = a
	return 0
b:
	f = c + 12
	g = 2
	h = e | -1024
	goto c
}
func Fn22546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	_ = i
	if l0 == 28 {
		*(*int32)(unsafe.Add(a, _consts[169])) = l1
		m.StepsLeft = b
		return
	}
	if uint32(l0) <= 28 {
		c = 75676956
		d = *(*int32)(unsafe.Add(a, _consts[170]))
		if d != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[170]))
			if e != 0 {
			} else {
				f = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
				if f == 0 {
					m.StepsLeft = b - 1
					Fn22546(m, 28, 14842)
					a = m.M
					b = m.StepsLeft
					g = 1
					*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(g)
				} else {
				}
				h = *(*int32)(unsafe.Add(a, _consts[170]))
				if h != 0 {
				} else {
					i = 75676948
					j = *(*int32)(unsafe.Add(a, _consts[172]))
					*(*int32)(unsafe.Add(a, _consts[172])) = c
					*(*int32)(unsafe.Add(a, _consts[173])) = j
					*(*int32)(unsafe.Add(a, _consts[170])) = c
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[174]))) = l1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn22685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, f, k, g, l, n, o, p, q, e int32
	var r, s int64
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < i {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+528)) = r
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1)+520)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l1 + 520
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(k)
	g = 260
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	o = Fn22548(m, n, l1+g, c+12, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	e = l1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 536
	e = d
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn22693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c int32
	var g, h, i, j, k, l int64
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		g = *(*int64)(unsafe.Add(a, uint32(b)))
		h = *(*int64)(unsafe.Add(a, uint32(b)+8))
		i = *(*int64)(unsafe.Add(a, uint32(b)+16))
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		k = *(*int64)(unsafe.Add(a, uint32(b)+32))
		l = *(*int64)(unsafe.Add(a, uint32(b)+40))
		f = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(f)
		*(*int64)(unsafe.Add(a, uint32(l1)+300)) = l
		*(*int64)(unsafe.Add(a, uint32(l1)+292)) = k
		*(*int64)(unsafe.Add(a, uint32(l1)+284)) = j
		*(*int64)(unsafe.Add(a, uint32(l1)+276)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+268)) = h
		*(*int64)(unsafe.Add(a, uint32(l1)+260)) = g
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l1 + 260
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 308
	return 0
}
func Fn22869(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_ = h
	if l0 != 0 {
		b = l0
	} else {
		b = 75676956
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if d != 0 {
		} else {
			e = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
			if e == 0 {
				*(*int32)(unsafe.Add(a, _consts[169])) = 14842
				f = 1
				*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(f)
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if g != 0 {
			} else {
				h = 75676948
				i = *(*int32)(unsafe.Add(a, _consts[172]))
				*(*int32)(unsafe.Add(a, _consts[172])) = b
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
			}
		}
	}
	return
}
func Fn22922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, k, i, b, s, l, f, n, o, j, t, g, h, p, c, u int32
	var q, r int32
	_ = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k <= l1 {
		goto b
	}
	q = k
c:
	r = base.B2i32(l2 < q)
d:
	m.StepsLeft = d
	return r
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = i - 1
	if i < 2 {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+i<<2-8)))
	if s <= l1 {
		c = b
		goto a
	}
	l = int32(uint32(b) >> 1)
	if l == 0 {
		c = b
		goto a
	}
	f = l
	n = 0
	o = b
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	t = base.B2i32(l1 < j)
	if l1 < j {
		goto f
	}
	g = f
g:
	if l1 < j {
		goto h
	}
	h = o
i:
	p = int32(uint32(g+h) >> 1)
	if g != p {
		f = p
		n = g
		o = h
		goto e
	}
	c = h
a:
	if c&1 != 0 {
		r = 0
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	q = u
	goto c
f:
	g = n
	goto g
h:
	h = f
	goto i
}
func Fn22972(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, k, l, n, g, d, h, o, p, q, i, e, r, s, j int32
	c = -564
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[175])))
	if f != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[175]))) = 0
	g = c + 12
	if g != 0 {
		c = g
		goto c
	}
	d = -304
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[176])))
	if h != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[176]))) = 0
	i = d + 4
	if i != 0 {
		d = i
		goto f
	}
	e = -108
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[177])))
	m.StepsLeft = a - 1
	Fn21881(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[177]))) = 0
	j = e + 4
	if j != 0 {
		e = j
		goto h
	}
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a - 1
	k = Fn22904(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	o = Fn22904(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, d, a, p, g, c, q, e, h, r, f, i, j, k, l, n int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if d < 0 {
		goto d
	}
	a = d >> 5
e:
	p = *(*int32)(unsafe.Add(b, uint32(l3)))
	if p <= 0 {
		goto f
	}
g:
	return a
d:
	a = o
	goto e
f:
	g = 0
	if d&1|base.B2i32(l2 < g) == g {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	return a
j:
	if base.B2i32(l2 < a)|base.B2i32(a <= 0) != 0 {
		f = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d&2 != 0 {
		goto k
	}
	e = q
l:
	if e == c {
		f = c
		goto b
	}
	if a <= 0 {
		goto c
	}
	h = a << 1
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c, e, h)
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = r
b:
	i = 0
	if base.B2i32(l3 == i)|base.B2i32(a < i) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < j {
		goto a
	}
	if a < l2 {
		goto m
	}
	if l2 == a {
		goto n
	}
	l = 15
o:
	n = l
p:
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
a:
	goto g
h:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c|base.B2i32(l2 == 0) != 0 {
		goto j
	}
	goto i
k:
	e = l0 + 6
	goto l
m:
	k = 0
	*(*uint16)(unsafe.Add(b, uint32(f+a<<1))) = uint16(k)
	if j == -124 {
		n = k
		goto p
	}
	goto a
n:
	l = -124
	goto o
}
func Fn23135(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, n, o, p, q, r, c, s, g, h, t, d, i int32
	var u, j, v, w, x int32
	_ = q
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	if base.B2i32(d == i)|base.B2i32(d == l0+20) == i {
		goto i
	}
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v != 19700503 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w != 19641227 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	f = 75678080
	k = *(*int32)(unsafe.Add(a, _consts[178]))
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[178]))
	if l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if n == 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	if p != 0 {
		goto b
	}
	q = 75676948
	r = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	*(*int32)(unsafe.Add(a, _consts[179])) = r
	*(*int32)(unsafe.Add(a, _consts[178])) = f
b:
	c = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s - 1
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		c = g
		goto l
	}
	goto f
j:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(o)
	goto k
g:
	m.StepsLeft = b - 1
	Fn21881(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto h
	}
d:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn21881(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn23158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, e, l, n int32
	f = m.G0
	c = f - 144
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < g {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	d = c + 32
	base.MemoryFill(m, d, int32(0), int32(112))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if h != 0 {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 25695496
	m.StepsLeft = a - 1
	Fn23157(m, e, c+12, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn23135(m, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	goto b
d:
	m.StepsLeft = a - 1
	i = Fn23154(m, l0, l1, d, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto f
	}
	e = i
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn23254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, i, Q, R, j, S, T, w, U, c, f, k, V, x, r int32
	var s, y, W, z, A, B, C, D, E, F, d, e, G, X, H, Y int32
	var I, Z, J, aa, l, ab, ac, ad, ae, K, af, n, ag, L, g, ah int32
	var h, o, ai, t, u, N, p, O, aj, q int32
	v = 0
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	j = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, i+12, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j == 0 {
		q = v
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < T {
		q = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w < 0 {
		goto f
	}
	c = w
g:
	f = l0 + 4
	m.StepsLeft = b - 1
	k = Fn23022(m, f, c+1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	if c <= 0 {
		goto c
	}
	x = c & 7
	if x == 0 {
		goto i
	}
	r = j
	s = k
	y = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(W)
	z = s + 2
	A = 1
	B = r + A
	C = y - A
	if C != 0 {
		r = B
		s = z
		y = C
		goto j
	}
	D = B
	E = z
	F = c & -8
k:
	if uint32(c) < 8 {
		goto c
	}
	d = D
	e = E
	G = F + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(X)
	H = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+H))) = uint16(Y)
	I = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint16)(unsafe.Add(a, uint32(e+I))) = uint16(Z)
	J = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+J))) = uint16(aa)
	l = 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(ae)
	K = G - l
	if l < K {
		d = d + l
		e = e + 16
		G = K
		goto l
	}
c:
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(k+c<<1))) = uint16(af)
	if c < -1 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if n&16 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = n & 2
	if L != 0 {
		goto m
	}
	g = ag
n:
	if c == -1 {
		goto o
	}
	if c < g {
		goto p
	}
	N = g
q:
	p = N
r:
	if p <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	O = n | -32
t:
	aj = O & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aj)
d:
	q = f
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	U = Fn26283(m, j)
	a = m.M
	b = m.StepsLeft
	c = U
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	q = 0
	goto a
i:
	D = j
	E = k
	F = c
	goto k
m:
	g = 29
	goto n
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L != 0 {
		goto u
	}
	h = ah
v:
	if g <= 0 {
		u = h
		goto e
	}
	o = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		u = o
		goto e
	}
	t = o + 2
	if uint32(t) < uint32(h+g<<1) {
		o = t
		goto w
	}
	u = t
e:
	p = (u - h) >> 1
	goto r
u:
	h = l0 + 10
	goto v
p:
	N = c
	goto q
s:
	O = n&31 | p<<5
	goto t
}
func Fn23297(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, k, e, d, l, i, n, o, j, p, q, c int32
	var f, r, s int64
	g = -1
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 < f {
		d = g
		goto b
	}
	r = int64(*(*int32)(unsafe.Add(a, uint32(l0)+28)))
	if f+r <= l1 {
		d = g
		goto b
	}
	h = base.I32_wrap_i64(l1 - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(k+h<<1))))
	if e&63488 != 55296 {
		c = e
		goto a
	}
	d = e
b:
	m.StepsLeft = b - 1
	Fn23294(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 < s {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n <= i {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(o+i<<1))))
	if j&63488 != 55296 {
		c = j
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn23296(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
}
func Fn23434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, d, j, k int32
	var e int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+453)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+296)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+240)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57551660
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	base.MemoryFill(m, l0+4, int32(0), int32(220))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = d
	if d == 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn23428(m, l0, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
}
func Fn23443(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var e, f, g int32
	var c, d, b float64
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto c
	}
d:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
c:
	c = float64(1.838821689216e+17)
	if base.F64_gt(l1, c) != 0 {
		goto e
	}
	d = float64(-1.84303902528e+17)
	if base.F64_lt(l1, d) != 0 {
		goto f
	}
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) == 0 {
		b = l1
		goto b
	}
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777217
	base.MemoryFill(m, l0+8, int32(0), int32(216))
	goto d
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if f != 0 {
		b = c
		goto b
	}
	goto a
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if g != 0 {
		b = d
		goto b
	}
	goto a
	goto a
}
func Fn23457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h == 0 {
		goto c
	}
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if s == 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = y
a:
	m.StepsLeft = b
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < l {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if n == 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(p)
i:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(q)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if o != 0 {
		goto i
	}
	goto h
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < w {
		c = f
		goto a
	}
	x = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(x)
	goto f
}
func Fn23517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, p, q, r, e, c, s, t, u, v, w int32
	var x, y, f, g, z, A, B, h, i int32
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j <= 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b
	return i
e:
	d = 75678176
	k = *(*int32)(unsafe.Add(a, _consts[180]))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if n == 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[180]))
	if p != 0 {
		goto a
	}
	q = 75676948
	r = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[181])) = r
	*(*int32)(unsafe.Add(a, _consts[180])) = d
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		g = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[182])) = 16725
	*(*int32)(unsafe.Add(a, _consts[183])) = 15181
	m.StepsLeft = b - 1
	c = Fn21879(m, 8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c != 0 {
		goto i
	}
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	h = f
j:
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(o)
	goto h
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	A = Fn22783(m, z, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		h = A
		goto j
	}
b:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 57555760
	m.StepsLeft = b - 1
	t = Fn22775(m, 15182, 14309, 0, 32, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= 0 {
		g = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn23518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, e, c, p, q, r, s, t int32
	var u, v, f, w, x int32
	_ = n
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	d = 75678176
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[180]))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if j == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	if l != 0 {
		goto a
	}
	n = 75676948
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[181])) = o
	*(*int32)(unsafe.Add(a, _consts[180])) = d
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[182])) = 16725
	*(*int32)(unsafe.Add(a, _consts[183])) = 15181
	m.StepsLeft = b - 1
	c = Fn21879(m, 8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
j:
	goto f
g:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(k)
	goto h
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn22789(m, w, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto j
	}
b:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 57555760
	m.StepsLeft = b - 1
	q = Fn22775(m, 15182, 14309, 0, 32, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s <= 0 {
		f = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn23671(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c float64
	var d, j, k, f, g, h, i, l int32
	e = float64(0)
	m.StepsLeft = a - 1
	d = Fn23669(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < k {
		c = e
		goto a
	}
	switch l1 {
	case 0:
		f = 4
		g = d
		goto b
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 16
	m.StepsLeft = a
	return float64(0)
c:
	m.StepsLeft = a
	return float64(0)
a:
	m.StepsLeft = a
	return c
b:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if 10 <= uint32(h) {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d+f)))
	if i < 2 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[184])))
	c = base.F64_div(base.F64_convert_i32_u(i), base.F64_convert_i32_s(l))
	goto a
d:
	f = 12
	g = d + 8
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 3
	m.StepsLeft = a
	return float64(0)
}
func Fn23694(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var d, u, v, w, x int32
	_, _, _, _, _ = i, k, n, p, r
	m.StepsLeft = a - 1
	Fn23696(m, l0+3560)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+3556))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	i = Fn23697(m, l0+1436)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1172)) = 57579696
	m.StepsLeft = a - 1
	k = Fn23018(m, l0+1368)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn23018(m, l0+1304)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn23018(m, l0+1240)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23018(m, l0+1176)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24234(m, l0+752)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+744))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn23696(m, l0+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+4))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o, p, q int32
	var e int64
	m.StepsLeft = a - 1
	f = Fn25374(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn21979(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn23433(m, l0, f, h, l6)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+644)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(c)+640)) = 1582
	e = -4420782155791597568
	*(*int64)(unsafe.Add(b, uint32(c)+632)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(b, uint32(c)+616)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 57565348
	m.StepsLeft = a - 1
	Fn23453(m, c, 0, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, c, 2, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, c, 5, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, c, 11, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, c, 12, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn24251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, q, r, j, c, d, e, k, s, f, l, g, n, h, o, t int32
	var p int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(b, uint32(i+l1<<3)))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(r)))
	c = l1
	d = l3
	e = q
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		k = e >> 31
		s = int32(*(*uint8)(unsafe.Add(b, uint32(j+(e^k-k)+l2+1))))
		f = i + 8 + c<<3
		l = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(f)))
			n = 1
			h = l + n
			o = g >> 31
			t = int32(*(*uint8)(unsafe.Add(b, uint32(j+(g^o-o)+l2+n))))
			if s == t {
				f = f + 8
				l = h
				continue
			}
			break
			break
		}
		p = 1
		if p < d {
			c = h
			d = d - p
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return h
}
func Fn24288(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, k, e, l, n, o, p, f, j, q, r, s int32
	var t, u, v, w, x, y int32
	_, _, _ = q, s, u
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57578696
	g = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c < g {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = 57581624
	m.StepsLeft = a - 1
	q = Fn24176(m, l0+1112)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn24176(m, l0+952)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23018(m, l0+828)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if w != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return l0
c:
	h = g
	d = c
	i = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(k+d)))
	if e != 0 {
		goto g
	}
	f = h
h:
	j = i + 1
	if j < f {
		h = f
		d = d + 8
		i = j
		goto f
	}
	goto d
g:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+120))
		f = p
		goto h
	}
a:
	m.StepsLeft = a
	return 0
e:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn21881(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24631(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, i, j, k, g, l, n, o, h, p, q, r, s int32
	var t, u, v int32
	_, _ = s, u
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57586356
	c = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if c != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if g != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if h != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	s = Fn23018(m, l0+76)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23018(m, l0+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	e = c - 4
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn23071(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
h:
	d = f<<6 + c + -64
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn23018(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != i {
		d = d + -64
		goto j
	}
	goto i
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	l = Fn22904(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	p = Fn22904(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, f, g, h, n, i, o, j, p, q, r, s, e int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l5)))
	if d < l {
		e = d
		goto a
	}
	if l2 != 0 {
		goto b
	}
	f = 1
c:
	g = 0
	if l3|base.B2i32(l4 == g) != 0 {
		goto d
	}
	h = g
e:
	if h == 0 {
		goto f
	}
	if l2 < 0 {
		goto g
	}
	i = l2
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	if l4 < 0 {
		goto i
	}
	j = l4
j:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+52))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+8, c, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto k
	}
	e = r
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	f = l1
	goto c
d:
	h = f
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	e = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	i = n
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn26283(m, l3)
	b = m.M
	a = m.StepsLeft
	j = o
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn25129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, c, j, f, k, l, n, o, g, p, q, r, s int32
	var t, u, v, w int32
	h = m.G0
	d = h - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn21879(m, 88)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn24703(m, e, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57602056
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	q = Fn25122(m, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	t = Fn25122(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn25123(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
}
func Fn25169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, d, i, j, e, c, f, l, k, n, o, p, q int32
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(l2 <= h) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < g {
		goto b
	}
	e = l1
	c = l2
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = f + l
	if k == e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= n-f {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l0, e, c, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	d = g - l2
	i = 0
	if i < d {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if 0 <= d {
		goto a
	}
	e = l1 + g
	c = 0 - d
	goto c
f:
	j = d
	goto g
d:
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, k, e, c)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
}
func Fn25199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, h, c, o, d, p, i, j, e, q, f, r, k, s, t int32
	var l int32
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= g {
		goto c
	}
	l = 0
d:
	m.StepsLeft = b
	return l
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	c = base.I32_extend16_s(h)
	if h&17 != 0 {
		d = 0
		goto a
	}
	if c&2 != 0 {
		d = l1 + 6
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = o
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 0 {
		goto e
	}
	i = c >> 5
f:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	e = base.I32_extend16_s(j)
	if j&17 != 0 {
		f = g
		goto b
	}
	if e&2 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 0 {
		goto h
	}
	k = e >> 5
i:
	m.StepsLeft = b - 1
	s = Fn25200(m, l0, d, i, f, k, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	l = s
	goto d
e:
	i = p
	goto f
g:
	f = l2 + 6
	goto b
h:
	k = r
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn25217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, a, e, d, f, g, h, n, o, i, p, j, k int32
	l = m.G0
	a = l - 32
	m.G0 = a
	if l4 != 0 {
		goto a
	}
	e = 1
b:
	d = 0
	if base.B2i32(e == d)|(base.B2i32(l1 == d)&base.B2i32(l2 != d)|base.B2i32(l4 < d)) == d {
		goto c
	}
	k = 0
d:
	m.G0 = a + 32
	m.StepsLeft = c
	return k
a:
	e = l3
	goto b
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l3 != 0 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	if l3 != 0 {
		goto g
	}
	h = a + 31
h:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 57603696
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	m.StepsLeft = c - 1
	Fn25214(m, l0, l1, l2, a+8, a+4)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	i = 0
	p = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if p <= i {
		goto j
	}
	j = i
k:
	k = j
	goto d
e:
	g = l4
	goto f
g:
	h = l3
	goto h
i:
	m.StepsLeft = c
	return 0
j:
	j = o
	goto k
}
func Fn25253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, k, l, n, o, p, q, r, s, t, u, g, h int32
	var c, v, d int32
	_ = p
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < i {
		goto b
	}
	f = 75679828
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[185]))
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if l == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[185]))
	if o != 0 {
		goto a
	}
	p = 75676948
	q = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	*(*int32)(unsafe.Add(a, _consts[186])) = q
	*(*int32)(unsafe.Add(a, _consts[185])) = f
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if r == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g == 0 {
		d = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = 1
i:
	if h <= c {
		d = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l2+c<<2))) = v
	d = c + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(n)
	goto e
f:
	m.StepsLeft = b - 1
	Fn25250(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	c = 0
	goto i
}
func Fn25309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, f, k, g, h, l, n, o, e, i, p, q, r, s int32
	_, _ = l, r
	j = m.G0
	c = j - 80
	m.G0 = c
	if base.B2i32(l1 < 0)|base.B2i32(l3 <= l1) != 0 {
		goto b
	}
	if l4 == 0 {
		goto c
	}
	o = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+20)) = uint16(o)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 25677624
	e = c + 12
	i = 1
	m.StepsLeft = a - 1
	Fn23772(m, e, l4, i, i, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23773(m, e, l2+l1<<6, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23771(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	d = l2 + l1<<6
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if g < f {
		goto d
	}
	h = g >> 5
e:
	m.StepsLeft = a - 1
	l = Fn23056(m, l0, d, f, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	h = k
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn25319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, f, F, c, u, g, o, h, G, d, i, H, p, I, v int32
	var w, q, J, r, j, K, x, y, L, z, N, s, k, A, O, B int32
	var P, Q, e, R, t, l, C, S, D, T, U int32
	_, _, _ = L, R, T
	n = 0
	E = m.G0
	f = E + -64
	m.G0 = f
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677624
	if l3 <= n {
		goto b
	}
	c = l2
	u = -1
	g = n
	o = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i&17 != 0 {
		p = h
		goto c
	}
	if i&2 != 0 {
		p = l0 + 6
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto g
	}
	v = i >> 5
h:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = base.I32_extend16_s(w)
	if w&17 != 0 {
		r = h
		goto d
	}
	if q&2 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = J
d:
	j = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q < j {
		goto j
	}
	x = q >> 5
k:
	y = 0
	m.StepsLeft = b - 1
	L = Fn23247(m, p+l1<<1, v-l1, r, x, y, d+8, d+4, d+12)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < y {
		goto l
	}
	k = s >> 5
m:
	if z != k {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Q
a:
	m.G0 = d + 16
	R = base.B2i32(g < e)
	if g < e {
		goto p
	}
	t = g
q:
	if g < e {
		goto r
	}
	l = u
s:
	C = o + 1
	if l3 != C {
		c = c - -64
		u = l
		g = t
		o = C
		goto f
	}
	if l < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn23453(m, l4, 2, l*3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	D = l1 + t
t:
	m.StepsLeft = b - 1
	T = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	m.G0 = f - -64
	m.StepsLeft = b
	return D
b:
	D = 0 - l1
	goto t
g:
	v = I
	goto h
i:
	r = c + 6
	goto d
j:
	x = K
	goto k
l:
	k = N
	goto m
n:
	if k == 0 {
		e = j
		goto a
	}
	A = k - 1
	if z != A {
		e = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto u
	}
	B = O
v:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+B))))
	if P != 46 {
		e = j
		goto a
	}
	goto o
u:
	B = c + 6
	goto v
p:
	t = e
	goto q
r:
	l = o
	goto s
e:
	m.StepsLeft = b
	return 0
}
func Fn25353(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, u, g, o, v, p, h, w, x, i, j, y, k, q, b int32
	var r, s, t, f, l, n, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto c
	}
	o = g >> 5
d:
	if uint32(o) <= uint32(e) {
		n = 65535
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto e
	}
	p = v
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+p))))
	if h&64512 == 55296 {
		goto g
	}
h:
	if h&63488 != 55296 {
		n = h
		goto b
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	z = Fn22917(m, l1, n)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = c
	return base.B2i32(z != 0)
c:
	o = u
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < 0 {
		goto k
	}
	j = i >> 5
l:
	if uint32(j) <= uint32(e) {
		f = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&2 != 0 {
		goto m
	}
	k = y
n:
	q = k + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if b&63488 != 55296 {
		f = b
		goto a
	}
	if b&1024 == 0 {
		goto o
	}
	if e <= 0 {
		f = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if t&64512 != 55296 {
		f = b
		goto a
	}
	f = b + t<<10 - 56613888
a:
	l = f
p:
	if l != -1 {
		n = l
		goto b
	}
	m.StepsLeft = c
	return 0
e:
	p = d + 6
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e+1 < w {
		goto j
	}
	goto h
k:
	j = x
	goto l
m:
	k = d + 6
	goto n
o:
	r = e + 1
	if r == j {
		f = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k+r<<1))))
	if s&64512 != 56320 {
		f = b
		goto a
	}
	l = b<<10 + s - 56613888
	goto p
i:
	m.StepsLeft = c
	return 0
}
func Fn25368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, g, q, r, s, t, u, h, v, i, w, j, e, x, f int32
	var k, l, y, n, z, A, o, B, c int32
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	q = *(*int32)(unsafe.Add(a, uint32(p-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s-g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if r != u {
		c = d
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if h&1 != 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if i&1 != 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto c
	}
	e = j >> 5
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.I32_extend16_s(i)
	if f < 0 {
		goto e
	}
	k = f >> 5
f:
	if e != k {
		c = d
		goto a
	}
	l = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f&2 != 0 {
		goto g
	}
	n = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if A&2 != 0 {
		goto i
	}
	o = z
j:
	m.StepsLeft = b - 1
	B = Fn26270(m, o, n, e<<1)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(base.B2i32(B == 0) != 0)
a:
	m.StepsLeft = b
	return c
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	m.StepsLeft = b
	return v & 1
c:
	e = w
	goto d
e:
	k = x
	goto f
g:
	n = l1 + 10
	goto h
i:
	o = l0 + 10
	goto j
}
func Fn25437(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _, _, _, _, _, _, _, _ = g, i, k, n, p, r, t, v, x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57608024
	c = *(*int32)(unsafe.Add(b, uint32(l0)+836))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn23018(m, l0+1032)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn23018(m, l0+968)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn23018(m, l0+904)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn23018(m, l0+840)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn23771(m, l0+764)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23771(m, l0+696)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn23771(m, l0+628)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn21981(m, l0+424)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn21981(m, l0+216)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn21981(m, l0+4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn25531(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, d, a, j, f, g, k, l, h, n int32
	var e int64
	_ = k
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = c - 1
	a = Fn21879(m, 256)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = 57608872
	f = 4
	g = l0 + f
	m.StepsLeft = c - 1
	k = Fn21986(m, a+f, g)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+214)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+228)) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = 57608780
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+252)) = 16624
	*(*uint8)(unsafe.Add(b, uint32(a)+248)) = uint8(h)
	m.StepsLeft = c - 1
	Fn25524(m, a, g, d+12)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, e, l, n, d, f, g, h, o, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn23001(m, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if uint32(k) < 32 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn25559(m, l1, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < n {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if d == 0 {
		goto a
	}
	f = l2 - 16
	if f != 0 {
		goto c
	}
	g = d
d:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	m.StepsLeft = a - 1
	Fn23011(m, l3, 1, c+8, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return l3
b:
	m.StepsLeft = a
	return 0
c:
	if f != 16 {
		goto a
	}
	g = d + 4
	goto d
}
func Fn25582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, f, h, i, d, j, e, k int32
	var l, n, o, p, q int64
	_ = h
	m.StepsLeft = b - 1
	c = Fn21879(m, 88)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 57609692
	f = 4
	m.StepsLeft = b - 1
	h = Fn23012(m, c+f, l0+f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57609800
	l = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = l
	m.StepsLeft = b - 1
	d = Fn21879(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = q
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d))) = 57588900
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	n = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	goto e
}
func Fn25603(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, g, n, h, d, i, j, k int32
	var l, e, c float64
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	d = n + g<<3 - 8
	i = g + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i - 1
	if j <= 0 {
		k = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(d)))
	if h == 2 {
		goto d
	}
	e = base.F64_sub(l, base.F64_convert_i32_s(l2))
e:
	if h != 0 {
		goto f
	}
	c = base.F64_sub(e, base.F64_convert_i32_s(l3))
g:
	if base.F64_lt(c, l1) == 0 {
		goto h
	}
a:
	*(*float64)(unsafe.Add(b, uint32(l5))) = c
	k = 1
c:
	m.StepsLeft = a
	return k
d:
	e = l
	goto e
f:
	c = e
	goto g
h:
	if base.B2i32(l4 != f)&base.F64_eq(l1, c) == 0 {
		d = d - 8
		i = j
		goto b
	}
	goto a
	goto a
}
func Fn25623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, e, c, p, f, q, g, d, h, i int32
	b = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j <= b {
		goto c
	}
	i = 0
d:
	return i
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 57602840 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		d = b
		goto a
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = 0
h:
	i = h
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 0
a:
	h = d
	goto h
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if p != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q != 0 {
		goto i
	}
	g = 8438886
j:
	d = g
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if o != 0 {
		goto k
	}
	e = n + 88
l:
	c = e
	goto b
g:
	c = l0 + 20
	goto b
k:
	e = l0 + 20
	goto l
i:
	g = f
	goto j
}
func Fn25639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, h, p, f, q, i, j, r, s, t, u, e, g, k int32
	var v, l, w, x, n, y, z, A, B, C, D int32
	_ = C
	o = m.G0
	d = o - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	c = d + 16
	h = base.B2i32(l3 == -1)
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto f
	}
	i = -1
	j = base.B2i32(l3 == i)
	if j&base.B2i32(h == 0)|base.B2i32(l3 < i) != 0 {
		goto c
	}
	if j|base.B2i32(h == 0) != 0 {
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+l3<<1))))
	if r != 0 {
		goto c
	}
	e = l3
	g = 8
d:
	if e <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	k = g | -32
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + base.B2i32(h != 0)
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l0 == l {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn26041(m, l0, 57560092, 57606488, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	C = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return
f:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	goto e
g:
	if l3 != -1 {
		e = l3
		g = 8
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn23267(m, f)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = t
	g = u
	goto d
c:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
h:
	k = g&31 | e<<5
	goto i
b:
	m.StepsLeft = b
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)+132))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l0, c, d+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, d, u, n, i, v, w, x, y, z, o, j, p, A, h int32
	var c, B, q, f, C, k, D, l, E, r, s, F, g int32
	e = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	if l4 == e {
		g = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		g = e
		goto a
	}
	if uint32(l1) < 29 {
		goto d
	}
	n = 0
e:
	if n == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn26041(m, l0, 57585032, 57561824, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if i == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+156))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	o = y + l1<<6
	j = o + 4
	p = d + 12
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if h < 0 {
		goto h
	}
	c = h >> 5
i:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B <= 0 {
		goto j
	}
	r = c
k:
	s = r
l:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	g = s
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	n = l0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = e
	goto a
b:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	g = e
	goto a
h:
	c = A
	goto i
j:
	q = 0
	if h&1|base.B2i32(l3 < q) == q {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	s = c
	goto l
o:
	if base.B2i32(l3 < c)|base.B2i32(c <= 0) != 0 {
		l = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if h&2 != 0 {
		goto p
	}
	k = C
q:
	if k == f {
		l = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn23277(m, f, k, c)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	l = D
c:
	m.StepsLeft = b - 1
	E = Fn23281(m, l, l3, c, l4)
	a = m.M
	b = m.StepsLeft
	r = E
	goto k
m:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f|base.B2i32(l3 == 0) != 0 {
		goto o
	}
	goto n
p:
	k = o + 10
	goto q
}
func Fn25684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	e = d + 12
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+96))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 5, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = i
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+280)) = uint8(base.B2i32(n == 20))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+284)) = s
		m.G0 = d + 16
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn25687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, d, s, k, l, t, b, j, u, g, v, n, o, w, x int32
	var y, z, e, h, p, A, q, B, C, D, i int32
	_ = C
	f = 0
	r = m.G0
	d = r - 80
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < s {
		i = f
		goto a
	}
	k = 0
	if l1|base.B2i32(l2 == k) != 0 {
		goto f
	}
	l = k
g:
	if l == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 57602840 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	b = d + 16
	j = int32(uint32(l2) >> 31)
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677624
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if g == 0 {
		goto j
	}
	n = -1
	o = base.B2i32(l2 == n)
	if o&base.B2i32(j == 0)|base.B2i32(l2 < n) != 0 {
		goto b
	}
	if o|base.B2i32(j == 0) != 0 {
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g+l2<<1))))
	if w != 0 {
		goto b
	}
	e = l2
	h = 8
c:
	if e <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	p = h | -32
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + base.B2i32(j != 0)
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	m.StepsLeft = c - 1
	q = Fn25221(m, l0, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if q == 0 {
		goto n
	}
o:
	m.StepsLeft = c - 1
	C = Fn23018(m, b)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	i = q
a:
	m.G0 = d + 80
	m.StepsLeft = c
	return i
f:
	l = l0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	i = f
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	i = f
	goto a
j:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	goto d
k:
	if l2 != -1 {
		e = l2
		h = 8
		goto c
	}
	m.StepsLeft = c - 1
	y = Fn23267(m, g)
	a = m.M
	c = m.StepsLeft
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = y
	h = z
	goto c
b:
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
l:
	p = h&31 | e<<5
	goto m
e:
	m.StepsLeft = c
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto o
}
func Fn25713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, l, g, f, h, n, o, p, i, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != e {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn25712(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if l1 < 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if l <= l1 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = g + l1*12
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	d = int32(uint32(h) >> 31)
a:
	m.StepsLeft = b
	return d
b:
	if e == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != e {
		d = c
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h & 2147483647
	goto f
g:
	if l1 != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = p
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f-8)))
	i = n - o
	goto j
}
func Fn25755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var l, e, b, g, h, d, n, i, f, j, k int32
	if l1 <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = l
	g = l1 + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == e {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if h|e == 0 {
		goto d
	}
	d = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	if base.B2i32(d == e)|base.B2i32(h&64512 != 55296) != 0 {
		f = d
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if n&64512 != 56320 {
		f = d
		goto b
	}
	i = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	f = i
b:
	j = 1
	k = g - j
	if uint32(j) < uint32(k) {
		b = f
		g = k
		goto c
	}
a:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = b
	m.StepsLeft = c
	return
}
func Fn26178(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn26180(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn26315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	d = m.G0
	c = d - 80
	m.G0 = c
	m.StepsLeft = a - 1
	Fn7953(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8798651
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l9
	m.StepsLeft = a - 1
	Fn7956(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = l8
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l7
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l5
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn7956(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7955(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9210(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 80
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn26326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, f, g, l, h, e, n, o, p, q, i, d, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k == 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto e
	}
	h = l2
	e = f
f:
	switch e {
	case 0:
		i = 8631063
		goto b
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn9606(m, e)
	a = m.M
	b = m.StepsLeft
	d = q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn9617(m, l0, l3, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = l
	goto f
b:
	d = i
	goto a
h:
	i = 8679681
	goto b
g:
	d = 8694079
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = p + 16
	goto a
j:
	m.StepsLeft = b
	return
}
func Fn26348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, E, o, e, p, q, F, d, r, s, t, u, h, v, i, G int32
	var H, j, f, k, w, x, y, z, I, l, c, n, A, B, J, C int32
	var D int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		e = l0
		goto b
	}
	g = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = E - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		e = g
		goto b
	}
	g = g + 1
	goto e
d:
	m.StepsLeft = a
	return -1
b:
	p = -1
	q = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	r = (q - l2&1) & 58
	s = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if s < q {
		goto f
	}
	u = s & 255
	if r == u {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	h = u
g:
	v = 2
	i = int32(uint32(l2)>>(uint(v)%32)) & 1
	if l2&v != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	H = Fn12252(m, h, i)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		c = e
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(p) < uint32(j) {
		goto c
	}
	f = e + j
	k = p - j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= w {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	y = Fn12633(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if y < 0 {
		c = f
		goto a
	}
	z = y
l:
	m.StepsLeft = a - 1
	I = Fn12251(m, z, i)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(k) < uint32(l) {
		goto c
	}
	f = f + l
	k = k - l
	goto j
m:
	if base.B2i32(c == 0)|base.B2i32(e == c) != 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	C = J
p:
	D = base.B2i32(C&255 != 0)
q:
	m.StepsLeft = a
	return D
a:
	m.G0 = d + 16
	goto m
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn12633(m, e, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= t {
		h = t
		goto g
	}
	c = e
	goto a
h:
	m.StepsLeft = a - 1
	G = Fn12251(m, h, i)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto i
	}
	c = e
	goto a
c:
	c = 0
	goto a
k:
	x = w & 255
	if r == x {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	z = x
	goto l
n:
	D = 1
	goto q
o:
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	B = A - 9
	if base.B2i32(23 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&8388627 == 0) != 0 {
		C = A
		goto p
	}
	n = n + 1
	goto r
}
func Fn26432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, g, o, h, p, d, i, q, j, f, r, s, t, u int32
	var v, e, w, x, k int32
	_ = u
	l = m.G0
	c = l - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	i = Fn15804(m, l2, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i <= 0 {
		e = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn18249(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn15228(m, f, j, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn15218(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = s
b:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17007(m, w, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = e
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, g, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		k = g
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn26494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, d, j, q, e, c, r, s, t, u, v, k, f, w, x int32
	var y, z, A, B, C, D, E, F, G int32
	var H, I, l, J int64
	var h, n, o, i, K float64
	_, _, _ = s, w, F
	g = 0
	p = m.G0
	d = p - 832
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+828)) = g
	m.StepsLeft = a - 1
	j = Fn21985(m, d+4, l3, g, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d + 828
	m.StepsLeft = a - 1
	c = Fn23564(m, d+208, j, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	s = Fn21981(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+828))
	if u <= 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	F = Fn23435(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = d + 832
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	v = m.G0
	k = 16
	f = v - k
	m.G0 = f
	m.StepsLeft = a - 1
	w = Fn26075(m, f)
	b = m.M
	a = m.StepsLeft
	H = *(*int64)(unsafe.Add(b, uint32(f)))
	I = *(*int64)(unsafe.Add(b, uint32(f)+8))
	m.G0 = f + k
	l = 1000
	J = base.I64_div_s(I, l)
	h = base.F64_convert_i64_s(H*l + J)
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	if x <= 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn23467(m, c, 1, -80, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn23447(m, c, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(l1))) = K
	m.StepsLeft = a - 1
	D = Fn23451(m, c, 1, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = D
	goto f
b:
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	goto d
g:
	n = float64(1.838821689216e+17)
	if base.F64_gt(h, n) != 0 {
		goto h
	}
	o = float64(-1.84303902528e+17)
	if base.F64_lt(h, o) != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	A = Fn22159(m, h)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		i = h
		goto c
	}
	goto b
c:
	*(*float64)(unsafe.Add(b, uint32(c)+232)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto d
h:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if y != 0 {
		i = n
		goto c
	}
	goto b
i:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if z != 0 {
		i = o
		goto c
	}
	goto b
	goto b
}
func Fn26577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, e, d, h, i, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	e = g
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(f+g) <= uint32(b) {
			break
		}
		h = l2 + d
		if uint32(l2+l3<<2) <= uint32(h) {
			break
		}
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		j = i & 255
		if i < 0 {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l4))))
			if k != 0 {
				l = k
			} else {
				l = -1
			}
			n = l
		} else {
			n = j
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		b = b + 1
		e = e - 1
		d = d + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn26617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, r, k, s, c, t, l, n, u, o, d, p, v, w, f int32
	var g, h, i, x, q, y int32
	e = 0
	j = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != j {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
f:
	m.StepsLeft = a - 1
	Fn7787(m, q, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9611(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn9610(m, k, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = j
		g = e
		h = e
		i = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	p = 16
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = Fn26283(m, d+p)
	b = m.M
	a = m.StepsLeft
	if v == w {
		q = d
		goto f
	}
	f = 9
	g = c
	h = 1
	i = p
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn9628(m, c, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	f = 9
	g = c
	h = l
	i = 16
	goto b
}
