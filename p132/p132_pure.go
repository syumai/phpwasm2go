package p132

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p126"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, d, h, e, s, t, i, j, k, l, c, u, v, n, f int32
	var o, p, q int32
	_, _ = t, u
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	d = 74433216
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	h = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	e = 8388608
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[8])) = s
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	m.StepsLeft = b - 1
	t = Fn24361(m, g, 0, 74432840)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24379(m)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == h {
		goto b
	}
	k = i
c:
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	if l == 32 {
		goto d
	}
	n = k
	f = l
e:
	*(*int32)(unsafe.Add(a, _consts[11])) = f + 1
	o = n + f<<2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o+132))) = p
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 3025
	q = p
f:
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 74432924
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	k = j
	goto c
d:
	m.StepsLeft = b - 1
	c = Fn24567(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		u = 74432916
		v = *(*int32)(unsafe.Add(a, _consts[10]))
		*(*int32)(unsafe.Add(a, uint32(c))) = v
		*(*int32)(unsafe.Add(a, _consts[10])) = c
		n = c
		f = 0
		goto e
	}
	q = -1
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn113(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4683(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn727(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4422(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4422(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn241(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn215(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if g&64 == 0 {
		goto b
	}
	d = c - 48
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-44)))
	if j&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4683(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4700(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, l0+72)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+96)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if 2 <= uint32(q) {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn4413(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4422(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4700(m, l0+88)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4616(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4984(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn288(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, f, e, j, k, l, n, o, g, p int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 3 {
		goto a
	}
b:
	f = 57528412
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
	Fn165(m)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = l0
	*(*int32)(unsafe.Add(a, _consts[12])) = d
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto f
d:
	j = 57623836
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, _consts[13])) = l
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	goto h
}
func Fn372(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+264))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn4749(m, c+q, g, p+q, g)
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
	H = Fn408(m, l0, f, 1)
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
	Fn372(m, l0, e+8)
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
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+260))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn4749(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn383(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn4557(m, i, j, 155, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[16]))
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
	g = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn4557(m, g, p, 156, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn4603(m, F, l0, d)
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
func Fn411(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn488(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[17]))
	h = *(*int32)(unsafe.Add(b, _consts[18]))
	d = n * 24
	e = h
	f = h + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn755(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto g
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if l0 != 0 {
		goto c
	}
	d = g
d:
	m.StepsLeft = c - 1
	h = Fn737(m, b+16, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn518(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return v
c:
	d = l0
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto h
	}
	e = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = c - 1
	Fn807(m, d, k, n, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
h:
	e = 6
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+108))
	m.StepsLeft = c - 1
	Fn807(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, f, g, h, i, b, j int32
	e = l0
	m.StepsLeft = c - 1
	d = Fn595(m, 16)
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
			b = 57623088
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
func Fn607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, e, h, f, o, i, p, g, q, j int32
	k = l0
	m.StepsLeft = a - 1
	c = Fn595(m, 32)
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
	q = *(*int32)(unsafe.Add(b, _consts[20]))
	if d == -1 {
		j = q
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a
	return c
}
func Fn618(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3262(m, f, 0, c)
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
	Fn3271(m, f, c)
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
	Fn3270(m, c, 8442023, 0)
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
	Fn3270(m, c, 8665020, 0)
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
	Fn3270(m, c, 8664820, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, o, h, p, q, j, r, k, l, n, s int32
	var t, u, v int32
	_ = p
	c = 0
	d = l1 + 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == l5 {
		m.StepsLeft = a
		return
	}
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(c == e) == e {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn625(m, l0, u, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + 2
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(o) {
		k = f
		l = g
		n = i
		goto f
	}
	h = g
g:
	m.StepsLeft = a - 1
	p = Fn5065(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = j
	l = h
	n = r
f:
	s = 8236
	*(*uint16)(unsafe.Add(b, uint32(k+n)+16)) = uint16(s)
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = l
	goto d
e:
	h = 2
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, o, d, f, i, g, p, h, q, r, j, s, k, l, n int32
	var t, u, v int32
	_ = q
	e = l1 + 12
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if !(uint32(c) < uint32(o)) {
		m.StepsLeft = a
		return
	}
	if c != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn638(m, l0, u, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 4
	c = c + 1
	goto b
c:
	m.StepsLeft = a - 1
	d = Fn24553(m, l3)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a - 1
	q = Fn5065(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = h
	l = j
	n = s
g:
	if d != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = k
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + d
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(p) {
		k = g
		l = f
		n = i
		goto g
	}
	h = g
	goto f
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, l+n+16, l3, d)
	goto i
}
func Fn653(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[21]))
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
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8925691, 5)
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
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 9034992, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8925639, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8925634, 4)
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
func Fn679(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == 0 {
		goto b
	}
	o = 57530228
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	e = p + q*(g-1)
d:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 0
	if base.B2i32(base.B2i32(d == 123)&base.B2i32(l0 != 125)|base.B2i32(d == 91)&base.B2i32(l0 != 93) == h)&(base.B2i32(l0 == 41)|base.B2i32(d != 40)) == h {
		goto e
	}
	t = 57530228
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = u - 1
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	l = Fn545(m, k, 0, 9012626, c)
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
	Fn682(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	f = -1
	goto a
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	A = Fn4597(m, l, l1, l2, c+8)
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
	y = Fn4606(m, l, x, c+8)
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
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, f, p int32
	_ = g
	g = 57623828
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = l0
	m.StepsLeft = b - 1
	c = Fn5032(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l1, c, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[26])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3110(m, l0, k, 8, k, 19, 8766162, c)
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
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn1016(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	q = Fn5041(m, 8774727)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn1016(m, f, f+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn5041(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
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
func Fn1067(m *base.Module, l0 int32) int32 {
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
	d = Fn5040(m, s, c+s)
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
	e = 9529504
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
	Fn4984(m, d)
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
	h = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn24553(m, f)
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
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[27]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[27]))))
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
func Fn1072(m *base.Module, l0 int32) {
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
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4492(m, l0, l1)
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
	r = Fn4438(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4586(m, r)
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
	Fn1164(m, g, f)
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
	c = Fn4441(m, l0, e+12)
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
func Fn1091(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4492(m, l0, l1)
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
	r = Fn4438(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4586(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l0 - 24
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u != 1 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1220(m, g, f)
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
	c = Fn4441(m, l0, e+12)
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
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn4438(m, l1)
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
	u = Fn4589(m, l0, e, d)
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
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn729(m, g, e, 8861352, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1193(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, d, l, f, n, o, g, h, i, j int32
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[31]))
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
	d = Fn5032(m, c&-8+24)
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
func Fn1359(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[30]))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn1337(m, l1)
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
	l = Fn1336(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[30]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn24279(m, 8618912, 8, 8990951, c)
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
	Fn689(m)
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
	Fn24279(m, 8618912, 8, 8674070, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn1365(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn728(m, g, 8807533, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[30]))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn1367(m, d, l1)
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
	j = Fn4558(m)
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
	n = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	Fn439(m, 1, 506, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1450(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn1446(m, l0)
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
	k = 8558640
	A = int32(*(*int8)(unsafe.Add(b, _consts[32])))
	m.StepsLeft = a - 1
	B = Fn24539(m, 8810862, A, 4)
	b = m.M
	a = m.StepsLeft
	if B == j {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	C = base.B2i32(c == 114)
	if c == 114 {
		goto e
	}
	s = 268435456
f:
	m.StepsLeft = a - 1
	D = Fn24544(m, k, 43)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto g
	}
	l = s
h:
	m.StepsLeft = a - 1
	E = Fn24544(m, k, 120)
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
	u = Fn24377(m, l0, p+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	v = -1
	if u == v {
		goto o
	}
	G = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	H = Fn24370(m, u, G, t|base.B2i32(c == 97))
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
	w = Fn24487(m, g, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		q = w
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn24360(m, g)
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
	i = Fn1451(m, l0, h, h, h, h)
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
	e = Fn24553(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn5032(m, e&-8+24)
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
	Fn4984(m, i)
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
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	g = v
	goto p
r:
	m.StepsLeft = a - 1
	K = Fn24497(m, d)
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
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if h == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn5032(m, d)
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
	i = Fn4982(m, d)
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
func Fn1567(m *base.Module, l0 int32, l1 int32) {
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
func Fn1703(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	p = *(*int32)(unsafe.Add(b, _consts[36]))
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
func Fn1708(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, e, o, f, g, p, h, i, j, k, q, r, s int32
	var t, u, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	h = 6
	i = 9
	j = g
	k = 1
d:
	m.StepsLeft = a - 1
	Fn691(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn4586(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	w = *(*int64)(unsafe.Add(b, uint32(r-16)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = w
	m.StepsLeft = a - 1
	Fn1822(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn1793(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[37]))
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
	h = Fn3242(m, g)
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
	Fn24279(m, 0, 8192, 8766960, e)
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
	B = Fn4586(m, q)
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
	l = 8597790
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
func Fn1909(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, b, k, f, l, n, o, g, h, i int32
	var d int64
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	b = Fn5024(m, 4112)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if n != 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	g = b
	h = 1
e:
	*(*int32)(unsafe.Add(a, _consts[39])) = h
	i = g
d:
	m.StepsLeft = c
	return i
f:
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	g = o
	h = e + 1
	goto e
a:
	e = *(*int32)(unsafe.Add(a, _consts[39]))
	if e != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = c
	return 0
}
func Fn1944(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, q, r, h, i, j, s, k, l, n, o, t, c int32
	var u, p, v int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	if e == 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	h = 1
	i = l0 + 48
	m.StepsLeft = a - 1
	j = Fn712(m, i, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 2 {
		goto e
	}
	k = i
	l = 9
	n = 2
	o = h
f:
	m.StepsLeft = a - 1
	Fn691(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[42]))
	if c != 0 {
		goto g
	}
	p = 8
h:
	v = *(*int32)(unsafe.Add(b, uint32(u+p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
e:
	c = base.B2i32(j != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn690(m, g, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = g
		l = f
		n = d
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	p = 140
	goto h
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn4589(m, l2, p, c)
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
func Fn2025(m *base.Module, l0 int32) {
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
	Fn4616(m, c)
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
	Fn4984(m, c)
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
	Fn2026(m, h, e)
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
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2028(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4558(m)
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
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	m.StepsLeft = a - 1
	n = Fn2015(m, e)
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
	Fn689(m)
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
	p = *(*int32)(unsafe.Add(b, _consts[44]))
	if uint32(e) <= 4 {
		goto g
	}
	g = 8564925
h:
	m.StepsLeft = a - 1
	f = Fn286(m, p, g)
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
	u = Fn4604(m, t, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[45])))
	g = q
	goto h
}
func Fn2192(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[46]))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn24553(m, f)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(o+1) {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn24547(m, c, f)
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
	Fn689(m)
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
	h = Fn24549(m, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 48
	g = 0
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[33])) = 68
	g = 0
	goto a
g:
	m.StepsLeft = a - 1
	d = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5032(m, d&-8+24)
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
func Fn2264(m *base.Module, l0 int32) int32 {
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
	h = 9723184
	i = *(*int32)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8980611
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8980610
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
	n = Fn2254(m, d, c+8, 9723184)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, 9723184, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2305(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = 9723184
	y = *(*int32)(unsafe.Add(a, _consts[47]))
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
	i = Fn2288(m, f, n, d)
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
	Fn2285(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2288(m, f, i+1, d)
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
	Fn2285(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2288(m, f, j+t, d)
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
	Fn2285(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn2288(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2285(m, f, g+3)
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
	J = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 9723184, I)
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
func Fn2371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, h, s, d, t, u, i, j, v, k, l, n int32
	var o, w, e, x, p, y int32
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn708(m, d, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = 9
	l = d
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn691(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	m.StepsLeft = a - 1
	Fn2372(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	e = u
	goto b
g:
	p = 6
	goto h
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, f, d, k, g, h, c, l, n, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(e+l3<<3) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = l3 + (k-d)>>(uint(g)%32) + 1024
	m.StepsLeft = b - 1
	c = Fn2375(m, d, h<<(uint(g)%32))
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - d + c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
e:
	if f != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + i<<3
	goto f
g:
	i = (f - d) >> 3
	goto h
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, g, h, d, i, q, j, r, c, s, k, l, n, t, u int32
	var e, v, o int32
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p == 6 {
		goto c
	}
	d = 9076928
	i = 0
d:
	m.StepsLeft = a - 1
	Fn2638(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(j)
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if s != 0 {
		e = j
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
	if d != 0 {
		goto e
	}
	k = c + 11
f:
	if d != 0 {
		goto g
	}
	l = 0
h:
	m.StepsLeft = a - 1
	n = Fn2646(m, l0, 0, k, l, 17, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 57618144 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn2639(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 32
	if e != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = a
	return o
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto k
	}
	h = 9076928
l:
	d = h
	i = g
	goto d
k:
	h = f + 16
	goto l
a:
	m.StepsLeft = a
	return 0
e:
	k = d
	goto f
g:
	l = i
	goto h
i:
	m.StepsLeft = a - 1
	Fn2688(m, l2, 8639131)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn2775(m *base.Module, l0 int32, l1 int32) {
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
		c = 8944441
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
	Fn689(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	d = Fn286(m, l, c)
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
	c = 8667692
	goto a
f:
	c = 8391495
	goto a
c:
	c = 8597788
	goto a
e:
	c = 8934441
	goto a
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	i = *(*int32)(unsafe.Add(b, _consts[50]))
	if i != 0 {
		goto e
	}
	d = 57620076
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
	Fn755(m, l1, c)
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
	Fn689(m)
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
func Fn3073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, l, s, n, e, o, p, t, q, r int32
	var f int32
	g = -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch h - 114 {
	case 0:
		i = 1
		d = 0
		goto b
	case 1, 2, 3, 4:
		f = g
		goto c
	case 5:
		goto d
	case 6:
		goto e
	default:
	}
	switch h - 97 {
	case 0:
		goto f
	default:
		f = g
	case 2:
		goto g
	}
c:
	m.StepsLeft = a
	return f
b:
	if i != 0 {
		goto h
	}
	j = d | 268435456
i:
	k = 43
	m.StepsLeft = a - 1
	l = Fn24545(m, l0, k)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if s == k {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	e = j
m:
	o = 110
	m.StepsLeft = a - 1
	p = Fn24545(m, l0, o)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if t == o {
		goto n
	}
	q = 0
o:
	if q != 0 {
		goto p
	}
	r = e
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	f = 0
	goto c
a:
	i = 0
	d = c
	goto b
g:
	c = 4096
	goto a
e:
	c = 20480
	goto a
f:
	c = 4097
	goto a
d:
	c = 36864
	goto a
h:
	j = 67108864
	goto i
j:
	n = l
	goto k
l:
	e = d | 335544320
	goto m
n:
	q = p
	goto o
p:
	r = e | 4
	goto q
}
func Fn3160(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var n, a, c, e, i, o, B, p, q, r, s, t, u, C, v, j int32
	var w, x, y, z, D, E, f, g, F, k, h, l, A int32
	n = 0
	a = l0
	c = l1
	e = n
	i = n
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c == 0 {
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if B == 0 {
		goto h
	}
	p = 0
	if a == p {
		g = p
		goto d
	}
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = base.I32_extend8_s(q)
	if 0 <= r {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, _consts[51]))
	if s != 0 {
		goto j
	}
	t = 74433188
	*(*int32)(unsafe.Add(b, _consts[51])) = t
	u = t
k:
	C = *(*int32)(unsafe.Add(b, uint32(u)))
	if C == 0 {
		f = 1
		goto b
	}
	v = q - 194
	if 50 < uint32(v) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[52])))
	w = 6
	if base.B2i32(j<<(uint(c*w-w)%32) < 0)&base.B2i32(uint32(c) <= 3) != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = int32(uint32(x) >> 3)
	if 7 < uint32(y-16|(y+j>>26)) {
		goto a
	}
	z = x - 128 | j<<6
	if 0 <= z {
		f = 2
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if 63 < uint32(D-128) {
		goto a
	}
	if 0 <= z<<6 {
		f = 3
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if 63 < uint32(E-128) {
		goto a
	}
	f = 4
b:
	g = f
d:
	switch g + 2 {
	case 0, 1:
		goto l
	case 2:
		goto c
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = F
	h = g
	l = e
e:
	a = a + h
	c = c - h
	e = k
	i = l
	goto g
m:
	switch e - 10 {
	case 0:
		goto n
	default:
		A = a
	case 3:
		goto f
	}
o:
	m.StepsLeft = d
	return A
c:
	goto m
h:
	k = 0
	h = o
	l = e
	goto e
l:
	k = e
	h = o
	l = i
	goto e
a:
	*(*int32)(unsafe.Add(b, _consts[33])) = 25
	f = -1
	goto b
i:
	g = base.B2i32(r != 0)
	goto d
j:
	u = s
	goto k
f:
	A = a - 1
	goto o
n:
	if i&255 != 13 {
		goto f
	}
	m.StepsLeft = d
	return a - 2
}
func Fn3169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, k, i, e, f, b, g, l, n, h, j, o int32
	m.StepsLeft = a - 1
	d = Fn5035(m, l1, 2, 24)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(d))) = 94489280513
	i = d + 16
	e = l0
	f = l1
	b = i
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			if g != 92 {
				if g != 0 {
					*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(g)
					h = b + 1
				} else {
					l = 12380
					*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(l)
					h = b + 2
				}
			} else {
				n = 23644
				*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(n)
				h = b + 2
			}
			j = 1
			e = e + j
			f = f - j
			b = h
			continue
		}
		break
		break
	}
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(o)
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = b - i
	m.StepsLeft = a
	return d
}
func Fn3251(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	if g == -1 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b
	return j
c:
	h = 57623824
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
h:
	h = c + 32
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if o != 149 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[54]))
	if i != 0 {
		f = i
		goto b
	}
a:
	f = d
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f = l
	goto b
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, x, e, y, z, l, A, n, o, B, p, C, c, D int32
	var q, r, i, j, s, t, E, F, u, f, v, g, w int32
	h = l0 + 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = base.B2i32(uint32(h+k<<3) <= uint32(d))
	if uint32(h+k<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&32 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn3269(m, e, 388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if p == 0 {
		goto a
	}
	c = p
d:
	if c != l1 {
		goto g
	}
h:
	d = d + 8
	goto e
i:
	m.StepsLeft = a
	return x
a:
	goto i
f:
	z = *(*int32)(unsafe.Add(b, _consts[55]))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(l-1)>>2)) < uint32(z) {
		goto j
	}
k:
	m.StepsLeft = a - 1
	o = Fn3262(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if o != 0 {
		c = o
		goto d
	}
	goto a
j:
	A = *(*int32)(unsafe.Add(b, _consts[56]))
	n = *(*int32)(unsafe.Add(b, uint32(A+l)))
	if n != 0 {
		c = n
		goto d
	}
	goto k
c:
	m.StepsLeft = a
	return 0
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto l
	}
	u = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto m
	}
	g = v
b:
	w = g
n:
	if w == 0 {
		goto a
	}
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if q == 0 {
		goto o
	}
	r = q + 1
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		r = j
		i = i + 4
		goto p
	}
	g = t
	goto b
o:
	w = 0
	goto n
}
func Fn3304(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn3301(m, i, 0, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l&-256 == 2147483392 {
		goto c
	}
	e = 8192
d:
	m.StepsLeft = a - 1
	Fn4517(m, e, 8836472, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 16384
	goto d
e:
	m.StepsLeft = a - 1
	Fn24566(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4735(m, l0+i, l0+j, l0+k)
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
	Fn4699(m, r)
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
	Fn4699(m, w)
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
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4732(m, l0+i, l0+j, l0+k)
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
	Fn4699(m, r)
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
	Fn4699(m, w)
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
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4738(m, l0+i, l0+j, l0+k)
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
	Fn4699(m, r)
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
	Fn4699(m, w)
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
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, f, k, l int32
	var n int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		goto a
	}
	if l0 == l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	f = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
		d = c
		f = 2
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto e
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, f, n, g, o, p, q, h, r int32
	var s, t int64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return l1 + 28
b:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5028(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4725(m, c)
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
	Fn4699(m, u)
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
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, c, k, l, d, n, o, f, p, q, g int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i + j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto a
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4517(m, 8, 8736560, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = q
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4517(m, 8, 8736605, 0)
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
	c = Fn5008(m)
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
	Fn3985(m, l0, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3712(m, l0, l1)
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
func Fn3992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, f, o, p, c, q, g, r, h, s, t, u, d, v int32
	var i, w, j, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 6 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn3991(m, s, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	k = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8651602, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		k = c
		goto d
	}
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4038(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5028(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4699(m, C)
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
	s = *(*int32)(unsafe.Add(a, _consts[57]))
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
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	if v-1 == d {
		goto l
	}
m:
	goto i
j:
	m.StepsLeft = b - 1
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	w = *(*int32)(unsafe.Add(a, _consts[57]))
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
	*(*int32)(unsafe.Add(a, _consts[58])) = e
	goto m
d:
	goto o
g:
	m.StepsLeft = b
	return 0
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, s, f, t, h int32
	var i, u, v, w int32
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
	Fn4082(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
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
	Fn3655(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t&33554431 != 0 {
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
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4092(m, c, g, d, l1, l0)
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
	Fn3657(m, e, i, l1, l0)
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
func Fn4118(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[59]))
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
	D = Fn24540(m, e+16, c+16, r)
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
	I = Fn396(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[36]))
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
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[36]))
	if i != 0 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = j & 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e != 18 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
d:
	m.StepsLeft = a - 1
	o = Fn3346(m, l0, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return d
f:
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if n == 1 {
		h = g
		goto d
	}
	d = g
	goto a
b:
	if e == 34 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = c | 2
	m.StepsLeft = a
	return l1 + 28
c:
	m.StepsLeft = a
	return l1 + 56
g:
	m.StepsLeft = a
	return l1 + 56
e:
	m.StepsLeft = a
	return 0
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, g, o, c, p, h, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	f = k + e*28
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if l&6 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = l0 + n
	m.StepsLeft = b - 1
	Fn4700(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 28
a:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4755(m, l0+i, l0+j, l0+k)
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
	Fn4699(m, r)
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
	Fn4699(m, w)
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
func Fn4223(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3346(m, l0, u)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3346(m, l0, u)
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
func Fn4226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, o, p, E, q, r, s, F, t, c, u, G, H, g, h int32
	var I, v, i, w, e, f, J, x, K, L, y, j, z, k, l, N int32
	var A, O, P, B, Q, C, R, S, n int32
	_ = G
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		s = d
		goto a
	default:
		q = d
		r = o
	case 4:
		goto f
	}
g:
	if r == 6 {
		s = q
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
	g = u
i:
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if v == -1 {
		goto b
	}
	i = v + h
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w == c {
		k = i
		goto c
	}
	e = i
	f = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn24540(m, f+16, c+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto b
	}
	j = y + h
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if z != c {
		e = j
		f = z
		goto j
	}
	k = j
c:
	l = k
k:
	if l != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if Q != 1 {
		n = B
		goto e
	}
	C = B
m:
	m.StepsLeft = b - 1
	R = Fn3346(m, l0, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	n = R
e:
	m.StepsLeft = b
	return n
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = E
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto i
b:
	l = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	A = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if O == 1 {
		C = A
		goto m
	}
	n = A
	goto e
n:
	m.StepsLeft = b
	return 0
}
func Fn4233(m *base.Module, l0 int32, l1 int32) int32 {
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
		o = 8620802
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
	A = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = A
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4525(m, 8600573, d)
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
	o = 8667596
	goto b
g:
	f = 8681743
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
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, e, n, o, c, p, q, f, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8767102, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = 262
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if r == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
e:
	m.StepsLeft = b
	return l1 + 28
a:
	d = 0
	m.StepsLeft = b - 1
	Fn4523(m, d, 8480576, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
c:
	f = 6
	goto d
}
func Fn4252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, d, H, e, j, r, I, s, k, t, f, g, J, u int32
	var K, L, v, l, w, n, x, N, h, O, P, Q, y, R, z, S int32
	var A, B, i, T, U, o, p, V, C, W, X, D, Y, E, Z, aa int32
	var q int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = l1 + X
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if Y != 1 {
		q = D
		goto c
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn3346(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	q = Z
c:
	m.StepsLeft = b
	return q
d:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	C = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if W != 0 {
		E = C
		goto m
	}
	q = C
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (S|h)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto a
	}
	i = B + z
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == T {
		goto q
	}
r:
	A = i + 12
	goto p
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(r|I)<<2)))
	if s == -1 {
		goto e
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == e {
		n = k
		goto f
	}
	f = k
	g = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(J != r) != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != K {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn24540(m, g+16, e+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		n = f
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto e
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != e {
		f = l
		g = w
		goto s
	}
	n = l
f:
	x = n
t:
	p = x
	goto d
e:
	x = 0
	goto t
u:
	p = o
	goto d
b:
	goto u
a:
	o = 0
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(P) <= uint32(h) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Q + h<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		o = y
		goto b
	}
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		o = i
		goto b
	}
	goto r
n:
	m.StepsLeft = b
	return 0
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, w, e, x, y, n, z, o, A, B, C, D, i, c int32
	var E, p, q, j, k, r, s, F, G, t, f, u, g, v int32
	h = l1 + 4
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = base.B2i32(uint32(h+l<<3) <= uint32(d))
	if uint32(h+l<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if x&32 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn4403(m, e, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
f:
	if i == 0 {
		goto a
	}
	c = i
g:
	if c != l2 {
		goto h
	}
i:
	d = d + 8
	goto d
j:
	m.StepsLeft = a
	return w
a:
	goto j
e:
	y = *(*int32)(unsafe.Add(b, _consts[55]))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(n-1)>>2)) < uint32(y) {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn3262(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	i = A
	goto f
k:
	z = *(*int32)(unsafe.Add(b, _consts[56]))
	o = *(*int32)(unsafe.Add(b, uint32(z+n)))
	if o != 0 {
		c = o
		goto g
	}
	goto l
c:
	m.StepsLeft = a
	return 0
h:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if E&1 != 0 {
		goto m
	}
	t = l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
b:
	v = g
o:
	if v == 0 {
		goto a
	}
	goto i
m:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	j = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		g = s
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	G = *(*int32)(unsafe.Add(b, uint32(F+j)))
	if G != c {
		q = k
		j = j + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto o
}
func Fn4464(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4517(m, 8192, 8769819, c+16)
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
	Fn4422(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8838233, c)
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
func Fn4548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, d, f, k, l, n, o, g, c, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d&-8 + 24
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn5032(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = 22
	c = n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g | e&512
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(p)
	m.StepsLeft = b
	return c
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i - 1
	goto b
c:
	m.StepsLeft = b - 1
	k = Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = 150
		c = k
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, l0+16, d)
	goto g
}
func Fn4569(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&128 != 0 {
		goto b
	}
	if c == 8 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5032(m, c<<5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	g = 0 - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	d = c << 3
	h = f + d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = h
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn4982(m, c<<5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	e = Fn5020(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	n = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	m.StepsLeft = a
	return
e:
	base.MemoryFill(m, h+g<<2, int32(255), d)
	goto f
}
func Fn4627(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4633(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, n, e, o, p, q, f, r, s, g, h int32
	var t int32
	i = 57624728
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = j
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
		h = *(*int32)(unsafe.Add(a, _consts[61]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		t = *(*int32)(unsafe.Add(a, _consts[62]))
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
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == o {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = s + 16
	goto c
d:
	m.StepsLeft = b - 1
	Fn4696(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[62]))
		f = q
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn4684(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, k, f, d, e, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[64]))
	if uint32(c) < 1073741824 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4517(m, 2, 9071883, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[66])) = uint8(i)
	j = 257
	*(*uint16)(unsafe.Add(b, _consts[67])) = uint16(j)
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, _consts[65]))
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
	l = Fn5039(m, k, e<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, _consts[64])) = e
		*(*int32)(unsafe.Add(b, _consts[65])) = l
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
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn4586(m, e)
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
	Fn4626(m, d, p, 303, 0)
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
	f = Fn4586(m, c)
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
func Fn4828(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, j, k, l, g, h, n, o, p, q, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&16785408 == 8192 {
		goto b
	}
c:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	if l0 != 0 {
		goto d
	}
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if e&4096 != 0 {
		goto f
	}
	h = 62
g:
	m.StepsLeft = b - 1
	n = Fn4830(m, 0, h, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	p = Fn4831(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 201
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(r)
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f-10))))
	if j&2 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4829(m, 0, f-20, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = 4
	goto e
f:
	h = 111
	goto g
}
func Fn4929(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, d, e, p, h, q, f int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4821(m, l0, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(q)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k&64 != 0 {
		f = l0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	f = l0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, h, g, d)
	goto e
}
func Fn4938(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, f, e, j, d, k, l, n, o, p, g int32
	var q, r, s int64
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	c = h + l0*28
	f = 0
	e = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		*(*int32)(unsafe.Add(a, _consts[70])) = l0
		m.StepsLeft = b
		return f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if j != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[68]))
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
	d = Fn4831(m)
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
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5027(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4981(m, 8762133)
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
	Fn4981(m, 8989097)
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
func Fn5028(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4981(m, 8762133)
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
	Fn4981(m, 8989097)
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
func Fn5029(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4981(m, 8762133)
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
	Fn4981(m, 8989097)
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
func Fn5030(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4981(m, 8762133)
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
	Fn4981(m, 8989097)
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
func Fn5223(m *base.Module, l0 int32) int32 {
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
func Fn5226(m *base.Module, l0 int32) int32 {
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
	G = 8435841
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
	d = 57121232
	goto a
g:
	A = 8561989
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
	D = 8488067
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
	return 57121152
h:
	x = 8454263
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
	return 57120992
i:
	u = 8449804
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
	return 57120912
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
	return 57121072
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
func Fn5305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn24553(m, l1)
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
	l = *(*int32)(unsafe.Add(b, _consts[71]))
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
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, f, e, o, j, p, k, q, l, r, g, n, s, t int32
	var c int32
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if l0 == h {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 58 {
		c = d
		goto a
	}
	f = i
	e = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		c = d
		goto a
	}
	if f != 58 {
		goto d
	}
	j = l0 + e
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn5075(m, l0, e-1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	if k == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5076(m, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		c = l
		goto a
	}
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == g {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = g
a:
	m.StepsLeft = a
	return c
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	f = o
	e = e + 1
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn5451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, j, a, k, e, f, l, n, o, g, h, p, q, i int32
	d = 0
	j = *(*int32)(unsafe.Add(c, _consts[71]))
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
	e = 8972214
e:
	m.StepsLeft = b - 1
	f = Fn5076(m, e)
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
	h = 57121316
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
	n = *(*int32)(unsafe.Add(c, _consts[73]))
	if n == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(c, _consts[74]))
	if o == 0 {
		goto i
	}
	g = a
	h = 57625544
	goto g
h:
	m.StepsLeft = b
	return a
i:
	m.StepsLeft = b
	return a
}
func Fn5496(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, g, n, o, h, p, q, r, s int32
	var d int64
	i = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	m.StepsLeft = a - 1
	e = Fn5076(m, 8739208)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	f = Fn5076(m, 8619845)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
}
func Fn5561(m *base.Module) {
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
	f = Fn24368(m, 57625616, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = f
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
	e = *(*int32)(unsafe.Add(b, _consts[33]))
	if e != 27 {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn24368(m, 57625616, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = i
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
	q = Fn24361(m, 0, k, d+8)
	b = m.M
	a = m.StepsLeft
	r = *(*int64)(unsafe.Add(b, uint32(d)+8))
	s = base.I64_div_u_s(r, k)
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, _consts[75])) = base.I32_rotl(c+12, int32(24)) ^ 1275855727
	*(*int32)(unsafe.Add(b, _consts[76])) = base.I32_wrap_i64(s) ^ 745984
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
	Fn5547(m, 9057973, c)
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
func Fn5592(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = 8619845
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
		C = 8739208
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
	at = Fn24546(m, ai, l1)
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
func Fn5817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, f, k, l, c, n, d, o, g, p, e, q, r, h, s int32
	var t int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	switch i - 9 {
	case 0, 4:
		goto c
	default:
	case 6, 7, 8:
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	m.StepsLeft = a - 1
	c = Fn5498(m, l2, l, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+32))
	h = 0
	m.StepsLeft = a - 1
	Fn5363(m, l1, r, c, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5445(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	f = 0
	m.StepsLeft = a - 1
	Fn5363(m, l1, j, l2, f, f)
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
e:
	if l0 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5534(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return
f:
	d = 0
	m.StepsLeft = a - 1
	Fn5534(m, d, d, d, 1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn6063(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5836(m *base.Module, l0 int32) int32 {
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
	u = Fn5505(m, t)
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
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = 8817691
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
	aj = Fn6038(m, l1, l2)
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
	k = 9014437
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
	bJ = Fn24546(m, a5, k)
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
	bR = Fn24546(m, bs, l1)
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
	bB = Fn24546(m, aG, l1)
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
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, e, n, f, o, d, p, g, q, r int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	j = Fn5881(m, c+12, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = n - 1000
	if uint32(f) <= 11 {
		goto c
	}
	d = 8539103
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5889(m, l0, l, l1, 2, e, d, 0, 9070086, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[77])))
	d = o
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, n, e, f, g, o, p, q, r int32
	h = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5534(m, f, g, e, 17, 0)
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
func Fn6037(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[72]))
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
	j = *(*int32)(unsafe.Add(b, _consts[72]))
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
	h = *(*int32)(unsafe.Add(b, _consts[72]))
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
func Fn6039(m *base.Module, l0 int32) int32 {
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
	e = Fn5076(m, l0)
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
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var n, c, j, h, k, a, o, l, e, f, g, p, i, q int32
	n = m.G0
	c = n - 32
	m.G0 = c
	j = 3
	h = 1
	switch l1 - h {
	case 0:
		goto d
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		k = 8669693
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 22:
		goto p
	case 23:
		goto q
	case 24:
		goto r
	case 31:
		goto s
	case 32:
		goto t
	case 33:
		goto u
	case 35, 36:
		goto v
	case 37:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	case 43:
		goto z
	case 45:
		goto A
	case 47:
		goto B
	case 48:
		goto C
	case 49:
		goto D
	case 50:
		goto E
	case 51:
		goto F
	case 53:
		goto G
	case 54:
		goto H
	case 55:
		goto I
	case 56:
		goto J
	case 58:
		goto K
	case 59:
		goto L
	case 60:
		goto M
	case 61:
		goto N
	case 63:
		goto O
	case 66:
		goto P
	case 68:
		goto Q
	case 69:
		goto R
	case 70:
		goto S
	case 72:
		goto T
	case 73:
		goto U
	case 74:
		goto V
	case 77:
		goto W
	case 78:
		goto X
	case 79:
		goto Y
	case 80:
		goto Z
	case 81:
		goto aa
	case 82:
		goto ab
	case 83:
		goto ac
	case 84:
		goto ad
	case 85:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 91:
		goto ah
	case 94:
		goto ai
	case 95:
		goto aj
	case 109:
		goto ak
	case 113:
		goto al
	case 114:
		goto b
	case 115:
		goto am
	case 116:
		goto an
	case 117:
		goto ao
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	case 15:
		goto b
	case 16:
		goto aE
	case 17:
		goto aF
	case 18:
		goto aG
	case 19:
		goto aH
	case 20:
		goto aI
	case 21:
		goto aJ
	case 22:
		goto aK
	case 23:
		goto aL
	case 24:
		goto aM
	case 25:
		goto aN
	case 26:
		goto aO
	case 27:
		goto aP
	case 28:
		goto aQ
	case 29:
		goto aR
	case 30:
		goto aS
	case 31:
		goto aT
	case 32:
		goto aU
	case 33:
		goto aV
	case 34:
		goto aW
	case 35:
		goto aX
	case 36:
		goto aY
	case 37:
		goto aZ
	case 38:
		goto a0
	case 39:
		goto a1
	case 40:
		goto a2
	case 41:
		goto a3
	case 42:
		goto a4
	case 43:
		goto a5
	case 44:
		goto a6
	case 45:
		goto a7
	case 46:
		goto a8
	case 47:
		goto a9
	case 48:
		goto ba
	case 49:
		goto bb
	case 50:
		goto bc
	case 51:
		goto bd
	case 52:
		goto be
	case 53:
		goto bf
	case 54:
		goto bg
	case 55:
		goto bh
	case 56:
		goto bi
	case 57:
		goto bj
	default:
	}
e:
	k = 8718081
h:
	a = k
a:
	if l0 == 0 {
		e = j
		f = h
		goto c
	}
	o = *(*int32)(unsafe.Add(d, uint32(l0)+32))
	if o == 0 {
		e = j
		f = h
		goto c
	}
	if l1 == 32 {
		goto bk
	}
	l = 3
bl:
	e = l
	f = 5
c:
	if l2 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(d, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(d, uint32(c)+16)) = a
	i = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, f, l1, e, l2, i, i, i, 9047519, c+16)
	d = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto bn
	}
bo:
	m.G0 = c + 32
	m.StepsLeft = b
	return
bj:
	a = 8619413
	goto a
bi:
	a = 8400753
	goto a
bh:
	a = 8680400
	goto a
bg:
	a = 8680429
	goto a
bf:
	a = 8627969
	goto a
be:
	a = 8770411
	goto a
bd:
	a = 8765196
	goto a
bc:
	a = 8457584
	goto a
bb:
	a = 8537315
	goto a
ba:
	a = 8620842
	goto a
a9:
	a = 8423480
	goto a
a8:
	a = 8537393
	goto a
a7:
	a = 8537120
	goto a
a6:
	a = 8535879
	goto a
a5:
	a = 8391907
	goto a
a4:
	a = 8629092
	goto a
a3:
	a = 8423855
	goto a
a2:
	a = 8478919
	goto a
a1:
	a = 8629725
	goto a
a0:
	a = 8614681
	goto a
aZ:
	a = 8714956
	goto a
aY:
	a = 8695888
	goto a
aX:
	a = 8757966
	goto a
aW:
	a = 8478044
	goto a
aV:
	a = 8586621
	goto a
aU:
	a = 8761222
	goto a
aT:
	a = 8390645
	goto a
aS:
	a = 8394728
	goto a
aR:
	a = 8762652
	goto a
aQ:
	a = 8738460
	goto a
aP:
	a = 8739902
	goto a
aO:
	a = 8711658
	goto a
aN:
	a = 8535531
	goto a
aM:
	a = 8394459
	goto a
aL:
	a = 8738484
	goto a
aK:
	a = 8614608
	goto a
aJ:
	a = 8646240
	goto a
aI:
	a = 8637222
	goto a
aH:
	a = 8496209
	goto a
aG:
	a = 8506957
	goto a
aF:
	a = 8394854
	goto a
aE:
	a = 8535168
	goto a
aD:
	a = 8622074
	goto a
aC:
	a = 8477992
	goto a
aB:
	a = 8715399
	goto a
aA:
	a = 8478165
	goto a
az:
	a = 8470286
	goto a
ay:
	a = 8536582
	goto a
ax:
	a = 8786806
	goto a
aw:
	a = 8503296
	goto a
av:
	a = 8781836
	goto a
au:
	a = 8393506
	goto a
at:
	a = 8718272
	goto a
as:
	a = 8529831
	goto a
ar:
	a = 8711279
	goto a
aq:
	a = 8783341
	goto a
ap:
	a = 8538436
	goto a
k:
	a = 8545525
	goto a
s:
	a = 8655851
	goto a
an:
	a = 8391938
	goto a
am:
	a = 8510417
	goto a
b:
	a = 8443174
	goto a
al:
	a = 8787071
	goto a
Z:
	a = 8655512
	goto a
ak:
	a = 8646339
	goto a
aj:
	a = 8593987
	goto a
ae:
	a = 8628688
	goto a
ad:
	a = 8787893
	goto a
g:
	a = 8443443
	goto a
f:
	a = 8390665
	goto a
W:
	a = 9011068
	goto a
X:
	a = 8703542
	goto a
t:
	a = 9025745
	goto a
u:
	a = 9014077
	goto a
V:
	a = 9013054
	goto a
U:
	a = 8744502
	goto a
M:
	a = 8765374
	goto a
p:
	a = 9013071
	goto a
aa:
	a = 8696688
	goto a
J:
	a = 8764912
	goto a
I:
	a = 8773235
	goto a
K:
	a = 8772100
	goto a
ai:
	a = 8764544
	goto a
L:
	a = 8455822
	goto a
ao:
	a = 8455962
	goto a
ab:
	a = 8764837
	goto a
T:
	a = 9013041
	goto a
o:
	a = 8455901
	goto a
H:
	a = 8764991
	goto a
G:
	a = 8765029
	goto a
Q:
	a = 8764874
	goto a
F:
	a = 8764951
	goto a
E:
	a = 8587081
	goto a
P:
	a = 8587041
	goto a
D:
	a = 8586999
	goto a
ah:
	a = 8755946
	goto a
ac:
	a = 8773119
	goto a
C:
	a = 8587542
	goto a
B:
	a = 8687224
	goto a
O:
	a = 8704097
	goto a
A:
	a = 8702785
	goto a
Y:
	a = 8987357
	goto a
S:
	a = 8648070
	goto a
R:
	a = 8648221
	goto a
N:
	a = 8440136
	goto a
z:
	a = 8765094
	goto a
y:
	a = 8765064
	goto a
w:
	a = 8500195
	goto a
x:
	a = 8765170
	goto a
af:
	a = 8455859
	goto a
v:
	a = 8765141
	goto a
ag:
	a = 8561123
	goto a
r:
	a = 9013096
	goto a
q:
	a = 8703200
	goto a
n:
	a = 8644477
	goto a
m:
	a = 8644447
	goto a
l:
	a = 8443388
	goto a
d:
	a = 8536918
	goto a
j:
	a = 8670654
	goto a
i:
	a = 8669728
	goto a
bk:
	l = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(d, uint32(c))) = a
	g = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, f, l1, e, g, g, g, g, 9048604, c)
	d = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto bo
	}
bn:
	m.StepsLeft = b
	return
}
func Fn6194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn24561(m, l0, 8971417)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn5213(m, l0)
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
	Fn5202(m, f)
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
	i = Fn6240(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[72]))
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
	j = Fn6240(m, l0)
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
	k = Fn5327(m, 3037, 3036, g, l1)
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
	y = Fn6218(m, g)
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
	Fn24279(m, h, 2, 8501817, h)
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
	q = Fn5210(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto f
}
func Fn6226(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, r, s, t, h, d, i, e, u, v, w, x int32
	var y, z, j, k, f, l, n int32
	_ = x
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	s = Fn4561(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = d
	if d != 0 {
		goto e
	}
	i = 0
f:
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6225(m, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn4604(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	j = z + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		goto i
	}
	l = 0
j:
	n = l
k:
	e = n
	goto g
e:
	i = d + 8
	goto f
h:
	n = 0
	goto k
i:
	l = f + 8
	goto j
}
func Fn6386(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, l, f, g, n, h, o, i, j, p, q, d, r, s int32
	var t, u, v, w int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 24, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	e = Fn11758(m, 24, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn11769(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn11769(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	Fn6375(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11771(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11771(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j == i {
		d = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn6376(m, j, 3082, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
	goto b
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, j, k, l, n, e, o, f, p, g, q, r, h, s, t int32
	var d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = j
	m.StepsLeft = a - 1
	k = Fn6423(m, b+12, b+8, b+4, b, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if n == 6 {
		goto d
	}
	e = 116
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, f, 8835408)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, e, g, g)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
d:
	r = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn6562(m, l0, b+12, r)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l1))) = t
	d = h
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	e = 102
	goto e
f:
	d = 0
	goto b
}
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn6596(m, h, 0, l2, g, l3)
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
	p = Fn6596(m, c+12, l1, l2, -1, l3)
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
	e = Fn11757(m, d, 9076928, 0)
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
	n = Fn6596(m, h, c+8, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto e
}
func Fn6773(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, k, l, n, o, h, d, i, j, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e - f
	if f < e {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+28))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = i - j
	if j < i {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn11761(m, p, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn11512(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6777(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, n, o, p, q, h, r, s, t, u, v, i int32
	var w, x, y, j, k int32
	var l int64
	d = m.G0
	c = d + -64
	m.G0 = c
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8675364
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != 0 {
		goto b
	}
	h = f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+80))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, d+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if i != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto f
	}
	j = 2
g:
	k = j
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return k
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	o = m.T0[g].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		k = 2
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = q
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	j = y
	goto g
}
func Fn6808(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var s, t, u, B, v, b, f, j, C, k, D, w, E, x, c, F int32
	var g, l, n, G, H, I, o, J, K, y, p, L, N, O, q, P int32
	var e, r, Q, R, S, h, T, z, A, i int32
	s = 0
	if l0 == s {
		m.StepsLeft = d
		return 0
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == t {
		v = -1
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(u)))
		v = B
	}
	if base.B2i32(l1 < t)|base.B2i32(v <= l1) != 0 {
		i = s
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = 0
		if base.B2i32(b == f)|base.B2i32(l1 < f) != 0 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if j <= l1 {
				c = f
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+4))
				k = C + l1<<2
				D = *(*int32)(unsafe.Add(a, uint32(k)))
				if j-1 != l1 {
					w = (j + (l1 ^ -1)) << 2
					if w != 0 {
						base.MemoryCopy(m, k, k+4, w)
					} else {
					}
					E = *(*int32)(unsafe.Add(a, uint32(b)))
					x = E - 1
				} else {
					x = l1
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = x
				c = D
			}
		}
		if b == 0 {
			g = -1
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(b)))
			g = F
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		if l1 == g {
			i = c
		} else {
			if l1 != 0 {
				l = l1 - 1
				n = 0
				if base.B2i32(b == n)|base.B2i32(l < n) != 0 {
					o = n
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(b)))
					if G <= l {
						o = 0
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(b)+4))
						I = *(*int32)(unsafe.Add(a, uint32(H+l<<2)))
						o = I
					}
				}
				J = *(*int32)(unsafe.Add(a, uint32(o)+8))
				y = J + 1
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(c)+8))
				y = K
			}
			p = 0
			if base.B2i32(b == p)|base.B2i32(l1 < p) != 0 {
				q = p
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(b)))
				if L <= l1 {
					q = 0
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(b)+4))
					O = *(*int32)(unsafe.Add(a, uint32(N+l1<<2)))
					q = O
				}
			}
			P = *(*int32)(unsafe.Add(a, uint32(q)+8))
			if base.B2i32(P <= y)|base.B2i32(g <= l1) != 0 {
				i = c
			} else {
				e = l1
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					r = 0
					if base.B2i32(b == r)|base.B2i32(e < r) != 0 {
						h = r
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(b)))
						if Q <= e {
							h = 0
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(b)+4))
							S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
							h = S
						}
					}
					T = *(*int32)(unsafe.Add(a, uint32(h)+8))
					z = 1
					*(*int32)(unsafe.Add(a, uint32(h)+8)) = T - z
					A = e + z
					if g != A {
						e = A
						continue
					}
					break
					break
				}
				i = c
			}
		}
	}
	m.StepsLeft = d
	return i
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, v, w, j, x, c, y, k, h, d, z, e, l, f, n int32
	var o, A, p, B, q, r, g, i, C, D, s, E, F, G, H, I int32
	var J, K int32
	_ = y
	m.StepsLeft = a - 1
	t = Fn8087(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	y = 57121464
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h != 0 {
		goto f
	}
	d = 1
g:
	z = *(*int32)(unsafe.Add(b, _consts[80]))
	if h != z {
		g = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, _consts[81]))
	if l < e {
		g = d
		goto b
	}
	if l <= e {
		goto h
	}
i:
	if h != 0 {
		goto j
	}
	r = -1
k:
	g = r
b:
	i = g
c:
	if i != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8502845)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 106, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if c != 0 {
		goto q
	}
	k = 1
r:
	i = k
	goto c
q:
	k = -1
	goto r
f:
	d = -1
	goto g
h:
	f = e<<2 - 4
	n = e + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n - 1
	if o <= 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(A+f)))
	B = *(*int32)(unsafe.Add(b, _consts[82]))
	q = *(*int32)(unsafe.Add(b, uint32(B+f)))
	if uint32(q) < uint32(p) {
		g = d
		goto b
	}
	if uint32(q) <= uint32(p) {
		f = f - 4
		n = o
		goto s
	}
	goto i
t:
	i = 0
	goto c
j:
	r = 1
	goto k
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8502845)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786689, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
m:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	G = Fn6516(m, l2, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2)+12)) = 0
		goto n
	}
	m.StepsLeft = a
	return 0
o:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	J = Fn6516(m, l3, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		*(*int32)(unsafe.Add(b, uint32(l3)+12)) = 0
		goto p
	}
	m.StepsLeft = a
	return 0
}
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, e, h, H, c, u, I, v, J, i, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, w, d, x, X, y, j, Y int32
	var f, k, g, l, z, n, A, Z, aa, o, p, B, q, ab, ac, r int32
	var ad, ae, C, D, af, s int32
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 0 {
		s = t
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn8087(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		s = t
		goto c
	}
	e = 0
	if l2 != 0 {
		c = l2
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn6443(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn8086(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	P = Fn6516(m, O, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	S = Fn6516(m, R, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = Fn6520(m, U, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = e
		goto b
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w
	d = w
b:
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = b - 1
	Fn6446(m, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = d
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(Y+y<<2)))
	if uint32(j) <= uint32(f) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - g
	l = 1
	z = (k - l) & 15
	if g&l == 0 {
		o = g
		p = z
		goto g
	}
	n = 1
	A = g - n
	if k&15 != n {
		o = A
		p = z - n
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	o = A
	p = 15
g:
	if j == f+l {
		goto f
	}
	B = o
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto k
	}
	r = q - 1
l:
	if r != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	C = 15
n:
	D = B - 2
	if D != 0 {
		B = D
		q = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	r = 15
	goto l
m:
	C = r - 1
	goto n
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, e, l, n, o, p, q, r, s, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn6675(m, g, c+12, l2, 57161976)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn7012(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if o == 1 {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn6654(m, d, 57161976)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6654(m, 0, 57161976)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = g
	goto b
d:
	m.StepsLeft = a - 1
	Fn6654(m, d, 57161976)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = 1
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn8065(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	goto h
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 40, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8608641)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c+32))) = p
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 4
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn6275(m, h, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 < i {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, n, g, d, h, o int32
	var p, q int64
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	e = l1
d:
	m.StepsLeft = b - 1
	c = Fn6328(m, 57163156)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 512
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8659023)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11755(m, 32, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	l = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	e = l
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, U, f, e, V, W, n, g, X, o, p, q, r, Y, Z int32
	var s, aa, t, ab, u, h, ac, v, w, x, i, ad, y, ae, z, af int32
	var A, j, ag, B, C, D, E, F, ah, G, k, ai, H, I, J, K int32
	var aj, L, N, ak, O, l, al, P, Q, R, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	switch U {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aj)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = 256
	l = ak & O
	al = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if l != al&O {
		goto d
	}
	m.StepsLeft = b - 1
	Q = Fn6436(m, L, N)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto e
	}
	R = Q
f:
	S = R
g:
	T = S
h:
	m.StepsLeft = b
	return T
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 256
	k = ah & G
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if k != ai&G {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn6436(m, e, F)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto k
	}
	J = I
l:
	K = J
m:
	m.StepsLeft = b
	return K
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = 256
	h = ab & u
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h != ac&u {
		goto n
	}
	m.StepsLeft = b - 1
	w = Fn6436(m, s, t)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto o
	}
	x = w
p:
	i = x
q:
	if i != 0 {
		T = i
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = 256
	j = af & A
	ag = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if j != ag&A {
		goto r
	}
	m.StepsLeft = b - 1
	C = Fn6436(m, y, z)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto s
	}
	D = C
t:
	E = D
u:
	m.StepsLeft = b
	return E
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = 256
	g = W & n
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != X&n {
		goto v
	}
	m.StepsLeft = b - 1
	p = Fn6436(m, e, f)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto w
	}
	q = p
x:
	r = q
y:
	m.StepsLeft = b
	return r
v:
	if g != 0 {
		goto z
	}
	o = 1
A:
	r = o
	goto y
z:
	o = -1
	goto A
w:
	q = 0 - p
	goto x
n:
	if h != 0 {
		goto B
	}
	v = 1
C:
	i = v
	goto q
B:
	v = -1
	goto C
o:
	x = 0 - w
	goto p
r:
	if j != 0 {
		goto D
	}
	B = 1
E:
	E = B
	goto u
D:
	B = -1
	goto E
s:
	D = 0 - C
	goto t
j:
	if k != 0 {
		goto F
	}
	H = 1
G:
	K = H
	goto m
F:
	H = -1
	goto G
k:
	J = 0 - I
	goto l
d:
	if l != 0 {
		goto H
	}
	P = 1
I:
	S = P
	goto g
H:
	P = -1
	goto I
e:
	R = 0 - Q
	goto f
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, c, r, d, s, t, u, j, v, k, g, l, n, h int32
	var o, w, p, x, i int32
	_ = t
	e = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	m.StepsLeft = a - 1
	c = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c <= 0 {
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn11757(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	m.StepsLeft = a - 1
	t = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, f+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6340(m, l1, d, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != j {
		goto d
	}
c:
	p = 1
e:
	m.StepsLeft = a - 1
	Fn11761(m, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	k = 0
	g = j
	l = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g <= 0 {
		p = e
		goto e
	}
	n = k + g
	h = l - g
	m.StepsLeft = a - 1
	o = Fn6340(m, l1, d+n, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != h {
		k = n
		g = o
		l = h
		goto f
	}
	goto c
	goto c
}
func Fn7841(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, k, f, g, l, n, o, h, i, p int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 32, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = 4096
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	e = Fn11757(m, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto b
	}
	f = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	g = Fn11757(m, f, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		h = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11761(m, n, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	D = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	E = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
c:
	if l0 == 0 {
		f = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn8050(m, t)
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
	h = Fn8050(m, v)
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
	x = Fn6640(m, i)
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
	A = Fn6640(m, n)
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
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, j, k, c, p, g, h, q, r, s, i, e, t int32
	var u, v, f int32
	l = m.G0
	d = l - 32
	m.G0 = d
	m.StepsLeft = a - 1
	n = Fn7936(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = -1
		goto b
	}
	if l1 == -1 {
		f = 1
		goto b
	}
	j = l1 - 1
	if 10 <= uint32(j) {
		goto f
	}
	e = j*28 + 57181168
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, e, l0, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
g:
	if 2147483637 < uint32(c) {
		e = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(c < h) != 0 {
		i = h
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q <= c {
		i = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+c<<2)))
	i = s
d:
	e = i
	goto c
f:
	k = *(*int32)(unsafe.Add(b, _consts[86]))
	if k != 0 {
		goto h
	}
e:
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	m.StepsLeft = a - 1
	c = Fn6272(m, k, d+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= c {
		goto g
	}
	goto e
	goto e
}
func Fn8045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, l, e, n, o, p, q, r, s int32
	m.StepsLeft = a - 1
	d = Fn6573(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn6602(m, 57184896)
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
	m.StepsLeft = a - 1
	Fn6654(m, c, 57184896)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	if l1 == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6563(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if l1 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6668(m, q, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6563(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6627(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a
	return c
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto e
g:
	m.StepsLeft = a - 1
	e = Fn6602(m, 57157460)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto j
	}
	goto h
i:
	m.StepsLeft = a
	return c
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8062(m, q, l1, l2)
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
	Fn8132(m, h)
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
	t = Fn7014(m, c+4, d, s)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8929033)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 142, g, g)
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
func Fn8084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn8085(m, l0, l1, l4)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8502765)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, c, i, i)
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
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8496724)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 786689, d, d)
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
func Fn8112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, A, B, C, e, c, f, l, n, o, D, p, q, r, s, t int32
	var g, u, v, w, x, E, y, h, i, F, G, d, H, I, z, J int32
	var K, L, N, j int32
	m.StepsLeft = a - 1
	k = Fn8173(m, l0, l1)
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
	L = Fn8172(m, l0, l1, l2)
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
	K = Fn24553(m, d)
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
	F = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[87])))
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	d = G
	goto n
o:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8688292)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 222, z, z)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn8263(m, l0, d)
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
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, e, n, o, p, q, f, r, s, c, t int32
	var u, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	m.StepsLeft = a - 1
	d = Fn8250(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 64
	g = 1
e:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8927672)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(o) <= 63 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+68))
	c = 0
	m.StepsLeft = a - 1
	t = Fn7325(m, l1, l3, l4, d+9, s, c, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		g = 0
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8927672)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 100, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8499(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, aH, V, aI, q, j, W, X, Y, r, Z, aa, s, t int32
	var ab, ac, u, v, ad, w, x, ae, y, z, af, ag, ah, ai, aj, ak int32
	var al, am, aJ, A, an, ao, B, ap, C, D, aq, E, F, ar, G, H int32
	var as, at, I, aK, aL, e, aM, aN, c, d, aO, aP, aQ, J, f, au int32
	var av, K, L, N, aR, aw, aS, O, g, ax, ay, P, Q, R, aT, az int32
	var aU, h, aA, i, aB, aV, aC, aD, k, aE, aF, aG, l, S, T, aW int32
	var U, aX, aY int32
	_, _, _ = aS, aU, aX
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = o - 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if aH&4 != 0 {
		goto g
	}
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(aJ+p<<2)))
	an = 0
	ao = 16
	B = int32(uint32(A) >> (uint(ao) % 32))
	if B != 0 {
		goto i
	}
	ap = an
j:
	if B != 0 {
		goto k
	}
	C = A
l:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto m
	}
	aq = 0
n:
	if D != 0 {
		goto o
	}
	E = C
p:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto q
	}
	ar = 0
r:
	if F != 0 {
		goto s
	}
	G = E
t:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto u
	}
	as = 0
v:
	if H != 0 {
		goto w
	}
	at = G
x:
	I = p<<5 | base.B2i32(A != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
b:
	if I <= 127 {
		goto y
	}
	m.StepsLeft = a - 1
	e = Fn6565(m, l0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aN = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	c = aN + 3
	m.StepsLeft = a - 1
	d = Fn11757(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aQ == 45 {
		goto B
	}
	O = 8414208
	if 2 <= uint32(c) {
		goto C
	}
	if c == 0 {
		az = O
		goto D
	}
	Q = d
	R = O
c:
	aT = 0
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aT)
	az = R
D:
	m.StepsLeft = a - 1
	aU = Fn24553(m, az)
	b = m.M
	a = m.StepsLeft
	h = e
E:
	aA = 0
	if c == aA {
		goto F
	}
	i = aA
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = d + i
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if aV == 0 {
		goto H
	}
	aC = i + 1
	if c != aC {
		i = aC
		goto G
	}
	U = h
d:
	m.StepsLeft = a - 1
	aX = Fn24553(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
g:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < V {
		goto I
	}
	al = n
J:
	if o != 0 {
		goto K
	}
	am = 0
L:
	I = am
	goto b
I:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = aI
	j = p
	W = n
	X = V
	Y = n
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto N
	}
	r = -1
O:
	Z = 0
	aa = 16
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = int32(uint32(s) >> (uint(aa) % 32))
	if t != 0 {
		goto P
	}
	ab = Z
Q:
	ac = 0
	if t != 0 {
		goto R
	}
	u = s
S:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto T
	}
	ad = ac
U:
	if v != 0 {
		goto V
	}
	w = u
W:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto X
	}
	ae = 0
Y:
	if x != 0 {
		goto Z
	}
	y = w
aa:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ab
	}
	af = 0
ac:
	if z != 0 {
		goto ad
	}
	ag = y
ae:
	if j != 0 {
		goto af
	}
	ah = ab | base.B2i32(s != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ag:
	ai = (r^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		q = q + 4
		j = j - aj
		W = ai
		X = ak
		Y = r
		goto M
	}
	al = ai
	goto J
N:
	r = Y
	goto O
P:
	ab = aa
	goto Q
R:
	u = t
	goto S
T:
	ad = 8
	goto U
V:
	w = v
	goto W
X:
	ae = 4
	goto Y
Z:
	y = x
	goto aa
ab:
	af = 2
	goto ac
ad:
	ag = z
	goto ae
af:
	ah = Z
	goto ag
K:
	am = al
	goto L
h:
	I = 0
	goto b
i:
	ap = ao
	goto j
k:
	C = B
	goto l
m:
	aq = 8
	goto n
o:
	E = D
	goto p
q:
	ar = 4
	goto r
s:
	G = F
	goto t
u:
	as = 2
	goto v
w:
	at = H
	goto x
y:
	m.StepsLeft = a - 1
	aK = Fn6566(m, l0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		m.StepsLeft = a
		return aK
	}
a:
	m.StepsLeft = a
	return 0
z:
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	J = 8414151
	if 2 <= uint32(c) {
		goto ah
	}
	if c == 0 {
		aw = J
		goto ai
	}
	L = d
	N = J
e:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(aR)
	aw = N
ai:
	m.StepsLeft = a - 1
	aS = Fn24553(m, aw)
	b = m.M
	a = m.StepsLeft
	h = e + 1
	goto E
ah:
	f = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = d + f
	av = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[88]))))
	if av == 0 {
		goto ak
	}
	*(*uint8)(unsafe.Add(b, uint32(au))) = uint8(av)
	K = f + 1
	if c-1 != K {
		f = K
		goto aj
	}
	L = d + K
	N = f + 8414152
	goto e
ak:
	L = au
	N = J + f
	goto e
C:
	g = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = d + g
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[89]))))
	if ay == 0 {
		goto am
	}
	*(*uint8)(unsafe.Add(b, uint32(ax))) = uint8(ay)
	P = g + 1
	if c-1 != P {
		g = P
		goto al
	}
	Q = d + P
	R = g + 8414209
	goto c
am:
	Q = ax
	R = O + g
	goto c
F:
	U = h
	goto d
H:
	if i == c-1 {
		goto an
	}
	aD = d + i
	k = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = k + aD
	aF = h + k
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if aG == 0 {
		goto ap
	}
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(aG)
	l = k + 1
	if i^-1+c != l {
		k = l
		goto ao
	}
	S = h + l
	T = l + aD
f:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(aW)
	U = S
	goto d
an:
	S = h
	T = aB
	goto f
ap:
	S = aF
	T = aE
	goto f
}
func Fn8537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn8533(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 57158168) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn11567(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn8538(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn6775(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412688)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn11526(m, j, 1, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn8542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn8533(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 57158168) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn11567(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn8543(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn6775(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412707)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn11526(m, j, 0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn8591(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8605781
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	j = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	r = Fn6756(m, p, q, d)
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
	t = Fn6719(m, d, k)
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
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, l, n, o, p, q, r, s, t, u, v, w, x, y, i int32
	var z, e, c, f, g, A, B, C, d, D, E, F, G, H, I, J int32
	var K, L, j int32
	_, _, _, _, _, _, _, _ = k, o, r, u, x, E, H, K
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn6275(m, l1, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	o = Fn6275(m, l1, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	r = Fn6275(m, l2, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	u = Fn6275(m, l2, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	x = Fn6275(m, l3, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if i == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	e = z
g:
	if 0 < e {
		goto h
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	e = -1
	goto g
h:
	c = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		d = g
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A <= c {
		d = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	d = C
c:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	E = Fn6275(m, l1, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	H = Fn6275(m, l2, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	K = Fn6275(m, l3, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = c + 1
	if e != j {
		c = j
		goto i
	}
	goto b
	goto b
}
func Fn8737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, g, h, l, n, o, p, c, q, r, s, t, u, v int32
	var i, j, w, x, y, z, A, B, f int32
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 12
	g = d + 4
	if e != 0 {
		goto c
	}
d:
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn8728(m, 0, e, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		f = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	s = Fn7916(m, c, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn8694(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u & -61441
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 6 {
		goto i
	}
	if i != 912 {
		goto j
	}
	j = 4096
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w | j
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	z = Fn8248(m, l0, y, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto b
	}
	goto h
i:
	j = 0
	goto k
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, o, e, p, f, q, j, r, g, s, k, t, l, u int32
	var n, v, w, x, y, d int32
	c = 0
	if l3 == c {
		f = c
		goto c
	}
	h = 58
	m.StepsLeft = a - 1
	i = Fn24545(m, l3, h)
	b = m.M
	a = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o == h {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	f = e - l3
c:
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	j = Fn8855(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn8859(m, j, l3, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(g == 0)|base.B2i32(8388607 < uint32(g)) != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	if uint32(k-256) < 4294967041 {
		d = c
		goto b
	}
	if l0 == 0 {
		goto g
	}
	n = l0
h:
	v = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	w = *(*int32)(unsafe.Add(b, uint32(l5)+36))
	m.StepsLeft = a - 1
	x = Fn6391(m, n, l2, k+g<<8, l4, l1, v, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a
	return d
d:
	e = i
	goto e
f:
	m.StepsLeft = a - 1
	p = Fn24553(m, l3)
	b = m.M
	a = m.StepsLeft
	f = p
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	t = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	l = Fn11567(m, t, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	n = l
	goto h
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549850)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 114, c, c)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549850)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, d, d)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549850)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 102, e, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8952(m, h, f, j, w, l0+32, int32(uint32(x)>>(uint(r)%32))&r, y)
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
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8950(m, h, f, j, w, l0+32, d+12, int32(uint32(x)>>(uint(r)%32))&r, y)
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
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aH = Fn8943(m, l1, l2<<3, c)
	a = m.M
	b = m.StepsLeft
	aA = 4199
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
	I = 10911104
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[93]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[90]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[91]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[92]))))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[93]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[90]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[91]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[92]))))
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
	aA = 4198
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
	y = 10911104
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[90]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[91]))))
	W = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[92]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[93]))))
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
	C = 10911104
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[93]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[90]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[91]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[92]))))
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
	aC = 4200
	goto i
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8402301)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 101, aD, aD)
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
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9289(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	return
}
func Fn9309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, g, k, t, l, n, h, f, o, u, c, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, d int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, p, av, q, aw, i int32
	m.StepsLeft = b - 1
	r = Fn8929(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn24546(m, 8402660, k)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto g
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto f
	}
c:
	h = 0
h:
	if h == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto d
	}
	o = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	v = Fn8537(m, u, c, f, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(N)
	if uint32(f) < 16 {
		i = o
		goto b
	}
	d = c + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ad)
	if uint32(f) < 24 {
		i = o
		goto b
	}
	e = c + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(at)
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
g:
	h = g
	goto h
i:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, p, 8493636)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 121, q, q)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn9390(m *base.Module, l0 int32, l1 int32) {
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
func Fn9670(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn7030(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8897(m, l0+8)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11763(m, h, i, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11763(m, k, l, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn11763(m, o, p, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b - 1
	Fn11761(m, l0, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	l = Fn9781(m, l0, 0, l1, l2, l3, l4, l5, l6)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8451183)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 150, d, d)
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
	o = Fn9781(m, l0, 1, l1, l2, l3, l4, l5, l6)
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
func Fn9851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, s, t, u, j, v, k, f, l, w, n, o, g int32
	var h, p, x, y, z, A, B, C, e, D, d int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	s = Fn9777(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		d = 1
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto f
	}
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	f = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn24546(m, 8429822, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto h
	}
c:
	g = 0
j:
	if g != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	B = Fn9776(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	if D == 0 {
		d = e
		goto b
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(j)))
	if base.B2i32(v == 1) == 0 {
		d = 0
		goto b
	}
	goto g
i:
	g = f
	goto j
k:
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(r)))
	if p == h {
		e = h
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn8594(m, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6740(m, g, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = h
		goto e
	}
	goto d
	goto d
}
func Fn9885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8626659
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8586541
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
func Fn9893(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn6530(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn6530(m, ac, ad)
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
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8626659
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8586541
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
func Fn9918(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn9919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn6530(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn6530(m, ac, ad)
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
func Fn9931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8626659
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8586541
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
func Fn9938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, g, h, E, F, x, j, ae, k, G, l, H, I, af, J, ag int32
	var K, L, n, i, c, y, d, N, O, P, z, o, ah, p, Q, q int32
	var R, S, ai, T, aj, U, V, r, A, e, f, W, X, B, s, ak int32
	var t, Y, u, Z, aa, al, ab, am, ac, ad, v, C, D int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto i
	}
	E = w
j:
	if E == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != 0 {
		goto l
	}
	j = 1
m:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x != ae {
		n = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G < k {
		n = j
		goto a
	}
	if G <= k {
		goto n
	}
o:
	if x != 0 {
		goto p
	}
	L = -1
q:
	n = L
a:
	i = n
e:
	if l2&3 == 0 {
		goto r
	}
	if l2&2 != 0 {
		goto s
	}
	if l2&1 != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
i:
	E = g
	goto j
k:
	if g != 0 {
		goto t
	}
	F = base.B2i32(h != 0)
u:
	i = F
	goto e
t:
	F = -1
	goto u
l:
	j = -1
	goto m
n:
	l = k<<2 - 4
	H = k + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H - 1
	if I <= 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(af+l)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(ag+l)))
	if uint32(K) < uint32(J) {
		n = j
		goto a
	}
	if uint32(K) <= uint32(J) {
		l = l - 4
		H = I
		goto v
	}
	goto o
w:
	i = 0
	goto e
p:
	L = 1
	goto q
r:
	m.StepsLeft = b
	return base.B2i32(i == 0)
b:
	m.StepsLeft = b
	return D
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto x
	}
	if e == 0 {
		goto y
	}
	if i != 0 {
		D = w
		goto b
	}
	if e != 0 {
		goto z
	}
	W = 0
A:
	if W == 0 {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != 0 {
		goto C
	}
	s = 1
D:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != ak {
		v = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y < t {
		v = s
		goto c
	}
	if Y <= t {
		goto E
	}
F:
	if B != 0 {
		goto G
	}
	ad = -1
H:
	v = ad
c:
	C = v
g:
	D = base.B2i32(C == 0)
	goto b
I:
	if N|base.B2i32(l2&1 == 0) != 0 {
		D = w
		goto b
	}
	goto f
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = base.B2i32(c != y) & base.B2i32(d != y)
	if base.B2i32(N == y)|i != 0 {
		goto I
	}
	if d != 0 {
		goto J
	}
	O = 0
K:
	if O == 0 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto M
	}
	o = 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ah {
		r = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q < p {
		r = o
		goto d
	}
	if Q <= p {
		goto O
	}
P:
	if z != 0 {
		goto Q
	}
	V = -1
R:
	r = V
d:
	A = r
h:
	m.StepsLeft = b
	return base.B2i32(A == 0)
J:
	O = c
	goto K
L:
	if c != 0 {
		goto S
	}
	P = base.B2i32(d != 0)
T:
	A = P
	goto h
S:
	P = -1
	goto T
M:
	o = -1
	goto N
O:
	q = p<<2 - 4
	R = p + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R - 1
	if S <= 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(ai+q)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(aj+q)))
	if uint32(U) < uint32(T) {
		r = o
		goto d
	}
	if uint32(U) <= uint32(T) {
		q = q - 4
		R = S
		goto U
	}
	goto P
V:
	A = 0
	goto h
Q:
	V = 1
	goto R
x:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b
	return 0
z:
	W = f
	goto A
B:
	if f != 0 {
		goto W
	}
	X = base.B2i32(e != 0)
X:
	C = X
	goto g
W:
	X = -1
	goto X
C:
	s = -1
	goto D
E:
	u = t<<2 - 4
	Z = t + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z - 1
	if aa <= 0 {
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(al+u)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(am+u)))
	if uint32(ac) < uint32(ab) {
		v = s
		goto c
	}
	if uint32(ac) <= uint32(ab) {
		u = u - 4
		Z = aa
		goto Y
	}
	goto F
Z:
	C = 0
	goto g
G:
	ad = 1
	goto H
}
func Fn10046(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn6702(m, l1, 128, c+12)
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
func Fn10070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, h, T, y, z, A, i, j, k, B, C, D, l, E, n, o int32
	var p, d, c, F, e, G, f, U, g, V, H, W, X, I, Y, Z int32
	var J, aa, ab, q, r, s, K, t, u, L, N, ac, ad, O, v, P int32
	var Q, R, w, S int32
	x = 0
	if base.B2i32(l1 == x)|base.B2i32(l0 == x) != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != T {
		goto a
	}
	if l2&3 == 0 {
		w = 1
		goto c
	}
	if l2&2 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+52))
	i = 0
	if A == i {
		n = i
		goto d
	}
	j = y
	k = z
	B = A
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C == D {
		goto g
	}
	n = C - D
d:
	if n != 0 {
		goto a
	}
h:
	w = 1
c:
	S = w
i:
	m.StepsLeft = b
	return S
e:
	S = 0
	goto i
a:
	w = 0
	goto c
b:
	if l2&1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+48))
	c = 0
	if d == c {
		goto j
	}
	F = d & 3
	if 4 <= uint32(d) {
		goto k
	}
	s = c
	K = c
l:
	t = o + s
	u = p + s
	L = K
	N = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = ac ^ ad | L
	v = 1
	P = N - v
	if P != 0 {
		t = t + v
		u = u + v
		L = O
		N = P
		goto m
	}
	Q = O
n:
	R = Q & 255
o:
	if R == 0 {
		goto h
	}
	goto a
g:
	l = 1
	E = B - l
	if E != 0 {
		j = j + l
		k = k + l
		B = E
		goto f
	}
	n = i
	goto d
j:
	R = 0
	goto o
k:
	e = c
	G = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = o + e
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = p + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+H))))
	I = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+I))))
	J = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	q = G | (U ^ V) | (W ^ X) | (Y ^ Z) | (aa ^ ab)
	r = e + 4
	if d&-4 != r {
		e = r
		G = q
		goto p
	}
	if F == 0 {
		Q = q
		goto n
	}
	s = r
	K = q
	goto l
}
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, v, e, j, g, k, w, l, n, h, o, p, x, y, q, i int32
	var r, z, s, t, f, A, B, C, D, u, E, d int32
	c = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn24546(m, 8785921, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto h
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto g
	}
c:
	h = 0
i:
	if h == 0 {
		goto d
	}
	o = 12
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l0 + o
	p = l0 + 108
	m.StepsLeft = a - 1
	x = Fn6739(m, h, e+o, 96, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto e
	}
	i = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn24546(m, 8508458, r)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto k
	}
	s = i + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		i = s
		r = t
		goto j
	}
e:
	f = 0
l:
	if f != 0 {
		goto m
	}
f:
	d = 1
	goto a
h:
	h = g
	goto i
b:
	m.StepsLeft = a
	return 0
k:
	f = i
	goto l
m:
	A = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if A != 4 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11761(m, B, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	u = Fn6309(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = u
	if u == 0 {
		d = c
		goto a
	}
	goto f
	goto f
}
func Fn10331(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, g, p, q, r, s, h, i, j, t, k, l, f, n int32
	var u, v, w, e int32
	d = 0
	o = m.G0
	c = o - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if l0 == d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if g == 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8459(m, g, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if i != 0 {
		goto c
	}
	f = 0
d:
	if f != h {
		goto e
	}
	n = 0
f:
	if n != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	v = Fn7309(m, c+16, h, s, r, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = Fn8596(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = 0
	if k < j {
		goto g
	}
	l = k
h:
	f = l
	goto d
g:
	l = j
	goto h
e:
	n = f
	goto f
}
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10325(m, l0, l2, 5527, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn10342(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8450(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 284
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6296(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6296(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	C = Fn8451(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	o = E
	goto g
}
func Fn10397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, f, k, l, n, g, o, h, p, q, r, s, t, i int32
	var u, v, e int32
	c = 0
	j = m.G0
	d = j - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		e = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k&16 == 0 {
		goto c
	}
	h = d + 16
	if l1 != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a - 1
	u = Fn10398(m, l0, l1, l2, l3, h, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626234)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 237, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	p = Fn8459(m, f, h, d+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = r & 199
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	i = t
	goto e
}
func Fn10402(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, f, j, k, l, g, n, h, o, p, q, r, s, t int32
	var u, v, w, e int32
	c = 0
	i = m.G0
	d = i - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		e = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if j&16 == 0 {
		goto c
	}
	h = d + 16
	m.StepsLeft = a - 1
	o = Fn8459(m, f, h, d+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	r = q & 199
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(r)
	s = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn10403(m, l0, s, t, h, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626209)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 237, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, A, l, g, B, n, C, D, E, F, o, G, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10395(m, l0, l2, 5589, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn10417(m, l0, l1, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = h
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	A = z & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(A)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8450(m, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 32
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6296(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6296(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	D = Fn8451(m, n, C, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	o = F
	goto g
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, g, e, k, l, n, o, p, q, r, f, s, h, t, i int32
	var u, c int32
	d = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch j - 3 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	case 3:
		goto g
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, h, 8656691)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, f, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = h
	goto a
g:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if k == -1 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	q = Fn8593(m, p, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = d
		goto a
	}
j:
	f = 174
	goto c
f:
	switch l3 - 672 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l3 != 64 {
		goto n
	}
	g = 51
o:
	e = g
d:
	if e != -1 {
		c = d
		goto a
	}
	f = 170
	goto c
e:
	if l1|l3 != 0 {
		f = 168
		goto c
	}
	c = d
	goto a
m:
	e = 53
	goto d
l:
	e = 54
	goto d
k:
	e = 52
	goto d
n:
	g = -1
	goto o
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	n = Fn8593(m, l, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	goto i
b:
	m.StepsLeft = a
	return 0
}
func Fn10538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10530(m, l0, l2, 5712, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn10547(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8450(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 280
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6296(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6296(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	C = Fn8451(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	o = E
	goto g
}
func Fn10609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, B, n, o, d, p, q, C, D, r, e, s, E int32
	var t, u, f, F, G, H, v, g, w, I, x, y, h, z, J, K int32
	var A, L, N, i int32
	j = 0
	if l0 == j {
		goto g
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	c = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn24546(m, 8754141, l)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto i
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn24546(m, 8662439, s)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto n
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto m
	}
d:
	f = 0
o:
	if f == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	G = Fn6727(m, f, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
i:
	d = c
	goto j
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if p != 0 {
		goto p
	}
	q = 0
q:
	m.StepsLeft = a - 1
	C = Fn6742(m, d, q, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		i = j
		goto b
	}
	goto l
p:
	q = l0 + 63
	goto q
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn24546(m, 8429822, w)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto s
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto r
	}
f:
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	i = 1
	goto b
n:
	f = e
	goto o
s:
	h = g
	goto t
u:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if z != 0 {
		goto w
	}
	A = l0 + 13
x:
	m.StepsLeft = a - 1
	L = Fn6740(m, h, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = a - 1
	J = Fn8594(m, z)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = J
	goto x
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, j, f, k, l, n, o, p, q, r, g, s, d int32
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn10390(m, l1, l3, e+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8694(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+92))
	if n&61440 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8451320)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786691, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a - 1
	o = Fn10685(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn10928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, f, 8553693)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, g, g)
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
	h = Fn6610(m, c, l1)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8553693)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524301, i, i)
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
func Fn11110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, d, j, f, k, l, n, o, p, q, r, s, g, t int32
	var u, v, w, h int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	d = Fn6602(m, 57164788)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn6573(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn7430(m, d, l, l3, l2, o, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	h = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8402795)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524299, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7423(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11761(m, v, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, n, c, e, o, p, q, r, s, h, t, i, u, f int32
	var v, w, x, y, z, A, d, B, j int32
	_ = z
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&1 != 0 {
		goto d
	}
	j = c
e:
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731669)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	e = Fn8242(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8252(m, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = t
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8893(m, u, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn11125(m, f, e, w, l0+8, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6329(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a - 1
	Fn8246(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = d
	goto e
f:
	m.StepsLeft = a - 1
	r = Fn7188(m, l0+8, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	goto g
h:
	i = 0
	goto i
}
func Fn11133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, n, c, e, o, p, q, r, s, h, t, i, u, f int32
	var v, w, x, y, z, A, d, B, j int32
	_ = z
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&1 != 0 {
		goto d
	}
	j = c
e:
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731654)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	e = Fn8242(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn7248(m, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = t
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8893(m, u, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn11125(m, f, e, w, l0+8, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6329(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a - 1
	Fn8246(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = d
	goto e
f:
	m.StepsLeft = a - 1
	r = Fn7188(m, l0+8, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	goto g
h:
	i = 0
	goto i
}
func Fn11325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn11315(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn11315(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn11336(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn11336(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, h, E, F, G, H, d, l, w, n, x, I, y, e, z, J int32
	var ai, K, aj, c, L, o, A, B, N, p, O, f, i, q, P, Q int32
	var R, S, ak, al, T, r, U, V, C, D, W, s, X, g, j, t int32
	var Y, Z, aa, ab, am, ac, an, u, ad, ae, k, v, af, ao, ag int32
	ah = m.G0
	h = ah - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		l = w
		n = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			aj = m.G0
			c = aj - 16
			m.G0 = c
			L = *(*int32)(unsafe.Add(a, uint32(J)))
			if L < 0 {
				k = -1
			} else {
				o = L & 7
				if int32(uint32(ai)>>(uint(K)%32))&K != 0 {
					if e == 0 {
						k = o
					} else {
						A = n
						B = l
						N = e
						p = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if p == 0 {
								O = *(*int32)(unsafe.Add(a, uint32(d)))
								f = 16711935
								i = 8
								q = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, q)&f
								P = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(P&f, i) | base.I32_rotr(P, q)&f
								m.StepsLeft = b - 1
								Fn11357(m, c+i, F)
								a = m.M
								b = m.StepsLeft
								Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, q)&f
								R = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(R&f, i) | base.I32_rotr(R, q)&f
							} else {
							}
							S = d + p
							ak = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
							al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
							T = ak ^ al
							*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
							*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
							r = 1
							U = (p + r) & 7
							V = N - r
							if V != 0 {
								A = A + r
								B = B + r
								N = V
								p = U
								continue
							}
							break
							break
						}
						k = U
					}
				} else {
					if e == 0 {
						k = o
					} else {
						C = n
						D = l
						W = e
						s = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if s == 0 {
								X = *(*int32)(unsafe.Add(a, uint32(d)))
								g = 16711935
								j = 8
								t = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, t)&g
								Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, t)&g
								m.StepsLeft = b - 1
								Fn11357(m, c+j, F)
								a = m.M
								b = m.StepsLeft
								Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, t)&g
								aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(aa&g, j) | base.I32_rotr(aa, t)&g
							} else {
							}
							ab = d + s
							am = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
							ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
							*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
							an = ac ^ am
							*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
							u = 1
							ad = (s + u) & 7
							ae = W - u
							if ae != 0 {
								C = C + u
								D = D + u
								W = ae
								s = ad
								continue
							}
							break
							break
						}
						k = ad
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = k
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				af = v
			} else {
				af = e
			}
			if v != 0 {
				w = l + e
				x = n + e
				y = v
				z = af
				l = w
				n = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		ag = ao
	} else {
		ag = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ag
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var t, d, l, n, o, f, g, h, i, p, j, b, k, u, q, v int32
	var e, r, w, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+108))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l
	if l3 != 0 {
		goto a
	}
	s = l
b:
	*(*int32)(unsafe.Add(c, uint32(l0)+108)) = s
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	n = 1073741824
	if uint32(n) <= uint32(l3) {
		goto c
	}
	o = l3
d:
	g = l1
	i = l2
	j = l3
	k = o
	f = g
	h = i
	p = j
	b = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	q = 1
	m.StepsLeft = a - 1
	Fn11382(m, h, f, b, l0+128, l0+32, d+12, int32(uint32(u)>>(uint(q)%32))&q)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	e = p - b
	if uint32(e) < uint32(b) {
		goto g
	}
	r = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = r
		f = g
		h = i
		p = j
		b = k
		goto e
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	s = w
	goto b
c:
	o = n
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	r = e
	goto h
}
func Fn11403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn11394(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn11394(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn11457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn9291(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn9291(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn11487(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, l, n, o, p, q, r, f, g, s, t int32
	var u, v int32
	var h int64
	i = m.G0
	c = i - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + 20
	m.StepsLeft = b - 1
	Fn8897(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11761(m, k, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn11763(m, n, o, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = r
d:
	g = 8965518
	m.StepsLeft = b - 1
	s = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8429822
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = b - 1
	t = Fn8900(m, e, c, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn8897(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11548(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, u, v, k, w, x, y, l, z, g, c, h, i, A int32
	var B, C, f, D, e, n, j, E, o, p, F, q, G, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn11567(m, s, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y == 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8686704)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786691, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	g = z
i:
	if g <= 0 {
		goto b
	}
	c = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = 0
	if base.B2i32(h == i)|base.B2i32(c < i) != 0 {
		f = i
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if A <= c {
		f = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	f = C
c:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	if l0 == D {
		goto k
	}
	r = c + 1
	if g != r {
		c = r
		goto j
	}
b:
	goto g
h:
	g = -1
	goto i
k:
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = 0
	if base.B2i32(e == n)|base.B2i32(c < n) != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	o = E + c<<2
	if j-1 != c {
		goto l
	}
	q = c
m:
	*(*int32)(unsafe.Add(b, uint32(e))) = q
d:
	m.StepsLeft = a - 1
	Fn11761(m, f, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	p = (j + (c ^ -1)) << 2
	if p != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	q = F - 1
	goto m
n:
	base.MemoryCopy(m, o, o+4, p)
	goto o
}
func Fn11575(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, l, n, f, o, g, h, p, q, r, s, i, t int32
	var u, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn11758(m, 8, 9076928, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = e
	if e == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	*(*int32)(unsafe.Add(b, uint32(n))) = k
	m.StepsLeft = a - 1
	f = Fn11769(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[95]))
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn6263(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	Fn11771(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn11761(m, t, 9076928, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = 0
	c = i
b:
	*(*int32)(unsafe.Add(b, _consts[96])) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	if f != 0 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn8589(m, l0)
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
	Fn8953(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, q)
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
	Fn8954(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn8589(m, l0)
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
	Fn8953(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, q)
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
	Fn8954(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn8589(m, l0)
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
	Fn8953(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, q)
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
	Fn8954(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11718(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, l, c, n, o, p, f, q, r, g, s, t int32
	var h int32
	m.StepsLeft = a - 1
	d = Fn11769(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[97])) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11769(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = e
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn11772(m, 57628788, 7406)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	n = *(*int32)(unsafe.Add(b, _consts[99]))
	if base.B2i32(k != c)&base.B2i32(n != c) == c {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn11571(m, 57628848)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[100])) = uint8(f)
	h = f
c:
	*(*int32)(unsafe.Add(b, _consts[101])) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	Fn11771(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[97])) = g
	s = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	Fn11771(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = 0
	h = g
	goto c
}
func Fn11720(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, h, i, d, b, o, j, p, q, k, e, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == 0 {
		goto b
	}
	h = f
c:
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	if i == 32 {
		goto d
	}
	k = h
	e = i
e:
	*(*int32)(unsafe.Add(a, _consts[11])) = e + 1
	l = k + e<<2
	*(*int32)(unsafe.Add(a, uint32(l+132))) = 7576
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 15849
	n = 0
f:
	*(*int32)(unsafe.Add(a, _consts[102])) = base.B2i32(n == 0)
	m.StepsLeft = c
	return
b:
	g = 74432924
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	h = g
	goto c
d:
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = c - 1
	b = Fn24565(m, d)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	j = 0
	if base.B2i32(o&3 == j)|base.B2i32(d == j) != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b == 0 {
		n = -1
		goto f
	}
	p = 74432916
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	k = b
	e = 0
	goto e
}
func Fn11759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, l, n, o, i, p, f, q, j, r, c, k int32
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	d = l0 - -64
	h = *(*int32)(unsafe.Add(b, _consts[103]))
	if h != 7380 {
		goto c
	}
	if d == 0 {
		c = g
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	if n == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	i = Fn24565(m, d)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		c = i
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786688, j, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = f
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		goto g
	}
	k = 0
h:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	if e == 0 {
		goto f
	}
	c = e
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	o = 1
	*(*uint8)(unsafe.Add(b, _consts[104])) = uint8(o)
	goto e
g:
	k = (c + 63) & -64
	goto h
}
func Fn11815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, X, y, aU, z, Y, A, B, aV, Z, aW, aa, j, c, aX int32
	var o, p, ab, C, aY, D, ac, E, F, aZ, ad, a0, ae, k, d, a1 int32
	var a2, a3, af, ag, ah, G, ai, aj, ak, H, al, I, am, J, an, ao int32
	var f, h, q, ap, aq, ar, K, as, at, L, r, au, N, s, t, O int32
	var av, aw, ax, ay, a4, a5, a6, az, a7, a8, a9, ba, aA, aB, aC, P int32
	var aD, aE, aF, Q, aG, R, aH, S, aI, aJ, g, i, u, aK, aL, aM int32
	var T, aN, aO, U, v, aP, V, w, x, W, aQ, aR, aS, aT, l int32
	e = 0
	n = 8890718
	m.StepsLeft = b - 1
	Fn24378(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn24545(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == X {
		goto j
	}
	y = X - n
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))))
	if aU != 0 {
		j = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	if z == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == 0 {
		j = e
		goto d
	}
	A = Y
	B = z + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aV = Fn24555(m, n, A, y)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != 0 {
		A = aa
		B = B + 4
		goto k
	}
	j = e
d:
	c = j
n:
	if c != 0 {
		goto o
	}
p:
	o = 8888977
	p = 0
	m.StepsLeft = b - 1
	Fn24378(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn24545(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == ab {
		goto q
	}
	C = ab - o
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))))
	if aY != 0 {
		k = p
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	if D == 0 {
		k = p
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		k = p
		goto e
	}
	E = ac
	F = D + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aZ = Fn24555(m, o, E, C)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae != 0 {
		E = ae
		F = F + 4
		goto r
	}
	k = p
e:
	d = k
u:
	if d == 0 {
		l = e
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		l = e
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a2+6) {
		l = e
		goto a
	}
	if (d^l0)&3 != 0 {
		goto v
	}
	if d&3 == 0 {
		f = d
		h = l0
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	if af == 0 {
		goto b
	}
	ag = 1
	ah = l0 + ag
	G = d + ag
	if G&3 == 0 {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto b
	}
	aj = 2
	ak = l0 + aj
	H = d + aj
	if H&3 == 0 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al == 0 {
		goto b
	}
	I = 3
	am = l0 + I
	J = d + I
	if J&I == 0 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto b
	}
	ao = 4
	f = d + ao
	h = l0 + ao
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = -2139062144
	if (16843008-q|q)&ap != ap {
		N = f
		s = q
		t = h
		goto h
	}
	aq = f
	ar = q
	K = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	as = 4
	at = K + as
	L = aq + as
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	au = -2139062144
	if (16843008-r|r)&au == au {
		aq = L
		ar = r
		K = at
		goto z
	}
	N = L
	s = r
	t = at
h:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto b
	}
	O = N + 1
	av = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay != 0 {
		O = O + aw
		av = ax
		goto A
	}
b:
	m.StepsLeft = b - 1
	a4 = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(a4+l0))) = uint16(a5)
	m.StepsLeft = b - 1
	a6 = Fn24553(m, l0)
	a = m.M
	b = m.StepsLeft
	az = a6 + l0
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l
B:
	m.StepsLeft = b - 1
	a9 = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a9+1) {
		l = e
		goto a
	}
	if (c^l0)&3 != 0 {
		goto C
	}
	if c&3 == 0 {
		g = c
		i = l0
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	if aA == 0 {
		goto c
	}
	aB = 1
	aC = l0 + aB
	P = c + aB
	if P&3 == 0 {
		goto D
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD == 0 {
		goto c
	}
	aE = 2
	aF = l0 + aE
	Q = c + aE
	if Q&3 == 0 {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	if aG == 0 {
		goto c
	}
	R = 3
	aH = l0 + R
	S = c + R
	if S&R == 0 {
		goto F
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	if aI == 0 {
		goto c
	}
	aJ = 4
	g = c + aJ
	i = l0 + aJ
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = -2139062144
	if (16843008-u|u)&aK != aK {
		V = g
		w = u
		x = i
		goto i
	}
	aL = g
	aM = u
	T = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	aN = 4
	aO = T + aN
	U = aL + aN
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-v|v)&aP == aP {
		aL = U
		aM = v
		T = aO
		goto G
	}
	V = U
	w = v
	x = aO
i:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(w)
	if w&255 == 0 {
		goto c
	}
	W = V + 1
	aQ = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT != 0 {
		W = W + aR
		aQ = aS
		goto H
	}
c:
	l = l0
	goto a
j:
	c = 0
	goto n
I:
	j = Z + 1
	goto d
l:
	Z = A + y
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aW == 61 {
		goto I
	}
	goto m
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX != 0 {
		goto B
	}
	goto p
q:
	d = 0
	goto u
J:
	k = ad + 1
	goto e
s:
	ad = E + C
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 == 61 {
		goto J
	}
	goto t
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = d
	s = a3
	t = l0
	goto h
w:
	f = G
	h = ah
	goto f
x:
	f = H
	h = ak
	goto f
y:
	f = J
	h = am
	goto f
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = c
	w = ba
	x = l0
	goto i
D:
	g = P
	i = aC
	goto g
E:
	g = Q
	i = aF
	goto g
F:
	g = S
	i = aH
	goto g
}
func Fn11951(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, d, f, j, k, l, n, o, p, q, r, e, s, t, g, h int32
	var u, v, w, b int32
	i = m.G0
	d = i - 16
	m.G0 = d
	f = 1
	m.StepsLeft = a - 1
	j = Fn8258(m, l0, 8879117)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn8258(m, l0, 8825692)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8258(m, l0, 8905098)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		b = -1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn8258(m, l0, 8901106)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = 1
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	s = Fn8258(m, l0, 8905050)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if g == 0 {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(g)+92))
	if h == 0 {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 8, 0, d+12)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	b = w
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn11973(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, d, r, s int32
	var t int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn6583(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c <= 204 {
		goto d
	}
	if c == 205 {
		goto e
	}
	if c == 786 {
		goto b
	}
	if c != 1059 {
		goto c
	}
b:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(b, uint32(s)+12))
	m.StepsLeft = a
	return t
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8688109)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 152, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a
	return o
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a
	return l
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a
	return j
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	switch c - 22 {
	case 0:
		goto h
	case 1:
		goto b
	default:
		goto c
	case 3:
		goto g
	case 4:
		goto f
	}
}
func Fn11986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ax = Fn8269(m, l1, l2, d+12)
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
	Fn6513(m, aJ)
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
	e = Fn5032(m, E&-8+24)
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
	H = Fn6510(m, c)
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
	aH = Fn24553(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn744(m, l0, l3, aH, e)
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
func Fn12059(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[110]))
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
	Fn691(m, l, o, p, q, n)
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
	Fn690(m, s, s)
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
	I = *(*int32)(unsafe.Add(b, _consts[110]))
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
func Fn12128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[111]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10978704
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
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[112])))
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
func Fn12191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, l, i, b, n, g, j, e, o, k, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if h == c {
		f = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(h != 123) | base.B2i32(l != 36)
	if i != 0 {
		goto b
	}
	b = d + 1
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = (n - 48) & 255
	if 9 < uint32(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((j-48)&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g*10 + j - 48
	e = b + 3
e:
	if i != 0 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 125 {
		f = c
		goto a
	}
	k = e + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 1
a:
	return f
b:
	b = d
	goto c
d:
	e = b + 2
	goto e
f:
	k = e
	goto g
}
func Fn12374(m *base.Module, l0 int32) {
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
	Fn12288(m, e, 8395762, 0)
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
func Fn12379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, n, o, p, q, f, r, g, s, h, i, j, t int32
	var e int32
	m.StepsLeft = a - 1
	d = Fn12619(m, l0)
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
	j = Fn12634(m, l0, base.I32_rotr(h&i, g)|base.I32_rotr(h, int32(24))&i)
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
func Fn12385(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12293(m, b)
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
	k = Fn12289(m, b, l1, 0)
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
func Fn12398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, n, i, o, c, j, p, q, e, r, s, t, u, d, k int32
	var v, w, x, y, l, f int32
	g = l1 - 1
	m.StepsLeft = a - 1
	h = Fn12395(m, l0, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	l = h
e:
	f = l
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	if l2 == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	c = o + g*40
	m.StepsLeft = a - 1
	j = Fn12363(m, c, l2, base.I64_extend_i32_s(l3), -1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	d = j
g:
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(k)+64)) = d
	m.StepsLeft = a - 1
	Fn12296(m, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	x = Fn12287(m, w, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto c
b:
	l = i
	goto e
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(q)+80)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if r&2 == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+18)))
	if s == e {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn12365(m, c, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto g
h:
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(e)
	f = 0
	goto c
}
func Fn12416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = Fn12428(m, l0, g, l2, l3, l4)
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
func Fn12431(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12418(m, l0, d, l1, c)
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
	Fn12432(m, e, c, l1)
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
func Fn12465(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn12254(m, 8422015, c)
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
	k = Fn12292(m, j, d, -1, e, -1)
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
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	if n != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[114]))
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
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 57636660
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = s - p
	t = 57636696
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = u - 1
	goto e
}
func Fn12487(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	v := m.M
	var i, j, k, c, l, n, o, p, d, u, q int32
	var e, r, b, f, s, g, t, h int64
	if 8 <= uint64(l0) {
		goto b
	}
	if uint64(l0) < 2 {
		q = 0
		goto c
	}
	g = l0
	o = 40
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g << 1
	p = o - 10
	if uint64(g) < 4 {
		g = t
		o = p
		goto d
	}
	h = t
	d = p
a:
	u = int32(*(*uint16)(unsafe.Add(v, uint32(base.I32_wrap_i64(h)&7<<1)+uint32(_consts[118]))))
	q = d + u - 10
c:
	m.StepsLeft = a
	return base.I32_extend16_s(q)
b:
	i = 40
	if 256 <= uint64(l0) {
		goto e
	}
	b = l0
	c = i
f:
	if uint64(b) < 16 {
		h = b
		d = c
		goto a
	}
	f = b
	l = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int64(uint64(f) >> 1)
	n = l + 10
	if 31 < uint64(f) {
		f = s
		l = n
		goto g
	}
	h = s
	d = n
	goto a
e:
	e = l0
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int64(uint64(e) >> 4)
	k = j + 40
	if 4095 < uint64(e) {
		e = r
		j = k
		goto h
	}
	b = r
	c = k
	goto f
}
func Fn12501(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, l, g, n, o, p, q, r, s, t, d, h int32
	var i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if uint32(e) < uint32(k) {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if l != 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(n + g)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, 12, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = base.B2i32(t != 2)
a:
	h = d
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.G0 = b + 48
	m.StepsLeft = c
	return i
b:
	m.StepsLeft = c
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	h = 0
	i = 3594
	goto d
}
func Fn12524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn12254(m, 8989633, c)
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
func Fn12588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		d = 9076928
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e == 0 {
		d = 9034334
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 3
	m.StepsLeft = c - 1
	i = Fn12255(m, 100, b+32, 9034324, b+16)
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
	Fn12224(m, l1, 8820259, b)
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
func Fn13017(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, D, i, E, j, r, s, t, u, k, e, d, l, F int32
	var n, G, o, v, w, x, y, p, f, z, A, B, C, q int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((g-43)&255) {
		q = l0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((h-43)&255) {
		k = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn13017(m, D)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn13017(m, E)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&268435457 != 268435456 {
		goto d
	}
e:
	if h == 44 {
		goto f
	}
	t = j
g:
	e = t
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 1 < uint32((l-43)&255) {
		p = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	n = Fn13017(m, F)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o = Fn13017(m, G)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v&268435457 != 268435456 {
		goto i
	}
j:
	if l == 44 {
		goto k
	}
	x = o
l:
	f = x
m:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&268435457 != 268435456 {
		goto n
	}
o:
	if g == 44 {
		goto p
	}
	B = f
q:
	m.StepsLeft = b
	return B
a:
	m.StepsLeft = b
	return q
b:
	e = k
	goto h
r:
	if base.B2i32(r&536870913 != 536870912)&base.B2i32(s&268435457 != 268435456) != 0 {
		k = c
		goto b
	}
	if h == 44 {
		goto s
	}
	u = i
t:
	k = u
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&536870913 != 536870912 {
		goto r
	}
	goto e
f:
	t = i
	goto g
s:
	u = j
	goto t
u:
	if base.B2i32(z&536870913 != 536870912)&base.B2i32(A&268435457 != 268435456) != 0 {
		q = l0
		goto a
	}
	if g == 44 {
		goto v
	}
	C = e
w:
	q = C
	goto a
c:
	f = p
	goto m
x:
	if base.B2i32(v&536870913 != 536870912)&base.B2i32(w&268435457 != 268435456) != 0 {
		p = d
		goto c
	}
	if l == 44 {
		goto y
	}
	y = n
z:
	p = y
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w&536870913 != 536870912 {
		goto x
	}
	goto j
k:
	x = n
	goto l
y:
	y = o
	goto z
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&536870913 != 536870912 {
		goto u
	}
	goto o
p:
	B = e
	goto q
v:
	C = f
	goto w
}
func Fn13054(m *base.Module, l0 int32, l1 int32) {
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
	Fn13038(m, l, j, q, 64)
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
func Fn13065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, l, n, g, h, i, j, o, p, q, r, k int32
	_ = o
	d = l2
	if l1 == 0 {
		goto a
	}
	e = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&532480 == 0 {
		goto e
	}
	if f&524288 != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 114 {
		j = g
		goto b
	}
	h = c + 12
g:
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		c = i
		goto d
	}
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	m.StepsLeft = a
	return
h:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	if d != j {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn13065(m, l0, q, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if k != 0 {
		e = k
		goto c
	}
	goto a
b:
	goto h
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = l
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = n + 8
	goto g
i:
	m.StepsLeft = a - 1
	o = Fn13066(m, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
}
func Fn13223(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, n, o, p, f, q, r, s, g int32
	var t, u, v, w, x int32
	_, _ = r, u
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c = Fn13270(m, l0, h, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	d = Fn13270(m, l0, j, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn12765(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	e = 0
	m.StepsLeft = a - 1
	l = Fn13281(m, c, e, d, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	u = Fn12292(m, t, 8862986, -1, g, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn12765(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
i:
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn12292(m, q, 8563442, -1, f, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn12364(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn13271(m, l0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, e, d, A, o, f, g, h, p, q, r, i, s, j int32
	var k, l, t, u, v, n, w, x, B, C, D, E int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, _consts[15]))
	e = *(*int32)(unsafe.Add(b, uint32(z)+92))
	if l1 == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if d == A {
		goto e
	}
f:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8713565
	t = 5
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8837374, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4471(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto j
e:
	o = 16
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = l1 + o
	h = e + o
	p = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto l
	}
	j = q - r
d:
	if j == 0 {
		goto a
	}
	goto f
l:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto k
	}
	j = f
	goto d
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
c:
	m.StepsLeft = a
	return
}
func Fn13569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, c, u, k, l, g, h, n, o, v, w, p, e, q int32
	var f, r, x, s, y, t, z, A, B, C int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i == 8 {
		goto b
	}
	t = i
c:
	switch t&255 - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn715(m, l0, l3, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.StepsLeft = a
	return B - 1
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return -1
f:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = A
	m.StepsLeft = a
	return 0
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)+16))
	c = *(*int32)(unsafe.Add(b, _consts[121]))
	if d != c {
		goto h
	}
	s = j
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return 0
j:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	t = y
	goto c
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 != 0 {
		goto k
	}
	p = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = base.B2i32(e == c)
	if e == c {
		f = q
		goto a
	}
	if e != 0 {
		p = e
		goto l
	}
	f = q
a:
	r = f
m:
	if r == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = x
	goto i
k:
	k = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if k == 0 {
		goto n
	}
	l = k + 1
	g = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l - 1
	n = 0
	o = base.B2i32(h != n)
	if h == n {
		f = o
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		l = h
		g = g + 4
		goto o
	}
	f = o
	goto a
n:
	r = 0
	goto m
g:
	m.StepsLeft = a
	return 0
}
func Fn13571(m *base.Module, l0 int32, l1 int32) {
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
	Fn13572(m, f, l1, 742, 1, 0)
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
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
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
func Fn13574(m *base.Module, l0 int32, l1 int32) {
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
	Fn13572(m, f, l1, 745, k, k)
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
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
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
func Fn13579(m *base.Module, l0 int32, l1 int32) {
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
	Fn13572(m, f, l1, 750, l, l)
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
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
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
	r = Fn24429(m, j)
	b = m.M
	a = m.StepsLeft
	k = r
	goto h
}
func Fn13582(m *base.Module, l0 int32, l1 int32) {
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
	Fn13572(m, f, l1, 753, 1, 0)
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
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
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
func Fn13632(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn715(m, d, c+12, i)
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
	Fn691(m, k, l, n, n, j)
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
	Fn13676(m, y, o, l1)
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
	Fn690(m, g, g)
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
func Fn13666(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, q, k, r, c, s, l, n, t, o, d, p, u, v, e int32
	var f, g, h, w, x, y int32
	i = 0
	j = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != j {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o == 0 {
		goto b
	}
	d = o
f:
	p = 16
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn24553(m, d+p)
	b = m.M
	a = m.StepsLeft
	if u == v {
		goto b
	}
	e = c
	f = 9
	g = 1
	h = p
c:
	m.StepsLeft = a - 1
	Fn691(m, f, g, 0, h, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a - 1
	Fn4523(m, x, 8491608, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = 0
		f = j
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn708(m, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto f
	}
	e = c
	f = 9
	g = l
	h = 16
	goto c
}
func Fn13688(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, v, d, w, o, g, x, p, q, y, r, c, e, z int32
	var A, h, B, s, i, t, j, k, C, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == f {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	d = v
b:
	if d == 0 {
		u = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch w - 9 {
	case 0, 4:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	r = y
g:
	c = r
	e = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		u = e
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn13689(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	h = z + e
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B == 1 {
		goto h
	}
i:
	i = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if t != 0 {
		c = t
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if d == j {
		goto k
	}
	if j != 0 {
		i = j
		goto j
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4523(m, k, 8979890, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	c = k
	e = h
	goto a
c:
	m.StepsLeft = a
	return u
f:
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto e
	}
	g = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if x == 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if p != 0 {
		g = p
		goto l
	}
e:
	q = 0
n:
	r = q
	goto g
m:
	q = g
	goto n
d:
	m.StepsLeft = a
	return 0
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s != 0 {
		c = s
		e = h
		goto a
	}
	goto i
k:
	c = 0
	e = h
	goto a
}
func Fn13711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = Fn5010(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn4557(m, e, 8, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 28
	m.StepsLeft = a - 1
	Fn13712(m, d, 8619845, 0, 8739208, 36)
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
	o = Fn13713(m, c+12, d, l2, 0, c+24, l3-g, l4)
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
	Fn13714(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13720(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var s, e, b, t, d, j, f, h, i, u, v, w, n, x, k, y int32
	var o, z, A, p, B, q, C, l, c, D, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	b = l0
g:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		r = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	d = e + 12
	j = 0
	if base.B2i32(b == j)|base.B2i32(d == j) == j {
		goto h
	}
	if d == 0 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
i:
	l = -1
f:
	c = l
c:
	if c < 0 {
		goto b
	}
	if uint32(c) <= 255 {
		goto j
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto d
	}
	if 1048575 < uint32(c-65536) {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = b + D
	goto g
e:
	m.G0 = e + 16
	m.StepsLeft = g
	return r
k:
	r = -1
	goto e
b:
	goto k
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = f & 255
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= f {
		goto l
	}
	if i < 2 {
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < u {
		goto a
	}
	if uint32(f) <= 4294967263 {
		goto m
	}
	if i == 2 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < w {
		goto a
	}
	if uint32(f) <= 4294967279 {
		goto n
	}
	if uint32(i) < 4 {
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = h<<18&1835008 | A&63<<12
	if uint32(p-1114112) < 4293918720 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	q = 63
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	c = B&q | C&q<<6 | p
	goto c
l:
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = h
	goto c
m:
	if uint32(f) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	c = h<<6&1984 | v&63
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	n = h << 12 & 61440
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	k = n | x&63<<6
	if uint32(k) < 2048 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = k | y&63
	if uint32(k) < 55296 {
		l = o
		goto f
	}
	if uint32(n) < 57344 {
		goto a
	}
	l = o
	goto f
j:
	if 31 < uint32(c) {
		goto d
	}
	if 13 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn13740(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, e, j, k, l, n, d, f, g int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	goto h
}
func Fn13786(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn13772(m, c, l1)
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
	x = Fn13760(m, c, l1)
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
	v = Fn13769(m, c, l1)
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
	t = Fn13758(m, c, l1)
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
	r = Fn13755(m, c, l1)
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
	p = Fn13753(m, c, l1)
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
	d = Fn13785(m, c, h, i)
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
	k = Fn13745(m, d, l1)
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
	n = Fn13746(m, d)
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
func Fn13847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[123])))
	if e != 255 {
		goto a
	}
	if c == 35 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	d = l1
d:
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 11176782
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8607
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (g ^ -1)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h + (i ^ -1)
	m.StepsLeft = b - 1
	j = Fn13817(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j != 0 {
		d = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8608
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b
	return 0
}
func Fn13881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[124]))))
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
	Fn13804(m, l, c, 28)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
i:
	m.StepsLeft = a - 1
	o = Fn13883(m, l0, d, l2)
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[124]))))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g | r
	goto g
}
func Fn14181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, i, e, n, f, o, g, c, h, p int32
	j = l4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = k + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(d) {
		goto b
	}
	c = d
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	h = c
d:
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 0
	goto d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = d - i
	n = base.I32_div_s(e, int32(12))
	if 4294966271 < uint32(n) {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn2375(m, i, e+12288)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + 12288
	c = g
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto f
}
func Fn14269(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn5491(m, e)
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
	c = Fn24553(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5032(m, c&-8+24)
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
	q = *(*int32)(unsafe.Add(b, _consts[72]))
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
	Fn13622(m, 11, 1)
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
	Fn13622(m, 11, 1)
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
func Fn14300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, k, l, g, n, h, o, p, q, r, s, t int32
	var u int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto f
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = i << 2
	if f != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
h:
	base.MemoryFill(m, e, int32(0), f)
	goto i
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = n << 2
	if h != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
}
func Fn14335(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
	Fn13622(m, 11, 1)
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
func Fn14338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, c, k, l, f, n, d, e, o, i, p, q, r int32
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	c = j
b:
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn5507(m, l, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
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
	d = Fn24553(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5032(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[72]))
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
e:
	base.MemoryCopy(m, i, f, d)
	goto f
}
func Fn14442(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	var t int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 24
	m.StepsLeft = a - 1
	j = Fn728(m, i, 8527722, c+16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	g = Fn5472(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn14660(m, g, l1, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8840991, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14464(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5203(m)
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
	w = Fn5218(m, l0, 8927027)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5214(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[72]))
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
	x = 8976517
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
	W = Fn24439(m, o)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	Y = Fn24439(m, X)
	b = m.M
	a = m.StepsLeft
	if W-Y == 0 {
		goto i
	}
	D = 8973685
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
	ab = Fn24439(m, u)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	ad = Fn24439(m, ac)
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
	ae = Fn1441(m, h, l1)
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
	ag = Fn1443(m, h, l1)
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
	Fn5202(m, g)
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
	U = Fn24439(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn24439(m, k)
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
	Z = Fn24439(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn24439(m, r)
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
func Fn14474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn728(m, i, 8617548, c+16)
	a = m.M
	b = m.StepsLeft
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn14475(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
}
func Fn14515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, e, k, l, n, c, o, f, p, q, r, s int32
	var t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4440(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v
c:
	h = 57624728
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == k {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = o + 16
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - f) >> 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4696(m, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[62]))
		c = n
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn14519(m *base.Module, l0 int32) {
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
	Fn4616(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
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
	Fn4616(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5029(m, c)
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
	Fn4616(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, h)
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
	Fn4616(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5029(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14552(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn14552(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		i = q
		goto d
	}
	goto e
	goto e
}
func Fn14625(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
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
	c = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
func Fn14628(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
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
	c = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
func Fn14629(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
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
	c = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
func Fn14631(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn13622(m, 11, 1)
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
	d = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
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
func Fn14655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	D = Fn24540(m, e+16, l1+16, s)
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
	J = Fn4452(m, l0, l1, l2, l3, l4)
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
	y = Fn4538(m, l1)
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
	w = 57623504
	goto q
}
func Fn14846(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if i == 8 {
		goto d
	}
	e = 0
e:
	m.StepsLeft = c - 1
	k = Fn729(m, h, e, 8627340, b)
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
	Fn4523(m, f, 8461970, f)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn14883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if c != 0 {
		goto b
	}
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	if e != 0 {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	if g != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	if i != 0 {
		goto h
	}
i:
	k = int32(*(*uint8)(unsafe.Add(b, _consts[130])))
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4700(m, 57641448)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(b, _consts[126])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4700(m, 57641432)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4700(m, 57641464)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[128])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4700(m, 57641496)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[129])) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn4700(m, 57641480)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[130])) = 0
	goto k
}
func Fn15000(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o int64
	var e, b, f, p, q, g, h, i, j, k, r, c, d, l int32
	_ = r
	*(*int32)(unsafe.Add(a, uint32(l0)+2756)) = l1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+564))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = b & -3
	if f != 1 {
		goto a
	}
b:
	g = e | 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = g
	h = 2
	i = base.B2i32(b&-2 == h)
	j = i | h
	if b == 4 {
		goto d
	}
	k = i
e:
	r = base.B2i32(b == 2)
	if b == 2 {
		goto f
	}
	c = k
g:
	if f == 1 {
		goto h
	}
	d = c | 4
i:
	if b == 2 {
		goto j
	}
	l = d
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+2752)) = l
	return 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if q&1 == 0 {
		g = e
		goto c
	}
	goto b
d:
	k = j
	goto e
f:
	c = j
	goto g
h:
	d = c
	goto i
j:
	l = d | 8
	goto k
}
func Fn15079(m *base.Module, l0 int32) int32 {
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
func Fn15155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, f, r, g, h, i, j, s, k, l int64
	var n, t, u, v, o, c, w, d, p int32
	q = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if n == 0 {
		e = int64(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
		if e == 0 {
			t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			d = t
		} else {
			f = int64(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
			if f == 0 {
				u = *(*int32)(unsafe.Add(a, uint32(l0)+216))
				d = u
			} else {
				r = int64(*(*int32)(unsafe.Add(a, uint32(l0)+212)))
				g = r * f
				h = 63
				i = -8192
				j = 14
				s = int64(*(*int32)(unsafe.Add(a, uint32(l0)+216)))
				k = s * e
				v = m.G0
				o = 16
				c = v - o
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(k+k>>(uint(h)%64)-i) >> (uint(j) % 64)))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(g+g>>(uint(h)%64)-i) >> (uint(j) % 64)))
				m.StepsLeft = b - 1
				w = Fn15005(m, c+8)
				a = m.M
				b = m.StepsLeft
				m.G0 = c + o
				d = w
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		p = d
	} else {
		p = n
	}
	l = base.I64_extend_i32_s(p) * q
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(l+l>>63+32768) >> 16))
}
func Fn15171(m *base.Module, l0 int32) int32 {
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
func Fn15174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, j, x, k, l, y, n, z, A, o, p, B, q, C, D int32
	var e, f, g, r, s, t, h, u, i, E, v, c int32
	_ = z
	w = m.G0
	d = w - 16
	m.G0 = d
	m.StepsLeft = a - 1
	j = Fn14983(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	k = d + 12
	m.StepsLeft = a - 1
	l = Fn14982(m, l0, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n != 0 {
		c = n
		goto b
	}
	if uint32((l+32767)&65535) < 2 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	p = Fn14983(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto b
	}
f:
	m.StepsLeft = a - 1
	q = Fn14991(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	e = 0
	if l2 == e {
		i = e
		goto c
	}
	f = D
	g = l1
	r = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s == t {
		goto h
	}
	i = s - t
c:
	m.StepsLeft = a - 1
	Fn14993(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	v = 0
j:
	c = v
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	z = Fn15002(m, l0, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o != 0 {
		c = o
		goto b
	}
	if l == 32769 {
		goto f
	}
	goto e
h:
	h = 1
	u = r - h
	if u != 0 {
		f = f + h
		g = g + h
		r = u
		goto g
	}
	i = e
	goto c
i:
	v = 2
	goto j
}
func Fn15233(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, h, l, i, j, n, o, f, g, p, q, r, s, t int32
	var u, v, d int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == e {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	i = l0 + 36
	m.StepsLeft = c - 1
	j = Fn15244(m, i, l1, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	g = Fn14955(m, l, f+1, b+4)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn14992(m, u, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = g
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
c:
	if f != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(s)
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, g, r, f)
	goto f
}
func Fn15349(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, f, l, n, o, g, p, q, r, e, h, i, s, t int32
	var u, v, w, x, j, y int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+504))
	l = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn14936(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e
	h = e
	i = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+156))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn14911(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	w = *(*int32)(unsafe.Add(a, uint32(v)+156))
	m.StepsLeft = b - 1
	Fn14910(m, l, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = y
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+84))
	e = o
	goto d
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	h = q
	i = g
	goto e
}
func Fn15361(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn14983(m, l1, i)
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
	l = Fn15003(m, l1, 22183424, f)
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
	h = Fn14983(m, l1, q)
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
	t = Fn14990(m, l1, s, l0+160)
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
func Fn15395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, g, i, j, e, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, f int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if uint32(l1) <= 255 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn15003(m, l0, 22184112, c+11)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	d = 128
	o = n - d
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	q = p - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	s = r - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	u = t - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	w = v - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(w)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	if l1&4 != 0 {
		goto d
	}
	g = 22184080
e:
	m.StepsLeft = b - 1
	i = Fn15003(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = i
	goto b
d:
	g = 22184048
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn15403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn15402(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn14910(m, c, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	Fn14910(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.StepsLeft = b - 1
	Fn14910(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn14910(m, c, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn14910(m, c, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn14910(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn14910(m, c, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn15414(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, i, p, j, e, q, k, f, g, r, l, h, n, s, c, o int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = base.B2i32(i == 45)
	j = l0 + p
	e = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e&248)>>3))+uint32(_consts[131]))))
	if int32(uint32(q)>>(uint(e&7)%32))&1 == d {
		c = d
		goto a
	}
	k = e
	f = j + 1
	g = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3274 < base.I32_extend16_s(g) {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))))
	l = r + g*10
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	n = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h&248)>>3))+uint32(_consts[131]))))
	if int32(uint32(s)>>(uint(h&7)%32))&n != 0 {
		k = h
		f = f + n
		g = l
		goto b
	}
	c = l
a:
	if i == 45 {
		goto d
	}
	o = c
e:
	m.StepsLeft = b
	return base.I32_extend16_s(o)
c:
	c = 32767
	goto a
d:
	o = 0 - c
	goto e
}
func Fn15466(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var i, d, g, h, e, f, j, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < i {
		goto b
	}
	d = 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(g) {
		b = d
		goto a
	}
	e = g
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch j - 9 {
	case 0, 23:
		goto d
	case 1, 4:
		goto e
	default:
	case 17:
		b = d
		goto a
	case 50:
		goto f
	}
b:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto b
f:
	b = 1
	goto a
e:
	b = 2
	goto a
d:
	if f != h {
		e = f
		goto c
	}
	b = d
	goto a
}
func Fn15509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, e, g, q, r, s, t, h, u, v, i, w, x int32
	var j, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	i = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i != 0 {
		n = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = h
	k = x
d:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f + k
	n = l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
a:
	g = l1 << 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+428))
	r = *(*int32)(unsafe.Add(a, uint32(d)+432))
	s = *(*int32)(unsafe.Add(a, uint32(r+g)))
	j = g + q
	k = s
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn15615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn16077(m *base.Module, l0 int32) {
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
func Fn16293(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn16529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn16536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	x := m.M
	var g, h, i, c, d, j, e, k, b, l, n, o, p, q, f, r int32
	var s, t, u, v, w int32
	g = 0
	if g < l2 {
		h = int32(uint32(l3) >> 16)
		i = l3 & 65535
		c = l0
		d = l1
		j = l2
		e = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			k = *(*int32)(unsafe.Add(x, uint32(d)))
			b = 16
			l = int32(uint32(k) >> (uint(b) % 32))
			n = l * i
			o = 65535
			p = k & o
			q = i * p
			f = n + p*h + int32(uint32(q)>>(uint(b)%32))
			r = f<<(uint(b)%32) | q&o
			s = e - r
			*(*int32)(unsafe.Add(x, uint32(c))) = s
			t = l * h
			if uint32(f) < uint32(n) {
				u = t + 65536
			} else {
				u = t
			}
			v = 4
			w = j - 1
			if w != 0 {
				c = c + v
				d = d + v
				j = w
				e = s - (int32(uint32(f)>>(uint(b)%32)) + u) - base.B2i32(uint32(e) < uint32(r))
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16575(m *base.Module, l0 int32, l1 int32) {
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
func Fn16609(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn16577(m, n, 0)
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn16578(m, n, z)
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
func Fn16770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn698(m, 3, 8488880, 0)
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
	Fn698(m, 2, 8968300, 0)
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
	Fn698(m, 3, 8488841, 0)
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
func Fn16773(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn16772(m, d, c+12, 1)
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
	C = *(*int32)(unsafe.Add(a, _consts[36]))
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
		q = 8620802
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
	H = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	e = H
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c)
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
	Fn691(m, 1, h, r, r, g)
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
	Fn690(m, j, j)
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
	q = 8667596
	goto d
i:
	e = 8681743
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
func Fn16782(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn16772(m, d, c+12, 1)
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
	w = *(*int32)(unsafe.Add(b, _consts[36]))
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
		p = 8620802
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
	B = Fn686(m, f)
	b = m.M
	a = m.StepsLeft
	e = B
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn697(m, 1, 8599670, c)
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
	Fn691(m, 1, h, q, q, g)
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
	Fn16761(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16626(m, F, G)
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
	Fn690(m, i, i)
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
	p = 8667596
	goto d
i:
	e = 8681743
	goto b
k:
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+16))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	e = A + 16
	goto b
}
func Fn16811(m *base.Module) {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if i == 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn16679(m, 57643816)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a - 1
	k = Fn1535(m, d+12, 4, f)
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
	s = Fn1724(m, 57536270)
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
	Fn16741(m, c+4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		r = 1
		*(*uint8)(unsafe.Add(b, _consts[133])) = uint8(r)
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
func Fn16957(m *base.Module, l0 int32, l1 int64) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 23191936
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
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = j - l1
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(g))) = k + l1
	c = c + 16
	goto e
}
func Fn16989(m *base.Module, l0 int32, l1 int32) {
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
	Fn16979(m, l1, 23194240, q-p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16979(m, l1, c+6, 10)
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
func Fn17021(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, d, e, o, f, g, p, q, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	k = Fn728(m, i, 8846120, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, e, f+g, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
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
	Fn697(m, 1, 8422167, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17025(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, f int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn728(m, h, 8862314, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if s != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8639985, f)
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
	m.StepsLeft = b - 1
	Fn697(m, 1, 8422167, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17027(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, c, e, n, o, p, d, q, r, s, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(b, _consts[137]))
	l = *(*int32)(unsafe.Add(b, _consts[138]))
	c = l
	e = k * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+44)))
	if p&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn755(m, l1, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 24
	c = c + f
	e = e - f
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	goto g
}
func Fn17046(m *base.Module, l0 int32) {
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
	f = Fn425(m, 8869716, 10)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn425(m, 8864560, 13)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8782889
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8430727
	m.StepsLeft = a - 1
	Fn1418(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8584630
	d = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l + d
	m.StepsLeft = a - 1
	Fn1418(m, 2, c+d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8593661
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o + 16
	m.StepsLeft = a - 1
	Fn1418(m, 2, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1471(m, l0)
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
func Fn17085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, i, j, k, l, n, d, e, o, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == h {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if j != k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != l2 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i
	m.StepsLeft = b
	return
a:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c + d
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn17096(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_ = h
	if l0 != 0 {
		b = l0
	} else {
		b = 57644184
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if d != 0 {
		} else {
			e = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
			if e == 0 {
				*(*int32)(unsafe.Add(a, _consts[140])) = 10665
				f = 1
				*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(f)
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if g != 0 {
			} else {
				h = 57644176
				i = *(*int32)(unsafe.Add(a, _consts[141]))
				*(*int32)(unsafe.Add(a, _consts[141])) = b
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
			}
		}
	}
	return
}
func Fn17099(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	_ = i
	if l0 == 28 {
		*(*int32)(unsafe.Add(a, _consts[140])) = l1
		m.StepsLeft = b
		return
	}
	if uint32(l0) <= 28 {
		c = 57644184
		d = *(*int32)(unsafe.Add(a, _consts[142]))
		if d != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[142]))
			if e != 0 {
			} else {
				f = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
				if f == 0 {
					m.StepsLeft = b - 1
					Fn17099(m, 28, 10665)
					a = m.M
					b = m.StepsLeft
					g = 1
					*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(g)
				} else {
				}
				h = *(*int32)(unsafe.Add(a, _consts[142]))
				if h != 0 {
				} else {
					i = 57644176
					j = *(*int32)(unsafe.Add(a, _consts[141]))
					*(*int32)(unsafe.Add(a, _consts[141])) = c
					*(*int32)(unsafe.Add(a, _consts[143])) = j
					*(*int32)(unsafe.Add(a, _consts[142])) = c
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[144]))) = l1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn17115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17161(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, f, d, k, l, e, g, n, o, h int32
	c = *(*int32)(unsafe.Add(a, _consts[145]))
	if c == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17080(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = f
	*(*int32)(unsafe.Add(a, _consts[145])) = f
	d = *(*int32)(unsafe.Add(a, _consts[147]))
	if d != 0 {
		goto e
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = e
	*(*int32)(unsafe.Add(a, _consts[147])) = e
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	if g == e {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if n&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17080(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[149])) = h
d:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn17560(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17266(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn17291(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, s, f, c, g, l, t, n, u, v, h, o, p, w, i int32
	var d, q, x, y, z, r, e int32
	j = 45
	m.StepsLeft = a - 1
	k = Fn24545(m, l0, j)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if s == j {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = l0
f:
	q = 0
	m.StepsLeft = a - 1
	x = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	if x != 2 {
		e = q
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32((y&223-65)&255) < 26) == 0 {
		e = q
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if uint32((z-48)&255) < 10 {
		goto g
	}
	r = 0
h:
	e = r
a:
	m.StepsLeft = a
	return e
c:
	f = k
	goto d
e:
	c = l0
	g = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = g - c
	if l < 0 {
		goto j
	}
	n = l
k:
	if n != 2 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(uint32((u&223-65)&255) < 26) == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if uint32((v-48)&255) < 10 {
		e = c
		goto a
	}
b:
	h = g + 1
	o = 45
	m.StepsLeft = a - 1
	p = Fn24545(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if w == o {
		goto l
	}
	i = 0
m:
	if i != 0 {
		c = h
		g = i
		goto i
	}
	d = h
	goto f
j:
	m.StepsLeft = a - 1
	t = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	n = t
	goto k
l:
	i = p
	goto m
g:
	r = d
	goto h
}
func Fn17398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, j, f, k, l, n, g, o, e, h, p, i, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = c
	}
a:
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = n + d<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(o) <= uint32(l2) {
		b = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+l2<<1)+2)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h <= e {
		goto d
	}
	i = e
e:
	b = i | 1610612736
	goto a
b:
	if d == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = j + d<<2
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k <= l2 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+l2<<2)+4))
	return l
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = p + (e - h)
	goto e
}
func Fn17466(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17764(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn17794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn24540(m, k, j, d<<1)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(t == 0) == 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	u = Fn17198(m, l3, c)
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
	Fn17175(m, l3)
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
func Fn17859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn17740(m, k, l1, d, c+20)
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
	Fn17185(m, l2, 0, c+16, s)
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
	q = Fn17189(m, l2, f, h, d, 0, l)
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
func Fn17873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, s, t, u, v, w, c, x, i, y, j, k, f, l, n int32
	var z, g, o, p, A, q, B, r, C, d, D, h, E, F int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+32))
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			u = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>5)&134217726))))
			d = u + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				v = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if v <= l1 {
					w = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = w - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if x != 0 {
						i = 128
					} else {
						i = 2040
					}
					y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+i))))
					j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+y<<1))))
					k = j & 65535
					f = int32(uint32(l1) >> 4)
					l = f & 31
					if 0 <= j {
						n = 1
						z = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
						r = z
					} else {
						g = 1
						o = 2
						p = c + k&32767<<(uint(g)%32) + f&24<<(uint(g)%32) + int32(uint32(l)>>(uint(o)%32))&6
						A = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
						q = f & 7 << (uint(g) % 32)
						B = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
						r = A<<(uint(q+o)%32)&196608 | B
					}
					d = r + l1&15
				}
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = C - 1
			}
		}
		D = int32(*(*uint16)(unsafe.Add(a, uint32(s+d<<1))))
		h = D
	} else {
		h = 1
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	return base.B2i32(uint32(E) <= uint32(h)) | base.B2i32(uint32(h) < uint32(F))
}
func Fn17877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, h, d, i, e, n, o, j, p, q, r, f int32
	_ = q
	k = m.G0
	c = k - 16
	m.G0 = c
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		f = g
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&17 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto e
	}
	j = d >> 5
f:
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	q = Fn17746(m, o, e, e+j<<1, p, c+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = r
	goto a
c:
	d = base.I32_extend16_s(h)
	if d&2 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		e = i
		goto b
	}
	goto d
g:
	e = l1 + 6
	goto b
e:
	j = n
	goto f
}
func Fn17969(m *base.Module, l0 int32) int32 {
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
	b = Fn17078(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 55171520
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	g = d + 12
	m.StepsLeft = c - 1
	l = Fn17331(m, b+116, 10741, 0, g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	Fn17800(m, o, l, g)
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
func Fn17996(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, c, f, g, h, e, n, o, p, i int32
	d = *(*int32)(unsafe.Add(b, _consts[151]))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[152])) = 0
	c = *(*int32)(unsafe.Add(b, _consts[153]))
	if c != 0 {
		goto e
	}
f:
	i = 0
	*(*int32)(unsafe.Add(b, _consts[154])) = i
	*(*int32)(unsafe.Add(b, _consts[155])) = i
	m.StepsLeft = a
	return 1
c:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, _consts[151])) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	f = c - 4
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn17093(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[153])) = 0
	goto f
g:
	h = 204
	e = g*h + c - h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn17523(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != n {
		e = e - 204
		goto h
	}
	goto b
	goto b
}
func Fn18034(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn18147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn18148(m, l0, d, i, f, k, l3)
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
func Fn18245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, k, l, n, o, p, q, f, d int32
	var g float64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[36]))
	if i != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[156]))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if 0 < k {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		d = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p == 5 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4712(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f < 0 {
		goto c
	}
	d = base.B2i32(f != 0)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	d = -1
	goto a
d:
	g = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_lt(g, float64(0)) != 0 {
		goto c
	}
	d = base.F64_gt(g, float64(0))
	goto a
}
func Fn18314(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, e, l, n, o, f, g, p, q, r, h, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, _consts[158]))
	if c != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(b, _consts[159])) = d
	*(*int32)(unsafe.Add(b, _consts[158])) = d
	e = *(*int32)(unsafe.Add(b, _consts[160]))
	if e != 0 {
		goto e
	}
f:
	f = 0
	*(*int32)(unsafe.Add(b, _consts[161])) = f
	*(*int32)(unsafe.Add(b, _consts[160])) = f
	g = *(*int32)(unsafe.Add(b, _consts[162]))
	if g != 0 {
		goto g
	}
b:
	h = 0
	*(*int32)(unsafe.Add(b, _consts[163])) = h
	*(*int32)(unsafe.Add(b, _consts[162])) = h
	s = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn17303(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[164])) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	i = Fn17846(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	l = Fn17846(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	p = Fn17846(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18390(m *base.Module) int32 {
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
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[165])))
	if f != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[165]))) = 0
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
	h = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[166])))
	if h != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[166]))) = 0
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
	r = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[167])))
	m.StepsLeft = a - 1
	Fn17080(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[167]))) = 0
	j = e + 4
	if j != 0 {
		e = j
		goto h
	}
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a - 1
	k = Fn17664(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, k)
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
	o = Fn17664(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, e, c, t int32
	var u, v, d, w, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(uint32(h)>>7) != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l&48 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if int32(uint32(q&64)>>6) != 0 {
		goto g
	}
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 1 {
		d = e
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = base.B2i32(v&112 == 0)
b:
	if d != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18538(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn18511(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	goto e
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	o = n | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(o)
	m.StepsLeft = b
	return
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = r | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(s)
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn18587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, l, g, h, d, i, n, j, o, p, e, k, q, r, s int32
	var t, u, v, w int32
	f = 0
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn17560(m, c+52)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < g {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q != 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	Fn17093(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	h = g
	d = f
	i = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(n+d)))
	if j != 0 {
		goto k
	}
	e = h
l:
	k = i + 1
	if k < e {
		h = e
		d = d + 4
		i = k
		goto j
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn17093(m, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = p
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17080(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18694(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn17677(m, l1, n)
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
func Fn18872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, o, p, j, c, d, e, k, q, f, l, g, h, n, r int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(i+l1<<3)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(p)))
	c = l1
	d = o
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d >> 31
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j+(d^k-k)+l3+1))))
	f = i + 8 + c<<3
	l = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l + 1
	if l2 <= g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	n = h >> 31
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j+(h^n-n)+l3+1))))
	if q == r {
		f = f + 8
		l = g
		goto c
	}
	c = g
	d = h
	e = e + 1
	goto b
a:
	m.StepsLeft = a
	return e + 1
	goto a
}
func Fn18873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, k, l, f, n, o, p, q, c, d, r int32
	var g int64
	_ = i
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn19122(m, 8874661, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l <= 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn19258(m, 8874661, l2)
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
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+52)) = g
	*(*int64)(unsafe.Add(b, uint32(l0)+44)) = g
	f = *(*int32)(unsafe.Add(b, _consts[168]))
	if f != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn24565(m, 16)
	b = m.M
	a = m.StepsLeft
	c = q
f:
	if c != 0 {
		goto g
	}
	d = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	if d != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn19124(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	goto d
e:
	n = *(*int32)(unsafe.Add(b, _consts[169]))
	m.StepsLeft = a - 1
	o = m.T0[f].(func(*base.Module, int32, int32) int32)(m, n, 16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
	goto f
g:
	base.MemoryFill(m, c, int32(0), int32(16))
	d = c
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	m.StepsLeft = a
	return
}
func Fn19228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o int32
	_ = l
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c&64 != 0 {
		goto d
	}
	if c&128 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if base.B2i32(i&1 == 0)|l2&16 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn18568(m, l1, math.Float64frombits(uint64(0x8000000000000000)))
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn18568(m, l1, math.Float64frombits(uint64(0x7ff8000000000000)))
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	if c&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn18568(m, l1, math.Float64frombits(uint64(0x7ff0000000000000)))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn18568(m, l1, math.Float64frombits(uint64(0xfff0000000000000)))
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	d = Fn17078(m, 64)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn18576(m, l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	l = Fn18504(m, d, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _, _, _, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u, w, y, A
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55422796
	m.StepsLeft = a - 1
	Fn17560(m, l0+784)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17192(m, l0+720)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn17192(m, l0+656)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn17192(m, l0+592)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn17192(m, l0+528)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn17192(m, l0+464)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn17192(m, l0+400)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn17192(m, l0+336)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn17192(m, l0+272)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17192(m, l0+208)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn17192(m, l0+144)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17192(m, l0+76)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn17192(m, l0+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn19403(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, i, j, k, g, l, n, o, h, p, q, r, s int32
	var t, u, v int32
	_, _ = s, u
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55423640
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
	s = Fn17192(m, l0+76)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17192(m, l0+12)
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
	Fn17093(m, e)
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
	i = Fn17192(m, d)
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
	l = Fn17664(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	p = Fn17664(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19415(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var d, u, v, w, x int32
	_, _, _, _, _ = i, k, n, p, r
	m.StepsLeft = a - 1
	Fn19417(m, l0+3560)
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
	i = Fn19418(m, l0+1436)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1172)) = 55420316
	m.StepsLeft = a - 1
	k = Fn17192(m, l0+1368)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17192(m, l0+1304)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17192(m, l0+1240)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17192(m, l0+1176)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn19054(m, l0+752)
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
	Fn19417(m, l0+8)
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
func Fn19701(m *base.Module, l0 int32, l1 int64) int32 {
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
	Fn19698(m, l0, l1)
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
	p = Fn19700(m, l0)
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
func Fn19706(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, e, n, o, c, f, p, q, g, r, h, i, j, s int32
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 878368812 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if e != 0 {
		goto e
	}
	c = d
f:
	f = c & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if c&2 != 0 {
		goto g
	}
	i = f
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	if i&1 == j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn17080(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = o
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn17080(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = r & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = h
	goto h
i:
	m.StepsLeft = b
	return
}
func Fn19895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, e, f, n, o, p, g int32
	c = l2
	h = m.G0
	d = h - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if 16646144 <= uint32(c) {
		goto c
	}
	if uint32(c) <= 255 {
		goto d
	}
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(c)
	e = int32(uint32(c)>>10)&16320 + 16448
	f = 2
a:
	n = e | l3
	*(*uint16)(unsafe.Add(b, uint32(d)+10)) = uint16(n)
	m.StepsLeft = a - 1
	o = Fn19890(m, l0, d+10, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	g = o
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+60))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = k
		goto f
	}
e:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = base.I32_rotr(c, int32(16))
	e = 32704
	f = 3
	goto a
d:
	e = c<<6 - -64
	f = 1
	goto a
}
func Fn19896(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn19890(m, l0, c+10, g)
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
func Fn19908(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn19902(m, l0, l1)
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
	Fn19706(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, h, r, s, i, j, k, t, e, f, u, g, c, l, d int32
	var n, v, w, o, x, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+132))
	m.StepsLeft = b - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if l1|base.B2i32(h == 256) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto e
	}
	j = i >> 5
f:
	if j <= 0 {
		goto a
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e < k {
		goto g
	}
	f = e >> 5
h:
	if uint32(f) <= uint32(k) {
		d = 65535
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto i
	}
	g = u
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g+0))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto k
	}
	d = c
b:
	n = d
l:
	m.StepsLeft = b - 1
	v = Fn24735(m, n, 2)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if o == 0 {
		goto a
	}
	switch h - 258 {
	case 0:
		goto c
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	j = s
	goto f
g:
	f = t
	goto h
i:
	g = l2 + 6
	goto j
k:
	if 1 == f {
		d = c
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if l&64512 != 56320 {
		d = c
		goto b
	}
	n = c<<10 + l - 56613888
	goto l
c:
	m.StepsLeft = b - 1
	Fn19948(m, l2, o, l0+368, 768)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto a
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+670)))
	if y == 0 {
		goto a
	}
	goto c
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+669)))
	if x != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn17083(m, l0, 55424904, 55424524, 0)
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
	Fn17129(m, f, k, c)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	l = D
c:
	m.StepsLeft = b - 1
	E = Fn17133(m, l, l3, c, l4)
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
func Fn20245(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, i, e, f, g, j, k int32
	var l, h, d float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if c <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	e = c
	f = n + c<<3 - 8
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*float64)(unsafe.Add(b, uint32(f)))
	if i == 2 {
		goto c
	}
	h = base.F64_sub(l, base.F64_convert_i32_s(l2))
d:
	if i != 0 {
		goto e
	}
	d = base.F64_sub(h, base.F64_convert_i32_s(l3))
f:
	if base.F64_lt(d, l1)|base.B2i32(l4 == 0)&base.F64_eq(l1, d) != 0 {
		k = e
		goto g
	}
	*(*float64)(unsafe.Add(b, uint32(l5))) = d
	g = 1
	j = e - g
	if uint32(g) < uint32(j+g) {
		e = j
		f = f - 8
		goto b
	}
	k = 0
g:
	m.StepsLeft = a
	return base.B2i32(k != c)
a:
	m.StepsLeft = a
	return 0
c:
	h = l
	goto d
e:
	d = h
	goto f
}
func Fn20246(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn20334(m *base.Module, l0 int32) int32 {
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
	a = Fn17078(m, 256)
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
	*(*int32)(unsafe.Add(b, uint32(a))) = 55443200
	f = 4
	g = l0 + f
	m.StepsLeft = c - 1
	k = Fn17528(m, a+f, g)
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
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = 55443108
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+252)) = 12643
	*(*uint8)(unsafe.Add(b, uint32(a)+248)) = uint8(h)
	m.StepsLeft = c - 1
	Fn20327(m, a, g, d+12)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, p, q, r, s, t, e, u, f, v int32
	var g, h, w, i, x, y int32
	_ = s
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn17175(m, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(l) < 32 {
		goto a
	}
	d = 57648428
	n = *(*int32)(unsafe.Add(a, _consts[170]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	if r != 0 {
		goto c
	}
	s = 57644176
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int32)(unsafe.Add(a, _consts[171])) = t
	*(*int32)(unsafe.Add(a, _consts[170])) = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn20330(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(e == f)|base.B2i32(f < v)|base.B2i32(base.I32_popcnt(l2) != 1) != 0 {
		goto a
	}
	g = base.I32_ctz(l2)
	if 6 < uint32(g) {
		goto a
	}
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[172])))
	i = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(h)%32))))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	Fn17185(m, l3, 1, c+8, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(q)
	goto e
}
func Fn20340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, p, q, r, s, t, e, u, f, v int32
	var g, h, w, i, x, y int32
	_ = s
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn17175(m, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(l) < 32 {
		goto a
	}
	d = 57648428
	n = *(*int32)(unsafe.Add(a, _consts[170]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	if r != 0 {
		goto c
	}
	s = 57644176
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int32)(unsafe.Add(a, _consts[171])) = t
	*(*int32)(unsafe.Add(a, _consts[170])) = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn20329(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(e == f)|base.B2i32(f < v)|base.B2i32(base.I32_popcnt(l2) != 1) != 0 {
		goto a
	}
	g = base.I32_ctz(l2)
	if 6 < uint32(g) {
		goto a
	}
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[172])))
	i = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(h)%32))))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	Fn17185(m, l3, 1, c+8, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(q)
	goto e
}
func Fn20398(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _, _, _, _, _, _, _, _ = g, i, k, n, p, r, t, v, x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55444268
	c = *(*int32)(unsafe.Add(b, uint32(l0)+836))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+1032)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17192(m, l0+968)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17192(m, l0+904)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17192(m, l0+840)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn18961(m, l0+764)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn18961(m, l0+696)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn18961(m, l0+628)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17523(m, l0+424)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17523(m, l0+216)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17523(m, l0+4)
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
func Fn20426(m *base.Module, l0 int32) int32 {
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
	e = Fn17078(m, 88)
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
	c = Fn20248(m, e, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55444528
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
	q = Fn20420(m, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	t = Fn20420(m, s)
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
	Fn20421(m, c, d+12)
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
func Fn20504(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn24540(m, o, n, e<<1)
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
func Fn20591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 57649024
	k = *(*int32)(unsafe.Add(a, _consts[173]))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[173]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if n == 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[173]))
	if p != 0 {
		goto a
	}
	q = 57644176
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int32)(unsafe.Add(a, _consts[174])) = r
	*(*int32)(unsafe.Add(a, _consts[173])) = d
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		g = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[175])) = 10915
	*(*int32)(unsafe.Add(a, _consts[176])) = 12927
	m.StepsLeft = b - 1
	c = Fn17078(m, 8)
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
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(o)
	goto h
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	A = Fn17308(m, z, l1)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55447832
	m.StepsLeft = b - 1
	t = Fn17300(m, 11149, 10740, 0, 32, l2)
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
func Fn20592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = 57649024
	h = *(*int32)(unsafe.Add(a, _consts[173]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[173]))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if j == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, _consts[173]))
	if l != 0 {
		goto a
	}
	n = 57644176
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int32)(unsafe.Add(a, _consts[174])) = o
	*(*int32)(unsafe.Add(a, _consts[173])) = d
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[175])) = 10915
	*(*int32)(unsafe.Add(a, _consts[176])) = 12927
	m.StepsLeft = b - 1
	c = Fn17078(m, 8)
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
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(k)
	goto h
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn17314(m, w, l1, l2, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55447832
	m.StepsLeft = b - 1
	q = Fn17300(m, 11149, 10740, 0, 32, l3)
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
func Fn20715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, r, b, j, k, c, e, l, s, n, t, f, d, g, o, u int32
	var h, p, q int32
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	j = i - l1
	k = l0 + j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if base.B2i32(j < i)^base.B2i32(k < l0) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = 1461
		l = b + 8
		if 0 <= c {
			s = base.I32_div_s(c, e)
			f = s
		} else {
			n = 1
			t = base.I32_div_s(c+n, e)
			f = t - n
		}
		if l != 0 {
			*(*int32)(unsafe.Add(a, uint32(l))) = c - e*f
		} else {
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = 365
		o = base.I32_div_s(d, g)
		u = base.I32_div_s(d, int32(-1460))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + f<<2 + u
		if d == 1460 {
			h = g
		} else {
			h = d - o*g
		}
		p = 30
		q = base.I32_div_s(base.I32_extend16_s(h), p)
		*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_extend16_s(q)
		*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_extend16_s(h - q*p + 1)
	}
	m.G0 = b + 16
	return
}
func Fn20815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, z, c int32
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
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[177])))
	c = z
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
func Fn20844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o, p, q int32
	var e int64
	m.StepsLeft = a - 1
	f = Fn20510(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn17521(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn20767(m, l0, f, h, l6)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 55460912
	m.StepsLeft = a - 1
	Fn20786(m, c, 0, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, c, 2, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, c, 5, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, c, 11, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, c, 12, l5)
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
func Fn20984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, d, g, h, n, i, e, o, p, q, r, s int32
	var t int64
	_ = r
	f = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 23198628
	l = int32(*(*uint16)(unsafe.Add(b, _consts[178])))
	if l != 0 {
		goto b
	}
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 55461712
	t = *(*int64)(unsafe.Add(b, uint32(c)+72))
	*(*int64)(unsafe.Add(b, uint32(c))) = t
	e = c + 8
	m.StepsLeft = a - 1
	Fn17231(m, e, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+732))
	m.StepsLeft = a - 1
	Fn20982(m, l0+336, l1, e, p+512, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17192(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return l1
b:
	d = 55461714
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g + 1
	n = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if n != 0 {
		d = d + 2
		g = h
		goto d
	}
	i = h
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn20986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, n, d, g, h, o, i, e, p, q, r, s int32
	var t int64
	_ = r
	f = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+732))
	l = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(l)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 23198628
	n = int32(*(*uint16)(unsafe.Add(b, _consts[178])))
	if n != 0 {
		goto b
	}
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 55461712
	t = *(*int64)(unsafe.Add(b, uint32(c)+72))
	*(*int64)(unsafe.Add(b, uint32(c))) = t
	e = c + 8
	m.StepsLeft = a - 1
	Fn17231(m, e, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20982(m, l1, l0+336, k+512, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17192(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return
b:
	d = 55461714
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g + 1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if o != 0 {
		d = d + 2
		g = h
		goto d
	}
	i = h
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn21122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, l, e, n, o, p, c, q, f, r, g, h, s int32
	var t, u, v, w int32
	d = l0 - 8
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	j = 57624728
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == n {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q + 16
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	h = (r - f) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn4696(m, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[62]))
		c = p
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	v = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	m.StepsLeft = b
	return v
}
func Fn21249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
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
	w = Fn17083(m, l0, 55467568, 55466744, 0)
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
	C = Fn17192(m, c)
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
	t = Fn17119(m, f)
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
func Fn21269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, n, o, d, g, h, p, i, j, k, q, r, s, t int32
	var u, v, w, e int32
	_ = q
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if f < n {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4554(m, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		e = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 10 {
		goto c
	}
	i = d
	j = g
d:
	if j&255 != 4 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	e = w
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	i = h + 8
	j = p
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	k = 0
	m.StepsLeft = a - 1
	q = Fn4498(m, c+12, k, 9005996, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn18202(m, l2, 1, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4984(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = k
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn21290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 55476624
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	g = e - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	s = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>28))+uint32(_consts[179]))))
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
	Fn4523(m, d, 8736448, d)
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
func Fn21437(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, g, n, h, d, o, e, i, p, j, q, r, k, s int32
	var t, u, v, w int32
	_ = t
	c = l0 + 68
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if f&1 != 0 {
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if g&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = base.I32_extend16_s(f)
	if h < 0 {
		goto e
	}
	d = h >> 5
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(g)
	if e < 0 {
		goto g
	}
	i = e >> 5
h:
	if d != i {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto i
	}
	j = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if r&2 != 0 {
		goto k
	}
	k = q
l:
	m.StepsLeft = b - 1
	s = Fn24540(m, k, j, d<<1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	t = Fn17198(m, c, l0+4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(base.B2i32(v != 0))
	m.StepsLeft = b - 1
	Fn21438(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&1 == 0 {
		goto a
	}
	goto b
e:
	d = n
	goto f
g:
	i = o
	goto h
i:
	j = l0 + 10
	goto j
k:
	k = l0 + 74
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn21527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, e, c, f, n, o, p, q, g, r, s int32
	var t int32
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c < e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f < c {
		goto a
	}
	if f <= k {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	if c != 0 {
		goto f
	}
d:
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, g, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c-1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p&64512 == 55296 {
		goto b
	}
	goto d
	goto d
}
func Fn21579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn21578(m, l0)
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
func Fn21637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, l, n, f, o, p, g, q, h, d, i, r, s, t, u int32
	var j int32
	var v, w, k int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l <= e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = n + e<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 55295 < uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = p
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i <= r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	m.StepsLeft = b - 1
	w = m.T0[t].(func(*base.Module, int32) int64)(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = w
e:
	j = base.I32_wrap_i64(k)
f:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b - 1
	g = Fn19694(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = g
	h = -1
	if g == h {
		j = h
		goto f
	}
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+32))
	k = v + base.I64_extend_i32_u(i)
	goto e
}
func Fn21662(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, f, o, d, p, g, q int32
	m.StepsLeft = b - 1
	Fn18195(m, 0)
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
	Fn18195(m, c-40)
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
	Fn689(m)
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
	Fn4523(m, e, 8532916, e)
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
func Fn21668(m *base.Module, l0 int32, l1 int32) {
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
	Fn690(m, 0, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, d, d, d, d)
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
	Fn21665(m, c+8, l0, l1)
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
	Fn21669(m, c+16, l0, l1)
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
func Fn21733(m *base.Module, l0 int32, l1 int32) {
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
	Fn18195(m, d)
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
	t = Fn715(m, e, c+12, h)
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
	Fn691(m, j, k, l, l, i)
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
	Fn690(m, g, g)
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
func Fn21790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if t != 55173476 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	b = d + 16
	j = int32(uint32(l2) >> 31)
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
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
	q = Fn18170(m, l0, b)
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
	C = Fn17192(m, b)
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
	y = Fn17119(m, g)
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
func Fn21973(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[180]))))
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
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[180]))))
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
func Fn22028(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, s, t, e, c int32
	var u, v, w, x, f, y, z, A int32
	_, _, _, _, _ = i, n, r, w, z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d&65280 != 0 {
		goto d
	}
	e = d
e:
	if e&255 != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 27, g)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 40, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 66, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		e = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	z = m.T0[f].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22034(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, s, e, b, f, g, i, k, l, n, h, t, u, v, w, x int32
	var y, j, z, A, B, C, D, o, E, F, c, p, q, G, H, I int32
	var J, K, L, N, O, P, Q int32
	_, _, _ = G, K, P
	r = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
b:
	m.G0 = e + 16
	m.StepsLeft = d
	return 0
f:
	f = e + 15
	g = 0
	i = 1
	k = 92
	if base.B2i32(i|(base.B2i32(b == k)|base.B2i32(b == 39)|(base.B2i32(b == 34)|base.B2i32(uint32(k) < uint32(b-33)))) == g)|(base.B2i32(i|base.B2i32(25 < uint32(b&-33-65)) == g)|base.B2i32(i|base.B2i32(9 < uint32(b-48)) == g)) == g {
		goto h
	}
	c = b + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 14055
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if p != 0 {
		goto i
	}
	q = l0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q
	m.StepsLeft = d - 1
	G = Fn22035(m, c, l1)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 14056
	if l0|p != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 0, I)
	a = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto b
h:
	if 1|base.B2i32(b != 32) == 0 {
		goto k
	}
	l = b - 65377
	n = base.B2i32(62 < uint32(l))
	if n|0 == 0 {
		goto l
	}
	if n|1 == 0 {
		goto m
	}
	o = base.B2i32(62 < uint32(l))
	if o|0 == 0 {
		goto n
	}
	if o|1 != 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))))
	c = F | 12288
	goto a
k:
	c = 12288
	goto a
o:
	c = b
	goto a
l:
	h = b - 65376
	if 62 < uint32(l0-65377) {
		goto d
	}
	if l0 == 65438 {
		goto p
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		w = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))))
		c = x + 12290
		goto a
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))))
	c = y | 12288
	goto a
p:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto q
	}
	if h != 19 {
		goto d
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	c = 12532
	goto a
q:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))))
	c = u + 12289
	goto a
m:
	j = b - 65376
	if 62 < uint32(l0-65377) {
		goto e
	}
	if l0 == 65438 {
		goto r
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))))
		c = C + 12290
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))))
	c = D | 12288
	goto a
r:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto e
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))))
	c = A + 12289
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))))
	c = E | 12288
	goto a
i:
	q = 0
	goto j
c:
	m.StepsLeft = d
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 0, N)
	a = m.M
	d = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn22038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, j, k, l, e, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, g, z, A, B, c int32
	_ = A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	f = h << 8
	if f == 0 {
		goto c
	}
	if f == 1280 {
		goto d
	}
	e = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 27, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 40, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		c = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 66, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		c = e
		goto b
	}
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == d {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	A = m.T0[g].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = b
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 15, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
}
func Fn22064(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, h, a int32
	b = l0 - 65
	if uint32(b&255) < 26 {
		a = b
		goto a
	}
	if uint32((l0-97)&255) <= 25 {
		goto c
	}
	if uint32((l0-48)&255) <= 9 {
		goto d
	}
	switch l0 - 43 {
	case 0:
		a = 62
		goto a
	default:
	case 2:
		goto e
	case 4:
		goto f
	}
	c = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l0))%64)))&base.B2i32(uint32(l0) < 64) != 0 {
		a = c
		goto a
	}
	d = l0 - 33
	if int32(1)<<(uint(d)%32)&-1140850113 != 0 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto b
	}
	f = l0 - 91
	if base.B2i32(uint32(f) <= 5)&base.B2i32(f != 1)|base.B2i32(uint32(l0-123) < 3) != 0 {
		goto b
	}
	g = 0
i:
	if g|base.B2i32(l0 == 0) != 0 {
		a = c
		goto a
	}
	if 0 <= base.I32_extend8_s(l0) {
		goto j
	}
	h = -1
k:
	a = h
a:
	return a & 255
c:
	a = l0 - 71
	goto a
d:
	a = l0 + 4
	goto a
e:
	a = 252
	goto a
f:
	a = 63
	goto a
b:
	g = 1
	goto i
g:
	e = base.B2i32(uint32(d) <= 31)
	goto h
j:
	h = -2
	goto k
}
func Fn22115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[185]))))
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
func Fn22208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	c = Fn22151(m, 7, l1+16, h, l4, 56177744, 4, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	d = Fn22151(m, 7, l2+16, j, l4, 56177744, 4, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn22202(m, c, d, 56177744, l3, l0)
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
	Fn4984(m, c)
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
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if g&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn24566(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn22274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	l = Fn22190(m, l1+16, k, c+12, c+8, 1, 0)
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
	o = 57650984
	p = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	Fn24566(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[187])) = f
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[186])) = q
	if l5 != 16 {
		d = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn22172(m)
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
	i = 57650984
	j = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	Fn24566(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[186])) = 0
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn22284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[188]))
	k = *(*int32)(unsafe.Add(b, _consts[189]))
	m.StepsLeft = a - 1
	c = Fn22142(m, l2, l3, l5, l4, j, k, d+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	f = Fn5032(m, e+1)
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
	Fn4984(m, c)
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
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn22320(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, r, f, k, s, t, l, u, v, i, c, d, n, w, x int32
	var g, o, p, y, z, A, h, B, q int32
	j = 0
	m.StepsLeft = a - 1
	e = Fn22292(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if k&33554432 != 0 {
		goto e
	}
	if k&16777216 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	l = base.B2i32(t == 8)
g:
	if l != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+24))
	q = B
i:
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	f = s - 56
	goto d
f:
	l = 1
	goto g
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	i = u
	c = j
	d = v
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = c
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	g = x
	o = d + 24
l:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if p != 12 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if z == 0 {
		h = c
		goto a
	}
	if g == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if A == 0 {
		h = c
		goto a
	}
b:
	h = c + 1
a:
	i = i - 1
	c = h
	d = o
	n = g
	goto j
k:
	g = n
	o = d + 16
	goto l
m:
	if p != 0 {
		goto b
	}
	h = c
	goto a
}
func Fn22368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, d, v, w, x, y, z, l, A, e, c, B, n, o, j int32
	var k, p, q, C, D, r, f, s, g, t, E, F, G, H, I, h int32
	_, _ = w, G
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l1)+244))
	m.StepsLeft = a - 1
	w = Fn131(m, l2, l1, v, 8531732, 11, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[36]))
	if y != 0 {
		h = -1
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if z == 8 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = E
	F = *(*int32)(unsafe.Add(b, _consts[190]))
	m.StepsLeft = a - 1
	G = Fn545(m, F, 0, 8710706, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	l = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(A)+16))
	c = *(*int32)(unsafe.Add(b, _consts[191]))
	if e == c {
		h = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&1 != 0 {
		goto f
	}
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto g
	}
	g = s
c:
	t = g
h:
	if t != 0 {
		h = l
		goto b
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if n == 0 {
		goto i
	}
	o = n + 1
	j = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = o - 1
	p = 0
	q = base.B2i32(k != p)
	if k == p {
		g = q
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+288))
	D = *(*int32)(unsafe.Add(b, uint32(C+j)))
	if D != c {
		o = k
		j = j + 4
		goto j
	}
	g = q
	goto c
i:
	t = 0
	goto h
}
func Fn22392(m *base.Module, l0 int32) int32 {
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
	v = Fn4725(m, e)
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
	r = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn22464(m *base.Module, l0 int32, l1 int32) {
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
	Fn22410(m, c, 1)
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
	s = Fn22404(m, c, 0)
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
	Fn689(m)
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
	Fn4523(m, g, 8777365, g)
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
	Fn22403(m, c)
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
	z = Fn22404(m, c, 0)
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
func Fn22468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, p, q, r, g, s, e, t int32
	var u, h, v, w, x int32
	_, _ = q, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 48
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	g = d - 40
	s = *(*int32)(unsafe.Add(a, _consts[194]))
	e = 0
	m.StepsLeft = b - 1
	t = Fn738(m, g, s, e, e, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[194]))
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-24))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[192]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	q = Fn545(m, p, 0, 8737496, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22476(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	Fn4523(m, g, 8777365, g)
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
func Fn22479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, f, n, o, g, p, q, r, s, t, u int32
	var v, h, w, x, y, z, e int32
	_, _ = s, y
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	d = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 2
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	if n|base.B2i32(d == 0) != 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g != 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4604(m, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[36]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn758(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	goto e
}
func Fn22484(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5017(m)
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
	Fn3258(m, f, s, t, c, g, g, l, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4739(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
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
func Fn22496(m *base.Module, l0 int32) {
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
	Fn4700(m, l0+48)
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
	u = Fn5033(m, g, 40)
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
	Fn116(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4700(m, q+r*40+8)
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
func Fn22582(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn22572(m, f, d)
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
	Fn22571(m, d)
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
	Fn689(m)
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
	Fn4523(m, e, 8754946, e)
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
	s = Fn22572(m, f, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22597(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn728(m, h, 8617516, c)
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
	Fn22571(m, d-4168)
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
	r = Fn3191(m, o, p, q)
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
	Fn4523(m, f, 8754946, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22598(m *base.Module, l0 int32, l1 int32) {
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
	Fn22571(m, c-4168)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn3184(m, p)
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
	h = *(*int32)(unsafe.Add(b, uint32(d&255<<2)+uint32(_consts[195])))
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
	Fn689(m)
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
	Fn4523(m, f, 8754946, f)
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
func Fn22703(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
func Fn22712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = 57624728
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = i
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
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn4438(m, l0)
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
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if f == l {
		goto f
	}
	d = f
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4696(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[62]))
		d = o
		goto g
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn22737(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn728(m, h, 8389957, c)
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
	d = Fn22738(m, k-16, l)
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
func Fn22747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn22751(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 57623504
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[196]))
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
	Fn3258(m, g, l0, d, l3, 1, h, i, i)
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
	j = 57623504
h:
	e = j
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn22738(m, l0-16, l1)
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
func Fn22885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = 8651976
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
	r = Fn4452(m, d+88, l1, l2, l3, l4)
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
	t = Fn4774(m, l1, c+12, 0)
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
	y = Fn22893(m, d, l1, l4)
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
	w = Fn22892(m, d, v, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto h
}
func Fn22925(m *base.Module, l0 int32) {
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
	Fn24566(m, e)
	b = m.M
	a = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn24566(m, j)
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
	Fn4616(m, c)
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
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn172(m, d, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a - 1
		Fn24566(m, d)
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
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn22926(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, g, l, c, n, o, h, p, q, r, s int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if i&64 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	f = j - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if g != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4616(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn172(m, d, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4984(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn22930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, f, l, n, o, d, p, q, g, h, r, i, s int32
	var t, u int32
	var v int64
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	e = 57624728
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if k != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (s - i) >> 4
	m.StepsLeft = b - 1
	t = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if f == l {
		goto e
	}
	d = f
f:
	v = *(*int64)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q + 16
	goto d
e:
	m.StepsLeft = b - 1
	Fn4696(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[62]))
		d = o
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn23058(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, e, f, p, q, r, s int32
	var t int32
	_ = q
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	m.StepsLeft = c - 1
	i = Fn728(m, h, 8627433, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn23183(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	n = Fn23189(m, l, b+40)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = *(*int32)(unsafe.Add(a, _consts[197]))
	m.StepsLeft = c - 1
	q = Fn545(m, p, 0, 8527702, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn4984(m, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn23083(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, l, n, f, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(e-n)))
	if f == 0 {
		goto c
	}
	h = f + 20
	m.StepsLeft = b - 1
	c = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[193]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn545(m, o, g, 8461540, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn23124(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(b, _consts[193]))
	h = 0
	m.StepsLeft = a - 1
	v = Fn545(m, u, h, 8783144, h)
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
	Fn689(m)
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
	n = *(*int32)(unsafe.Add(b, _consts[193]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn545(m, n, e, 8461991, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, _consts[193]))
	g = 0
	m.StepsLeft = a - 1
	r = Fn545(m, q, g, 8899823, g)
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
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, h, F, c, G, q, r, d, s, S, H, i, t, T, U, j int32
	var u, V, W, k, X, I, J, Y, v, e, f, w, Z, K, l, x int32
	var aa, ab, n, y, ac, ad, g, z, A, L, ae, af, B, C, N, ag int32
	var ah, D, E, ai, O, P, Q, o, aj, p int32
	R = m.G0
	h = R - 16
	m.G0 = h
	if l2 != 4097 {
		p = -1
		goto a
	}
	F = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = h + 8
	q = c + 32
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(d) < uint32(r) {
		goto j
	}
	s = d
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = S & 4
	if H != 0 {
		goto l
	}
	j = d
	u = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+u))))
	if W != 0 {
		k = j
		goto e
	}
	j = j + 1
	u = u + 24
	goto m
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
c:
	if v == 3 {
		p = F
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(f) < uint32(e) {
		goto n
	}
	w = f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = Z & 4
	if K != 0 {
		goto p
	}
	n = f
	y = f*24 + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+y))))
	if ad != 0 {
		g = n
		goto f
	}
	n = n + 1
	y = y + 24
	goto q
j:
	s = r
	goto k
b:
	v = 3
	goto c
e:
	if uint32(r) <= uint32(k) {
		goto b
	}
	if H != 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = X + k*24
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
t:
	v = 2
	goto c
l:
	i = d
	t = d<<4 | 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+t))))
	if U != 0 {
		k = i
		goto e
	}
	i = i + 1
	t = t + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	v = 1
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 4095 < uint32(ai) {
		p = F
		goto a
	}
	O = 4097
	base.MemoryFill(m, l1, int32(0), O)
	P = 4095
	Q = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(P) <= uint32(Q) {
		goto v
	}
	o = Q
w:
	if o != 0 {
		goto x
	}
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(aj)
	p = O
	goto a
n:
	w = e
	goto o
d:
	goto g
f:
	if uint32(e) <= uint32(g) {
		goto d
	}
	if K != 0 {
		goto z
	}
	B = g
	C = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e-1 {
		goto h
	}
	N = B + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+C))))
	if ah == 0 {
		B = N
		C = C + 24
		goto A
	}
	D = N
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	goto g
p:
	l = f
	x = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == w {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+x))))
	if ab != 0 {
		g = l
		goto f
	}
	l = l + 1
	x = x + 16
	goto B
h:
	D = e
	goto i
z:
	z = g
	A = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == e-1 {
		goto h
	}
	L = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+A))))
	if af == 0 {
		z = L
		A = A + 16
		goto C
	}
	D = L
	goto i
v:
	o = P
	goto w
x:
	base.MemoryCopy(m, l1, E+16, o)
	goto y
}
func Fn23170(m *base.Module, l0 int32) {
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
	E = Fn3172(m, c, 3)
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
	w = Fn4615(m, v, c)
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
func Fn23240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, f, g, n, o, p, e, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn728(m, i, 8862314, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = d - 32
	g = d - 12
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 2
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	r = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto d
e:
	m.StepsLeft = b - 1
	Fn4700(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23352(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[199]))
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
func Fn23358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, g, t, u, h, v, w, x, y, i int32
	var z, A, j, e, B, k, C, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn728(m, p, 8851118, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn4555(m, d+44, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[200]))
	if d != z {
		f = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, uint32(A)+100))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != B {
		f = 0
		goto c
	}
	k = 16
	m.StepsLeft = b - 1
	C = Fn4749(m, i+k, e, j+k, e)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(C == 0)
c:
	if f != 0 {
		goto f
	}
	l = 2
g:
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8462118, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, _consts[199]))
	if t == u {
		goto b
	}
	goto j
e:
	n = 3
	goto h
f:
	l = 3
	goto g
}
func Fn23440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[199]))
	if k == l {
		goto b
	}
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn23442(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8462118, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[199]))
	if l == n {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn23264(m, c+8, l1, 1)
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
func Fn23503(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(b, _consts[201]))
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
	Fn689(m)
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
	Fn4523(m, f, 8765404, f)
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
func Fn23525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[202])))
	if f == 1 {
		goto c
	}
	h = 1
	*(*uint8)(unsafe.Add(b, _consts[202])) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn3255(m, 0, l0, l3, l1, l2)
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
	*(*uint8)(unsafe.Add(b, _consts[202])) = uint8(n)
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
	*(*uint8)(unsafe.Add(b, _consts[202])) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = c
	m.StepsLeft = a - 1
	Fn24279(m, c, 2, 8546224, c)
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
	Fn4700(m, l3)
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
	Fn4700(m, e)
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
func Fn23528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn23525(m, 57653816, 1, b+16, b)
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
	Fn4700(m, b)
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
func Fn23593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, j, k, l, d, n, o, g, p, q, r, e int32
	_, _ = j, p
	h = m.G0
	c = h - 288
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[203]))
	if i == 2 {
		goto d
	}
	d = 1
	n = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if n != d {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	g = c + 32
	m.StepsLeft = a - 1
	p = Fn903(m, g, 256, 8441553, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23578(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c + 32
	m.StepsLeft = a - 1
	j = Fn903(m, f, 256, 8664452, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23580(m, 2, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(b, _consts[205])))
	if o&1 == 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn23597(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, d, q int32
	var r, s int64
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	m.StepsLeft = c - 1
	b = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[206])) = uint8(i)
	r = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	j = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	m.StepsLeft = c - 1
	k = Fn335(m, b, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[206])) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4984(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn23637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[210])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4523(m, c, 8608224, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[203]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn23578(m, 8441477)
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
	Fn23580(m, 2, 8664388)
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
	d = Fn347(m, l1, k)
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
	Fn24279(m, 8393245, 2, 8972506, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn23638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[210])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4523(m, c, 8608224, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[203]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn23578(m, 8441477)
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
	Fn23580(m, 2, 8664388)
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
	d = Fn347(m, l1, k)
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
	Fn24279(m, 8534606, 2, 8973341, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn23683(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	Fn4523(m, h, 8776745, h)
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
func Fn23687(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, n, o, f, g, e, p, q, h, c, r, i, s int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-32))))
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(d-40)))
	f = *(*int32)(unsafe.Add(b, uint32(o-72)))
	if f != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8754710, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	h = e
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(d-44)))
	if n != 3 {
		goto e
	}
	goto c
l:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = q
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto l
	}
	goto g
m:
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = s
	goto i
j:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto m
	}
	i = 3
	goto k
}
func Fn23688(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
func Fn23725(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn24553(m, g)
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
	d = Fn5032(m, c&-8+24)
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
func Fn23752(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, h, c, d, l, n, e, o, p, q, r, s, t int32
	var u, v, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(j)+36))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	c = h
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(c) {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == 47 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, u, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	i = 1
	c = c - i
	d = d + i
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 60 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a - 1
	e = Fn5042(m, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 62
	*(*uint8)(unsafe.Add(b, uint32(e+d-1))) = uint8(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, e, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn23792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, h, l, e, i, n, f, o, p, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	g = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k == 0 {
		d = g
		goto a
	}
	if l1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	i = Fn4555(m, e+44, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	d = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	h = 0
	m.StepsLeft = b - 1
	Fn698(m, l0, 8743315, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn698(m, l0, 8425893, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = f
	goto a
}
func Fn23797(m *base.Module, l0 int32, l1 int32) {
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
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+72, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 15467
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, h, p, q, i, j, r, k, s, t, u, c, v int32
	var l, d, w, e, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+360))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+271)))
	if g != 0 {
		h = 524288
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = o&-524289 | h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if g != 0 {
		j = 0
	} else {
		j = 100000000
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(r)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	t = Fn6166(m, s, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	if t != 0 {
		e = 0
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(k)+12))
		if c != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(c)+388))
			if v != 0 {
				l = c + 384
			} else {
				l = 0
			}
			d = l
		} else {
			d = 0
		}
		if d == 0 {
			e = 1
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)+12))
			e = base.B2i32(uint32(w) < 2)
		}
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(x)
	m.StepsLeft = b
	return e
}
func Fn23877(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, g, p, c, h, q, r, i, d, s, j, t int32
	var k, u, v, w, x int32
	_ = l
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k != 0 {
		goto p
	}
b:
	w = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn5317(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5368(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5368(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
l:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		d = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5452(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	d = i
c:
	m.StepsLeft = a - 1
	Fn6094(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn5452(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	u = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, p, q, e, r, f, s, t, i, u, j, v, k, w int32
	var l, x, y, n, z, o, A, B, c int32
	g = 0
	d = -1
	if l0 == g {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = r
g:
	if f == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch s - 13 {
	case 0, 2:
		j = g
		goto c
	case 1:
		goto h
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
d:
	e = 0
	goto e
f:
	f = 0
	goto g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn5341(m, v, 8925144)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	l = k + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto i
	}
	o = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5372(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = o
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5310(m, t, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = i
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5341(m, y, 9076877)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = l + n
	goto j
}
func Fn23901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, g, l, h, i, n, o, c, p, e, q, r, j, s, t int32
	var u, f int32
	m.StepsLeft = a - 1
	d = Fn23900(m, l0)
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
	j = Fn5341(m, r, 8924745)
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
	Fn5372(m, t)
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
	g = Fn23890(m, l0, l1)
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
func Fn24037(m *base.Module, l0 int32) int32 {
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
	Fn24566(m, l)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn24566(m, b)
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
func Fn24093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g int64
	var h, i, k, l, n, o, p, q, c, r, s, d, j int32
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = 4294967295
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(e) <= uint64(f) {
		goto a
	}
	g = f
b:
	h = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = l0 + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn2145(m, i, 2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h - r)
	switch c + 5 {
	case 0:
		goto f
	default:
	case 5, 6:
		j = c
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto i
	}
j:
	j = 2
g:
	m.StepsLeft = b
	return j
a:
	g = e
	goto b
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = b - 1
	n = Fn13395(m, i, l<<2&4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto h
	}
	m.StepsLeft = b
	return 3
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	goto j
}
func Fn24147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn23986(m, s, base.I64_extend_i32_s(l1), l2)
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
	j = Fn23963(m, i)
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
	q = Fn23990(m, y)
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
	n = Fn23963(m, l)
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
func Fn24208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, h, i, d, u, v, w, x, e, f, y int32
	var z, j, A, k, l, g, n, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	r = Fn728(m, q, 8527722, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = t - 32
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	v = Fn24204(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		g = -1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if f != 0 {
		goto i
	}
	j = 0
j:
	m.StepsLeft = b - 1
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn24549(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	if k != 0 {
		g = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn23968(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	n = -1
k:
	if n != 0 {
		goto l
	}
	o = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	n = g
	goto k
i:
	m.StepsLeft = b - 1
	y = Fn24553(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24538(m, f, y)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = z
	goto j
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	g = l
	goto c
l:
	o = 2
	goto m
}
func Fn24232(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, e, l, n, o, f, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	i = Fn728(m, h, 8617516, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&8 != 0 {
		goto f
	}
	f = 24
g:
	p = *(*int32)(unsafe.Add(a, uint32(e+f)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(n&p != 0)
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	f = 20
	goto g
}
func Fn24294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, e, g, k, l, n, o, p, f, q, r, i, s, t int32
	var d int32
	_ = o
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	g = Fn3212(m, l0+h, 8808670, 65705, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn926(m, g, -1073741824, e+12, 8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = t
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn3172(m, g, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if l1 == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		d = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if q&64 != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	i = r - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = i
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = c
	goto a
}
func Fn24410(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[216])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	h = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = h
	i = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return 0
}
func Fn24413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, R, q, S, y, z, f, j, A, B, h, l, r, C, T int32
	var D, E, F, s, n, U, V, W, d, t, X, u, Y, G, H, g int32
	var k, I, J, i, o, v, K, Z, L, N, O, w, p, aa, ab, ac int32
	var e, x, ad, ae, af int32
	var ag, ah, P int64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	q = R + 131072
	if q == 14 {
		goto i
	}
	z = 65535
	f = q & z
	j = q >> 16
	if base.B2i32(f != z)|base.B2i32(5 < j) == 0 {
		goto j
	}
	h = 9076928
	switch j - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		d = h
	case 3:
		goto m
	case 4:
		goto n
	}
a:
	t = d
e:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = X + 131086
	if u == 14 {
		goto o
	}
	H = 65535
	g = u & H
	k = u >> 16
	if base.B2i32(g != H)|base.B2i32(5 < k) == 0 {
		goto p
	}
	i = 9076928
	switch k - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		e = i
	case 3:
		goto s
	case 4:
		goto t
	}
b:
	x = e
f:
	ag = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ah = *(*int64)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c+24))) = ad + 1900
	P = 32
	*(*int64)(unsafe.Add(b, uint32(c+16))) = base.I64_rotl(ah, P)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_rotl(ag, P)
	m.StepsLeft = a - 1
	ae = Fn24520(m, l1, 26, 9058066, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto u
	}
	if 26 <= ae {
		goto v
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return l1
i:
	S = *(*int32)(unsafe.Add(b, _consts[219]))
	if S != 0 {
		goto w
	}
	y = 8876143
x:
	t = y
	goto e
w:
	y = 8932481
	goto x
j:
	A = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[219])))
	if A != 0 {
		goto y
	}
	B = 8902361
z:
	t = B
	goto e
y:
	B = A + 8
	goto z
g:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		d = n
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[219])))
	m.StepsLeft = a - 1
	W = Fn24441(m, n, V)
	b = m.M
	a = m.StepsLeft
	d = W
	goto a
c:
	if f != 0 {
		goto A
	}
	s = l
B:
	if j == 1 {
		d = s
		goto a
	}
	n = s
	goto g
n:
	if 3 < uint32(f) {
		d = h
		goto a
	}
	l = 56378000
	goto c
m:
	if f == 0 {
		n = h
		goto g
	}
	d = h
	goto a
l:
	if 49 < uint32(f) {
		d = h
		goto a
	}
	l = 56377680
	goto c
k:
	if 1 < uint32(f) {
		d = h
		goto a
	}
	l = 56377664
	goto c
A:
	r = l
	C = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn24553(m, r)
	b = m.M
	a = m.StepsLeft
	D = 1
	E = T + r + D
	F = C - D
	if F != 0 {
		r = E
		C = F
		goto C
	}
	s = E
	goto B
o:
	Y = *(*int32)(unsafe.Add(b, _consts[219]))
	if Y != 0 {
		goto D
	}
	G = 8876143
E:
	x = G
	goto f
D:
	G = 8932481
	goto E
p:
	I = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[219])))
	if I != 0 {
		goto F
	}
	J = 8902361
G:
	x = J
	goto f
F:
	J = I + 8
	goto G
h:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa == 0 {
		e = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[219])))
	m.StepsLeft = a - 1
	ac = Fn24441(m, p, ab)
	b = m.M
	a = m.StepsLeft
	e = ac
	goto b
d:
	if g != 0 {
		goto H
	}
	w = o
I:
	if k == 1 {
		e = w
		goto b
	}
	p = w
	goto h
t:
	if 3 < uint32(g) {
		e = i
		goto b
	}
	o = 56378000
	goto d
s:
	if g == 0 {
		p = i
		goto h
	}
	e = i
	goto b
r:
	if 49 < uint32(g) {
		e = i
		goto b
	}
	o = 56377680
	goto d
q:
	if 1 < uint32(g) {
		e = i
		goto b
	}
	o = 56377664
	goto d
H:
	v = o
	K = g
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn24553(m, v)
	b = m.M
	a = m.StepsLeft
	L = 1
	N = Z + v + L
	O = K - L
	if O != 0 {
		v = N
		K = O
		goto J
	}
	w = N
	goto I
u:
	m.StepsLeft = a
	return 0
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24454(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn24512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, f, g, e, o, p, q, h, r, n int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	*(*int32)(unsafe.Add(b, uint32(l2)+60)) = i - 1 | i
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == j {
		goto c
	}
	k = j - d
	if uint32(k) < uint32(l1) {
		goto d
	}
	c = l1
e:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = c + d
	l = l0 + c
	f = l1 - c
h:
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return l1
c:
	l = l0
	f = l1
	goto h
d:
	c = k
	goto e
f:
	base.MemoryCopy(m, l0, d, c)
	goto g
i:
	g = l
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn24494(m, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = a
	return l1 - e
m:
	n = e - h
	if n != 0 {
		g = g + h
		e = n
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
	goto b
}
func Fn24592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, g, s, F, t, u, c, G, h, d, i, H, j, I, v, w int32
	var J, x, e, k, K, l, L, y, z, N, A, f, n, O, o, P int32
	var B, C, Q, D, p, R, q, S, T, U, V, E, W int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	g = l1
	s = r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn24546(m, 8719994, s)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto f
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto e
	}
b:
	c = 0
g:
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	S = Fn8914(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return S
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l2)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 104, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	c = g
	goto g
h:
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if G != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = h
	i = 8964981
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	j = Fn6296(m, H)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	v = Fn6296(m, I)
	b = m.M
	a = m.StepsLeft
	if j != v {
		x = v
		goto k
	}
	w = 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if J != 0 {
		d = d + w
		i = i + w
		goto j
	}
	x = j
k:
	if j-x == 0 {
		p = 57212992
		goto d
	}
	e = h
	k = 8955270
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	l = Fn6296(m, K)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	y = Fn6296(m, L)
	b = m.M
	a = m.StepsLeft
	if l != y {
		A = y
		goto m
	}
	z = 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N != 0 {
		e = e + z
		k = k + z
		goto l
	}
	A = l
m:
	if l-A == 0 {
		p = 57213000
		goto d
	}
	f = h
	n = 8951915
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn6296(m, O)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	B = Fn6296(m, P)
	b = m.M
	a = m.StepsLeft
	if o != B {
		D = B
		goto o
	}
	C = 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Q != 0 {
		f = f + C
		n = n + C
		goto n
	}
	D = o
o:
	if o-D != 0 {
		q = -1
		goto p
	}
	p = 57213008
d:
	R = *(*int32)(unsafe.Add(b, uint32(p)))
	q = R
p:
	if q < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = q
	goto i
a:
	m.StepsLeft = a
	return 0
}
func Fn24645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn691(m, i, k, 0, h, j)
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
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	u = Fn737(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 8
	m.StepsLeft = a - 1
	x = Fn1161(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4523(m, l, l2, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn24647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn729(m, g, e, 8861352, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1187(m, n, o, l2)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn24648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn7018(m, l2, c+12)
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
	f = Fn8893(m, l0, l1)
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
	s = Fn6340(m, f, j, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6329(m, f)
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
	Fn11761(m, w, 9076928, 0)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, g, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, h, h)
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
func Fn24668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, l, f, n, g, h, i, d, o, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 1 {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn13572(m, f, l1, l4, l3, l2)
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
	Fn690(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((o-l6)&255) < uint32(l5) {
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
func Fn24770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn17527(m, d+4, l3, g, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d + 828
	m.StepsLeft = a - 1
	c = Fn20711(m, d+208, j, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	s = Fn17523(m, j)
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
	F = Fn20769(m, c)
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
	w = Fn24350(m, f)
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
	Fn20798(m, c, 1, -80, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn20780(m, c, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(l1))) = K
	m.StepsLeft = a - 1
	D = Fn20784(m, c, 1, e)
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
	A = Fn17154(m, h)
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
func Fn24860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, d, g, k, h, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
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
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
h:
	m.StepsLeft = b - 1
	Fn24566(m, c)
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
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn24862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn6119(m, h, i)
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
	y = Fn5093(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if y < 0 {
		c = f
		goto a
	}
	z = y
l:
	m.StepsLeft = a - 1
	I = Fn6118(m, z, i)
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
	t = Fn5093(m, e, d+12)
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
	G = Fn6118(m, h, i)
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
