package p136

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p130"
	"math"
	"unsafe"
)

func Fn111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, j, t, u, v, f, d, e, g, k, h, w, i, x, y int32
	var l, z, n, o, p, q, A, r int32
	_ = x
	s = m.G0
	c = s - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	u = Fn9648(m, t, 8870420, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto d
	}
	r = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = j - 20576
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto f
	}
	i = d
g:
	m.StepsLeft = b - 1
	x = Fn11962(m, e, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = i
	o = l
	p = z
h:
	if d != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	r = 3
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = k + d
	w = *(*int32)(unsafe.Add(a, uint32(j-20572)))
	if uint32(h) < uint32(w) {
		n = h
		o = g
		p = k
		goto h
	}
	i = h
	goto g
i:
	q = 16
	base.MemoryCopy(m, o+p+q, f+q, d)
	goto j
}
func Fn502(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, k, l, c, g, n, h, o, p, q, d, r, s, t, e int32
	var i, u, v, w, x, y int32
	_, _ = p, x
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[0])))
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	k = *(*int32)(unsafe.Add(b, uint32(f)+16))
	l = *(*int32)(unsafe.Add(b, uint32(f)+20))
	c = k
	g = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		m.StepsLeft = a
		return
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	p = Fn584(m, o, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)+40))
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	s = *(*int32)(unsafe.Add(b, uint32(d)+16))
	t = *(*int32)(unsafe.Add(b, uint32(d)+20))
	e = s
	i = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if u != 0 {
		goto f
	}
c:
	e = e + (r<<1&8 ^ 24)
	i = i - 1
	goto e
a:
	c = c + (j<<1&8 ^ 24)
	g = g - 1
	goto d
b:
	m.StepsLeft = a
	return
f:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	x = Fn584(m, w, l1, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, i, j, k, l, n, d, o, e, p, g, q, r, s int32
	var t, u int32
	var v int64
	_ = t
	h = m.G0
	c = h - 32
	m.G0 = c
	f = c + 16
	m.StepsLeft = b - 1
	Fn513(m, l2, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn686(m, c, f, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l)+128)))
	if n != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	t = Fn11482(m, s, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	goto f
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, j, g, k, l, n, o, p, f, q, r, s, t, u int32
	var v, w, x, h, c int32
	var y, z, A int64
	i = m.G0
	e = i - 16
	m.G0 = e
	d = -1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[3])))
	if j != 42 {
		c = d
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l1)+uint32(_consts[1])))
	if y != 2 {
		c = d
		goto a
	}
	g = l1 + 83024
	m.StepsLeft = a - 1
	k = Fn488(m, l1, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[3])))
	if n != 36 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[4])))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[1])))
	m.StepsLeft = a - 1
	f = Fn594(m, o, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn26264(m, f, 0, 10)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l3))) = z
	m.StepsLeft = a - 1
	Fn9523(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn488(m, l1, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if base.B2i32(t < 0)|base.B2i32(3 < uint32(l2)) != 0 {
		c = d
		goto a
	}
	A = *(*int64)(unsafe.Add(b, _consts[5]))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = A
	v = *(*int32)(unsafe.Add(b, uint32(l2<<2)+uint32(_consts[6])))
	m.StepsLeft = a - 1
	Fn519(m, l0, l1, 1, v, e+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if x != 7 {
		goto c
	}
	h = 0
d:
	c = h
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	h = -1
	goto d
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, e, l, n, o, p, q, r, s, t int32
	var u, f int32
	var v int64
	_, _ = n, t
	g = m.G0
	c = g - 32
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn601(m, l1, c+28)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if d <= 0 {
		goto d
	}
	e = c + 8
	m.StepsLeft = a - 1
	Fn602(m, e, base.I64_extend_i32_u(d))
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn603(m, l1, e, d, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn647(m, e, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+128)))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	t = Fn11483(m, s, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	f = 0
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+128)))
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9675(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	f = -1
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 24013032
	goto e
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	v = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	goto g
}
func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, e, k, l, n, f, o, p, g, q, r, s, h, d int32
	var i int64
	j = m.G0
	b = j - 4112
	m.G0 = b
	e = -1
	m.StepsLeft = a - 1
	k = Fn585(m, l0, b+16, 4095, b+12)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		d = e
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	switch n - 42 {
	case 0:
		goto c
	default:
		d = e
	case 3:
		goto d
	}
b:
	m.G0 = b + 4112
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(c, _consts[7])) = 0
	g = b + 16 | 1
	m.StepsLeft = a - 1
	i = Fn26265(m, g, b+8)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(b)+8))
	s = *(*int32)(unsafe.Add(c, _consts[7]))
	h = base.B2i32(r == g) | base.B2i32(s == 68) | base.B2i32(uint64(i-2147483648) < 18446744071562067967)
	if h == 0 {
		goto e
	}
f:
	d = 0 - h
	goto b
d:
	f = 1
	o = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn586(m, l0, b+16|f, o-f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = e
	goto b
e:
	*(*uint32)(unsafe.Add(c, uint32(l1))) = uint32(i)
	goto f
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, c, e, k, C, D, E, f, d, g, l, n, o, F, p int32
	var q, r, s, h, t, G, u, H, I, v, J, K, L, N, O int32
	var w, x, y, z, i, A, P, Q int64
	_ = N
	j = 0
	w = 0
	B = m.G0
	c = B - 1056
	m.G0 = c
	e = c + 32
	k = 1024
	base.MemoryFill(m, e, j, k)
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = w
	m.StepsLeft = a - 1
	C = Fn585(m, l2, e, k, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 2
	v = -1
e:
	J = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if J == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	N = Fn11483(m, L, c+16)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	m.G0 = c + 1056
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
c:
	E = int32(*(*int8)(unsafe.Add(b, uint32(c)+32)))
	x = 0
	f = e | 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = f + 1
	g = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	l = g & 255
	if base.B2i32(l == 32)|base.B2i32(4294967290 < uint32(g-14)) != 0 {
		f = d
		goto h
	}
	n = 1
	switch l - 43 {
	case 0:
		o = n
		goto b
	default:
	case 2:
		goto i
	}
	p = d - 1
	q = g
	r = n
j:
	s = q - 48
	if uint32(s) <= 9 {
		goto k
	}
	i = x
l:
	if r != 0 {
		goto m
	}
	A = i
n:
	P = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	H = Fn643(m, c+16, l2, E, A, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		v = j
		goto e
	}
	goto d
b:
	F = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	p = d
	q = F
	r = o
	goto j
i:
	o = 0
	goto b
k:
	h = p + 1
	t = s
	y = x
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = y*10 - base.I64_extend_i32_u(t)
	G = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	u = G - 48
	if uint32(u) < 10 {
		h = h + 1
		t = u
		y = z
		goto o
	}
	i = z
	goto l
m:
	A = 0 - i
	goto n
f:
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = K
	Q = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l1))) = Q
	goto g
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, i, j, k, l, n, d, o, e, p, g, q, r, s int32
	var t, u int32
	var v int64
	_ = t
	h = m.G0
	c = h - 48
	m.G0 = c
	f = c + 16
	m.StepsLeft = b - 1
	i = Fn627(m, l2, f, c+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn686(m, c+32, f, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if n == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	t = Fn11482(m, s, c+32)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if o != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12033(m, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	goto f
}
func Fn807(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, d, r, s, j, k, e, f, g, h, t, u, l, n, i int32
	var v, w, x, y, o, z, A, B, C, p, D int32
	_ = B
	q = m.G0
	c = q - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn1503(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == 4 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn801(m, l0, l1, 333, 325)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	m.StepsLeft = a - 1
	w = Fn1504(m, l0, 0, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(y-8)))
	if o == 0 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(o)+128)))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	B = Fn10155(m, A, 8735258, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	j = d + 16
	k = 8887486
	if j == k {
		goto j
	}
	e = j
	f = k
	g = 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto l
	}
	h = 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[9]))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[9]))))
	if l == n {
		e = e + h
		f = f + h
		g = g - h
		goto k
	}
	i = l - n
d:
	if i == 0 {
		goto h
	}
	goto g
j:
	i = 0
	goto d
l:
	i = 0
	goto d
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
c:
	p = 0
	m.StepsLeft = a - 1
	Fn730(m, l1, l0+16, p, c+8, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, d, e, n, h, f, o, p, i, q, j, r, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn1060(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn26283(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn1069(m, g, l1, c, f, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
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
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	base.MemoryCopy(m, h, l2, d)
	goto e
}
func Fn1305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, f, k, l, n, c, g, o, i, p, d, q, r, s, e, h int32
	var t, u, v int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-17756)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = l
	g = n
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
			if o == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				p = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(p)+168)) = 0
				d = *(*int32)(unsafe.Add(a, uint32(i)+40))
				if d == 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(d)+8))
					r = *(*int32)(unsafe.Add(a, uint32(d)+16))
					s = *(*int32)(unsafe.Add(a, uint32(d)+20))
					e = r
					h = s
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if h == 0 {
							break
						}
						t = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
						if t != 0 {
							u = *(*int32)(unsafe.Add(a, uint32(e)))
							v = *(*int32)(unsafe.Add(a, uint32(u)))
							*(*int64)(unsafe.Add(a, uint32(v)+168)) = 0
						} else {
						}
						e = e + (q<<1&8 ^ 24)
						h = h - 1
						continue
						break
					}
				}
			}
			c = c + (k<<1&8 ^ 24)
			g = g - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn1488(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == 0 {
		goto e
	}
	if c&1 == 0 {
		goto c
	}
f:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8889496, 7)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if g == 1 {
		goto g
	}
	switch d - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn1406(m, l0, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	if c&1 != 0 {
		goto f
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if e == 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8847551, 7)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8854495, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8854500, 4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8843527, 2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8844275, 2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, f, v, g, d, w, x, h, i, y, j, e, z, A, k, l int32
	var B, n, c, C, D, E, F, G, o, p, q, r, s, t, H int32
	_ = D
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 3 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9628(m, d, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		o = d
		p = h
		goto b
	}
	j = i
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn9628(m, e, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		o = e
		p = k
		goto b
	}
	n = l
h:
	m.StepsLeft = a - 1
	c = Fn1402(m, l2, 8843597, 6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn1410(m, c, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1405(m, c, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m, c, l0+80)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn9611(m, t, s, 0, r, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 3
	m.StepsLeft = a - 1
	Fn9610(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = 0
		q = g
		r = g
		s = 0
		t = 1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	q = o
	r = 4
	s = p
	t = 9
	goto c
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	j = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	n = A
	goto h
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, c, i, t, j, u, f, v, k, l, w, x, n, o, p int32
	var g, y, z, q, r, d, A, B, C, D, h int32
	e = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	i = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != i {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	w = Fn9635(m, f, c+12, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	n = f
	o = 9
	p = l
g:
	g = 0
	m.StepsLeft = a - 1
	Fn9611(m, o, p, g, g, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
c:
	r = 0
	if q < r {
		h = r
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, 8854201, 6)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1406(m, d, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = D
	h = d
	goto b
f:
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = z
	goto c
d:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = e
		o = i
		p = e
		goto g
	}
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	q = k
	goto c
}
func Fn1560(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, c, e, f, h, q, g, i, r, s, t int32
	var u, v int32
	var w, x, j float64
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch k - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8877503, 10)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Fn1405(m, l0, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn1403(m, l0, 8854787, 10)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	o = *(*int32)(unsafe.Add(b, uint32(d)+16))
	p = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = o
	e = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if f != 0 {
		goto f
	}
g:
	c = c + (n<<1&8 ^ 24)
	e = e - 1
	goto e
a:
	m.StepsLeft = a
	return
f:
	if f == 10 {
		goto h
	}
	g = c
	i = f
i:
	if i == 5 {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn11865(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = x
k:
	m.StepsLeft = a - 1
	Fn1413(m, l0, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	g = h + 8
	i = q
	goto i
j:
	w = *(*float64)(unsafe.Add(b, uint32(g)))
	j = w
	goto k
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, g, l, f, n, o, p, q, d, e, r, h, i, s int32
	var t int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn703(m, l2, l0+48, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(i)
	if o == i {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn9523(m, s)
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
c:
	g = 1
	m.StepsLeft = b - 1
	Fn9610(m, g, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, h, q, d)
	goto e
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, g, l, f, n, o, p, q, d, e, r, h, i, s int32
	var t int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn701(m, l2, l0+48, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(i)
	if o == i {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9523(m, s)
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
c:
	g = 1
	m.StepsLeft = b - 1
	Fn9610(m, g, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, h, q, d)
	goto e
}
func Fn1651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, k, d, l, n, g, o, p, h, q, r, s, t int32
	var e, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f != i {
		goto b
	}
c:
	m.StepsLeft = b
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, j, f+542)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n-2))) = uint8(g)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*uint8)(unsafe.Add(a, uint32(o+p-1))) = uint8(g)
	if c != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e + u
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c
	m.StepsLeft = b
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, r, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, q, c, h)
	goto h
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, i, b, j, k, g, h, c, l, n, o, p int32
	var q, r, s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	f = 3
	i = l3 + int32(uint32(d)>>(uint(f)%32))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(i))) = q
	b = d + f
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	j = l3 + int32(uint32(e)>>(uint(f)%32))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(l0) < 1048577 {
		k = 5
	} else {
		k = 6
	}
	if uint32(l0) < 65537 {
		g = 4
	} else {
		g = k
	}
	h = 7
	*(*int64)(unsafe.Add(a, uint32(j))) = r | base.I64_extend_i32_u(g-4)<<(uint(base.I64_extend_i32_u(e&h))%64)
	c = b + g<<2
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	l = 3
	n = l3 + int32(uint32(b)>>(uint(l)%32))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = s | base.I64_extend_i32_u(l0-o)<<(uint(base.I64_extend_i32_u(b&h))%64)
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + o
	p = l3 + int32(uint32(c)>>(uint(l)%32))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(p))) = t | base.I64_extend_i32_u(l1)<<(uint(base.I64_extend_i32_u(c&h))%64)
	return
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, c, k, l, h, n, o, i, p, e, j int32
	if l1 != 0 {
		goto c
	}
	f = 32768
d:
	if uint32(f) < uint32(l2) {
		goto e
	}
	g = l2
f:
	d = 256
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(g) {
		d = d << 1
		goto g
	}
	c = d << (uint(base.B2i32(d&699050|l1 == 0)) % 32)
	if uint32(c) <= 1024 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[10])))
	if uint32(c) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[10]))) = c
	h = l0 + 800
	n = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[11])))
	m.StepsLeft = a - 1
	Fn1740(m, h, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[11]))) = 0
	m.StepsLeft = a - 1
	i = Fn1739(m, h, c<<2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[11]))) = i
	e = i
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	j = c << 2
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return e
c:
	f = 131072
	goto d
e:
	g = f
	goto f
h:
	e = l0 + 2080
	goto b
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[11])))
	e = l
	goto b
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, e, int32(0), j)
	goto k
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, w, x, h, y, z, A, B, i, d, e, j, C, D int32
	var E, F, G, H, c, I, J, K, L, f, k, l, n, o, p int32
	var q, r, s, t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto c
	}
b:
	m.StepsLeft = b - 1
	A = Fn11796(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
c:
	i = g - 8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn12108(m, C, 8466669, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E == 0 {
		goto g
	}
	c = j
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if I == 0 {
		goto i
	}
	f = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(k)+176))
	r = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if q == r {
		goto k
	}
	if q < r {
		goto l
	}
	n = 1
m:
	o = n
n:
	p = o
o:
	m.StepsLeft = b
	return p
d:
	e = h - 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto f
	}
	goto e
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	Fn2089(m, d, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	c = H
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn2089(m, c, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = L
	goto j
k:
	s = *(*int64)(unsafe.Add(a, uint32(k)+48))
	t = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if s == t {
		o = 0
		goto n
	}
	if s < t {
		goto p
	}
	l = 1
q:
	p = l
	goto o
p:
	l = -1
	goto q
l:
	n = -1
	goto m
}
func Fn1996(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, e, u, h, v, w, x, d, i, y, j int32
	var k, l, n, o, z, p, q, A int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto b
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn9635(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = 9
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = x
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn9618(m, i, 8995801, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn9611(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = 1000000000
	q = base.I32_div_u_s(d, p)
	m.StepsLeft = a - 1
	Fn1993(m, l1, q, d-q*p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn2041(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var J, c, n, g, o, p, K, d, h, L, q, r, s, t, i, u int32
	var j, v, w, e, x, N, y, z, A, B, k, O, f, l, C, P int32
	var D, E int32
	var F, G, H, I int64
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = J + 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 8572508
	g = int32(*(*int8)(unsafe.Add(b, uint32(c-1))))
	o = 5
	p = g & 255
	K = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	if base.B2i32(p == K)|0 == 0 {
		goto b
	}
	u = n
	j = o
c:
	if j == 0 {
		goto d
	}
	v = u
	w = j
e:
	e = v
	x = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g&255 == N {
		goto g
	}
	y = 1
	z = x - y
	if z != 0 {
		e = e + y
		x = z
		goto f
	}
d:
	A = 0
h:
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B == 46 {
		goto j
	}
	f = c
	l = B
k:
	if l|32 != 109 {
		goto l
	}
	C = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	D = P
	E = C
m:
	if D == 46 {
		goto n
	}
o:
	if l1 == 12 {
		goto p
	}
	F = 0
q:
	G = 12
	if l1 != G {
		goto r
	}
	H = 0
s:
	if g&255|32 == 97 {
		goto t
	}
	I = H
u:
	m.StepsLeft = a
	return I
b:
	d = n
	h = o
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	q = L ^ p*16843009
	r = -2139062144
	if (16843008-q|q)&r != r {
		v = d
		w = h
		goto e
	}
	s = 4
	t = d + s
	i = h - s
	if 3 < uint32(i) {
		d = t
		h = i
		goto v
	}
	u = t
	j = i
	goto c
g:
	A = e
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto a
j:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	f = k
	l = O
	goto k
l:
	D = l
	E = f
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = E + 1
	goto o
p:
	F = -12
	goto q
r:
	H = G
	goto s
t:
	I = F
	goto u
}
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, p, j, e, f, k, l, n, q, r, o, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 60 {
		goto c
	}
	j = 1
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == 0 {
		goto a
	}
	if k != 62 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + l
	n = e - l
	if n <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn9581(m, c+j, n)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
f:
	o = d - 1
	if o <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn9581(m, c, o)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return s
c:
	d = 1
	h = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 25 < uint32((h&223-65)&255) {
		goto f
	}
	i = d + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = d + 1
	h = p
	goto g
e:
	e = e + 1
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn2090(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, e, f, a, r, s, g, t, d, h, u, v, i, j, k, l int64
	var n, o, w, p, q, x int64
	c = l0 + 719468
	if c < 0 {
		e = l0 + 573372
	} else {
		e = c
	}
	f = base.I64_div_s(e, int64(146097))
	a = f*-146097 + c
	r = base.I64_div_u_s(a, int64(36524))
	s = base.I64_div_u_s(a, int64(146096))
	g = 1460
	t = base.I64_div_u_s(a, g)
	d = r + a - (s + t)
	h = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = h + f*400
	u = base.I64_div_u_s(d, g)
	v = base.I64_div_u_s(d, int64(36500))
	i = a - u + v + h*-365
	j = 5
	k = 2
	l = i*j + k
	n = 153
	o = base.I64_div_u_s(l, n)
	w = base.I64_div_u_s(o*n+k, j)
	*(*int64)(unsafe.Add(b, uint32(l3))) = i - w + 1
	if uint64(l) < 1530 {
		p = 3
	} else {
		p = -9
	}
	q = p + o
	*(*int64)(unsafe.Add(b, uint32(l2))) = q
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = x + base.I64_extend_i32_u(base.B2i32(q < 3))
	return
}
func Fn2135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, f, g, h, q, i, j, k, l, r, s, t, u int32
	var v, w, n, x, c, y int32
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto d
	}
	g = l0 + 48
	h = 9
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == h {
		goto e
	}
	i = g
	j = h
	k = 14
	l = 1
f:
	m.StepsLeft = b - 1
	Fn9611(m, j, l, 0, k, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	t = Fn11715(m, g, 8424514, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if v != 0 {
		goto g
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[15])) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[16])) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	if n&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
b:
	m.StepsLeft = b
	return
d:
	e = 1
	m.StepsLeft = b - 1
	Fn9610(m, e, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn12033(m, 75553992)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2141(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, c, o, p, q, d, r, s int32
	var t, u, v int32
	_ = f
	e = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	f = Fn9657(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn9681(m, l0, 8633844, 5, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn9681(m, l0, 8747096, 4, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	Fn9681(m, l0, 8606086, 6, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn9684(m, l0, 8731448, 7, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn9684(m, l0, 8721216, 4, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn9681(m, l0, 8710326, 4, u)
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
c:
	m.StepsLeft = a - 1
	Fn9685(m, l0, 8731448, 7, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn9685(m, l0, 8721216, 4, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2371(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, p, f, g, h, i, e, j, k, q, l, r, b, n, o, s int32
	_ = p
	if 100 <= l0 {
		goto a
	}
	d = 0
	p = base.B2i32(l0 < d)
	if l0 < d {
		goto b
	}
	f = 1
c:
	if l0 < d {
		goto d
	}
	g = 10856437
e:
	h = f
	i = g
f:
	e = i
	j = h + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j - 1
	if k <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn26283(m, e)
	c = m.M
	a = m.StepsLeft
	l = q + e + 1
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r != 0 {
		e = l
		j = k
		goto g
	}
	m.StepsLeft = a
	return
a:
	h = l0 - 100
	i = 10849376
	goto f
b:
	f = d - l0
	goto c
d:
	g = 10853920
	goto e
h:
	b = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(e+b))))
	if n == 0 {
		goto j
	}
	if b != 127 {
		goto k
	}
	o = 127
l:
	s = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+o))) = uint8(s)
	m.StepsLeft = a
	return
k:
	*(*uint8)(unsafe.Add(c, uint32(l1+b))) = uint8(n)
	b = b + 1
	goto i
j:
	o = b
	goto l
}
func Fn2440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, e, n, f, o, p, q, g, h, r, s int32
	var t, u, v int32
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	k = Fn9648(m, j, 8870420, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	e = d - 72
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d-68)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = 0
	m.StepsLeft = b - 1
	h = Fn13973(m, p, q+16, g, g, c+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto d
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
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8787467, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn2438(m, e, h, 8534156, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn13929(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2514(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, e, d, h, i, c, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e != 15 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	if e != 31 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1885960807
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, A, B, g, r, s, t, h, i, j, k, e, u int32
	var f, l, n, C, D, E, v, w, x, o, y, z, F, G int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l4)))
	d = l1 + l3
	q = 1
	if base.B2i32(l1 != q)|base.B2i32(l3 != q) == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l2)))
		B = *(*int32)(unsafe.Add(b, uint32(p)))
		g = A * B
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		if d != 2 {
		} else {
			r = 10000
			s = base.I32_div_u_s(g, r)
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
			*(*int32)(unsafe.Add(b, uint32(c))) = g - s*r
		}
	} else {
		t = 0
		h = d
		i = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h != 0 {
				*(*int32)(unsafe.Add(b, uint32(i))) = 0
				h = h - 1
				i = i + 4
				continue
			}
			break
			break
		}
		j = t
		k = c
		e = t
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if l1 == e {
				break
			}
			if 42 <= uint32(j) {
				m.StepsLeft = a - 1
				Fn2657(m, c, d)
				b = m.M
				a = m.StepsLeft
				u = 0
			} else {
				u = j
			}
			f = k
			l = l3
			n = l2
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if l != 0 {
					C = *(*int32)(unsafe.Add(b, uint32(f)))
					D = *(*int32)(unsafe.Add(b, uint32(n)))
					E = *(*int32)(unsafe.Add(b, uint32(p+e<<2)))
					*(*int32)(unsafe.Add(b, uint32(f))) = C + D*E
					v = 4
					f = f + v
					l = l - 1
					n = n + v
					continue
				}
				break
				break
			}
			w = 1
			j = u + w
			k = k + 4
			e = e + w
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn2657(m, c, d)
		b = m.M
		a = m.StepsLeft
	}
	x = *(*int32)(unsafe.Add(b, uint32(l4)))
	o = x + d<<2 - 4
	y = d + 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		z = y - 1
		F = *(*int32)(unsafe.Add(b, uint32(o)))
		if F == 0 {
			o = o - 4
			y = z
			continue
		}
		break
		break
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	*(*int32)(unsafe.Add(b, uint32(l4))) = G
	m.StepsLeft = a
	return z
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	b := m.M
	var r, g, h, i, j, c, d, k, l, s, t, u, B, v, e, n int32
	var o, C, D, E, w, x, f, p, q, y, z, A, F int32
	r = 0
	g = l5
	h = l4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 0 {
			*(*int32)(unsafe.Add(b, uint32(h))) = 0
			g = g - 1
			h = h + 4
			continue
		}
		break
		break
	}
	i = r
	j = l4
	c = r
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if l1 == c {
			break
		}
		if 42 <= uint32(i) {
			d = l4
			k = l5 - 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if k != 0 {
					l = d + 4
					s = *(*int32)(unsafe.Add(b, uint32(d)))
					t = 10000
					u = base.I32_div_u_s(s, t)
					B = *(*int32)(unsafe.Add(b, uint32(l)))
					*(*int32)(unsafe.Add(b, uint32(l))) = u + B
					*(*int32)(unsafe.Add(b, uint32(d))) = s - u*t
					d = l
					k = k - 1
					continue
				}
				break
				break
			}
			v = 0
		} else {
			v = i
		}
		e = j
		n = l3
		o = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if n != 0 {
				C = *(*int32)(unsafe.Add(b, uint32(e)))
				D = *(*int32)(unsafe.Add(b, uint32(o)))
				E = *(*int32)(unsafe.Add(b, uint32(l0+c<<2)))
				*(*int32)(unsafe.Add(b, uint32(e))) = C + D*E
				w = 4
				e = e + w
				n = n - 1
				o = o + w
				continue
			}
			break
			break
		}
		x = 1
		i = v + x
		j = j + 4
		c = c + x
		continue
		break
	}
	f = l4
	p = l5 - 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if p != 0 {
			q = f + 4
			y = *(*int32)(unsafe.Add(b, uint32(f)))
			z = 10000
			A = base.I32_div_u_s(y, z)
			F = *(*int32)(unsafe.Add(b, uint32(q)))
			*(*int32)(unsafe.Add(b, uint32(q))) = A + F
			*(*int32)(unsafe.Add(b, uint32(f))) = y - A*z
			f = q
			p = p - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn2661(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, i, j, t, f, c, k, l, n, o, u, v, p, g, w int32
	var x, q, y, h, e, z, r int32
	s = m.G0
	d = s - 32
	m.G0 = d
	i = l1 >> 31
	j = l1 ^ i - i
	t = base.I32_rem_u_s(j, int32(10))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(t)
	f = j
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + d
	if 10 <= uint32(f) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2643(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	g = Fn2640(m, c+1, p, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if l1 < 0 {
		goto d
	}
	q = g
e:
	y = *(*int32)(unsafe.Add(b, uint32(q)+8))
	h = y
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e+c+1 {
		goto g
	}
	m.G0 = d + 32
	m.StepsLeft = a
	return
c:
	l = 1
	n = 10
	o = base.I32_div_u_s(f, n)
	u = base.I32_rem_u_s(o, n)
	*(*uint8)(unsafe.Add(b, uint32(k+l))) = uint8(u)
	f = o
	c = c + l
	goto b
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = x
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(z)
	r = 1
	h = h + r
	e = e - r
	goto f
}
func Fn2706(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, e, n, h, f, o, d, i, j, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != g+k*24 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	c = c + 24
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e&1 != 0 {
		goto e
	}
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	if h <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = o
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
b:
	m.StepsLeft = b - 1
	Fn12400(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e&-2)+36)) = n
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	goto h
i:
	m.StepsLeft = b
	return
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, i, p, j, q, r, f, k, s, c, d, t, l, u int32
	var g, e, v, w, x, y, z, A, B, C, D, E int32
	_ = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if o&255 == 2 {
		goto f
	}
	i = 75560884
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = p
h:
	m.StepsLeft = b - 1
	q = Fn2969(m, l1, l2, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	f = 0
	if l0 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		c = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	c = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t + 1
	if l == 0 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
d:
	m.StepsLeft = b - 1
	e = Fn2958(m, g, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	y = Fn2959(m, w, c, e, 0, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2965(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	j = n
	goto h
f:
	i = 75560932
	goto g
a:
	m.StepsLeft = b
	return
i:
	g = 0
	goto d
j:
	m.StepsLeft = b - 1
	Fn3240(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	C = Fn2963(m, B, e, c, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, n, c, o, i, j, g, p, d, e, q, k, l int32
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
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	c = n
a:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(18 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&262150 == 0) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	d = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	m.StepsLeft = b
	return l
f:
	base.MemoryCopy(m, k, g, d)
	goto g
}
func Fn3090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, d, h, q, e, r, f, s, t, u int32
	var v, w, i, x, j, y, z, A, B, C int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8954686
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	n = Fn9648(m, l, 8567232, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 0
	if g == d {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4957(m, 21822240, p, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = q
c:
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn3248(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8666830, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	u = Fn12616(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = u
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	i = Fn3220(m, l1, w, f, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10887488
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn3251(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	goto b
}
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aZ, l, p, b, h, y, n, J, a0, K, L, a1, N, O, P, a2 int32
	var a3, a4, u, Q, q, v, R, S, z, a5, A, T, U, V, a6, a7 int32
	var a8, W, X, a9, ba, Y, Z, aa, ab, ac, ad, ae, af, w, B, r int32
	var C, ag, d, e, i, f, o, g, bb, ah, ai, aj, bc, bd, be, ak int32
	var al, am, an, D, ao, ap, aq, bf, bg, bh, ar, E, as, at, au, bi int32
	var bj, bk, av, aw, ax, F, ay, az, aA, bl, bm, bn, aB, G, aC, aD int32
	var aE, bo, bp, bq, aF, aG, aH, aI, br, bs, bt, k, x, aJ, aK, aL int32
	var aM, aN, aO, bu, bv, bw, bx, aP, aQ, aR, H, by, aS, aT, aU, s int32
	var t, I, aV, bz, j, aW, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aX, bP, aY int32
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	p = l1 + l2
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = l + 12
	y = 0
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	J = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a0 == J {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u != 0 {
		goto t
	}
	W = y
	X = y
u:
	ab = n
	ac = W
	ad = u
	ae = X
	af = 0
v:
	w = ab
	B = af
	r = ac
	C = ad
	ag = ae
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto w
	}
	k = w
	x = C
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(p) <= uint32(k) {
		goto y
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if -64 <= aK {
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = aK&63 | bx<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = 1
	aR = k + aQ
	H = x - aQ
	if H != 0 {
		k = aR
		x = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(by+r<<2))) = aP
	aS = aR
	aT = H
A:
	w = aS
	B = 0
	C = aT
	goto i
j:
	m.G0 = l + 16
	m.StepsLeft = c
	return aY
B:
	aY = -1
	goto j
a:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, bC, l+8, aW+bB<<2)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, bH, bI, bK)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto k
	}
	if bM != 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 0
	if bF == 15 {
		goto C
	}
	aX = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aX
	if j == 15 {
		goto q
	}
	aY = aX
	goto j
f:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bz)
	j = 15
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	goto f
b:
	j = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	j = 15
	goto a
h:
	j = I
	goto a
r:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == K {
		I = J
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a1) < uint32(N+O) {
		goto f
	}
	P = N << 2
	if P != 0 {
		goto D
	}
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + a4
	goto s
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, a2+O<<2, L, P)
	goto E
m:
	ab = Z
	ac = q
	ad = aa
	ae = v
	af = 1
	goto v
F:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z&63 | ba<<6
	Y = 1
	Z = n + Y
	aa = u - Y
	goto m
t:
	if uint32(p) <= uint32(n) {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(v) <= uint32(q) {
		I = 15
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S == R {
		Z = n
		aa = u
		goto m
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(S) <= uint32(z) {
		goto H
	}
I:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == A {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(U+q) {
		aV = n
		goto l
	}
	V = U << 2
	if V != 0 {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + a8
	W = q
	X = v
	goto u
G:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	j = Q
	goto a
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(z) <= uint32(a5) {
		goto F
	}
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, a6+q<<2, T, V)
	goto K
d:
	w = t
	B = 1
	r = e
	C = s
	ag = i
	goto i
n:
	s = aU
	t = d + 1
	goto d
w:
	d = w
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(d) < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		I = 0
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i) <= uint32(e) {
		goto g
	}
	f = d + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g = o & 255
	if 0 <= o {
		goto L
	}
	if uint32(o) <= 4294967263 {
		goto M
	}
	if uint32(o) <= 4294967279 {
		goto N
	}
	if uint32(o) <= 4294967284 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(aH+e) {
		goto g
	}
	aI = aH << 2
	if aI != 0 {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs + bt
	d = f
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bb+e<<2))) = g
	d = f
	goto c
M:
	if !(uint32(o) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 31
		ak = 1
		s = ak
		t = d + ak
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(ai+e) {
		goto g
	}
	aj = ai << 2
	if aj != 0 {
		goto R
	}
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + be
	d = f
	goto c
R:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bc+e<<2, ah, aj)
	goto S
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 15
	if p == f {
		goto T
	}
	if g != 237 {
		goto U
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -96 <= ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar&31 | 832
	s = 1
	t = d + 2
	goto d
T:
	if g == 224 {
		goto W
	}
	if g != 237 {
		goto X
	}
	al = 159
	am = 128
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(am)
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934606
	j = 14
	goto a
W:
	al = 191
	am = 160
	goto Y
U:
	if g != 224 {
		goto Z
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((an - -64)&255) <= 223 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an & 63
	s = 1
	t = d + 2
	goto d
Z:
	aU = 2
	goto n
aa:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(D)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == D {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(ap+e) {
		goto e
	}
	aq = ap << 2
	if aq != 0 {
		goto ab
	}
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg + bh
	d = f
	goto c
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bf+e<<2, ao, aq)
	goto ac
V:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == E {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(at+e) {
		goto e
	}
	au = at << 2
	if au != 0 {
		goto ad
	}
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + bk
	d = f
	goto c
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bi+e<<2, as, au)
	goto ae
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 7
	if p == f {
		goto af
	}
	switch g - 240 {
	case 0:
		goto ag
	default:
		aU = 3
		goto n
	case 4:
		goto ah
	}
af:
	switch g - 240 {
	case 0:
		av = 191
		aw = 144
		goto o
	default:
	case 4:
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12884901902
	j = 14
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aw)
	goto aj
ai:
	av = 143
	aw = 128
	goto o
p:
	aF = 2
	s = aF
	t = d + aF
	goto d
ah:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -112 <= aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB&15 | 256
	goto p
ag:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if !(uint32((ax - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax & 63
		goto p
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay == F {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(az+e) {
		goto e
	}
	aA = az << 2
	if aA != 0 {
		goto al
	}
am:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + bn
	d = f
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bl+e<<2, ay, aA)
	goto am
ak:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(G)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == G {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(aD+e) {
		goto e
	}
	aE = aD << 2
	if aE != 0 {
		goto an
	}
ao:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp + bq
	d = f
	goto c
an:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bo+e<<2, aC, aE)
	goto ao
P:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, br+e<<2, aG, aI)
	goto Q
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	aJ = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	j = aJ
	goto a
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == aL {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ag) < uint32(aN+r) {
		aV = k
		goto l
	}
	aO = aN << 2
	if aO != 0 {
		goto ap
	}
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv + bw
	aS = k
	aT = x
	goto A
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bu+r<<2, aM, aO)
	goto aq
k:
	m.StepsLeft = c
	return 0
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, l, n, o, e, p, q, r, s, t, g, u int32
	var h, v, w, x, d int32
	i = m.G0
	c = i - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto d
	}
	e = l1
e:
	m.StepsLeft = b - 1
	p = Fn3215(m, e, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, h, g, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8458825, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + 8
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2729(m, r, s, 0, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = l3
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn12112(m, 8817432, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, q, r, B, s, i, e, j, k, t, u, f, g, C, c int32
	var D, v, h, w, E, F, G, l, n, x, H, I, J, o, p, y int32
	var z int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l3 != 0 {
		goto f
	}
	d = 9104265
g:
	m.StepsLeft = a - 1
	q = Fn11430(m, A, d, l4)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	B = *(*int32)(unsafe.Add(b, uint32(r)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	i = B + s<<4
	e = 0
	j = s
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = i
	t = 0 - j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	f = t + u
	if f == u {
		y = e
		goto j
	}
	g = k - 16
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k-8))))
	if C == 0 {
		k = g
		t = f
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	D = Fn26283(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn11430(m, l1, c, D)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto k
	}
l:
	x = 1
	if l2 == c {
		o = x
		goto b
	}
	if l2 == 0 {
		goto m
	}
	if c == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn26276(m, l2, c)
	b = m.M
	a = m.StepsLeft
	o = base.B2i32(J == 0)
b:
	p = o
c:
	if p == 0 {
		goto o
	}
	y = c
j:
	m.StepsLeft = a
	return y
f:
	d = l3
	goto g
h:
	m.StepsLeft = a
	return 0
o:
	if e != 0 {
		goto p
	}
	z = c
q:
	i = g
	e = z
	j = 0 - f
	goto a
k:
	h = *(*int32)(unsafe.Add(b, uint32(v)))
	w = 1
	if h == d {
		l = w
		goto d
	}
	if h == 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	G = Fn26276(m, h, d)
	b = m.M
	a = m.StepsLeft
	l = base.B2i32(G == 0)
d:
	n = l
e:
	if n == 0 {
		i = g
		j = 0 - f
		goto a
	}
	goto l
r:
	if d == 0 {
		l = w
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = base.B2i32(E == 0)
	goto e
s:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	n = base.B2i32(F == 0)
	goto e
m:
	if c == 0 {
		o = x
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = base.B2i32(H == 0)
	goto c
n:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	p = base.B2i32(I == 0)
	goto c
p:
	z = e
	goto q
}
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, l, f, e, n, g, o, p, q, r, s, t int32
	var u, v, w, x, y, c int32
	d = -1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	i = Fn12611(m, l0, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn12582(m, l0, 2, 9049658)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		c = d
		goto b
	}
	f = l1 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)))
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn12582(m, l0, 1, 9051781)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch n - 3 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
c:
	f = e + 24
	goto d
g:
	m.StepsLeft = a - 1
	q = Fn12582(m, l0, 1, 9040030)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	t = Fn3317(m, l0, s, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn12582(m, l0, 1, 8948086)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		c = d
		goto b
	}
	goto c
f:
	g = *(*int32)(unsafe.Add(b, uint32(e)+40))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn3317(m, l0, g, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto c
	}
	c = d
	goto b
}
func Fn3387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, l, n, o, d, f, p, g, q, r, s, c, t int32
	var u, v, h, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		l = *(*int32)(unsafe.Add(a, uint32(e)+20))
		if l == 0 {
			m.StepsLeft = b
			return 0
		}
		n = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2179
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
		g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
		q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		m.StepsLeft = b
		return q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4884(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)+48))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	m.StepsLeft = b
	return c
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, h, i, k, o, l, j, n, g int32
	var d int64
	e = 0
	f = e
	d = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 != f {
		goto f
	}
	switch l2 - 2 {
	case 0:
		goto g
	default:
		g = e
	case 2:
		goto h
	case 6:
		goto i
	}
a:
	m.StepsLeft = a
	return g
c:
	if j == 0 {
		g = e
		goto a
	}
	n = j - 57642400
	if n == -1 {
		g = e
		goto a
	}
	f = f + 1
	d = base.I64_extend_i32_u(n) | d<<4
	goto e
d:
	j = 0
	goto c
f:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l1+f))))
	if uint32((b-65)&255) <= 25 {
		goto j
	}
	if b == 0 {
		goto d
	}
	i = b
k:
	m.StepsLeft = a - 1
	k = Fn26275(m, 57642400, i)
	c = m.M
	a = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o == i&255 {
		goto l
	}
	l = 0
m:
	j = l
	goto c
j:
	if uint32(b-65) < 26 {
		goto n
	}
	h = b
o:
	if h&255 != 0 {
		i = h
		goto k
	}
	goto d
n:
	h = b | 32
	goto o
l:
	l = k
	goto m
b:
	g = 1
	goto a
g:
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(d)
	goto b
h:
	*(*uint16)(unsafe.Add(c, uint32(l0))) = uint16(d)
	goto b
i:
	*(*uint32)(unsafe.Add(c, uint32(l0))) = uint32(d)
	goto b
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, e, p, f, q, h, i, j, d, r, s, t, u, g int32
	var k, l, v int32
	var w int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	c = l2 + base.B2i32(o == 45)*12
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != q {
		g = f
		k = e
		goto c
	}
	h = f
d:
	i = h + 200
	j = i * 12
	m.StepsLeft = b - 1
	d = Fn9572(m, e, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, d+t*12, int32(0), int32(2400))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = u
	k = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g + 1
	l = k + g*12
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = p
	goto d
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn3421(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, o, a, j, k, l, h, e, p, q, f, g, r, s, n, t int32
	var i int32
	d = 0
	o = m.G0
	a = o - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(a))) = uint16(d)
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = j
	l = j
	h = d
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if k == e {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = 0
	m.StepsLeft = c - 1
	g = Fn3492(m, l0, p, q, l1, f, l2, l3, f, a, a+2, a+12, a+8, a+4, f, f)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	switch g + 1 {
	case 0:
		i = g
		goto a
	case 1:
		n = h
		goto e
	default:
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if s&32 == 0 {
		i = g
		goto a
	}
	n = g
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = t
	l = e
	h = n
	goto b
f:
	m.G0 = a + 16
	m.StepsLeft = c
	return i
a:
	goto f
c:
	i = h
	goto a
d:
	m.StepsLeft = c
	return 0
}
func Fn3512(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, p, h, c, q, i, j, k, r, l, d, s, t, n, u int32
	var v, w, x, e, y, z, o, A int32
	var B, C int64
	f = 37
	m.StepsLeft = a - 1
	g = Fn26275(m, l0, f)
	b = m.M
	a = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p == f {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn9547(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+29)) = uint8(i)
	B = *(*int64)(unsafe.Add(b, _consts[25]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(b, _consts[26]))
	*(*int64)(unsafe.Add(b, uint32(c)+21)) = C
	j = -1
	m.StepsLeft = a - 1
	k = Fn2381(m, c, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		e = j
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	d = Fn2386(m, 0, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	n = 0
	u = *(*int32)(unsafe.Add(b, _consts[27]))
	m.StepsLeft = a - 1
	v = Fn2377(m, l, l0, t, n, n, d, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2387(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = base.B2i32(0 < v)
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	o = z - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return e
d:
	h = g
	goto e
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e, j, k, l, h, n, i int32
	a = l2
	if uint32(a) <= 128 {
		goto a
	}
	i = 0
b:
	m.StepsLeft = c
	return i
a:
	if l1|base.B2i32(2 < uint32(a)) == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+1))) = uint8(a)
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(l)
	h = l0 + 2
	if a != 0 {
		goto e
	}
f:
	if a&1 == 0 {
		goto g
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(h+a))) = uint8(n)
	m.StepsLeft = c
	return a + 3
h:
	i = a << 1
	goto b
c:
	d = l0
	f = a
	g = l3
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 0 {
		goto h
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(j)
	d = d + 2
	f = f - e
	g = g + e
	goto i
d:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(k)
	m.StepsLeft = c
	return 2
e:
	base.MemoryCopy(m, h, l3, a)
	goto f
g:
	m.StepsLeft = c
	return a + 2
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, f, i, j, k int32
	m.StepsLeft = b - 1
	d = Fn9583(m, 36)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2409
	*(*int32)(unsafe.Add(a, uint32(d))) = 2410
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2411
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2412
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2413
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2414
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2415
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn9583(m, 24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	if l1 != 0 {
		goto g
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	m.StepsLeft = b - 1
	f = Fn9583(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	goto b
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, g, h, i, b, c, d, j, e, k float64
	l = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(base.F64_mul(d, j), base.F64_mul(e, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_mul(b, j), base.F64_mul(c, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_mul(h, d), base.F64_mul(i, e))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_mul(h, b), base.F64_mul(i, c))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(n, base.F64_add(base.F64_mul(d, f), base.F64_mul(e, g)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(l, base.F64_add(base.F64_mul(b, f), base.F64_mul(c, g)))
	return 1
}
func Fn3865(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, a, h, c, i, f, j, k, d, l, n, g, o float32
	var p, q, r int32
	b = *(*float32)(unsafe.Add(e, uint32(l0)+4))
	a = *(*float32)(unsafe.Add(e, uint32(l0)+8))
	if base.F32_lt(a, b) != 0 {
		h = b
	} else {
		h = a
	}
	c = *(*float32)(unsafe.Add(e, uint32(l0)))
	if base.F32_lt(a, c) != 0 {
		i = c
	} else {
		i = a
	}
	p = base.F32_gt(b, c)
	if p != 0 {
		f = h
	} else {
		f = i
	}
	if base.F32_gt(a, c) != 0 {
		j = c
	} else {
		j = a
	}
	if base.F32_gt(a, b) != 0 {
		k = b
	} else {
		k = a
	}
	if p != 0 {
		d = j
	} else {
		d = k
	}
	if base.F32_ne(f, d) != 0 {
		q = base.F32_eq(b, d)
		if q != 0 {
			l = float32(5)
		} else {
			l = float32(1)
		}
		r = base.F32_eq(c, d)
		if r != 0 {
			n = float32(3)
		} else {
			n = l
		}
		if r != 0 {
			g = base.F32_sub(b, a)
		} else {
			if q != 0 {
				g = base.F32_sub(a, c)
			} else {
				g = base.F32_sub(c, b)
			}
		}
		o = base.F32_sub(n, base.F32_div(g, base.F32_sub(f, d)))
	} else {
		o = float32(-1)
	}
	*(*float32)(unsafe.Add(e, uint32(l1)+4)) = d
	*(*float32)(unsafe.Add(e, uint32(l1))) = o
	*(*float32)(unsafe.Add(e, uint32(l1)+8)) = base.F32_sub(float32(1), f)
	return l1
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
	var b, l, f, c, d, g, a, e, h, i, n, o, j, p, q, k int32
	b = int32(uint32(l1)>>24) & 127
	if b == 0 {
		k = l1
		goto a
	}
	if b == 127 {
		goto b
	}
	l = 127
	f = int32(uint32(l0)>>24) & l
	if f == l {
		k = l1
		goto a
	}
	c = 127
	d = base.I32_div_u_s((f^c)*b, c)
	g = 16
	a = 255
	e = b ^ c
	h = 65535
	i = d + e
	n = base.I32_div_u_s((d*(int32(uint32(l0)>>(uint(g)%32))&a)+e*(int32(uint32(l1)>>(uint(g)%32))&a))&h, i)
	o = base.I32_div_u_s(b*f, c)
	j = 8
	p = base.I32_div_u_s((int32(uint32(l0)>>(uint(j)%32))&a*d+e*(int32(uint32(l1)>>(uint(j)%32))&a))&h, i)
	q = base.I32_div_u_s((l0&a*d+e*(l1&a))&h, i)
	k = n<<(uint(g)%32) + o<<24 + p<<(uint(j)%32) + q
a:
	return k
b:
	return l0
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, g, j, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(h) < uint64(e) {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	} else {
	}
	d = 128 - f
	if uint32(l2) < uint32(d) {
		g = 0
		j = f
	} else {
		i = l0 + 80
		if d != 0 {
			base.MemoryCopy(m, f+i, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4011(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+127) {
				break
			}
			m.StepsLeft = a - 1
			Fn4011(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c + 128
			continue
			break
		}
		g = c
		j = 0
	}
	k = l2 - g
	if k != 0 {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, o, g, h, d, i, p int32
	var j, k, l, n int64
	if l1 != 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn11430(m, l1, 8801889, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 10 {
		goto c
	}
	g = c
	h = e
d:
	if h == 4 {
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	Fn9110(m, i, 8192, 8996252, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = o
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn4145(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != b)
	c = l3 + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(c) >> 3)
	return
}
func Fn4259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, h, i, d, n, f, j, o, p, q, k, r, g int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	m.StepsLeft = b - 1
	Fn23287(m, e, e, c+12, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(h != 15)&base.B2i32(h != -124) != 0 {
		g = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn9571(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	j = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23287(m, j, o, f, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+r))) = uint8(k)
	g = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = f
	goto a
}
func Fn4285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, d, g, s, h, t int32
	var u, i, v, w, x int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4263(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn9649(m, l, f, 8882249, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 16
	m.StepsLeft = b - 1
	Fn4263(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn25622(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, _consts[29])) = t
	m.StepsLeft = b - 1
	Fn4271(m, g, 8769851)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn12108(m, i, 8769851, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4301(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, c, p, q, h, e, r, s, t, i, u, f, j int32
	var v, k, w, g int32
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if l == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11862(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = m.G0
	h = 16
	e = q - h
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn4258(m, c+h, r, e+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 0 < i {
		goto e
	}
	f = s
f:
	m.G0 = e + 16
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j&64 != 0 {
		g = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		g = f
		goto b
	}
	if j&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = f
b:
	m.StepsLeft = a
	return g
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if n&64 != 0 {
		g = d
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = o + 1
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn4297(m, i, 8962952)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return f
}
func Fn4319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, g, q, e, h, r, s, t, c, u, v, i, j, k int32
	var w, f, l, x, d, y int32
	var z int64
	m.StepsLeft = b - 1
	Fn4263(m, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4263(m, g-16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto c
	}
	if i&255 == 10 {
		goto f
	}
	f = c
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	d = f
c:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8539184, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if w == 0 {
		d = k
		goto c
	}
	f = k
	goto g
}
func Fn4476(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, f, n, o, p, q, d, e, r, g, s, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4263(m, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	f = Fn25391(m, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[29])) = o
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < p {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn26283(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn9571(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(s)
	h = 262
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
c:
	m.StepsLeft = a - 1
	Fn4265(m, 0, 8603413)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 2
	goto f
d:
	base.MemoryCopy(m, g, f, d)
	goto e
}
func Fn4577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, c, p, q, e, f, r, s, t, u, g, v int32
	var h, w, x, y, i, z, j, A int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+252))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11815(m, c, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if e != 0 {
		goto c
	}
d:
	g = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(c-g))) = v
	h = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if h != 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8549407, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	f = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	s = Fn9581(m, e, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-20))) = s
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = u
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	w = Fn22419(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-24))) = w
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y <= 0 {
		goto b
	}
	i = 0
	m.StepsLeft = b - 1
	Fn12108(m, i, 8549374, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, p, d, q, r, g, s, t, e, c, u, v int32
	var w, x, y, h, z, i, j, A, B, C int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != 10 {
		d = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4992(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4991(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	m.StepsLeft = b
	return base.B2i32(p != 0)
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+51)))
	if r != 1 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4968(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto c
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 1 {
		goto d
	}
	i = c - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	m.StepsLeft = b
	return 1
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if v != 28 {
		goto f
	}
	h = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h - 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 3226
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	w = Fn4968(m, l0, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = y
	goto g
}
func Fn5049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, g, f, l, c, n, o, p, h, q, r, s, i, t, u int32
	var v, w, x, d, y, z, A, B, C, j int32
	_, _ = t, B
	e = 0
	k = m.G0
	g = 16
	f = k - g
	m.G0 = f
	l = m.G0
	c = l - g
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	n = Fn5048(m, l1, 3275, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn5521(m, p+1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	r = Fn5048(m, l1, 3276, c+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(i+v))) = uint8(w)
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = x
b:
	m.G0 = c + 16
	if d != 0 {
		goto d
	}
	j = e
e:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	t = Fn5524(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto b
d:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(f))) = l2
	m.StepsLeft = a - 1
	z = Fn4924(m, y, 21816304, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5524(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = z
	goto e
}
func Fn5318(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, o, p, q, r, s, t, u, f, d, g, h, i, j, k int32
	var v int32
	var l, n int64
	e = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 3645
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn4900(m, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn4882(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn4882(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto l
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3739
	v = 256
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = n
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto m
}
func Fn5492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, k, l, n, o, p, q, r, d, g, s, h, t int32
	var u, v, w, x, y, z, A, B, e int32
	i = m.G0
	c = i - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch f - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto b
	case 3:
		goto i
	case 4:
		goto c
	default:
	}
	if f == 101 {
		goto c
	}
	if f != 138 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5496(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z == 0 {
		goto k
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = 3
	e = 1
	goto d
e:
	e = 1
	goto d
b:
	m.StepsLeft = b - 1
	Fn5445(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = b - 1
	w = Fn5486(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto d
h:
	base.MemoryCopy(m, c, l1, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + r
	if uint32(q) <= uint32(g) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = s - 9
	if base.B2i32(23 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&8388627 == 0) != 0 {
		goto f
	}
	d = d + 1
	goto m
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	n = Fn5456(m, l0, l1, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	goto j
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != v {
		goto b
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + d
	goto n
f:
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto l
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, c, h, i, o, p, e, q, r, d, s, j int32
	f = 0
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l3+l2-1))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	l = *(*int32)(unsafe.Add(b, _consts[31]))
	n = base.I32_rem_u_s(k*(g*g)+l3, l)
	c = n<<4 + 22141968
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == 0 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l3 == i {
		goto c
	}
	if uint32(l3) < uint32(i) {
		e = f
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = p<<4 + 22141952
	goto b
e:
	if e != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	d = Fn5060(m, l0, r, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = a
	return j
a:
	goto e
c:
	m.StepsLeft = a - 1
	o = Fn26270(m, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(o == 0) == 0 {
		goto d
	}
	e = c
	goto a
f:
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a
	return q
g:
	m.StepsLeft = a
	return 0
h:
	if l1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = l1
k:
	j = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = d
	goto k
}
func Fn5534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, e, g, h, i, j, k, l, o, p, q, n, r, s int32
	var t, u, v int32
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	f = base.I32_extend8_s(d)
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b
	case 9, 10, 11, 12, 13:
		goto c
	default:
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
	if d == 39 {
		goto d
	}
b:
	e = 0
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g & 255
	i = h - 9
	if int32(1)<<(uint(i)%32)&8388639 != 0 {
		goto h
	}
	j = 0
i:
	k = 0
	if j|base.B2i32(h == k) == k {
		goto j
	}
	m.StepsLeft = a - 1
	p = Fn5547(m, l0, b, e, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
c:
	b = b + 1
	goto e
f:
	m.StepsLeft = a - 1
	u = Fn9580(m, 9104265)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	n = b + 1
	m.StepsLeft = a - 1
	r = Fn26283(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn5547(m, l0, n, r, f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
h:
	j = base.B2i32(uint32(i) <= 23)
	goto i
j:
	l = 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b+e+l))))
	e = e + l
	g = o
	goto g
a:
	m.StepsLeft = a
	return 0
}
func Fn5538(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, q, c, e, r, n, s, t, f, o, u, g, d, v, h, i int32
	var w, j, k, p, x int32
	l = 0
	q = *(*int32)(unsafe.Add(b, _consts[33]))
	if q == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[34]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn9574(m, c, 4, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = c << 2
	if n == 0 {
		j = c
		k = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[33]))
	base.MemoryCopy(m, e, s, n)
	j = c
	k = e
c:
	p = *(*int32)(unsafe.Add(b, _consts[35]))
	if p != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(b, _consts[36])) = j
	*(*int32)(unsafe.Add(b, _consts[35])) = k
	m.StepsLeft = a
	return
b:
	t = *(*int32)(unsafe.Add(b, _consts[37]))
	f = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	o = Fn9574(m, f, 4, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		j = f
		k = o
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d+t)))
	h = 58500080
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(o+d))) = i
	g = g - 1
	d = d + 4
	goto f
a:
	m.StepsLeft = a
	return
h:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	if w != v {
		h = h + 4
		goto g
	}
	goto i
e:
	m.StepsLeft = a - 1
	Fn9523(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, v, c, d, f, o, h, p, q, w, x, r, s, t, i int32
	var u, g, e, j, y, k, z int32
	l = l3 & 255
	m.StepsLeft = a - 1
	n = Fn9571(m, l2+2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	c = n
	d = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		goto b
	}
	f = l1 + d
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == l {
		goto b
	}
	if o != 92 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	p = 0
	if base.B2i32(h != 92)&base.B2i32(base.B2i32(h == l)&base.B2i32(l3 != p) == p) != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(h)
	c = c + 1
	d = d + 2
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(z)
	m.StepsLeft = a
	return n
b:
	goto g
c:
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 0 {
		goto h
	}
	r = 2
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s&r != 0 {
		i = r
		goto e
	}
	t = 4
	if s&t != 0 {
		i = t
		goto e
	}
d:
	i = 1
e:
	u = i
i:
	g = c
	e = d
	j = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(j == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		c = g
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(y)
	k = 1
	g = g + k
	e = e + k
	j = j - k
	goto j
h:
	if f == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q+w))))
	u = x
	goto i
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, K, s, t, u, v, w, L, N, x, y, O, z, A, f, e int32
	var d, P, Q, R, S, j, B, C, T, h, k, l, U, D, E, V int32
	var F, G, g, c, n, W, o, p, H, I, X, i, q, r, Y int32
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(K) < 4 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = 16711935
	w = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
	if w == -131072 {
		goto f
	}
	if w != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L - 4
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	x = l2 + l3<<2
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = O & -4
	A = y + z
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = y + f
	d = l2 + f
	if base.B2i32(uint32(A) <= uint32(e))|base.B2i32(uint32(x) <= uint32(d)) == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != z {
		h = e
		k = d
		l = j
		goto c
	}
	B = 0
	if base.B2i32(j&3 == B)|base.B2i32(uint32(x) <= uint32(d)) == B {
		goto i
	}
	h = A
	k = d
	l = j
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U - h + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return (k - l2) >> 2
a:
	D = l2 + l3<<2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = V & -4
	G = E + F
	g = E
	c = l2
	n = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(D) <= uint32(c))|base.B2i32(uint32(G) <= uint32(g)) == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		i = g
		q = c
		r = p
		goto d
	}
	H = 0
	if base.B2i32(p&3 == H)|base.B2i32(uint32(D) <= uint32(c)) == H {
		goto l
	}
	i = G
	q = c
	r = p
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - i + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return (q - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N - 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(d))) = P | (Q<<16 | R<<24 | S<<8)
	f = f + 4
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = C + T
	k = d + 4
	l = C
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	o = 4
	g = g + o
	c = c + o
	n = n - o
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = I + X
	q = c + 4
	r = I
	goto d
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, r, n, o, c, b, f, s, g, h, p, q, t, e, i int32
	var j, u int32
	k = l2 + l3<<2
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = r & -4
	o = l + n
	c = l
	b = l2
	f = n
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(uint32(k) <= uint32(b))|base.B2i32(uint32(o) <= uint32(c)) == 0 {
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			g = 4
			c = c + g
			b = b + g
			f = f - g
			continue
		}
		break
		break
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		e = c
		i = b
		j = h
	} else {
		p = 0
		if base.B2i32(h&3 == p)|base.B2i32(uint32(k) <= uint32(b)) == p {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			q = *(*int32)(unsafe.Add(a, uint32(l1)))
			t = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = q + t
			i = b + 4
			j = q
		} else {
			e = o
			i = b
			j = h
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - e + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = d
	return (i - l2) >> 2
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, q, n, f, c, b, g, r, o, h, p, s, e, i, j int32
	var t int32
	k = l2 + l3<<2
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = q & -2
	f = l + n
	c = l
	b = l2
	g = n
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(uint32(k) <= uint32(b))|base.B2i32(uint32(f) <= uint32(c)) == 0 {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			o = 2
			c = c + o
			b = b + 4
			g = g - o
			continue
		}
		break
		break
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		e = c
		i = b
		j = h
	} else {
		p = 0
		if base.B2i32(h&1 == p)|base.B2i32(uint32(k) <= uint32(b)) == p {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			s = *(*int32)(unsafe.Add(a, uint32(l1)))
			e = f + 1
			i = b + 4
			j = s
		} else {
			e = f
			i = b
			j = h
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t - e + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = d
	return (i - l2) >> 2
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, U, r, s, t, u, v, V, W, w, x, X, y, z, g, e int32
	var c, A, Y, Z, B, aa, ab, C, D, E, k, F, G, ac, i, l int32
	var n, ad, H, I, ae, J, K, h, f, d, L, af, ag, N, ah, ai int32
	var O, P, Q, o, R, S, aj, j, p, q, ak int32
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch T - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(U) < 4 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = 16711935
	v = base.I32_rotr(t&u, int32(8)) | base.I32_rotr(t, int32(24))&u
	if v == -131072 {
		goto f
	}
	if v != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V - 4
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	w = l2 + l3<<2
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = X & -4
	z = x + y
	g = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = x + g
	c = l2 + g
	if base.B2i32(uint32(z) <= uint32(e))|base.B2i32(uint32(w) <= uint32(c)) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != y {
		i = e
		l = c
		n = k
		goto c
	}
	F = 0
	if base.B2i32(k&3 == F)|base.B2i32(uint32(w) <= uint32(c)) == F {
		goto i
	}
	i = z
	l = c
	n = k
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad - i + n
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return (l - l2) >> 2
a:
	H = l2 + l3<<2
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = ae & -4
	K = I + J
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + h
	d = l2 + h
	if base.B2i32(uint32(K) <= uint32(f))|base.B2i32(uint32(H) <= uint32(d)) == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != J {
		j = f
		p = d
		q = o
		goto d
	}
	R = 0
	if base.B2i32(o&3 == R)|base.B2i32(uint32(H) <= uint32(d)) == R {
		goto l
	}
	j = K
	p = d
	q = o
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak - j + q
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return (p - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W - 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto a
h:
	A = -1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = Y<<16 | Z<<24
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	C = B | (aa | ab<<8)
	if 4294965248 <= uint32(C-57344) {
		goto m
	}
	D = C
n:
	if 1114112 <= uint32(B) {
		goto o
	}
	E = D
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	g = g + 4
	goto g
m:
	D = A
	goto n
o:
	E = A
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = G + ac
	l = c + 4
	n = G
	goto c
k:
	L = -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	N = af<<24 | ag<<16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	O = N | (ah | ai<<8)
	if 4294965248 <= uint32(O-57344) {
		goto q
	}
	P = O
r:
	if 1114112 <= uint32(N) {
		goto s
	}
	Q = P
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	h = h + 4
	goto j
q:
	P = L
	goto r
s:
	Q = L
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = S + aj
	p = d + 4
	q = S
	goto d
}
func Fn5939(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, l, c, t, u, v, w, x, y, z, n, A, B int32
	var C, D, E, F, G, H, f, o, g, h, i, e, p, j, k, I int32
	_ = A
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn5938(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8994400
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	p = 1
	if e == i {
		g = g + p
		h = h + p
		goto i
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8769587, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn10176(m, z, n, 8591338, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	H = G & 239
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn5927(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5940(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, l, c, t, u, v, w, x, y, z, n, A, B int32
	var C, D, E, F, G, H, f, o, g, h, i, e, p, j, k, I int32
	_ = A
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn5938(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8994400
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	p = 1
	if e == i {
		g = g + p
		h = h + p
		goto i
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8769587, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn10176(m, z, n, 8591338, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	H = G & 239
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn5927(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, n, i, f, o, p, g, q, r, c, j, e, s, t, u int32
	var k, v, d int32
	if l1 == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn11862(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		c = g
		j = g
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	h = 0
	m.StepsLeft = a - 1
	Fn12108(m, h, 8458794, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	e = Fn6005(m, l0, j, l2, 0, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if t&64 != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = e
	goto a
f:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 0
	j = r
	goto c
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f < 0 {
		d = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if o <= f {
		d = l3
		goto a
	}
	m.StepsLeft = a - 1
	Fn5972(m, i, l3, f, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return l3
}
func Fn6261(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, o, d, p, q, r, s, t, u, v, g, w, x, y, z int32
	var A, B, h, i, C, D, E, F, G, H, I, J, j, K, k, L int32
	var N, l, n, O, e int32
	b = l0
	f = l1
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f&1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if o == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	d = Fn6259(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	if d != b {
		b = d
		f = 1
		goto d
	}
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if q&1 != 0 {
		goto e
	}
	g = b + 72
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	switch w {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k|base.B2i32(L == 2) != 0 {
		e = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = 0
	m.StepsLeft = c - 1
	n = Fn9465(m, N, 8825792, 16, l, l)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	e = n
c:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if F&1 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[41]))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(I)+232))
	j = H + J*12 + 4
j:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c
	return K
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if x&1 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+232))
	h = z + B*12
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		e = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	D = Fn6263(m, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return D
e:
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = *(*int32)(unsafe.Add(a, uint32(s)+232))
	u = *(*int32)(unsafe.Add(a, uint32(r+t*12)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = u + v<<3
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = y + 180
	goto l
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = G + 184
	goto j
}
func Fn6299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, T, e, t, U, V, W, u, X, v, Y, w, x, j, Z, aa int32
	var f, ab, o, ac, y, z, ad, A, g, k, p, B, C, D, E, q int32
	var F, G, H, ae, r, af, ag, I, ah, J, ai, K, L, l, aj, ak int32
	var h, al, N, s, am, an, O, ao, P, ap, Q, R, n, aq, ar, i int32
	var as, S, d int32
	c = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if T != 626 {
		d = c
		goto a
	}
	e = c
	t = l0 + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto k
	}
	r = 624
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&4 != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = J + (ai|r)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto b
	}
	l = L + J
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == aj {
		goto n
	}
o:
	K = l + 12
	goto m
a:
	m.StepsLeft = b
	return d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if U&4 != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = v + (Y|e)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto c
	}
	j = x + v
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == Z {
		goto r
	}
s:
	w = j + 12
	goto q
t:
	if f == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab != 6 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac != 8 {
		d = c
		goto a
	}
	y = 1
	z = t + 4
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	A = int32(uint32(ad) >> (uint(y) % 32))
	g = 0
	k = o + 17
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == A {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	B = p & 223
	C = B - 65 ^ (B - 71)
	D = 31
	if int32(uint32(C)>>(uint(D)%32))|(p^48-10)>>(uint(D)%32) == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = E & 223
	F = q - 65 ^ (q - 71)
	G = 31
	if int32(uint32(F)>>(uint(G)%32))|(E^48-10)>>(uint(G)%32) == 0 {
		goto d
	}
	H = 31
	ae = q + F>>(uint(H)%32)&217 - 16 | (C>>(uint(H)%32)&9+p)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(ae)
	g = g + 1
	k = k + 2
	goto u
e:
	goto t
c:
	f = 0
	goto e
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(e) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = W + e<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if X != 0 {
		f = u
		goto e
	}
	goto c
r:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aa == 0 {
		f = j
		goto e
	}
	goto s
v:
	if uint32(A) <= uint32(g) {
		e = e + y
		t = z
		goto j
	}
	d = c
	goto a
d:
	goto v
w:
	if h == 0 {
		d = c
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if al != 4 {
		d = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if 624 < uint32(N) {
		d = c
		goto a
	}
	s = 625
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am&4 != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = P + (ap|s)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto f
	}
	n = R + P
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if s == aq {
		goto z
	}
i:
	Q = n + 12
	goto y
g:
	goto w
b:
	h = 0
	goto g
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ag) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))))
	if ah != 0 {
		h = I + 9984
		goto g
	}
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ak == 0 {
		h = l
		goto g
	}
	goto o
A:
	if i == 0 {
		d = c
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 4 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	d = base.B2i32(uint32(S) < 2)
	goto a
h:
	goto A
f:
	i = 0
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(an) <= uint32(s) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))))
	if ao != 0 {
		i = O + 10000
		goto h
	}
	goto f
z:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar == 0 {
		i = n
		goto h
	}
	goto i
	goto i
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var p, g, a, c, e, h, i, j, k, f, l, n, o, q int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	g = int32(uint32(p) >> 1)
	a = 0
	c = l0 + 17
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == g {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c-1))))
		h = e & 223
		i = h - 65 ^ (h - 71)
		j = 31
		if int32(uint32(i)>>(uint(j)%32))|(e^48-10)>>(uint(j)%32) == 0 {
			break
		}
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		f = k & 223
		l = f - 65 ^ (f - 71)
		n = 31
		if int32(uint32(l)>>(uint(n)%32))|(k^48-10)>>(uint(n)%32) == 0 {
			break
		}
		o = 31
		q = f + l>>(uint(o)%32)&217 - 16 | (i>>(uint(o)%32)&9+e)<<4
		*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(q)
		a = a + 1
		c = c + 2
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(a))
}
func Fn6382(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, s, f, t, u, g, v, h, w int32
	var x, i, j, k, l, y int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if q == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+12, c+8, c+4, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto e
	}
	l = j
f:
	m.StepsLeft = b - 1
	Fn6371(m, l, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	if r == s {
		goto a
	}
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k == 0 {
		goto a
	}
	l = k
	goto f
}
func Fn6627(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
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
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if n == o {
		goto g
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, i, e, c)
	goto f
}
func Fn6768(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, j, f, k, l, n, o, p, g, q, r, s, h, e int32
	var t, u int32
	var v, w int64
	i = m.G0
	b = i - 592
	m.G0 = b
	d = b + 32
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	j = Fn26141(m, v, d)
	a = m.M
	c = m.StepsLeft
	if j < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 57621558
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	f = d
b:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(w, int64(32))
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1900
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = 2
	q = *(*int32)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r<<(uint(g)%32))+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = b + 80
	m.StepsLeft = c - 1
	e = Fn9299(m, h, 512, 8851331, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+e))) = uint8(u)
g:
	m.G0 = b + 592
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 61
	f = 0
	goto b
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	goto g
d:
	m.StepsLeft = c
	return
e:
	base.MemoryCopy(m, l0, h, e)
	goto f
}
func Fn6810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, e, A, B, C, l, n, D, o, i, E, F, G, H, p int32
	var f, I, q, J, r, s, K, t, j, L, N, O, P, u, g, Q int32
	var R, v, w, S, x, k, T, U, V, W, y, h, X, d int32
	z = m.G0
	c = z - 48
	m.G0 = c
	e = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch A {
	case 0, 2:
		d = e
		goto a
	default:
	case 3:
		goto i
	case 4:
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	if R != 0 {
		d = e
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v == 10 {
		goto l
	}
	x = l0
	k = v
m:
	switch k {
	case 0:
		y = 8631063
		goto f
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn9606(m, k)
	a = m.M
	b = m.StepsLeft
	h = W
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn12110(m, 8790952, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	d = e
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
i:
	d = 0
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch B + 1 {
	case 0:
		goto q
	case 1:
	default:
		goto k
	}
	q = 0
	J = *(*int32)(unsafe.Add(a, _consts[44]))
	if J != 0 {
		d = q
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r == 10 {
		goto r
	}
	t = l0
	j = r
s:
	switch j {
	case 0:
		u = 8631063
		goto g
	default:
	case 2:
		goto t
	case 3:
		goto u
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	P = Fn9606(m, j)
	a = m.M
	b = m.StepsLeft
	g = P
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn9110(m, 0, 8192, 8790952, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = q
	goto a
q:
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	if C != 0 {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto w
	}
	o = l0
	i = l
x:
	switch i {
	case 0:
		p = 8631063
		goto h
	default:
	case 2:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	H = Fn9606(m, i)
	a = m.M
	b = m.StepsLeft
	f = H
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn9110(m, 0, 8192, 8790952, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = e
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	i = D
	goto x
h:
	f = p
	goto e
z:
	p = 8679681
	goto h
y:
	f = 8694079
	goto e
A:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = G + 16
	goto e
c:
	m.StepsLeft = b
	return 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	j = K
	goto s
g:
	g = u
	goto d
u:
	u = 8679681
	goto g
t:
	g = 8694079
	goto d
v:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = O + 16
	goto d
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	k = S
	goto m
f:
	h = y
	goto b
o:
	y = 8679681
	goto f
n:
	h = 8694079
	goto b
p:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = V + 16
	goto b
}
func Fn6831(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, d, e, f, p, g, h, q, i, r, j, s int32
	var t, u, v int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	m.StepsLeft = c - 1
	n = Fn9648(m, l, 8486017, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if e == 0 {
		goto c
	}
	g = d - 60
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	j = h
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	u = Fn13192(m, j, s, t)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn12108(m, f, 8769615, f)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	i = Fn13195(m, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7095(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, d, j, k, l, n, f, o, g, p, q, r, h, s int32
	var t, u, v, w, x int32
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	m.StepsLeft = b - 1
	k = Fn9648(m, j, 9004868, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if n == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = b - 1
	p = Fn7085(m, d-4168, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-4096)))
	h = 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn8145(m, r+h, s+h, t, u, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26324(m, 9024060)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7341(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, c, k, f, l, n, o, p, q, r, s, e, t int32
	var g, u int32
	_ = r
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if k == -1 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-39))))
	if n&1 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
a:
	m.G0 = d + 16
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
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8792987, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	r = Fn10176(m, q, 0, 9007946, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, g, q, r, s, h, t, e, i, j, k, u, f int32
	var l, v, d, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if p == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn7294(m, c-120, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = c - 80
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8792987, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	e = c - 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		d = e
		goto b
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = f
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	f = k
	goto g
}
func Fn7372(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, l, n, o, p, q int32
	var e int64
	f = m.G0
	a = f - 112
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[49]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	i = Fn9648(m, g, 9052532, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	n = Fn7366(m, l, 5132, a+24)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn9647(m, d)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	q = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
b:
	m.G0 = a + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn9647(m, d)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7378(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn7259(m, l0-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11811(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = -32
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == -8 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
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
b:
	e = e + 4
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn26296(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn7427(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[44]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+20))
	i = 0
	m.StepsLeft = a - 1
	Fn10206(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11377(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn11805(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn7428(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[44]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+16))
	i = 0
	m.StepsLeft = a - 1
	Fn10206(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11377(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn11805(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn7652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, g, k, h, l, n, e, o, p, q, r, s, c, t int32
	var i, u, v, w int32
	var x, y, z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	if f == 0 {
		goto c
	}
	e = f
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	r = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	i = Fn11482(m, e, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(i != 0)
c:
	m.StepsLeft = b - 1
	g = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = g
	h = 0
	m.StepsLeft = b - 1
	Fn11433(m, g, h, 5355, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[50]))
		e = n
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	p = Fn9521(m, 28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto f
g:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn7729(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, u, g, v, e, w, h, i, x, y, c, j, k, z, l int32
	var n, o, p, q, r, A, s, B, C, t, D int32
	d = 0
	f = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != f {
		goto b
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 6 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	c = y
d:
	j = 16
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn26283(m, c+j)
	b = m.M
	a = m.StepsLeft
	if k == z {
		goto e
	}
	l = 1
	n = j
f:
	o = 9
	p = e
	q = l
	r = n
g:
	m.StepsLeft = a - 1
	Fn9611(m, o, q, 0, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	D = *(*int32)(unsafe.Add(b, _consts[19]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
b:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = f
		p = d
		q = d
		r = d
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = 1
	m.StepsLeft = a - 1
	i = Fn9628(m, e, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto d
	}
	l = h
	n = 16
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn7725(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	C = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if C&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
i:
	t = 6
	goto j
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, d, o, p, q int32
	e = l1 & 3
	if e == 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12034(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[51])))
	m.StepsLeft = a - 1
	k = Fn9434(m, l0, 6, j|l1&4, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 3
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9618(m, l2, 8882418, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn9721(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
f:
	if l3 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[7]))
	if n != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12034(m, d+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 2
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn9721(m, d, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7750(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, D, q int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9402(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn9442(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9405(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[52]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[53]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8748640, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn7751(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, e, t, f, g, u, v, c, w, x, y, z, h, i, j int32
	var k, l, n, o, A, p, B, q, C, D, E, r int32
	d = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != d {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9402(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	C = Fn9444(m, p, q, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9405(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == -1 {
		goto k
	}
	r = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, _consts[52]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[53]))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8748640, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	r = 2
	goto l
}
func Fn7758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B, C int32
	d = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != d {
		goto c
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9402(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn9449(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9405(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, _consts[52]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[53]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8748640, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
}
func Fn7911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, g, f, i int32
	h = *(*int32)(unsafe.Add(e, uint32(l1)))
	b = h + l0 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if uint32(b) < uint32(l0) {
		goto e
	}
	switch c - 9 {
	case 0:
		goto a
	case 1, 4:
		goto f
	case 2, 3:
		goto g
	default:
	}
	if c == 32 {
		goto a
	}
g:
	f = b + 1
b:
	i = 0
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(i)
	*(*int32)(unsafe.Add(e, uint32(l1))) = f - l0
	m.StepsLeft = a
	return base.B2i32(c == 32) | base.B2i32(c == 9)
a:
	d = b - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	if base.B2i32(g != 32)&base.B2i32(g != 9) != 0 {
		goto c
	}
	d = d - 1
	goto h
e:
	if base.B2i32(c == 9)|base.B2i32(c == 32) != 0 {
		goto a
	}
	f = b + 1
	goto b
f:
	b = b - 1
	goto d
i:
	f = d + 1
	goto b
c:
	goto i
}
func Fn8194(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, t, l, u, c, v, n, o, w, p, d, q, x, y, f int32
	var g, h, i, z, r, A, j, B, C, s int32
	e = 0
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		d = p
		goto c
	}
	r = 0
f:
	A = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	j = m.T0[A].(func(*base.Module, int32) int32)(m, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9611(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn9610(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = k
		g = e
		h = e
		i = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn26283(m, d+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = d
		goto f
	}
	f = 9
	g = c
	h = 1
	i = q
	goto b
e:
	n = 1
	m.StepsLeft = a - 1
	o = Fn9628(m, c, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	f = 9
	g = c
	h = n
	i = 16
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	C = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if C&64 != 0 {
		goto h
	}
	s = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
h:
	s = 6
	goto i
}
func Fn8196(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9402(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn9434(m, p, 6, 0, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn9405(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9610(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[52]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[53]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8748640, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn8245(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, o, H, d, I, J, p, q, K, e, f, L, N, r, s int32
	var O, t, u, v, w, x, y, P, g, h, Q, z, i, j, k, A int32
	var B, C, l, D, n, E, F int32
	c = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = a - 1
	q = Fn9628(m, d, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		t = d
		u = p
		goto f
	}
	e = q
g:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn9628(m, f, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto b
	}
	t = f
	u = r
f:
	v = t
	w = 4
	x = u
	y = 9
i:
	m.StepsLeft = a - 1
	Fn9611(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(h) <= uint32(Q) {
		goto j
	}
	F = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = F
	m.StepsLeft = a
	return
d:
	o = 2
	m.StepsLeft = a - 1
	Fn9610(m, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	e = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = N
	goto b
j:
	z = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = e + z
	k = g + z
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B == C {
		goto m
	}
	n = B - C
c:
	if n != 0 {
		goto n
	}
	E = 3
o:
	F = E
	goto k
m:
	l = 1
	D = A - l
	if D != 0 {
		j = j + l
		k = k + l
		A = D
		goto l
	}
	n = i
	goto c
n:
	E = 2
	goto o
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, h, v, c, w, x, i, j, y, d, e, z, A, k, l int32
	var B, n, o, p, q, r, s, C, f, t, D, E, F int32
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9628(m, c, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		n = c
		o = i
		goto e
	}
	d = j
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn9628(m, e, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto b
	}
	n = e
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = a - 1
	Fn9611(m, s, r, 0, p, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	t = 16
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	F = Fn8320(m, d+t, D, f+t, E, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = 0
		q = g
		r = g
		s = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	f = A
	goto b
}
func Fn8367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, p, C, q, i, D, E, r, s, F, t, u, v, w, G int32
	var e, x, d, H, y, z, I, c, f, g, h, j, k, J, K, L int32
	var N, O, P, l, n, A, Q int32
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto e
	}
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn9628(m, i, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto c
	}
	t = r
	u = 9
	v = i
	w = 4
g:
	m.StepsLeft = b - 1
	Fn9611(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn9571(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = e + z
	f = I
	g = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = d + z + g
	if f == 0 {
		goto i
	}
	j = f - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 43 {
		goto j
	}
	if base.B2i32(k != 37)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	L = Fn26164(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn26164(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn8369(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	l = c + 2
	n = f - 3
d:
	A = 1
	c = l + A
	f = n
	g = g + A
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn9610(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = 0
		t = q
		u = o
		v = 0
		w = q
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	e = E
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = b
	return
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto k
j:
	J = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(J)
	l = c
	n = j
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	l = c
	n = j
	goto d
}
func Fn8375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, k, C, l, h, D, E, n, o, F, p, q, r, s, G int32
	var e, t, d, H, u, v, I, c, f, g, i, w, x, J, K, L int32
	var N, O, y, z, A, P int32
	j = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != j {
		goto d
	}
	h = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn9628(m, h, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	p = n
	q = 9
	r = h
	s = 4
f:
	m.StepsLeft = a - 1
	Fn9611(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	d = Fn9571(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	v = 16
	I = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = e + v
	f = I
	g = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + v + g
	if f == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = f - 1
	if base.B2i32(w != 37)|base.B2i32(uint32(x) < 2) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	K = Fn26164(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn26164(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn8369(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(O)
	y = c + 2
	z = f - 3
i:
	A = 1
	c = y + A
	f = z
	g = g + A
	goto g
d:
	k = 1
	m.StepsLeft = a - 1
	Fn9610(m, k, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = 0
		p = l
		q = j
		r = 0
		s = l
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = E
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	m.StepsLeft = a
	return
h:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(P)
	goto j
b:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	y = c
	z = x
	goto i
}
func Fn8387(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, i, c, o, j, p, q, r, k, e, f, g, s, d, t int32
	var u, v, h int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[55]))
	if i != 0 {
		goto f
	}
	c = 75656816
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn11443(m, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = r * 24
	f = k
	g = k + 20
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn9677(m, l1, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto h
e:
	m.StepsLeft = a - 1
	Fn9609(m)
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
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 24013032
	goto c
f:
	c = i
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
	goto j
}
func Fn8394(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, e, n, o, f, p, q, r, g, s, h int32
	var t, u, v int32
	_ = q
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn8392(m, l0+48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn9546(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+23)) = uint8(e)
	n = *(*int32)(unsafe.Add(b, _consts[56]))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	o = *(*int32)(unsafe.Add(b, _consts[57]))
	*(*int32)(unsafe.Add(b, uint32(c)+19)) = o
	f = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn10208(m, p, c, d, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	h = s - 1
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn12033(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12033(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn8465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, g, l, f, n, h, o, e, c, d, p, i, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn8462(m, l0+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f <= 255 {
		goto e
	}
	h = f - 260
	if uint32(h) <= 151 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[59])))
	e = o
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, i, e, c)
	goto j
}
func Fn8502(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, h, r, d, s, i, j, t, u, k, l, e int32
	var v, w, n, o, x int32
	f = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != g {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	t = Fn9635(m, d, c+28, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	k = d
	l = 9
	e = j
h:
	m.StepsLeft = a - 1
	Fn9611(m, l, e, 0, e, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn8567(m, l0, l1, 4, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	o = 4
	goto b
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = w
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = g
		e = f
		goto h
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	o = 1
	goto b
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	n = i
	goto c
}
func Fn8542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, q, c, e, r, g, h, i, j, k, f, l, s int32
	var t int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	c = d + 32
	e = q << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 6
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = i
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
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
	m.StepsLeft = b - 1
	Fn11809(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	goto e
}
func Fn8570(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, f, g, h, i, j, q, r, s, e, t, u, v, c, w int32
	var x, y, z, A, d, B, C, k, D, l, E, F, n int32
	_ = q
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+172)))
	if o == 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if F != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = a
	return l0 + n
d:
	p = m.G0
	f = p - 96
	m.G0 = f
	g = 0
	h = l0 + 168
	if base.B2i32(l0 == g)|base.B2i32(h == g) == g {
		goto h
	}
i:
	m.G0 = f + 96
	s = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if s == 0 {
		goto c
	}
	e = l0 + 84
	m.StepsLeft = a - 1
	t = Fn8591(m, e, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	c = 0
	w = *(*int32)(unsafe.Add(b, _consts[60]))
	if w == c {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[61]))
	if x == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[62]))
	if y == 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[63]))
	if z == 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[64]))
	d = base.B2i32(A != 0)
a:
	if d == 1 {
		goto k
	}
	k = 10
l:
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8766(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = 0
	base.MemoryFill(m, e, l, int32(84))
	m.StepsLeft = a
	return l
h:
	i = f + 12
	base.MemoryCopy(m, i, l0, int32(84))
	j = 0
	m.StepsLeft = a - 1
	q = Fn8736(m, i, j, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return 0
c:
	E = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+172)) = uint8(E)
	goto e
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	B = Fn8736(m, e, v, 0, 23214960)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
	goto l
f:
	n = 84
	goto g
}
func Fn8578(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, j, l, f, g, s, n, t, u, v, w, x, y, k, z int32
	var o, A, p, d, c, B, C, D, q, h, E, F, G, i int32
	_ = F
	e = 0
	r = m.G0
	j = r - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == e {
		i = e
		goto a
	}
	f = l0 + 16
	g = f + l
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 91 {
		goto g
	}
	k = 0
	z = m.G0
	o = z - 16
	m.G0 = o
	if base.B2i32(f == k)|base.B2i32(g == k) == k {
		goto h
	}
	p = k
i:
	m.G0 = o + 16
	if p == 1 {
		i = e
		goto a
	}
	d = 0
	if base.B2i32(f == d)|base.B2i32(g == d) != 0 {
		h = d
		goto b
	}
	c = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(c) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch B - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto e
	default:
		h = d
	case 4:
		goto l
	}
b:
	if h == 1 {
		i = e
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8427103
	E = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	F = Fn10176(m, E, 0, 8792545, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	i = -1
a:
	m.G0 = j + 16
	m.StepsLeft = a
	return i
g:
	n = g - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 93 {
		goto c
	}
	if l == 1 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if u|32 != 118 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn8786(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	i = e
	goto a
f:
	m.StepsLeft = a - 1
	x = Fn8785(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto c
	}
	i = e
	goto a
d:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	A = Fn8751(m, o+12, f, g)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(A == 0)
	goto i
k:
	h = 1
	goto b
e:
	c = q + 1
	goto j
l:
	if g-c < 3 {
		h = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto e
	default:
		h = d
		goto b
	}
}
func Fn8585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, o, p, q, c, r, j, s, e, t, u, v, k, w, d int32
	var l, x, y, f, g, z, A, B, h int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn11859(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn8791(m, l0, j, j+s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	l = 75654064
	switch d {
	case 0:
		h = d
		goto c
	case 1:
		goto f
	default:
	}
	if d != 13 {
		goto g
	}
	f = l
	g = 8427024
d:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn10155(m, z, g, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = -1
c:
	m.StepsLeft = a
	return h
e:
	i = 0
	m.StepsLeft = a - 1
	o = Fn8791(m, l0, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	x = Fn8572(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = -1
		goto c
	}
	f = 75654040
	g = 8434687
	goto d
f:
	f = l
	g = 8792477
	goto d
}
func Fn8682(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, l, e, f, g, n, h, o, p, q, r, s int32
	var t int32
	var u int64
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn8670(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[66]))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto d
	}
	e = 9104265
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto f
	}
	f = 9104265
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto h
	}
	g = 9104265
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	n = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	h = Fn10176(m, n, 0, 8521146, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn9733(m, p, h, 8487091, 6, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn12033(m, c+16)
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
	m.StepsLeft = a - 1
	Fn9599(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 9029346
	goto e
f:
	f = d
	goto g
h:
	g = 9029194
	goto i
j:
	m.StepsLeft = a - 1
	Fn12033(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = s
	u = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	goto b
}
func Fn8723(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn8841(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, k, l, d, n, e, o, p, q, r, s int32
	var t int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 35
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(f)
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	j = Fn9648(m, h, 8824624, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-10))))
	if n == 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	m.StepsLeft = c - 1
	s = Fn8842(m, d-280, p, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 0
	m.StepsLeft = c - 1
	Fn12108(m, e, 8401374, e)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, e, n, f, o, p, q, g int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	j = Fn9648(m, i, 8627651, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn13506(m, e, f+16, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = base.I32_wrap_i64(r)
	if 0 <= g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto a
}
func Fn9061(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, d, e, f, q, r, s, t int32
	var u, v, g int32
	var w int64
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	m.StepsLeft = b - 1
	j = Fn9648(m, i, 8501170, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p - 32
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	m.StepsLeft = b - 1
	Fn9623(m, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	r = Fn9015(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	u = Fn13481(m, f, w, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	g = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto g
	}
	goto f
h:
	g = 2
	goto i
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, d, e, h, i, j, f, k, l, s, t, u, n, o int32
	var p, v, g int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch r {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
b:
	n = -1
	if l5 == 8 {
		g = n
		goto c
	}
	o = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + o
	if l5 == o {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	Fn9110(m, 0, p, 9040889, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	g = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	g = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if u != 1718383203 {
		goto b
	}
	goto a
d:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+16)))
	if s == 26220 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l1+16))))
	if t == 29551 {
		goto a
	}
	goto b
f:
	d = l1 + 16
	e = 8770507
	h = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto k
	}
	l = i - j
l:
	if l != 0 {
		goto b
	}
	goto a
k:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto j
	}
	l = 0
	goto l
g:
	p = 2
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, g, z, h, A, q, B, c, d, j, C, D, e, r, s, f int32
	var k, i, t, u, E, v, w, l, x, n, o, F, p int32
	y = m.G0
	g = y - 16
	m.G0 = g
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn11620(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < h {
		c = h
		goto b
	}
	q = -1
	if h == q {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn12102(m, 2, 8991112, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = q
c:
	m.G0 = g + 16
	m.StepsLeft = a
	return p
b:
	d = *(*int32)(unsafe.Add(b, _consts[69]))
	j = -1
	if base.B2i32(c != j)&base.B2i32(c <= 99) != 0 {
		o = j
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+140))
	D = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if uint32(D) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = c
	e = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if c != -1 {
		f = c
		goto e
	}
	if uint32(e) < 1073741825 {
		f = 200
		goto e
	}
	r = 1073741824
	if r < e {
		goto h
	}
	s = e + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(b, uint32(d)+152)) = n
	o = 0
d:
	if base.B2i32(l5 == 8)|base.B2i32(o != -1) != 0 {
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn12102(m, 2, 8815839, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = -1
	goto c
g:
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	k = base.I32_div_u_s(e, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	i = 100
	t = base.I32_div_u_s(f, i)
	u = e - k*i
	E = base.I32_div_u_s((f-t*i)*u&65535, i)
	v = t*u + E
	w = v + f*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn9256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, e, g, h, i, j, k, l, o, p, q, n, r, s int32
	var t, u, v int32
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	f = base.I32_extend8_s(d)
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b
	case 9, 10, 11, 12, 13:
		goto c
	default:
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
	if d == 39 {
		goto d
	}
b:
	e = 0
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g & 255
	i = h - 9
	if int32(1)<<(uint(i)%32)&8388639 != 0 {
		goto h
	}
	j = 0
i:
	k = 0
	if j|base.B2i32(h == k) == k {
		goto j
	}
	m.StepsLeft = a - 1
	p = Fn9266(m, b, e, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
c:
	b = b + 1
	goto e
f:
	m.StepsLeft = a - 1
	u = Fn9580(m, 9104265)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	n = b + 1
	m.StepsLeft = a - 1
	r = Fn26283(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn9266(m, n, r, f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
h:
	j = base.B2i32(uint32(i) <= 23)
	goto i
j:
	l = 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(e+b+l))))
	e = e + l
	g = o
	goto g
a:
	m.StepsLeft = a
	return 0
}
func Fn9286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, z, c, d, A, p, g, B, q, r, h, e, i, f, j, s int32
	var C, D, k, t, u, v, l, n, E, F, G, w, x, y, H, I int32
	var J, K int32
	_ = J
	o = 0
	z = *(*int32)(unsafe.Add(b, _consts[70]))
	c = z
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(A) <= uint32(l1) {
		c = d
		goto a
	}
	p = c + 8
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g+l1))))
	if base.B2i32(B != 58)&base.B2i32(base.B2i32(l2 != o)&base.B2i32(uint32(l2) < uint32(l1)) == o) != 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q != 0 {
		goto e
	}
	v = l0
f:
	l = v
	n = 0
b:
	m.StepsLeft = a - 1
	E = Fn26165(m, n)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn26165(m, F)
	b = m.M
	a = m.StepsLeft
	w = E - G
g:
	if w != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[70])) = d
i:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = y
k:
	m.StepsLeft = a - 1
	Fn612(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = 75656320
	K = *(*int32)(unsafe.Add(b, _consts[72]))
	*(*int32)(unsafe.Add(b, _consts[72])) = K - 1
	c = d
	goto a
d:
	w = 0
	goto g
e:
	r = 1
	h = g + r
	e = l0
	i = l1 - r
	f = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(j == s)|base.B2i32(i == s) != 0 {
		l = e
		n = f
		goto b
	}
	if f != j {
		goto m
	}
n:
	k = 1
	t = e + k
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u != 0 {
		h = h + k
		e = t
		i = i - k
		f = u
		goto l
	}
	v = t
	goto f
m:
	m.StepsLeft = a - 1
	C = Fn26165(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn26165(m, j)
	b = m.M
	a = m.StepsLeft
	if C != D {
		l = e
		n = f
		goto b
	}
	goto n
h:
	*(*int32)(unsafe.Add(b, uint32(x))) = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y
	goto k
c:
	m.StepsLeft = a
	return
}
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, o, p, q, r, s, t, f, g int32
	var u, d, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn9657(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9683(m, l2, 8424302, 7)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn9682(m, l2, 8424302, 7, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn12033(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn10206(m, f, g, u, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9589(m *base.Module, l0 int32) {
	g := m.M
	var a, h, i, j, b, d, c, k, l, q, n, o, e, p, f int32
	a = *(*int32)(unsafe.Add(g, uint32(l0)+148))
	h = *(*int32)(unsafe.Add(g, uint32(l0)+156))
	if h != -1 {
		b = h
		goto a
	}
	if uint32(a) < 1073741825 {
		b = 200
		goto a
	}
	i = 1073741824
	if i < a {
		goto c
	}
	j = a + i
d:
	f = j
b:
	*(*int32)(unsafe.Add(g, uint32(l0)+152)) = f
	return
a:
	d = base.I32_div_u_s(a, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b)*base.I64_extend_i32_u(d))>>32)) != 0 {
		f = 2147483647
		goto b
	}
	c = 100
	k = base.I32_div_u_s(b, c)
	l = a - d*c
	q = base.I32_div_u_s((b-k*c)*l&65535, c)
	n = k*l + q
	o = n + b*d
	if uint32(o) < uint32(n) {
		goto e
	}
	e = o
f:
	if 2147483647 <= uint32(e) {
		goto g
	}
	p = e
h:
	f = p
	goto b
c:
	j = 2147483647
	goto d
e:
	e = -1
	goto f
g:
	p = 2147483647
	goto h
}
func Fn9610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, d, o, p, g, h, f, i, q, j, r, k, s int32
	_ = p
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	d = Fn10193(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = base.B2i32(uint32(e) < uint32(l0))
	if uint32(e) < uint32(l0) {
		goto c
	}
	g = 8426740
d:
	if l0 == l1 {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if uint32(e) < uint32(l0) {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 1 {
		goto i
	}
	i = 8534176
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn12111(m, 8612850, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	k = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 8433048
	goto d
e:
	h = 8399428
	goto f
g:
	f = l0
	goto h
i:
	i = 9104265
	goto j
k:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9797(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, T, U, k, V, W, h, e, y, z, A, l, B, X, Y int32
	var Z, f, n, C, aa, D, ab, ac, ad, i, E, F, ae, G, af, H int32
	var j, ag, ah, ai, aj, I, ak, J, K, o, p, q, r, al, am, L int32
	var N, s, O, an, P, Q, t, u, v, w, ao, ap, R, S, x, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if T != 515 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if U&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V != 64 {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if W != 6 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	l = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == l {
		goto e
	}
	f = y
	n = z
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)+264))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa == f {
		goto g
	}
	i = f
	E = n
h:
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ae != i {
		goto i
	}
	G = 16
	m.StepsLeft = b - 1
	af = Fn11890(m, e+G, i, F+G, i)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto j
	}
	H = 3
k:
	j = H
b:
	if j != 2 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ah != 64 {
		c = d
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ai != 64 {
		c = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aj != 6 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ak != 3 {
		c = d
		goto a
	}
	J = I + 16
	K = 8461913
	if J == K {
		goto l
	}
	o = J
	p = K
	q = 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	r = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[9]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[9]))))
	if L == N {
		o = o + r
		p = p + r
		q = q - r
		goto m
	}
	s = L - N
c:
	if s == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if an != 3 {
		c = d
		goto a
	}
	P = O + 16
	Q = 8460643
	if P == Q {
		goto p
	}
	t = P
	u = Q
	v = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
	w = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[9]))))
	if R == S {
		t = t + w
		u = u + w
		v = v - w
		goto q
	}
	x = R - S
d:
	c = base.B2i32(x == 0)
a:
	m.StepsLeft = b
	return c
e:
	B = 16
	m.StepsLeft = b - 1
	X = Fn11890(m, e+B, l, A+B, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[74]))
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = Z
		n = Y
		goto f
	}
	j = 1
	goto b
g:
	D = 16
	m.StepsLeft = b - 1
	ab = Fn11890(m, e+D, f, C+D, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[74]))
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = ad
		E = ac
		goto h
	}
	j = 2
	goto b
i:
	j = 0
	goto b
j:
	H = 0
	goto k
l:
	s = 0
	goto c
n:
	s = 0
	goto c
o:
	m.StepsLeft = b
	return 1
p:
	x = 0
	goto d
r:
	x = 0
	goto d
}
func Fn9840(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, C, j, D, e, E, F, k, l, G, f, g, H, I, n, o int32
	var J, p, q, r, s, t, u, K, h, v, w, c, x, d, L, y int32
	var z, A, B int32
	i = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 2 {
		goto c
	}
	e = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, e, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		p = e
		q = k
		goto e
	}
	f = l
f:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 6 {
		goto g
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn9628(m, g, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = n
e:
	r = 4
	s = p
	t = q
	u = 9
h:
	m.StepsLeft = a - 1
	Fn9611(m, u, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = 16
	w = f + v
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = h + v
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if w == x {
		goto i
	}
	L = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto j
	}
	y = d
k:
	m.StepsLeft = a - 1
	z = Fn26270(m, w, x, y)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	A = base.B2i32(uint32(d) < uint32(c)) - L
m:
	B = A
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	m.StepsLeft = a
	return
c:
	j = 2
	m.StepsLeft = a - 1
	Fn9610(m, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		r = 0
		s = i
		t = i
		u = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto f
g:
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	h = I
	goto b
i:
	B = 0
	goto n
j:
	y = c
	goto k
l:
	A = z
	goto m
}
func Fn9842(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, G, p, H, e, I, J, q, r, K, f, g, L, N, s, t int32
	var O, u, v, w, x, y, z, P, h, A, B, c, C, d, Q, D int32
	var i, j, k, l, R, S, E, F, n int32
	o = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn9628(m, e, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		u = e
		v = q
		goto f
	}
	f = r
g:
	g = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn9628(m, g, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto b
	}
	u = g
	v = s
f:
	w = 4
	x = u
	y = v
	z = 9
i:
	m.StepsLeft = a - 1
	Fn9611(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = 16
	B = f + A
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	C = h + A
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if B == C {
		goto j
	}
	Q = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto k
	}
	D = d
l:
	i = B
	j = C
	k = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto n
	}
	l = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[9]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[9]))))
	if E == F {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
	n = E - F
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
d:
	p = 2
	m.StepsLeft = a - 1
	Fn9610(m, p, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		w = 0
		x = o
		y = o
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(e)))
	f = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	h = N
	goto b
j:
	n = 0
	goto c
k:
	D = c
	goto l
n:
	n = base.B2i32(uint32(d) < uint32(c)) - Q
	goto c
}
func Fn9893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x int32
	_ = t
	e = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn9648(m, i, 8630279, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn9894(m, c+8, 1, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn10170(m, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12033(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, f, h, i, o, c, j, p, d, k, q, r, s, l, n int32
	var t, u int32
	g = 0
	if l1 == g {
		goto a
	}
	e = l0 + l1
	f = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = f + (e - 1)
	if uint32(h) < uint32(l0) {
		goto c
	}
	i = f - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if o == 47 {
		f = i
		goto b
	}
	c = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c + e
	if uint32(l0) <= uint32(j) {
		goto e
	}
	r = 46
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(r)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	u = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(u)
	m.StepsLeft = a
	return 1
f:
	l = l1 + d
	n = 1
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l+n))) = uint8(t)
	m.StepsLeft = a
	return l + n
g:
	s = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(s)
	m.StepsLeft = a
	return 1
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 47 {
		c = c - 1
		goto d
	}
	d = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d + e
	if uint32(k) < uint32(l0) {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != 47 {
		goto f
	}
	d = d - 1
	goto h
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, v, o, w, x, p, y, z, A, d, e, B, q, f int32
	var g, h, r, s, t, i, u, j, C, k, D, E, F, G, H, I int32
	var J int32
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if n == 0 {
		goto d
	}
	p = n
e:
	m.StepsLeft = b - 1
	y = Fn11466(m, p, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	d = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if d != l0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8725893, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	o = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = o
	p = o
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v | 16384
	goto i
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	k = Fn9967(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 2231
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn10009(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+76))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - J | l2
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != B {
		goto b
	}
	q = 16
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = l0 + q
	h = d + q
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto k
	}
	j = s - t
c:
	if j != 0 {
		goto b
	}
	goto g
k:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto j
	}
	j = f
	goto c
}
func Fn10083(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, w, p, g, j, k, x, h, q, e, y, l, n, r, s int32
	var c, i, z, A, t, d, B, C, D, E, F, G, H, o, u, I int32
	var J, K int32
	_, _ = B, E
	v = m.G0
	f = v - 16
	m.G0 = f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w != 6 {
		goto a
	}
	p = l1 + 8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j <= 47 {
		goto c
	}
d:
	h = g + 16
	q = f + 12
	e = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = e
		goto b
	}
	r = k - l
	s = 10
	if base.B2i32(s < r)|base.B2i32(r == s)&base.B2i32(51 <= n) != 0 {
		d = e
		goto b
	}
	c = n - 48
	i = l + 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if k == i {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	t = (A - 48) & 255
	if 9 < uint32(t) {
		d = e
		goto b
	}
	c = c*10 + t
	i = i + 1
	goto e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	if j != 45 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((x-58)&255) < 246 {
		goto a
	}
	goto d
g:
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn9968(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 75657372
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	u = G + H<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	I = *(*int32)(unsafe.Add(a, _consts[76]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(J+K<<(uint(o)%32))+12)) = 1
	goto a
b:
	goto g
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto i
	}
	if c < 0 {
		d = e
		goto b
	}
j:
	d = 1
	goto b
i:
	if c-1 < 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - c
	goto j
h:
	m.StepsLeft = b
	return
}
func Fn10174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, f, o, g, B, h, i, p, q, r, j, s, t, k, l int32
	var u, v, w, n, x, y, d, e, C, D, z, E int32
	A = m.G0
	c = A - 16
	m.G0 = c
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o != 0 {
		f = o
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	B = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch B - 5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d&2 != 0 {
		goto g
	}
	if d&1 != 0 {
		goto h
	}
	if d&268435456 != 0 {
		goto i
	}
	e = 8485967
a:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if d&268435456 != 0 {
		goto j
	}
	z = 8806823
k:
	m.StepsLeft = a - 1
	Fn12104(m, 1, z, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
f:
	k = g + 16
	l = 8585906
	u = 9
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v == w {
		goto n
	}
	y = v - w
o:
	if y == 0 {
		goto c
	}
	goto b
e:
	h = g + 16
	i = 8546286
	p = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == r {
		goto q
	}
	t = q - r
r:
	if t != 0 {
		goto b
	}
	goto c
q:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto p
	}
	t = 0
	goto r
n:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto m
	}
	y = 0
	goto o
g:
	e = 8456767
	goto a
h:
	e = 8754651
	goto a
i:
	e = 8620448
	goto a
j:
	z = 8861508
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, i, o, p, j, q, d, r, s, e, t, u, f int32
	var g, v, w, x, y, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&64 != 0 {
		goto c
	}
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	i = 0
	m.StepsLeft = b - 1
	o = Fn9714(m, c+32, l0, 2, i, c+12, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if q&4 == 0 {
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, s, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = d
b:
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn10206(m, f, v, w, l2, l3, l4, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9647(m, c+12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = g
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return k
c:
	h = 6
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	k = -1
	goto f
}
func Fn10236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, d, f, s, t, g, u, v, w, h, j, e, k int32
	var l, n, x, y, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if i == 0 {
		goto d
	}
	e = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4096 == 0 {
		goto f
	}
	n = 9007839
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
	o = 75662932
i:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A
	if e != 0 {
		goto j
	}
	p = 8708609
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8855300, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if s == 8 {
		goto n
	}
	if f != 0 {
		h = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = w
	goto m
c:
	e = j
	goto e
b:
	j = 0
	goto c
q:
	j = h
	goto c
a:
	goto q
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = t
	goto a
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		h = 0
		goto a
	}
	goto p
f:
	if k&128 != 0 {
		goto r
	}
	l = 9007852
s:
	n = l
	goto g
r:
	l = 8399993
	goto s
h:
	o = e + 4
	goto i
j:
	p = 9056976
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn10239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, g, h, q, i, f, r, s, t, u, j, e int32
	var v, w, x, y, z, A, B, k, C, l, D int32
	var E int64
	_ = y
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	d = Fn9954(m, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto e
	}
	i = l1
	f = g
f:
	switch f {
	case 0:
		j = 8631063
		goto d
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	u = Fn9606(m, f)
	a = m.M
	b = m.StepsLeft
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn9956(m, x, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn12110(m, 8860622, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = q
	goto f
d:
	e = j
	goto c
h:
	j = 8679681
	goto d
g:
	e = 8694079
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = t + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	c = Fn10225(m, (n+(l2<<4-l0))&-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 262144
	if l1 != 0 {
		goto c
	}
d:
	r = 75658096
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == f+16 {
		goto e
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	g = 48
	h = l1
	d = c + g
	e = l0 + g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	i = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	j = 16
	k = h - 1
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto f
	}
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	m.StepsLeft = b - 1
	Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11867(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11871(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11872(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11878(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11887(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11888(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11884(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11885(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn11886(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 75657784
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 75657784
	goto g
}
func Fn10560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, q, r, d, s, t, h, u, v, e, w, i int32
	var x, j, y, z, A, f, B, k, C, l, D, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	g = c
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 12 {
		goto f
	}
	h = d
g:
	m.StepsLeft = b - 1
	Fn10561(m, g, q, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn12032(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn10589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn11352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn11914(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn10595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn11352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn11916(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn10735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, h, i, r, e, j, k, s, l, n, t, u, v, w int32
	var x, y, z, f, g, A, o, B, p, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 12 {
		goto e
	}
	e = d
	j = h
f:
	switch j - 8 {
	case 0:
		l = e
		goto a
	default:
		f = c
	case 2:
		goto g
	}
b:
	g = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if A == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12032(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
a:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, n, t, u+v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = z
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if s != 8 {
		f = c
		goto b
	}
	l = k + 8
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	e = i
	j = r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn10739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, c, g, h, q, r, s, t, u, i, v int32
	var w, f, x, j, y, k, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn11862(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	g = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn12032(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, g, j, k, d, l, n, h, o, p, q int32
	var r int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	if e == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	d = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = h
b:
	m.StepsLeft = b - 1
	Fn10932(m, l0, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn10659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
c:
	if e == 0 {
		goto b
	}
	if f != 10 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = k
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, q, r, s, i, t, u, j, c, e, k, v, l int32
	var w, n, x, o, p, y, z int32
	d = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(g)>>(uint(q)%32))&d == 0 {
		c = d
		e = f
		goto a
	}
	if g == 512 {
		goto c
	}
d:
	c = 0
	e = 3
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto e
	}
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if w != 1 {
		o = l
		goto b
	}
	p = l
g:
	m.StepsLeft = b - 1
	y = Fn10293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	m.StepsLeft = b
	return y
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn11506(m, 75662580, s)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = u
j:
	if j == 0 {
		c = d
		e = f
		goto a
	}
	goto d
i:
	j = 0
	goto j
b:
	m.StepsLeft = b
	return o
k:
	if c != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if x == 1 {
		p = n
		goto g
	}
	o = n
	goto b
e:
	if k == 34 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = e
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return 0
}
func Fn11069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, c, e, p, f, q, g, r, h, i, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d)+8)))
	if j == 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = o & 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn10293(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b - 1
	Fn10270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return h
i:
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if r == 1 {
		i = g
		goto g
	}
	h = g
	goto a
e:
	if e == 34 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = c | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn11091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, f, r, g, s, t, h, i, j, u, k, v int32
	var d, w, l, x, n, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 12 {
		goto d
	}
	f = l1 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + r
	if e == 10 {
		h = c
		i = g
		j = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn12102(m, 8, 8682610, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10900(m, c, g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	m.StepsLeft = b - 1
	Fn10782(m, h, i, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = j
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	i = l0 + p
	j = l1 + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn11213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, e, p, q, f, r, g, s, t, u int32
	var v, h, w, x, y, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + q
	m.StepsLeft = b - 1
	Fn12033(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	l = *(*int32)(unsafe.Add(a, uint32(k+c)))
	d = l
	goto c
d:
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
g:
	m.StepsLeft = b - 1
	x = Fn10293(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn11230(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, n, g, h, o, p, q, r, i, j, s, d, t, e, u int32
	var v, b, k, w int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l + n
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == f {
		goto a
	}
	j = h
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = e + d
	b = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	m.StepsLeft = c
	return l1 + 28
a:
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p+r*24)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	u = Fn10225(m, d)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		b = u
		k = 262144
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn11278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn11903(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn10293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn11279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn11903(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn10293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn11280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn11903(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn10293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn11281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn11903(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn10293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn11376(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, f, o, e, p, g int32
	var d, h, i, j, k, q, r, s int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	if n != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, _consts[85])) = d
		*(*int64)(unsafe.Add(a, _consts[86])) = d
		*(*int64)(unsafe.Add(a, _consts[87])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[88])) = d
		*(*int64)(unsafe.Add(a, _consts[89])) = d
		*(*int64)(unsafe.Add(a, _consts[90])) = d
		*(*int32)(unsafe.Add(a, _consts[91])) = 1
		f = 0
		*(*int32)(unsafe.Add(a, _consts[92])) = f
		*(*int32)(unsafe.Add(a, _consts[93])) = f
		*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(f)
	} else {
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = c - 1
	g = Fn26087(m, p, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[7])) = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		i = *(*int64)(unsafe.Add(a, uint32(e)+8))
		j = 1000000000
		k = base.I64_div_u_s(i, j)
		*(*int64)(unsafe.Add(a, uint32(b))) = k
		q = i - k*j
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(q)
	}
	m.G0 = e + 16
	r = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[96])) = r + s*1000000000
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn11425(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, j, v, d, k, l, n, g, w, x, y, e, z, h int32
	var o, p, q, A, i, r, B, f, C, s int32
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11407(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if u == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn11401(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if z == 0 {
		goto g
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto c
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	f = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	s = C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto f
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto m
g:
	s = 1
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		f = q
		goto c
	}
	i = q
	goto i
}
func Fn11438(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn9583(m, 44)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 278
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24013032
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(l0) {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = b
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = c - 1
	Fn9518(m, 1, 9006981, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	Fn9523(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	if 33554432 < uint32(l0) {
		goto g
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
	goto f
}
func Fn11515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, n, k, d, i, o, p, e, j, q, r, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = n & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+j))))
	if r != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto g
	}
	m.StepsLeft = a
	return l + f*24
e:
	d = c
	i = c<<4 | 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+i))))
	if p != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto h
g:
	m.StepsLeft = a
	return l + f<<4
}
func Fn11558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var n int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	m.StepsLeft = c - 1
	f = Fn9950(m, b+24, e)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn12104(m, 64, 8860983, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
}
func Fn11583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, d, i, e, o, c, p, q, r, s, f, t, g, u int32
	var v, j, w, k int32
	l = l1
	n = m.G0
	h = 16
	d = n - h
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	i = 8
	*(*int32)(unsafe.Add(b, _consts[97])) = d + i
	e = -1
	o = m.G0
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	p = Fn11984(m, l0, c+12, c+i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn11597(m, l2, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[99])) = f
	*(*int32)(unsafe.Add(b, _consts[100])) = f
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[101])) = f + t
	g = 0
b:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	k = e
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(l)
	m.StepsLeft = a - 1
	u = Fn11584(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a - 1
	Fn11596(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = j
	goto d
e:
	j = -1
	goto f
}
func Fn11595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, c, e, l, g, n, f, h, i, o, j int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if k != 34 {
		goto a
	}
	d = l1
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if e != 92 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if l != 92 {
		goto a
	}
	g = d + 2
e:
	if l0 != 0 {
		goto f
	}
g:
	d = g
	c = c + 1
	goto c
b:
	m.StepsLeft = a
	return j
a:
	if l0 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	j = o
	goto b
i:
	if l0 == 0 {
		j = c
		goto b
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(n)
	m.StepsLeft = a
	return c
d:
	if e == 34 {
		goto i
	}
	if base.B2i32(e == 39)|base.B2i32(e == 44) != 0 {
		goto a
	}
	g = d + 1
	goto e
f:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(e)
	goto g
h:
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	*(*uint8)(unsafe.Add(b, uint32(l0+f))) = uint8(h)
	i = f + 1
	if h != 0 {
		f = i
		goto j
	}
	m.StepsLeft = a
	return i - 1
}
func Fn11785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		goto a
	}
	b = 75658776
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8461911
d:
	m.StepsLeft = c - 1
	l = Fn12007(m, 9040244, 1, l2+16, k, e, 5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 0
	f = base.B2i32(l1 != d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if l1 != 0 {
		goto f
	}
	g = 7933
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 75662704
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn9579(m, 1, 92)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	m.StepsLeft = c
	return 0
c:
	e = 8459841
	goto d
f:
	g = 7932
	goto g
}
func Fn11962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, d, i, f, j, l, n, o, p, c, q, k, r, s, t int32
	var u, g int32
	e = (l1 + 4112) & -4096
	h = e - 17
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = q + 16
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn9573(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
d:
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
b:
	i = 239
	if uint32(l1) <= uint32(i) {
		goto g
	}
	f = h
h:
	j = f&-24 + 24
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn9571(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
j:
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 1
g:
	f = i
	goto h
i:
	m.StepsLeft = a - 1
	l = Fn9583(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	r = Fn9586(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto d
}
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, s, t, k, u, v, l, n, o, p, w int32
	var e int32
	var q, x, r, f int64
	g = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c <= g {
		goto b
	}
	h = c
c:
	d = l0 + 20
	i = h
	q = base.I64_extend_i32_s(l2)
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint32)(unsafe.Add(b, uint32(d))))
	r = x*base.I64_extend_i32_s(l1) + q
	*(*uint32)(unsafe.Add(b, uint32(d))) = uint32(r)
	f = int64(uint64(r) >> 32)
	j = i - 1
	if j != 0 {
		d = d + 4
		i = j
		q = f
		goto d
	}
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c < s {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn12009(m, t+1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = v<<2 + 8
	if l != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
a:
	e = k
k:
	*(*uint32)(unsafe.Add(b, uint32(e+c<<2+20))) = uint32(f)
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + 1
	m.StepsLeft = a
	return e
b:
	h = g
	goto c
e:
	m.StepsLeft = a
	return l0
f:
	e = l0
	goto k
g:
	m.StepsLeft = a
	return 0
h:
	n = 12
	base.MemoryCopy(m, k+n, l0+n, l)
	goto i
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= o) {
		p = o << 2
		w = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[103])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = w
		*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[103]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn26296(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn12013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, y, z, A, f, l, n, o, B, p, q, r, s, g, h, c int32
	var i, d, C, D, t, u, E, e, j, v, w, F, x int32
	k = l1 & 3
	if k != 0 {
		goto e
	}
	f = l0
f:
	l = int32(uint32(l1) >> 2)
	if l == 0 {
		x = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[104]))
	if n == 0 {
		goto g
	}
	p = n
	q = 1
h:
	r = f
	s = l
	g = p
	h = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto i
	}
	c = r
	i = s
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&1 != 0 {
		goto k
	}
	e = c
l:
	j = int32(uint32(i) >> 1)
	if j == 0 {
		x = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		c = e
		i = j
		d = v
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn12014(m, d, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	r = e
	s = j
	g = w
	h = 0
	goto c
e:
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[105])))
	m.StepsLeft = a - 1
	z = Fn12010(m, l0, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = z
		goto f
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return x
g:
	m.StepsLeft = a - 1
	o = Fn12012(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = o
	p = o
	q = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	h = 1
	goto c
k:
	m.StepsLeft = a - 1
	C = Fn12014(m, c, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
d:
	e = C
	goto l
m:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if !(8 <= t) {
		u = t << 2
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[103])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[103]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn12115(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, q, r, s, d, t, u, v, e, f, g, h, H, I, w int32
	var x, i, J, K, c, y, z, L, A, B, C, j, k, l, n, N int32
	var O, D, E, o, F, P, Q int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p&96 != 64 {
		goto a
	}
	if p&256 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+260))
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if q == d {
		goto g
	}
	c = q
	y = r
h:
	z = *(*int32)(unsafe.Add(a, uint32(y)+264))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if L == c {
		goto i
	}
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn12114(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if uint32(F) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q | 32
a:
	m.StepsLeft = b
	return
e:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if G&1 != 0 {
		goto a
	}
	goto f
g:
	t = 16
	u = l0 + t
	v = s + t
	if u == v {
		goto k
	}
	e = u
	f = v
	g = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto m
	}
	h = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[9]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))))
	if w == x {
		e = e + h
		f = f + h
		g = g - h
		goto l
	}
	i = w - x
c:
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = K
	y = J
	goto h
k:
	i = 0
	goto c
m:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
i:
	A = 16
	B = l0 + A
	C = z + A
	if B == C {
		goto n
	}
	j = B
	k = C
	l = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto p
	}
	n = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[9]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[9]))))
	if D == E {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = D - E
d:
	if o == 0 {
		goto a
	}
	goto b
n:
	o = 0
	goto d
p:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
j:
	m.StepsLeft = b
	return
}
func Fn12198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, n, f, o, p, g, q, r, h, s, t int32
	var c int64
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, f, g, j, k, l, n, e, o, p, q, r, s int32
	var d int64
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn12155(m, g, l1, -1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12409(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = b - 1
	l = Fn12616(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[110]))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return c
j:
	m.StepsLeft = b
	return c
}
func Fn12451(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, n, g, o, p, q, r, h, s, t, u int32
	var v, w, x, y, e, z, A, B, C, D, f int32
	c = 0
	if l0 == c {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch i - 1 {
	case 0, 1, 10, 16:
		goto d
	case 2, 3, 6, 7:
		goto e
	case 4, 8, 12:
		goto c
	default:
		f = c
	case 17:
		goto f
	}
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	e = Fn12129(m, 50)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn12415(m, e, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn12131(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12132(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = B
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	x = Fn12616(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn12616(m, 9104265)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 1 < uint32(l-3) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if g == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	q = Fn12616(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
h:
	m.StepsLeft = a - 1
	j = Fn12616(m, 9104265)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	o = Fn12616(m, 9104265)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
g:
	m.StepsLeft = a - 1
	s = Fn12616(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
}
func Fn12455(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, g, o, h, p, i, q, r, j, s, t, u, v int32
	var d, k int32
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto d
	}
	k = f
e:
	m.StepsLeft = b
	return k
d:
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	m.StepsLeft = b - 1
	g = Fn12616(m, 8753212)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	k = d
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	h = Fn12616(m, 8630014)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	d = c
	goto b
}
func Fn12548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, k, h, l, n, o, p, i, q, r, s, d, t, u int32
	var f, v, w, x, g int32
	_ = v
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if l3 == e {
		g = e
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	if l1 != k {
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn12546(m, l3, l2, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h < 0 {
		goto d
	}
	if base.B2i32(l0 == 0)|h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	f = 0
	m.StepsLeft = a - 1
	v = Fn12529(m, l0, u, 513, 2, l2, f, f, f, 9083881, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = x
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	if l0 != 0 {
		goto e
	}
	d = 0
	m.StepsLeft = a - 1
	Fn12196(m, d, d, d, 23, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if n&2 != 0 {
		goto f
	}
	i = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn12196(m, i, q, r, 23, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn12317(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, h, o, i, j, p, e, f, k, q, l, r, s, g int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		g = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h != 0 {
		goto g
	}
h:
	i = l0 + 36
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn12226(m, j, 8118, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = i
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if k != 0 {
		goto i
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12226(m, l, 8118, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	g = s
b:
	m.StepsLeft = b
	return g
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if n == 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = l0 + 36
	goto c
g:
	m.StepsLeft = b - 1
	Fn12226(m, h, 8117, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn12226(m, k, 8117, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, g, h, i, n, o, c, j, p, d, q, r, k, s, l int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = 0
	if h < e {
		goto d
	}
	i = h
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[111]))))
	c = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j&255)+uint32(_consts[111]))))
	if p != o {
		goto b
	}
	if c == l1 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c+d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[111]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[111]))))
	if r != s {
		goto b
	}
	if d == i-1 {
		goto i
	}
	if k != 0 {
		d = d + 1
		goto h
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l0
d:
	i = e
	goto e
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 0 {
		c = c + 1
		j = l
		goto f
	}
	goto a
g:
	m.StepsLeft = a
	return c
i:
	m.StepsLeft = a
	return c
}
func Fn12634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, e, f, n, o, k, g, w, p, q, h, r, s, t, u int32
	var v, b, x, i, y, z, l int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 < d) != 0 {
		l = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	b = d
d:
	x = *(*int32)(unsafe.Add(c, _consts[108]))
	m.StepsLeft = a - 1
	i = m.T0[x].(func(*base.Module, int32) int32)(m, b+1)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if i == 0 {
		l = 0
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(c, uint32(i+b))) = uint8(z)
	l = i
a:
	m.StepsLeft = a
	return l
c:
	j = l1
	e = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if f == 0 {
		s = e
		goto i
	}
	n = e + 1
	o = 0
	if base.B2i32(f&64 == o)|base.B2i32(o <= base.I32_extend8_s(f)) != 0 {
		h = n
		goto b
	}
	k = f
	g = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if w == 0 {
		h = g
		goto b
	}
	p = 1
	q = g + p
	if k&32 != 0 {
		k = k << (uint(p) % 32)
		g = q
		goto j
	}
	h = q
b:
	r = 1
	if r < j {
		j = j - r
		e = h
		goto h
	}
	s = h
i:
	t = s - l0
	u = 0
	if u < t {
		goto k
	}
	v = u
l:
	b = v
	goto d
k:
	v = t
	goto l
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, i, l0, b)
	goto g
}
func Fn12727(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, g, k, c, h, l, n, i, e, o, p, q, r, s, t int32
	var u, v, d int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		d = f
		goto a
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == g {
		d = g
		goto a
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 1 < l {
		d = c
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		d = c
		goto a
	}
	i = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		i = e
		goto e
	}
	d = c
a:
	m.StepsLeft = b
	return d
b:
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b
	return v
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p < q {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 3 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn12726(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	if s < 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 3 {
		goto d
	}
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn12809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, l, j, g, n, o, h, p, d, q, r, k, e, f, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i < c {
		goto b
	}
	if c <= 0 {
		goto c
	}
	if 268435455 < uint32(c) {
		goto d
	}
	j = 1
	g = int32(uint32(c+j)>>(uint(j)%32)) + c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	h = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, g<<3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = h
	e = r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e + 1
	*(*int64)(unsafe.Add(a, uint32(k+e<<3))) = -1
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn12196(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = l
	e = i
	goto g
c:
	g = 4
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	d = 0
	m.StepsLeft = b - 1
	Fn12196(m, d, d, d, 14, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn12856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, f, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, g int32
	d = l2
	if l1 == 0 {
		goto d
	}
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	switch h - 4 {
	case 0:
		goto f
	default:
	case 7, 9:
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	u = Fn12856(m, l0, t, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	if e == 0 {
		goto h
	}
c:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return 0
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	r = Fn12856(m, l0, q, d+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
g:
	f = int32(*(*int16)(unsafe.Add(b, uint32(c)+48)))
	if f == -1 {
		goto i
	}
	if d != f {
		e = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn12847(m, l0, n, 1099, 9070139, o, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
i:
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(d)
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	j = Fn12856(m, l0, i, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = 65534
		*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(l)
		e = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	g = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if g != 0 {
		c = g
		goto e
	}
	goto c
	goto c
}
func Fn12876(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, h, n, c, d, i, f, j, x, o, p, q, r, s, t int32
	var u, v, e, k, w, y, z, A int32
	_ = z
	l = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == l {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+8))
	c = -1
	d = 1000000
	i = n
	f = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		e = c
		k = d
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if x != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)+16))
	t = base.B2i32(c == -1) | base.B2i32(s < d)
	if t != 0 {
		goto e
	}
	u = d
f:
	if t != 0 {
		goto g
	}
	v = c
h:
	e = v
	k = u
b:
	w = f + 1
	if h != w {
		c = e
		d = k
		i = i + 4
		f = w
		goto c
	}
	if uint32(h) <= uint32(e) {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(n+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = y
	m.StepsLeft = a - 1
	z = Fn12874(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return
d:
	o = 100000
	p = base.B2i32(c == -1) | base.B2i32(o < d)
	if p != 0 {
		goto j
	}
	q = d
k:
	if p != 0 {
		goto l
	}
	r = c
m:
	e = r
	k = q
	goto b
j:
	q = o
	goto k
l:
	r = f
	goto m
e:
	u = s
	goto f
g:
	v = f
	goto h
i:
	m.StepsLeft = a
	return
}
func Fn12931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, q, g, h, d, r, e, s, t, u, i, v, w, x int32
	var j, k, l, y, n, z, A, o, B, C int32
	_ = s
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if l2|base.B2i32(l3 == f) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q != 1 {
		goto c
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	switch h - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		e = g
		goto d
	case 2, 3, 12:
		d = 36
		goto b
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if h != 2000 {
		e = g
		goto d
	}
k:
	d = 20
b:
	r = *(*int32)(unsafe.Add(b, uint32(l3+d)))
	e = r
d:
	m.StepsLeft = a - 1
	s = Fn12940(m, c+12, l3, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	i = Fn12630(m, u, 9061182)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = e
	k = i
l:
	m.StepsLeft = a - 1
	l = Fn12630(m, k, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	m.StepsLeft = a - 1
	n = Fn12630(m, l, 9097999)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	Fn12932(m, l0, 2, l1, j, 0, n, l5, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		goto m
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn12941(m, c+12, l0, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = l2
	k = x
	goto l
i:
	d = 32
	goto b
g:
	d = 16
	goto b
j:
	d = 24
	goto b
f:
	d = 12
	goto b
h:
	d = 52
	goto b
a:
	m.StepsLeft = a
	return
m:
	B = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, f, u, h, i, j, d, v, g int32
	var k, e, w, x, l, y, z, A, B int32
	_ = o
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	o = Fn12940(m, c+28, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn12616(m, 9059813)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn12630(m, q, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn12630(m, s, 9097999)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l2 == h)|l3 == h {
		goto e
	}
	k = l3
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l7
	m.StepsLeft = b - 1
	Fn12948(m, l0, k, l1, 2, e, e, e, f, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch j - 2 {
	case 0, 19, 20, 21, 22:
		goto j
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		g = i
		goto d
	case 2, 3, 12:
		d = 36
		goto b
	case 4, 5, 6:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 15, 23:
		goto n
	case 24:
		goto o
	default:
	}
	if j != 2000 {
		g = i
		goto d
	}
o:
	d = 20
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2+d)))
	g = v
d:
	k = g
	goto f
m:
	d = 32
	goto b
k:
	d = 16
	goto b
n:
	d = 24
	goto b
j:
	d = 12
	goto b
l:
	d = 52
	goto b
g:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto h
i:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 2000
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n = Fn12970(m, l+48, 10, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12196(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12196(m, g, h, i, 16, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return c
}
func Fn13216(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, i, r, j, s, e, k, t, f, u, g, v, o, l, n, p int32
	var w, q, h, x, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == l1 {
		goto d
	}
	if j == l1 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(e) {
		b = c
		goto a
	}
	if int32(1)<<(uint(e)%32)&1823226 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u != 1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 32 {
		b = c
		goto a
	}
	o = 8452951
	if g == o {
		goto g
	}
	if g == 0 {
		goto h
	}
	l = g
	n = o
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p != w {
		goto j
	}
	q = 1
	if p != 0 {
		l = l + q
		n = n + q
		goto i
	}
	h = 1
b:
	if h != 0 {
		b = c
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = x
a:
	m.StepsLeft = d
	return b
c:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = d
	return r
d:
	m.StepsLeft = d
	return j
e:
	if e == 2 {
		goto k
	}
	if e != 18 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto l
	}
m:
	m.StepsLeft = d
	return 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t != 18 {
		b = k
		goto a
	}
	goto m
f:
	m.StepsLeft = d
	return f
g:
	h = 1
	goto b
h:
	h = 0
	goto b
j:
	h = 0
	goto b
}
func Fn13276(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, r, c, s, j, t, k, u, v, l, w, x int32
	var y, z, A, d, n, o, p, q, B int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= h {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	e = h
	f = g
	i = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if c == 0 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 18 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t == 18 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto i
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = A
a:
	n = 1
	o = i + n
	p = d - n
	if o < p {
		e = d
		f = f + 4
		i = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	goto e
g:
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto h
	}
c:
	m.StepsLeft = b
	return
i:
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d, i, b, j, k, l, o, p, q, c, e, h, n, f, r int32
	d = 0
	if l2 != 0 {
		goto e
	}
	i = 1
f:
	b = 0
	if base.B2i32(i == b)|(base.B2i32(l4 == b)|(base.B2i32(l2 < b)|base.B2i32(l3 <= b))) == b {
		goto g
	}
	m.StepsLeft = a - 1
	Fn13309(m, l0, 8819464)
	g = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = l1
	goto f
g:
	if uint32(l2^2147483647) < uint32(l3) {
		f = d
		goto a
	}
	j = l2 + l3
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(l4)*base.I64_extend_i32_u(j))>>32)) != 0 {
		f = d
		goto a
	}
	k = l4 * j
	if l0 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(g, uint32(l0)+756))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, k)
	g = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
h:
	if c == 0 {
		f = d
		goto a
	}
	if l2 == 0 {
		h = d
		goto d
	}
	e = l2 * l4
	if e == 0 {
		h = e
		goto d
	}
	base.MemoryCopy(m, c, l1, e)
	h = e
d:
	n = l3 * l4
	if n != 0 {
		goto i
	}
j:
	f = c
a:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	q = Fn26295(m, k)
	g = m.M
	a = m.StepsLeft
	c = q
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	base.MemoryFill(m, c+h, int32(0), n)
	goto j
}
func Fn13346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var k, l, C, n, o, c, d, g, p, D, h, q, i, r, s, e int32
	var j, t, f, E, u, v, w, x, y, z, A, B int32
	_ = E
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = l + C
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	if 2 <= uint32(k) {
		o = 1
		c = l
		d = l1 + o
		g = l2 + o
		p = n
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			q = p & 255
			i = q - c
			r = 31
			s = i >> (uint(r) % 32)
			e = i ^ s - s
			j = h - c
			t = j >> (uint(r) % 32)
			f = j ^ t - t
			E = base.B2i32(uint32(e) < uint32(f))
			if uint32(e) < uint32(f) {
				u = h
			} else {
				u = q
			}
			v = j + i
			w = v >> 31
			if uint32(e) < uint32(f) {
				x = e
			} else {
				x = f
			}
			if uint32(v^w-w) < uint32(x) {
				y = c
			} else {
				y = u
			}
			z = D + y
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
			A = 1
			B = d + A
			if uint32(B) < uint32(l1+k) {
				c = h
				d = B
				g = g + A
				p = z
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
func Fn13549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, b, e, j, f, s, t, k, g, l int32
	var h, n, o, p, i, q, u int64
	r = m.G0
	d = r - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn26295(m, 72)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(j))) = h
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(f)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.StepsLeft = c - 1
	o = m.T0[l0].(func(*base.Module, int32, int32, int64, int32) int64)(m, l1, f, n, 14)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if o < 0 {
		goto c
	}
	p = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	t = m.G0
	k = t - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	g = d
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(14))) % 64)
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = g + 4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	q = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	if 0 <= q {
		g = l
		i = i | int64(1)<<(uint(q)%64)
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | u
f:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
a:
	if l2 != 0 {
		goto g
	}
h:
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto h
b:
	m.StepsLeft = c
	return 0
c:
	p = 63
	goto d
}
func Fn13569(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var q, f, g int32
	var c, h, i, d, j, k, l, e, n, o, b, p int64
	if uint64(l3) < 16 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch q {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	if l4 != 0 {
		goto g
	}
c:
	p = -1
h:
	return p
b:
	if b == -1 {
		goto a
	}
	if uint64(b) <= uint64(l1) {
		p = b
		goto h
	}
	goto a
d:
	l = -1
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(l1) < uint64(e) {
		goto i
	}
	n = e
j:
	if e < 0 {
		goto k
	}
	o = n
l:
	b = o
	goto b
f:
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	j = 0
	if d < j {
		goto m
	}
	g = base.B2i32(uint64(d^9223372036854775807) < uint64(l1))
n:
	if g != 0 {
		goto o
	}
	k = d + l1
p:
	b = k
	goto b
e:
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = 0
	if c < h {
		goto q
	}
	f = base.B2i32(uint64(c^9223372036854775807) < uint64(l0))
r:
	if f != 0 {
		goto s
	}
	i = c + l0
t:
	b = i
	goto b
q:
	f = base.B2i32(uint64(l0) < uint64(h-c))
	goto r
s:
	i = -1
	goto t
m:
	g = base.B2i32(uint64(l1) < uint64(j-d))
	goto n
o:
	k = -1
	goto p
i:
	n = l
	goto j
k:
	o = l
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto c
}
func Fn13581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int64
	var h, i, j, k int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(b&2 == 0) == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	} else {
	}
	if base.B2i32(b&4 == 0) == 0 {
		d = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	} else {
	}
	if base.B2i32(b&8 == 0) == 0 {
		e = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	} else {
	}
	if base.B2i32(b&16 == 0) == 0 {
		f = *(*int64)(unsafe.Add(a, uint32(l1)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
	} else {
	}
	if base.B2i32(b&32 == 0) == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	} else {
	}
	if base.B2i32(b&64 == 0) == 0 {
		i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+52)) = uint16(i)
	} else {
	}
	if base.B2i32(b&128 == 0) == 0 {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+54)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+54)) = uint16(j)
	} else {
	}
	if base.B2i32(b&256 == 0) == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	} else {
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g | b
	return 0
}
func Fn13669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, q, c, r, i, j, f, e, k, g, l, h, n, o, p int32
	_ = q
	a = l2
	if uint32(a) <= 159 {
		*(*uint8)(unsafe.Add(d, uint32(l1))) = uint8(a)
		m.StepsLeft = b
		return 1
	}
	q = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		c = 6
	} else {
		c = 10
	}
	if uint32(c) <= uint32(l3) {
		r = 92
		*(*uint8)(unsafe.Add(d, uint32(l1))) = uint8(r)
		if uint32(a) < 65536 {
			i = 117
		} else {
			i = 85
		}
		*(*uint8)(unsafe.Add(d, uint32(l1)+1)) = uint8(i)
		j = 2
		f = 0
		e = c<<(uint(j)%32) - 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = f + l1
			g = int32(uint32(a)>>(uint(e)%32)) & 15
			if uint32(g) < 10 {
				l = g | 48
			} else {
				l = g + 87
			}
			*(*uint8)(unsafe.Add(d, uint32(k+3))) = uint8(l)
			h = int32(uint32(a)>>(uint(e+4)%32)) & 15
			if uint32(h) < 10 {
				n = h | 48
			} else {
				n = h + 87
			}
			*(*uint8)(unsafe.Add(d, uint32(k+2))) = uint8(n)
			o = f + 2
			if c-j != o {
				f = o
				e = e - 8
				continue
			}
			break
			break
		}
		p = c
	} else {
		p = -2
	}
	m.StepsLeft = b
	return p
}
func Fn13758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var d, a, b, e, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto b
	}
	d = l2 & -32
	if d == 160 {
		goto c
	}
	if uint32(l2-3584) < 96 {
		goto d
	}
	if uint32(l2-8200) < 32 {
		goto e
	}
	if l2 == 8482 {
		goto f
	}
	if d == 63616 {
		goto g
	}
	if l2 != 65279 {
		goto h
	}
	c = 219
b:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(c)
	return 1
a:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	if e != 0 {
		c = e
		goto b
	}
	return -1
c:
	a = -160
	b = 24189632
	goto a
d:
	a = -3584
	b = 24189664
	goto a
e:
	a = -8200
	b = 24189760
	goto a
f:
	c = 238
	goto b
g:
	a = -63616
	b = 24189792
	goto a
h:
	return -1
}
func Fn13909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, f, h, d, i, j, e, k, l, n, o int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = l1
	if base.B2i32(l2 == 0)|base.B2i32(l1 == -4) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	i = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn26295(m, i+j+3)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = e
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9061182
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	n = Fn26248(m, e, k+l+3, 8521354, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if h != -4 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = 0
	goto c
f:
	m.StepsLeft = a - 1
	Fn26296(m, f)
	b = m.M
	a = m.StepsLeft
	goto g
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = -4
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn13944(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[113]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 75669648
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = p - l
	q = 75669684
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = r - 1
	goto h
}
func Fn13947(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, k, l, n, o, p, q, f, g, r, h, s, i, t int32
	var u, v, w, x, d int32
	e = 0
	j = m.G0
	b = j - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[118]))
	if k == e {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if o == 0 {
		goto f
	}
g:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	g = b + 8
	m.StepsLeft = c - 1
	Fn13931(m, g, l0, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(i)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == i {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if u&4 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	v = Fn13945(m, g)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return d
d:
	m.StepsLeft = c - 1
	l = Fn13927(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto c
	}
	goto e
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	p = Fn13927(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		d = e
		goto c
	}
	goto g
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = x
	goto c
}
func Fn14007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, n, i, o, c, d, p, q, r, s, t, u, j, v, w int32
	var x, y, z, A, e, k, l, f int32
	g = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	c = *(*int32)(unsafe.Add(a, uint32(i)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(q) < uint32(r) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn14009(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	e = t
d:
	if e != 0 {
		f = e
		goto a
	}
e:
	k = 16711935
	*(*int32)(unsafe.Add(a, uint32(o+l1<<2+36))) = base.I32_rotr(g, int32(24))&k | base.I32_rotr(g&k, int32(8))
	l = 0
	if l1 != 7 {
		f = l
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(g)
	f = l
a:
	m.StepsLeft = b
	return f
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if j != 0 {
		f = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+156))
	w = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if uint32(w) < uint32(v) {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn14011(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	x = Fn14010(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	e = x
	goto d
}
func Fn14084(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, o, h, i, p, c, e, q, j, k, l, r, s, t, n int32
	var u, v, d float64
	var w int64
	f = 24999584
	if l0 == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g == 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(o) <= uint32(l1) {
		goto c
	}
	c = g + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&8 != 0 {
		goto f
	}
	if e&36 != 0 {
		goto g
	}
	if e&18 == 0 {
		d = float64(0)
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn13934(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	d = v
a:
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 25
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i
	m.StepsLeft = b - 1
	Fn13989(m, h, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = f
		goto b
	}
d:
	m.StepsLeft = b
	return float64(0)
f:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	d = u
	goto a
g:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	d = base.F64_convert_i64_s(w)
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto j
	}
e:
	m.StepsLeft = b - 1
	s = Fn13980(m, j, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	n = s
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto i
j:
	l = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if r == l {
		n = l
		goto k
	}
	goto e
	goto e
}
func Fn14182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[113]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 75669648
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = p - l
	q = 75669684
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = r - 1
	goto h
}
func Fn14260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, l, e, n, o, p, f, g, q, r int32
	h = m.G0
	c = h - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, l2, c+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(l) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if base.B2i32(uint32(e) <= uint32(l2))|base.B2i32(uint32(l2+d) <= uint32(e)) == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+p-4)))
	g = 16711935
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn14258(m, o, base.I32_rotr(f&g, int32(8))|base.I32_rotr(f, int32(24))&g, 3, q, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75748
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583454
	m.StepsLeft = b - 1
	Fn13917(m, 11, 8838113, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 11
	goto a
}
func Fn14376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, h, s, c, t, u, i, d, j, v, w, k int32
	var l, x, n, y, o, z, A, B, C, e int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(g)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	c = h + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	i = 1
	d = (t<<8|u-i)&65535 + i
	j = r - d
	if j != 0 {
		goto d
	}
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	k = v + w<<1
	if k != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(x)
	m.StepsLeft = b - 1
	n = Fn14259(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn14337(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn14257(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
b:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, f+d, d+h, j)
	goto e
f:
	if q == 1 {
		goto h
	}
	l = 0
i:
	base.MemoryCopy(m, f+l, c, k)
	goto g
h:
	l = 100
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn14487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, c, s, l, j, t, f, g, h, n, o, u, p, q int32
	var r, v, i int32
	d = 0
	if l1 == d {
		i = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		i = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	c = Fn13942(m, l0, base.I64_extend_i32_u(e)+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		i = d
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(l)
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*int8)(unsafe.Add(b, uint32(j)+uint32(_consts[119]))))
	if t < l {
		goto e
	}
f:
	i = c
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, k, e)
	goto d
e:
	if j == 91 {
		goto g
	}
	f = j
h:
	g = 1
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g+c))))
	if f == n {
		goto j
	}
	p = n
	q = g
k:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(p)
	r = 1
	g = q + r
	h = h + r
	goto i
g:
	f = 93
	goto h
l:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(v)
	goto f
j:
	o = g + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
	if f != u {
		goto l
	}
	p = f
	q = o
	goto k
}
func Fn14558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, i, j, k, l, g, n, o, p, c, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f << 1
	d = f<<5 | 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(k) {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	if uint32(d) <= uint32(l) {
		goto c
	}
a:
	m.StepsLeft = b - 1
	g = Fn13943(m, l0, l1, base.I64_extend_i32_u(d))
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn14127(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l2 != 0 {
		goto g
	}
e:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	e = c + h<<4
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l2
	m.StepsLeft = b
	return c
c:
	c = l1
	goto d
f:
	if 129 <= uint32(d) {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn13923(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn14666(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, k, l, n, i, o, c, e, p, j, q, r, s, f int32
	_, _ = l, q
	g = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	h = base.I32_wrap_i64(l1)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= d {
		goto a
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = o + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 73
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = s + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967381
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	l = Fn14121(m, l0, 73, h, 1, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
c:
	j = 1
	m.StepsLeft = b - 1
	q = Fn14121(m, l0, 85, j, j, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = b
	return
}
func Fn14734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, h, q, e, i, r, j, k, s, t, f, u, g, v int32
	var w int32
	var l, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p - 168 {
	case 0, 2:
		goto d
	default:
	}
a:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = d + 24
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == r {
		goto f
	}
	j = i - 1
	if j != 0 {
		e = e + 48
		i = j
		goto e
	}
b:
	k = 2
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		g = k
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = t
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == s {
		goto a
	}
	o = n - 1
	if base.B2i32(o == 0) == 0 {
		f = f + 4
		n = o
		goto g
	}
	g = k
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	w = v | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	goto a
f:
	g = 1
	goto c
}
func Fn14845(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	_, _ = p, r
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(d) <= uint32(l0) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(e) <= uint32(l0) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[117]))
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
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, c, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 75669648
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = q - n
	r = 75669684
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = s - 1
	goto f
}
func Fn14872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, n, o, i, p, q, r, j, d, e, k, l, s, t int32
	var u, v, g, w int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == h {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if n != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c
	e = o
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = t
f:
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14871(m, l0, l1-1, l2+4, e, g)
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
	if f&16 != 0 {
		goto g
	}
	if f&1 != 0 {
		d = c
		e = h
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn14047(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto b
	}
	d = j
	e = q
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		d = c
		e = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c
	e = p + i
	goto a
c:
	m.StepsLeft = b
	return
e:
	if k&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn13935(m, d, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	g = u
	goto f
}
func Fn14891(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, o, p, c, q, d, r, s, t, u int32
	var g, v int64
	var h, i, j, k, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = p
d:
	if c == 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if g <= 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if q != 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = base.F64_convert_i64_s(v)
f:
	e = base.F64_div(k, base.F64_convert_i64_u(g))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if r&144 != 0 {
		goto g
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(t)
b:
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(d))) = e
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	n = Fn14078(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto d
	}
h:
	m.StepsLeft = b
	return
e:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(i)&9223372036854775807) < 9218868437227405312 {
		goto i
	}
	j = h
j:
	k = j
	goto f
i:
	j = base.F64_add(h, i)
	goto j
g:
	m.StepsLeft = b - 1
	Fn13986(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn15074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, g, l, d, n, e, f, o, h, p, q int32
	if l2 < 0 {
		goto c
	}
	c = l2
d:
	if 2147483647 <= uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(n) <= uint32(c) {
		goto f
	}
	if d != 0 {
		h = d
		goto b
	}
	e = 0
g:
	m.StepsLeft = a - 1
	f = Fn17006(m, e, c+1, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	if f != 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a
	return 0
c:
	if l1 != 0 {
		m.StepsLeft = a - 1
		i = Fn26283(m, l1)
		b = m.M
		a = m.StepsLeft
		c = i
		goto d
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8459812)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 223, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l1 != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return 1
f:
	e = d
	goto g
h:
	if c != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(p+c))) = uint8(q)
	goto i
j:
	base.MemoryCopy(m, h, l1, c)
	goto k
}
func Fn15174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, g, o, p, q, r, h, i, s, t, j, k, u, v int32
	var l, e, w, x, y, f int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	g = 1
	if l1 == d {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn16397(m, l1, 8988466)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn15171(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	if q == i {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn15085(m, h, 58523784, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if s == 0 {
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn15167(m, 911, 16, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	if k == 0 {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	e = l
b:
	m.StepsLeft = a - 1
	Fn15077(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15119(m, h, 58523784)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = base.B2i32(y != 0)
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = v
	goto b
}
func Fn15218(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, c, q, r, l, f, s, t, n, o, p int32
	var u, v, w, x, g int32
	_ = u
	d = 0
	if l0 == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = h - i
	if h <= i {
		goto d
	}
e:
	g = 1
b:
	m.StepsLeft = a
	return g
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if j == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
h:
	k = 1
	c = 0
	m.StepsLeft = a - 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, c, c, c, c, k, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = q
i:
	if n <= 0 {
		g = d
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	u = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn16837(m, 12, l0, l0+72)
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
	if x != 0 {
		goto a
	}
	goto e
g:
	l = 1
	f = 0
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l, f, f, f, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = s
	goto i
f:
	if e != 0 {
		goto h
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn15383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, v, w, g, x, y, z, A, h, i, B, d, e, j int32
	var k, l, n, o, p, q, r, C, s, f, D int32
	c = 0
	if l0 != l1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	y = Fn15312(m, l0, x+1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = A
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < h {
		goto e
	}
	s = i
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + f
	m.StepsLeft = b
	return 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	v = Fn15312(m, l0, u+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = g
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = B
	e = i
	j = c
	k = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j | l<<(uint(n)%32)
	o = 4
	p = e + o
	q = int32(uint32(l) >> 31)
	r = k + n
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < C {
		d = d + o
		e = p
		j = q
		k = r
		goto h
	}
	s = p
	f = q
	goto f
}
func Fn15538(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, p, e, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	l = Fn17277(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 22 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8792206)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 108, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return B
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a - 1
	r = Fn17267(m, 21)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	*(*int32)(unsafe.Add(b, uint32(u))) = r
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	*(*int32)(unsafe.Add(b, uint32(w)+8)) = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15038(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17267(m, 22)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	goto b
c:
	m.StepsLeft = a - 1
	c = Fn15124(m, 58525800)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454730)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 524301, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn15735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, x, c, k, h, l, y, n, o, p, e, q, r, i, s, z int32
	var t, u, f, A, B, C, D, v, w, E, F, G, H, j, I, J int32
	var K, g int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if l0 == d {
		g = d
		goto b
	}
	if l2 != 0 {
		goto g
	}
	e = 0
h:
	q = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto c
	}
	i = l1
	s = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26276(m, 8825497, s)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	t = i + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		i = t
		s = u
		goto i
	}
c:
	f = 0
k:
	if e|f == 0 {
		g = q
		goto b
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn17081(m, f, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a - 1
	Fn15306(m, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn15308(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto f
	}
	h = l1
	l = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn26276(m, 8419352, l)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto m
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto l
	}
f:
	p = 0
n:
	e = p
	goto h
m:
	p = h
	goto n
j:
	f = i
	goto k
d:
	if e == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn17081(m, e, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C == 0 {
		j = v
		goto e
	}
	w = v
p:
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	F = Fn15742(m, l0, E, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		g = q
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = H
	goto e
a:
	m.StepsLeft = a
	return 0
o:
	w = 0
	goto p
}
func Fn15816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, E, d, F, G, H, s, j, f, g, k, I, l, J, t, u int32
	var K, v, h, n, L, o, N, w, x, O, y, i, p, P, q, Q int32
	var z, A, R, B, r, C, D, e int32
	c = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch F - 4 {
	case 0:
		goto e
	default:
		e = c
	case 2:
		goto f
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	e = 1
	goto a
c:
	g = f
	k = 8785983
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	l = Fn16829(m, I)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	t = Fn16829(m, J)
	b = m.M
	a = m.StepsLeft
	if l != t {
		v = t
		goto h
	}
	u = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if K != 0 {
		g = g + u
		k = k + u
		goto g
	}
	v = l
h:
	if l-v == 0 {
		r = 58533408
		goto d
	}
	h = f
	n = 8786260
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	o = Fn16829(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	w = Fn16829(m, N)
	b = m.M
	a = m.StepsLeft
	if o != w {
		y = w
		goto j
	}
	x = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if O != 0 {
		h = h + x
		n = n + x
		goto i
	}
	y = o
j:
	if o-y == 0 {
		r = 58533416
		goto d
	}
	i = f
	p = 8766595
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	q = Fn16829(m, P)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	z = Fn16829(m, Q)
	b = m.M
	a = m.StepsLeft
	if q != z {
		B = z
		goto l
	}
	A = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if R != 0 {
		i = i + A
		p = p + A
		goto k
	}
	B = q
l:
	if q-B != 0 {
		e = c
		goto a
	}
	r = 58533424
d:
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	if C < 0 {
		e = c
		goto a
	}
	D = C
	goto b
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	if j == 0 {
		e = c
		goto a
	}
	f = j
	goto c
f:
	m.StepsLeft = a - 1
	G = Fn17092(m, l0, d+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	if G == 0 {
		e = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s != 0 {
		f = s
		goto c
	}
	D = 4
	goto b
m:
	m.StepsLeft = a
	return 0
}
func Fn15921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, l, n, e, f, o, p, g, q, r, s, t int32
	var u, h, v, w, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8508821)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 101, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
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
	Fn16180(m, 9104265, 0, 8508821)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	r = Fn15922(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+68))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return y
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(f == 0)|base.B2i32(e == f) != 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8508821)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 106, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn15988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, i, C, c, s, D, e, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, t, T, U, V, W, X, f, u, Y, v int32
	var j, Z, g, k, h, l, w, n, x, aa, ab, o, p, y, q, ac int32
	var ad, r, ae, af, z, A, ag int32
	d = 0
	if l3 != 0 {
		c = l3
		s = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	i = Fn15283(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		c = i
		s = i
		goto c
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn15286(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn15288(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	G = Fn15661(m, e, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		f = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+128))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, e, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	P = Fn15362(m, l1, l1, O, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+128))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l1, e, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = base.B2i32(W != 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn15285(m, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8419040)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn16181(m, 16, 165, t, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = d
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(Z+v<<2)))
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn16049(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, l, n, o, p, q, r, e, s, t, u, v int32
	var w, x, y, z, A, f, B, g, C, c int32
	d = 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	y = Fn16044(m, v, l0+9, w, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, f, 8686402)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 166, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
d:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn16039(m, l0+9, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	o = Fn16009(m, k, l0+9, l, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = d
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
	Fn16180(m, 9104265, 0, 8686402)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 166, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn16011(m, l0+9, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn16092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, d, n, e, o, p, f, q, g, r, s, h, t int32
	var u, v, i, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678136)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 140, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn16633(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	f = Fn16633(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678136)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 123, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if j != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = f + 9
	m.StepsLeft = a
	return 1
e:
	g = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if g != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678136)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 133, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, s, D, E, t, F, c, f, u, g, h, i, d, v int32
	var j, k, l, w, n, o, p, e, x, q, r, G, H, I, y, z int32
	var J, K, L, N, O, P, Q int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B == 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == z {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != J {
		goto b
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	N = Fn17710(m, L, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < N {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16474(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(Q)
b:
	m.StepsLeft = b
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn16816(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = Fn16815(m, s, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	if t == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if base.B2i32(f == 0)|base.B2i32(f != u) != 0 {
		j = f
		k = u
		goto e
	}
	g = c + 1
	h = 8407210
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d == 0 {
		j = d
		k = i
		goto e
	}
	v = 1
	if d == i {
		g = g + v
		h = h + v
		goto j
	}
	j = d
	k = i
e:
	if j-k != 0 {
		goto k
	}
f:
	m.StepsLeft = b - 1
	G = Fn16815(m, s, 8978176)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = G
d:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(I)
	goto i
a:
	m.StepsLeft = b
	return
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if base.B2i32(l == 0)|base.B2i32(l != w) != 0 {
		q = l
		r = w
		goto g
	}
	n = c + 1
	o = 8990682
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e == 0 {
		q = e
		r = p
		goto g
	}
	x = 1
	if e == p {
		n = n + x
		o = o + x
		goto l
	}
	q = e
	r = p
g:
	if q-r != 0 {
		goto d
	}
	goto f
	goto f
}
func Fn16162(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, l, n, o, p, d, q, r, s, h, t, e, u, v int32
	var w, f, x, y, z, i, A, c int32
	_, _ = r, y
	g = 0
	m.StepsLeft = a - 1
	j = Fn17183(m, 75670260, 9400)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[122]))
	if l == 0 {
		c = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[123]))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 1 {
		goto d
	}
e:
	e = 1
	u = *(*int32)(unsafe.Add(b, _consts[123]))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v == e) == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[124]))
	if w != 0 {
		goto f
	}
c:
	c = e
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, _consts[125]))
	if p != 0 {
		goto g
	}
h:
	goto e
g:
	d = 58536976
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	r = Fn16778(m, q, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = d + 8
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t != 0 {
		d = h
		goto i
	}
	goto h
f:
	f = 58537328
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	y = Fn16778(m, x, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f + 8
	A = *(*int32)(unsafe.Add(b, uint32(i)))
	if A != 0 {
		f = i
		goto j
	}
	goto c
	goto c
}
func Fn16175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, f, n, o, p, q, g, r, s, t, u, h int32
	var v, i, w, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn17183(m, 75670260, 9400)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = 0
	if base.B2i32(k == f)|base.B2i32(l0 < f) != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	if n == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 1 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 & 8388607
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	h = Fn16780(m, u, c+8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		d = e
		goto a
	}
	i = h
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = w
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	g = Fn16780(m, q, c+8)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		i = g
		goto e
	}
	goto c
	goto c
}
func Fn16225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, g, o, p, q, h, d, e, r, s, t, f int32
	var i, u, v int64
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8641152)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 920 {
		goto c
	}
	if h != 28 {
		f = -1
		goto b
	}
c:
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8480128
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = v
	m.StepsLeft = b - 1
	s = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k&6 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn16249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, o, f, p, g, q, r, s, h, t, i, u, j, v int32
	var k, w, l, x, y, z, A, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if r == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+88))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	z = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, l1, c+12, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, f, 8675364)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 218, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, h, 8675364)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 148, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, k, 8675364)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 144, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn16303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, i, e, f, g, d, p, j, k, l, n, o, h, q, r int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(c, uint32(b)+384))
	if i == 0 {
		if 1073741824 <= uint32(l3) {
			e = l1
			f = l2
			g = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 1073741824
				p = *(*int32)(unsafe.Add(c, uint32(l0)+8))
				m.StepsLeft = a - 1
				Fn16297(m, f, e, d, b, b+128, b+256, l0+32, p)
				c = m.M
				a = m.StepsLeft
				j = e + d
				k = f + d
				l = g - d
				if g < d {
					e = j
					f = k
					g = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			h = l
		} else {
			n = l1
			o = l2
			h = l3
		}
		if h != 0 {
			q = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn16297(m, o, n, h, b, b+128, b+256, l0+32, q)
			c = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, b, l0+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn16382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, o, p, q, r, f, s, d, t, g, u, v, w int32
	var x, h, i, j, y int32
	var k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	j = 0
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return j
d:
	m.StepsLeft = a - 1
	Fn16825(m, 9006417)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = l0 + e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 7
	*(*int32)(unsafe.Add(b, uint32(c))) = 8419484
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = k
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = k
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	p = Fn16445(m, n, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	f = Fn16386(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 17 <= uint32(f) {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn15079(m, 4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	i = 0
f:
	j = i
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	if p != 0 {
		goto g
	}
	g = 0
h:
	m.StepsLeft = a - 1
	u = Fn15099(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn15059(m, l1, 4, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
j:
	i = h
	goto f
g:
	g = r
	goto h
i:
	m.StepsLeft = a - 1
	Fn15077(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	goto j
}
func Fn16385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, d, r, s, i, t, u, j, v, w, x, f, e, k int32
	var l, n, o, y, z, p, g int32
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == h {
		g = h
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn16386(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 16 < uint32(d) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 4 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8659978)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 109, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = -1
g:
	if l != d {
		goto c
	}
	n = -1
	o = 0
	m.StepsLeft = a - 1
	y = Fn16343(m, l0, o, o, c, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	p = n
i:
	g = p
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	g = -1
	goto b
a:
	m.StepsLeft = a
	return 0
j:
	w = *(*int32)(unsafe.Add(b, uint32(i)+8))
	x = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(x)))
	if c == 0 {
		goto d
	}
	if f < d {
		goto k
	}
	e = d
l:
	k = 0
	if base.B2i32(e <= k)|base.B2i32(e == k) != 0 {
		goto d
	}
	base.MemoryCopy(m, c, w, e)
d:
	l = f
	goto g
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i != 0 {
		goto j
	}
	goto f
k:
	e = f
	goto l
h:
	p = d
	goto i
}
func Fn16432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, g, l, n, o, p, q, r, s, t, u, v, w int32
	var x, d, h, e int32
	var i int64
	c = l0 + 28
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 1 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn17009(m, r, s, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	i = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	if l2 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	w = Fn17003(m, 1, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	h = 0
	if d == h {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	e = 1
b:
	m.StepsLeft = a
	return e
c:
	f = c
	goto d
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8694311)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17009(m, o, p, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	u = Fn17020(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto i
}
func Fn16563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, k, l, c, n, o, p, q, r, s, d int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn16556(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if e <= 0 {
		d = e
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	m.StepsLeft = a - 1
	c = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c <= 0 {
		d = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		d = c
	case 5:
		goto i
	}
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	f = l2 + 40
	j = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	k = Fn17276(m, f, 50, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = f
	goto c
g:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if i != 1 {
		goto c
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if h == 2 {
		goto d
	}
	goto c
e:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	r = Fn17271(m, q, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = r
	d = c
	goto a
h:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if p != 1 {
		d = c
		goto a
	}
	goto e
i:
	o = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if o == 2 {
		goto e
	}
	d = c
	goto a
}
func Fn16568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, f, h, i, j, k, l, e, n, o, p, q, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	f = Fn16556(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 2 {
		d = 0
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	}
c:
	m.StepsLeft = b - 1
	e = Fn16555(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.B2i32(l0 != 7)|base.B2i32(e <= 0) != 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	p = Fn17272(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 40
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	k = Fn17269(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	goto c
}
func Fn16575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, l, u, v, w, x, y, z, A, B, d, f, C, g int32
	var D, n, o, E, p, q, F, r, G, s, H, h, i, j, k int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	switch l0 - 7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		k = e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	*(*int32)(unsafe.Add(b, uint32(l2+i))) = h
	k = j
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	m.StepsLeft = a - 1
	x = Fn17100(m, w, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = A
	f = B
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	g = Fn16829(m, C)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	n = Fn16829(m, D)
	b = m.M
	a = m.StepsLeft
	if g != n {
		p = n
		goto h
	}
	o = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if E != 0 {
		d = d + o
		f = f + o
		goto g
	}
	p = g
h:
	if g-p != 0 {
		goto d
	}
	q = 1
	h = q
	i = 20
	j = q
	goto a
e:
	l = 0
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if v&6 == l {
		k = e
		goto c
	}
	h = l
	i = 4
	j = 1
	goto a
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, r, 8415218)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 524550, s, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = r
		i = 20
		j = 0
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn16576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, k, s, l, t, u, f, n, c, v, j, w, x, o, g, p int32
	var d, y, z, q, A, B, e, C, D, r, E, F, h, G, H, I int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	m.StepsLeft = a - 1
	k = Fn16638(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != 408 {
		goto g
	}
	m.StepsLeft = a - 1
	w = Fn16553(m, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if o == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if g == 0 {
		goto c
	}
	p = 0
	if g <= p {
		goto h
	}
	d = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[127])))
	if y == g {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[128])))
	if z == g {
		goto k
	}
	q = d + 16
	if q != 656 {
		d = q
		goto i
	}
	e = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	h = e
e:
	if h == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	G = Fn26283(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = G
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.StepsLeft = a
	return H
c:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = F
	goto e
m:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8714590)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 224, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
g:
	if k != 28 {
		goto m
	}
	m.StepsLeft = a - 1
	l = Fn16637(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)+36))
	f = u
o:
	if f == 0 {
		goto c
	}
	switch f - 1126 {
	case 0:
		n = 58555760
		goto f
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto t
	case 86:
		goto u
	case 87:
		goto v
	case 88:
		goto w
	case 89:
		goto x
	case 90:
		goto y
	case 91:
		goto z
	default:
	}
	switch f - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
t:
	c = 0
a:
	if c == 0 {
		goto D
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	j = v
E:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = j
	h = j
	goto e
n:
	f = 0
	goto o
f:
	c = n
	goto a
C:
	n = 58556124
	goto f
B:
	c = 58556096
	goto a
A:
	c = 58556068
	goto a
z:
	c = 58556040
	goto a
y:
	c = 58556012
	goto a
x:
	c = 58555984
	goto a
w:
	c = 58555956
	goto a
v:
	c = 58555928
	goto a
u:
	c = 58555900
	goto a
s:
	c = 58555872
	goto a
r:
	c = 58555844
	goto a
q:
	c = 58555816
	goto a
p:
	c = 58555788
	goto a
D:
	j = 0
	goto E
h:
	e = 0
	goto d
k:
	B = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[129])))
	e = B
	goto d
j:
	A = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[130])))
	e = A
	goto d
l:
	m.StepsLeft = a
	return 1
}
func Fn16741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, aQ, V, aR, x, i, W, X, Y, y, Z, aa, z int32
	var A, ab, ac, B, C, ad, D, E, ae, F, G, af, ag, ah, ai, aj int32
	var ak, al, am, aS, H, an, ao, I, ap, J, K, aq, L, N, ar, O int32
	var P, as, at, Q, au, av, aw, j, ax, k, c, aT, aU, aV, f, ay int32
	var az, R, l, aW, n, aA, o, aB, aC, aX, aD, aY, aE, aF, p, S int32
	var aZ, d, a0, a1, a2, a3, aG, aH, T, q, a4, r, aI, s, aJ, aK int32
	var a5, aL, a6, aM, aN, t, U, aO, g, h, a7, aP int32
	u = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = v - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aQ&4 != 0 {
		goto j
	}
	if v == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(aS+w<<2)))
	an = 0
	ao = 16
	I = int32(uint32(H) >> (uint(ao) % 32))
	if I != 0 {
		goto l
	}
	ap = an
m:
	if I != 0 {
		goto n
	}
	J = H
o:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto p
	}
	aq = 0
q:
	if K != 0 {
		goto r
	}
	L = J
s:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto t
	}
	ar = 0
u:
	if N != 0 {
		goto v
	}
	O = L
w:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto x
	}
	as = 0
y:
	if P != 0 {
		goto z
	}
	at = O
A:
	Q = w<<5 | base.B2i32(H != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
e:
	if l3 == 0 {
		goto f
	}
	if l2 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	av = l3 << 1
	if au != 0 {
		goto C
	}
	aw = av
D:
	j = aw
	ax = av
E:
	k = 0
	if base.B2i32(j < ax)|base.B2i32(Q < j) != 0 {
		aP = k
		goto F
	}
	m.StepsLeft = b - 1
	c = Fn17702(m, 1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aU = Fn15385(m, c, 58525292, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		g = k
		h = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto G
	}
	ay = 0
H:
	if ay == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto J
	}
	l = 1
K:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != aW {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA < n {
		p = l
		goto c
	}
	if aA <= n {
		goto L
	}
M:
	if R != 0 {
		goto N
	}
	aF = -1
O:
	p = aF
c:
	S = p
g:
	if 0 < S {
		goto P
	}
	d = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn15661(m, l4, c, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		g = k
		h = c
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn15395(m, l4, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		g = k
		h = c
		goto b
	}
	if d != 0 {
		goto Q
	}
	aG = 0
R:
	if aG == 0 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if T != 0 {
		goto T
	}
	q = 1
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != a4 {
		t = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI < r {
		t = q
		goto d
	}
	if aI <= r {
		goto V
	}
W:
	if T != 0 {
		goto X
	}
	aN = -1
Y:
	t = aN
d:
	U = t
i:
	if 0 <= U {
		goto h
	}
	g = 1
	h = c
b:
	m.StepsLeft = b - 1
	Fn15308(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aP = g
F:
	m.StepsLeft = b
	return aP
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < V {
		goto Z
	}
	al = u
aa:
	if v != 0 {
		goto ab
	}
	am = 0
ac:
	Q = am
	goto e
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	x = aR
	i = w
	W = u
	X = V
	Y = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto ae
	}
	y = -1
af:
	Z = 0
	aa = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(aa) % 32))
	if A != 0 {
		goto ag
	}
	ab = Z
ah:
	ac = 0
	if A != 0 {
		goto ai
	}
	B = z
aj:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto ak
	}
	ad = ac
al:
	if C != 0 {
		goto am
	}
	D = B
an:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto ao
	}
	ae = 0
ap:
	if E != 0 {
		goto aq
	}
	F = D
ar:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto as
	}
	af = 0
at:
	if G != 0 {
		goto au
	}
	ag = F
av:
	if i != 0 {
		goto aw
	}
	ah = ab | base.B2i32(z != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ax:
	ai = (y^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		x = x + 4
		i = i - aj
		W = ai
		X = ak
		Y = y
		goto ad
	}
	al = ai
	goto aa
ae:
	y = Y
	goto af
ag:
	ab = aa
	goto ah
ai:
	B = A
	goto aj
ak:
	ad = 8
	goto al
am:
	D = C
	goto an
ao:
	ae = 4
	goto ap
aq:
	F = E
	goto ar
as:
	af = 2
	goto at
au:
	ag = G
	goto av
aw:
	ah = Z
	goto ax
ab:
	am = al
	goto ac
k:
	Q = 0
	goto e
l:
	ap = ao
	goto m
n:
	J = I
	goto o
p:
	aq = 8
	goto q
r:
	L = K
	goto s
t:
	ar = 4
	goto u
v:
	O = N
	goto w
x:
	as = 2
	goto y
z:
	at = P
	goto A
f:
	aO = 0
	g = aO
	h = aO
	goto b
B:
	j = l2
	ax = l3 << 1
	goto E
C:
	aw = au
	goto D
a:
	m.StepsLeft = b
	return 0
G:
	ay = c
	goto H
I:
	if c != 0 {
		goto ay
	}
	az = base.B2i32(f != 0)
az:
	S = az
	goto g
ay:
	az = -1
	goto az
J:
	l = -1
	goto K
L:
	o = n<<2 - 4
	aB = n + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB - 1
	if aC <= 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aX+o)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(aY+o)))
	if uint32(aE) < uint32(aD) {
		p = l
		goto c
	}
	if uint32(aE) <= uint32(aD) {
		o = o - 4
		aB = aC
		goto aA
	}
	goto M
aB:
	S = 0
	goto g
N:
	aF = 1
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = aZ
	goto h
Q:
	aG = l4
	goto R
S:
	if l4 != 0 {
		goto aC
	}
	aH = base.B2i32(d != 0)
aD:
	U = aH
	goto i
aC:
	aH = -1
	goto aD
T:
	q = -1
	goto U
V:
	s = r<<2 - 4
	aJ = r + 1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = aJ - 1
	if aK <= 0 {
		goto aF
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aL = *(*int32)(unsafe.Add(a, uint32(a5+s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(a6+s)))
	if uint32(aM) < uint32(aL) {
		t = q
		goto d
	}
	if uint32(aM) <= uint32(aL) {
		s = s - 4
		aJ = aK
		goto aE
	}
	goto W
aF:
	U = 0
	goto i
X:
	aN = 1
	goto Y
}
func Fn16797(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, t, u, f, v, g, e, h, i, w, j, k, l, x, y int32
	var z, n, A, o, d, B, p, q, r int32
	c = 0
	if l0 == c {
		goto d
	}
	if l0 == 75670288 {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn17183(m, 75670456, 9680)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[131]))
	if z == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[132]))
	if uint32(n) <= 255 {
		goto f
	}
	o = 0
g:
	d = o
b:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	if B&1 != 0 {
		goto h
	}
	p = d
i:
	if d != 0 {
		goto j
	}
	q = p
k:
	if l0 == q {
		goto l
	}
	r = 8422952
m:
	m.StepsLeft = a
	return r
d:
	m.StepsLeft = a - 1
	s = Fn17183(m, 75670456, 9680)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = c
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[131]))
	if u == 0 {
		e = c
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[132]))
	if uint32(f) <= 255 {
		goto n
	}
	g = 0
o:
	e = g
c:
	h = 8423017
	i = 8422980
	w = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	if w&1 != 0 {
		goto p
	}
	j = i
q:
	if e != 0 {
		goto r
	}
	k = j
s:
	if e == 75670288 {
		goto t
	}
	l = k
u:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
n:
	v = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[133])))
	g = v
	goto o
p:
	j = h
	goto q
r:
	k = i
	goto s
t:
	l = h
	goto u
e:
	m.StepsLeft = a
	return 8423017
f:
	A = *(*int32)(unsafe.Add(b, uint32(n<<3)+uint32(_consts[133])))
	o = A
	goto g
h:
	p = 75670288
	goto i
j:
	q = d
	goto k
l:
	r = 8422980
	goto m
}
func Fn16848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, g, e, o, p, q, aE, aF, aG, I, aH, r, c, aI, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X int32
	var Y, Z, aa, ab, v, w, x, aJ, aK, aL, i, ac, ad, aM, aN, j int32
	var ae, af, ag, ah, ai, k, aO, aP, aQ, f, y, aj, aR, z, d, aS int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, A, B, aw, l int32
	var C, ax, ay, az, aA, aB, D, E, F, aT, aU, aV, n, G, aC, H int32
	var aW, aX int32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ah = l1
	ai = l2
	k = l3
d:
	if k != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	o = l1
	p = l2
	q = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = g + 12
	aH = m.G0
	r = 16
	c = aH - r
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	S = 8
	T = 24
	U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	s = p
	t = o
	W = 1073741824
	h = aI & 7
	u = 0
	X = U
	Y = V
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	v = u
	w = X
	x = Y
j:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aL)
	i = 1
	ac = (h + i) & 7
	ad = W - i
	if ad != 0 {
		s = s + i
		t = t + i
		W = ad
		h = ac
		u = v
		X = w
		Y = x
		goto h
	}
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = x
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	m.G0 = c + 16
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	j = 1073741824
	ae = o + j
	af = p + j
	ag = q - j
	if q < j {
		o = ae
		p = af
		q = ag
		goto g
	}
	ah = ae
	ai = af
	k = ag
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	Z = 1
	m.StepsLeft = b - 1
	Fn16292(m, c, aG, Z)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	v = u + Z
	w = ab
	x = aa
	goto j
e:
	m.StepsLeft = b - 1
	aO = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	y = 8
	aj = g + y
	aR = m.G0
	z = 16
	d = aR - z
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
	as = 24
	at = an | am<<(uint(y)%32) | al<<(uint(z)%32) | ak<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	au = ar | aq<<(uint(y)%32) | ap<<(uint(z)%32) | ao<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = aS & 7
	if k == 0 {
		H = av
		goto b
	}
	A = ai
	B = ah
	aw = k
	l = av
	C = 0
	ax = at
	ay = au
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	D = C
	E = ax
	F = ay
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aV)
	n = 1
	G = (l + n) & 7
	aC = aw - n
	if aC != 0 {
		A = A + n
		B = B + n
		aw = aC
		l = G
		C = D
		ax = E
		ay = F
		goto l
	}
	if D == 0 {
		H = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	H = G
b:
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	m.G0 = d + 16
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn16394(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
m:
	az = 1
	m.StepsLeft = b - 1
	Fn16292(m, d, aQ, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	D = C + az
	E = aB
	F = aA
	goto n
}
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, g, e, v, w, x, aR, aS, aT, O, aU, c, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, y, z, ad, l, ae, af int32
	var A, B, n, ag, ah, C, h, i, D, aV, aW, aX, o, E, ai, aj int32
	var aY, ak, aZ, al, a0, a1, a2, a3, F, a4, a5, p, am, an, ao, ap int32
	var aq, q, a6, a7, a8, f, ar, a9, d, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, G, H, aH, r, aI, aJ, I, J int32
	var s, aK, aL, K, j, k, L, ba, bb, bc, t, N, aM, aN, bd, aO int32
	var be, aP, bf, bg, bh, bi, u, bj, bk int32
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto d
	}
	ap = l1
	aq = l2
	q = l3
e:
	if q != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
d:
	e = l0 + 32
	v = l1
	w = l2
	x = l3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aR = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	O = g + 12
	aU = m.G0
	c = aU - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 0 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 16
	Z = 24
	aa = 8
	ab = Q | (S<<(uint(Y)%32) | T<<(uint(Z)%32) | R<<(uint(aa)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	ac = U | (W<<(uint(Y)%32) | X<<(uint(Z)%32) | V<<(uint(aa)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	y = w
	z = v
	ad = 1073741824
	l = P & 7
	ae = ab
	af = ac
	A = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto k
	}
	h = ae
	i = af
	D = A
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aX)
	o = 1
	E = (l + o) & 7
	ai = ad - o
	if ai != 0 {
		y = y + o
		z = z + o
		ad = ai
		l = E
		ae = h
		af = i
		A = D
		goto j
	}
	if D == 0 {
		F = E
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aY = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aY)
	ak = 16
	aZ = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aZ)
	al = 24
	a0 = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a1)
	a2 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a2)
	a3 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a3)
	F = E
c:
	*(*int32)(unsafe.Add(a, uint32(O))) = F
	m.G0 = c + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	p = 1073741824
	am = v + p
	an = w + p
	ao = x - p
	if x < p {
		v = am
		w = an
		x = ao
		goto h
	}
	ap = am
	aq = an
	q = ao
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	F = -1
	goto c
k:
	m.StepsLeft = b - 1
	Fn16863(m, c, aT)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	ag = 8
	ah = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, ag) | base.I32_rotr(B, ah)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, ag) | base.I32_rotr(C, ah)&n
	h = C
	i = B
	D = A + 1
	goto l
f:
	m.StepsLeft = b - 1
	a6 = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	ar = g + 8
	a9 = m.G0
	d = a9 - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 0 {
		goto m
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	aB = 16
	aC = 24
	aD = 8
	aE = at | (av<<(uint(aB)%32) | aw<<(uint(aC)%32) | au<<(uint(aD)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	aF = ax | (az<<(uint(aB)%32) | aA<<(uint(aC)%32) | ay<<(uint(aD)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	aG = as & 7
	if q == 0 {
		u = aG
		goto b
	}
	G = aq
	H = ap
	aH = q
	r = aG
	aI = aE
	aJ = aF
	I = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto o
	}
	j = aI
	k = aJ
	L = I
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bc = ba ^ bb
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bc)
	t = 1
	N = (r + t) & 7
	aM = aH - t
	if aM != 0 {
		G = G + t
		H = H + t
		aH = aM
		r = N
		aI = j
		aJ = k
		I = L
		goto n
	}
	if L == 0 {
		u = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aN = 8
	bd = int32(uint32(j) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bd)
	aO = 16
	be = int32(uint32(j) >> (uint(aO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(be)
	aP = 24
	bf = int32(uint32(j) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bh)
	bi = int32(uint32(k) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bi)
	u = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	m.G0 = d + 16
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn16394(m, l0, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
m:
	u = -1
	goto b
o:
	m.StepsLeft = b - 1
	Fn16863(m, d, a8)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aK = 8
	aL = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aK) | base.I32_rotr(J, aL)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aK) | base.I32_rotr(K, aL)&s
	j = K
	k = J
	L = I + 1
	goto p
}
func Fn16875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, g, p, q, r, s, t, u, d, i, j, k, l int32
	var n, h, v, w, x, y, z, A int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	l = l1
	n = l2
	h = l3
d:
	if h != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	e = l1
	f = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn16393(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn17654(m, f, e, 1073741824, r, l0+32, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 1073741824
	i = e + d
	j = f + d
	k = g - d
	if g < d {
		e = i
		f = j
		g = k
		goto f
	}
	l = i
	n = j
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	v = Fn16393(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	x = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn17654(m, n, l, h, x, l0+32, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16394(m, l0, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, q, ac, Y, ad, ae, af, Z, b, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, r, f, d, aB, g, aC, h int32
	var aD, i, j, aE, aF, aG, s, aH, aI, aJ, aK, t, aL, aM, aN, aO int32
	var u, aP, aQ, aR, aS, v, aT, aU, aV, aW, w, aX, aY, aZ, a0, x int32
	var a1, a2, a3, a4, y, a5, a6, a7, a8, z, a9, ba, bb, bc, A, bd int32
	var be, bf, bg, B, bh, bi, bj, bk, C, bl, bm, bn, bo, D, bp, bq int32
	var br, bs, E, bt, bu, bv, bw, F, bx, by, bz, bA, G, bB, bC, bD int32
	var bE, bF, bG, aa, c, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, H, k, e, bX, l, bY, n, bZ, o, p, b0 int32
	var b1, b2, I, b3, b4, b5, b6, J, b7, b8, b9, ca, K, cb, cc, cd int32
	var ce, L, cf, cg, ch, ci, N, cj, ck, cl, cm, O, cn, co, cp, cq int32
	var P, cr, cs, ct, cu, Q, cv, cw, cx, cy, R, cz, cA, cB, cC, S int32
	var cD, cE, cF, cG, T, cH, cI, cJ, cK, U, cL, cM, cN, cO, V, cP int32
	var cQ, cR, cS, W, cT, cU, cV, cW, X, cX, cY, cZ, c0, c1, c2, ag int32
	var ab, ah, ai, aj int32
	ak = m.G0
	q = ak - 16
	m.G0 = q
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 16711935
	ad = 8
	ae = 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_rotr(ac&Y, ad) | base.I32_rotr(ac, ae)&Y
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_rotr(af&Y, ad) | base.I32_rotr(af, ae)&Y
	if l3 != 0 {
		Z = q + 8
		b = l2 + 72
		al = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		am = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		an = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		ao = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		ap = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		aq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		ar = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		as = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		at = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		au = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		az = *(*int32)(unsafe.Add(a, uint32(l2)))
		aA = *(*int32)(unsafe.Add(a, uint32(Z)))
		r = az ^ aA
		f = 14
		d = 1020
		aB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&d)+1024))
		g = 22
		aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(g)%32))&d)))
		h = 6
		aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(h)%32))&d)+2048))
		i = 255
		j = 2
		aE = *(*int32)(unsafe.Add(a, uint32(b+r&i<<(uint(j)%32))+3072))
		aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		aG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
		s = aB + aC ^ aD + aE ^ (aF ^ aG)
		aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&d)+1024))
		aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(g)%32))&d)))
		aJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(h)%32))&d)+2048))
		aK = *(*int32)(unsafe.Add(a, uint32(b+s&i<<(uint(j)%32))+3072))
		t = ay ^ (aH + aI ^ aJ + aK) ^ r
		aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&d)+1024))
		aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(g)%32))&d)))
		aN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(h)%32))&d)+2048))
		aO = *(*int32)(unsafe.Add(a, uint32(b+t&i<<(uint(j)%32))+3072))
		u = ax ^ (aL + aM ^ aN + aO) ^ s
		aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&d)+1024))
		aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(g)%32))&d)))
		aR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(h)%32))&d)+2048))
		aS = *(*int32)(unsafe.Add(a, uint32(b+u&i<<(uint(j)%32))+3072))
		v = aw ^ (aP + aQ ^ aR + aS) ^ t
		aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&d)+1024))
		aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(g)%32))&d)))
		aV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(h)%32))&d)+2048))
		aW = *(*int32)(unsafe.Add(a, uint32(b+v&i<<(uint(j)%32))+3072))
		w = av ^ (aT + aU ^ aV + aW) ^ u
		aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&d)+1024))
		aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&d)))
		aZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(h)%32))&d)+2048))
		a0 = *(*int32)(unsafe.Add(a, uint32(b+w&i<<(uint(j)%32))+3072))
		x = au ^ (aX + aY ^ aZ + a0) ^ v
		a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&d)+1024))
		a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&d)))
		a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(h)%32))&d)+2048))
		a4 = *(*int32)(unsafe.Add(a, uint32(b+x&i<<(uint(j)%32))+3072))
		y = at ^ (a1 + a2 ^ a3 + a4) ^ w
		a5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&d)+1024))
		a6 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&d)))
		a7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(h)%32))&d)+2048))
		a8 = *(*int32)(unsafe.Add(a, uint32(b+y&i<<(uint(j)%32))+3072))
		z = as ^ (a5 + a6 ^ a7 + a8) ^ x
		a9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(f)%32))&d)+1024))
		ba = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&d)))
		bb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(h)%32))&d)+2048))
		bc = *(*int32)(unsafe.Add(a, uint32(b+z&i<<(uint(j)%32))+3072))
		A = ar ^ (a9 + ba ^ bb + bc) ^ y
		bd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(f)%32))&d)+1024))
		be = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&d)))
		bf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(h)%32))&d)+2048))
		bg = *(*int32)(unsafe.Add(a, uint32(b+A&i<<(uint(j)%32))+3072))
		B = aq ^ (bd + be ^ bf + bg) ^ z
		bh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(f)%32))&d)+1024))
		bi = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&d)))
		bj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(h)%32))&d)+2048))
		bk = *(*int32)(unsafe.Add(a, uint32(b+B&i<<(uint(j)%32))+3072))
		C = ap ^ (bh + bi ^ bj + bk) ^ A
		bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(f)%32))&d)+1024))
		bm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(g)%32))&d)))
		bn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(h)%32))&d)+2048))
		bo = *(*int32)(unsafe.Add(a, uint32(b+C&i<<(uint(j)%32))+3072))
		D = ao ^ (bl + bm ^ bn + bo) ^ B
		bp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(f)%32))&d)+1024))
		bq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(g)%32))&d)))
		br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(h)%32))&d)+2048))
		bs = *(*int32)(unsafe.Add(a, uint32(b+D&i<<(uint(j)%32))+3072))
		E = an ^ (bp + bq ^ br + bs) ^ C
		bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(f)%32))&d)+1024))
		bu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(g)%32))&d)))
		bv = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(h)%32))&d)+2048))
		bw = *(*int32)(unsafe.Add(a, uint32(b+E&i<<(uint(j)%32))+3072))
		F = am ^ (bt + bu ^ bv + bw) ^ D
		bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(f)%32))&d)+1024))
		by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(g)%32))&d)))
		bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(h)%32))&d)+2048))
		bA = *(*int32)(unsafe.Add(a, uint32(b+F&i<<(uint(j)%32))+3072))
		G = al ^ (bx + by ^ bz + bA) ^ E
		bB = *(*int32)(unsafe.Add(a, uint32(b+G&i<<(uint(j)%32))+3072))
		bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(h)%32))&d)+2048))
		bD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(f)%32))&d)+1024))
		bE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(g)%32))&d)))
		bF = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		bG = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		*(*int32)(unsafe.Add(a, uint32(Z))) = bG ^ G
		*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bF ^ (bB + (bC ^ (bE + bD))) ^ F
	} else {
		aa = q + 8
		c = l2 + 72
		bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		bI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		bL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		bM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		bN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		bO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		bP = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		bQ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		bR = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		bS = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		bT = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		bU = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		bV = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		bW = *(*int32)(unsafe.Add(a, uint32(aa)))
		H = bV ^ bW
		k = 14
		e = 1020
		bX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(k)%32))&e)+1024))
		l = 22
		bY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(l)%32))&e)))
		n = 6
		bZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(n)%32))&e)+2048))
		o = 255
		p = 2
		b0 = *(*int32)(unsafe.Add(a, uint32(c+H&o<<(uint(p)%32))+3072))
		b1 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		b2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		I = bX + bY ^ bZ + b0 ^ (b1 ^ b2)
		b3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(k)%32))&e)+1024))
		b4 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(l)%32))&e)))
		b5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(n)%32))&e)+2048))
		b6 = *(*int32)(unsafe.Add(a, uint32(c+I&o<<(uint(p)%32))+3072))
		J = bU ^ (b3 + b4 ^ b5 + b6) ^ H
		b7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(k)%32))&e)+1024))
		b8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(l)%32))&e)))
		b9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(n)%32))&e)+2048))
		ca = *(*int32)(unsafe.Add(a, uint32(c+J&o<<(uint(p)%32))+3072))
		K = bT ^ (b7 + b8 ^ b9 + ca) ^ I
		cb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(k)%32))&e)+1024))
		cc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(l)%32))&e)))
		cd = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(n)%32))&e)+2048))
		ce = *(*int32)(unsafe.Add(a, uint32(c+K&o<<(uint(p)%32))+3072))
		L = bS ^ (cb + cc ^ cd + ce) ^ J
		cf = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(k)%32))&e)+1024))
		cg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(l)%32))&e)))
		ch = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(n)%32))&e)+2048))
		ci = *(*int32)(unsafe.Add(a, uint32(c+L&o<<(uint(p)%32))+3072))
		N = bR ^ (cf + cg ^ ch + ci) ^ K
		cj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(k)%32))&e)+1024))
		ck = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(l)%32))&e)))
		cl = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(n)%32))&e)+2048))
		cm = *(*int32)(unsafe.Add(a, uint32(c+N&o<<(uint(p)%32))+3072))
		O = bQ ^ (cj + ck ^ cl + cm) ^ L
		cn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(k)%32))&e)+1024))
		co = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(l)%32))&e)))
		cp = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(n)%32))&e)+2048))
		cq = *(*int32)(unsafe.Add(a, uint32(c+O&o<<(uint(p)%32))+3072))
		P = bP ^ (cn + co ^ cp + cq) ^ N
		cr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(k)%32))&e)+1024))
		cs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(l)%32))&e)))
		ct = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(n)%32))&e)+2048))
		cu = *(*int32)(unsafe.Add(a, uint32(c+P&o<<(uint(p)%32))+3072))
		Q = bO ^ (cr + cs ^ ct + cu) ^ O
		cv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(k)%32))&e)+1024))
		cw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)))
		cx = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(n)%32))&e)+2048))
		cy = *(*int32)(unsafe.Add(a, uint32(c+Q&o<<(uint(p)%32))+3072))
		R = bN ^ (cv + cw ^ cx + cy) ^ P
		cz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(k)%32))&e)+1024))
		cA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(l)%32))&e)))
		cB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(n)%32))&e)+2048))
		cC = *(*int32)(unsafe.Add(a, uint32(c+R&o<<(uint(p)%32))+3072))
		S = bM ^ (cz + cA ^ cB + cC) ^ Q
		cD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(k)%32))&e)+1024))
		cE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(l)%32))&e)))
		cF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(n)%32))&e)+2048))
		cG = *(*int32)(unsafe.Add(a, uint32(c+S&o<<(uint(p)%32))+3072))
		T = bL ^ (cD + cE ^ cF + cG) ^ R
		cH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(k)%32))&e)+1024))
		cI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(l)%32))&e)))
		cJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(n)%32))&e)+2048))
		cK = *(*int32)(unsafe.Add(a, uint32(c+T&o<<(uint(p)%32))+3072))
		U = bK ^ (cH + cI ^ cJ + cK) ^ S
		cL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(k)%32))&e)+1024))
		cM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(l)%32))&e)))
		cN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(n)%32))&e)+2048))
		cO = *(*int32)(unsafe.Add(a, uint32(c+U&o<<(uint(p)%32))+3072))
		V = bJ ^ (cL + cM ^ cN + cO) ^ T
		cP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(k)%32))&e)+1024))
		cQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(l)%32))&e)))
		cR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(n)%32))&e)+2048))
		cS = *(*int32)(unsafe.Add(a, uint32(c+V&o<<(uint(p)%32))+3072))
		W = bI ^ (cP + cQ ^ cR + cS) ^ U
		cT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(k)%32))&e)+1024))
		cU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(l)%32))&e)))
		cV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(n)%32))&e)+2048))
		cW = *(*int32)(unsafe.Add(a, uint32(c+W&o<<(uint(p)%32))+3072))
		X = bH ^ (cT + cU ^ cV + cW) ^ V
		cX = *(*int32)(unsafe.Add(a, uint32(c+X&o<<(uint(p)%32))+3072))
		cY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(n)%32))&e)+2048))
		cZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(k)%32))&e)+1024))
		c0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(l)%32))&e)))
		c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = c2 ^ X
		*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c1 ^ (cX + (cY ^ (c0 + cZ))) ^ W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = 16711935
	ah = 8
	ai = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(ag&ab, ah) | base.I32_rotr(ag, ai)&ab
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(aj&ab, ah) | base.I32_rotr(aj, ai)&ab
	m.G0 = q + 16
	return
}
func Fn16901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, e, u, v, w, aO, aP, aQ, P, aR, x, c, aS, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l int32
	var A, B, n, af, ag, C, h, i, D, aT, aU, aV, o, ah, ai, aj int32
	var aW, ak, aX, al, aY, aZ, a0, a1, a2, a3, p, am, an, ao, ap, aq int32
	var q, a4, a5, a6, f, E, ar, a7, F, d, a8, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, G, H, aE, aF, aG, r, I, J, s int32
	var aH, aI, K, j, k, L, a9, ba, bb, t, N, aJ, aK, bc, aL, bd int32
	var aM, be, bf, bg, bh, O, bi, bj int32
	aN = m.G0
	g = aN - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ap = l1
	aq = l2
	q = l3
d:
	if q != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	u = l1
	v = l2
	w = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = g + 12
	aR = m.G0
	x = 16
	c = aR - x
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 24
	Z = 8
	aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	y = v
	z = u
	ac = 1073741824
	ad = aa
	ae = ab
	l = aS & 7
	A = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	h = ad
	i = ae
	D = A
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	o = 1
	ah = (l + o) & 7
	ai = ac - o
	if ai != 0 {
		y = y + o
		z = z + o
		ac = ai
		ad = h
		ae = i
		l = ah
		A = D
		goto h
	}
	if D == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aW = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aW)
	ak = 16
	aX = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aX)
	al = 24
	aY = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aY)
	aZ = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aZ)
	a0 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a1)
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	m.G0 = c + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = 1073741824
	am = u + p
	an = v + p
	ao = w - p
	if w < p {
		u = am
		v = an
		w = ao
		goto g
	}
	ap = am
	aq = an
	q = ao
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn16891(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
	h = C
	i = B
	D = A + 1
	goto j
e:
	m.StepsLeft = b - 1
	a4 = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	E = 8
	ar = g + E
	a7 = m.G0
	F = 16
	d = a7 - F
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
	aA = 24
	aB = as | (au<<(uint(F)%32) | av<<(uint(aA)%32) | at<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = aw | (ay<<(uint(F)%32) | az<<(uint(aA)%32) | ax<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = a8 & 7
	if q == 0 {
		O = aD
		goto b
	}
	G = aq
	H = ap
	aE = q
	aF = aB
	aG = aC
	r = aD
	I = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto m
	}
	j = aF
	k = aG
	L = I
n:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bb)
	t = 1
	N = (r + t) & 7
	aJ = aE - t
	if aJ != 0 {
		G = G + t
		H = H + t
		aE = aJ
		aF = j
		aG = k
		r = N
		I = L
		goto l
	}
	if L == 0 {
		O = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aK = 8
	bc = int32(uint32(j) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bc)
	aL = 16
	bd = int32(uint32(j) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bd)
	aM = 24
	be = int32(uint32(j) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(be)
	bf = int32(uint32(k) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bh)
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	m.G0 = d + 16
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn16394(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn16891(m, d, a6)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aH = 8
	aI = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aH) | base.I32_rotr(J, aI)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aH) | base.I32_rotr(K, aI)&s
	j = K
	k = J
	L = I + 1
	goto n
}
func Fn16909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, q, aq, r, ar, as, at, s, au, a5, a6, t, d, b, a7, a8 int32
	var a9, ba, bb, bc, e, bd, f, g, be, h, bf, av, bg, bh, u, bi int32
	var bj, bk, bl, aw, bm, v, bn, bo, bp, bq, ax, br, bs, w, bt, bu int32
	var bv, bw, ay, bx, by, x, bz, bA, bB, bC, az, bD, y, bE, bF, bG int32
	var bH, aA, bI, bJ, z, bK, bL, bM, bN, aB, bO, bP, A, bQ, bR, bS int32
	var bT, aC, bU, B, bV, bW, bX, bY, aD, bZ, b0, C, b1, b2, b3, b4 int32
	var aE, b5, b6, D, b7, b8, b9, ca, am, cb, E, cc, cd, ce, cf, an int32
	var cg, ch, ci, F, G, i, cj, ck, H, cl, I, J, cm, K, cn, aF int32
	var co, cp, L, cq, cr, cs, ct, aG, cu, N, cv, cw, cx, cy, aH, cz int32
	var cA, O, cB, cC, cD, cE, aI, aJ, P, ao, aK, cF, cG, cH, Q, R int32
	var j, cI, cJ, S, cK, T, U, cL, V, cM, aL, cN, W, cO, cP, cQ int32
	var cR, aM, cS, cT, X, cU, cV, cW, cX, aN, cY, cZ, Y, c0, c1, c2 int32
	var c3, ap, aO, c4, c5, c6, c7, c8, c9, da, Z, k, c, db, l, n int32
	var dc, o, dd, p, de, aP, df, dg, aa, dh, di, dj, dk, aQ, dl, dm int32
	var ab, dn, do, dp, dq, aR, dr, ac, ds, dt, du, dv, aS, dw, dx, ad int32
	var dy, dz, dA, dB, aT, dC, dD, ae, dE, dF, dG, dH, aU, dI, af, dJ int32
	var dK, dL, dM, aV, dN, dO, ag, dP, dQ, dR, dS, aW, dT, dU, ah, dV int32
	var dW, dX, dY, aX, dZ, ai, d0, d1, d2, d3, aY, d4, d5, aj, d6, d7 int32
	var d8, d9, aZ, ak, ea, eb, ec, ed, a0, al, a1, a2, a3 int32
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 16711935
	ar = 8
	as = 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_rotr(aq&r, ar) | base.I32_rotr(aq, as)&r
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_rotr(at&r, ar) | base.I32_rotr(at, as)&r
	if l3 != 0 {
		s = q + 8
		au = *(*int32)(unsafe.Add(a, uint32(s)+4))
		a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
		a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		t = base.I32_rotl(au+a5, a6)
		d = 6
		b = 1020
		a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[135])))
		a8 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
		a9 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		ba = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		bb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bc = *(*int32)(unsafe.Add(a, uint32(s)))
		e = 14
		bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[136])))
		f = 255
		g = 2
		be = *(*int32)(unsafe.Add(a, uint32(t&f<<(uint(g)%32))+uint32(_consts[137])))
		h = 22
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[138])))
		av = bc ^ (bd + (be ^ a7 - bf))
		bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		u = base.I32_rotl(av^bg, bh)
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bl = *(*int32)(unsafe.Add(a, uint32(u&f<<(uint(g)%32))+uint32(_consts[137])))
		aw = au ^ (bi ^ (bj + (bk - bl)))
		bm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		v = base.I32_rotl(bb-aw, bm)
		bn = *(*int32)(unsafe.Add(a, uint32(v&f<<(uint(g)%32))+uint32(_consts[137])))
		bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[136])))
		ax = bn + bo ^ bp - bq ^ av
		br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		w = base.I32_rotl(ax+br, bs)
		bt = *(*int32)(unsafe.Add(a, uint32(w&f<<(uint(g)%32))+uint32(_consts[137])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[136])))
		ay = bt ^ bu - bv + bw ^ aw
		bx = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		by = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		x = base.I32_rotl(ay^bx, by)
		bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bC = *(*int32)(unsafe.Add(a, uint32(x&f<<(uint(g)%32))+uint32(_consts[137])))
		az = bz ^ (bA + (bB - bC)) ^ ax
		bD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		y = base.I32_rotl(ba-az, bD)
		bE = *(*int32)(unsafe.Add(a, uint32(y&f<<(uint(g)%32))+uint32(_consts[137])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aA = bE + bF ^ bG - bH ^ ay
		bI = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		bJ = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		z = base.I32_rotl(aA+bI, bJ)
		bK = *(*int32)(unsafe.Add(a, uint32(z&f<<(uint(g)%32))+uint32(_consts[137])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aB = bK ^ bL - bM + bN ^ az
		bO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		bP = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		A = base.I32_rotl(aB^bO, bP)
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bT = *(*int32)(unsafe.Add(a, uint32(A&f<<(uint(g)%32))+uint32(_consts[137])))
		aC = bQ ^ (bR + (bS - bT)) ^ aA
		bU = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		B = base.I32_rotl(a9-aC, bU)
		bV = *(*int32)(unsafe.Add(a, uint32(B&f<<(uint(g)%32))+uint32(_consts[137])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aD = bV + bW ^ bX - bY ^ aB
		bZ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		b0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		C = base.I32_rotl(aD+bZ, b0)
		b1 = *(*int32)(unsafe.Add(a, uint32(C&f<<(uint(g)%32))+uint32(_consts[137])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[135])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[138])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aE = b1 ^ b2 - b3 + b4 ^ aC
		b5 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		b6 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		D = base.I32_rotl(aE^b5, b6)
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[136])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[138])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[135])))
		ca = *(*int32)(unsafe.Add(a, uint32(D&f<<(uint(g)%32))+uint32(_consts[137])))
		am = b7 ^ (b8 + (b9 - ca)) ^ aD
		cb = *(*int32)(unsafe.Add(a, uint32(l2)+92))
		E = base.I32_rotl(a8-am, cb)
		cc = *(*int32)(unsafe.Add(a, uint32(E&f<<(uint(g)%32))+uint32(_consts[137])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[135])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&b)+uint32(_consts[138])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[136])))
		an = cc + cd ^ ce - cf ^ aE
		cg = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		if cg != 0 {
			aI = am
			aJ = an
		} else {
			ch = *(*int32)(unsafe.Add(a, uint32(l2)+96))
			ci = *(*int32)(unsafe.Add(a, uint32(l2)+100))
			F = base.I32_rotl(ch+an, ci)
			G = 6
			i = 1020
			cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(G)%32))&i)+uint32(_consts[135])))
			ck = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			H = 14
			cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(H)%32))&i)+uint32(_consts[136])))
			I = 255
			J = 2
			cm = *(*int32)(unsafe.Add(a, uint32(F&I<<(uint(J)%32))+uint32(_consts[137])))
			K = 22
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(K)%32))&i)+uint32(_consts[138])))
			aF = cl + (cm ^ cj - cn) ^ am
			co = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cp = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			L = base.I32_rotl(aF^co, cp)
			cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(H)%32))&i)+uint32(_consts[136])))
			cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(G)%32))&i)+uint32(_consts[135])))
			ct = *(*int32)(unsafe.Add(a, uint32(L&I<<(uint(J)%32))+uint32(_consts[137])))
			aG = an ^ (cq ^ (cr + (cs - ct)))
			cu = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			N = base.I32_rotl(ck-aG, cu)
			cv = *(*int32)(unsafe.Add(a, uint32(N&I<<(uint(J)%32))+uint32(_consts[137])))
			cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(G)%32))&i)+uint32(_consts[135])))
			cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(H)%32))&i)+uint32(_consts[136])))
			aH = cv + cw ^ cx - cy ^ aF
			cz = *(*int32)(unsafe.Add(a, uint32(l2)+120))
			cA = *(*int32)(unsafe.Add(a, uint32(l2)+124))
			O = base.I32_rotl(aH+cz, cA)
			cB = *(*int32)(unsafe.Add(a, uint32(O&I<<(uint(J)%32))+uint32(_consts[137])))
			cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(G)%32))&i)+uint32(_consts[135])))
			cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(H)%32))&i)+uint32(_consts[136])))
			aI = aH
			aJ = cB ^ cC - cD + cE ^ aG
		}
		*(*int32)(unsafe.Add(a, uint32(s))) = aJ
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = aI
	} else {
		P = q + 8
		ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
		aK = *(*int32)(unsafe.Add(a, uint32(P)))
		cF = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		if cF == 0 {
			cG = *(*int32)(unsafe.Add(a, uint32(l2)+120))
			cH = *(*int32)(unsafe.Add(a, uint32(l2)+124))
			Q = base.I32_rotl(cG+ao, cH)
			R = 6
			j = 1020
			cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cJ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			S = 14
			cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&j)+uint32(_consts[136])))
			T = 255
			U = 2
			cL = *(*int32)(unsafe.Add(a, uint32(Q&T<<(uint(U)%32))+uint32(_consts[137])))
			V = 22
			cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(V)%32))&j)+uint32(_consts[138])))
			aL = cK + (cL ^ cI - cM) ^ aK
			cN = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			W = base.I32_rotl(cJ-aL, cN)
			cO = *(*int32)(unsafe.Add(a, uint32(W&T<<(uint(U)%32))+uint32(_consts[137])))
			cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&j)+uint32(_consts[138])))
			cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&j)+uint32(_consts[136])))
			aM = ao ^ (cO + cP ^ cQ - cR)
			cS = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cT = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			X = base.I32_rotl(aM^cS, cT)
			cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&j)+uint32(_consts[136])))
			cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(V)%32))&j)+uint32(_consts[138])))
			cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cX = *(*int32)(unsafe.Add(a, uint32(X&T<<(uint(U)%32))+uint32(_consts[137])))
			aN = cU ^ (cV + (cW - cX)) ^ aL
			cY = *(*int32)(unsafe.Add(a, uint32(l2)+96))
			cZ = *(*int32)(unsafe.Add(a, uint32(l2)+100))
			Y = base.I32_rotl(aN+cY, cZ)
			c0 = *(*int32)(unsafe.Add(a, uint32(Y&T<<(uint(U)%32))+uint32(_consts[137])))
			c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(R)%32))&j)+uint32(_consts[135])))
			c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&j)+uint32(_consts[138])))
			c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(S)%32))&j)+uint32(_consts[136])))
			ap = c0 ^ c1 - c2 + c3 ^ aM
			aO = aN
		} else {
			ap = ao
			aO = aK
		}
		c4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
		c6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		c7 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		c8 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		c9 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
		da = *(*int32)(unsafe.Add(a, uint32(l2)+92))
		Z = base.I32_rotl(c9-ap, da)
		k = 6
		c = 1020
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(k)%32))&c)+uint32(_consts[135])))
		l = 255
		n = 2
		dc = *(*int32)(unsafe.Add(a, uint32(Z&l<<(uint(n)%32))+uint32(_consts[137])))
		o = 22
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(o)%32))&c)+uint32(_consts[138])))
		p = 14
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aP = aO ^ (db + dc ^ dd - de)
		df = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		dg = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		aa = base.I32_rotl(aP^df, dg)
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(p)%32))&c)+uint32(_consts[136])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dk = *(*int32)(unsafe.Add(a, uint32(aa&l<<(uint(n)%32))+uint32(_consts[137])))
		aQ = ap ^ (dh ^ (di + (dj - dk)))
		dl = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		dm = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		ab = base.I32_rotl(aQ+dl, dm)
		dn = *(*int32)(unsafe.Add(a, uint32(ab&l<<(uint(n)%32))+uint32(_consts[137])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aR = dn ^ do - dp + dq ^ aP
		dr = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		ac = base.I32_rotl(c8-aR, dr)
		ds = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[137])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(k)%32))&c)+uint32(_consts[135])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aS = ds + dt ^ du - dv ^ aQ
		dw = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		dx = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		ad = base.I32_rotl(aS^dw, dx)
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&c)+uint32(_consts[136])))
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dB = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[137])))
		aT = dy ^ (dz + (dA - dB)) ^ aR
		dC = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		dD = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		ae = base.I32_rotl(aT+dC, dD)
		dE = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[137])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aU = dE ^ dF - dG + dH ^ aS
		dI = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		af = base.I32_rotl(c7-aU, dI)
		dJ = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[137])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aV = dJ + dK ^ dL - dM ^ aT
		dN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		dO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		ag = base.I32_rotl(aV^dN, dO)
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&c)+uint32(_consts[136])))
		dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dS = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[137])))
		aW = dP ^ (dQ + (dR - dS)) ^ aU
		dT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		dU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		ah = base.I32_rotl(aW+dT, dU)
		dV = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[137])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aX = dV ^ dW - dX + dY ^ aV
		dZ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		ai = base.I32_rotl(c6-aX, dZ)
		d0 = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[137])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&c)+uint32(_consts[135])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&c)+uint32(_consts[138])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aY = d0 + d1 ^ d2 - d3 ^ aW
		d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		d5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		aj = base.I32_rotl(aY^d4, d5)
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&c)+uint32(_consts[136])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&c)+uint32(_consts[138])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&c)+uint32(_consts[135])))
		d9 = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[137])))
		aZ = d6 ^ (d7 + (d8 - d9)) ^ aX
		*(*int32)(unsafe.Add(a, uint32(P)+4)) = aZ
		ak = base.I32_rotl(aZ+c5, c4)
		ea = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[137])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&c)+uint32(_consts[135])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&c)+uint32(_consts[138])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&c)+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(P))) = ea ^ eb - ec + ed ^ aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = 16711935
	a1 = 8
	a2 = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(a0&al, a1) | base.I32_rotr(a0, a2)&al
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(a3&al, a1) | base.I32_rotr(a3, a2)&al
	m.G0 = q + 16
	return
}
func Fn16913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, e, u, v, w, aO, aP, aQ, P, aR, x, c, aS, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l int32
	var A, B, n, af, ag, C, h, i, D, aT, aU, aV, o, ah, ai, aj int32
	var aW, ak, aX, al, aY, aZ, a0, a1, a2, a3, p, am, an, ao, ap, aq int32
	var q, a4, a5, a6, f, E, ar, a7, F, d, a8, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, G, H, aE, aF, aG, r, I, J, s int32
	var aH, aI, K, j, k, L, a9, ba, bb, t, N, aJ, aK, bc, aL, bd int32
	var aM, be, bf, bg, bh, O, bi, bj int32
	aN = m.G0
	g = aN - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ap = l1
	aq = l2
	q = l3
d:
	if q != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	u = l1
	v = l2
	w = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = g + 12
	aR = m.G0
	x = 16
	c = aR - x
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 24
	Z = 8
	aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	y = v
	z = u
	ac = 1073741824
	ad = aa
	ae = ab
	l = aS & 7
	A = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	h = ad
	i = ae
	D = A
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	o = 1
	ah = (l + o) & 7
	ai = ac - o
	if ai != 0 {
		y = y + o
		z = z + o
		ac = ai
		ad = h
		ae = i
		l = ah
		A = D
		goto h
	}
	if D == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aW = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aW)
	ak = 16
	aX = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aX)
	al = 24
	aY = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aY)
	aZ = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aZ)
	a0 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a1)
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	m.G0 = c + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = 1073741824
	am = u + p
	an = v + p
	ao = w - p
	if w < p {
		u = am
		v = an
		w = ao
		goto g
	}
	ap = am
	aq = an
	q = ao
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn16904(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
	h = C
	i = B
	D = A + 1
	goto j
e:
	m.StepsLeft = b - 1
	a4 = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	E = 8
	ar = g + E
	a7 = m.G0
	F = 16
	d = a7 - F
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
	aA = 24
	aB = as | (au<<(uint(F)%32) | av<<(uint(aA)%32) | at<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = aw | (ay<<(uint(F)%32) | az<<(uint(aA)%32) | ax<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = a8 & 7
	if q == 0 {
		O = aD
		goto b
	}
	G = aq
	H = ap
	aE = q
	aF = aB
	aG = aC
	r = aD
	I = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto m
	}
	j = aF
	k = aG
	L = I
n:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bb)
	t = 1
	N = (r + t) & 7
	aJ = aE - t
	if aJ != 0 {
		G = G + t
		H = H + t
		aE = aJ
		aF = j
		aG = k
		r = N
		I = L
		goto l
	}
	if L == 0 {
		O = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aK = 8
	bc = int32(uint32(j) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bc)
	aL = 16
	bd = int32(uint32(j) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bd)
	aM = 24
	be = int32(uint32(j) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(be)
	bf = int32(uint32(k) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bh)
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	m.G0 = d + 16
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn16394(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn16904(m, d, a6)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aH = 8
	aI = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aH) | base.I32_rotr(J, aI)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aH) | base.I32_rotr(K, aI)&s
	j = K
	k = J
	L = I + 1
	goto n
}
func Fn16999(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, q, r, h, i, e, c, j, k, l, s, t int32
	var d, u int32
	f = 0
	if l1 == f {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17183(m, 75671372, 9841)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[139]))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[140]))
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto a
	}
	i = h
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if base.B2i32(l0 == j)|base.B2i32(k == l0) == j {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
g:
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d != 0 {
		c = d
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l != 0 {
		i = l
		e = c
		goto c
	}
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto g
}
func Fn17022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, b, n, u, o, p, q, c, r, s, t, e, g, h, i, v int32
	var j, k, l, w int32
	f = 0
	if l2 == f {
		goto c
	}
	b = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l0 + b
	u = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if u == 0 {
		goto e
	}
	o = b + 1
	if l2 != o {
		b = o
		goto d
	}
	j = 0
	k = l1
	l = l2
a:
	m.StepsLeft = a - 1
	w = Fn26283(m, k)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return w + (j + l)
c:
	j = 0
	k = l1
	l = f
	goto a
e:
	if b == l2-1 {
		goto f
	}
	p = l0 + b
	q = b ^ -1 + l2
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = c + p
	s = l1 + c
	t = int32(*(*uint8)(unsafe.Add(d, uint32(s))))
	if t == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(d, uint32(r))) = uint8(t)
	e = c + 1
	if q != e {
		c = e
		goto g
	}
	g = q
	h = l1 + e
	i = e + p
b:
	v = 0
	*(*uint8)(unsafe.Add(d, uint32(i))) = uint8(v)
	j = g
	k = h
	l = b
	goto a
f:
	g = 0
	h = l1
	i = n
	goto b
h:
	g = c
	h = s
	i = r
	goto b
}
func Fn17056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, k, g, l, n, d, c, o, h, p, q, r, s, t int32
	var i int32
	e = 0
	if l2 != 0 {
		goto b
	}
	f = 1
c:
	if f != 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	d = l3
f:
	m.StepsLeft = a - 1
	c = Fn17004(m, 40, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	m.StepsLeft = a
	return i
b:
	f = base.B2i32(l0 == e) | base.B2i32(l1 == e)
	goto c
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8660674)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	n = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	d = n
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = int32(uint32(d+8) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = p + h
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn17710(m, q, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if !(r <= 0) {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
		i = 1
		goto h
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, l, n, o, i, p, g, q, r, s, t, c, u, j int32
	var v, w, x, y, z, A, B, C, D, f, h int32
	_ = B
	d = 0
	m.StepsLeft = a - 1
	e = Fn16795(m, l1, 18)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		h = d
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if base.B2i32(n == 1) == 0 {
		h = d
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l0
	m.StepsLeft = a - 1
	g = Fn17131(m, l1, i, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn17133(m, l1, i, 9849)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	v = Fn17139(m, c, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn17129(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = d
b:
	h = f
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	f = 1
	goto b
f:
	m.StepsLeft = a - 1
	Fn17129(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn17139(m, g, 0, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = d
		goto b
	}
	goto e
g:
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = l0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+104)))
	y = x | 1
	*(*uint8)(unsafe.Add(b, uint32(c)+104)) = uint8(y)
	m.StepsLeft = a - 1
	z = Fn17137(m, c, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	B = Fn17138(m, c, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, n, f, o, g, p, h, q, r, i, s, t int32
	var u, j, v int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 116, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	Fn17129(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8417938)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 524303, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a - 1
	d = Fn17180(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17180(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = e
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn17180(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn17699(m, l2, 9856, 9852)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = g
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn17017(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	if h != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
		i = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn17129(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, S, F, c, d, h, T, G, U, V, i, j, k, H, I, J int32
	var l, K, n, o, p, q, L, N, r, s, t, e, O, u, v, w int32
	var x, y, P, Q, z, A, B, f, R, C, D, W, X, g int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = E - S
	if F != 0 {
		g = F
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch E {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		g = 0
	}
a:
	m.StepsLeft = b
	return g
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = W - X
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != P) != 0 {
		C = y
		D = P
		goto b
	}
	Q = 1
	z = w + Q
	A = x + Q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f == 0 {
		C = f
		D = B
		goto b
	}
	R = 1
	if f == B {
		z = z + R
		A = A + R
		goto k
	}
	C = f
	D = B
b:
	m.StepsLeft = b
	return C - D
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(q == 0)|base.B2i32(q != L) != 0 {
		u = q
		v = L
		goto c
	}
	N = 1
	r = o + N
	s = p + N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if e == 0 {
		u = e
		v = t
		goto c
	}
	O = 1
	if e == t {
		r = r + O
		s = s + O
		goto n
	}
	u = e
	v = t
c:
	m.StepsLeft = b
	return u - v
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = h - T
	if G != 0 {
		g = G
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = U
	k = V
	H = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == J {
		goto p
	}
	n = I - J
d:
	m.StepsLeft = b
	return n
p:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto o
	}
	n = i
	goto d
l:
	m.StepsLeft = b
	return -1
m:
	m.StepsLeft = b
	return 1
i:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 1
}
func Fn17410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, t, u, o, v, p, c, w, x, y, z, g, d, h, A, B int32
	var C, e, q, D, i, f, j, k, E, F, G, l, H, I, J, r int32
	var s, K int32
	n = 0
	if l0 == n {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(o)+16))
	p = v
g:
	m.StepsLeft = a - 1
	c = Fn17700(m, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17396(m, x, 10003, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	g = z
j:
	if 0 < g {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn17713(m, c, 10004)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	p = 0
	goto g
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
i:
	g = -1
	goto j
k:
	d = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(d < h) != 0 {
		e = h
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A <= d {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	e = C
c:
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	i = D
o:
	if 0 < i {
		goto p
	}
d:
	s = d + 1
	if s != g {
		d = s
		goto m
	}
	goto l
n:
	i = -1
	goto o
p:
	f = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	k = 0
	if base.B2i32(j == k)|base.B2i32(f < k) != 0 {
		l = k
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(j)))
	if E <= f {
		l = 0
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(j)+4))
	G = *(*int32)(unsafe.Add(b, uint32(F+f<<2)))
	l = G
e:
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	I = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, H, I, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = f + 1
	if i != r {
		f = r
		goto q
	}
	goto d
	goto d
}
func Fn17477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, l, n, o, p, q, r, s, t int32
	var f, u int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g-c) < uint32(l2) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8804268)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 36, 106, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8804268)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 36, 786691, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if base.B2i32(c+e != l1)|base.B2i32(uint32(k) <= uint32(c)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn17476(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = q + l2
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = r
	goto e
f:
	m.StepsLeft = a
	return 0
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, o+p, l1, l2)
	goto h
}
func Fn17491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, e, g, f, h, j, k, l, n, o, p int32
	var q int64
	c = l1 + 28
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	i = 128
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(i)
	e = d + 1
	if uint32(e) < 57 {
		f = e
	} else {
		g = 63 - d
		if g != 0 {
			base.MemoryFill(m, c+e, int32(0), g)
		} else {
		}
		m.StepsLeft = b - 1
		Fn17490(m, l1, c, 1)
		a = m.M
		b = m.StepsLeft
		f = 0
	}
	h = 56 - f
	if h != 0 {
		base.MemoryFill(m, c+f, int32(0), h)
	} else {
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+84)) = q
	m.StepsLeft = b - 1
	Fn17490(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	m.StepsLeft = b - 1
	Fn17010(m, c, 64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	m.StepsLeft = b
	return 1
}
func Fn17497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, f, k, g, l, n, d, o, h, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if k&61440 != 4096 {
		d = 5
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if g == 0 {
		d = -1
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn15085(m, g, 58622036, c+8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d = 16
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	h = Fn17529(m, o, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < h {
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn15077(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	i = 0
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	s = Fn17267(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn18195(m, l0, s, d, u, v, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		i = 1
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17007(m, y, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, e, h, l, n, o, p, q, r, c, s, t, u, i int32
	var v, w, x, y, z, A, B, C, j, D, E, F, f int32
	g = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 12
	h = d + 4
	if e != 0 {
		goto d
	}
e:
	if h != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn17526(m, 0, e, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	x = Fn17541(m, c, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A & -61441
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	j = Fn17277(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 912 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = F | 4096
b:
	f = c
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8951258)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn16181(m, 4, 524292, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = g
	goto c
i:
	m.StepsLeft = b - 1
	Fn17560(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = g
	goto c
j:
	if j != 6 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = E | 0
	goto b
	goto b
}
func Fn17588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, o, p, q, r, d, e, s, t, u int32
	var f int32
	var h, v, w int64
	i = m.G0
	c = i - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8480229)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	o = Fn16717(m, l0, 8927084)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn16717(m, l0, 8863501)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	f = -1
	goto b
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j&6 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8480396
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	m.StepsLeft = b - 1
	t = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto b
}
func Fn17600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, h, p, q, i, g, r, d, s, j, t, u, k, l int32
	var v, c, e int32
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o == 1) == 0 {
		e = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if h != 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q == 1) == 0 {
		e = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if i != 0 {
		d = i
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn17556(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g
	if g != 0 {
		d = g
		goto c
	}
	c = f
a:
	e = c
b:
	m.StepsLeft = b
	return e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 1 == s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != 0 {
		c = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		e = 0
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k != 0 {
		c = k
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn17556(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l
		c = l
		goto a
	}
d:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = d
	goto a
}
func Fn17616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, e, n, g, o, p, h, i, q, r, s, t, u, v, f int32
	var w, j, x, y, z, A, B, C, D, E, F, G, H, d, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	e = Fn16552(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn17551(m, l4, l3, l1, e, g)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
d:
	if 0 <= d {
		goto e
	}
	k = d
f:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	p = Fn15305(m, o)
	b = m.M
	a = m.StepsLeft
	h = base.I32_div_s(p+7, int32(8))
	i = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if i != 0 {
		j = i
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	r = Fn16552(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(r)+20))
	m.StepsLeft = a - 1
	u = Fn15305(m, t)
	b = m.M
	a = m.StepsLeft
	v = base.I32_div_s(u+7, int32(8))
	m.StepsLeft = a - 1
	f = Fn17003(m, v, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = f
	if f != 0 {
		j = f
		goto b
	}
	m.StepsLeft = a
	return -1
b:
	x = *(*int32)(unsafe.Add(b, uint32(c)+44))
	y = *(*int32)(unsafe.Add(b, uint32(c)+48))
	z = *(*int32)(unsafe.Add(b, uint32(c)+24))
	A = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	B = Fn17593(m, 0, j, h, l3, l4, x, y, z, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	E = Fn17551(m, h, D, l1, e, 3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto d
g:
	m.StepsLeft = a
	return -1
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	k = 1
	goto f
}
func Fn18024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, k, c, f, y, z, A, e, g, d, l, n, o, p, B int32
	var q, h, r, s, C, D, t, E, F, u, v, G, w, i int32
	j = 0
	if l0 == j {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = x
f:
	if k <= 0 {
		i = 1
		goto a
	}
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(c < f) != 0 {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= c {
		e = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(b, uint32(z+c<<2)))
	e = A
b:
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	d = g + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d-l))))
	o = n - 44
	p = 0
	if base.B2i32(14 < uint32(o))|base.B2i32(l<<(uint(o)%32)&16389 == p) == p {
		goto i
	}
	if n == 0 {
		h = g
		goto c
	}
	d = d + 1
	goto h
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return i
e:
	k = -1
	goto f
j:
	i = u
	goto a
k:
	r = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	C = base.B2i32(s == 43)
	D = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if s == 43 {
		goto l
	}
	t = r
m:
	m.StepsLeft = a - 1
	E = Fn18147(m, l0, h+C, 4097, D, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto n
	}
	if E == 0 {
		i = r
		goto a
	}
	u = 1
	v = c + u
	if l1 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = G
p:
	if v < w {
		c = v
		goto g
	}
	goto j
c:
	goto k
i:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if B != 0 {
		goto q
	}
	q = g
r:
	h = q
	goto c
q:
	q = d
	goto r
l:
	t = -1
	goto m
n:
	m.StepsLeft = a
	return 0
o:
	w = -1
	goto p
}
func Fn18031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, q, f, r, g, h, s, i, c, d, t, u, v, w, j int32
	var k, x, y, l, z, n, o, A, B, C int32
	if l1 != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn17702(m, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = 0
	j = i
	k = i
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8534467)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 524303, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = j
	o = k
h:
	m.StepsLeft = a - 1
	Fn18153(m, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B == 0 {
		goto i
	}
c:
	m.StepsLeft = a
	return 0
d:
	e = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8534467)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn15161(m, 58638896, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	u = Fn17710(m, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		j = d
		k = c
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	if w == 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return c
j:
	n = 0
	o = c
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto l
i:
	m.StepsLeft = a - 1
	Fn15244(m, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18108(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, k, d, e, f, q, r, s, g, h, t, u, v, l, w, x int32
	var y, c, i, z, A, B, j, C, D, E, F, G, n, H, I, o int32
	var J int32
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = p
e:
	if 0 < k {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8487699)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 107, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 1
d:
	k = -1
	goto e
f:
	d = -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + 1
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(e < f) != 0 {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q <= e {
		g = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	g = s
b:
	m.StepsLeft = a - 1
	h = Fn18050(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn16628(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = G
m:
	if d+2 < n {
		d = e
		goto i
	}
	goto g
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8487699)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 108, l, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	c = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+1 <= 0 {
		goto h
	}
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(c < i) != 0 {
		j = i
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z <= c {
		j = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+c<<2)))
	j = B
c:
	m.StepsLeft = a - 1
	C = Fn18050(m, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn16618(m, C, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = c - 1
		goto n
	}
	m.StepsLeft = a
	return 0
l:
	n = -1
	goto m
}
func Fn18116(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, W, u, f, v, w, X, g, Y, Z, aa, k, l, d, e, b int32
	var x, n, y, ab, ac, ad, h, o, i, p, ae, z, A, B, af, C int32
	var ag, D, ah, ai, aj, E, F, G, H, I, J, K, L, ak, N, O int32
	var P, Q, al, q, R, am, S, T, U, an, r, ao, ap, s, aq, ar int32
	var as, at, t int32
	var V, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	_ = Y
	j = 0
	W = m.G0
	u = 16
	f = W - u
	m.G0 = f
	v = 8
	w = f + v
	X = m.G0
	g = X - u
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	V = 1000000000
	m.StepsLeft = c - 1
	Y = Fn26087(m, j, V, g+v)
	a = m.M
	c = m.StepsLeft
	au = *(*int64)(unsafe.Add(a, uint32(g)+8))
	av = base.I64_div_u_s(au, V)
	if w != 0 {
		goto g
	}
h:
	m.G0 = g + 16
	if l0 == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aa - 23 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	aE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = c - 1
	as = Fn15482(m, l0, aE, l1)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
c:
	m.G0 = f + 16
	m.StepsLeft = c
	return t
g:
	*(*int64)(unsafe.Add(a, uint32(w))) = av
	goto h
j:
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = c - 1
	aq = Fn15476(m, l0, aD, 0, l1)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = aq
	goto c
i:
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	k = m.G0
	l = k + -64
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = aw
	d = k + -56
	m.StepsLeft = c - 1
	e = Fn26140(m, k+-8)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	b = d
l:
	if b == 0 {
		s = j
		goto d
	}
	if l1 != 0 {
		goto m
	}
n:
	m.StepsLeft = c - 1
	ao = Fn15481(m, l0, b, 23)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = ao
d:
	m.G0 = l - -64
	t = s
	goto c
k:
	b = 0
	goto l
m:
	x = 86400
	n = base.I32_div_s(l1, x)
	y = n + 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ab + (n*-86400 + l1 + ac*3600 + ad*60)
	if x <= h {
		goto o
	}
	if 0 <= h {
		o = y
		i = h
		goto e
	}
	o = y - 1
	i = h + 86400
e:
	p = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 12
	B = base.I32_div_s(z-13, A)
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = B + af
	ag = base.I32_div_s(C*1461+9788700, int32(4))
	D = 367
	ah = base.I32_div_s((z+B*-12)*D-D, A)
	ai = base.I32_div_s(C+6800, int32(100))
	aj = base.I32_div_s(ai*3, int32(-4))
	E = o + ae + ag + ah + aj - 32075
	if E < p {
		r = p
		goto f
	}
	F = E + 68569
	G = 2
	H = 146097
	I = base.I32_div_u_s(F<<(uint(G)%32), H)
	J = F - int32(uint32(I*H+3)>>(uint(G)%32))
	K = 4000
	L = base.I32_div_s(J*K+K, int32(1461001))
	ak = base.I32_div_s(L*1461, int32(-4))
	N = J + ak + 31
	O = N * 80
	P = base.I32_div_s(O, int32(26917))
	Q = I*100 + L + P
	if uint32(Q-14900) < 4294959196 {
		r = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q - 6800
	al = base.I32_div_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	q = 60
	R = base.I32_div_s(i, q)
	am = base.I32_rem_s(R, q)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	S = 1
	T = 2447
	U = base.I32_div_s(O, T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + P*-12 + S
	*(*int32)(unsafe.Add(a, uint32(b))) = i - R*q
	an = base.I32_div_s(U*T, int32(-80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + N
	r = S
f:
	if r == 0 {
		s = j
		goto d
	}
	goto n
o:
	o = n + 1
	i = h - 86400
	goto e
a:
	m.StepsLeft = c
	return 0
}
func Fn18216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, g, e, o, p, h, i, q, r, s, j, t, f int32
	var d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	if l0 != 0 {
		goto c
	}
d:
	g = 0
e:
	m.StepsLeft = a - 1
	e = Fn15105(m, l0, c+12, l2, 58640456)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = l2 + (p - h)
	if 0 < i {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		g = 1
		goto e
	}
	goto d
b:
	m.StepsLeft = a
	return 0
f:
	d = 0
	goto a
i:
	if g != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn15119(m, e, 58640456)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	d = f
	goto a
g:
	m.StepsLeft = a - 1
	q = Fn15105(m, e+200, c+12, i, 58640584)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = s
	goto h
j:
	d = 0
	goto a
}
func Fn18458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, n, o, i, p, j, k, q, l, r, s, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if f == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+628))
	e = 0
	if base.B2i32(g == e)|base.B2i32(uint32(l5) < 16)|(base.B2i32(l4 == e)|base.B2i32(l1 == e)) != 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if h&4 == 0 {
		d = c
		goto a
	}
	if 16777217 <= uint32(l5) {
		goto d
	}
	j = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+640))
	if k != 0 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	r = Fn17251(m, l0+624, j, l4, l1, l5, int32(uint32(h)>>(uint(l)%32))&l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = c
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	d = 1
a:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8557116)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 148, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, f, g, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn18561(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, e, o, p, f, q, r, h, s, t int32
	var u int32
	var d, v, w int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	k = j & 252
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = v
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	g = l0 + 128
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n&2 != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	q = Fn18535(m, g, f, f, c, 16, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = q
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = s
	w = *(*int64)(unsafe.Add(a, uint32(l0)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+620)) = w
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	u = t | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(u)
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	e = 0
	m.StepsLeft = b - 1
	o = Fn18533(m, g, e, e, c, 16, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = o
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn18672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, f int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = g&-2 | l6
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(c)
	if l3 != 0 {
		goto b
	}
c:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	v = Fn18669(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
f:
	m.StepsLeft = a
	return f
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 15-h != l4 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
i:
	l = c | 4
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(l)
	goto c
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454205)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 109, d, d)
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
h:
	base.MemoryCopy(m, l0+24, l3, l4)
	goto i
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n != l2 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		f = 0
		goto f
	}
	goto e
j:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454205)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 105, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, g, d, l, h, n, o, i, e, j, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+224))
	c = 128 - f
	if uint32(l2) <= uint32(c) {
		i = l1
		e = l2
		j = f
	} else {
		if f != 0 {
			k = l0 + 96
			if c != 0 {
				base.MemoryCopy(m, f+k, l1, c)
			} else {
			}
			m.StepsLeft = a - 1
			Fn18715(m, l0, k, 128)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+224)) = 0
			g = l1 + c
			d = l2 - c
		} else {
			g = l1
			d = l2
		}
		if uint32(d) < 129 {
			i = g
			e = d
			j = 0
		} else {
			l = d & 127
			if l != 0 {
				h = l
			} else {
				h = 128
			}
			n = d - h
			m.StepsLeft = a - 1
			Fn18715(m, l0, g, n)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(l0)+224))
			i = g + n
			e = h
			j = o
		}
	}
	if e != 0 {
		base.MemoryCopy(m, l0+j+96, i, e)
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+224))
	*(*int32)(unsafe.Add(b, uint32(l0)+224)) = p + e
	m.StepsLeft = a
	return 1
}
func Fn18907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, e, h, f, s, i, t, g, j, u, k, l int32
	var v, n, w, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	m.StepsLeft = b - 1
	q = Fn17033(m, l1, 192, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	if q != 0 {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = 1
			h = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + e
			f = l0 + d
			s = *(*int32)(unsafe.Add(a, uint32(f+12)))
			i = *(*int32)(unsafe.Add(a, uint32(f+8)))
			t = *(*int32)(unsafe.Add(a, uint32(f)))
			g = 4
			j = *(*int32)(unsafe.Add(a, uint32(f+g)))
			u = t | j<<6
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
			k = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + e
			l = 2
			v = i<<(uint(g)%32) | int32(uint32(j)>>(uint(l)%32))
			*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(v)
			n = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + e
			w = s<<(uint(l)%32) | int32(uint32(i)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
			if uint32(d) < 1008 {
				d = d + 16
				continue
			}
			break
			break
		}
		o = e
	} else {
		o = 0
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn19015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, d, p, c, q, i, r, s, t, u, v, j, w, e, x int32
	var k, l, n, f, y, z, g int32
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	m.StepsLeft = a - 1
	c = Fn18193(m, d+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(i == 408)|base.B2i32(i == 1172) == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn16638(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 408 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn16633(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	f = n
c:
	m.StepsLeft = a - 1
	Fn16629(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	g = f
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16629(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8442318)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 142, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
f:
	n = e
	goto g
}
func Fn19537(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn16452(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn17009(m, h, i, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17009(m, k, l, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17009(m, o, p, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn17009(m, r, s, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	d = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 32
	m.StepsLeft = b - 1
	Fn17007(m, l0, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn19855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, j, c, x, k, y, z, A, B, l, C, D, E, n, d, f int32
	var F, g, G, o, p, H, q, I, e, h, J, i, K, r, s, L int32
	var t, u, v int32
	if l0 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = w
d:
	m.StepsLeft = a - 1
	c = Fn18869(m, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	v = 0
f:
	m.StepsLeft = a
	return v
c:
	j = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	k = Fn20687(m, l0, 8700906, 8621707)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn20688(m, l0, 8801521)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if z != 0 {
		goto g
	}
	l = 0
h:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = B&-9 | l
	m.StepsLeft = a - 1
	C = Fn20688(m, l0, 8801483)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if C != 0 {
		goto i
	}
	n = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = E&-5 | n
	d = k
	f = 8621707
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	g = Fn16829(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn16829(m, G)
	b = m.M
	a = m.StepsLeft
	if g != o {
		q = o
		goto l
	}
	p = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H != 0 {
		d = d + p
		f = f + p
		goto k
	}
	q = g
l:
	if g-q == 0 {
		goto m
	}
	e = k
	h = 8770535
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn16829(m, J)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn16829(m, K)
	b = m.M
	a = m.StepsLeft
	if i != r {
		t = r
		goto o
	}
	s = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if L != 0 {
		e = e + s
		h = h + s
		goto n
	}
	t = i
o:
	u = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if i-t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = u & -4
b:
	v = c
	goto f
g:
	l = 8
	goto h
i:
	n = 4
	goto j
m:
	I = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = I | 1
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = u | 2
	goto b
}
func Fn19873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, j, ar, d, e, as, U, at, r, V, h, au, W, s, t, u int32
	var X, v, f, k, Y, Z, w, x, aa, ab, ac, av, y, ad, z, ae int32
	var aw, A, B, C, af, D, g, l, ag, ah, E, F, ai, aj, ak, ax int32
	var ay, i, n, G, az, o, aA, c, p, q, H, I, J, K, al, am int32
	var an, L, ao, N, aB, aC, aD, aE, aF, aG, aH, aI, ap int32
	var O, P, Q, R, S, T, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.StepsLeft = b - 1
	e = Fn17003(m, d, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if V == r {
		H = r
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d != au {
		H = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 < W {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = ay
	n = e + ax
	G = h
c:
	az = *(*int32)(unsafe.Add(a, uint32(G)+24))
	o = n + az
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aM
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = n + aA
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aN = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aR = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aU
	H = 1
b:
	if H != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn17009(m, e, d, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8819886)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	m.StepsLeft = b - 1
	Fn16181(m, 57, 158, 8801709, j)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn18867(m, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ap = 0
l:
	m.G0 = j + 16
	m.StepsLeft = b
	return ap
a:
	m.StepsLeft = b
	return 0
g:
	U = 0
	m.StepsLeft = b - 1
	Fn17009(m, U, d, 9104265, U)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
h:
	s = V
	t = W
	u = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	v = X
	f = X
	k = u
	O = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = f + 12
	P = int64(*(*uint16)(unsafe.Add(a, uint32(v+s))))
	if f <= 51 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = P<<(uint(base.I64_extend_i32_u(f))%64) | O
	Z = k + 8
	if Y == 64 {
		goto p
	}
	w = Z
	Q = int64(uint64(P) >> (uint(base.I64_extend_i32_u(64-f)) % 64))
	x = f - 52
d:
	aa = 2
	ab = v + aa
	if uint32(ab-aa) < 510 {
		v = ab
		f = x
		k = w
		O = Q
		goto n
	}
	ac = 1
	if ac < t {
		s = s + 512
		t = t - ac
		u = u + 384
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+24))
	y = e + av
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if ae <= 0 {
		i = ad
		n = y
		G = z
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = aw
	B = ae
	C = y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 0
	D = af
	g = af
	l = C
	R = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = g + 12
	S = int64(*(*uint16)(unsafe.Add(a, uint32(D+A))))
	if g <= 51 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = S<<(uint(base.I64_extend_i32_u(g))%64) | R
	ah = l + 8
	if ag == 64 {
		goto t
	}
	E = ah
	T = int64(uint64(S) >> (uint(base.I64_extend_i32_u(64-g)) % 64))
	F = g - 52
e:
	ai = 2
	aj = D + ai
	if uint32(aj-ai) < 510 {
		D = aj
		g = F
		l = E
		R = T
		goto r
	}
	ak = 1
	if ak < B {
		A = A + 512
		B = B - ak
		C = C + 384
		goto q
	}
	i = ad
	n = y
	G = z
	goto c
o:
	w = k
	Q = P<<(uint(base.I64_extend_i32_u(f))%64) | O
	x = Y
	goto d
p:
	w = Z
	Q = 0
	x = 0
	goto d
s:
	E = l
	T = S<<(uint(base.I64_extend_i32_u(g))%64) | R
	F = ag
	goto e
t:
	E = ah
	T = 0
	F = 0
	goto e
i:
	I = 0
	if d == I {
		N = I
		goto f
	}
	J = e
	K = l0
	al = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if am == an {
		goto v
	}
	N = am - an
f:
	m.StepsLeft = b - 1
	Fn17009(m, e, d, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	ap = 1
	goto l
v:
	L = 1
	ao = al - L
	if ao != 0 {
		J = J + L
		K = K + L
		al = ao
		goto u
	}
	N = I
	goto f
}
func Fn19893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, q, r, h, f, i, s, j, k, d, l, t, n, u, v int32
	var o, w, g, p, x, y int32
	e = 0
	if l2&5 == e {
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17004(m, 16, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	if l3 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l3)))
	if r == 0 {
		goto b
	}
	if base.B2i32(l3 == 0)|0 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if h == 0 {
		goto d
	}
	f = l3
	i = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn26276(m, 8514593, i)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto g
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto f
	}
d:
	d = 0
h:
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if t != 4 {
		goto i
	}
	n = 0
	m.StepsLeft = a - 1
	Fn17007(m, l, 9104265, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	o = Fn17017(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	if o == 0 {
		p = n
		goto e
	}
b:
	g = c
c:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a - 1
	Fn17007(m, p, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
g:
	d = f
	goto h
i:
	p = l
	goto e
}
func Fn20066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, q, e, f, g, h, r, i, j, s, t, u, v, k, l int32
	var w, n, o, x, y, z, p, A int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j != 0 {
		goto d
	}
	k = i
	l = c
e:
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	e = q
g:
	f = *(*int32)(unsafe.Add(b, _consts[141]))
	if f == 0 {
		goto h
	}
	h = f
i:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
j:
	m.StepsLeft = a
	return
f:
	e = 0
	goto g
h:
	g = *(*int32)(unsafe.Add(b, _consts[142]))
	if g == 0 {
		goto j
	}
	h = g
	goto i
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8445113)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 182, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = u
	l = v
	goto e
}
func Fn20132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, d, e, n, c, o, p, q, f, r, g, s, t int32
	var u, v, w, h, x int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17472(m, l3, 1, l2, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn20151(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn17478(m, c, l5, l6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, w, h)
b:
	m.StepsLeft = a - 1
	Fn17473(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(g != 0)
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
	Fn16180(m, 9104265, 0, 8687711)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 2 {
		goto f
	}
	d = 193
g:
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, d, e, e)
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
f:
	d = 192
	goto g
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8687711)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524324, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17473(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn20157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, d, k, l, n, o, p, f, q, r, s, t, u, g, h int32
	var i, v, w, x, y, z, A, B, c int32
	_ = q
	e = 0
	j = m.G0
	d = j - 80
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == 16384 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn20158(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	m.G0 = d + 80
	m.StepsLeft = a
	return c
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	t = Fn16244(m, s, l4, l5)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		c = e
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if h == g {
		c = e
		goto b
	}
	i = d + 16
	m.StepsLeft = a - 1
	v = Fn16246(m, h, i, d+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn20158(m, l0, l1, l2, l3, i, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if l == 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn15756(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if f != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	c = 1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	q = Fn16400(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, o, H, p, q, d, r, s, I, J, t, e, u, K int32
	var v, w, f, L, N, O, x, g, y, P, z, A, h, B, Q, R int32
	var C, S, T, D, i, E, U, F, G, j, V, W, X, k int32
	l = 0
	if l0 == l {
		goto j
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	c = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn26276(m, 8769046, o)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto l
	}
	p = c + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		c = p
		o = q
		goto k
	}
c:
	d = 0
m:
	if d != 0 {
		goto n
	}
o:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto d
	}
	e = l1
	u = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn26276(m, 8674155, u)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto q
	}
	v = e + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		e = v
		u = w
		goto p
	}
d:
	f = 0
r:
	if f == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	N = Fn17074(m, f, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
l:
	d = c
	goto m
n:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if r != 0 {
		goto s
	}
	s = 0
t:
	m.StepsLeft = a - 1
	I = Fn17089(m, d, s, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		k = l
		goto b
	}
	goto o
s:
	s = l0 + 17
	goto t
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto f
	}
	g = l1
	y = x
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn26276(m, 8432509, y)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto v
	}
	z = g + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		g = z
		y = A
		goto u
	}
f:
	h = 0
w:
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if B != 0 {
		goto x
	}
	C = l0 + 280
y:
	m.StepsLeft = a - 1
	S = Fn17087(m, h, C)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
q:
	f = e
	goto r
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto h
	}
	i = l1
	E = D
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn26276(m, 8701537, E)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto A
	}
	F = i + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		i = F
		E = G
		goto z
	}
h:
	j = 0
B:
	if j != 0 {
		goto C
	}
i:
	k = 1
	goto b
v:
	h = g
	goto w
x:
	m.StepsLeft = a - 1
	Q = Fn16398(m, B)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	C = Q
	goto y
A:
	j = i
	goto B
C:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	m.StepsLeft = a - 1
	W = Fn17074(m, j, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		k = 0
		goto b
	}
	goto i
	goto i
}
func Fn20358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, q, r, h, s, t int32
	var u, v, w, x, y, z, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i&32 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 32768 {
		goto d
	}
	m.StepsLeft = a - 1
	y = Fn20361(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
b:
	m.StepsLeft = a
	return d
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
	Fn16180(m, 9104265, 0, 8402157)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 239, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn20359(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		d = c
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if g&8 == 0 {
		goto e
	}
	t = g & 223
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn16244(m, f, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn20360(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8689123)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 240, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn20556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, h, i, j, f, k, l, n, g, o, p, q, r, s, t int32
	var u, v, w, d int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	h = e&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(h)
	if l3 != 0 {
		goto d
	}
	if e&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	v = Fn18651(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	i = Fn18667(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	d = c
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if k != l2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	u = t | 8
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(u)
	goto f
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8454016)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 105, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn20773(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a4, p, J, q, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, Z, be int32
	var bf, r, aa, bg, K, L, s, ab, bh, N, O, ac, ad, ae, af, ag int32
	var bi, P, t, bj, bk, ah, ai, i, j, bl, bm, bn, aj, b, bo, ak int32
	var al, bp, bq, br, bs, bt, bu, bv, u, v, bw, bx, am, w, x, an int32
	var ao, ap, e, k, y, aq, by, g, z, ar, bz, f, as, l, bA, at int32
	var au, A, bB, av, Q, aw, ax, ay, h, n, R, az, aA, bC, aB, B int32
	var C, aC, D, E, o, aD, aE, aF, aG, aH, aI, F, aJ, aK, aL, S int32
	var T, d int32
	var U, aM, aN, V, bD, aO, aP, aQ, bE, bF, aR, aS, aT, bG, W, aU int64
	var aV, aW, aX, aY, aZ, X, bH, a0, G, H, I, bI, a1, bJ, a2, bK int64
	var a3 int64
	_, _ = bA, bB
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	if l0 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if J == 0 {
		goto n
	}
	q = 6
	if l1 == 0 {
		d = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 < 0 {
		d = q
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 < 0 {
		d = q
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4 < uint32(a7) {
		d = q
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+40))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	if Y != 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bd&3 == 2 {
		goto p
	}
	aj = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bo&1 != 0 {
		goto q
	}
	C = b + 12
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(C))) = W
	aC = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aK = 20
	aL = aC
r:
	*(*int32)(unsafe.Add(a, uint32(aK+b))) = aL
	S = 0
f:
	T = S
g:
	d = T
a:
	m.G0 = p + 16
	m.StepsLeft = c
	return d
m:
	d = 35
	goto a
n:
	d = 36
	goto a
o:
	m.StepsLeft = c - 1
	bb = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, J, l1)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc == 0 {
		d = bb
		goto a
	}
s:
	m.StepsLeft = c
	return 0
p:
	Z = p + 12
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if be&2 == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bf != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != 0 {
		goto v
	}
	K = r
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = 23
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != 0 {
		goto x
	}
	N = L
y:
	if L != 0 {
		goto z
	}
	O = K
A:
	if r != 0 {
		goto B
	}
	ac = O
C:
	ad = (ac + 32) & -64
	if ad == 0 {
		i = s
		goto b
	}
	if r != 0 {
		goto D
	}
	ae = N
E:
	af = (ae + 32) & -64
	if af == 0 {
		i = s
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag <= 0 {
		i = s
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = 0
	t = bi + 8
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if af != (bj+32)&-64 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad != (bk+32)&-64 {
		goto h
	}
	ah = 0
	if Z == ah {
		i = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = P
	j = 0
d:
	if j != 0 {
		d = j
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	bm = Fn20772(m, l0, bl)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto s
	}
	d = bm
	goto a
t:
	j = 35
	goto d
u:
	j = 7
	goto d
v:
	bg = base.I32_div_s(aa*r+36, int32(72))
	K = bg
	goto w
x:
	bh = base.I32_div_s(ab*L+36, int32(72))
	N = bh
	goto y
b:
	j = i
	goto d
z:
	O = N
	goto A
B:
	ac = K
	goto C
D:
	ae = O
	goto E
G:
	i = s
	goto b
h:
	ai = P + 1
	if ag != ai {
		P = ai
		t = t + 16
		goto F
	}
	goto G
i:
	aG = 23
	aH = (aE + 32) >> 6
	if 65535 < aH {
		S = aG
		goto f
	}
	aI = (aF + 32) >> 6
	if 65535 < aI {
		S = aG
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aH)
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bH = int64(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	a0 = X * bH
	G = 63
	H = 32768
	I = 16
	F = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(G)%64)+H)>>(uint(I)%64))) & F
	bI = int64(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	a1 = X * bI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(a1+a1>>(uint(G)%64)+H)>>(uint(I)%64))) + 63) & F
	bJ = int64(*(*int16)(unsafe.Add(a, uint32(l0)+74)))
	a2 = X * bJ
	aJ = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(a2+a2>>(uint(G)%64)+H)>>(uint(I)%64))) + aJ) & F
	bK = int64(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	a3 = bK * base.I64_extend_i32_s(aD)
	aK = 36
	aL = (base.I32_wrap_i64(int64(uint64(a3+a3>>(uint(G)%64)+H)>>(uint(I)%64))) + aJ) & F
	goto r
c:
	aU = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	aV = aU * base.I64_extend_i32_s(E)
	aW = 63
	aX = 32768
	aY = 16
	aZ = base.I64_extend_i32_s(o) * aU
	aD = o
	aE = base.I32_wrap_i64(int64(uint64(aZ+aZ>>(uint(aW)%64)+aX) >> (uint(aY) % 64)))
	aF = base.I32_wrap_i64(int64(uint64(aV+aV>>(uint(aW)%64)+aX) >> (uint(aY) % 64)))
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = D
	o = D
	goto c
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ak {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	default:
		e = aj
		k = aj
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aq != 0 {
		goto M
	}
	g = y
N:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ar != 0 {
		goto O
	}
	f = z
P:
	if y != 0 {
		goto Q
	}
	as = 1
R:
	if as != 0 {
		goto S
	}
T:
	if e == 0 {
		goto U
	}
	A = 0
	aO = base.I64_extend_i32_s(g)
	bB = base.B2i32(g < A)
	if g < A {
		goto V
	}
	aP = aO
W:
	aQ = base.I64_extend_i32_u(e)
	bE = base.I64_div_u_s(aP<<16+int64(uint64(aQ)>>1), aQ)
	av = base.I32_wrap_i64(bE)
	if g < A {
		goto X
	}
	Q = av
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	h = Q
	n = g
Z:
	if z == 0 {
		goto aa
	}
	aA = f
ab:
	switch ak {
	case 0:
		aD = h
		aE = n
		aF = aA
		goto i
	default:
	case 3:
		goto ac
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = bC
	o = h
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	E = B
	o = B
	goto c
e:
	an = 31
	ao = x >> (uint(an) % 32)
	ap = w >> (uint(an) % 32)
	e = w ^ ap - ap
	k = ao ^ x - ao
	goto k
I:
	bw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	am = bw - bx
	w = am
	x = am
	goto e
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if u == 0 {
		B = v
		goto l
	}
	if v != 0 {
		E = v
		o = u
		goto c
	}
	D = u
	goto j
K:
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	w = bt
	x = bu - bv
	goto e
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = bp - bq
	x = br - bs
	goto e
H:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	e = al
	k = al
	goto k
M:
	by = base.I32_div_s(y*aq+36, int32(72))
	g = by
	goto N
O:
	bz = base.I32_div_s(ar*z+36, int32(72))
	f = bz
	goto P
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	bF = base.I64_div_u_s(V*base.I64_extend_i32_u(e)+aM, U)
	ax = base.I32_wrap_i64(bF)
	if f < l {
		goto ae
	}
	ay = ax
af:
	h = aw
	n = ay
	goto Z
Q:
	as = z
	goto R
S:
	if k == 0 {
		goto ag
	}
	l = 0
	U = base.I64_extend_i32_u(k)
	aM = int64(uint64(U) >> 1)
	aN = base.I64_extend_i32_s(f)
	bA = base.B2i32(f < l)
	if f < l {
		goto ah
	}
	V = aN
ai:
	bD = base.I64_div_u_s(aM+V<<16, U)
	at = base.I32_wrap_i64(bD)
	if f < l {
		goto aj
	}
	au = at
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if y == 0 {
		goto ad
	}
	goto T
ag:
	T = 133
	goto g
ah:
	V = 0 - aN
	goto ai
aj:
	au = l - at
	goto ak
U:
	T = 133
	goto g
V:
	aP = 0 - aO
	goto W
X:
	Q = A - av
	goto Y
ae:
	ay = 0 - ax
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e != 0 {
		goto al
	}
	R = 2147483647
am:
	if n < 0 {
		goto an
	}
	az = R
ao:
	aA = az
	goto ab
al:
	aR = base.I64_extend_i32_s(n)
	if n < 0 {
		goto ap
	}
	aS = aR
aq:
	aT = base.I64_extend_i32_u(e)
	bG = base.I64_div_u_s(base.I64_extend_i32_u(k)*aS+int64(uint64(aT)>>1), aT)
	R = base.I32_wrap_i64(bG)
	goto am
ap:
	aS = 0 - aR
	goto aq
an:
	az = 0 - R
	goto ao
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h < aB {
		D = h
		goto j
	}
	B = aB
	goto l
}
func Fn20932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, e, h, i, f, r, b, d, j, k, s, l, n, o, t, p int32
	var q, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	i = h << 1
	if uint32(i) < uint32(l1) {
		f = i
	} else {
		f = l1
	}
	if f != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(e)+24))
		b = r + g*h
		d = 0
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
			k = int32(uint32(j&64*9)>>6) + j
			if d&1 != 0 {
				s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				l = s | k&15
				n = b + 1
			} else {
				l = k << 4
				n = b
			}
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
			o = d + 1
			if f != o {
				b = n
				d = o
				continue
			}
			break
			break
		}
		t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		p = t
	} else {
		p = g
	}
	q = p + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if uint32(u) <= uint32(q) {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 13621
	} else {
	}
	m.StepsLeft = c
	return 0
}
func Fn21002(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var d, c, k, l, n, o, p, q, r, s, g, e, t, u, h, i int32
	var j, b int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == d {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch k {
	case 0:
		goto b
	default:
		b = d
	case 3:
		goto c
	}
a:
	m.StepsLeft = f
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1-o) < uint32(n) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = r | s<<8
	e = c + 2
e:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(l1) < uint32(g) {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	h = t | u<<8
	if uint32(l1) < uint32(h) {
		goto f
	}
	j = e + 3
	if uint32(j) < uint32(c+q) {
		g = h
		e = j
		goto e
	}
	b = d
	goto a
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	b = l
	goto a
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	b = p
	goto a
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h - g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	b = i
	goto a
}
func Fn21084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var al, c, p, F, h, am, i, S, an, G, H, I, q, j, T, ao int32
	var U, J, r, V, W, s, k, f, d, K, X, Y, Z, t, u, aa int32
	var v, w, l, ap, L, N, ab, x, aq, ar, ac, O, y, ad, ae, z int32
	var n, g, e, P, af, ag, ah, A, B, ai, C, D, o, as, Q, R int32
	var aj, at, ak, E int32
	al = m.G0
	c = al - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(F) {
		I = F
		goto c
	}
	h = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch am {
	case 0, 9, 10, 12, 13, 32:
		G = h
		goto a
	default:
		I = h
	case 37:
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j) <= uint32(q) {
		E = 0
		goto b
	}
	if l4 != 0 {
		goto l
	}
	ac = c + 12
	O = 0
	y = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(y) < uint32(j) {
		goto m
	}
	aj = O
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = at
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	E = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return E
p:
	I = H
	goto c
a:
	H = G + 1
	if uint32(H) < uint32(p) {
		h = H
		goto j
	}
	goto p
k:
	i = h + 1
	S = 37
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch S - 10 {
	case 0, 3:
		goto r
	default:
	}
	if p != i {
		goto s
	}
	G = p
	goto a
r:
	G = i - 1
	goto a
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	i = i + 1
	S = an
	goto q
l:
	T = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ao != 60 {
		E = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 1
	U = c + 12
	J = 0
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(r) < uint32(j) {
		goto t
	}
	ab = J
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(x) < uint32(aq) {
		goto v
	}
w:
	ak = x + 1
	goto o
t:
	V = l2 << 1
	W = j - r
	if uint32(V) < uint32(W) {
		goto x
	}
	s = W
y:
	if s == 0 {
		goto z
	}
	k = 0
	f = 1
	d = J
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k+r))))
	switch K {
	case 0, 9, 10, 12, 13, 32:
		t = f
		u = d
		goto d
	default:
	}
	if base.I32_extend8_s(K) < 0 {
		v = k
		w = f
		l = d
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[143]))))
	if 15 < uint32(X) {
		v = k
		w = f
		l = d
		goto e
	}
	Y = f<<4 | X
	if f&16 == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(Y)
	Z = 1
	t = Z
	u = d + Z
d:
	aa = k + 1
	if s != aa {
		k = aa
		f = t
		d = u
		goto A
	}
	v = s
	w = t
	l = u
e:
	if w == 1 {
		L = v
		N = l
		goto f
	}
	ap = w << 4
	*(*uint8)(unsafe.Add(a, uint32(l1+l))) = uint8(ap)
	L = v
	N = l + 1
f:
	*(*int32)(unsafe.Add(a, uint32(U))) = L + r
	ab = N
	goto u
x:
	s = V
	goto y
z:
	L = 0
	N = J
	goto f
B:
	t = Y
	u = d
	goto d
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ar != 62 {
		E = T
		goto b
	}
	goto w
m:
	ad = l2 << 1
	ae = j - y
	if uint32(ad) < uint32(ae) {
		goto C
	}
	z = ae
D:
	if z == 0 {
		goto E
	}
	n = 0
	g = 1
	e = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	switch P {
	case 0, 9, 10, 12, 13, 32:
		A = g
		B = e
		goto g
	default:
	}
	if base.I32_extend8_s(P) < 0 {
		C = n
		D = g
		o = e
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[143]))))
	if 15 < uint32(af) {
		C = n
		D = g
		o = e
		goto h
	}
	ag = g<<4 | af
	if g&16 == 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(ag)
	ah = 1
	A = ah
	B = e + ah
g:
	ai = n + 1
	if z != ai {
		n = ai
		g = A
		e = B
		goto F
	}
	C = z
	D = A
	o = B
h:
	if D == 1 {
		Q = C
		R = o
		goto i
	}
	as = D << 4
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(as)
	Q = C
	R = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(ac))) = Q + y
	aj = R
	goto n
C:
	z = ad
	goto D
E:
	Q = 0
	R = O
	goto i
G:
	A = ag
	B = e
	goto g
}
func Fn21138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var d, i, b, j, e, f, g, k, l, w, n, o, p, q, r, x int32
	var s, h, t, u, v, y, z int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	if uint32(d) <= uint32(l0) {
		goto a
	}
	i = d - l0
	if uint32(l1) < uint32(i) {
		goto d
	}
	b = i
e:
	if b == 0 {
		goto a
	}
	j = 0
	if b != 1 {
		goto f
	}
	t = j
	u = l2
g:
	v = l0 + t
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	z = y ^ int32(uint32(u)>>8)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(z)
a:
	m.StepsLeft = c
	return
b:
	d = l0 + l1
	goto c
d:
	b = l1
	goto e
f:
	e = j
	f = l2
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = l0 + e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = 8
	w = k ^ int32(uint32(f)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	n = g + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 52845
	q = 22719
	r = (f+k)*p + q
	x = o ^ int32(uint32(r)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(x)
	s = (r+o)*p + q
	h = e + 2
	if b&-2 != h {
		e = h
		f = s
		goto h
	}
	if b&1 == 0 {
		goto a
	}
	t = h
	u = s
	goto g
}
func Fn21214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, aM, t, x, c, y, u, ae, af, ag, cj, ck, aN, cl, cm, aO int32
	var aP, cn, aQ, aR, ah, aS, z, co, A, q, cp, B, C, aT, aU, aV int32
	var D, aW, aX, cq, aY, aZ, a0, cr, cs, ai, aj, ct, E, a1, cu, r int32
	var F, cv, cw, G, a2, ak, cx, cy, al, a3, cz, H, am, a4, an, a5 int32
	var ao, cA, a6, a7, a8, cB, ap, aq, ar, I, J, h, s, cC, as, a9 int32
	var at, cD, K, cE, k, cF, i, au, av, ba, aw, bb, bc, bd, ax, be int32
	var f, bf, bg, bh, ay, bi, d, bj, l, bk, bl, cG, az, bm, L, bn int32
	var N, O, P, cH, bo, bp, bq, br, bs, aA, bt, bu, bv, bw, Q, R int32
	var cI, bx, by, bz, bA, S, cJ, bB, bC, bD, bE, bF, v, bG, T, n int32
	var U, aB, aC, cK, aD, bH, aE, cL, V, cM, o, cN, j, aF, aG, bI int32
	var aH, bJ, bK, bL, aI, bM, g, bN, bO, bP, aJ, bQ, e, bR, p, bS int32
	var bT, cO, aK, bU, W, bV, X, Y, Z, cP, bW, bX, bY, bZ, b0, aL int32
	var b1, b2, b3, b4, aa, ab, cQ, b5, b6, b7, b8, ac, cR, b9, ca, cb int32
	var cc, cd, w, ce int32
	var cf, cg, cS, cT, ch, ci, cU, cV int64
	_, _, _, _, _, _, _, _ = cG, cH, cI, cJ, cO, cP, cQ, cR
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 == ad {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ad < l2 {
		goto l
	}
	t = 2
m:
	if aM == t {
		goto d
	}
	if aM == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	y = c + 28
	u = (x - y) >> 2
	if u < 0 {
		goto n
	}
	if y != x {
		goto o
	}
p:
	ai = 0
f:
	if ai == 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad < l2 {
		goto q
	}
	T = 0
	n = T - h
	U = T - l2
	aB = T - I
	aC = T - J
	if base.B2i32(U < aB)|base.B2i32(aC < n) != 0 {
		goto g
	}
	if U <= aC {
		goto r
	}
	aD = aC
s:
	if aB <= n {
		goto t
	}
	aE = aB
u:
	if n == aE {
		goto v
	}
	V = aE
w:
	if aD < V {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(uint32(aD-V) >> (uint(cN) % 32))
	aF = j + 1
	if uint32(cM) <= uint32(o+aF<<2) {
		goto x
	}
	if s == l1 {
		goto y
	}
	aJ = l1 - s
	ch = base.I64_extend_i32_s(aJ)
	bQ = V - n
	e = U - n
	ci = base.I64_extend_i32_s(e)
	cU = base.I64_div_s(ch*base.I64_extend_i32_s(bQ), ci)
	bR = base.I32_wrap_i64(cU)
	p = s + bR
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	bS = o + 4
	if j == 0 {
		goto z
	}
	bT = aJ*bQ - bR*e
	cO = base.B2i32(l1 < p)
	if l1 < p {
		goto A
	}
	aK = bT
B:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = base.I64_div_s(base.I64_extend_i32_s(bU)*ch, ci)
	W = base.I32_wrap_i64(cV)
	bV = aJ*bU - e*W
	if l1 < p {
		goto C
	}
	X = bV
D:
	if l1 < p {
		goto E
	}
	Y = 1
F:
	if j&1 == 0 {
		goto G
	}
	Z = aK + X
	cP = base.B2i32(Z < e)
	if Z < e {
		goto H
	}
	bW = Y
I:
	bX = p + W + bW
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bX
	if Z < e {
		goto J
	}
	bY = e
K:
	bZ = bX
	b0 = Z - bY
	aL = o + 8
	b1 = j - 1
L:
	if j == 1 {
		w = aL
		goto a
	}
	b2 = bZ
	b3 = b0
	b4 = b1
	aa = aL
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = b3 + X
	cQ = base.B2i32(ab < e)
	if ab < e {
		goto N
	}
	b5 = Y
O:
	b6 = b2 + W + b5
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	b7 = 0
	if ab < e {
		goto P
	}
	b8 = e
Q:
	ac = ab - b8 + X
	cR = base.B2i32(ac < e)
	if ac < e {
		goto R
	}
	b9 = Y
S:
	ca = b6 + W + b9
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = ca
	if ac < e {
		goto T
	}
	cb = e
U:
	cc = aa + 8
	cd = b4 - 2
	if cd != 0 {
		b2 = ca
		b3 = ac - cb
		b4 = cd
		aa = cc
		goto M
	}
	w = cc
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
g:
	ce = 0
V:
	if ce == 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
l:
	t = 1
	goto m
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aj != 0 {
		goto W
	}
X:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	a1 = E + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cu) <= uint32(a1) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	r = E
Z:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(F)
	if t == 1 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cy <= al&(a3-1) {
		goto ab
	}
ac:
	H = al & (0 - a3)
	am = al
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H < a4 {
		goto ad
	}
	an = a4
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if a5 < an {
		goto af
	}
	ao = a5
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ao >> (uint(cA) % 32)
	a6 = 0
	a7 = 80
	if am != ao {
		ap = t
		aq = a6
		ar = a7
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cB
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8 + 4
	ap = t
	aq = a6
	ar = a7
i:
	*(*int32)(unsafe.Add(a, uint32(l0+ar))) = ap
	if aq == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 99
	ai = 1
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	ai = 1
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if ag&8 != 0 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cl <= (ae+af-1)&(0-ae)-af {
		goto aj
	}
ak:
	aO = 1
	aP = u - aO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	cn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = cn + aO
	aR = aQ - u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	ah = aQ
	aS = y + aP<<2
	z = aR
al:
	co = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = co
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(A+q<<2))) = ah
ao:
	B = q
	C = q<<2 + A - 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto j
	}
	aT = B - 1
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if z < aU {
		B = aT
		C = C - 4
		goto ap
	}
	if aT+1 <= 0 {
		goto j
	}
	if z <= aU {
		goto aq
	}
j:
	aV = A - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aV
	if uint32(aV) <= uint32(x) {
		goto ah
	}
	D = C
	aW = z
	aX = B
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	aY = aX - 1
	if 0 <= aY {
		D = D - 4
		aW = cq
		aX = aY
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q + 1
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aZ == 0 {
		goto as
	}
	a0 = aZ
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	cs = cr + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(cs)
	goto p
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cj <= (ae-1)&af {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = u + aN
	aS = y
	z = aN
	goto al
au:
	ck = ag | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ck)
	goto av
aj:
	cm = ag | 32
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cm)
	goto ak
am:
	cp = *(*int32)(unsafe.Add(a, uint32(A+q<<2)))
	if ah <= cp {
		goto ao
	}
	goto an
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	a0 = c
	goto at
W:
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if ct == 0 {
		r = aj
		goto Z
	}
	goto X
Y:
	ap = 98
	aq = 1
	ar = 36
	goto i
aa:
	cv = F | 8
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = (G + a2 - 1) & (0 - a2)
	if ak-G < cw {
		H = ak
		am = G
		goto h
	}
	cx = F | 40
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(cx)
	H = ak
	am = G
	goto h
ab:
	cz = F | 16
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(cz)
	goto ac
ad:
	an = H
	goto ae
af:
	ao = an
	goto ag
q:
	if base.B2i32(l2 < J)|base.B2i32(I < h) != 0 {
		goto k
	}
	if l2 <= I {
		goto aw
	}
	as = I
ax:
	if J <= h {
		goto ay
	}
	at = J
az:
	if h == at {
		goto aA
	}
	K = at
aB:
	if as < K {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(uint32(as-K) >> (uint(cF) % 32))
	au = i + 1
	if uint32(cE) <= uint32(k+au<<2) {
		goto aC
	}
	if s == l1 {
		goto aD
	}
	ay = l1 - s
	cf = base.I64_extend_i32_s(ay)
	bi = K - h
	d = l2 - h
	cg = base.I64_extend_i32_s(d)
	cS = base.I64_div_s(cf*base.I64_extend_i32_s(bi), cg)
	bj = base.I32_wrap_i64(cS)
	l = s + bj
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bk = k + 4
	if i == 0 {
		goto aE
	}
	bl = ay*bi - bj*d
	cG = base.B2i32(l1 < l)
	if l1 < l {
		goto aF
	}
	az = bl
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = base.I64_div_s(base.I64_extend_i32_s(bm)*cf, cg)
	L = base.I32_wrap_i64(cT)
	bn = ay*bm - d*L
	if l1 < l {
		goto aH
	}
	N = bn
aI:
	if l1 < l {
		goto aJ
	}
	O = 1
aK:
	if i&1 == 0 {
		goto aL
	}
	P = az + N
	cH = base.B2i32(P < d)
	if P < d {
		goto aM
	}
	bo = O
aN:
	bp = l + L + bo
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	if P < d {
		goto aO
	}
	bq = d
aP:
	br = bp
	bs = P - bq
	aA = k + 8
	bt = i - 1
aQ:
	if i == 1 {
		v = aA
		goto b
	}
	bu = br
	bv = bs
	bw = bt
	Q = aA
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = bv + N
	cI = base.B2i32(R < d)
	if R < d {
		goto aS
	}
	bx = O
aT:
	by = bu + L + bx
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	bz = 0
	if R < d {
		goto aU
	}
	bA = d
aV:
	S = R - bA + N
	cJ = base.B2i32(S < d)
	if S < d {
		goto aW
	}
	bB = O
aX:
	bC = by + L + bB
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = bC
	if S < d {
		goto aY
	}
	bD = d
aZ:
	bE = Q + 8
	bF = bw - 2
	if bF != 0 {
		bu = bC
		bv = S - bD
		bw = bF
		Q = bE
		goto aR
	}
	v = bE
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
k:
	bG = 0
a0:
	if bG == 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = l2 & (0 - cC)
	goto ax
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = (h + a9 - 1) & (0 - a9)
	goto az
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = cD + h
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	bG = 1
	goto a0
aD:
	av = au & 7
	if av != 0 {
		goto a1
	}
	bd = au
	ax = k
a2:
	if uint32(i) < 7 {
		v = ax
		goto b
	}
	be = bd
	f = ax
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+24))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l1
	bf = 8
	*(*int32)(unsafe.Add(a, uint32(f+bf))) = l1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l1
	bg = f + 32
	bh = be - bf
	if bh != 0 {
		be = bh
		f = bg
		goto a3
	}
	v = bg
	goto b
a1:
	ba = av
	aw = k
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = l1
	bb = aw + 4
	bc = ba - 1
	if bc != 0 {
		ba = bc
		aw = bb
		goto a4
	}
	bd = i - av + 1
	ax = bb
	goto a2
aE:
	v = bk
	goto b
aF:
	az = 0 - bl
	goto aG
aH:
	N = 0 - bn
	goto aI
aJ:
	O = -1
	goto aK
aL:
	br = l
	bs = az
	aA = bk
	bt = i
	goto aQ
aM:
	bo = 0
	goto aN
aO:
	bq = 0
	goto aP
aS:
	bx = 0
	goto aT
aU:
	bA = bz
	goto aV
aW:
	bB = bz
	goto aX
aY:
	bD = 0
	goto aZ
r:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = U & (0 - cK)
	goto s
t:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = (n + bH - 1) & (0 - bH)
	goto u
v:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = cL + n
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	ce = 1
	goto V
y:
	aG = aF & 7
	if aG != 0 {
		goto a5
	}
	bL = aF
	aI = o
a6:
	if uint32(j) < 7 {
		w = aI
		goto a
	}
	bM = bL
	g = aI
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+24))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l1
	bN = 8
	*(*int32)(unsafe.Add(a, uint32(g+bN))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+4))) = l1
	bO = g + 32
	bP = bM - bN
	if bP != 0 {
		bM = bP
		g = bO
		goto a7
	}
	w = bO
	goto a
a5:
	bI = aG
	aH = o
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = l1
	bJ = aH + 4
	bK = bI - 1
	if bK != 0 {
		bI = bK
		aH = bJ
		goto a8
	}
	bL = j - aG + 1
	aI = bJ
	goto a6
z:
	w = bS
	goto a
A:
	aK = 0 - bT
	goto B
C:
	X = 0 - bV
	goto D
E:
	Y = -1
	goto F
G:
	bZ = p
	b0 = aK
	aL = bS
	b1 = j
	goto L
H:
	bW = 0
	goto I
J:
	bY = 0
	goto K
N:
	b5 = 0
	goto O
P:
	b8 = b7
	goto Q
R:
	b9 = b7
	goto S
T:
	cb = 0
	goto U
}
func Fn21256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, f, c, t, i, j, g, h, k, u, v, l, d, e, w, x int32
	var n, o, p, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s + 1
	if 65535 < uint32(f) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	i = t << 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	g = i | j
	if uint32(g) < uint32(f) {
		goto b
	}
	h = g
c:
	k = h - g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	l = u | v<<8
	if uint32(k) < uint32(l) {
		goto d
	}
e:
	p = 0
	q = p
	r = p
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return 0
b:
	h = f
	goto c
d:
	d = c + k<<1 + 10
	e = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = w | x<<8
	if n != 0 {
		q = e
		r = n
		goto f
	}
	if 65534 < uint32(e) {
		goto h
	}
	o = e + 1
	if uint32(0-(i+j)+o) < uint32(l) {
		d = d + 2
		e = o
		goto g
	}
	goto e
h:
	m.StepsLeft = b
	return 0
}
func Fn21407(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, j, k, l, n, o, f, p, q, r, s, t int32
	var u, v, w, g, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	if e != 0 {
		goto e
	}
f:
	if c != 0 {
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	Fn20802(m, n, l0+820)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+840))
	m.StepsLeft = b - 1
	Fn20720(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+840)) = 0
	m.StepsLeft = b - 1
	Fn20802(m, f, l0+824)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	m.StepsLeft = b - 1
	Fn20720(m, h, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = 0
	m.StepsLeft = b - 1
	Fn20802(m, d, l0+740)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20802(m, d, l0+748)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = g
	m.StepsLeft = b - 1
	Fn21408(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, n, o, p, e, q, f, g, h, r, s, t int32
	var u, i, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if k != 3 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if d == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	e = Fn20776(m, n, 4, o, p, d, c+12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = e
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	h = g << 2
	if h != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = s
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	base.MemoryCopy(m, e, r, h)
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	i = u + l1<<2
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v + l2
	goto f
}
func Fn21519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var r, e, s, j, f, t, E, b, F, k, G, u, H, l, I, J int32
	var n, g, h, K, o, p, v, q, w, x, L, N, d, y int32
	var z, i, A, B, C, D, O int64
	_ = K
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if e == r {
		m.StepsLeft = c
		return 6
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s != 0 {
		j = 8
		f = s
		t = r
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			E = *(*int32)(unsafe.Add(a, uint32(e)+28))
			b = E + j
			F = *(*int32)(unsafe.Add(a, uint32(b-8)))
			if F != l2 {
				d = f
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(b-4)))
				if l1 < k {
					G = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(l3))) = G
					d = f
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(b+4)))
					if u < l1 {
						H = *(*int32)(unsafe.Add(a, uint32(b+8)))
						*(*int32)(unsafe.Add(a, uint32(l3))) = H
						d = f
					} else {
						l = l1 - k
						I = *(*int32)(unsafe.Add(a, uint32(b+8)))
						J = *(*int32)(unsafe.Add(a, uint32(b)))
						n = I - J
						g = u - k
						h = 0
						z = base.I64_extend_i32_s(g)
						K = base.B2i32(g < h)
						if g < h {
							i = 0 - z
						} else {
							i = z
						}
						if i == 0 {
							o = 2147483647
						} else {
							A = base.I64_extend_i32_s(n)
							if n < 0 {
								B = 0 - A
							} else {
								B = A
							}
							C = base.I64_extend_i32_s(l)
							if l < 0 {
								D = 0 - C
							} else {
								D = C
							}
							O = base.I64_div_u_s(B*D+int64(uint64(i)>>1), i)
							o = base.I32_wrap_i64(O)
						}
						p = 0
						v = l>>31 | 1
						if n < p {
							q = p - v
						} else {
							q = v
						}
						if g < h {
							w = p - q
						} else {
							w = q
						}
						if w < 0 {
							x = h - o
						} else {
							x = o
						}
						L = *(*int32)(unsafe.Add(a, uint32(b)))
						*(*int32)(unsafe.Add(a, uint32(l3))) = x + L
						N = *(*int32)(unsafe.Add(a, uint32(e)+32))
						d = N
					}
				}
			}
			y = t + 1
			if uint32(y) < uint32(d) {
				j = j + 20
				f = d
				t = y
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = c
	return 0
}
func Fn21575(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, g, h, b, i, e, j, k, l, n int32
	var o, p, q, r, s, t, u int64
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = c - 1
	b = Fn20718(m, h, 68, d+12)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		o = *(*int64)(unsafe.Add(a, uint32(l0)+20))
		*(*int64)(unsafe.Add(a, uint32(b))) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int32)(unsafe.Add(a, uint32(l0)+62))
		*(*int32)(unsafe.Add(a, uint32(b)+38)) = k
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
		*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(l)
		s = *(*int64)(unsafe.Add(a, uint32(l0)+68))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l0)+76))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l0)+84))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
		*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 1398163232
		*(*int32)(unsafe.Add(a, uint32(l1)+152)) = b
		n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn21663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, c, d, e, n, o, p, E, f, q, g, r, F, h, s, i int32
	var j, t, u, v, w, x, y, z, A, B, G, k, C, D int32
	l = 0
	if l3 != 1 {
		goto a
	}
	x = l0
	y = l1
	z = l2
	A = l
b:
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	k = B + G
	C = k + A
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	D = base.B2i32(uint32(k) < uint32(B)) | base.B2i32(uint32(C) < uint32(k))
c:
	m.StepsLeft = b
	return D
a:
	c = l0
	d = l1
	e = l2
	n = l3 & -2
	o = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	f = p + E
	q = o + f
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	g = 4
	r = *(*int32)(unsafe.Add(a, uint32(e+g)))
	F = *(*int32)(unsafe.Add(a, uint32(d+g)))
	h = r + F
	s = h + (base.B2i32(uint32(f) < uint32(p)) | base.B2i32(uint32(q) < uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c+g))) = s
	i = base.B2i32(uint32(h) < uint32(r)) | base.B2i32(uint32(s) < uint32(h))
	j = 8
	t = c + j
	u = e + j
	v = d + j
	w = n - 2
	if w != 0 {
		c = t
		d = v
		e = u
		n = w
		o = i
		goto d
	}
	if l3&1 == 0 {
		D = i
		goto c
	}
	x = t
	y = v
	z = u
	A = i
	goto b
}
func Fn21665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, c, d, e, l, f, n, o, p, g, q, r, s, t, h, i int32
	var u, v, w, x, y, z, A, j, B, C, D, E int32
	k = 0
	if l3 != 1 {
		goto a
	}
	y = l0
	z = l1
	A = l2
	j = k
b:
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = B - C
	*(*int32)(unsafe.Add(a, uint32(y))) = D - j
	E = base.B2i32(uint32(B) < uint32(C)) | base.B2i32(uint32(D) < uint32(j))
c:
	m.StepsLeft = b
	return E
a:
	c = l0
	d = l1
	e = l2
	l = l3 & -2
	f = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = n - o
	*(*int32)(unsafe.Add(a, uint32(c))) = p - f
	g = 4
	q = *(*int32)(unsafe.Add(a, uint32(d+g)))
	r = *(*int32)(unsafe.Add(a, uint32(e+g)))
	s = q - r
	t = base.B2i32(uint32(n) < uint32(o)) | base.B2i32(uint32(p) < uint32(f))
	*(*int32)(unsafe.Add(a, uint32(c+g))) = s - t
	h = base.B2i32(uint32(q) < uint32(r)) | base.B2i32(uint32(s) < uint32(t))
	i = 8
	u = c + i
	v = e + i
	w = d + i
	x = l - 2
	if x != 0 {
		c = u
		d = w
		e = v
		l = x
		f = h
		goto d
	}
	if l3&1 == 0 {
		E = h
		goto c
	}
	y = u
	z = w
	A = v
	j = h
	goto b
}
func Fn21736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var x, f, y, an, ao, z, ap, g, A, B, h, i, C, j, D, E int32
	var F, G, c, H, I, k, J, K, L, N, O, P, Q, R, l, n int32
	var o, S, T, aq, p, q, U, V, d, r, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, s, t, af, ag, ah, ai, aj, ak, al, u, am, v int32
	var w int32
	x = 1
	f = l3 - x
	y = f << 2
	an = *(*int32)(unsafe.Add(b, uint32(l2+y)))
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = an * ao
	if l3 == x {
		v = l0
		w = z
	} else {
		ap = *(*int32)(unsafe.Add(b, uint32(l1+y)))
		g = *(*int32)(unsafe.Add(b, uint32(l2)))
		A = int32(uint32(g) >> 16)
		B = g & 65535
		h = l0
		i = l1
		C = f
		j = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			D = *(*int32)(unsafe.Add(b, uint32(i)))
			E = 65535
			F = D & E
			G = F * B
			c = 16
			H = int32(uint32(D) >> (uint(c) % 32))
			I = H * B
			k = I + F*A + int32(uint32(G)>>(uint(c)%32))
			J = G&E + j + k<<(uint(c)%32)
			*(*int32)(unsafe.Add(b, uint32(h))) = J
			K = H * A
			if uint32(k) < uint32(I) {
				L = K + 65536
			} else {
				L = K
			}
			N = int32(uint32(k)>>(uint(c)%32)) + L + base.B2i32(uint32(J) < uint32(j))
			O = 4
			P = C - 1
			if P != 0 {
				h = h + O
				i = i + O
				C = P
				j = N
				continue
			}
			break
			break
		}
		Q = N + z + ap*g
		R = l0 + 4
		if l3 < 3 {
			v = R
			w = Q
		} else {
			l = R
			n = l2 + 4
			o = l3<<2 + l1 - 8
			S = Q
			T = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aq = *(*int32)(unsafe.Add(b, uint32(o)))
				p = T - 1
				q = *(*int32)(unsafe.Add(b, uint32(n)))
				U = int32(uint32(q) >> 16)
				V = q & 65535
				d = l
				r = l1
				W = p
				X = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					Y = *(*int32)(unsafe.Add(b, uint32(d)))
					Z = *(*int32)(unsafe.Add(b, uint32(r)))
					aa = 65535
					ab = Z & aa
					ac = ab * V
					e = 16
					ad = int32(uint32(Z) >> (uint(e) % 32))
					ae = ad * V
					s = ae + ab*U + int32(uint32(ac)>>(uint(e)%32))
					t = Y + ac&aa + s<<(uint(e)%32)
					af = X + t
					*(*int32)(unsafe.Add(b, uint32(d))) = af
					ag = U * ad
					if uint32(s) < uint32(ae) {
						ah = ag + 65536
					} else {
						ah = ag
					}
					ai = int32(uint32(s)>>(uint(e)%32)) + ah + base.B2i32(uint32(t) < uint32(Y)) + base.B2i32(uint32(af) < uint32(t))
					aj = 4
					ak = W - 1
					if ak != 0 {
						d = d + aj
						r = r + aj
						W = ak
						X = ai
						continue
					}
					break
					break
				}
				al = ai + S + aq*q
				u = 4
				am = l + u
				if 1 < uint32(p) {
					l = am
					n = n + u
					o = o - u
					S = al
					T = p
					continue
				}
				break
				break
			}
			v = am
			w = al
		}
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = w
	m.StepsLeft = a
	return
}
func Fn21815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, k, l, A, f, B, g, n, o, C, h, D, i, p int32
	var q, j, r, s, t, u, v, w, x, y, E, F, z int32
	if l4 == 1 {
		goto a
	}
	c = l1
	d = l2
	e = l3
	k = 0
	l = l4 & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != 0 {
		goto c
	}
	f = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + B
	n = k + g
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = 4
	C = *(*int32)(unsafe.Add(a, uint32(e+o)))
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = h + D
	p = i + (base.B2i32(uint32(g) < uint32(f)) | base.B2i32(uint32(n) < uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c+o))) = p
	q = base.B2i32(uint32(i) < uint32(h)) | base.B2i32(uint32(p) < uint32(i))
	j = 8
	r = c + j
	s = e + j
	t = d + j
	u = l - 2
	if u != 0 {
		c = r
		d = t
		e = s
		k = q
		l = u
		goto b
	}
	if l4&1 == 0 {
		goto g
	}
	v = r
	w = t
	x = s
	y = q
h:
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 != 0 {
		goto i
	}
	z = 0
j:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + z + y
g:
	m.StepsLeft = b
	return
a:
	v = l1
	w = l2
	x = l3
	y = 0
	goto h
c:
	f = A
	goto d
e:
	h = C
	goto f
i:
	z = F
	goto j
}
func Fn22030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, k int32
	var e, l, n, o int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < g {
		goto a
	}
	m.StepsLeft = c - 1
	h = Fn26283(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	m.StepsLeft = c - 1
	i = Fn26283(m, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	m.StepsLeft = c - 1
	j = Fn26283(m, l4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c - 1
	Fn22029(m, l0, l1, b+16, b+8, b, 1, l5)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	d = 9104265
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8760908
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	goto c
b:
	m.StepsLeft = c
	return
}
func Fn22085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, v, w, x, y, z, c, A, k, B, l, n, g, o int32
	var p, C, h, q, r, D, s, E, t, F, d, G, u, e, H, I int32
	var i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 1
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(f)+32))
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			w = *(*int32)(unsafe.Add(a, uint32(b)))
			x = int32(*(*uint16)(unsafe.Add(a, uint32(w+int32(uint32(l1)>>5)&134217726))))
			d = x + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				y = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if y <= l1 {
					z = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = z - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if A != 0 {
						k = 128
					} else {
						k = 2040
					}
					B = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+k))))
					l = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+B<<1))))
					n = l & 65535
					g = int32(uint32(l1) >> 4)
					o = g & 31
					if 0 <= l {
						p = 1
						C = int32(*(*uint16)(unsafe.Add(a, uint32(c+o<<(uint(p)%32)+n<<(uint(p)%32)))))
						t = C
					} else {
						h = 1
						q = 2
						r = c + n&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(o)>>(uint(q)%32))&6
						D = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
						s = g & 7 << (uint(h) % 32)
						E = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
						t = D<<(uint(s+q)%32)&196608 | E
					}
					d = t + l1&15
				}
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = F - 1
			}
		}
		G = int32(*(*uint16)(unsafe.Add(a, uint32(v+d<<1))))
		u = G
	} else {
		u = 1
	}
	e = u & 65535
	if e == 65024 {
		i = j
	} else {
		H = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
		if uint32(e) < uint32(H) {
			i = j
		} else {
			I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
			i = base.B2i32(uint32(e) < 64513) & base.B2i32(uint32(I) <= uint32(e))
		}
	}
	return i
}
func Fn22094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, u, b, v, w, x, y, z, d, A, k, B, l, n, g int32
	var o, p, C, h, q, r, D, s, E, t, F, e, G, f, H, I int32
	var J, i int32
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if l1 < u {
		i = j
	} else {
		if l1&-1024 != 55296 {
			b = *(*int32)(unsafe.Add(a, uint32(c)+32))
			v = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(l1) <= 65535 {
				w = *(*int32)(unsafe.Add(a, uint32(b)))
				x = int32(*(*uint16)(unsafe.Add(a, uint32(w+int32(uint32(l1)>>5)&134217726))))
				e = x + l1&63
			} else {
				if uint32(l1) <= 1114111 {
					y = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if y <= l1 {
						z = *(*int32)(unsafe.Add(a, uint32(b)+12))
						e = z - 2
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(b)))
						A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
						if A != 0 {
							k = 128
						} else {
							k = 2040
						}
						B = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+k))))
						l = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+B<<1))))
						n = l & 65535
						g = int32(uint32(l1) >> 4)
						o = g & 31
						if 0 <= l {
							p = 1
							C = int32(*(*uint16)(unsafe.Add(a, uint32(d+o<<(uint(p)%32)+n<<(uint(p)%32)))))
							t = C
						} else {
							h = 1
							q = 2
							r = d + n&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(o)>>(uint(q)%32))&6
							D = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
							s = g & 7 << (uint(h) % 32)
							E = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
							t = D<<(uint(s+q)%32)&196608 | E
						}
						e = t + l1&15
					}
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(b)+12))
					e = F - 1
				}
			}
			G = int32(*(*uint16)(unsafe.Add(a, uint32(v+e<<1))))
			f = G
		} else {
			f = 1
		}
		H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		if uint32(f) < uint32(H) {
			i = j
		} else {
			I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
			J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
			i = base.B2i32(uint32(f) < uint32(I)) & base.B2i32(uint32(J) <= uint32(f))
		}
	}
	return i
}
func Fn22246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, J, K, L, N, n, O, P, o, d, c, g, e, v, w int32
	var h, x, y, i, j, z, A, B, C, D, p, Q, k, q, E, F int32
	var r, R, s, S, T, U, l, V, t, u, W, X, Y, Z, aa, ab int32
	var ac, ad, G int32
	var H, ae int64
	_, _, _ = L, Q, ac
	I = m.G0
	f = I - 16
	m.G0 = f
	if l1 < 0 {
		goto f
	}
	n = l0 + 480
	H = base.I64_extend_i32_u(l1)
	m.StepsLeft = b - 1
	Fn23294(m, n, H)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn23293(m, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	c = base.I32_wrap_i64(ae)
	g = d + 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = g + e<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if c < w {
		s = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = g + h<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < c {
		s = o
		goto b
	}
	if c == w {
		goto g
	}
	if c != y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	r = x
c:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	s = 1
b:
	if s == 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	V = 0
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+600)) = u
	*(*uint8)(unsafe.Add(a, uint32(t)+656)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l+W<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(t)+604)) = X
	if base.B2i32(u != l1)|base.B2i32(l1 <= c) == 0 {
		goto k
	}
d:
	if l1 == u {
		G = 1
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	G = 0
l:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	r = v
	goto c
h:
	if e != h {
		goto n
	}
	E = e
o:
	F = (E - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	r = g + F<<2
	goto c
n:
	i = e
	j = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j < i {
		goto q
	}
	z = 0
r:
	A = 2
	B = base.I32_div_s(i+j+z, A)
	C = 127
	D = B & C
	p = *(*int32)(unsafe.Add(a, uint32(g+D<<(uint(A)%32))))
	Q = base.B2i32(c < p)
	if c < p {
		goto s
	}
	k = (B + 1) & C
t:
	if c < p {
		goto u
	}
	q = j
v:
	if k != q {
		i = k
		j = q
		goto p
	}
	E = k
	goto o
q:
	z = 128
	goto r
s:
	k = i
	goto t
u:
	q = D
	goto v
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	m.StepsLeft = b - 1
	T = Fn22263(m, S, c, f+12)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto m
	}
	goto j
k:
	m.StepsLeft = b - 1
	Y = Fn23297(m, n, H)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto e
	}
	goto d
	goto d
}
func Fn22451(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 159 {
		return base.B2i32(l0 == 9) | base.B2i32(l0 == 32)
	}
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[144]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[144]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[145]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[144]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[144]))))
	return base.B2i32(h&31 == 12)
}
func Fn22483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, q, g, r, s, t, u, v, w, x, h, i, d, e, j, y int32
	var z, k, l, A, n, B, o, C, D, p, c int32
	f = 0
	if l0 == l1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	r = *(*int32)(unsafe.Add(a, uint32(q-g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t-g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if s != v {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		c = f
		goto a
	}
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i <= 0 {
		c = h
		goto a
	}
	d = 60
	e = f
	j = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d))))
	if y != z {
		goto b
	}
	k = l0 + e
	l = 40
	A = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = l1 + e
	B = *(*int32)(unsafe.Add(a, uint32(n+l)))
	if A != B {
		goto b
	}
	o = 16
	C = *(*int32)(unsafe.Add(a, uint32(k+o)))
	D = *(*int32)(unsafe.Add(a, uint32(n+o)))
	if C != D {
		goto b
	}
	p = j - 1
	if p != 0 {
		d = d + 2
		e = e + 4
		j = p
		goto d
	}
	c = h
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	c = 0
	goto a
b:
	goto e
}
func Fn22509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, g, j, d, h, i, c, e, q, f, k, r, s, l, t, u int32
	var n, o, v, w, x int32
	p = l1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if j == 0 {
		goto c
	}
	d = g + 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if h <= g {
		goto d
	}
	n = h
	o = j
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = d
	*(*uint16)(unsafe.Add(b, uint32(o+(n-d)<<1))) = uint16(p)
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return g
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn21881(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a
	return x
d:
	i = h
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = i << 1
	if c <= d {
		i = c
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn21879(m, i<<2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	k = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if f <= 0 {
		goto b
	}
	l = f << 1
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, e+(c-f)<<(uint(k)%32), r+(s-f)<<(uint(k)%32), l)
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn21881(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+88)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+84)) = e
		n = c
		o = e
		goto e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn22792(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, e, h, f, i, j, k, s, t, c, l, n, o, u int32
	var p, g, v int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if q == 0 {
		goto a
	}
	d = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = d * 12
	h = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h + 1
	if r <= f {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = 12
	k = e + j
	s = *(*int32)(unsafe.Add(b, uint32(i+e+j)))
	if s < 0 {
		e = k
		h = f
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = t - 1
	c = k + i
	l = *(*int32)(unsafe.Add(b, uint32(c+4)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = 0
	if base.B2i32(p == g)|base.B2i32(l == g) == g {
		goto g
	}
d:
	*(*int64)(unsafe.Add(b, uint32(c))) = 2147483648
	*(*int32)(unsafe.Add(b, uint32(c+8))) = 0
	d = f
	goto e
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn22911(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, b, k, l, d, n, o, w, x, p, y, z, e, g, h, q int32
	var r, i, s, t, A, u, v, j int32
	f = 0
	b = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if b <= f {
		j = b
		goto a
	}
	k = b & 3
	l = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 4 <= uint32(b) {
		goto b
	}
	q = b
	r = f
c:
	i = l + r<<2
	s = q
	t = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(c, uint32(i)))
	u = A + s*1000003
	v = t - 1
	if v != 0 {
		i = i + 4
		s = u
		t = v
		goto d
	}
	j = u
a:
	m.StepsLeft = a
	return j
b:
	d = l
	n = b
	o = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(c, uint32(d+12)))
	x = *(*int32)(unsafe.Add(c, uint32(d+8)))
	p = 4
	y = *(*int32)(unsafe.Add(c, uint32(d+p)))
	z = *(*int32)(unsafe.Add(c, uint32(d)))
	e = 1000003
	g = w + (x+(y+(z+n*e)*e)*e)*e
	h = o + p
	if b&2147483644 != h {
		d = d + 16
		n = g
		o = h
		goto e
	}
	if k == 0 {
		j = g
		goto a
	}
	q = g
	r = h
	goto c
}
func Fn22946(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, d, n, o, p, q, r, e, f, s, t int32
	var g, u int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h|i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if j&1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn22895(m, l0, o+1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = r << 2
	if e != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + 1
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21881(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.StepsLeft = b
	return l0
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l<<2 - 4
	if d != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n - 1
	goto f
g:
	base.MemoryCopy(m, c, c+4, d)
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, f+4, f, e)
	goto e
}
func Fn22978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, o, p, q int32
	var e int64
	_ = p
	f = m.G0
	b = f - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h|i != 0 {
		goto d
	}
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25677624
	d = b + 28
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	m.StepsLeft = c - 1
	Fn22980(m, l0, d, l3, b+48, 1, b+8, 0, l4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn22981(m, l0, b+48)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.StepsLeft = c - 1
	p = Fn23018(m, b+48)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 30
	goto b
a:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65538
	goto c
}
func Fn23081(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, h, i, e, j, k, f, l, c, g int32
	b = 0
	if l0 < b {
		c = b
		goto a
	}
	if uint32(l0) <= 75 {
		goto b
	}
	if uint32(l0) < 4096 {
		c = b
		goto a
	}
	if uint32(l0) <= 4122 {
		goto c
	}
	if uint32(l0) <= 16383 {
		goto d
	}
	if 16397 < uint32(l0) {
		goto e
	}
	f = l0 - 16384
	if 13 <= uint32(f) {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[148])))
	c = l
a:
	return c
e:
	if l0&2147483646 == 28672 {
		goto f
	}
	g = 0
g:
	return g
b:
	d = l0 * 12
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
		return i
	}
	return 2
c:
	e = l0 * 20
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
		return k
	}
	return 2
d:
	return base.B2i32(l0&12287 == 8192)
f:
	g = 2
	goto g
}
func Fn23222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, c, k, d, e, l, n, o, p, q, r, s, f int32
	var g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25696456
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	if l1 == b {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		g = 4294967295
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		i = base.I32_div_s(h, int32(2))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(a, uint32(j)+44))
		if c != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)+4))
			d = k
		} else {
			d = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4294967296
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if l < e {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			o = *(*int32)(unsafe.Add(a, uint32(n)+8))
			p = *(*int32)(unsafe.Add(a, uint32(o+0)))
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
			q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			r = *(*int32)(unsafe.Add(a, uint32(q)+8))
			s = *(*int32)(unsafe.Add(a, uint32(r+4)))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s - 1
		}
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	return l0
}
func Fn23305(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, l, h, d, b, n, o, i, j, e int32
	var k, f int64
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < l {
		e = g
		goto a
	}
	if 18446744071562067967 <= uint64(l2-2147483648) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return e
d:
	m.StepsLeft = c - 1
	b = Fn23301(m, l0, 0, l3)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25697992
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if l2 == -1 {
		goto f
	}
	i = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	k = 0
	if k < l2 {
		goto h
	}
	f = k
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	j = base.I32_wrap_i64(f)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = b
	goto a
b:
	if l2 == 0 {
		goto j
	}
	h = l1
k:
	if l1 != 0 {
		goto l
	}
	d = h
m:
	if d != 0 {
		goto d
	}
	goto c
j:
	h = 25697988
	goto k
l:
	d = l1
	goto m
e:
	m.StepsLeft = c
	return 0
f:
	i = 6
	goto g
h:
	f = l2
	goto i
}
func Fn23375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, c, g, h, q, j, d, r, i, s, e, t, u, k, l int32
	var n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n+l<<2))) = l1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k
	n = i
	o = k + 1
	goto c
d:
	f = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < -1 {
		e = f
		goto a
	}
	g = c + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < h {
		goto g
	}
	if 1073741823 < h {
		e = f
		goto a
	}
	j = h << 1
	if g < j {
		goto h
	}
	d = g
i:
	if 536870911 < uint32(d) {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn21880(m, r, d<<2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i != 0 {
		goto f
	}
	e = 7
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = c
	n = q
	o = g
	goto c
h:
	d = j
	goto i
b:
	m.StepsLeft = b
	return
}
func Fn23445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, c, aj, ak, al, Q, am, an, ao, ap, aq, ar, as, R, at, au int32
	var d, av, S, T, U, x, y, k, l, z, V, A, B, n, o, C int32
	var W, p, D, q, r, E, X, F, Y, e, g, f, j, aw, G, s int32
	var t, H, Z, I, aa, ab, J, u, K, v, ac, ad, ae, L, N, w int32
	var af, O, ag, ah, P, h, i, ax, ay, az int32
	_ = ap
	ai = m.G0
	c = ai - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	m.StepsLeft = b - 1
	aj = Fn23404(m, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < al {
		goto d
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57555588
	m.StepsLeft = b - 1
	am = Fn21986(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23438(m, aj, c+8, 0, c+4, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57555588
	m.StepsLeft = b - 1
	ap = Fn21981(m, am)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ar {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(as)+16))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+92))
	m.StepsLeft = b - 1
	d = m.T0[au].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if (l1^d)&3 != 0 {
		goto g
	}
	S = 0
	T = base.B2i32(l2 != S)
	if d&3 == S {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(U)
	if U == 0 {
		goto j
	}
	x = 1
	y = l1 + x
	k = l2 - x
	l = 0
	z = d + x
	if base.B2i32(z&3 == l)|base.B2i32(k == l) == l {
		goto k
	}
	e = k
	g = z
	f = y
	j = base.B2i32(k != l)
c:
	if j == 0 {
		P = f
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aw == 0 {
		goto l
	}
	if uint32(e) < 4 {
		u = e
		K = g
		v = f
		goto f
	}
	G = e
	s = g
	t = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = -2139062144
	if (16843008-H|H)&Z != Z {
		ac = G
		ad = s
		ae = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	I = 4
	aa = t + I
	ab = s + I
	J = G - I
	if 3 < uint32(J) {
		G = J
		s = ab
		t = aa
		goto m
	}
	u = J
	K = ab
	v = aa
f:
	if u == 0 {
		P = v
		goto e
	}
	ac = u
	ad = K
	ae = v
n:
	L = ac
	N = ad
	w = ae
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(af)
	if af == 0 {
		goto p
	}
	O = 1
	ag = w + O
	ah = L - O
	if ah != 0 {
		L = ah
		N = N + O
		w = ag
		goto o
	}
	P = ag
e:
	h = 0
	i = P
b:
	if h != 0 {
		goto q
	}
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn23400(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	if az == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
d:
	m.G0 = c + 224
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	u = l2
	K = d
	v = l1
	goto f
h:
	e = l2
	g = d
	f = l1
	j = T
	goto c
i:
	e = l2
	g = d
	f = l1
	j = T
	goto c
j:
	h = l2
	i = l1
	goto b
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	if V == 0 {
		h = k
		i = y
		goto b
	}
	A = 2
	B = l1 + A
	n = l2 - A
	o = 0
	C = d + A
	if base.B2i32(C&3 == o)|base.B2i32(n == o) != o {
		e = n
		g = C
		f = B
		j = base.B2i32(n != o)
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(W)
	if W == 0 {
		h = n
		i = B
		goto b
	}
	p = 3
	D = l1 + p
	q = l2 - p
	r = 0
	E = d + p
	if base.B2i32(E&p == r)|base.B2i32(q == r) != r {
		e = q
		g = E
		f = D
		j = base.B2i32(q != r)
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(X)
	if X == 0 {
		h = q
		i = D
		goto b
	}
	F = 4
	Y = l2 - F
	e = Y
	g = d + F
	f = l1 + F
	j = base.B2i32(Y != 0)
	goto c
l:
	h = e
	i = f
	goto b
p:
	h = L
	i = w
	goto b
q:
	base.MemoryFill(m, i, int32(0), h)
	goto r
}
func Fn23482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, i, n, o, p, q, e, r, s, t, u, f, v, w, x int32
	var y, z, j, A, B, C, D, g, E, c, F, k, h int32
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < l {
		h = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		h = d
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		c = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r == 0 {
		goto e
	}
	j = e
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if A != 0 {
		c = j
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g {
		c = g
		goto a
	}
	E = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(E)
	c = g
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = 0
	h = base.B2i32(F != k) & base.B2i32(c <= k)
c:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+124))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		c = f
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if v == 0 {
		goto g
	}
d:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(x)
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(y)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	j = f
	goto f
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if w != 0 {
		goto h
	}
	goto d
	goto d
}
func Fn23501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, c, p, g, q, h, r, i, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, k, d, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, l, e, ap, aq, j int32
	var ar, as, at, au, n int32
	_, _, _, _, _ = v, z, B, ar, at
	f = 0
	o = m.G0
	c = o - 576
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l3)))
	if p <= f {
		goto e
	}
	n = f
f:
	m.G0 = c + 576
	m.StepsLeft = a
	return n
e:
	m.StepsLeft = a - 1
	g = Fn26041(m, l1, 25438184, 25438488, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn21983(m, c+372)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn21983(m, c+168)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+48))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, g, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+44))
	m.StepsLeft = a - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, g, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn22006(m, h, 57551915, c, 157, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < D {
		j = f
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn21936(m, c, 57555548)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	F = Fn21936(m, c, 8694271)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	G = Fn21936(m, c, 8431016)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	H = Fn21936(m, c, 8819437)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	I = Fn21936(m, c, 8617179)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	J = Fn21936(m, c, 8632950)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	K = Fn21936(m, c, 8820660)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	L = Fn21936(m, c, 8417801)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	N = Fn21936(m, c, 8694213)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	O = Fn21936(m, c, 8617278)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	P = Fn21936(m, c, 8820025)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Q = Fn21936(m, c, 8820538)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	R = Fn21936(m, c, 8625176)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	S = Fn21936(m, c, 8989782)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	T = Fn21936(m, c, 8645349)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	U = Fn21936(m, c, 8834251)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	V = Fn21936(m, c, 8835665)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	W = Fn21936(m, c, 8833870)
	b = m.M
	a = m.StepsLeft
	if W != 0 {
		goto x
	}
	k = 17
y:
	d = k
a:
	if d == -1 {
		j = f
		goto d
	}
	m.StepsLeft = a - 1
	X = Fn21936(m, c, 57555548)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Y = Fn21936(m, c, 8694271)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Z = Fn21936(m, c, 8431016)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aa = Fn21936(m, c, 8819437)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	ab = Fn21936(m, c, 8617179)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	ac = Fn21936(m, c, 8632950)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ad = Fn21936(m, c, 8820660)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	ae = Fn21936(m, c, 8417801)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	af = Fn21936(m, c, 8694213)
	b = m.M
	a = m.StepsLeft
	if af == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	ag = Fn21936(m, c, 8617278)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	ah = Fn21936(m, c, 8820025)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	ai = Fn21936(m, c, 8820538)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aj = Fn21936(m, c, 8625176)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	ak = Fn21936(m, c, 8989782)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	al = Fn21936(m, c, 8645349)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	am = Fn21936(m, c, 8834251)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto O
	}
	m.StepsLeft = a - 1
	an = Fn21936(m, c, 8835665)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto P
	}
	m.StepsLeft = a - 1
	ao = Fn21936(m, c, 8833870)
	b = m.M
	a = m.StepsLeft
	if ao != 0 {
		goto Q
	}
	l = 17
R:
	e = l
b:
	m.StepsLeft = a - 1
	ap = Fn23427(m, e, i, l3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	j = ap
d:
	m.StepsLeft = a - 1
	ar = Fn21981(m, i)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	at = Fn21981(m, h)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		n = j
		goto f
	}
c:
	m.StepsLeft = a
	return 0
g:
	d = 0
	goto a
h:
	d = 1
	goto a
i:
	d = 2
	goto a
j:
	d = 3
	goto a
k:
	d = 4
	goto a
l:
	d = 5
	goto a
m:
	d = 6
	goto a
n:
	d = 7
	goto a
o:
	d = 8
	goto a
p:
	d = 9
	goto a
q:
	d = 10
	goto a
r:
	d = 11
	goto a
s:
	d = 12
	goto a
t:
	d = 13
	goto a
u:
	d = 14
	goto a
v:
	d = 15
	goto a
w:
	d = 16
	goto a
x:
	k = -1
	goto y
z:
	e = 0
	goto b
A:
	e = 1
	goto b
B:
	e = 2
	goto b
C:
	e = 3
	goto b
D:
	e = 4
	goto b
E:
	e = 5
	goto b
F:
	e = 6
	goto b
G:
	e = 7
	goto b
H:
	e = 8
	goto b
I:
	e = 9
	goto b
J:
	e = 10
	goto b
K:
	e = 11
	goto b
L:
	e = 12
	goto b
M:
	e = 13
	goto b
N:
	e = 14
	goto b
O:
	e = 15
	goto b
P:
	e = 16
	goto b
Q:
	l = -1
	goto R
}
func Fn23545(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, e, k, x, y, z, d, c, A, B, C, o, f, D, E int32
	var F, G, H, I, J, K, L, p, g, N, O, P, Q, R, S, T int32
	var U, V, W, X int32
	var Y, Z, q, aa, ab, ac, r, ad int64
	var i, s, t, l, j, u, v, n, ae float64
	_, _, _, _ = D, I, N, W
	h = 0
	w = m.G0
	e = w - 832
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+828)) = h
	m.StepsLeft = b - 1
	k = Fn21985(m, e+4, 8694203, h, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn25375(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = e + 828
	m.StepsLeft = b - 1
	c = Fn23433(m, e+208, y, k, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+610)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c))) = 57555992
	C = m.G0
	o = 16
	f = C - o
	m.G0 = f
	m.StepsLeft = b - 1
	D = Fn26075(m, f)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	q = 1000
	aa = base.I64_div_s(Z, q)
	i = base.F64_convert_i64_s(Y*q + aa)
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	I = Fn21981(m, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+828))
	if K <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	W = Fn23435(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		m.G0 = e + 832
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
h:
	s = float64(1.838821689216e+17)
	if base.F64_gt(i, s) != 0 {
		goto k
	}
	t = float64(-1.84303902528e+17)
	if base.F64_lt(i, t) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn22159(m, i)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		l = i
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if F != 0 {
		l = s
		goto d
	}
	goto c
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if G != 0 {
		l = t
		goto d
	}
	goto c
i:
	L = m.G0
	p = 16
	g = L - p
	m.G0 = g
	m.StepsLeft = b - 1
	N = Fn26075(m, g)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(g)))
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	r = 1000
	ad = base.I64_div_s(ac, r)
	j = base.F64_convert_i64_s(ab*r + ad)
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn23467(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn23447(m, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[151])) = ae
	m.StepsLeft = b - 1
	U = Fn23451(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = U
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
m:
	u = float64(1.838821689216e+17)
	if base.F64_gt(j, u) != 0 {
		goto n
	}
	v = float64(-1.84303902528e+17)
	if base.F64_lt(j, v) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	R = Fn22159(m, j)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		n = j
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if P != 0 {
		n = u
		goto e
	}
	goto b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if Q != 0 {
		n = v
		goto e
	}
	goto b
	goto b
}
func Fn23642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, g, r, s, t, u, v, h, w, x, y, i, z, j, A int32
	var k, c, B, d, l, n, C, o, D, E, p, F, e int32
	f = 0
	if l0 == l1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	r = *(*int32)(unsafe.Add(a, uint32(q-g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t-g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if s != v {
		m.StepsLeft = b
		return 0
	}
b:
	h = 12
	w = *(*int32)(unsafe.Add(a, uint32(l1+h)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0+h)+32))
	m.StepsLeft = b - 1
	y = Fn26276(m, w, x)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(y == 0) == 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+220)))
	if i&1 != 0 {
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+220)))
	if j&1 != 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	k = base.I32_extend16_s(i)
	if k < 0 {
		goto e
	}
	c = k >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	d = base.I32_extend16_s(j)
	if d < 0 {
		goto g
	}
	l = d >> 5
h:
	if c != l {
		e = f
		goto a
	}
	n = l0 + 216
	C = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if d&2 != 0 {
		goto i
	}
	o = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if E&2 != 0 {
		goto k
	}
	p = D
l:
	m.StepsLeft = b - 1
	F = Fn26270(m, p, o, c<<1)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(base.B2i32(F == 0) != 0)
a:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+220)))
	m.StepsLeft = b
	return z & 1
e:
	c = A
	goto f
g:
	l = B
	goto h
i:
	o = l1 + 222
	goto j
k:
	p = l0 + 222
	goto l
}
func Fn23731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, h, p, i, q, j, f, r, g, k, s, l, t, u int32
	var n, v, w, e, x, y, z int32
	_ = x
	o = m.G0
	d = o - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&1 != 0 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+468)))
	if i&1 != 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto e
	}
	f = j >> 5
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+472))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto g
	}
	k = g >> 5
h:
	if f != k {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if g&2 != 0 {
		goto i
	}
	l = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&2 != 0 {
		goto k
	}
	n = t
l:
	m.StepsLeft = b - 1
	v = Fn26270(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn23024(m, e+464, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn23693(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+468)))
	if p&1 == 0 {
		e = c
		goto b
	}
	goto a
e:
	f = q
	goto f
g:
	k = r
	goto h
i:
	l = c + 470
	goto j
k:
	n = l1 + 6
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn23732(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, h, p, i, q, j, f, r, g, k, s, l, t, u int32
	var n, v, w, e, x, y, z int32
	_ = x
	o = m.G0
	d = o - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&1 != 0 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if i&1 != 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto e
	}
	f = j >> 5
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto g
	}
	k = g >> 5
h:
	if f != k {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if g&2 != 0 {
		goto i
	}
	l = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&2 != 0 {
		goto k
	}
	n = t
l:
	m.StepsLeft = b - 1
	v = Fn26270(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn23024(m, e+116, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn23693(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if p&1 == 0 {
		e = c
		goto b
	}
	goto a
e:
	f = q
	goto f
g:
	k = r
	goto h
i:
	l = c + 122
	goto j
k:
	n = l1 + 6
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn23734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, h, p, i, q, j, f, r, g, k, s, l, t, u int32
	var n, v, w, e, x, y, z int32
	_ = x
	o = m.G0
	d = o - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&1 != 0 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+596)))
	if i&1 != 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto e
	}
	f = j >> 5
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+600))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto g
	}
	k = g >> 5
h:
	if f != k {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+608))
	if g&2 != 0 {
		goto i
	}
	l = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&2 != 0 {
		goto k
	}
	n = t
l:
	m.StepsLeft = b - 1
	v = Fn26270(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn23024(m, e+592, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn23693(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+596)))
	if p&1 == 0 {
		e = c
		goto b
	}
	goto a
e:
	f = q
	goto f
g:
	k = r
	goto h
i:
	l = c + 598
	goto j
k:
	n = l1 + 6
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn23736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, h, p, i, q, j, f, r, g, k, s, l, t, u int32
	var n, v, w, e, x, y, z int32
	_ = x
	o = m.G0
	d = o - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&1 != 0 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+248)))
	if i&1 != 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto e
	}
	f = j >> 5
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+252))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto g
	}
	k = g >> 5
h:
	if f != k {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if g&2 != 0 {
		goto i
	}
	l = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&2 != 0 {
		goto k
	}
	n = t
l:
	m.StepsLeft = b - 1
	v = Fn26270(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn23024(m, e+244, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn23693(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if p&1 == 0 {
		e = c
		goto b
	}
	goto a
e:
	f = q
	goto f
g:
	k = r
	goto h
i:
	l = c + 250
	goto j
k:
	n = l1 + 6
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn23773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, c, n, i, d, j, o, e, k, p, f, q, r, g, s int32
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < n {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	d = base.I32_extend16_s(i)
	j = i & 17
	if j != 0 {
		e = h
		goto b
	}
	if d&2 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = o
b:
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d < k {
		goto f
	}
	f = d >> 5
g:
	if f == 0 {
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(q) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	e = l0 + 10
	goto b
c:
	if j != 0 {
		g = k
		goto d
	}
	if d&2 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = r
d:
	m.StepsLeft = b - 1
	Fn23774(m, g, f, c+12, l2, 0, 1, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	goto a
f:
	f = p
	goto g
h:
	g = l0 + 10
	goto d
i:
	m.StepsLeft = b
	return
}
func Fn24061(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, f, b, l, d, e, n, h, o, i, j, c int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < g {
		goto c
	}
	b = f >> 5
d:
	if b == 0 {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f&2 != 0 {
		goto e
	}
	d = l
f:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if e != 104 {
		goto g
	}
	if b < 2 {
		goto b
	}
h:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if n|32 != 105 {
		goto b
	}
	h = 1
	if b == 2 {
		c = h
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = o - 65
	j = (i<<14 | int32(uint32(i&65532)>>2)) & 65535
	if base.B2i32(9 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&771 == 0) != 0 {
		c = h
		goto a
	}
b:
	c = base.B2i32(e == 73)
a:
	return c
c:
	b = k
	goto d
e:
	d = l0 + 6
	goto f
g:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto h
	}
	if e != 105 {
		goto b
	}
	c = 1
	goto a
}
func Fn24062(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, g, b, f, j, d, e, k, l, n, c int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < h {
		goto d
	}
	b = g >> 5
e:
	if b == 0 {
		c = h
		goto a
	}
	f = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto f
	}
	d = j
g:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch e - 104 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		c = f
		goto a
	default:
	}
	if base.B2i32(e == 56)|base.B2i32(e == 79) != 0 {
		c = f
		goto a
	}
i:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto c
	}
	if base.B2i32(e != 49)|base.B2i32(b < 2) != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if k != 49 {
		goto b
	}
	if b == 2 {
		c = f
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l == 32 {
		c = f
		goto a
	}
b:
	return 0
a:
	return c
d:
	b = i
	goto e
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c = base.B2i32((n-79)&65503 == 0)
	goto a
h:
	if b < 2 {
		goto b
	}
	goto c
f:
	d = l0 + 6
	goto g
}
func Fn24066(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, l, n, o, p, q, r, e, s, t int32
	var f, u, v, w, x, y, z int32
	_, _, _, _, _, _ = o, q, s, u, w, y
	g = m.G0
	d = g - 144
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn21879(m, 280)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.G0 = d + 144
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	j = Fn23012(m, d+80, l0+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn23012(m, d+12, l0+76)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 57572224
	m.StepsLeft = a - 1
	o = Fn23012(m, c+8, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23012(m, c+76, l)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = 57572084
	e = 148
	m.StepsLeft = a - 1
	s = Fn23012(m, c+e, l0+e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 216
	m.StepsLeft = a - 1
	u = Fn23012(m, c+f, l0+f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23771(m, d+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn23771(m, d+76)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, n, o, p, g, q, h, d, i, r, e, s, j, t, u int32
	var v, w, x, y, k, l, z, A int32
	_, _, _ = o, v, z
	f = m.G0
	b = f + -64
	m.G0 = b
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677624
	m.StepsLeft = c - 1
	o = Fn23859(m, l1, l2, b, l3)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= g {
		goto c
	}
d:
	m.StepsLeft = c - 1
	z = Fn23018(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = b - -64
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	d = base.I32_extend16_s(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h&17 != 0 {
		e = g
		goto b
	}
	if d&2 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = r
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d < 0 {
		goto f
	}
	j = d >> 5
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, e, j)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x + l
	goto d
e:
	e = f + -58
	goto b
f:
	j = s
	goto g
h:
	l = y
	goto i
}
func Fn24127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, d, p, q, e, h, i, f, r, s, t, g int32
	var j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+620)))
	if l != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = -4294967296
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 25386716
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+92))
	m.StepsLeft = a - 1
	d = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c+4, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 6
	e = 0
	if d == e {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d-4)))
	if h != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn23071(m, d-8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = e
b:
	j = g
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 65804
	j = 0
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	g = d
	goto b
f:
	i = 96
	f = h*i + d - i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn23840(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != r {
		f = f - 96
		goto h
	}
	goto c
	goto c
}
func Fn24280(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, d, h, p, q, r, s, t, i, j, k, f, u, l int32
	var v, w, g, n, x, y, z int32
	e = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	d = b + 56
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 65
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(h)
	m.StepsLeft = c - 1
	q = Fn24268(m, l0, b+4, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	Fn21831(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < i {
		goto c
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if x != 0 {
		goto e
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return s
a:
	m.StepsLeft = c
	return 0
c:
	j = i
	k = 0
	f = e
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(u+f)))
	if l != 0 {
		goto g
	}
	g = j
h:
	n = k + 1
	if n < g {
		j = g
		k = n
		f = f + 4
		goto f
	}
	goto d
g:
	m.StepsLeft = c - 1
	Fn23071(m, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = w
	goto h
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn21881(m, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, f, k, l, g, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	var A int64
	_, _, _, _, _ = k, r, t, v, x
	d = 8
	m.StepsLeft = a - 1
	Fn24229(m, l0+d, l1+d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 408
	m.StepsLeft = a - 1
	Fn24229(m, l0+e, l1+e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+816))
	*(*int32)(unsafe.Add(b, uint32(l0)+816)) = j
	A = *(*int64)(unsafe.Add(b, uint32(l1)+808))
	*(*int64)(unsafe.Add(b, uint32(l0)+808)) = A
	f = 820
	m.StepsLeft = a - 1
	k = Fn21987(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+1024)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l1)+1024))
	*(*int32)(unsafe.Add(b, uint32(l1)+1024)) = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+1024))
	*(*int32)(unsafe.Add(b, uint32(l0)+1024)) = n
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1488)))
	if o != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	r = Fn24232(m, c+1016)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn23771(m, c+948)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn24232(m, c+472)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn24232(m, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+1480))
	m.StepsLeft = a - 1
	Fn21881(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24754(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, g, v, w, h, i, x, y, j, k, l, z, n, A, B int32
	var c int32
	var d, f, o, e, p float64
	var q, r, s int64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if t != 0 {
		goto c
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto e
	}
	d = l1
f:
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	if base.F64_ne(d, base.F64_floor(d)) != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if l != 0 {
		c = l
		goto a
	}
	f = base.F64_add(d, float64(0.5))
	m.StepsLeft = a - 1
	z = Fn22159(m, f)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto j
	}
	o = float64(-1.8014398509481984e+16)
	if base.F64_lt(f, o) != 0 {
		e = o
		goto b
	}
	if base.F64_gt(f, float64(1.8014398509481984e+16)) == 0 {
		e = f
		goto b
	}
	e = float64(1.8014398509481984e+16)
b:
	n = base.F64_lt(e, float64(0))
	if n != 0 {
		goto k
	}
	p = e
l:
	q = base.I64_trunc_sat_f64_s(base.F64_floor(p))
	if n != 0 {
		goto m
	}
	r = q
n:
	s = r
o:
	m.StepsLeft = a - 1
	A = Fn24751(m, l0, s)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto p
	}
	c = A
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	u = Fn24752(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return u
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if g != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(b, uint32(v)+584))
	m.StepsLeft = a
	return w
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if h != 0 {
		c = h
		goto a
	}
	d = base.F64_neg(l1)
	goto f
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if i != 0 {
		c = i
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(b, uint32(x)+580))
	m.StepsLeft = a
	return y
h:
	if base.F64_lt(d, float64(1)) != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if k != 0 {
		c = k
		goto a
	}
	goto i
q:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if j != 0 {
		c = j
		goto a
	}
	goto r
j:
	s = 0
	goto o
k:
	p = base.F64_neg(e)
	goto l
m:
	r = 0 - q
	goto n
p:
	m.StepsLeft = a
	return 0
}
func Fn24819(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, o, i, p, q, r, s, t, e, u, v, w, x, y, z, A int32
	var B, C, f, g, h, j, k, b int32
	var l, n int64
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(o-i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r-i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q != t {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != u {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if v != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if x != y {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+372)))
	if z != A {
		b = c
		goto a
	}
	if e <= 0 {
		b = 1
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = C
	g = B
	h = e - 1
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = *(*int64)(unsafe.Add(a, uint32(f)))
	n = *(*int64)(unsafe.Add(a, uint32(g)))
	j = base.B2i32(l == n)
	if l != n {
		b = j
		goto a
	}
	k = 8
	if h != 0 {
		f = f + k
		g = g + k
		h = h - 1
		goto b
	}
	b = j
a:
	m.StepsLeft = d
	return b
}
func Fn24956(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, g, l, n, h, o, b, p, i, j, e int32
	var d int64
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < k {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if g == 0 {
		goto c
	}
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	e = 1
a:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c - 1
	l = Fn22068(m, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < o {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn21879(m, 84)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = b
	j = b
	goto d
b:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = i
	m.StepsLeft = c
	return i
}
func Fn25106(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, g, n, o, p, q, f, r, s, t, u, v, w, x int32
	var y, z, A, B, h, i, C, j, D int32
	var d int64
	var E, e float64
	_ = z
	k = m.G0
	c = k + -64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+136))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 7 {
		e = l1
		goto b
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		e = l1
		goto b
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = l1
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 57577524
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(f)
	m.StepsLeft = b - 1
	Fn24213(m, c, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+136))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24195(m, c, 0-s, v, l4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn24200(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn24176(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = E
b:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if h < 0 {
		goto c
	}
	i = h >> 5
d:
	m.StepsLeft = b - 1
	Fn24753(m, l2, e, l3, i, 0, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g < 0 {
		goto e
	}
	j = g >> 5
f:
	m.StepsLeft = b - 1
	Fn25104(m, l0, j, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c - -64
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = B
	goto d
e:
	j = l
	goto f
}
func Fn25177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, i, j, k, f, e, d, r, g, h, s, l, t, u int32
	var v, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 1
	j = q << (uint(i) % 32)
	k = l2 + l1<<(uint(i)%32)
	if k < j {
		goto c
	}
	f = k
d:
	if f <= 200 {
		goto e
	}
	e = f
f:
	m.StepsLeft = b - 1
	d = Fn21879(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d != 0 {
		goto i
	}
	o = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	m.StepsLeft = b
	return 0
c:
	f = j
	goto d
e:
	e = 200
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(l2 <= h) == h {
		goto k
	}
l:
	if g < 0 {
		goto m
	}
	n = g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n | -2147483648
	goto h
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < 0 {
		goto o
	}
	l = c + 12
p:
	base.MemoryCopy(m, d, l, l2)
	goto l
o:
	l = s
	goto p
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn21881(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = v
	goto n
i:
	o = e
	goto j
}
func Fn25240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, g, h, i, j, o, k, e, f, p, c, d, q, r, s int32
	var t int32
	if 12 <= uint32(l3) {
		goto c
	}
	if l2&3 == 0 {
		goto d
	}
	j = int32(*(*int8)(unsafe.Add(b, uint32(l3)+uint32(_consts[155]))))
	if l3 != 0 {
		e = j
		f = 0
		goto a
	}
	c = j
	d = 31
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+84))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, c, d, l8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	m.StepsLeft = a
	return s
c:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 1
	m.StepsLeft = a
	return -1
a:
	p = int32(*(*int8)(unsafe.Add(b, uint32(f+l3)+uint32(_consts[153]))))
	c = e
	d = p
	goto b
f:
	o = base.I32_rem_s(l2, int32(400))
	if o != 0 {
		goto g
	}
	k = 12
h:
	e = h
	f = k
	goto a
d:
	l = base.I32_rem_s(l2, int32(100))
	if l == 0 {
		goto i
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(l3)+uint32(_consts[154]))))
	if l3 != 0 {
		e = i
		f = 12
		goto a
	}
	c = i
	d = 31
	goto b
i:
	n = base.I32_rem_s(l2, int32(400))
	if n != 0 {
		goto j
	}
	g = 12
k:
	h = int32(*(*int8)(unsafe.Add(b, uint32(l3+57566160+g))))
	if l3 != 0 {
		goto f
	}
	c = h
	d = 31
	goto b
j:
	g = 0
	goto k
g:
	k = 0
	goto h
e:
	m.StepsLeft = a
	return 0
}
func Fn25318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, Q, j, w, k, an, d, o, ao, x, ap, R, S, y, aq int32
	var z, p, ar, T, U, as, V, at, A, q, W, au, X, av, aw, g int32
	var ax, B, C, Y, D, e, Z, l, n, ay, f, r, az, E, aA, aa int32
	var ab, F, aB, G, s, aC, ac, ad, aD, ae, aE, H, t, af, aF, ag int32
	var aG, aH, h, aI, I, i, ah, ai, aJ, aK, aj, aL, J, ak, K, L int32
	var N, u, al, O, P, am, aM int32
	_, _, _, _ = as, ax, aD, aI
	v = 0
	if l4 <= v {
		goto c
	}
	c = l2
	Q = -1
	j = v
	w = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if o&17 != 0 {
		x = k
		goto d
	}
	if o&2 != 0 {
		x = l0 + 6
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = ao
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < 0 {
		goto k
	}
	R = o >> 5
l:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = base.I32_extend16_s(S)
	if S&17 != 0 {
		z = k
		goto e
	}
	if y&2 != 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = aq
e:
	p = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y < p {
		goto n
	}
	T = y >> 5
o:
	U = 0
	m.StepsLeft = b - 1
	as = Fn23247(m, x+l1<<1, R-l1, z, T, U, d+8, d+4, d+12)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < U {
		goto p
	}
	q = A >> 5
q:
	if V != q {
		goto r
	}
s:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aw
a:
	m.G0 = d + 16
	ax = base.B2i32(j < g)
	if j < g {
		goto t
	}
	B = j
u:
	if j < g {
		goto v
	}
	C = Q
w:
	Y = w + 1
	if l4 != Y {
		c = c - -64
		Q = C
		j = B
		w = Y
		goto j
	}
	D = 0
	e = l3
	Z = C
	l = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	ay = m.G0
	f = ay - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r&17 != 0 {
		E = n
		goto f
	}
	if r&2 != 0 {
		E = l0 + 6
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = az
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < 0 {
		goto y
	}
	aa = r >> 5
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	F = base.I32_extend16_s(ab)
	if ab&17 != 0 {
		G = n
		goto g
	}
	if F&2 != 0 {
		goto A
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = aB
g:
	s = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F < s {
		goto B
	}
	ac = F >> 5
C:
	ad = 0
	m.StepsLeft = b - 1
	aD = Fn23247(m, E+l1<<1, aa-l1, G, ac, ad, f+8, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if H < ad {
		goto D
	}
	t = H >> 5
E:
	if ae != t {
		goto F
	}
G:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = aH
b:
	m.G0 = f + 16
	aI = base.B2i32(l < h)
	if l < h {
		goto H
	}
	I = l
I:
	if l < h {
		goto J
	}
	i = Z
K:
	ah = D + 1
	if l4 != ah {
		D = ah
		e = e - -64
		Z = i
		l = I
		goto x
	}
	if i < 0 {
		goto c
	}
	if i == 13 {
		goto L
	}
	ai = i
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+92))
	m.StepsLeft = b - 1
	aj = m.T0[aK].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if base.B2i32(J == 0)|base.B2i32(J != ak) != 0 {
		O = J
		P = ak
		goto i
	}
	K = aj + 1
	L = 8417802
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if u == 0 {
		O = u
		P = N
		goto i
	}
	al = 1
	if u == N {
		K = K + al
		L = L + al
		goto N
	}
	O = u
	P = N
i:
	if O-P != 0 {
		goto O
	}
	am = ai
P:
	m.StepsLeft = b - 1
	Fn23453(m, l5, 2, am)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto h
	}
	m.StepsLeft = b
	return l1 + I
c:
	m.StepsLeft = b
	return 0 - l1
k:
	R = ap
	goto l
m:
	z = c + 6
	goto e
n:
	T = ar
	goto o
p:
	q = at
	goto q
r:
	if q == 0 {
		g = p
		goto a
	}
	W = q - 1
	if V != W {
		g = p
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A&2 != 0 {
		goto Q
	}
	X = au
R:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1+X))))
	if av != 46 {
		g = p
		goto a
	}
	goto s
Q:
	X = c + 6
	goto R
t:
	B = g
	goto u
v:
	C = w
	goto w
y:
	aa = aA
	goto z
A:
	G = e + 6
	goto g
B:
	ac = aC
	goto C
D:
	t = aE
	goto E
F:
	if t == 0 {
		h = s
		goto b
	}
	af = t - 1
	if ae != af {
		h = s
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H&2 != 0 {
		goto S
	}
	ag = aF
T:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1+ag))))
	if aG != 46 {
		h = s
		goto b
	}
	goto G
S:
	ag = e + 6
	goto T
H:
	I = h
	goto I
J:
	i = D
	goto K
L:
	ai = 6
	goto M
h:
	m.StepsLeft = b
	return 0
O:
	am = i
	goto P
}
func Fn25382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, af, e, ag, t, ah, C, j, k, D, ai, u, l, v, E, F int32
	var G, f, aj, H, ak, w, x, I, J, y, K, z, L, N, O, P int32
	var Q, g, h, al, A, R, am, c, d, n, an, S, T, U, V, W int32
	var o, p, X, q, ao, Y, r, ap, Z, B, aa, ab, aq, ac, ar, ad int32
	var ae, s int32
	i = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < ag {
		s = i
		goto b
	}
	t = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < t {
		goto e
	}
	j = C >> 5
f:
	k = 11
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&1 != 0 {
		g = 255
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.I32_extend16_s(D)
	if u < 0 {
		goto g
	}
	l = u >> 5
h:
	if t < l {
		goto i
	}
	v = l
j:
	E = l - v
	if j < E {
		goto k
	}
	F = E
l:
	G = 0
	if G <= j {
		goto m
	}
	f = G
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 57607216
	ak = base.B2i32(f < k)
	w = base.B2i32(k < f) - ak
	if f < k {
		goto o
	}
	x = k
p:
	if x <= 0 {
		g = w
		goto a
	}
	if u&2 != 0 {
		goto q
	}
	I = aj
r:
	J = v<<1 + I
	if J == H {
		g = w
		goto a
	}
	y = J
	K = x + 1
	z = H
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if L == N {
		goto t
	}
	g = int32(uint32(L-N)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 57607216
	if base.I32_extend8_s(g) != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	s = i
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return s
e:
	j = ah
	goto f
g:
	l = ai
	goto h
i:
	v = t
	goto j
k:
	F = j
	goto l
m:
	f = F
	goto n
o:
	x = f
	goto p
q:
	I = l0 + 6
	goto r
t:
	O = 2
	P = 1
	Q = K - P
	if P < Q {
		y = y + O
		K = Q
		z = z + O
		goto s
	}
	g = w
	goto a
w:
	A = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = A + 2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h+A))))
	if am != 0 {
		A = R
		goto x
	}
	c = (R - 2) >> 1
	if c < l2 {
		goto y
	}
	d = l2
z:
	if d <= 0 {
		goto d
	}
	if d&1 != 0 {
		goto A
	}
	U = h
	V = l1
	W = d
B:
	if d == 1 {
		goto d
	}
	o = U
	p = V
	X = W + 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(q) <= 127 {
		goto D
	}
E:
	Y = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Y)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(r) <= 127 {
		goto G
	}
H:
	Z = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(Z)
	B = 2
	aa = X - B
	if B < aa {
		o = o + 4
		p = p + B
		X = aa
		goto C
	}
d:
	if l2 < c {
		goto J
	}
	ab = 0
	if base.B2i32(l3 == ab)|base.B2i32(c < ab) != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aq {
		goto c
	}
	if c < l2 {
		goto K
	}
	if l2 == c {
		goto L
	}
	ad = 15
M:
	ae = ad
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
c:
	s = c
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	h = Fn25388(m, l0, e+12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto O
	}
	if h != 0 {
		goto w
	}
	goto v
O:
	m.StepsLeft = b
	return 0
y:
	d = c
	goto z
A:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(n) <= 127 {
		goto P
	}
Q:
	S = 0
R:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(S)
	T = 1
	U = h + 2
	V = l1 + T
	W = d - T
	goto B
P:
	an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(an)>>(uint(n)%32))&1 != 0 {
		S = n
		goto R
	}
	goto Q
D:
	ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(ao)>>(uint(q)%32))&1 != 0 {
		Y = q
		goto F
	}
	goto E
G:
	ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(ap)>>(uint(r)%32))&1 != 0 {
		Z = r
		goto I
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	s = c
	goto b
K:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(ac)
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar == -124 {
		ae = ac
		goto N
	}
	goto c
L:
	ad = -124
	goto M
}
func Fn25497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, f, d, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, g, C, D int32
	_, _, _, _ = p, v, A, C
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < i {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(j) < 32 {
		goto b
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	if 0 < l3 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	C = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	e = l2
	f = l3
	d = l5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+40))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if uint32(r) <= 31 {
		goto g
	}
h:
	g = f - 1
	if g != 0 {
		e = e + 4
		f = g
		d = d - -64
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(s) <= 31 {
		goto i
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, x, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, float64, int32) int32)(m, l0, l1, l4, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25567(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, p, g, q, r, s, t, u, h, v, i, w, j, e, x, f int32
	var k, l, y, n, z, A, o, B, C, D, E, F, b int32
	d = 0
	if l0 == l1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	q = *(*int32)(unsafe.Add(a, uint32(p-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s-g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if r != u {
		b = d
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if h&1 != 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if i&1 != 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto d
	}
	e = j >> 5
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.I32_extend16_s(i)
	if f < 0 {
		goto f
	}
	k = f >> 5
g:
	if e != k {
		b = d
		goto a
	}
	l = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f&2 != 0 {
		goto h
	}
	n = y
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if A&2 != 0 {
		goto j
	}
	o = z
k:
	m.StepsLeft = c - 1
	B = Fn26270(m, o, n, e<<1)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(B == 0) == 0 {
		b = d
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if C != D {
		b = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b = base.B2i32(E == F)
a:
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 1
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v&1 != 0 {
		goto l
	}
	b = d
	goto a
d:
	e = w
	goto e
f:
	k = x
	goto g
h:
	n = l1 + 10
	goto i
j:
	o = l0 + 10
	goto k
}
func Fn25589(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, c, J, aC, d, aD, aE, aF, aG, aH, f, K, aI, aJ, g int32
	var u, aK, aL, aM, aN, L, v, N, aO, aP, O, aQ, aR, P, w, aS int32
	var Q, aT, R, aU, aV, S, h, i, aW, aX, x, T, U, aY, aZ, V int32
	var W, X, y, Y, z, Z, aa, a0, a1, a2, a3, ab, a4, a5, j, ac int32
	var a6, e, ad, a7, a8, k, A, a9, ba, bb, bc, ae, B, af, bd, be int32
	var ag, bf, bg, ah, C, bh, ai, bi, aj, bj, bk, ak, l, n, bl, bm int32
	var D, al, am, bn, bo, an, ao, ap, E, aq, F, ar, as, bp, bq, br int32
	var bs, at, bt, bu, o, p int32
	var au, q, G, av, H, aw, ax, ay, r, az, bv, bw, I, s, aA, bx float64
	var by float64
	var bz, bA, bB, bC, bD, bE, bF, bG int64
	t = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	J = c + 20
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if aC <= t {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d < aD {
		goto l
	}
	f = c + 8
	K = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d < aI {
		j = K
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aJ < d {
		j = K
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	switch u {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(u != 3)|base.B2i32(Q != 1)|base.B2i32(R != 29) != 0 {
		h = R
		goto b
	}
	if d&3 != 0 {
		goto o
	}
	aU = base.I32_rem_s(d, int32(100))
	if aU != 0 {
		goto p
	}
	aV = base.I32_rem_s(d, int32(400))
	if aV != 0 {
		goto q
	}
	S = 29
r:
	h = S
b:
	m.StepsLeft = b - 1
	bC = Fn23937(m, d, Q, h)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(u == 3)
	r = base.F64_convert_i64_s(bC)
f:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	x = base.I32_trunc_sat_f64_s(r)
	T = x + 5
	U = 7
	aY = base.I32_div_u_s(T, U)
	aZ = base.I32_div_u_s(-6-x, U)
	if -5 <= x {
		goto s
	}
	V = aZ ^ -1
t:
	W = T + V*-7
	if W != 0 {
		goto u
	}
	X = 7
v:
	y = aX - X
	if i != 0 {
		goto w
	}
	Y = 7
x:
	z = 0
	if i != 0 {
		goto y
	}
	Z = base.B2i32(y < z)
z:
	if Z != 0 {
		goto A
	}
	aa = z
B:
	az = base.F64_add(r, base.F64_convert_i32_s(y+aa))
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(base.F64_mul(az, float64(8.64e+07)), base.F64_convert_i32_s(a1))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if a3 != 2 {
		goto D
	}
E:
	ab = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	if a5 != 0 {
		j = ab
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_sub(bw, base.F64_convert_i32_s(l3))
	j = ab
a:
	if j == 0 {
		p = t
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if l4|base.F64_ne(l1, I) != 0 {
		goto F
	}
	ac = 1
G:
	if ac != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = I
	p = 1
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
j:
	au = float64(8.64e+07)
	q = base.F64_floor(base.F64_div(l1, au))
	G = base.F64_sub(l1, base.F64_mul(q, au))
	if base.F64_lt(G, float64(0)) != 0 {
		goto I
	}
	if base.F64_ge(G, float64(8.64e+07)) == 0 {
		goto J
	}
	av = float64(1)
K:
	H = base.F64_add(q, av)
	if base.F64_eq(H, q) != 0 {
		goto L
	}
	aw = base.F64_add(l1, base.F64_mul(H, float64(-8.64e+07)))
M:
	ax = H
	ay = aw
N:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = base.I32_trunc_sat_f64_s(ay)
	m.StepsLeft = b - 1
	Fn23938(m, base.I32_trunc_sat_f64_s(ax), c+44, c+40, c+36, c+32, c+28, J)
	a = m.M
	b = m.StepsLeft
	goto k
I:
	av = float64(-1)
	goto K
J:
	ax = q
	ay = G
	goto N
L:
	aw = float64(0)
	goto M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		p = aG
		goto c
	}
	m.StepsLeft = b
	return 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < v {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	O = 7
	if d&3 != 0 {
		w = 0
		goto g
	}
	aQ = base.I32_rem_s(d, int32(100))
	if aQ != 0 {
		w = 12
		goto g
	}
	aR = base.I32_rem_s(d, int32(400))
	if aR != 0 {
		goto P
	}
	P = 12
Q:
	w = P
g:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(w+(aP+57566160)))))
	m.StepsLeft = b - 1
	bB = Fn23937(m, d, L, aS)
	a = m.M
	b = m.StepsLeft
	i = 1
	r = base.F64_add(base.F64_convert_i32_s(v*O+O), base.F64_convert_i64_s(bB))
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.StepsLeft = b - 1
	bz = Fn23937(m, d, aK, aM)
	a = m.M
	b = m.StepsLeft
	az = base.F64_convert_i64_s(bz)
	goto C
O:
	N = 7
	m.StepsLeft = b - 1
	bA = Fn23937(m, d, L, 1)
	a = m.M
	b = m.StepsLeft
	i = 0
	r = base.F64_add(base.F64_convert_i32_u(v*N-N), base.F64_convert_i64_s(bA))
	goto f
P:
	P = 0
	goto Q
o:
	h = 28
	goto b
p:
	h = 29
	goto b
q:
	S = 28
	goto r
s:
	V = aY
	goto t
u:
	X = W
	goto v
w:
	Y = -7
	goto x
y:
	Z = base.B2i32(z < y)
	goto z
A:
	aa = Y
	goto B
D:
	bv = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_sub(bv, base.F64_convert_i32_s(l2))
	goto E
F:
	ac = base.F64_lt(I, l1)
	goto G
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = a6 + 1
	ad = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e < a7 {
		o = ad
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a8 < e {
		o = ad
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = *(*int32)(unsafe.Add(a, uint32(k)+24))
	switch A {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if base.B2i32(A != 3)|base.B2i32(ai != 1)|base.B2i32(aj != 29) != 0 {
		l = aj
		goto e
	}
	if e&3 != 0 {
		goto T
	}
	bj = base.I32_rem_s(e, int32(100))
	if bj != 0 {
		goto U
	}
	bk = base.I32_rem_s(e, int32(400))
	if bk != 0 {
		goto V
	}
	ak = 29
W:
	l = ak
e:
	m.StepsLeft = b - 1
	bG = Fn23937(m, e, ai, l)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(A == 3)
	s = base.F64_convert_i64_s(bG)
h:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	D = base.I32_trunc_sat_f64_s(s)
	al = D + 5
	am = 7
	bn = base.I32_div_u_s(al, am)
	bo = base.I32_div_u_s(-6-D, am)
	if -5 <= D {
		goto X
	}
	an = bo ^ -1
Y:
	ao = al + an*-7
	if ao != 0 {
		goto Z
	}
	ap = 7
aa:
	E = bm - ap
	if n != 0 {
		goto ab
	}
	aq = 7
ac:
	F = 0
	if n != 0 {
		goto ad
	}
	ar = base.B2i32(E < F)
ae:
	if ar != 0 {
		goto af
	}
	as = F
ag:
	aA = base.F64_add(s, base.F64_convert_i32_s(E+as))
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(base.F64_mul(aA, float64(8.64e+07)), base.F64_convert_i32_s(bq))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	if bs != 2 {
		goto ai
	}
aj:
	at = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if bu != 0 {
		o = at
		goto d
	}
	by = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(by, base.F64_convert_i32_s(l3))
	o = at
d:
	p = o
	goto c
S:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 0 < B {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ag = 7
	if e&3 != 0 {
		C = 0
		goto i
	}
	bf = base.I32_rem_s(e, int32(100))
	if bf != 0 {
		C = 12
		goto i
	}
	bg = base.I32_rem_s(e, int32(400))
	if bg != 0 {
		goto al
	}
	ah = 12
am:
	C = ah
i:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(C+(be+57566160)))))
	m.StepsLeft = b - 1
	bF = Fn23937(m, e, ae, bh)
	a = m.M
	b = m.StepsLeft
	n = 1
	s = base.F64_add(base.F64_convert_i32_s(B*ag+ag), base.F64_convert_i64_s(bF))
	goto h
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	bD = Fn23937(m, e, a9, bb)
	a = m.M
	b = m.StepsLeft
	aA = base.F64_convert_i64_s(bD)
	goto ah
ak:
	af = 7
	m.StepsLeft = b - 1
	bE = Fn23937(m, e, ae, 1)
	a = m.M
	b = m.StepsLeft
	n = 0
	s = base.F64_add(base.F64_convert_i32_u(B*af-af), base.F64_convert_i64_s(bE))
	goto h
al:
	ah = 0
	goto am
T:
	l = 28
	goto e
U:
	l = 29
	goto e
V:
	ak = 28
	goto W
X:
	an = bn
	goto Y
Z:
	ap = ao
	goto aa
ab:
	aq = -7
	goto ac
ad:
	ar = base.B2i32(F < E)
	goto ae
af:
	as = aq
	goto ag
ai:
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bx, base.F64_convert_i32_s(l2))
	goto aj
}
func Fn25590(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, c, J, aC, d, aD, aE, aF, aG, aH, f, K, aI, aJ, g int32
	var u, aK, aL, aM, aN, L, v, N, aO, aP, O, aQ, aR, P, w, aS int32
	var Q, aT, R, aU, aV, S, h, i, aW, aX, x, T, U, aY, aZ, V int32
	var W, X, y, Y, z, Z, aa, a0, a1, a2, a3, ab, a4, a5, j, ac int32
	var a6, e, ad, a7, a8, k, A, a9, ba, bb, bc, ae, B, af, bd, be int32
	var ag, bf, bg, ah, C, bh, ai, bi, aj, bj, bk, ak, l, n, bl, bm int32
	var D, al, am, bn, bo, an, ao, ap, E, aq, F, ar, as, bp, bq, br int32
	var bs, at, bt, bu, o, p int32
	var au, q, G, av, H, aw, ax, ay, r, az, bv, bw, I, s, aA, bx float64
	var by float64
	var bz, bA, bB, bC, bD, bE, bF, bG int64
	t = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	J = c + 20
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if aC <= t {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD < d {
		goto l
	}
	f = c + 8
	K = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d < aI {
		j = K
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aJ < d {
		j = K
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	switch u {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(u != 3)|base.B2i32(Q != 1)|base.B2i32(R != 29) != 0 {
		h = R
		goto b
	}
	if d&3 != 0 {
		goto o
	}
	aU = base.I32_rem_s(d, int32(100))
	if aU != 0 {
		goto p
	}
	aV = base.I32_rem_s(d, int32(400))
	if aV != 0 {
		goto q
	}
	S = 29
r:
	h = S
b:
	m.StepsLeft = b - 1
	bC = Fn23937(m, d, Q, h)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(u == 3)
	r = base.F64_convert_i64_s(bC)
f:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	x = base.I32_trunc_sat_f64_s(r)
	T = x + 5
	U = 7
	aY = base.I32_div_u_s(T, U)
	aZ = base.I32_div_u_s(-6-x, U)
	if -5 <= x {
		goto s
	}
	V = aZ ^ -1
t:
	W = T + V*-7
	if W != 0 {
		goto u
	}
	X = 7
v:
	y = aX - X
	if i != 0 {
		goto w
	}
	Y = 7
x:
	z = 0
	if i != 0 {
		goto y
	}
	Z = base.B2i32(y < z)
z:
	if Z != 0 {
		goto A
	}
	aa = z
B:
	az = base.F64_add(r, base.F64_convert_i32_s(y+aa))
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(base.F64_mul(az, float64(8.64e+07)), base.F64_convert_i32_s(a1))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if a3 != 2 {
		goto D
	}
E:
	ab = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	if a5 != 0 {
		j = ab
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_sub(bw, base.F64_convert_i32_s(l3))
	j = ab
a:
	if j == 0 {
		p = t
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if l4|base.F64_ne(l1, I) != 0 {
		goto F
	}
	ac = 1
G:
	if ac != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = I
	p = 1
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
j:
	au = float64(8.64e+07)
	q = base.F64_floor(base.F64_div(l1, au))
	G = base.F64_sub(l1, base.F64_mul(q, au))
	if base.F64_lt(G, float64(0)) != 0 {
		goto I
	}
	if base.F64_ge(G, float64(8.64e+07)) == 0 {
		goto J
	}
	av = float64(1)
K:
	H = base.F64_add(q, av)
	if base.F64_eq(H, q) != 0 {
		goto L
	}
	aw = base.F64_add(l1, base.F64_mul(H, float64(-8.64e+07)))
M:
	ax = H
	ay = aw
N:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = base.I32_trunc_sat_f64_s(ay)
	m.StepsLeft = b - 1
	Fn23938(m, base.I32_trunc_sat_f64_s(ax), c+44, c+40, c+36, c+32, c+28, J)
	a = m.M
	b = m.StepsLeft
	goto k
I:
	av = float64(-1)
	goto K
J:
	ax = q
	ay = G
	goto N
L:
	aw = float64(0)
	goto M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		p = aG
		goto c
	}
	m.StepsLeft = b
	return 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < v {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	O = 7
	if d&3 != 0 {
		w = 0
		goto g
	}
	aQ = base.I32_rem_s(d, int32(100))
	if aQ != 0 {
		w = 12
		goto g
	}
	aR = base.I32_rem_s(d, int32(400))
	if aR != 0 {
		goto P
	}
	P = 12
Q:
	w = P
g:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(w+(aP+57566160)))))
	m.StepsLeft = b - 1
	bB = Fn23937(m, d, L, aS)
	a = m.M
	b = m.StepsLeft
	i = 1
	r = base.F64_add(base.F64_convert_i32_s(v*O+O), base.F64_convert_i64_s(bB))
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.StepsLeft = b - 1
	bz = Fn23937(m, d, aK, aM)
	a = m.M
	b = m.StepsLeft
	az = base.F64_convert_i64_s(bz)
	goto C
O:
	N = 7
	m.StepsLeft = b - 1
	bA = Fn23937(m, d, L, 1)
	a = m.M
	b = m.StepsLeft
	i = 0
	r = base.F64_add(base.F64_convert_i32_u(v*N-N), base.F64_convert_i64_s(bA))
	goto f
P:
	P = 0
	goto Q
o:
	h = 28
	goto b
p:
	h = 29
	goto b
q:
	S = 28
	goto r
s:
	V = aY
	goto t
u:
	X = W
	goto v
w:
	Y = -7
	goto x
y:
	Z = base.B2i32(z < y)
	goto z
A:
	aa = Y
	goto B
D:
	bv = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_sub(bv, base.F64_convert_i32_s(l2))
	goto E
F:
	ac = base.F64_gt(I, l1)
	goto G
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = a6 - 1
	ad = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e < a7 {
		o = ad
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a8 < e {
		o = ad
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = *(*int32)(unsafe.Add(a, uint32(k)+24))
	switch A {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if base.B2i32(A != 3)|base.B2i32(ai != 1)|base.B2i32(aj != 29) != 0 {
		l = aj
		goto e
	}
	if e&3 != 0 {
		goto T
	}
	bj = base.I32_rem_s(e, int32(100))
	if bj != 0 {
		goto U
	}
	bk = base.I32_rem_s(e, int32(400))
	if bk != 0 {
		goto V
	}
	ak = 29
W:
	l = ak
e:
	m.StepsLeft = b - 1
	bG = Fn23937(m, e, ai, l)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(A == 3)
	s = base.F64_convert_i64_s(bG)
h:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	D = base.I32_trunc_sat_f64_s(s)
	al = D + 5
	am = 7
	bn = base.I32_div_u_s(al, am)
	bo = base.I32_div_u_s(-6-D, am)
	if -5 <= D {
		goto X
	}
	an = bo ^ -1
Y:
	ao = al + an*-7
	if ao != 0 {
		goto Z
	}
	ap = 7
aa:
	E = bm - ap
	if n != 0 {
		goto ab
	}
	aq = 7
ac:
	F = 0
	if n != 0 {
		goto ad
	}
	ar = base.B2i32(E < F)
ae:
	if ar != 0 {
		goto af
	}
	as = F
ag:
	aA = base.F64_add(s, base.F64_convert_i32_s(E+as))
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(base.F64_mul(aA, float64(8.64e+07)), base.F64_convert_i32_s(bq))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	if bs != 2 {
		goto ai
	}
aj:
	at = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if bu != 0 {
		o = at
		goto d
	}
	by = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(by, base.F64_convert_i32_s(l3))
	o = at
d:
	p = o
	goto c
S:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 0 < B {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ag = 7
	if e&3 != 0 {
		C = 0
		goto i
	}
	bf = base.I32_rem_s(e, int32(100))
	if bf != 0 {
		C = 12
		goto i
	}
	bg = base.I32_rem_s(e, int32(400))
	if bg != 0 {
		goto al
	}
	ah = 12
am:
	C = ah
i:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(C+(be+57566160)))))
	m.StepsLeft = b - 1
	bF = Fn23937(m, e, ae, bh)
	a = m.M
	b = m.StepsLeft
	n = 1
	s = base.F64_add(base.F64_convert_i32_s(B*ag+ag), base.F64_convert_i64_s(bF))
	goto h
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	bD = Fn23937(m, e, a9, bb)
	a = m.M
	b = m.StepsLeft
	aA = base.F64_convert_i64_s(bD)
	goto ah
ak:
	af = 7
	m.StepsLeft = b - 1
	bE = Fn23937(m, e, ae, 1)
	a = m.M
	b = m.StepsLeft
	n = 0
	s = base.F64_add(base.F64_convert_i32_u(B*af-af), base.F64_convert_i64_s(bE))
	goto h
al:
	ah = 0
	goto am
T:
	l = 28
	goto e
U:
	l = 29
	goto e
V:
	ak = 28
	goto W
X:
	an = bn
	goto Y
Z:
	ap = ao
	goto aa
ab:
	aq = -7
	goto ac
ad:
	ar = base.B2i32(F < E)
	goto ae
af:
	as = aq
	goto ag
ai:
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bx, base.F64_convert_i32_s(l2))
	goto aj
}
func Fn25593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, l, j, e, n, f, g, o, p, h, k, q int32
	i = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	c = l0 + 88
	if base.B2i32(d == i)|base.B2i32(d == c) == i {
		goto c
	}
d:
	if 33 <= l2 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = c
	f = c
	g = l2 << 3
f:
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l2
	m.StepsLeft = a - 1
	Fn22407(m, f, l2, 8, 16680, 0, 1, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < p {
		goto i
	}
j:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn21881(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = l2 << 3
	m.StepsLeft = a - 1
	e = Fn21879(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = e
	if e != 0 {
		f = e
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	m.StepsLeft = a
	return
g:
	base.MemoryCopy(m, f, l1, g)
	goto h
i:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	k = 0
	if base.B2i32(h == k)|base.B2i32(h == c) == k {
		goto k
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
k:
	m.StepsLeft = a - 1
	Fn21881(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, b, p, c, h, q, f, r, i, j, s, t, u, v, e, g int32
	var k, w, x, l, y, z, A, n, B, C, D int32
	_ = C
	o = m.G0
	b = o - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	if p <= 0 {
		goto f
	}
g:
	m.G0 = b + 96
	m.StepsLeft = d
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = b + 32
	h = base.B2i32(l3 == -1)
	q = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	f = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if f == 0 {
		goto h
	}
	i = -1
	j = base.B2i32(l3 == i)
	if j&base.B2i32(h == 0)|base.B2i32(l3 < i) != 0 {
		goto a
	}
	if j|base.B2i32(h == 0) != 0 {
		goto i
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f+l3<<1))))
	if s != 0 {
		goto a
	}
	e = l3
	g = 8
b:
	if e <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	k = g | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + base.B2i32(h != 0)
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25386716
	if l4 != 0 {
		goto l
	}
	l = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	m.StepsLeft = d - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, l0, c, l1, b+16)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == -1 {
		goto n
	}
	if l4 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9
e:
	m.StepsLeft = d - 1
	C = Fn23018(m, c)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	goto g
h:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	goto c
i:
	if l3 != -1 {
		e = l3
		g = 8
		goto b
	}
	m.StepsLeft = d - 1
	u = Fn23267(m, f)
	a = m.M
	d = m.StepsLeft
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = u
	g = v
	goto b
a:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
j:
	k = g&31 | e<<5
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = x
	goto m
d:
	m.StepsLeft = d
	return
n:
	if l4 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto p
}
func Fn25721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, n, h, c, d, i, e, o, p, q, j, k, l, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if f == 0 {
		goto b
	}
	c = f
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if i < c {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn21880(m, d, c<<4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = p << 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	j = e
	k = q
f:
	l = j + k<<3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = r + 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	g = Fn21879(m, 80)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	if g == 0 {
		goto g
	}
	h = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = h
	c = h
	goto c
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	m.StepsLeft = b
	return
d:
	j = d
	k = i
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	m.StepsLeft = b
	return
}
func Fn25914(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, h, c, w, d, i, x, y, j, e, k, z, l, n, A, o int32
	var p, B, q, r, f, C, D, E, s, g, F, G, H, t, I, J int32
	var K, L, N, O, u, P, Q, R, S, T, U int32
	_ = S
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch v - 3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if u != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	S = Fn23018(m, l0+4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
j:
	L = *(*int32)(unsafe.Add(b, uint32(c)))
	N = *(*int32)(unsafe.Add(b, uint32(L)+4))
	m.StepsLeft = a - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if t == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn25822(m, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if h == 0 {
		goto b
	}
	c = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if w == 0 {
		goto j
	}
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d < i {
		goto l
	}
	f = d
m:
	if f != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if s != 0 {
		c = s
		goto k
	}
	goto b
l:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	j = i - 1
	if j != 0 {
		goto p
	}
	r = j
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = r
	f = y
	goto m
p:
	e = d
	k = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = z + e
	n = 4
	A = *(*int32)(unsafe.Add(b, uint32(l+n)))
	*(*int32)(unsafe.Add(b, uint32(l))) = A
	o = 1
	p = k + o
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = B - o
	if p < q {
		e = e + n
		k = p
		goto r
	}
	r = q
	goto q
n:
	m.StepsLeft = a - 1
	C = Fn25822(m, f)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto o
	}
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	P = Fn22904(m, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, g, o, p, q, i, d, e, j, h, k, r, s int32
	var t, u int32
	_ = o
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57617616
	m.StepsLeft = b - 1
	f = Fn23012(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(g)
	m.StepsLeft = b - 1
	o = Fn22999(m, f, c+14, g, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	d = base.I32_extend16_s(i)
	if d < 0 {
		goto c
	}
	e = d >> 5
d:
	j = 1
	h = e - j
	k = 0
	if h|base.B2i32(i&j == k) == k {
		goto e
	}
	if e == 0 {
		goto a
	}
	if e <= 1024 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	u = d | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b
	return 0
c:
	e = q
	goto d
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&1 != 0 {
		goto g
	}
h:
	goto a
g:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(s)
	goto h
f:
	t = d&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	goto a
}
func Fn26303(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var b, e, f, a int32
	var c, g, d, h int64
	b = -1
	c = l1 & 9223372036854775807
	g = 9223090561878065152
	if c == g {
		goto b
	}
	e = base.B2i32(uint64(g) < uint64(c))
c:
	if e != 0 {
		a = b
		goto a
	}
	d = l2 & 9223372036854775807
	h = 9223090561878065152
	if base.B2i32(uint64(h) < uint64(d))&base.B2i32(d != h) != 0 {
		a = b
		goto a
	}
	if l0|(c|d) == 0 {
		goto d
	}
	if 0 <= l1&l2 {
		goto e
	}
	if l1 == l2 {
		goto f
	}
	f = base.B2i32(l2 < l1)
g:
	if f != 0 {
		a = b
		goto a
	}
	a = base.B2i32(l0|(l1^l2) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	return 0
e:
	if base.B2i32(l1 != l2)&base.B2i32(l1 < l2) != 0 {
		a = b
		goto a
	}
	return base.B2i32(l0|(l1^l2) != 0)
f:
	f = base.B2i32(l0 != 0)
	goto g
}
func Fn26368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l1) <= 127 {
		c = l1
		goto a
	}
	if l1&-32 == 160 {
		goto c
	}
	if l1 == 247 {
		goto d
	}
	if l1 == 402 {
		goto e
	}
	if uint32(l1-1024) < uint32(l3) {
		a = -1024
		b = l4
		goto b
	}
	if uint32(l1-8208) < 24 {
		a = -8208
		b = 24186944
		goto b
	}
	if uint32(l1-8464) < 24 {
		a = -8464
		b = 24186976
		goto b
	}
	if 103 < uint32(l1-8704) {
		goto f
	}
	a = -8704
	b = l2
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b+a))))
	if d != 0 {
		c = d
		goto a
	}
f:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l0))) = uint8(c)
	return 1
c:
	a = -160
	b = l5
	goto b
d:
	c = 214
	goto a
e:
	c = 196
	goto a
}
func Fn26406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, e, t, h, u, v, w, d, i, x, j int32
	var k, l, n, o, y, p, z int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn9635(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		j = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = w
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn9618(m, i, 8995801, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn9611(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = base.I32_div_u_s(d, l3)
	m.StepsLeft = a - 1
	Fn1993(m, l1, p, (d-p*l3)*l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn26407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, e, s, h, t, u, v, d, i, w, j int32
	var k, l, n, o, x, y, z int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn9635(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		j = 9
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = v
f:
	if 0 <= d {
		goto g
	}
	i = 1
	m.StepsLeft = a - 1
	Fn9618(m, i, 8995801, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
e:
	k = j
	l = e
	n = 1
h:
	o = 0
	m.StepsLeft = a - 1
	Fn9611(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	if uint32(l3) <= uint32(d) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1993(m, l1, d*l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = 0
		n = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto f
i:
	m.StepsLeft = a - 1
	Fn1991(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, j, e, k, v, l, n, f, w, x, y, o, g, p, z int32
	var q, r, h, A, B, i, s, C, D, E, t, F, G, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	e = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn26276(m, 8701537, k)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto h
	}
	l = e + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		e = l
		k = n
		goto g
	}
c:
	f = 0
i:
	if f != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y != 32768 {
		goto l
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26276(m, 8697255, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto n
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto m
	}
d:
	h = 0
o:
	if h == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	m.StepsLeft = a - 1
	Fn17007(m, A, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+344)) = 0
	i = l0 + 344
	s = l0 + 348
	m.StepsLeft = a - 1
	C = Fn17086(m, h, i, 0, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)))
	if E != 0 {
		c = 1
		goto a
	}
	t = 0
	F = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn17007(m, F, 9104265, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	c = t
a:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
h:
	f = e
	goto i
j:
	m.StepsLeft = a - 1
	w = Fn17071(m, f, l0+l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	goto k
b:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 1
n:
	h = g
	goto o
p:
	m.StepsLeft = a
	return 1
}
func Fn26455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, e, o, i, p, d, j, q, k, l, r, s, t, g int32
	var u, v, h int32
	n = m.G0
	c = n - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn20832(m, f, l1, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	m.StepsLeft = a - 1
	i = Fn20738(m, l0, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn20829(m, d, 333319, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+28))
	l = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if l != 0 {
		goto g
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, k, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	h = 0
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	h = 64
	goto d
b:
	u = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, f, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = g
	goto d
f:
	g = 81
	goto b
g:
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, o, p, q, r, s, e, t, f int32
	var g, u, v, w, x, y int32
	_, _ = u, x
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if i == 768 {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	n = Fn22033(m, k, l, l5, d, l1, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23001(m, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	if l3 == 0 {
		goto f
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b - 1
	Fn25436(m, l0+212, l5, 0, l1, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 != 0 {
		goto g
	}
h:
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < e {
		goto i
	}
	g = f >> 5
j:
	m.StepsLeft = b - 1
	u = Fn23015(m, l2, e, g, n, 0, q)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	goto h
i:
	g = t
	goto j
f:
	m.StepsLeft = b - 1
	x = Fn25441(m, l0, l4, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
