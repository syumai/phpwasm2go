package p125

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p119"
	"math"
	"unsafe"
)

func Fn103(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, i, d, j, k, l, n, o, e, p, g, q, r int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= h {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == n {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4979(m, 8753069)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn97(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4979(m, 8974448)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o - 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p ^ (c + 20 ^ (base.I32_rotr(e, int32(24))&g | base.I32_rotr(e&g, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	goto b
}
func Fn135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, g, n, o, p, c, h, q, r, e, f, s, i int32
	var t int32
	var u int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+244))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn3256(m, l, g, n, l1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b - 1
	Fn5026(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, c, h, i, j, e, p, q, k, r, s, t, u, v, l int32
	var w, f, x, y, n, z, A, g int32
	_ = z
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	e = Fn131(m, i, j, d, 8656509, 9, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		f = h
		goto c
	case 1:
		g = h
		goto b
	default:
		l = h
	case 6:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = l
c:
	if f != -1 {
		g = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	n = 0
	m.StepsLeft = b - 1
	z = Fn545(m, n, n, 8858321, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	s = Fn5040(m, k+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = s
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v
		l = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn204(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, d, f, o, g, p, c, q, h, r, s int32
	var t int32
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch j - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	h = q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4681(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	e = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if k&128 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn171(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn176(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn4420(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, f, p, q, r, d, s, g, t, h, i, j, u int32
	var v, e, w, x, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	j = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if u != 2 {
		c = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if v&128 != 0 {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e&1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	c = x
a:
	m.StepsLeft = b
	return c
b:
	l = 46102712
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if f == p {
		goto d
	}
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = s + 16
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	i = (t - g) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn4694(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		d = r
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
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
	Fn228(m, c)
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
	x = Fn222(m, c)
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
func Fn310(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(b, _consts[6]))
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
	w = Fn311(m, d, d)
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
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[7])))
	m.StepsLeft = a - 1
	z = Fn307(m, l0, y, 0)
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
	o = Fn309(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[6])) = o
	p = o
	q = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	h = 1
	goto c
k:
	m.StepsLeft = a - 1
	C = Fn311(m, c, d)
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
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[8])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[8]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn455(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn708(m, e, k)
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
	o = Fn708(m, g, n)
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
	Fn691(m, u, t, 0, r, s)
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
	z = Fn23700(m, w, x, y)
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
	Fn690(m, j, j)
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
func Fn457(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn708(m, e, q)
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
	t = Fn708(m, g, s)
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
	Fn691(m, z, y, 0, w, x)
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
	Fn690(m, p, p)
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
func Fn489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, z, A, B, k, l, n, g, h, C, D int32
	var o, p, q, r, d, i, E, e, F, G, H, I, s, j, J, t int32
	var u, K, L, N int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	x = Fn728(m, w, 8611948, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.I32_popcnt(f) != 1 {
		goto g
	}
	switch base.I32_ctz(f) - 8 {
	case 0:
		goto h
	case 1, 2, 6:
		k = f
		goto d
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8884044, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	if l != 0 {
		goto i
	}
	n = 46101808
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto l
	}
m:
	n = g + 32
	goto j
h:
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8781232, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == -1 {
		goto n
	}
	t = q
o:
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4510(m, k, p, u, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	o = l
q:
	p = o
	goto e
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = D
	goto q
k:
	p = 0
	goto e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto r
	}
	goto m
n:
	r = 46101808
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto u
	}
v:
	r = d + 32
	goto s
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H != 149 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	if s != 0 {
		j = s
		goto f
	}
c:
	j = e
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = J
	goto o
t:
	u = 0
	goto p
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 1 {
		goto w
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)+68))
	j = F
	goto f
}
func Fn505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, l, n, o, p, q, r, d, e, s, t int32
	var u, v, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(g)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	j = Fn728(m, i, 8796321, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if o == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[13]))
	r = *(*int32)(unsafe.Add(b, _consts[14]))
	d = r
	e = q * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if s != 0 {
		goto f
	}
c:
	f = 24
	d = d + f
	e = e - f
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn89(m, 46098316, 160, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+20))
	m.StepsLeft = a - 1
	Fn756(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn543(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 8478797
a:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if d&268435456 != 0 {
		goto j
	}
	z = 8780413
k:
	m.StepsLeft = a - 1
	Fn4517(m, 1, z, c)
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
	l = 8573163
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
	i = 8535653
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
	e = 8451589
	goto a
h:
	e = 8732389
	goto a
i:
	e = 8605205
	goto a
j:
	z = 8830530
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn552(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, j, k, l, h, e, f, n, i, o, p, q int32
	g = *(*int32)(unsafe.Add(b, _consts[15]))
	c = g
	d = g<<2 - 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < c {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[15]))
	e = h
	f = h<<2 - 4
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[15])) = 0
	q = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, _consts[17])) = q
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[16]))
	k = *(*int32)(unsafe.Add(b, uint32(j+d)))
	m.StepsLeft = a - 1
	Fn411(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = c - 1
		d = d - 4
		goto a
	}
e:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, _consts[16]))
	i = *(*int32)(unsafe.Add(b, uint32(n+f)))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4982(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
g:
	e = e - 1
	f = f - 4
	goto c
f:
	m.StepsLeft = a - 1
	Fn23726(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn867(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn708(m, i, r)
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
	Fn691(m, u, t, 0, w, v)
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
	d = Fn5030(m, x&-8+24)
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
	L = Fn23598(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn23598(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn869(m, c+1)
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
	Fn690(m, p, p)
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
func Fn875(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn708(m, h, n)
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
	Fn691(m, q, p, 0, s, r)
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
	d = Fn5030(m, t&-8+24)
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
	K = Fn23598(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn23598(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn869(m, c+1)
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
	Fn690(m, k, k)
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
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn919(m, b, e, 0)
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
	u = Fn5039(m, 9059171)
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
	r = Fn23713(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn919(m, n, r, f)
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
func Fn925(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, c, d, e, g, q, f, r, p, s, h, i int32
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	l = k - 97
	if base.B2i32(22 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&4325377 == j) != 0 {
		goto b
	}
	n = k
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 0
	c = o
	d = o
	e = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 3 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
	f = 1
h:
	if e != 0 {
		goto i
	}
	p = f
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(s)
	m.StepsLeft = b
	return
b:
	n = 119
	goto c
a:
	c = c + 1
	d = h
	e = i
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+67)))))
	if g != 43 {
		goto k
	}
	h = d
	i = 1
	goto a
l:
	if g != 0 {
		h = d
		i = e
		goto a
	}
	goto f
k:
	if g != 98 {
		goto l
	}
	h = 1
	i = e
	goto a
g:
	q = 98
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(q)
	f = 2
	goto h
i:
	r = 43
	*(*uint8)(unsafe.Add(a, uint32(f+l1))) = uint8(r)
	p = f + 1
	goto j
}
func Fn957(m *base.Module, l0 int32) int32 {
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
	q = Fn5040(m, c+j, n)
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
	s = Fn5040(m, c, o)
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
func Fn973(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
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
func Fn976(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, k, l, N, n, e, o, p, O, P, Q, q, r, s, R int32
	var f, t, S, g, u, v, T, U, V, h, w, x, W, X, Y, y int32
	var c, i, z, A, B, C, Z, aa, j, D, E, F, G, H, I, J int64
	var K int64
	L = m.G0
	d = L - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch N - 1 {
	case 0, 1:
		n = 3600
		i = base.I64_extend_i32_s(k*n) + (c + base.I64_extend_i32_s(l))
		e = 0
		m.StepsLeft = b - 1
		Fn974(m, i, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
		z = 86400
		A = base.I64_rem_s(i, z)
		B = A>>63&z + A
		o = base.I32_wrap_i64(B)
		p = 60
		O = base.I32_rem_u_s(o, p)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(O)
		P = base.I32_div_u_s(o, n)
		C = base.I64_extend_i32_u(P)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		Q = base.I32_div_s(base.I32_wrap_i64(C*4294963696+B), p)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Q)
	case 2:
		q = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		s = d + 12
		R = m.G0
		f = R - 16
		m.G0 = f
		if r == q {
		} else {
			m.StepsLeft = b - 1
			t = Fn970(m, r, c, f+8)
			a = m.M
			b = m.StepsLeft
			if t == 0 {
			} else {
				if s != 0 {
					S = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(s))) = S
				} else {
				}
			}
		}
		m.G0 = f + 16
		Z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aa = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
		j = Z + aa
		g = 0
		m.StepsLeft = b - 1
		Fn974(m, j, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		D = 86400
		E = base.I64_rem_s(j, D)
		F = E>>63&D + E
		u = base.I32_wrap_i64(F)
		v = 60
		T = base.I32_rem_u_s(u, v)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(T)
		U = base.I32_div_u_s(u, int32(3600))
		G = base.I64_extend_i32_u(U)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		V = base.I32_div_s(base.I32_wrap_i64(G*4294963696+F), v)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(V)
	default:
		h = 0
		m.StepsLeft = b - 1
		Fn974(m, c, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
		H = 86400
		I = base.I64_rem_s(c, H)
		J = I>>63&H + I
		w = base.I32_wrap_i64(J)
		x = 60
		W = base.I32_rem_u_s(w, x)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(W)
		X = base.I32_div_u_s(w, int32(3600))
		K = base.I64_extend_i32_u(X)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
		Y = base.I32_div_s(base.I32_wrap_i64(K*4294963696+J), x)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Y)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn977(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, j, k, d, l, n, A, B, C, o, c, D, e, p, q int32
	var E, F, G, H, I, J, K, L, f int32
	var g, r, s, t, u, N, h, v, w, x, y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch z - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	m.StepsLeft = b
	return
b:
	f = 1
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn971(m, l1, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	h = l1 + N
	e = 0
	m.StepsLeft = b - 1
	Fn974(m, h, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(h, v)
	x = w>>63&v + w
	p = base.I32_wrap_i64(x)
	q = 60
	E = base.I32_rem_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(p, int32(3600))
	y = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	G = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), q)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1002(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1004(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 3600
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = base.I64_extend_i32_s(i*j) + (l1 + base.I64_extend_i32_s(k))
	d = 0
	m.StepsLeft = b - 1
	Fn974(m, g, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	r = 86400
	s = base.I64_rem_s(g, r)
	t = s>>63&r + s
	l = base.I32_wrap_i64(t)
	n = 60
	A = base.I32_rem_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(A)
	B = base.I32_div_u_s(l, j)
	u = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	C = base.I32_div_s(base.I32_wrap_i64(u*4294963696+t), n)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, h, i, l, j, f, g, n, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if 246 <= uint32((e-58)&255) {
		goto c
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -9999999
e:
	f = c - 1
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	g = Fn5038(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	q = Fn23695(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	c = 1
	h = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((h-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	c = c + 1
	h = l
	goto j
d:
	j = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	d = j
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, g, d, f)
	goto i
}
func Fn1086(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4485(m, l0, l1)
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
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn4521(m, C, 8460601, 0)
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
	Fn993(m, d, F)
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
	Fn993(m, c, J)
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
func Fn1154(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, e, f, g, h, k, l, n, o, p, q int32
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn4521(m, p, 8526528, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto e
	}
	if e == 2 {
		d = f
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, _consts[19]))
	if e != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn4521(m, h, 8526634, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn4521(m, h, 8526757, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, o, p, q, r, s, d int32
	var t int32
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if i == 8 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = c - 1
	k = Fn729(m, h, f, 8611926, b)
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
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1203(m, n, o, p, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1397(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, d, j, k, q, r, s, t, u, v, w, x, c int32
	var y, l, z, A, B, C, D, f, n, E, o, F int32
	var p, G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	d = e
b:
	if d == 0 {
		goto e
	}
	k = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = h
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto g
	}
	k = j
	goto f
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	l = base.I32_wrap_i64(p)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if z == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn5030(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto l
	}
m:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	Fn1399(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b - 1
	u = Fn4980(m, 28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	A = Fn4980(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, f, E, n)
	goto m
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[21])) = d + i
	e = -1
	o = m.G0
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	p = Fn569(m, l0, c+12, c+i)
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
	r = Fn1453(m, l2, l0)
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
	*(*int32)(unsafe.Add(b, _consts[23])) = f
	*(*int32)(unsafe.Add(b, _consts[24])) = f
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[25])) = f + t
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
	*(*uint8)(unsafe.Add(b, _consts[22])) = uint8(l)
	m.StepsLeft = a - 1
	u = Fn1458(m)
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
	Fn1452(m)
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
func Fn1541(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[26]))))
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[27]))))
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
func Fn1625(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn708(m, d, p)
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
	s = Fn708(m, f, r)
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
	Fn691(m, y, x, 0, w, v)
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
	Fn690(m, o, o)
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
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn708(m, c, i)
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
	l = Fn708(m, e, k)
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
	Fn691(m, s, r, 0, p, q)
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
	F = Fn1576(m, d+t, D, f+t, E, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn690(m, h, h)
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
func Fn1721(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1942(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, t, d, u, v, h, i, w, e, x, j, y, k, l int32
	var n, o, p, q, r, z, A, s, B int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn708(m, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	k = d
	l = h
	n = 4
f:
	o = 9
	p = k
	q = n
	r = l
g:
	m.StepsLeft = a - 1
	Fn691(m, o, r, 0, q, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn1941(m, l1, e+16, x, s, 8656368)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	s = A
	goto c
d:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, 2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		o = g
		p = c
		q = c
		r = c
		goto g
	}
a:
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 1 {
		s = 0
		goto c
	}
	j = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto h
	}
	k = j
	l = 2
	n = 6
	goto f
e:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
}
func Fn2002(m *base.Module, l0 int32) {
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
	Fn2000(m, l0+48)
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
	c = Fn5005(m)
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
	n = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	o = *(*int32)(unsafe.Add(b, _consts[29]))
	*(*int32)(unsafe.Add(b, uint32(c)+19)) = o
	f = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn3258(m, p, c, d, e, e)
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
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4698(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, o, p, q, r, i, s, j, g, t, e, k, h, u, f, l int32
	var n, v, w, c int32
	b = 0
	m.StepsLeft = a - 1
	o = Fn3190(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3183(m, l0)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = b
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn3183(m, l0)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i < 0 {
		c = b
		goto a
	}
	if i&128 != 0 {
		goto c
	}
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3183(m, l0)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		c = b
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		c = b
		goto a
	}
	if g&128 != 0 {
		j = e
		goto d
	}
	k = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	h = Fn3183(m, l0)
	d = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if h < 0 {
		c = b
		goto a
	}
	f = h&127 | k<<7
	if 2048 < uint32(f) {
		c = b
		goto a
	}
	if h&128 != 0 {
		k = f
		goto e
	}
	l = 0
	if base.B2i32(e == l)|base.B2i32(f == l) != 0 {
		c = b
		goto a
	}
	n = 15
	if l2 != 0 {
		c = n
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(v))) = e
	w = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(w)+4)) = f
	c = n
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn2259(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2330(m *base.Module, l0 int32) int32 {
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
	t = Fn2351(m, e, l0)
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
	w = *(*int32)(unsafe.Add(b, _consts[30]))
	if w == c {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[31]))
	if x == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[32]))
	if y == 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[33]))
	if z == 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[34]))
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
	Fn2301(m, e)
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
	q = Fn2268(m, i, j, h, j)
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
	B = Fn2268(m, e, v, 0, 9705424)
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
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4717(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn2320(m, l0, j, j+s)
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
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	l = 46096552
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
	g = 8423336
d:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn524(m, z, g, 0)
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
	o = Fn2320(m, l0, i, i)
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
	x = Fn2332(m)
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
	f = 46096528
	g = 8430578
	goto d
f:
	f = l
	g = 8767061
	goto d
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, d, i, j, k, w, l, n, o, p int32
	var x, q, e, y, r, s, z int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto f
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn708(m, d, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
g:
	m.StepsLeft = a - 1
	Fn691(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	m.StepsLeft = a - 1
	Fn2371(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	s = 1
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&64 != 0 {
		goto i
	}
	r = 262
j:
	s = r
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q == 0 {
		goto b
	}
	e = q
	goto c
e:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
i:
	r = 6
	goto j
}
func Fn2646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = 1
	if uint32(g-c) <= uint32(c) {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto o
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+76, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	A = Fn2412(m, z, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
d:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+16, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+32, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+40, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+52, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2621(m, l0+68, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, l, n, o, p, q, a, f, r, d, e, g, h, s, t, i int32
	var j, u, v int32
	_ = u
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 2 <= uint32(k-1) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = m.G0
	a = q - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = a
	m.StepsLeft = c - 1
	f = Fn2610(m, l0, o, p, 833, a)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	i = f
e:
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if a != j {
		goto f
	}
b:
	m.G0 = a + 4112
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	l = Fn2669(m, l1, l2)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if uint32(e) < uint32(d) {
		goto g
	}
	h = d
h:
	m.StepsLeft = c - 1
	s = Fn2700(m, e, h-e, l2)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto e
g:
	g = d - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = g
	h = g
	goto h
f:
	m.StepsLeft = c - 1
	u = Fn2376(m, j)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2686(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, k, l, n, e, o, p, f, q, r, g, s, t, u, v int32
	var w, x, h, y, z, i, A, B, C, D, j int32
	_ = C
	d = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	c = Fn2410(m, d, 88)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	j = 0
e:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = d
	m.StepsLeft = a - 1
	l = Fn2662(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 32
	m.StepsLeft = a - 1
	o = Fn2659(m, l0+e, c+e, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = 40
	m.StepsLeft = a - 1
	q = Fn2659(m, l0+f, c+f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = 12
	m.StepsLeft = a - 1
	s = Fn2655(m, l0+g, c+g, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+48)))
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	*(*uint8)(unsafe.Add(b, uint32(c)+50)) = uint8(v)
	m.StepsLeft = a - 1
	w = Fn2660(m, l0, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	h = 68
	m.StepsLeft = a - 1
	y = Fn2659(m, l0+h, c+h, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	i = 76
	m.StepsLeft = a - 1
	A = Fn2659(m, l0+i, c+i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		j = c
		goto e
	}
b:
	m.StepsLeft = a - 1
	C = Fn2646(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 9059171
	d = g
d:
	m.StepsLeft = a - 1
	Fn2637(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 68
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2621(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 63)
	m.StepsLeft = a - 1
	p = Fn2645(m, l0, 0, c+o, d-o, 20, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 46096128 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2638(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 9059171
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2621(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2687(m, l2, 8643427)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 9059171
	d = g
d:
	m.StepsLeft = a - 1
	Fn2637(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 76
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2621(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 35)
	m.StepsLeft = a - 1
	p = Fn2645(m, l0, 0, c+o, d-o, 21, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 46096128 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2638(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 9059171
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2621(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2687(m, l2, 8443366)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, e, r, h, f, i, c, d, s, j, t, g, k int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-4)))
	m.StepsLeft = b - 1
	e = Fn2329(m, q, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	k = -1
f:
	if k == -1 {
		goto g
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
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
e:
	h = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		g = h
		goto c
	}
	c = i - f
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	k = 0
	goto f
h:
	base.MemoryCopy(m, j, f, c)
	goto i
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4521(m, l, 8748792, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2751(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn715(m, d, c+28, j)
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
	Fn691(m, l, e, 0, e, k)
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
	Fn2371(m, l0, l1, 4, c+8)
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
	Fn690(m, h, h)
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
func Fn2791(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[40]))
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
	m.StepsLeft = b - 1
	Fn4409(m, d, c)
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
func Fn2820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2975(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	Fn691(m, l, o, 0, k, n)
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3180(m, p, 6, 0, 1)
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
	Fn3104(m, p)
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
	Fn690(m, e, e)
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
	u = *(*int32)(unsafe.Add(b, _consts[41]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[42]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8726504, 0)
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
func Fn3129(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	Fn691(m, l, o, 0, k, n)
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3179(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn3104(m, p)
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
	Fn690(m, e, e)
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
	u = *(*int32)(unsafe.Add(b, _consts[41]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[42]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8726504, 0)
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
	q = 3
	goto l
}
func Fn3134(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	Fn691(m, l, o, 0, k, n)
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3188(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3104(m, p)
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
	Fn690(m, e, e)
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
	u = *(*int32)(unsafe.Add(b, _consts[41]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[42]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8726504, 0)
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
func Fn3142(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	Fn691(m, l, o, 0, k, n)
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn3195(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3104(m, p)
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
	Fn690(m, e, e)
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
	t = *(*int32)(unsafe.Add(b, _consts[41]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[42]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8726504, 0)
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
func Fn3185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bF, aP, bG, bH, c, d, C, D, bI, aQ, E, an, F, bJ, aR, G int32
	var ao, H, bK, ap, I, aq, J, bL, aS, aT, e, f, w, bM, K, ar int32
	var bN, aU, aV, aW, aX, as, aY, at, n, o, L, aZ, bO, a0, a1, x int32
	var y, bP, a2, N, au, O, bQ, a3, P, av, Q, bR, aw, R, ax, S int32
	var bS, a4, a5, g, h, z, bT, T, ay, bU, a6, a7, a8, a9, az, ba int32
	var aA, p, q, U, bb, bV, bc, bd, r, be, V, bW, bf, W, aB, X int32
	var bX, bg, Y, aC, Z, bY, aD, aa, aE, ab, bZ, bh, bi, i, j, A int32
	var b0, ac, aF, b1, bj, bk, bl, bm, aG, bn, aH, s, t, ad, bo, b2 int32
	var bp, bq, br, ae, b3, bs, af, aI, ag, b4, bt, ah, aJ, ai, b5, aK int32
	var aj, aL, ak, b6, bu, bv, k, l, B, b7, al, aM, b8, bw, bx, by int32
	var bz, aN, bA, aO, u, v, am, bB, b9, bC, bD, bE int32
	if l1 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = bH
	d = l1 + 16
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if C&4 != 0 {
		goto o
	}
	if C&8 != 0 {
		goto p
	}
	ae = 0
	if base.B2i32(d&3 == ae)|base.B2i32(c == ae) == ae {
		goto q
	}
	k = d
	l = c
	B = base.B2i32(c != ae)
e:
	if B == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(10 == b7)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bA = k
	aO = l
s:
	if aO == 0 {
		goto i
	}
	u = bA
	v = aO
a:
	am = u
	bB = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if 10 == b9 {
		goto u
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		am = am + bC
		bB = bD
		goto t
	}
i:
	bE = 0
v:
	m.StepsLeft = a
	return bE
m:
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	c = bF - aP
	d = bG + aP
	goto n
o:
	D = 0
	if base.B2i32(d&3 == D)|base.B2i32(c == D) == D {
		goto w
	}
	e = d
	f = c
	w = base.B2i32(c != D)
f:
	if w == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(13 == bM)|base.B2i32(uint32(f) < 4) == 0 {
		goto x
	}
	aY = e
	at = f
y:
	if at == 0 {
		goto j
	}
	n = aY
	o = at
b:
	L = n
	aZ = o
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if 13 == bO {
		goto A
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		L = L + a0
		aZ = a1
		goto z
	}
j:
	x = 0
B:
	y = 0
	if base.B2i32(d&3 == y)|base.B2i32(c == y) == y {
		goto C
	}
	g = d
	h = c
	z = base.B2i32(c != y)
g:
	if z == 0 {
		goto k
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(10 == bT)|base.B2i32(uint32(h) < 4) == 0 {
		goto D
	}
	ba = g
	aA = h
E:
	if aA == 0 {
		goto k
	}
	p = ba
	q = aA
c:
	U = p
	bb = q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 10 == bV {
		goto G
	}
	bc = 1
	bd = bb - bc
	if bd != 0 {
		U = U + bc
		bb = bd
		goto F
	}
k:
	r = 0
H:
	if base.B2i32(x == y)|base.B2i32(r == x+1) == 0 {
		goto I
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
J:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C & -5
	m.StepsLeft = a
	return r
w:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bI == 13 {
		goto K
	}
	aQ = 1
	E = c - aQ
	an = 0
	F = d + aQ
	if base.B2i32(F&3 == an)|base.B2i32(E == an) != 0 {
		e = F
		f = E
		w = base.B2i32(E != an)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bJ == 13 {
		n = F
		o = E
		goto b
	}
	aR = 2
	G = c - aR
	ao = 0
	H = d + aR
	if base.B2i32(H&3 == ao)|base.B2i32(G == ao) != 0 {
		e = H
		f = G
		w = base.B2i32(G != ao)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 13 {
		n = H
		o = G
		goto b
	}
	ap = 3
	I = c - ap
	aq = 0
	J = d + ap
	if base.B2i32(J&ap == aq)|base.B2i32(I == aq) != 0 {
		e = J
		f = I
		w = base.B2i32(I != aq)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bL == 13 {
		n = J
		o = I
		goto b
	}
	aS = 4
	aT = c - aS
	e = d + aS
	f = aT
	w = base.B2i32(aT != 0)
	goto f
K:
	n = d
	o = c
	goto b
x:
	K = e
	ar = f
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(K)))
	aU = bN ^ 218959117
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		n = K
		o = ar
		goto b
	}
	aW = 4
	aX = K + aW
	as = ar - aW
	if 3 < uint32(as) {
		K = aX
		ar = as
		goto L
	}
	aY = aX
	at = as
	goto y
A:
	x = L
	goto B
C:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bP == 10 {
		goto M
	}
	a2 = 1
	N = c - a2
	au = 0
	O = d + a2
	if base.B2i32(O&3 == au)|base.B2i32(N == au) != 0 {
		g = O
		h = N
		z = base.B2i32(N != au)
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bQ == 10 {
		p = O
		q = N
		goto c
	}
	a3 = 2
	P = c - a3
	av = 0
	Q = d + a3
	if base.B2i32(Q&3 == av)|base.B2i32(P == av) != 0 {
		g = Q
		h = P
		z = base.B2i32(P != av)
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bR == 10 {
		p = Q
		q = P
		goto c
	}
	aw = 3
	R = c - aw
	ax = 0
	S = d + aw
	if base.B2i32(S&aw == ax)|base.B2i32(R == ax) != 0 {
		g = S
		h = R
		z = base.B2i32(R != ax)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bS == 10 {
		p = S
		q = R
		goto c
	}
	a4 = 4
	a5 = c - a4
	g = d + a4
	h = a5
	z = base.B2i32(a5 != 0)
	goto g
M:
	p = d
	q = c
	goto c
D:
	T = g
	ay = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = *(*int32)(unsafe.Add(b, uint32(T)))
	a6 = bU ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		p = T
		q = ay
		goto c
	}
	a8 = 4
	a9 = T + a8
	az = ay - a8
	if 3 < uint32(az) {
		T = a9
		ay = az
		goto N
	}
	ba = a9
	aA = az
	goto E
G:
	r = U
	goto H
I:
	if uint32(r) < uint32(x) {
		goto O
	}
	be = 0
P:
	if be != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C&-13 | 8
	m.StepsLeft = a
	return x
O:
	be = r
	goto P
p:
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(c == V) == V {
		goto Q
	}
	i = d
	j = c
	A = base.B2i32(c != V)
h:
	if A == 0 {
		goto l
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(13 == b0)|base.B2i32(uint32(j) < 4) == 0 {
		goto R
	}
	bn = i
	aH = j
S:
	if aH == 0 {
		goto l
	}
	s = bn
	t = aH
d:
	ad = s
	bo = t
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if 13 == b2 {
		goto U
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ad = ad + bp
		bo = bq
		goto T
	}
l:
	br = 0
V:
	m.StepsLeft = a
	return br
Q:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bW == 13 {
		goto W
	}
	bf = 1
	W = c - bf
	aB = 0
	X = d + bf
	if base.B2i32(X&3 == aB)|base.B2i32(W == aB) != 0 {
		i = X
		j = W
		A = base.B2i32(W != aB)
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bX == 13 {
		s = X
		t = W
		goto d
	}
	bg = 2
	Y = c - bg
	aC = 0
	Z = d + bg
	if base.B2i32(Z&3 == aC)|base.B2i32(Y == aC) != 0 {
		i = Z
		j = Y
		A = base.B2i32(Y != aC)
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bY == 13 {
		s = Z
		t = Y
		goto d
	}
	aD = 3
	aa = c - aD
	aE = 0
	ab = d + aD
	if base.B2i32(ab&aD == aE)|base.B2i32(aa == aE) != 0 {
		i = ab
		j = aa
		A = base.B2i32(aa != aE)
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bZ == 13 {
		s = ab
		t = aa
		goto d
	}
	bh = 4
	bi = c - bh
	i = d + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
W:
	s = d
	t = c
	goto d
R:
	ac = i
	aF = j
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(ac)))
	bj = b1 ^ 218959117
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		s = ac
		t = aF
		goto d
	}
	bl = 4
	bm = ac + bl
	aG = aF - bl
	if 3 < uint32(aG) {
		ac = bm
		aF = aG
		goto X
	}
	bn = bm
	aH = aG
	goto S
U:
	br = ad
	goto V
q:
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b3 == 10 {
		goto Y
	}
	bs = 1
	af = c - bs
	aI = 0
	ag = d + bs
	if base.B2i32(ag&3 == aI)|base.B2i32(af == aI) != 0 {
		k = ag
		l = af
		B = base.B2i32(af != aI)
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if b4 == 10 {
		u = ag
		v = af
		goto a
	}
	bt = 2
	ah = c - bt
	aJ = 0
	ai = d + bt
	if base.B2i32(ai&3 == aJ)|base.B2i32(ah == aJ) != 0 {
		k = ai
		l = ah
		B = base.B2i32(ah != aJ)
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b5 == 10 {
		u = ai
		v = ah
		goto a
	}
	aK = 3
	aj = c - aK
	aL = 0
	ak = d + aK
	if base.B2i32(ak&aK == aL)|base.B2i32(aj == aL) != 0 {
		k = ak
		l = aj
		B = base.B2i32(aj != aL)
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if b6 == 10 {
		u = ak
		v = aj
		goto a
	}
	bu = 4
	bv = c - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto e
Y:
	u = d
	v = c
	goto a
r:
	al = k
	aM = l
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(al)))
	bw = b8 ^ 168430090
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		u = al
		v = aM
		goto a
	}
	by = 4
	bz = al + by
	aN = aM - by
	if 3 < uint32(aN) {
		al = bz
		aM = aN
		goto Z
	}
	bA = bz
	aO = aN
	goto s
u:
	bE = am
	goto v
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, l, e, g, c, h, n, o, p, q, r, s, t, i int32
	var j, u int32
	_ = l
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	l = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto b
	}
	e = 4096
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = f | e
	if l5 == 1 {
		goto d
	}
	g = 36
e:
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = (f^j)&e ^ j
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	e = 2048
	goto c
d:
	g = 32
	goto e
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = u
	goto f
g:
	h = *(*int32)(unsafe.Add(b, uint32(c+g)))
	if base.B2i32(h != 2)&base.B2i32(l2&base.B2i32(h == 1) == 0) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if p != -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8768386, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = -1
		goto h
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn3267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, i, j, w, L, k, N, x, l, n, y, O, g, P, z int32
	var Q, R, S, c, o, T, U, p, V, W, X, q, r, Y, A, B int32
	var C, s, D, Z, aa, ab, d, t, E, ac, F, ad, ae, af, h, G int32
	var H, ag, I, ah, J, e, K, ai, aj, f int32
	u = l1 & 15
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch u - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
n:
	m.StepsLeft = a - 1
	K = Fn3260(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto b
	}
	m.StepsLeft = a - 1
	Fn3269(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
m:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(b, _consts[43]))
	C = *(*int32)(unsafe.Add(b, uint32(B)+260))
	s = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if A == s {
		goto o
	}
	d = A
	t = B
p:
	E = *(*int32)(unsafe.Add(b, uint32(t)+264))
	ac = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if ac == d {
		goto q
	}
	h = d
	G = t
r:
	H = *(*int32)(unsafe.Add(b, uint32(G)+84))
	ag = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if ag != h {
		goto s
	}
	I = 16
	m.StepsLeft = a - 1
	ah = Fn4747(m, l0+I, h, H+I, h)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto t
	}
	J = 3
u:
	e = J
c:
	if e != 0 {
		u = e
		goto i
	}
	goto n
l:
	S = *(*int32)(unsafe.Add(b, _consts[44]))
	c = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if T == 8 {
		goto w
	}
	if o != 0 {
		q = o
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto x
	}
y:
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = X
	goto v
k:
	x = 46101808
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(x)))
	if l == 0 {
		goto A
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n != 0 {
		goto B
	}
C:
	x = l + 32
	goto z
j:
	v = 46101808
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)))
	if i == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto F
	}
G:
	v = i + 32
	goto D
H:
	if k != 0 {
		f = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn3268(m, l1, 8658236, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	goto H
E:
	k = 0
	goto f
F:
	w = *(*int32)(unsafe.Add(b, uint32(j)+12))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w|base.B2i32(L != 1) != 0 {
		k = w
		goto f
	}
	goto G
a:
	m.StepsLeft = a
	return 0
I:
	if g == 0 {
		goto J
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if z != 0 {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	Fn3268(m, l1, 8440544, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return R
g:
	goto I
A:
	g = 0
	goto g
B:
	y = *(*int32)(unsafe.Add(b, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y|base.B2i32(O != 1) != 0 {
		g = y
		goto g
	}
	goto C
J:
	m.StepsLeft = a - 1
	Fn3268(m, l1, 8658036, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if r != 0 {
		f = r
		goto b
	}
	m.StepsLeft = a - 1
	Fn3268(m, l1, 8658388, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	r = 0
	goto h
K:
	r = q
	goto h
d:
	goto K
w:
	U = *(*int32)(unsafe.Add(b, uint32(o)+16))
	q = U
	goto d
x:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if W != 0 {
		q = 0
		goto d
	}
	goto y
o:
	D = 16
	m.StepsLeft = a - 1
	Z = Fn4747(m, l0+D, s, C+D, s)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(b, _consts[43]))
		ab = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = ab
		t = aa
		goto p
	}
	e = 1
	goto c
q:
	F = 16
	m.StepsLeft = a - 1
	ad = Fn4747(m, l0+F, d, E+F, d)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(b, _consts[43]))
		af = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = af
		G = ae
		goto r
	}
	e = 2
	goto c
s:
	e = 0
	goto c
t:
	J = 0
	goto u
}
func Fn3290(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	d = Fn4817(m, c+16)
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
		j = 8615200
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
	u = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn4819(m, x, c+28, c+24, 0)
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
	Fn4523(m, 8829644, c)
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
	Fn4982(m, d)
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
	j = 8660671
	goto d
g:
	e = 8674610
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = t + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3333(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, d, i, g, j, k, h, c, q, l, f, n, o, r int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = (p + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(i-g) {
		goto a
	}
	j = e + 16
	k = i - d
	if uint32(k) < uint32(j) {
		goto b
	}
	h = k
c:
	m.StepsLeft = b - 1
	c = Fn5030(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[45])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l + e
	f = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + e
	f = g
	goto e
b:
	h = j
	goto c
d:
	m.StepsLeft = b
	return
f:
	base.MemoryFill(m, f, int32(0), n)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = f
	m.StepsLeft = b
	return
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4724(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4728(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4729(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4735(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4744(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4745(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4741(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4742(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4743(m, l0+n, c, d)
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
	Fn4697(m, t)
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
	Fn4697(m, y)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 46101488
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 46101488
	goto g
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3612(m, g, q, h, l1, l0)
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
	Fn4697(m, y)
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
	Fn4697(m, D)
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
func Fn3640(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4403(m, f, 0, l1, l0)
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
	Fn4771(m, d)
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
	Fn3315(m, l0)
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
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4403(m, f, 0, l1, l0)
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
	Fn4773(m, d)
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
	Fn3315(m, l0)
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
func Fn3683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, e, o, p, q, g, c, r, h, f, s, i, t int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = p + q
	m.StepsLeft = b - 1
	c = Fn5030(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		base.MemoryCopy(m, h, e+16, f)
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = s + 1
	if i != 0 {
		base.MemoryCopy(m, h+f, d+16, i)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l&o&512 | 22
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	m.StepsLeft = b
	return l1 + 28
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4720(m, d)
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
	Fn4982(m, c)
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
	Fn4697(m, z)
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
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3810(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3832(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3812(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3834(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3836(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3820(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3841(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3821(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3842(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3822(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3843(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn3344(m, l0, i)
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
	Fn3321(m, d, l0)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4515(m, 8, 8663516, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3951(m, c, g, 2, l1, l0)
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
	Fn4697(m, y)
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
	Fn3833(m, h, i, 2, l1, l0)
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
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, d, s, h, t, e, f, u, g, i, v, j int32
	var w, x, y, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		k = e
		goto a
	}
	g = f
	i = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	l = i
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	m.StepsLeft = b
	return l1 + 28
a:
	l = k
	n = 6
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8478282, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		g = d
		i = c
		goto d
	}
	k = c
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, h, o, p, e, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, i, H, I, j, c, J, d, K, L int32
	var N, k, l, n, O int32
	var P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3321(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 46101488
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		j = 0
	}
m:
	c = j
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto n
	}
	k = 6
	l = c
o:
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
d:
	if h != 10 {
		e = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	e = o + 8
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn110(m, F)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if G != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+192))
	j = I
	goto m
k:
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+180))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+176))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+172))
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	c = s
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(i)+188))
	c = H
	goto a
n:
	m.StepsLeft = b - 1
	d = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(L)
	P = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = 262
	l = d
	goto o
}
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4698(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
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
	x = Fn3344(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = e + d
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
	o = *(*int32)(unsafe.Add(a, _consts[49]))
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
	u = Fn3276(m, d)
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
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4760(m, d, f)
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
	s = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3344(m, l0, l)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4760(m, d, f)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3344(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
func Fn4331(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4760(m, d, f)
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
	s = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3344(m, l0, l)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
func Fn4332(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4760(m, d, f)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3344(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
func Fn4474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h != 0 {
		goto a
	}
	b = 46102480
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8456283
d:
	m.StepsLeft = c - 1
	l = Fn4550(m, 8997923, 1, l2+16, k, e, 5)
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
	g = 2734
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 46099472
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn5038(m, 1, 92)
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
	e = 8454338
	goto d
f:
	g = 2733
	goto g
}
func Fn4528(m *base.Module, l0 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[43]))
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
	F = Fn4527(m)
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	J = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn4635(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, c, d, f, o, p, g, q, r, s, e, t, u int32
	var h, i, v int32
	var w int64
	j = 46102712
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (v - i) >> 4
		m.StepsLeft = b
		return 0
	}
	f = c + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if g == q {
		goto c
	}
	e = g
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = u + 16
a:
	h = 24
	c = c + h
	d = d - h
	goto b
c:
	m.StepsLeft = b - 1
	Fn4694(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		e = s
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn4680(m *base.Module) {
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
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if n != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, _consts[55])) = d
		*(*int64)(unsafe.Add(a, _consts[56])) = d
		*(*int64)(unsafe.Add(a, _consts[57])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[58])) = d
		*(*int64)(unsafe.Add(a, _consts[59])) = d
		*(*int64)(unsafe.Add(a, _consts[60])) = d
		*(*int32)(unsafe.Add(a, _consts[61])) = 1
		f = 0
		*(*int32)(unsafe.Add(a, _consts[62])) = f
		*(*int32)(unsafe.Add(a, _consts[63])) = f
		*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(f)
	} else {
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = c - 1
	g = Fn23525(m, p, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = g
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
	*(*int64)(unsafe.Add(a, _consts[67])) = r + s*1000000000
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4718(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, g, h, l, n, e, c, o, i, p, q, r, j int32
	_ = l
	k = m.G0
	d = k - 1088
	m.G0 = d
	f = 1
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	if uint32(g) <= uint32(f) {
		goto b
	}
	h = g
c:
	m.StepsLeft = a - 1
	l = Fn327(m, l0, h, 46, 69, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5030(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	if e != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(p)
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	j = 534
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.G0 = d + 1088
	m.StepsLeft = a
	return c
b:
	h = f
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, d, e)
	goto e
f:
	m.StepsLeft = a - 1
	Fn4714(m, 6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = r | 512
	goto g
}
func Fn4830(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, i, l, j, n, o, k, p, q, r, s, h int32
	var t int64
	_ = q
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(e) <= uint32(d) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+124))
	k = o
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p == 6 {
		goto e
	}
a:
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = k + d<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b
	return d
c:
	f = e
	g = e << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	j = Fn5031(m, l, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = j
	k = j
	goto d
g:
	i = f + 16
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	f = i
	g = g + 256
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4803(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4945(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn4830(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 46101076
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	u = G + H<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	I = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn5049(m *base.Module, l0 int32) {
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
func Fn5166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, o, i, j, c, p, q, f, r, g, s, t, u, v int32
	var k, w, x, y, z, A, l, h int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		h = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn5148(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		h = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto f
	}
c:
	h = e
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+16)))
	f = c + 4
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	v = *(*int32)(unsafe.Add(b, uint32(c+12)))
	k = 0
	m.StepsLeft = a - 1
	w = Fn5153(m, e, t, u, v, g, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, g, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn5150(m, e, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	l = c + 20
	if uint32(l) < uint32(j+i*20) {
		c = l
		goto g
	}
	goto c
	goto c
}
func Fn5315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, s, c, t, d, f, g, h, i, j, u, k, l int32
	var v, n, w, o, x, y, z int32
	_ = q
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 1
	g = 2
	if base.B2i32(uint32(d-f) < uint32(g))|base.B2i32(uint32(d-115) < uint32(g)) != 0 {
		h = f
		goto f
	}
	h = base.B2i32(uint32(d-1500) < 100)
f:
	if h != 0 {
		goto b
	}
	if c < 0 {
		goto g
	}
	i = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = u
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b - 1
	q = Fn5316(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = 1500
	goto h
i:
	k = 0 - j
	goto j
k:
	m.StepsLeft = b - 1
	Fn5174(m, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn5293(m, n)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5174(m, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto p
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, e, p, A, B, t, C, f, g, q, u, h, D, n, E int32
	var F, v, G, H, I, J, i, w, j, r, x, k, K, o, L, N int32
	var y, O, P, Q, R, l, z, S, d int32
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	e = l0
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p == 0 {
		goto g
	}
h:
	if l1 == 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 13 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t != 0 {
		goto i
	}
	f = 0
j:
	if p == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 0
	D = m.G0
	n = D - 16
	m.G0 = n
	if base.B2i32(g == h)|base.B2i32(q == h) != 0 {
		i = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 0 {
		i = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = 0
	m.StepsLeft = b - 1
	G = Fn5154(m, F, q, f, u, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn5155(m, g, q, f, u, G, n+12)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if I == v {
		i = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	i = J
b:
	m.G0 = n + 16
	if i != 0 {
		z = i
		goto k
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if j == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	K = m.G0
	o = K - 16
	m.G0 = o
	if base.B2i32(j == k)|base.B2i32(r == k) != 0 {
		l = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		l = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = 0
	m.StepsLeft = b - 1
	O = Fn5154(m, N, r, f, x, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn5155(m, j, r, f, x, O, o+12)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == y {
		l = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = R
c:
	m.G0 = o + 16
	if l == 0 {
		d = c
		goto a
	}
	z = l
k:
	S = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d = base.B2i32(uint32(S-3) < 2)
a:
	m.StepsLeft = b
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == 0 {
		d = c
		goto a
	}
	e = s
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if A == 0 {
		d = c
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = C
	goto j
}
func Fn5427(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5163(m, j, 2907, l0)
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
	Fn5163(m, l, 2907, l0)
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
	Fn5163(m, h, 2906, l0)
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
	Fn5163(m, k, 2906, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, k, l, n, o, p, g int32
	var d int64
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = c
	return g
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10763560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == e {
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn5073(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5443(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = b
	goto e
}
func Fn5489(m *base.Module, l0 int32) int32 {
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
	e = Fn5171(m, 50)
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
	Fn5453(m, e, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5173(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5174(m, e)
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
	x = Fn5074(m, w)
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
	u = Fn5074(m, 9059171)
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
	q = Fn5074(m, g)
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
	j = Fn5074(m, 9059171)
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
	o = Fn5074(m, 9059171)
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
	s = Fn5074(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
}
func Fn5534(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[71]))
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
	l = *(*int32)(unsafe.Add(a, _consts[71]))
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
	o = *(*int32)(unsafe.Add(a, _consts[71]))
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
	q = *(*int32)(unsafe.Add(a, _consts[71]))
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
	s = *(*int32)(unsafe.Add(a, _consts[71]))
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
func Fn5611(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, e, f, k, r, g, s, t, h, u, o, l, n, p, v int32
	var q, i, w, x, y, z, b int32
	d = 0
	if base.B2i32(l0 == d)|l1 != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 20 < uint32(f) {
		b = d
		goto a
	}
	if int32(1)<<(uint(f)%32)&1823226 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == 32 {
		b = d
		goto a
	}
	o = 8447929
	if h == o {
		goto f
	}
	if h == 0 {
		goto g
	}
	l = h
	n = o
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p != v {
		goto i
	}
	q = 1
	if p != 0 {
		l = l + q
		n = n + q
		goto h
	}
	i = 1
b:
	if i != 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = c
	return y
a:
	m.StepsLeft = c
	return b
j:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = z
	goto a
c:
	if f == 2 {
		goto j
	}
	if f != 18 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r != 18 {
		b = k
		goto a
	}
	goto l
d:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c
	return s
e:
	m.StepsLeft = c
	return g
f:
	i = 1
	goto b
g:
	i = 0
	goto b
i:
	i = 0
	goto b
}
func Fn5613(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 8447929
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
func Fn5673(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[71]))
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
	u = *(*int32)(unsafe.Add(a, _consts[71]))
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
	w = *(*int32)(unsafe.Add(a, _consts[71]))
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
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn5744(m, l0, t, d)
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
	r = Fn5744(m, l0, q, d+1)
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
	Fn5735(m, l0, n, 1099, 9026246, o, 0)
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
	j = Fn5744(m, l0, i, d)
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
func Fn5804(m *base.Module, l0 int32) int32 {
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
	s = Fn5803(m, l0)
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
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, y, H, i, c, s, z, o, I, J, d, t, n, u, A, K int32
	var j, e, v, B, p, L, N, f, w, C, D, E, O, P, Q, g int32
	var k, F, q, R, S, T, h, l, G, x int32
	r = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < y {
		goto f
	}
g:
	x = 0
c:
	m.StepsLeft = b
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = y
	c = H
	s = r
	z = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+s)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 2000 {
		h = i
		l = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J != 16 {
		h = i
		l = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		h = i
		l = c
		goto a
	}
	if l0 == d {
		x = o
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if t&4|base.B2i32(t&16 == 0) != 0 {
		h = i
		l = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if n == 0 {
		h = i
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t | 4
	u = 0
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u < A {
		goto i
	}
d:
	q = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R ^ 4
	if q != 0 {
		x = q
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = S
	l = T
a:
	G = z + 1
	if G < h {
		i = h
		c = l
		s = s + 4
		z = G
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = A
	e = K
	v = u
	B = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+v)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 2000 {
		g = j
		k = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if N != 16 {
		g = j
		k = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f == 0 {
		g = j
		k = e
		goto b
	}
	if l0 == f {
		q = p
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w&4|base.B2i32(w&16 == 0) != 0 {
		g = j
		k = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if C == 0 {
		g = j
		k = e
		goto b
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w | D
	m.StepsLeft = b - 1
	E = Fn5921(m, l0, C)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = O ^ D
	if E != 0 {
		q = E
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	g = P
	k = Q
b:
	F = B + 1
	if F < g {
		j = g
		e = k
		v = v + 4
		B = F
		goto j
	}
	goto d
	goto d
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	d = *(*int32)(unsafe.Add(a, _consts[72]))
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
	n = Fn5909(m, l+48, 10, c)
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
	Fn5532(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5532(m, g, h, i, 16, 0)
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
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, k, c, l, n, o, e, p, q, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch h - 1 {
	case 0:
		goto e
	default:
	case 3:
		e = l1
		goto a
	}
f:
	if l1 == l2 {
		f = g
		goto b
	}
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) < 2 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if j&2 == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	p = Fn5998(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	f = p
	goto b
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	if i != 45 {
		e = l1
		goto a
	}
	goto f
h:
	e = c
	goto a
d:
	if l3&1 == 0 {
		goto i
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if k&4 != 0 {
		m.StepsLeft = a
		return 1
	}
i:
	c = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if c == l2 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l - 1 {
	case 0:
		goto j
	default:
	case 4:
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if o == 45 {
		d = c
		goto c
	}
	goto h
j:
	n = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if n != 45 {
		e = c
		goto a
	}
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 0
}
func Fn6126(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, c, k, l, n, o, p, q, g, r, s, t, h, u, d int32
	var v, w, x, y, i, z, A, f int32
	_ = o
	j = m.G0
	e = j - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if k&64 != 0 {
		g = c
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if 249 < l-n {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6068(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = q
c:
	r = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if s != 38 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn6071(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6110(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(b, uint32(w)+16))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if y != 59 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6071(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = 9037043
	d = 0
	m.StepsLeft = a - 1
	Fn6063(m, l0, 1, 68, 3, d, d, d, d, 8524179, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = d
	goto b
e:
	i = 0
	m.StepsLeft = a - 1
	Fn6066(m, l0, 23, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = i
	goto b
}
func Fn6223(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, c, o, p, q, d, r, s int32
	var t, u, v int32
	_ = f
	e = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	f = Fn737(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn759(m, l0, 8617771, 5, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn759(m, l0, 8724996, 4, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	Fn759(m, l0, 8592026, 6, l)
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
	p = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	Fn762(m, l0, 8710211, 7, p)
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
	s = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	Fn762(m, l0, 8700308, 4, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn759(m, l0, 8690145, 4, u)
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
	Fn763(m, l0, 8710211, 7, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn763(m, l0, 8700308, 4, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6327(m *base.Module, l0 int32) int32 {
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
	Fn6289(m, 12, l0, l0+72)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn6263(m, p)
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
	Fn6374(m, x, 3092, c)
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
	Fn6276(m, c, 3093)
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
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn11757(m, e, c+1, 9059171, 0)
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
		i = Fn23713(m, l1)
		b = m.M
		a = m.StepsLeft
		c = i
		goto d
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8454322)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 223, g, g)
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
func Fn6467(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn6515(m, l0, x+1)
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
	v = Fn6515(m, l0, u+1)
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
func Fn6587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, n, d, f, o, j, g, p, k, q, c, r, s, l, t, u int32
	var e, v, h int32
	i = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn6662(m, l1, l0, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto b
	}
	if l2 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn6600(m, 45636036)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	c = k
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	switch r - 1 {
	case 0, 4:
		e = c
		goto e
	default:
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 0 {
		e = c
		goto e
	}
	l = 0
	m.StepsLeft = a - 1
	Fn6655(m, d+12, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = u
e:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(e))) = 16
	h = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6430(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	goto b
f:
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if j != 0 {
		c = j
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6600(m, 45636036)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	c = g
	goto d
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, f, k, l, g, n, h, o, p, i, q, r, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == 0 {
		d = e
		goto a
	}
	switch l1 - 79 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if base.B2i32(l1 != 1)&base.B2i32(l1 != 128) == 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	f = j
i:
	if f != 0 {
		goto j
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
j:
	if l0 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	i = p
l:
	m.StepsLeft = a - 1
	q = Fn6341(m, i, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
	goto a
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a
	return o
d:
	h = 0
	if l2 < h {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a
	return 1
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11758(m, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	g = Fn6307(m, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a
	return base.B2i32(g != 0)
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto g
h:
	f = 0
	goto i
b:
	m.StepsLeft = a
	return 0
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a
	return 1
k:
	i = 0
	goto l
}
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, v, w, x, y, z, A, B, k, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, e, g, R, S int32
	var l, h, n, T, f, i, U, V, o, j, p, W, c int32
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	s = Fn6514(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	w = Fn6514(m, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	m.StepsLeft = b - 1
	A = Fn6514(m, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = base.I32_div_s(k+31, int32(32))
	m.StepsLeft = b - 1
	J = Fn6515(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = base.I32_div_s(N+31, int32(32))
	m.StepsLeft = b - 1
	P = Fn6515(m, L, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g < R {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i < U {
		goto f
	}
c:
	c = 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	l = g
	h = S + g<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l + 1
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < T {
		l = n
		h = h + 4
		goto g
	}
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	o = i
	j = V + i<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	p = o + 1
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p < W {
		o = p
		j = j + 4
		goto h
	}
	goto c
	goto c
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn6442(m, B)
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
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6447(m, c)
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
	G = Fn6921(m, e, F, c)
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
	P = Fn6494(m, l1, l1, O, c)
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
	Fn6444(m, s)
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8416723)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 165, t, t)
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
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn11755(m, 40, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8643186)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, g, g)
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
	n = Fn23713(m, l2)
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
	r = Fn6273(m, q, c)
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
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11760(m, r, s, 9059171, 0)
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
	w = Fn11754(m, 1, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8674842)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, g, g)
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
	Fn11760(m, o, p, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	u = Fn6310(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto i
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, c, h, i, j, k, l, n, o, p, q, d int32
	var r, s, t, u int64
	f = l5
	e = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	r = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	i = Fn8453(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if 255 < uint32(f) {
		d = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(base.B2i32(l3 != 0))
	m.StepsLeft = b - 1
	k = Fn8454(m, l0, g+-48, 32)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn8454(m, l0, g+-50, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn8454(m, l0, l4, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = base.B2i32(p != 0)
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	d = 1
	goto a
}
func Fn7412(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn6273(m, L, l0)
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
	Fn8271(m, l0)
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
	s = Fn8852(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = Fn8851(m, s, E)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(f == 0)|base.B2i32(f != u) != 0 {
		j = f
		k = u
		goto e
	}
	g = c + 1
	h = 8406206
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
	G = Fn8851(m, s, 8941433)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if base.B2i32(l == 0)|base.B2i32(l != w) != 0 {
		q = l
		r = w
		goto g
	}
	n = c + 1
	o = 8953828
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
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, n, j, o, p, c, q, r, s, t, e, f, u, v int32
	var w, g, h, x, y, z, i int32
	k = m.G0
	d = k - 32
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	if 9 <= uint32(l1) {
		goto f
	}
	h = l1*24 + 45649320
g:
	x = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return i
e:
	m.StepsLeft = a - 1
	l = Fn7585(m, 910, l0, l2|8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		i = l
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	e = *(*int32)(unsafe.Add(b, _consts[83]))
	f = 0
	if base.B2i32(e == f)|base.B2i32(c < f) != 0 {
		g = f
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	if u <= c {
		g = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	g = w
c:
	h = g
	goto g
f:
	j = *(*int32)(unsafe.Add(b, _consts[83]))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l1
	m.StepsLeft = a - 1
	Fn6280(m, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	c = Fn6270(m, p, d+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	if uint32(c) < 2147483640 {
		goto h
	}
d:
	r = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto b
}
func Fn7592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, g, o, p, q, h, r, s, i, c, d, t, u, v, e int32
	var f, w, x, y, z, j, A, k, B, C int32
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn6276(m, p, 3480)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = h
	if h == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = s
h:
	if i <= 0 {
		goto b
	}
	c = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(c < d) != 0 {
		e = d
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t <= c {
		e = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+c<<2)))
	e = v
c:
	m.StepsLeft = a - 1
	f = Fn6554(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	y = Fn6273(m, x, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6561(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8506509)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786690, g, g)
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
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 0
b:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = C | 128
	m.StepsLeft = a
	return 1
g:
	i = -1
	goto h
j:
	m.StepsLeft = a
	return 0
k:
	j = c + 1
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = A
m:
	if k <= j {
		goto b
	}
	c = j
	goto i
l:
	k = -1
	goto m
}
func Fn7668(m *base.Module, l0 int32) int32 {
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8480474)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 107, o, o)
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
	h = Fn8481(m, g)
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
	x = Fn8242(m, h)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8480474)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 108, l, l)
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
	C = Fn8481(m, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn8232(m, C, h)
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
func Fn7676(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn23525(m, j, V, g+v)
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
	as = Fn7104(m, l0, aE, l1)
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
	aq = Fn7098(m, l0, aD, 0, l1)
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
	e = Fn23576(m, k+-8)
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
	ao = Fn7103(m, l0, b, 23)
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
func Fn7914(m *base.Module, l0 int32) int32 {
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
	c = Fn8723(m, 0, e, r)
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
	x = Fn7913(m, c, w)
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
	j = Fn6581(m, C)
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8915386)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 524292, i, i)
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
	Fn8691(m, c)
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
func Fn8056(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 8761160
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	l = Fn6294(m, I)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	t = Fn6294(m, J)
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
		r = 45663648
		goto d
	}
	h = f
	n = 8761437
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	o = Fn6294(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	w = Fn6294(m, N)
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
		r = 45663656
		goto d
	}
	i = f
	p = 8743282
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	q = Fn6294(m, P)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	z = Fn6294(m, Q)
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
	r = 45663664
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
	G = Fn6743(m, l0, d+12)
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
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, o, d, g, h, p, i, q, r, s, t int32
	var u, j, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != o {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != q {
		goto b
	}
e:
	m.StepsLeft = a - 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8557383)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8557383)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 101, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != p {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(i == 0)|base.B2i32(i == d) != 0 {
		goto e
	}
	goto b
f:
	h = g
	goto g
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, o, d, g, h, p, i, q, r, s, t int32
	var u, j, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != o {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != q {
		goto b
	}
e:
	m.StepsLeft = a - 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8618715)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, f, f)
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
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8618715)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 101, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != p {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(i == 0)|base.B2i32(i == d) != 0 {
		goto e
	}
	goto b
f:
	h = g
	goto g
}
func Fn8098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, n, e, o, p, f, q, r, g, s int32
	var t int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 60, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	j = *(*int32)(unsafe.Add(b, _consts[85]))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	k = Fn6286(m, 8, c, c+40)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	f = 524303
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8437839)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn8129(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	d = Fn6307(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	if d == 0 {
		goto h
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if e == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto j
	}
	f = 786693
	goto g
i:
	m.StepsLeft = a
	return c
j:
	m.StepsLeft = a
	return c
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn23706(m, 8797163, s)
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
	A = Fn6732(m, f, c+8)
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
	Fn6509(m, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6511(m, J)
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
	y = Fn23706(m, 8417031, l)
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
	C = Fn6732(m, e, c+12)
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
	F = Fn7319(m, l0, E, w)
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
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, k, l, c, n, o, p, q, r, s, d int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn8170(m, l0, l1)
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
	c = Fn8169(m, l0, l1, l2)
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
	k = Fn6580(m, f, 50, j, 0)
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
	r = Fn6575(m, q, 0)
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
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8170(m, l0, l1)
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
	e = Fn8169(m, l0, l1, l2)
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
	p = Fn6576(m, o)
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
	k = Fn6573(m, j)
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
func Fn8189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn6751(m, w, c+12)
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
	g = Fn6294(m, C)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	n = Fn6294(m, D)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, r, 8412994)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524550, s, s)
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
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn8252(m, i)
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
	w = Fn7248(m, i)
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
	y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[86])))
	if y == g {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[87])))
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
	G = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = G
	m.StepsLeft = a - 1
	H = Fn8169(m, l0, l1, l2)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8694169)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 224, r, r)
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
	l = Fn8251(m, i)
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
		n = 45642720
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
	n = 45643084
	goto f
B:
	c = 45643056
	goto a
A:
	c = 45643028
	goto a
z:
	c = 45643000
	goto a
y:
	c = 45642972
	goto a
x:
	c = 45642944
	goto a
w:
	c = 45642916
	goto a
v:
	c = 45642888
	goto a
u:
	c = 45642860
	goto a
s:
	c = 45642832
	goto a
r:
	c = 45642804
	goto a
q:
	c = 45642776
	goto a
p:
	c = 45642748
	goto a
D:
	j = 0
	goto E
h:
	e = 0
	goto d
k:
	B = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[88])))
	e = B
	goto d
j:
	A = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[89])))
	e = A
	goto d
l:
	m.StepsLeft = a
	return 1
}
func Fn8259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, f, b, d, u, n, g, v, o, w, x, e, h, i, p int32
	var q, j, y, k, r int32
	var s, z, A int64
	l = 0
	t = m.G0
	f = 80
	b = t - f
	m.G0 = b
	d = b + 32
	if base.B2i32(l1 == l)|f == l {
		goto b
	}
	n = f
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8555779
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	m.StepsLeft = c - 1
	o = Fn8260(m, l0, d)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if o == 0 {
		k = 0
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = base.B2i32(x != -1)
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(e == i) == i {
		goto g
	}
h:
	p = 0
	if h == 80 {
		goto i
	}
	q = p
j:
	if q != 0 {
		r = p
		goto k
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(e == j) != 0 {
		k = base.B2i32(e != j)
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(y)
	k = 1
a:
	r = k & o
k:
	m.G0 = b + 80
	m.StepsLeft = c
	return r
b:
	m.StepsLeft = c - 1
	u = Fn23713(m, l1)
	a = m.M
	c = m.StepsLeft
	n = u
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	e = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	goto h
i:
	q = e
	goto j
}
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn7247(m, l)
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
	G = Fn7866(m, l4, l3, l1, e, g)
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
	p = Fn6508(m, o)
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
	r = Fn7247(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(r)+20))
	m.StepsLeft = a - 1
	u = Fn6508(m, t)
	b = m.M
	a = m.StepsLeft
	v = base.I32_div_s(u+7, int32(8))
	m.StepsLeft = a - 1
	f = Fn11754(m, v, 9059171, 0)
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
	B = Fn8658(m, 0, j, h, l3, l4, x, y, z, A)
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
	E = Fn7866(m, h, D, l1, e, 3)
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
func Fn8315(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8624764)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, g, g)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473291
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
	s = Fn8432(m, l0, d)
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
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, e, n, f, o, p, q, c, g, r, s, t, u, v int32
	var h, w, i, x, y, j, z int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if k != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659573)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 140, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	e = Fn7248(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if f == 0 {
		goto e
	}
	c = f
f:
	if l1 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	h = Fn8099(m, l1, u, v, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h <= 0 {
		i = 0
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
i:
	i = 1
h:
	m.StepsLeft = a
	return i
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if d != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	p = Fn7248(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto f
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	r = Fn8077(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = base.I32_div_s(r+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = t
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn8368(m *base.Module, l0 int32) int32 {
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
	y = Fn8367(m, v, l0+9, w, x)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, f, 8667236)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 166, g, g)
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
	Fn7368(m, l0+9, t)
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
	o = Fn7338(m, k, l0+9, l, n)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8667236)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 166, e, e)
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
	Fn7340(m, l0+9, i)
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
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659282)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 140, d, d)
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
	e = Fn8247(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	f = Fn8247(m, p)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659282)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 123, h, h)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659282)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 133, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8514(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn6848(m, l0, h+C, 4097, D, t)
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
func Fn8576(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6651(m, 8968282)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 8417163
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = k
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = k
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	p = Fn6754(m, n, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	f = Fn8580(m, l0)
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
	d = Fn6432(m, 4)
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
	u = Fn6589(m, d, g, f)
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
	Fn6666(m, l1, 4, d)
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
	Fn6430(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	goto j
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn7871(m, l0, l2)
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
	l = Fn7871(m, l0, l2)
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
func Fn8719(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8473392)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, g, g)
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
	o = Fn8428(m, l0, 8891480)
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
	q = Fn8428(m, l0, 8832428)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473559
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
	t = Fn8432(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto b
}
func Fn8735(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn6662(m, g, 45674692, c+8)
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
	h = Fn8726(m, o, c+12)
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
	Fn6430(m, A)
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
	s = Fn6571(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn7427(m, l0, s, d, u, v, h)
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
	Fn11758(m, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn9016(m, l0+624, j, l4, l1, l5, int32(uint32(h)>>(uint(l)%32))&l)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8545799)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 148, i, i)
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
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	v = Fn9162(m, l0, l5)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449085)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 109, d, d)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449085)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, b, p, h, i, j, k, l, n, g, q, o int32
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
			p = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			h = 1
			m.StepsLeft = a - 1
			Fn9316(m, e, d, 8, b, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			c = m.M
			a = m.StepsLeft
			i = d + b
			j = e + b
			k = f - b
			if f < b {
				d = i
				e = j
				f = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		g = k
	} else {
		l = l1
		n = l2
		g = l3
	}
	if g != 0 {
		q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		o = 1
		m.StepsLeft = a - 1
		Fn9316(m, n, l, 8, g, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn9393(m *base.Module, l0 int32) int32 {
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
	q = Fn9379(m, g, f, f, c, 16, f)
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
	o = Fn9377(m, g, e, e, c, 16, e)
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
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn9494(m, l0, k, 128)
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
			Fn9494(m, l0, g, n)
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
func Fn9548(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn9547(m, l1, c, 1)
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
	Fn9547(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	m.StepsLeft = b - 1
	Fn6420(m, c, 64)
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
func Fn9584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, y, j, z, k, f, l, A, n, o, p, q, B, C, r int32
	var D, s, E, F, t, G, u, g, v, H, w, x, c, I, J, K int32
	var L, h, N, O, P, Q, R, d int32
	e = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = y
g:
	if l1 == 0 {
		d = e
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		d = e
		goto b
	}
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
	A = Fn23706(m, 8546183, l)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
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
	p = 0
j:
	if p == 0 {
		goto d
	}
	q = l0 + 8
	m.StepsLeft = a - 1
	B = Fn8893(m, q, l1, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)+16))
	s = D & 983047
m:
	if s == 2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8490663)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 125, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	j = 0
	goto g
b:
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto e
	}
	g = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn23706(m, 8405940, v)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto o
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto n
	}
e:
	c = 0
p:
	if c == 0 {
		d = e
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if I != 5 {
		goto q
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = l0 + 8
	N = *(*int32)(unsafe.Add(b, uint32(h)))
	O = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	P = Fn9579(m, J, K, L, N, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8891(m, h)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = P
	goto b
i:
	p = f
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
l:
	s = 0
	goto m
o:
	c = g
	goto p
q:
	m.StepsLeft = a
	return 0
}
func Fn9630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b int64
	var e, f, g, c int32
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l2 != 0 {
		e = l2
	} else {
		e = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	if l3 != 0 {
		f = l3
	} else {
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b ^ 8387220255154660723
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		c = g
	} else {
		c = 16
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ 8317987319222330741
	if c == 16 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146499
	} else {
	}
	return 1
}
func Fn9650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8894(m, l0+8)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11758(m, f, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11758(m, h, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11758(m, j, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn11760(m, l, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11760(m, p, q, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn11760(m, s, t, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9718(m *base.Module, l0 int32) {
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
	Fn7028(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11760(m, h, i, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11760(m, k, l, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11760(m, o, p, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11760(m, r, s, 9059171, 0)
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
	Fn11758(m, l0, 9059171, 0)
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
func Fn9768(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[90]))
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
	g = *(*int32)(unsafe.Add(b, _consts[91]))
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8440460)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 182, p, p)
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
func Fn9855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c = Fn6758(m, l3, 1, l2, l2)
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
	g = Fn6765(m, c)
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
	t = Fn6764(m, c, l5, l6)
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
	Fn6759(m, c)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8668447)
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
	Fn11752(m, 57, d, e, e)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8668447)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524324, f, f)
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
	Fn6759(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn10114(m, j, l1, l2)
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
	k = Fn8109(m, l0, 8680951, 8606307)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8110(m, l0, 8775668)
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
	C = Fn8110(m, l0, 8775630)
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
	f = 8606307
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	g = Fn6294(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn6294(m, G)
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
	h = 8746793
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6294(m, J)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6294(m, K)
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
func Fn10156(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn11754(m, d, 9059171, 0)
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
	Fn11760(m, e, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8791776)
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
	Fn11752(m, 57, 158, 8775856, j)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn10112(m, l1)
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
	Fn11760(m, U, d, 9059171, U)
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
	Fn11760(m, e, d, 9059171, 0)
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
func Fn10176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn11755(m, 16, 9059171, 0)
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
	s = Fn23706(m, 8505588, i)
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
	Fn11758(m, l, 9059171, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	o = Fn6307(m, v)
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
	Fn11758(m, p, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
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
func Fn10288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, n, d, o, p, q, j, r, e, s, t, u, v int32
	var k, w, x, y, l, z, A, f int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(b, uint32(g)+48))
	m.StepsLeft = a - 1
	d = Fn6440(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = 0
	if base.B2i32(h == e)|base.B2i32(i == e) == e {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8492098)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 203, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6444(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8492098)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524291, j, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6444(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = l + 1
	if base.B2i32(0 < l) == 0 {
		f = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8129(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	f = 1
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn8078(m, h, i, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn10397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	y = Fn10400(m, l0, l1, l2, l3, l4)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8401301)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 239, e, e)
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
	o = Fn10398(m, l0, l1, l2)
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
	u = Fn8454(m, f, l3, l4)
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
	w = Fn10399(m, l0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669834)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 240, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, e, q, r, s, i, f, j, t, k, l, g, n, u int32
	var v, w, x, h int32
	var o, y, z int64
	p = m.G0
	c = p - 80
	m.G0 = c
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8677628
	e = c + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r == 0 {
		h = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 32768 {
		goto b
	}
	if base.B2i32(d == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	f = d
	j = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn23706(m, 8677628, j)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto f
	}
	k = f + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		f = k
		j = l
		goto e
	}
c:
	g = 0
g:
	if g == 0 {
		goto b
	}
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn11758(m, u, 9059171, n)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	m.StepsLeft = b - 1
	w = Fn6737(m, g, l0+156, 0, l0+160)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == 0 {
		h = n
		goto a
	}
b:
	h = 1
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
f:
	g = f
	goto g
d:
	m.StepsLeft = b
	return 0
}
func Fn10542(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn23706(m, 8745324, o)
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
	K = Fn23706(m, 8655655, u)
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
	N = Fn6725(m, f, L)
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
	I = Fn6740(m, d, s, r)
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
	P = Fn23706(m, 8428640, y)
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
	S = Fn6738(m, h, C)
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
	U = Fn23706(m, 8681582, E)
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
	Q = Fn8591(m, B)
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
	W = Fn6725(m, j, V)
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn7425(m, d+12, l1, 1)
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
	s = Fn8252(m, c)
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
	e = Fn8247(m, c)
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
	Fn8243(m, c)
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
	Fn8243(m, c)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8437866)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 142, j, j)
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
func Fn11315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[92])))
		a8 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
		a9 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		ba = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		bb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bc = *(*int32)(unsafe.Add(a, uint32(s)))
		e = 14
		bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[93])))
		f = 255
		g = 2
		be = *(*int32)(unsafe.Add(a, uint32(t&f<<(uint(g)%32))+uint32(_consts[94])))
		h = 22
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[95])))
		av = bc ^ (bd + (be ^ a7 - bf))
		bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		u = base.I32_rotl(av^bg, bh)
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[93])))
		bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bl = *(*int32)(unsafe.Add(a, uint32(u&f<<(uint(g)%32))+uint32(_consts[94])))
		aw = au ^ (bi ^ (bj + (bk - bl)))
		bm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		v = base.I32_rotl(bb-aw, bm)
		bn = *(*int32)(unsafe.Add(a, uint32(v&f<<(uint(g)%32))+uint32(_consts[94])))
		bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[93])))
		ax = bn + bo ^ bp - bq ^ av
		br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		w = base.I32_rotl(ax+br, bs)
		bt = *(*int32)(unsafe.Add(a, uint32(w&f<<(uint(g)%32))+uint32(_consts[94])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[93])))
		ay = bt ^ bu - bv + bw ^ aw
		bx = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		by = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		x = base.I32_rotl(ay^bx, by)
		bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[93])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bC = *(*int32)(unsafe.Add(a, uint32(x&f<<(uint(g)%32))+uint32(_consts[94])))
		az = bz ^ (bA + (bB - bC)) ^ ax
		bD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		y = base.I32_rotl(ba-az, bD)
		bE = *(*int32)(unsafe.Add(a, uint32(y&f<<(uint(g)%32))+uint32(_consts[94])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[93])))
		aA = bE + bF ^ bG - bH ^ ay
		bI = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		bJ = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		z = base.I32_rotl(aA+bI, bJ)
		bK = *(*int32)(unsafe.Add(a, uint32(z&f<<(uint(g)%32))+uint32(_consts[94])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[93])))
		aB = bK ^ bL - bM + bN ^ az
		bO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		bP = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		A = base.I32_rotl(aB^bO, bP)
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[93])))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bT = *(*int32)(unsafe.Add(a, uint32(A&f<<(uint(g)%32))+uint32(_consts[94])))
		aC = bQ ^ (bR + (bS - bT)) ^ aA
		bU = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		B = base.I32_rotl(a9-aC, bU)
		bV = *(*int32)(unsafe.Add(a, uint32(B&f<<(uint(g)%32))+uint32(_consts[94])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[92])))
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[95])))
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[93])))
		aD = bV + bW ^ bX - bY ^ aB
		bZ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		b0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		C = base.I32_rotl(aD+bZ, b0)
		b1 = *(*int32)(unsafe.Add(a, uint32(C&f<<(uint(g)%32))+uint32(_consts[94])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[92])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[95])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[93])))
		aE = b1 ^ b2 - b3 + b4 ^ aC
		b5 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		b6 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		D = base.I32_rotl(aE^b5, b6)
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[93])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[95])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[92])))
		ca = *(*int32)(unsafe.Add(a, uint32(D&f<<(uint(g)%32))+uint32(_consts[94])))
		am = b7 ^ (b8 + (b9 - ca)) ^ aD
		cb = *(*int32)(unsafe.Add(a, uint32(l2)+92))
		E = base.I32_rotl(a8-am, cb)
		cc = *(*int32)(unsafe.Add(a, uint32(E&f<<(uint(g)%32))+uint32(_consts[94])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[92])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&b)+uint32(_consts[95])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[93])))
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
			cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(G)%32))&i)+uint32(_consts[92])))
			ck = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			H = 14
			cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(H)%32))&i)+uint32(_consts[93])))
			I = 255
			J = 2
			cm = *(*int32)(unsafe.Add(a, uint32(F&I<<(uint(J)%32))+uint32(_consts[94])))
			K = 22
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(K)%32))&i)+uint32(_consts[95])))
			aF = cl + (cm ^ cj - cn) ^ am
			co = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cp = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			L = base.I32_rotl(aF^co, cp)
			cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(H)%32))&i)+uint32(_consts[93])))
			cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&i)+uint32(_consts[95])))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(G)%32))&i)+uint32(_consts[92])))
			ct = *(*int32)(unsafe.Add(a, uint32(L&I<<(uint(J)%32))+uint32(_consts[94])))
			aG = an ^ (cq ^ (cr + (cs - ct)))
			cu = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			N = base.I32_rotl(ck-aG, cu)
			cv = *(*int32)(unsafe.Add(a, uint32(N&I<<(uint(J)%32))+uint32(_consts[94])))
			cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(G)%32))&i)+uint32(_consts[92])))
			cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(K)%32))&i)+uint32(_consts[95])))
			cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(H)%32))&i)+uint32(_consts[93])))
			aH = cv + cw ^ cx - cy ^ aF
			cz = *(*int32)(unsafe.Add(a, uint32(l2)+120))
			cA = *(*int32)(unsafe.Add(a, uint32(l2)+124))
			O = base.I32_rotl(aH+cz, cA)
			cB = *(*int32)(unsafe.Add(a, uint32(O&I<<(uint(J)%32))+uint32(_consts[94])))
			cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(G)%32))&i)+uint32(_consts[92])))
			cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&i)+uint32(_consts[95])))
			cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(H)%32))&i)+uint32(_consts[93])))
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
			cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&j)+uint32(_consts[92])))
			cJ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			S = 14
			cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&j)+uint32(_consts[93])))
			T = 255
			U = 2
			cL = *(*int32)(unsafe.Add(a, uint32(Q&T<<(uint(U)%32))+uint32(_consts[94])))
			V = 22
			cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(V)%32))&j)+uint32(_consts[95])))
			aL = cK + (cL ^ cI - cM) ^ aK
			cN = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			W = base.I32_rotl(cJ-aL, cN)
			cO = *(*int32)(unsafe.Add(a, uint32(W&T<<(uint(U)%32))+uint32(_consts[94])))
			cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&j)+uint32(_consts[92])))
			cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&j)+uint32(_consts[95])))
			cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&j)+uint32(_consts[93])))
			aM = ao ^ (cO + cP ^ cQ - cR)
			cS = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cT = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			X = base.I32_rotl(aM^cS, cT)
			cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&j)+uint32(_consts[93])))
			cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(V)%32))&j)+uint32(_consts[95])))
			cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&j)+uint32(_consts[92])))
			cX = *(*int32)(unsafe.Add(a, uint32(X&T<<(uint(U)%32))+uint32(_consts[94])))
			aN = cU ^ (cV + (cW - cX)) ^ aL
			cY = *(*int32)(unsafe.Add(a, uint32(l2)+96))
			cZ = *(*int32)(unsafe.Add(a, uint32(l2)+100))
			Y = base.I32_rotl(aN+cY, cZ)
			c0 = *(*int32)(unsafe.Add(a, uint32(Y&T<<(uint(U)%32))+uint32(_consts[94])))
			c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(R)%32))&j)+uint32(_consts[92])))
			c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&j)+uint32(_consts[95])))
			c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(S)%32))&j)+uint32(_consts[93])))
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
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(k)%32))&c)+uint32(_consts[92])))
		l = 255
		n = 2
		dc = *(*int32)(unsafe.Add(a, uint32(Z&l<<(uint(n)%32))+uint32(_consts[94])))
		o = 22
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(o)%32))&c)+uint32(_consts[95])))
		p = 14
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aP = aO ^ (db + dc ^ dd - de)
		df = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		dg = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		aa = base.I32_rotl(aP^df, dg)
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(p)%32))&c)+uint32(_consts[93])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dk = *(*int32)(unsafe.Add(a, uint32(aa&l<<(uint(n)%32))+uint32(_consts[94])))
		aQ = ap ^ (dh ^ (di + (dj - dk)))
		dl = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		dm = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		ab = base.I32_rotl(aQ+dl, dm)
		dn = *(*int32)(unsafe.Add(a, uint32(ab&l<<(uint(n)%32))+uint32(_consts[94])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aR = dn ^ do - dp + dq ^ aP
		dr = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		ac = base.I32_rotl(c8-aR, dr)
		ds = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[94])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(k)%32))&c)+uint32(_consts[92])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aS = ds + dt ^ du - dv ^ aQ
		dw = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		dx = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		ad = base.I32_rotl(aS^dw, dx)
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&c)+uint32(_consts[93])))
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dB = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[94])))
		aT = dy ^ (dz + (dA - dB)) ^ aR
		dC = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		dD = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		ae = base.I32_rotl(aT+dC, dD)
		dE = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[94])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aU = dE ^ dF - dG + dH ^ aS
		dI = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		af = base.I32_rotl(c7-aU, dI)
		dJ = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[94])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aV = dJ + dK ^ dL - dM ^ aT
		dN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		dO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		ag = base.I32_rotl(aV^dN, dO)
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&c)+uint32(_consts[93])))
		dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dS = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[94])))
		aW = dP ^ (dQ + (dR - dS)) ^ aU
		dT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		dU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		ah = base.I32_rotl(aW+dT, dU)
		dV = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[94])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&c)+uint32(_consts[92])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&c)+uint32(_consts[95])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aX = dV ^ dW - dX + dY ^ aV
		dZ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		ai = base.I32_rotl(c6-aX, dZ)
		d0 = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[94])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&c)+uint32(_consts[92])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&c)+uint32(_consts[95])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&c)+uint32(_consts[93])))
		aY = d0 + d1 ^ d2 - d3 ^ aW
		d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		d5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		aj = base.I32_rotl(aY^d4, d5)
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&c)+uint32(_consts[93])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&c)+uint32(_consts[95])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&c)+uint32(_consts[92])))
		d9 = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[94])))
		aZ = d6 ^ (d7 + (d8 - d9)) ^ aX
		*(*int32)(unsafe.Add(a, uint32(P)+4)) = aZ
		ak = base.I32_rotl(aZ+c5, c4)
		ea = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[94])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&c)+uint32(_consts[92])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&c)+uint32(_consts[95])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&c)+uint32(_consts[93])))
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
func Fn11337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	v = Fn8911(m, l0, l5)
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
	i = Fn8927(m, l0, l3, l4)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448896)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, l, g, n, h, o, i, d, p, j, q, r, s, t, k int32
	var u, v, w, x, y, z, e int32
	f = 0
	m.StepsLeft = a - 1
	c = Fn11755(m, 8, 9059171, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6307(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn6307(m, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	j = i
e:
	m.StepsLeft = a - 1
	q = Fn6273(m, j, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 < q {
		e = 1
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8777882)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11758(m, v, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, x, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	d = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d == 0 {
		goto f
	}
	j = d
	goto e
}
func Fn11566(m *base.Module, l0 int32) int32 {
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
	if l0 == 46106596 {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn11769(m, 46106764, 7405)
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
	z = *(*int32)(unsafe.Add(b, _consts[96]))
	if z == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[97]))
	if uint32(n) <= 255 {
		goto f
	}
	o = 0
g:
	d = o
b:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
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
	r = 8419642
m:
	m.StepsLeft = a
	return r
d:
	m.StepsLeft = a - 1
	s = Fn11769(m, 46106764, 7405)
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
	u = *(*int32)(unsafe.Add(b, _consts[96]))
	if u == 0 {
		e = c
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[97]))
	if uint32(f) <= 255 {
		goto n
	}
	g = 0
o:
	e = g
c:
	h = 8419707
	i = 8419670
	w = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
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
	if e == 46106596 {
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
	v = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[98])))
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
	return 8419707
f:
	A = *(*int32)(unsafe.Add(b, uint32(n<<3)+uint32(_consts[98])))
	o = A
	goto g
h:
	p = 46106596
	goto i
j:
	q = d
	goto k
l:
	r = 8419670
	goto m
}
func Fn11573(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn11769(m, 46106780, 7408)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[100]))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[101]))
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
	Fn11758(m, c, 9059171, 0)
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
func Fn11581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = Fn8586(m, l0)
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
	Fn8587(m, l0, aM)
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
	Fn9288(m, c, aG, Z)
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
	aO = Fn8586(m, l0)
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
	Fn8587(m, l0, aW)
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
	Fn9288(m, d, aQ, az)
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
func Fn11605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = Fn8586(m, l0)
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
	Fn8587(m, l0, a4)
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
	Fn11354(m, c, aT)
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
	a6 = Fn8586(m, l0)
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
	Fn8587(m, l0, bj)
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
	Fn11354(m, d, a8)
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
func Fn11610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11378(m, f, e, 1073741824, r, l0+32, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8587(m, l0, t)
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
	v = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	x = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11378(m, n, l, h, x, l0+32, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8587(m, l0, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = Fn8586(m, l0)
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
	Fn8587(m, l0, a2)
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
	Fn11333(m, c, aQ)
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
	a4 = Fn8586(m, l0)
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
	Fn8587(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn11333(m, d, a6)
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
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = Fn8586(m, l0)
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
	Fn8587(m, l0, a2)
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
	Fn11312(m, c, aQ)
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
	a4 = Fn8586(m, l0)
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
	Fn8587(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn11312(m, d, a6)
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
func Fn11732(m *base.Module) int32 {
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
	j = Fn11769(m, 46106940, 7577)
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
	l = *(*int32)(unsafe.Add(b, _consts[102]))
	if l == 0 {
		c = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[103]))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 1 {
		goto d
	}
e:
	e = 1
	u = *(*int32)(unsafe.Add(b, _consts[103]))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v == e) == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[104]))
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
	p = *(*int32)(unsafe.Add(b, _consts[105]))
	if p != 0 {
		goto g
	}
h:
	goto e
g:
	d = 45845616
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	r = Fn6249(m, q, d)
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
	f = 45845968
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	y = Fn6249(m, x, f)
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
func Fn11746(m *base.Module, l0 int32) int32 {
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
	k = Fn11769(m, 46106940, 7577)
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
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if n == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 1 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 & 8388607
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	h = Fn6251(m, u, c+8)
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
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	g = Fn6251(m, q, c+8)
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
func Fn11874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, t, n, k, o, l, p, q, r, d, s, u, g, e, v int32
	var w, x, y, h, i, j, z, A, B int32
	c = 0
	if l1 != 0 {
		goto d
	}
	d = c
e:
	if l2 == 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn6307(m, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto c
	}
	h = 0
	i = d
	j = c
b:
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	f = Fn6307(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		h = c
		i = c
		j = c
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if n != 0 {
		goto g
	}
h:
	d = f
	goto e
a:
	m.StepsLeft = a
	return
g:
	k = f
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_extend8_s(o)
	if uint32(l-65) < 26 {
		goto j
	}
	p = l
k:
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(p)
	q = k + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if r != 0 {
		k = q
		o = r
		goto i
	}
	goto h
j:
	p = l ^ 32
	goto k
c:
	m.StepsLeft = a - 1
	e = Fn11754(m, 8, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	x = Fn6273(m, w, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	h = e
	i = d
	j = g
	goto b
l:
	h = 0
	i = d
	j = g
	goto b
}
func Fn11953(m *base.Module, l0 int32) int32 {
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
	l = Fn6581(m, k)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8766790)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 108, e, e)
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
	r = Fn6571(m, 21)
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
	Fn6561(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6571(m, 22)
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
	c = Fn6600(m, 45858824)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449610)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524301, d, d)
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
func Fn12022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, g, l, n, o, e, p, f, c, d, q, h, r int32
	_ = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if g == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+716))
	if e == 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
	f = 8979504
f:
	m.StepsLeft = b - 1
	c = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(r)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	n = Fn524(m, l, 8744322, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = p
	goto f
g:
	base.MemoryCopy(m, h, f, c)
	goto h
}
func Fn12158(m *base.Module, l0 int32, l1 int32) {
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
	g = 11092069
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
	q = Fn23713(m, e)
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
	i = 11085008
	goto f
b:
	f = d - l0
	goto c
d:
	g = 11089552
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
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn23725(m, i+j+3)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = e
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9017627
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	n = Fn23681(m, e, k+l+3, 8511926, c)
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
	Fn23726(m, f)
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
func Fn12270(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e != 15 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn5005(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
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
	d = Fn5005(m)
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
func Fn12273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, p, q, e, r, f, g, s, h, i, d, t int32
	var u, v, w, x, j int32
	_ = w
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(k)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 23
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8796306, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if q != 0 {
		goto d
	}
	e = 8
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = *(*int32)(unsafe.Add(a, _consts[111]))
	if f == 0 {
		goto f
	}
	h = f
g:
	i = 0
	m.StepsLeft = b - 1
	d = Fn12253(m, i, r, 8797458, e, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	j = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto c
d:
	e = 9
	goto e
f:
	m.StepsLeft = b - 1
	g = Fn3214(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = g
	h = g
	goto g
h:
	m.StepsLeft = b - 1
	u = Fn3195(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn3171(m, d, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	j = 4
	goto i
}
func Fn12304(m *base.Module, l0 int32) {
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
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8430133
	m.StepsLeft = a - 1
	Fn1417(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8961384
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8542257
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8668908
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8539617
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8935463
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8589997
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8935463
	*(*int32)(unsafe.Add(b, uint32(c))) = 8590014
	m.StepsLeft = a - 1
	Fn1417(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1470(m, l0)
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
func Fn12343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
				Fn12333(m, c, d)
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
		Fn12333(m, c, d)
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
func Fn12557(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5339(m, l0, h)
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
	k = Fn5308(m, l0, 2, 9007116)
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
	x = Fn5308(m, l0, 1, 9009239)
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
	q = Fn5308(m, l0, 1, 8997743)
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
	t = Fn12555(m, l0, s, 1)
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
	v = Fn5308(m, l0, 1, 8912267)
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
	o = Fn12555(m, l0, g, 1)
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
func Fn12840(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, o, p, b, g, h, i, q, r, s, t, j, u, v, w int32
	var x, y, k, z, l, n, d int32
	_ = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if f != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	i = h + g
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, b, h, i)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if uint32(r) < uint32(i) {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if j != 0 {
		d = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, u, int32(0), int32(48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, b, w, x)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k|l != 0 {
		d = l
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	d = n
b:
	m.StepsLeft = c
	return d
c:
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
}
func Fn12927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn12962(m, l0)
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
	g = Fn12928(m, l0, d)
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
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 8326
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	w = Fn12928(m, l0, e)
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
func Fn13050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, f, o, p, q, g, r, s, h, t int32
	var u, v, w, i int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8524199, c+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn13045(m, e, g, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	v = Fn13051(m, g, h, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	i = 3
	goto f
}
func Fn13132(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 46116336
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = p
h:
	m.StepsLeft = b - 1
	q = Fn13129(m, l1, l2, j)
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
	e = Fn13118(m, g, c, l1, l2)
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
	y = Fn13119(m, w, c, e, 0, x)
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
	Fn13125(m, e)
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
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	j = n
	goto h
f:
	i = 46116384
	goto g
a:
	m.StepsLeft = b
	return
i:
	g = 0
	goto d
j:
	m.StepsLeft = b - 1
	Fn13556(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	C = Fn13123(m, B, e, c, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, d, k, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, g, h, y, z, A, i int32
	_, _, _, _, _ = n, r, u, w, z
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn5339(m, f, 8911603)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	z = Fn5339(m, g, 9009155)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = 1
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
c:
	e = l0
	goto d
e:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn13134(m, l1, d, 115, d, 9023095, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		i = d
		goto i
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	n = Fn5339(m, f, 8912511)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	r = Fn5339(m, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn5339(m, t, 8911936)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn5340(m, g, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, o, c, p, h, q, i, r, s, j, k, d, e, t, l int32
	var n int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	c = o
a:
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if q != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn13148(m, c, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&64 != 0 {
		goto e
	}
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
c:
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn23713(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(n)
	m.StepsLeft = b
	return n
e:
	j = 6
	goto f
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn13400(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8918767
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8555381, c)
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
	h = Fn2634(m, 10627984, p, g)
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
	f = Fn13564(m)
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
	Fn12458(m, 11, 1)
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
	Fn698(m, 1, 8648688, 0)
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
	u = Fn5074(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = u
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	i = Fn13536(m, l1, w, f, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 11275116
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn12448(m)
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
func Fn13426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13498(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, d, j, c, k, l, n, o, p, q, r, s, i, t int32
	var g, u, v, w, x, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	d = Fn13486(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 11277096
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto f
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = h
	goto e
f:
	m.StepsLeft = b - 1
	i = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	g = 0
	m.StepsLeft = b - 1
	Fn4555(m, i, g, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4622(m, v, w, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn13531(m, e, c+28)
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
	Fn4521(m, f, 8453366, c)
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
	Fn12513(m, r, s, 0, l3)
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
	Fn4525(m, 8789797, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn13677(m *base.Module, l0 int32, l1 int32) int32 {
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
	bm = Fn13676(m, l0, bl)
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
func Fn13724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var g, h, a, i, b, j, k, l, n, o, c, p, d, q, r, s int32
	var t, u, v, e, w, x, f, y, z, A, B int32
	g = 31
	h = l2 >> (uint(g) % 32)
	a = l2 ^ h - h
	i = l3 >> (uint(g) % 32)
	b = l3 ^ i - i
	if uint32(a) < uint32(b) {
		j = a
	} else {
		j = b
	}
	k = 3
	if uint32(b) < uint32(a) {
		l = a
	} else {
		l = b
	}
	n = 31
	o = l0 >> (uint(n) % 32)
	c = l0 ^ o - o
	p = l1 >> (uint(n) % 32)
	d = l1 ^ p - p
	if uint32(c) < uint32(d) {
		q = c
	} else {
		q = d
	}
	r = 3
	if uint32(d) < uint32(c) {
		s = c
	} else {
		s = d
	}
	t = l0 + l2
	u = 31
	v = t >> (uint(u) % 32)
	e = t ^ v - v
	w = l1 + l3
	x = w >> (uint(u) % 32)
	f = w ^ x - x
	if uint32(e) < uint32(f) {
		y = e
	} else {
		y = f
	}
	z = 3
	if uint32(f) < uint32(e) {
		A = e
	} else {
		A = f
	}
	B = int32(uint32(y*z)>>(uint(z)%32)) + A
	return base.B2i32(int32(uint32(j*k)>>(uint(k)%32))+l+(int32(uint32(q*r)>>(uint(r)%32))+s)-B < int32(uint32(B)>>4))
}
func Fn13796(m *base.Module, l0 int32) {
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
	Fn13706(m, n, l0+820)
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
	Fn13624(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+840)) = 0
	m.StepsLeft = b - 1
	Fn13706(m, f, l0+824)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	m.StepsLeft = b - 1
	Fn13624(m, h, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = 0
	m.StepsLeft = b - 1
	Fn13706(m, d, l0+740)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13706(m, d, l0+748)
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
	Fn13797(m, l0)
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
func Fn13870(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn13680(m, n, 4, o, p, d, c+12)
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
func Fn13871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, f, g, h, q, r, s int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if j != 3 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if d == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	e = Fn13680(m, l, 4, n, o, d, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = r
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	base.MemoryCopy(m, e, q, h)
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(t+l1<<2))) = l2
	goto f
}
func Fn13911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, S, f, u, T, v, w, U, V, W, x, b, X, n, d int32
	var y, z, Y, e, Z, aa, A, B, g, ab, C, D, o, p, E, q int32
	var h, F, ac, G, r, ad, ae, H int32
	var i, I, J, K, af, L, N, ag, s, ah, O, j, k, l, ai, P int64
	var aj, Q, ak, R int64
	_ = ab
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(c)+132))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u != 0 {
		goto b
	}
	v = t
c:
	w = (v + 32) >> 6
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch U {
	case 0:
		goto d
	case 1:
		goto e
	default:
		H = 7
	}
f:
	return H
b:
	T = base.I32_div_s(t*u+36, int32(72))
	v = T
	goto c
a:
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = X + x
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = 32
	z = 6
	Y = int32(uint32(d+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Y)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(uint32(e+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
	ac = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac << 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
h:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+80)))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G << (uint(r) % 32)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+102)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad << (uint(r) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+96)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (G - ae) << (uint(r) % 32)
	H = x
	goto f
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+96)))
	if w == W {
		goto a
	}
	return 23
d:
	V = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if w == (V+32)>>6 {
		goto a
	}
	return 23
g:
	i = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if i == 0 {
		goto i
	}
	g = 0
	I = int64(uint64(i) >> 1)
	J = base.I64_extend_i32_s(d)
	ab = base.B2i32(d < g)
	if d < g {
		goto j
	}
	K = J
k:
	af = base.I64_div_u_s(I|K<<16, i)
	C = base.I32_wrap_i64(af)
	if d < g {
		goto l
	}
	D = C
m:
	L = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	N = L
o:
	ag = base.I64_div_u_s(I|N<<16, i)
	o = D
	p = base.I32_wrap_i64(ag)
	E = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if E != 0 {
		goto q
	}
	q = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	s = base.I64_extend_i32_s(q)
	ah = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	O = s * ah
	j = 63
	k = 32768
	l = 16
	h = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64))) & h
	ai = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	P = ai * s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
	aj = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	Q = aj * s
	F = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	ak = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	R = ak * base.I64_extend_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(R+R>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	goto h
i:
	A = 2147483647
	if d < 0 {
		goto s
	}
	B = A
t:
	o = B
	p = A
	E = int32(uint32(e) >> 31)
	goto p
s:
	B = -2147483647
	goto t
j:
	K = 0 - J
	goto k
l:
	D = g - C
	goto m
n:
	N = 0 - L
	goto o
q:
	q = 0 - p
	goto r
}
func Fn14101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, Q, t, R, u, v, S, T, U, V, w, c, W, l, d int32
	var x, y, X, e, Y, Z, z, A, f, aa, B, C, n, o, D, p int32
	var g, E, ab, ac, q, ad, ae, F int32
	var h, G, H, I, af, J, K, ag, r, ah, L, i, j, k, ai, N int64
	var aj, O, ak, P int64
	_ = aa
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 0 {
		goto b
	}
	u = s
c:
	v = (u + 32) >> 6
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch S {
	case 0:
		goto d
	case 1:
		goto e
	default:
		F = 7
	}
f:
	return F
b:
	R = base.I32_div_s(s*t+36, int32(72))
	u = R
	goto c
a:
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = W + w
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = 32
	y = 6
	X = int32(uint32(d+x) >> (uint(y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(X)
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = int32(uint32(e+x) >> (uint(y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 281474976776192
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab << 6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac << (uint(q) % 32)
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+236)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad << (uint(q) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0 - ae<<(uint(q)%32)
	F = w
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+208))
	V = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if v == U+V {
		goto a
	}
	return 23
d:
	T = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if v == (T+32)>>6 {
		goto a
	}
	return 23
g:
	h = int64(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if h == 0 {
		goto i
	}
	f = 0
	G = int64(uint64(h) >> 1)
	H = base.I64_extend_i32_s(d)
	aa = base.B2i32(d < f)
	if d < f {
		goto j
	}
	I = H
k:
	af = base.I64_div_u_s(G|I<<16, h)
	B = base.I32_wrap_i64(af)
	if d < f {
		goto l
	}
	C = B
m:
	J = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	K = J
o:
	ag = base.I64_div_u_s(G|K<<16, h)
	n = C
	o = base.I32_wrap_i64(ag)
	D = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if D != 0 {
		goto q
	}
	p = o
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	r = base.I64_extend_i32_s(p)
	ah = int64(*(*int16)(unsafe.Add(a, uint32(b)+72)))
	L = r * ah
	i = 63
	j = 32768
	k = 16
	g = -64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(L+L>>(uint(i)%64)+j)>>(uint(k)%64))) & g
	ai = int64(*(*int16)(unsafe.Add(a, uint32(b)+70)))
	N = ai * r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (base.I32_wrap_i64(int64(uint64(N+N>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
	aj = int64(*(*int16)(unsafe.Add(a, uint32(b)+74)))
	O = aj * r
	E = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (base.I32_wrap_i64(int64(uint64(O+O>>(uint(i)%64)+j)>>(uint(k)%64))) + E) & g
	ak = int64(*(*int16)(unsafe.Add(a, uint32(b)+76)))
	P = ak * base.I64_extend_i32_s(n)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(i)%64)+j)>>(uint(k)%64))) + E) & g
	goto h
i:
	z = 2147483647
	if d < 0 {
		goto s
	}
	A = z
t:
	n = A
	o = z
	D = int32(uint32(e) >> 31)
	goto p
s:
	A = -2147483647
	goto t
j:
	I = 0 - H
	goto k
l:
	C = f - B
	goto m
n:
	K = 0 - J
	goto o
q:
	p = 0 - o
	goto r
}
func Fn14120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, f, R, u, S, v, w, T, U, V, W, x, b, X, n int32
	var d, y, z, Y, e, Z, aa, A, B, g, ab, C, D, o, p, E int32
	var q, h, F, ac, ad, r, ae, af, G int32
	var i, H, I, J, ag, K, L, ah, s, ai, N, j, k, l, aj, O int64
	var ak, P, al, Q int64
	_ = ab
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u != 0 {
		goto b
	}
	v = t
c:
	w = (v + 32) >> 6
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch T {
	case 0:
		goto d
	case 1:
		goto e
	default:
		G = 7
	}
f:
	return G
b:
	S = base.I32_div_s(t*u+36, int32(72))
	v = S
	goto c
a:
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = X + x
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = 32
	z = 6
	Y = int32(uint32(d+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Y)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(uint32(e+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
	ac = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac << 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+36))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad << (uint(r) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae << (uint(r) % 32)
	af = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0 - af<<(uint(r)%32)
	G = x
	goto f
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	W = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w == V+W {
		goto a
	}
	return 23
d:
	U = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if w == (U+32)>>6 {
		goto a
	}
	return 23
g:
	i = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if i == 0 {
		goto i
	}
	g = 0
	H = int64(uint64(i) >> 1)
	I = base.I64_extend_i32_s(d)
	ab = base.B2i32(d < g)
	if d < g {
		goto j
	}
	J = I
k:
	ag = base.I64_div_u_s(H|J<<16, i)
	C = base.I32_wrap_i64(ag)
	if d < g {
		goto l
	}
	D = C
m:
	K = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	L = K
o:
	ah = base.I64_div_u_s(H|L<<16, i)
	o = D
	p = base.I32_wrap_i64(ah)
	E = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if E != 0 {
		goto q
	}
	q = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	s = base.I64_extend_i32_s(q)
	ai = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	N = s * ai
	j = 63
	k = 32768
	l = 16
	h = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(N+N>>(uint(j)%64)+k)>>(uint(l)%64))) & h
	aj = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	O = aj * s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
	ak = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	P = ak * s
	F = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	al = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	Q = al * base.I64_extend_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	goto h
i:
	A = 2147483647
	if d < 0 {
		goto s
	}
	B = A
t:
	o = B
	p = A
	E = int32(uint32(e) >> 31)
	goto p
s:
	B = -2147483647
	goto t
j:
	J = 0 - I
	goto k
l:
	D = g - C
	goto m
n:
	L = 0 - K
	goto o
q:
	q = 0 - p
	goto r
}
func Fn14131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l4))) = 9109
	} else {
	}
	m.StepsLeft = c
	return 0
}
func Fn14150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[115]))))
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[115]))))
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
func Fn14203(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, b, i, j, k, f, l, n, o, c, p, q, r, g int32
	var s, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0 - d
	if l2 != (l2+d-1)&e {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = l2 >> (uint(h) % 32)
		if b < 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if i < b {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
				k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				f = j + l1>>3 - b*k
				l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				n = l | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
			}
		}
	}
	if l3 != l3&e {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = l3 >> (uint(o) % 32)
		if c < 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if p < c {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
				r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				g = q + l1>>3 - c*r
				s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				t = s | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
				*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(t)
			}
		}
	}
	return
}
func Fn14436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14572(m, l0, 8791354)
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
	q = Fn23725(m, k)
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
func Fn14618(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, f, g, j, h, k, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((d-13)&255) < 244 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((e-32)&255) < 225 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if 23 < uint32(f) {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if uint32(g) < 61 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	Fn14574(m, l0, 8623052)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(h)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(k)
	l = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(l)
	m.StepsLeft = c - 1
	Fn14609(m, l0, 1950960965, b+9, 7)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
c:
	m.StepsLeft = c
	return
}
func Fn14635(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, c, i, d, g, f, l, n, o, p, q, r, s, t, j int32
	var u, v, w, e int32
	h = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if h < l2 {
		goto d
	}
	i = h
e:
	d = l0 + 3088
	g = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	f = 1
	m.StepsLeft = a - 1
	l = Fn14556(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn14556(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn14556(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = f
		goto a
	}
	if l3 != 0 {
		goto h
	}
c:
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d-3072))) = u
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(d-2048))) = v
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(d-1024))) = w
	d = d + 4
	g = g - j
	goto f
d:
	i = l2
	goto e
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	goto i
g:
	e = 0
	goto a
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	s = Fn14556(m, c, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = f
		goto a
	}
	goto c
	goto c
}
func Fn14976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn15265(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, k, d, l, n, o, e, p, q, r int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+39)) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, _consts[116]))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = i
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 39
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	m.StepsLeft = c - 1
	j = Fn728(m, h, 8796310, a+16)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if d < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+44))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	e = o - 16
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+39)))
	if p == 1 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn15129(m, e, d)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a))) = 139586437119
	m.StepsLeft = c - 1
	Fn698(m, 2, 8790440, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = c - 1
	Fn15128(m, e, d)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, x, av, y, e, aw, ax, z, ay, A, B, az, C, p int32
	var aA, aB, aC, aD, D, h, aE, q, r, E, aF, F, i, s, G, t int32
	var f, H, I, J, g, j, K, k, c, u, L, N, O, l, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, n, v, w, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, o, aq, ar, as int32
	at = m.G0
	d = at - 16
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 1 {
		goto f
	}
	e = l0 + 48
	m.StepsLeft = b - 1
	aw = Fn15223(m, e, d+12, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	z = 1
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		q = e
		r = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto h
	}
	C = e
	p = A
i:
	switch p {
	case 0:
		D = 8615200
		goto d
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	aD = Fn686(m, p)
	a = m.M
	b = m.StepsLeft
	h = aD
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = e
	r = z
c:
	E = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, r, E, E, q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if i <= 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = 0
	t = i >> 2
	if t != 0 {
		goto o
	}
	n = s
	v = G
p:
	w = i & 3
	if w != 0 {
		goto q
	}
	ar = v
r:
	as = ar
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto m
f:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		y = 0
		q = y
		r = y
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	p = az
	goto i
d:
	h = D
	goto b
k:
	D = 8660671
	goto d
j:
	h = 8674610
	goto b
l:
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h = aC + 16
	goto b
n:
	as = i >> 31
	goto s
o:
	f = s
	H = G
	I = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 1
	j = 1431655765
	K = J - int32(uint32(J)>>(uint(g)%32))&j
	k = 2
	c = 858993459
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(f+u)))
	N = L - int32(uint32(L)>>(uint(g)%32))&j
	O = int32(uint32(K)>>(uint(k)%32))&c + K&c + N&c + int32(uint32(N)>>(uint(k)%32))&c
	l = 252645135
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(f+P)))
	R = Q - int32(uint32(Q)>>(uint(g)%32))&j
	S = *(*int32)(unsafe.Add(a, uint32(f+12)))
	T = S - int32(uint32(S)>>(uint(g)%32))&j
	U = int32(uint32(R)>>(uint(k)%32))&c + R&c + T&c + int32(uint32(T)>>(uint(k)%32))&c
	V = int32(uint32(O)>>(uint(u)%32))&l + O&l + U&l + int32(uint32(U)>>(uint(u)%32))&l
	W = int32(uint32(V)>>(uint(P)%32)) + V
	X = 16
	Y = H + (int32(uint32(W)>>(uint(X)%32))+W)&255
	Z = I - g
	if Z != 0 {
		f = f + X
		H = Y
		I = Z
		goto t
	}
	n = s + t<<4
	v = Y
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = 1
	ac = aa - int32(uint32(aa)>>(uint(ab)%32))&1431655765
	ad = 858993459
	ae = int32(uint32(ac)>>2)&ad + ac&ad
	af = (int32(uint32(ae)>>4) + ae) & 252645135
	if w == ab {
		o = af
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = ag - int32(uint32(ag)>>1)&1431655765
	ai = 2
	aj = 858993459
	ak = int32(uint32(ah)>>(uint(ai)%32))&aj + ah&aj
	al = af + (int32(uint32(ak)>>4)+ak)&252645135
	if w == ai {
		o = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = am - int32(uint32(am)>>1)&1431655765
	ao = 858993459
	ap = int32(uint32(an)>>2)&ao + an&ao
	o = (int32(uint32(ap)>>4)+ap)&252645135 + al
e:
	aq = o + int32(uint32(o)>>8)
	ar = (int32(uint32(aq)>>16)+aq)&255 + v
	goto r
}
func Fn15293(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn15294(m, l0, i)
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
			Fn15294(m, l0, l1+c)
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
func Fn15388(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4552(m, l1, 8775982, 4)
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
	Fn23443(m, i, 8192, 8959156, i)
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
func Fn15413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, u, d, f, k, l, n, N, v, w, o, x, y, g, e int32
	var z, A, p, B, C, h, D, E, O, q, F, P, r, s, i, j int32
	var G, H, t int32
	var Q, I, J, R, S, T, K int64
	L = m.G0
	c = L + -64
	m.G0 = c
	u = 64
	base.MemoryCopy(m, l0, l1, u)
	d = *(*int32)(unsafe.Add(b, uint32(l1)+512))
	if uint32(u) <= uint32(d) {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+520))
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		k = *(*int32)(unsafe.Add(b, uint32(l1)+536))
		l = l1 + 256
		n = int32(uint32(d-1) >> 6)
		N = *(*int32)(unsafe.Add(b, uint32(l1)+540))
		v = l2 + f<<3
		w = k - f
		if uint32(n) < uint32(w) {
			C = l
			h = n
			D = v
			E = f
		} else {
			o = l
			x = n
			y = v
			g = w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn15424(m, l0, o, y, g)
				b = m.M
				a = m.StepsLeft
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if e != 64 {
						z = l0 + e
						Q = *(*int64)(unsafe.Add(b, uint32(l2+N+e)))
						I = *(*int64)(unsafe.Add(b, uint32(z)))
						*(*int64)(unsafe.Add(b, uint32(z))) = (Q ^ int64(uint64(I)>>47) ^ I) * 2654435761
						e = e + 8
						continue
					}
					break
					break
				}
				A = o + g<<6
				p = x - g
				if uint32(k) <= uint32(p) {
					o = A
					x = p
					y = l2
					g = k
					continue
				}
				break
				break
			}
			B = 0
			*(*int32)(unsafe.Add(b, uint32(c))) = B
			C = A
			h = p
			D = l2
			E = B
		}
		if h != 0 {
			m.StepsLeft = a - 1
			Fn15424(m, l0, C, D, h)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c))) = h + E
		} else {
		}
		O = *(*int32)(unsafe.Add(b, uint32(l1)+512))
		F = l + O + -64
	} else {
		q = 64 - d
		if q != 0 {
			base.MemoryCopy(m, c, l1+d+448, q)
		} else {
		}
		if d != 0 {
			base.MemoryCopy(m, q+c, l1+256, d)
		} else {
		}
		F = c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+540))
	r = F
	s = l2 + P - 7
	i = l0
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if j != 8 {
			G = 1
			H = l0 + (j^G)<<3
			J = *(*int64)(unsafe.Add(b, uint32(r)))
			R = *(*int64)(unsafe.Add(b, uint32(H)))
			*(*int64)(unsafe.Add(b, uint32(H))) = J + R
			S = *(*int64)(unsafe.Add(b, uint32(i)))
			T = *(*int64)(unsafe.Add(b, uint32(s)))
			K = J ^ T
			*(*int64)(unsafe.Add(b, uint32(i))) = S + K&4294967295*int64(uint64(K)>>32)
			t = 8
			r = r + t
			s = s + t
			i = i + t
			j = j + G
			continue
		}
		break
		break
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
}
func Fn15417(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
func Fn15529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var g, h, i, j, e, f, b, c, k, l, n, o, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if i != 0 {
		goto c
	}
	s = h
d:
	if s&255 != 0 {
		goto e
	}
	t = 0
f:
	u = t
g:
	m.StepsLeft = a
	return u
a:
	if l1 != 0 {
		goto h
	}
	g = 0
i:
	m.StepsLeft = a
	return g
h:
	g = -1
	goto i
b:
	m.StepsLeft = a
	return 1
c:
	j = 1
	e = l0 + j
	f = l1 + j
	b = h
	c = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&255 == 0 {
		goto k
	}
	if uint32((c-65)&255) < 26 {
		goto l
	}
	k = c
m:
	l = 255
	if uint32((b-65)&l) < 26 {
		goto n
	}
	n = b
o:
	o = k&l - n&255
	if o != 0 {
		u = o
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	r = 1
	if q != 0 {
		e = e + r
		f = f + r
		b = p
		c = q
		goto j
	}
	s = p
	goto d
k:
	m.StepsLeft = a
	return 1
l:
	k = c | 32
	goto m
n:
	n = b | 32
	goto o
e:
	t = -1
	goto f
}
func Fn15612(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var e, n, j, b, o, c, f, p, h, i, k, g, l, q int32
	if l1 < -1 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if e&16 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = e & 2
	if j != 0 {
		goto c
	}
	b = n
d:
	if l1 == -1 {
		goto e
	}
	if l1 < b {
		goto f
	}
	k = b
g:
	g = k
h:
	if g <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = e | -32
j:
	q = l & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
a:
	m.StepsLeft = d
	return
c:
	b = 29
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto k
	}
	c = o
l:
	if b <= 0 {
		i = c
		goto b
	}
	f = c
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if p == 0 {
		i = f
		goto b
	}
	h = f + 2
	if uint32(h) < uint32(c+b<<1) {
		f = h
		goto m
	}
	i = h
b:
	g = (i - c) >> 1
	goto h
k:
	c = l0 + 6
	goto l
f:
	k = l1
	goto g
i:
	l = e&31 | g<<5
	goto j
}
func Fn15615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, e, f, l, n, c, g, h, i, o, p, q, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j&4 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, l-4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	g = base.I32_extend16_s(c)
	if c&2 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	if g < 0 {
		goto e
	}
f:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b
	return 0
d:
	if l0 == l1 {
		goto b
	}
	h = g >> 5 << 1
	if h == 0 {
		goto b
	}
	i = 6
	base.MemoryCopy(m, l0+i, l1+i, h)
	m.StepsLeft = b
	return l0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto f
}
func Fn15668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, q, i, B, e, f, j, C, r, k, s, b, t, g, D, u int32
	var v, c, w, h, E, l, n, F, x, G, o, H, y, z, A int32
	p = 0
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	i = base.I32_extend16_s(q)
	if q&17 != 0 {
		e = p
		goto b
	}
	if i&2 != 0 {
		e = l0 + 6
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = B
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = e + f<<1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto c
	}
	r = i >> 5
d:
	k = r - f
	if k <= 0 {
		c = j
		goto a
	}
	s = 1
	b = j
	t = k + s
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(g) {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))))
	if D&4 == 0 {
		c = b
		goto a
	}
g:
	u = 1
	v = t - u
	if u < v {
		b = b + 2
		t = v
		goto e
	}
	c = j + k<<(uint(s)%32)
a:
	w = c - e
	h = w >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto h
	}
	n = l >> 5
i:
	if n != h {
		goto j
	}
	z = p
	A = f
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	m.StepsLeft = d
	return z
c:
	r = C
	goto d
f:
	if uint32((g-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((g-8208)&65535) {
		goto g
	}
	c = b
	goto a
h:
	n = E
	goto i
j:
	if uint32(h) < uint32(n) {
		goto l
	}
	o = 65535
m:
	H = base.B2i32(o == l2)
	if o == l2 {
		goto n
	}
	y = f
o:
	z = H
	A = y
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto p
	}
	x = F
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(x+w))))
	o = G
	goto m
p:
	x = l0 + 6
	goto q
n:
	y = h + 1
	goto o
}
func Fn15732(m *base.Module, l0 int32) {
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
func Fn15752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, f, o, h, d, p, g, q, i, j, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= -2 {
		goto a
	}
	e = c + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < f {
		goto d
	}
	if 1073741824 <= f {
		goto a
	}
	h = f << 1
	if e < h {
		goto e
	}
	d = e
f:
	if 536870912 <= uint32(d) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	g = Fn15494(m, p, d<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i
	k = g
	l = i + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k+j<<2))) = l1
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = c
	k = o
	l = e
	goto i
e:
	d = h
	goto f
g:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
}
func Fn15900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	h = Fn23713(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	m.StepsLeft = c - 1
	i = Fn23713(m, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	m.StepsLeft = c - 1
	j = Fn23713(m, l4)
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
	Fn15899(m, l0, l1, b+16, b+8, b, 1, l5)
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
	d = 9059171
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8738240
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	goto c
b:
	m.StepsLeft = c
	return
}
func Fn16086(m *base.Module, l0 int32) int32 {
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
func Fn16122(m *base.Module, l0 int32) int32 {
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
	p = Fn16070(m, l0, o+1)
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
	Fn15495(m, g)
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
func Fn16284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16293(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16312(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn16267(m, l1)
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
	b = Fn15493(m, 84)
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
func Fn16472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, c, k, d, e, l, n, o, p, q, r, s, f int32
	var g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43493664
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
func Fn16606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15584(m, e, e, c+12, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(h != 15)&base.B2i32(h != -124) != 0 {
		g = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn5030(m, i&-8+24)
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
	Fn15584(m, j, o, f, l0, l1, -1, l2)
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
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = f
	goto a
}
func Fn16637(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i, j int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[118]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[118]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 5364
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[119]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[118]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[118]))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[120])))
	return j & d
}
func Fn16638(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, d, e, f int32
	if uint32(l0) <= 55295 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[121]))))
		b = l0&31 + g<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[121]))))
			b = l0&31 + h<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[122]))))
				j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[121]))))
				b = l0&31 + j<<2
			}
		}
	}
	d = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[121]))))
	if 704 <= uint32(e) {
		f = -1
	} else {
		f = int32(uint32(e)>>6) - d
	}
	return f
}
func Fn16654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, e, q, d, r, s, f, t, g, c, h, i, u, j, v int32
	var w, x, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if o != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn16651(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 != d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4698(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	t = m.G0
	g = 16
	c = t - g
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	j = Fn16606(m, i+g, int32(uint32(u)>>(uint(h)%32)), c+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	k = l1
	l = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.G0 = c + 16
	n = k
f:
	m.StepsLeft = a
	return n
b:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if p == 0 {
		n = l0
		goto f
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = q + 1
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return d
d:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16649(m, w, 8918668)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = f
	l = h
	goto e
}
func Fn16826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 11519572
	d = b + 28
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	m.StepsLeft = c - 1
	Fn16828(m, l0, d, l3, b+48, 1, b+8, 0, l4)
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
	Fn16829(m, l0, b+48)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.StepsLeft = c - 1
	p = Fn15607(m, b+48)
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
func Fn16852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, o, z, e, A, B, p, C, g, h, i, q, r int32
	var s, j, t, k, l, D, E, F, f, u, G, H, I, J, K, v int32
	var n, L, N, O, w int32
	_ = J
	x = m.G0
	c = x - 80
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if y != 0 {
		goto d
	}
	w = 0
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return w
d:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	d = c + 68
	o = 8889481
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	z = Fn23713(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != A {
		goto f
	}
	if e != 0 {
		goto g
	}
h:
	l = 3
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l < D {
		goto i
	}
j:
	f = c + 60
	u = 8953190
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	m.StepsLeft = b - 1
	G = Fn23713(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	J = Fn15562(m, l0, H, I, c+76)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	w = 1
	goto e
b:
	n = c + 4
	m.StepsLeft = b - 1
	Fn15991(m, n, v, c+76)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15553(m, l0, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = B
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	if e == g {
		k = g
		goto c
	}
	h = p
	i = C
	q = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == s {
		goto m
	}
	k = r - s
c:
	if k != 0 {
		v = p
		goto b
	}
	goto h
m:
	j = 1
	t = q - j
	if t != 0 {
		h = h + j
		i = i + j
		q = t
		goto l
	}
	k = g
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(E+l))) = uint8(F)
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn17069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, f, o, p, q, g, r, s, t, u, d, e, v, h int32
	var w, x, y, z, A, i, j, k int32
	_, _ = s, x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n+c <= 0 {
		goto b
	}
	f = 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	p = Fn17054(m, l1, l2, l3, l0+4, f, c+f, o, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = p
c:
	m.StepsLeft = b
	return k
b:
	if 0 < c {
		goto d
	}
	d = c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < e {
		goto f
	}
	i = d
	j = e
g:
	k = j + i
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	g = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	s = Fn17053(m, l1, l2, l0+4, g, c+g, r, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = u
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	x = Fn17053(m, l1, l3+d, l0+4, h, h+e, w, l4)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = z
	j = A
	goto g
}
func Fn17270(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, i, f, g, j, c, d, p, q, r, s, k, e, t, u int32
	var l, n, v int32
	o = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return v
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g <= i {
		goto d
	}
	l = g
	n = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(n+(l-f)))) = uint8(o)
	goto c
d:
	j = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = j << 1
	if c <= f {
		j = c
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn15493(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn15495(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		l = c
		n = d
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn15495(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return s
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, d+(c-e), k+(t-e), e)
	goto i
}
func Fn17319(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn17307(m, l0, b+4, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	Fn15975(m, d)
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
	Fn15508(m, l)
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
	Fn15495(m, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17402(m *base.Module, l0 int32) int32 {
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
func Fn17407(m *base.Module, l0 int32) int32 {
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
	c = Fn15493(m, 280)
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
	j = Fn15601(m, d+80, l0+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn15601(m, d+12, l0+76)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 43720460
	m.StepsLeft = a - 1
	o = Fn15601(m, c+8, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn15601(m, c+76, l)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = 43720320
	e = 148
	m.StepsLeft = a - 1
	s = Fn15601(m, c+e, l0+e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 216
	m.StepsLeft = a - 1
	u = Fn15601(m, c+f, l0+f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn17376(m, d+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17376(m, d+76)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, g, aa, ab, ac, s, h, ad, ae, t, af, c, ag, i, ah int32
	var e, ai, j, u, v, aj, w, x, y, z, k, A, B, ak, C, al int32
	var D, E, F, am, l, G, H, an, I, ao, J, K, L, N, ap, O int32
	var aq, P, Q, R, ar, n, o, S, as, p, at, T, U, V, au, q int32
	var W, X, av, d, Y, aw, ax, r, ay, az, aA int32
	_, _ = aw, ay
	Z = m.G0
	f = Z - 128
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if g != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	m.StepsLeft = b - 1
	h = Fn16919(m, f, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17123(m, l2+96, h, l3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = 5
	if s == 0 {
		r = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < af {
		r = t
		goto d
	}
	c = f - -64
	m.StepsLeft = b - 1
	Fn17172(m, c, s, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	i = 5
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < 0 {
		goto g
	}
	u = j >> (uint(i) % 32)
h:
	switch u - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
c:
	d = -1
a:
	m.G0 = e + 32
	if d < 0 {
		goto n
	}
	Y = d
o:
	m.StepsLeft = b - 1
	aw = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	r = Y
d:
	m.StepsLeft = b - 1
	ay = Fn16917(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = l0 + r*96 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = aA
	m.G0 = f + 128
	m.StepsLeft = b
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, g, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
m:
	q = 0
	W = 5
	X = 43714584
	m.StepsLeft = b - 1
	av = Fn15621(m, c, q, W, X, q, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	if av == q {
		d = i
		goto a
	}
	goto c
l:
	n = 4
	o = 0
	S = 43714564
	m.StepsLeft = b - 1
	as = Fn15621(m, c, o, n, S, o, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	if as == o {
		d = n
		goto a
	}
	p = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if T < p {
		goto p
	}
	U = T >> 5
q:
	V = 43714574
	m.StepsLeft = b - 1
	au = Fn15621(m, c, p, U, V, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	if au != 0 {
		goto c
	}
	d = p
	goto a
k:
	l = 0
	G = 3
	H = 43714540
	m.StepsLeft = b - 1
	an = Fn15621(m, c, l, G, H, l, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	if an == l {
		goto r
	}
	I = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if J < I {
		goto s
	}
	K = J >> 5
t:
	L = 43714548
	N = 0
	m.StepsLeft = b - 1
	ap = Fn15621(m, c, I, K, L, N, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if ap == N {
		goto u
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if P < O {
		goto v
	}
	Q = P >> 5
w:
	R = 43714556
	m.StepsLeft = b - 1
	ar = Fn15621(m, c, O, Q, R, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	if ar != 0 {
		goto c
	}
	d = 3
	goto a
j:
	k = 0
	A = 2
	B = 43714528
	m.StepsLeft = b - 1
	ak = Fn15621(m, c, k, A, B, k, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	if ak == k {
		goto x
	}
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if D < C {
		goto y
	}
	E = D >> 5
z:
	F = 43714534
	m.StepsLeft = b - 1
	am = Fn15621(m, c, C, E, F, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if am != 0 {
		goto c
	}
	d = 7
	goto a
i:
	v = 6
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto A
	}
	w = aj
B:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x == 49 {
		goto C
	}
	y = -1
D:
	if x == 48 {
		goto E
	}
	z = y
F:
	d = z
	goto a
g:
	u = ai
	goto h
A:
	w = c + v
	goto B
C:
	y = 7
	goto D
E:
	z = v
	goto F
x:
	d = 6
	goto a
y:
	E = al
	goto z
r:
	d = 1
	goto a
s:
	K = ao
	goto t
u:
	d = 2
	goto a
v:
	Q = aq
	goto w
p:
	U = at
	goto q
n:
	Y = i
	goto o
}
func Fn17866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, h, c, l, f, n, o, p, q, r, i, g, s, t int32
	var u, v, w, x int32
	var j int64
	_ = v
	k = m.G0
	d = k - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if e != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn17476(m, h, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn17829(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	c = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	i = 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if g != 0 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = i
	goto f
a:
	m.StepsLeft = b
	return
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 43721704
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	f = Fn17476(m, c, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o <= 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
k:
	i = f
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17867(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn23700(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn15613(m, e+464, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn17829(m, l0, d+12)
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
func Fn17868(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn23700(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn15613(m, e+116, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn17829(m, l0, d+12)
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
func Fn17870(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn23700(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn15613(m, e+592, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn17829(m, l0, d+12)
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
func Fn17872(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn23700(m, n, l, f<<1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = w
b:
	m.StepsLeft = b - 1
	x = Fn15613(m, e+244, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn17829(m, l0, d+12)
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
func Fn18039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, d, e, i, f, j, k, l, n, o, p, q, r int32
	var g int64
	_, _, _ = l, o, q
	h = m.G0
	a = h - 176
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+172)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+164)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = 43709456
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+100)) = uint16(d)
	e = 11519572
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+32)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a))) = 43711924
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = e
	m.StepsLeft = c - 1
	Fn15590(m, a+28)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_s(l2)
	f = a + 96
	m.StepsLeft = c - 1
	j = Fn18037(m, l1, a, base.F64_convert_i32_s(l2), f, a+160, l3)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn15601(m, l0, j)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	o = Fn16977(m, a)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = Fn15607(m, f)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 176
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn18072(m *base.Module, l0 int32, l1 float64) int32 {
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
	z = Fn15569(m, f)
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
	A = Fn18069(m, l0, s)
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
	u = Fn18070(m, l0, l1)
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
func Fn18100(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, d, f, g, h, i, a, j, k, l, b int32
	e = 65535
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d < f {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g <= d {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	i = h + d<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(i))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto b
	}
	if d <= f {
		b = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint32(i-2))))
	if l&64512 != 55296 {
		b = a
		goto a
	}
	b = a + l<<10 - 56613888
a:
	return b
b:
	j = d + 1
	if j == g {
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(h+j<<1))))
	if k&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + k - 56613888
}
func Fn18122(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, g, d, b, k, l, h, n, i, e int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < j {
		e = f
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
	b = Fn18120(m, l0, 480, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 43748364
	h = base.I32_wrap_i64(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if l2 < 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 240
	e = b
	goto a
b:
	if l2 == 0 {
		goto h
	}
	g = l1
i:
	if l1 != 0 {
		goto j
	}
	d = g
k:
	if d != 0 {
		goto d
	}
	goto c
h:
	g = 43748360
	goto i
j:
	d = l1
	goto k
e:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n | 2
	goto g
}
func Fn18124(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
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
	b = Fn18120(m, l0, 0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 43748496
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
	h = 43748492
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
func Fn18180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, g, c, d, h, k, i, l, n, o, p, q int32
	var r int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < j {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if 99 <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = g + 1
	m.StepsLeft = b - 1
	h = Fn15493(m, 120)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = 7
	q = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+q<<2+312))) = 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 66051
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(d)
	r = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	i = Fn18161(m, h, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+n<<2+312))) = i
	m.StepsLeft = b
	return i
}
func Fn18188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 3
	if uint32(d-c) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn18188(m, l0, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn18188(m, l0, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l - 8 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3, 4:
		goto g
	default:
	}
b:
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, B, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15752(m, e, l1, f)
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
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, x, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, r, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	if w == 0 {
		goto b
	}
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, n, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, d, g, h, c, e, q, f, j, r, s, k, t, u, l int32
	var n, o, v, w, x, y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return y
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = p + l2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g < d {
		goto f
	}
	l = g
	n = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	if l2 <= 0 {
		goto a
	}
	o = l2 << 1
	if o == 0 {
		goto a
	}
	base.MemoryCopy(m, n+(l-d)<<1, l1, o)
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return v
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn15495(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto e
f:
	h = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = h << 1
	if c <= d {
		h = c
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn15493(m, h<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto c
	}
	k = f << 1
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, e+(c-f)<<(uint(j)%32), r+(s-f)<<(uint(j)%32), k)
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn15495(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
		l = c
		n = e
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn18307(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15495(m, v)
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
	e = Fn15493(m, i<<2)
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
	Fn15495(m, t)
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
func Fn18476(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(f)
	m.StepsLeft = b - 1
	Fn16954(m, c, l1)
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
	Fn16936(m, c, 0-s, v, l4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn16941(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn16917(m, c)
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
	Fn18071(m, l2, e, l3, i, 0, l4)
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
	Fn18474(m, l0, j, l3, l4)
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
func Fn18536(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn17464(m, l0+d, l1+d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 408
	m.StepsLeft = a - 1
	Fn17464(m, l0+e, l1+e)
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
	k = Fn15944(m, l0+f, l1+f)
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
	r = Fn17467(m, c+1016)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17376(m, c+948)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17467(m, c+472)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17467(m, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, c)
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
	Fn15495(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18620(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	q := m.M
	var a, i, j, b, k, d, l, n, o, e, c int32
	var f, g, h, p int64
	a = l0 - 1
	f = base.I64_extend_i32_s(a) * 365
	if 0 < l0 {
		i = base.I32_div_u_s(a, int32(400))
		j = base.I32_div_u_s(a, int32(100))
		g = base.I64_extend_i32_u(i) + (f + base.I64_extend_i32_u(int32(uint32(a)>>2)+1721423))
		h = base.I64_extend_i32_u(j)
	} else {
		b = 0 - l0
		k = base.I32_div_u_s(b, int32(400))
		d = -1
		l = base.I32_div_u_s(b, int32(100))
		g = base.I64_extend_i32_s(1721422-int32(uint32(b)>>2)) + base.I64_extend_i32_s(k^d) + f
		h = base.I64_extend_i32_s(l ^ d)
	}
	if l0&3 != 0 {
		c = 0
	} else {
		n = base.I32_rem_s(l0, int32(100))
		if n != 0 {
			c = 12
		} else {
			o = base.I32_rem_s(l0, int32(400))
			if o != 0 {
				e = 0
			} else {
				e = 12
			}
			c = e
		}
	}
	p = int64(*(*int16)(unsafe.Add(q, uint32(l1<<1+c<<1)+uint32(_consts[123]))))
	return p + (base.I64_extend_i32_s(l2) + g - h) - 2440586
}
func Fn18651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn15689(m, f, l2, 8, 11847, 0, 1, l3)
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
	Fn15495(m, d)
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
	e = Fn15493(m, j)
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
	Fn15495(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, n, A, B, C, D, E, e, F, o, G, H, I, J, K int32
	var p, L, q, N, r, g, O, h, s, P, t, Q, R, S, T, U int32
	var c, u, V, W, i, X, Y, Z, j, k, l, v, w, d int32
	var x, y float64
	f = 0
	if l0 == l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 4
	A = *(*int32)(unsafe.Add(a, uint32(z-n)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C-n)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if B != E {
		d = f
		goto a
	}
	e = 0
	if l0 == l1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 4
	G = *(*int32)(unsafe.Add(a, uint32(F-o)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I-o)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if H != K {
		c = e
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if p&1 != 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if q&1 != 0 {
		c = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = base.I32_extend16_s(p)
	if r < 0 {
		goto f
	}
	g = r >> 5
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.I32_extend16_s(q)
	if h < 0 {
		goto h
	}
	s = h >> 5
i:
	if g != s {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h&2 != 0 {
		goto j
	}
	t = P
k:
	m.StepsLeft = b - 1
	Q = Fn15619(m, l0+4, t, g)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		c = e
		goto b
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if R != S {
		c = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	c = base.B2i32(T == U)
b:
	u = c
m:
	if u == 0 {
		d = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if V != W {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if i != X {
		d = f
		goto a
	}
	if i <= 0 {
		d = 1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = Z
	k = Y
	l = i - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	y = *(*float64)(unsafe.Add(a, uint32(k)))
	v = base.F64_eq(x, y)
	if base.F64_ne(x, y) != 0 {
		d = v
		goto a
	}
	w = 8
	if l != 0 {
		j = j + w
		k = k + w
		l = l - 1
		goto n
	}
	d = v
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 1
d:
	u = 1
	goto m
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L&1 != 0 {
		goto l
	}
	c = e
	goto b
f:
	g = N
	goto g
h:
	s = O
	goto i
j:
	t = l1 + 10
	goto k
}
func Fn18676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = int32(*(*int8)(unsafe.Add(b, uint32(l3)+uint32(_consts[126]))))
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
	p = int32(*(*int8)(unsafe.Add(b, uint32(f+l3)+uint32(_consts[124]))))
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
	i = int32(*(*int8)(unsafe.Add(b, uint32(l3)+uint32(_consts[125]))))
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
	h = int32(*(*int8)(unsafe.Add(b, uint32(l3+43762960+g))))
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
func Fn18933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = 43766592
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 43766592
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
	h = Fn18939(m, l0, e+12)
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
	an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[127])))
	if int32(uint32(an)>>(uint(n)%32))&1 != 0 {
		S = n
		goto R
	}
	goto Q
D:
	ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[127])))
	if int32(uint32(ao)>>(uint(q)%32))&1 != 0 {
		Y = q
		goto F
	}
	goto E
G:
	ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[127])))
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
func Fn19102(m *base.Module) {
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
	k = Fn15942(m, e+4, 8674734, h, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn18926(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = e + 828
	m.StepsLeft = b - 1
	c = Fn19182(m, e+208, y, k, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+610)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43773304
	C = m.G0
	o = 16
	f = C - o
	m.G0 = f
	m.StepsLeft = b - 1
	D = Fn23514(m, f)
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
	I = Fn15938(m, k)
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
	W = Fn19184(m, c)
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
	H = Fn15569(m, i)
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
	N = Fn23514(m, g)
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
	Fn19213(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn19195(m, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[128])) = ae
	m.StepsLeft = b - 1
	U = Fn19199(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = U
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
	R = Fn15569(m, j)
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
func Fn19193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aj = Fn16328(m, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43781700
	m.StepsLeft = b - 1
	am = Fn15943(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16346(m, aj, c+8, 0, c+4, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43781700
	m.StepsLeft = b - 1
	ap = Fn15938(m, am)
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
	Fn16006(m, ax)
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
func Fn19210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, d, c, h, e, i int32
	var j int64
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= 0 {
		b = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(b)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(b)
		*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 4294967297
		g = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b)
		d = *(*int32)(unsafe.Add(a, uint32(l0)+284))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
		c = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
		j = *(*int64)(unsafe.Add(a, uint32(l0)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = base.I64_rotl(j, int64(32))
		h = base.B2i32(0 < c)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b
		if 0 < c {
			e = c
		} else {
			e = b - c
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(i)
	} else {
	}
	return
}
func Fn19247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn15498(m, l1, 43452792, 43492320, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn15940(m, c+372)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn15940(m, c+168)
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
	B = Fn15964(m, h, 43778035, c, 157, l3)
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
	E = Fn15529(m, c, 43781660)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	F = Fn15529(m, c, 8674802)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	G = Fn15529(m, c, 8427174)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	H = Fn15529(m, c, 8791327)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	I = Fn15529(m, c, 8602233)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	J = Fn15529(m, c, 8617005)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	K = Fn15529(m, c, 8792550)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	L = Fn15529(m, c, 8415506)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	N = Fn15529(m, c, 8674744)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	O = Fn15529(m, c, 8602332)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	P = Fn15529(m, c, 8791915)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Q = Fn15529(m, c, 8792428)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	R = Fn15529(m, c, 8609667)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	S = Fn15529(m, c, 8952935)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	T = Fn15529(m, c, 8628656)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	U = Fn15529(m, c, 8805118)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	V = Fn15529(m, c, 8806527)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	W = Fn15529(m, c, 8804737)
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
	X = Fn15529(m, c, 43781660)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Y = Fn15529(m, c, 8674802)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Z = Fn15529(m, c, 8427174)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aa = Fn15529(m, c, 8791327)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	ab = Fn15529(m, c, 8602233)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	ac = Fn15529(m, c, 8617005)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ad = Fn15529(m, c, 8792550)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	ae = Fn15529(m, c, 8415506)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	af = Fn15529(m, c, 8674744)
	b = m.M
	a = m.StepsLeft
	if af == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	ag = Fn15529(m, c, 8602332)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	ah = Fn15529(m, c, 8791915)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	ai = Fn15529(m, c, 8792428)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aj = Fn15529(m, c, 8609667)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	ak = Fn15529(m, c, 8952935)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	al = Fn15529(m, c, 8628656)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	am = Fn15529(m, c, 8805118)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto O
	}
	m.StepsLeft = a - 1
	an = Fn15529(m, c, 8806527)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto P
	}
	m.StepsLeft = a - 1
	ao = Fn15529(m, c, 8804737)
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
	ap = Fn19176(m, e, i, l3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	j = ap
d:
	m.StepsLeft = a - 1
	ar = Fn15938(m, i)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	at = Fn15938(m, h)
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
func Fn19500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 11519572
	m.StepsLeft = c - 1
	o = Fn16874(m, l1, l2, b, l3)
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
	z = Fn15607(m, b)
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
func Fn19529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, g, q, e, h, r, s, t, c, u, v, i, j, k int32
	var w, f, l, x, d, y int32
	var z int64
	m.StepsLeft = b - 1
	Fn16610(m, 0)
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
	Fn16610(m, g-16)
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
	Fn689(m)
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
	Fn4521(m, h, 8529012, h)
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
func Fn19552(m *base.Module, l0 int32, l1 int32) {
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
	Fn16610(m, 0)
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
	f = Fn18942(m, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[130])) = o
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < p {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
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
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
c:
	m.StepsLeft = a - 1
	Fn16612(m, 0, 8589458)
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
func Fn19651(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v, w int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	Fn16610(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn729(m, k, e, 8510454, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = f - 32
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if s == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn19652(m, g, u, v, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8538631, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43677768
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
	C = Fn15607(m, c)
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
	u = Fn15534(m, f)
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
func Fn19676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, f, o, p, q, g, r, e, h, s int32
	var t, u, v, w int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn16610(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn729(m, k, f, 8799438, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn16610(m, g-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if e == 0 {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+31)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, e, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8538491, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, d, r, s, g, t int32
	var h int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn16610(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn729(m, k, f, 8849953, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn16610(m, d-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if s == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if h == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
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
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8538491, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn19692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, y, z, A, t, c, B, C, D, g, u, h, i, j, d, v int32
	var k, l, E, F, n, w, o, p, q, e, x, r, s, G, H, I int32
	var J int32
	f = l0 + 4
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if y <= 0 {
		goto d
	}
	c = -1
e:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[130])) = B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < C {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if base.B2i32(g == 0)|base.B2i32(g != u) != 0 {
		k = g
		l = u
		goto b
	}
	h = l4 + 1
	i = 8553255
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto b
	}
	v = 1
	if d == j {
		h = h + v
		i = i + v
		goto g
	}
	k = d
	l = j
b:
	if k-l == 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	if base.B2i32(n == 0)|base.B2i32(n != w) != 0 {
		r = n
		s = w
		goto c
	}
	o = l4 + 1
	p = 8409040
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto c
	}
	x = 1
	if e == q {
		o = o + x
		p = p + x
		goto i
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	I = Fn23713(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn740(m, l1, l4, I, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if 24 <= uint32(l3) {
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn19199(m, l2, l3, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = z
l:
	c = t
	goto e
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 1
	t = -1
	goto l
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn16618(m, l0, 8553557)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	E = Fn23713(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn740(m, l1, l4, E, c-1900)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	G = Fn23713(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn740(m, l1, l4, G, c-1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn19855(m *base.Module, l0 int32) {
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
	S = Fn15607(m, l0+4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, l0)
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
	I = Fn19761(m, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, I)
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
	C = Fn19761(m, f)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, C)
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
	P = Fn16079(m, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43802544
	m.StepsLeft = b - 1
	f = Fn15601(m, l0+4, l1)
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
	o = Fn15588(m, f, c+14, g, 1)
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
func Fn20095(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, d, g, r, e, h, s, t, u, v, w, i int32
	var x, j, f, y, z, A, B, k, l, C, D int32
	_ = C
	n = m.G0
	c = n + -64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = d - 40
	m.StepsLeft = a - 1
	Fn16610(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d-32)))
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+96))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn15601(m, c, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d - 36
	m.StepsLeft = a - 1
	f = Fn16677(m, i, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if B&64 != 0 {
		goto f
	}
	k = 262
g:
	l = k
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.StepsLeft = a - 1
	C = Fn15607(m, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	h = 0
	m.StepsLeft = a - 1
	Fn4521(m, h, 8529277, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn16617(m, g, z, 8645193)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 2
	goto h
f:
	k = 6
	goto g
}
func Fn20261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, e, h, l, f, g, n, o, i, p int32
	m.StepsLeft = a - 1
	c = Fn20258(m, l0, l1, 0, 1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if d < 0 {
		goto d
	}
	e = d >> 5
e:
	if e < 254 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if h&4 != 0 {
		goto a
	}
	if d&17 != 0 {
		f = 0
		goto b
	}
	if d&2 != 0 {
		f = c + 6
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	f = l
b:
	g = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(f+e<<1) {
		goto g
	}
	if e == 254 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = h | 4
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	e = k
	goto e
g:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(n) <= 127 {
		g = g + 2
		goto f
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d&2 != 0 {
		goto j
	}
	i = o
k:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(i)+506)))
	if p == 46 {
		goto a
	}
	goto i
j:
	i = c + 6
	goto k
}
func Fn20286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, r, i, s, j, t, u, c, v, d, k, e, w, f int32
	var x, y, l, z, n, o, p, A int32
	_, _ = t, x
	if l1&128 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b - 1
	t = Fn5063(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	c = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = k + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(w) {
		n = d
		o = e
		p = k
		goto h
	}
	f = e
i:
	m.StepsLeft = b - 1
	x = Fn5063(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l
	o = f
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(n+p)+16)) = 538976288
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	c = c + 1
	goto f
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = r + g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(s) {
		goto e
	}
	j = i
	goto d
b:
	m.StepsLeft = b
	return
g:
	f = 4
	goto i
}
func Fn20343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn20345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn20348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, K, t, u, v, w, x, L, N, y, z, A, O, B, i, e int32
	var c, j, P, Q, C, k, D, R, g, l, n, S, E, F, T, G int32
	var o, f, d, p, U, H, q, I, V, h, r, s, W int32
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(K) < 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	w = 8
	x = (v<<(uint(w)%32) | int32(uint32(v)>>(uint(w)%32))) & 65535
	if x == 65534 {
		goto f
	}
	if x != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L - 2
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	z = l2 + l3<<2
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = O & -2
	i = A + B
	e = A
	c = l2
	j = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(z) <= uint32(c))|base.B2i32(uint32(i) <= uint32(e)) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		g = e
		l = c
		n = k
		goto c
	}
	D = 0
	if base.B2i32(k&1 == D)|base.B2i32(uint32(z) <= uint32(c)) == D {
		goto i
	}
	g = i
	l = c
	n = k
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - g + n
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return (l - l2) >> 2
a:
	E = l2 + l3<<2
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = T & -2
	o = F + G
	f = F
	d = l2
	p = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(E) <= uint32(d))|base.B2i32(uint32(o) <= uint32(f)) == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		h = f
		r = d
		s = q
		goto d
	}
	I = 0
	if base.B2i32(q&1 == I)|base.B2i32(uint32(E) <= uint32(d)) == I {
		goto l
	}
	h = o
	r = d
	s = q
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W - h + s
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return (r - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = N - y
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P | Q<<8
	C = 2
	e = e + C
	c = c + 4
	j = j - C
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = i + 1
	l = c + 4
	n = R
	goto c
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	H = 2
	f = f + H
	d = d + 4
	p = p - H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + 1
	r = d + 4
	s = V
	goto d
}
func Fn20350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn20353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn20358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var Q, R, r, s, t, u, v, S, T, w, x, y, U, g, d, b int32
	var z, V, A, B, C, W, D, E, k, F, X, i, l, n, Y, G int32
	var H, Z, h, e, c, I, aa, J, K, L, ab, N, O, o, P, ac int32
	var j, p, q, ad int32
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch Q - 1 {
	case 0:
		goto k
	case 1:
		goto e
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(R) < 2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	u = 8
	v = (t<<(uint(u)%32) | int32(uint32(t)>>(uint(u)%32))) & 65535
	if v == 65534 {
		goto l
	}
	if v != 65279 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - 2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
k:
	x = l2 + l3<<2 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = y + U&-2
	d = y
	b = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(x) <= uint32(b))|base.B2i32(uint32(g) <= uint32(d)) == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != g {
		i = d
		l = k
		n = b
		goto g
	}
	F = 0
	if base.B2i32(k&1 == F)|base.B2i32(uint32(x) <= uint32(b)) == F {
		goto n
	}
	i = g
	l = k
	n = b
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - i + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = f
	return (n - l2) >> 2
e:
	G = l2 + l3<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = H + Z&-2
	e = H
	c = l2
b:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(G) <= uint32(c))|base.B2i32(uint32(h) <= uint32(e)) == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != h {
		j = e
		p = o
		q = c
		goto h
	}
	P = 0
	if base.B2i32(o&1 == P)|base.B2i32(uint32(G) <= uint32(c)) == P {
		goto p
	}
	j = h
	p = o
	q = c
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad - j + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = f
	return (q - l2) >> 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = T - w
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	goto e
i:
	d = z
	b = b + 4
	goto a
m:
	z = d + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = V | A<<8
	switch A&252 - 216 {
	case 0:
		goto q
	default:
	case 4:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = C
	b = b + 8
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = B<<10&1047552 | E&1023 + 65536
	d = C
	b = b + 4
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto i
q:
	if uint32(g) <= uint32(z) {
		goto c
	}
	C = d + 4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = W | D<<8
	switch D&252 - 216 {
	case 0:
		goto c
	default:
		goto r
	case 4:
		goto s
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = g + 1
	l = X
	n = b + 4
	goto g
j:
	e = I
	c = c + 4
	goto b
o:
	I = e + 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	K = aa | J<<8
	switch J&252 - 216 {
	case 0:
		goto t
	default:
	case 4:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	e = L
	c = c + 8
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = K<<10&1047552 | O&1023 + 65536
	e = L
	c = c + 4
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto j
t:
	if uint32(h) <= uint32(I) {
		goto d
	}
	L = e + 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	O = ab | N<<8
	switch N&252 - 216 {
	case 0:
		goto d
	default:
		goto u
	case 4:
		goto v
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = h + 1
	p = ac
	q = c + 4
	goto h
}
func Fn20588(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, q, c, e, r, n, s, t, f, o, u, g, d, v, h, i int32
	var w, j, k, p, x int32
	l = 0
	q = *(*int32)(unsafe.Add(b, _consts[135]))
	if q == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[136]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn5033(m, c, 4, 0)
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
	s = *(*int32)(unsafe.Add(b, _consts[135]))
	base.MemoryCopy(m, e, s, n)
	j = c
	k = e
c:
	p = *(*int32)(unsafe.Add(b, _consts[137]))
	if p != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(b, _consts[138])) = j
	*(*int32)(unsafe.Add(b, _consts[137])) = k
	m.StepsLeft = a
	return
b:
	t = *(*int32)(unsafe.Add(b, _consts[139]))
	f = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	o = Fn5033(m, f, 4, 0)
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
	h = 45996192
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
	Fn4982(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, v, c, d, f, o, h, p, q, w, x, r, s, t, i int32
	var u, g, e, j, y, k, z int32
	l = l3 & 255
	m.StepsLeft = a - 1
	n = Fn5030(m, l2+2)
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
func Fn20615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, h, q, r, s, t, i, j, d, e, u, k, l, f int32
	var n, v, w, x, y, g int32
	o = m.G0
	c = o - 528
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	h = p & 7
	if h != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 4 < uint32(s-21) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if t&2 == 0 {
		goto a
	}
	i = l0 + 16
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = i
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(i+j) {
		goto e
	}
	g = e
b:
	m.G0 = c + 528
	m.StepsLeft = a
	return g
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = base.I32_div_u_s(q, h)
	g = r
	goto b
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 16
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	f = l
	n = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		g = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+8, c+16, 128, c+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w + f
	n = y
	goto f
e:
	u = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	d = d + 1
	e = e - base.B2i32(u < -64)
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn20726(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, e, l, n, f, g, o, p, h, i, q, r int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn728(m, e, 8886009, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto c
	}
	h = g
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn20727(m, l0+16, f-56, q, i, base.B2i32(h == 1))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = p
	goto d
}
func Fn20792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, s, t, c, u, j, k, l, v int32
	var e, n, w, d, x int32
	var y int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = *(*int32)(unsafe.Add(a, uint32(g+r*40)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8767551, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto b
	}
	if j&255 == 10 {
		goto g
	}
	e = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if v == 0 {
		d = l
		goto b
	}
	e = l
	goto h
}
func Fn20888(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn20820(m, c-120, 1)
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
	Fn689(m)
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
	Fn4521(m, g, 8767551, g)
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
func Fn20903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, p, B, C, q, D, E, r, F, h, G, H, s, t int32
	var I, J, i, j, K, u, k, v, d, e, L, w, N, O, x, l int32
	var y, n, o, z, P, Q, R, S, T, U, f int32
	_ = I
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-84)))
	m.StepsLeft = b - 1
	r = Fn4479(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		f = r
		goto a
	}
	h = p + E*40
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	s = H + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	i = t
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if u == -1 {
		goto c
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == l1 {
		n = k
		goto d
	}
	d = k
	e = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(L != i) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn23700(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != l1 {
		d = l
		e = y
		goto i
	}
	n = l
d:
	o = n
j:
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	f = T
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	q = 0
	m.StepsLeft = b - 1
	Fn4521(m, q, 8398785, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	I = Fn4536(m, l1)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = J
	goto h
c:
	o = 0
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = R
	goto a
}
func Fn20905(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn20785(m, l0-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4411(m, l0)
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
	Fn4982(m, d)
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
	Fn4982(m, c)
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
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn20941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, e, j, g, k, l, d, n, o, p, q, f, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 4168
	j = *(*int32)(unsafe.Add(a, uint32(c-4144)))
	g = j & 240
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn20939(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn20942(m, f, e, f, f, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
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
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
d:
	if g != 32 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn20939(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn21005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, d, e, i, q, j, r, s, t, f, g, u, k, l int32
	var v, w, x, y, z, n, A, B, C, c, D, E int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	m.StepsLeft = b - 1
	o = Fn21006(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == d {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = 9
	if q&j != j {
		f = d
		goto b
	}
	switch i - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = d
	}
b:
	g = f
c:
	if g != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	v = Fn5040(m, k+16, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if x != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	n = Fn3157(m, z, l1, l2, l3, l, v)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	c = n
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
f:
	g = 1
	goto c
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if s != 13 {
		f = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	f = base.B2i32(t == 10)
	goto b
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	g = base.B2i32(r == 10)
	goto c
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u&4 != 0 {
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4698(m, l0+56)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	B = Fn3158(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto p
}
func Fn21035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, g, c, d, k, h, l, n, o, f, p, q, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j&3840 == 256 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn20939(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p&64 != 0 {
		i = 6
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
e:
	i = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
c:
	m.StepsLeft = b
	return
b:
	g = e - -64
	m.StepsLeft = b - 1
	c = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(l)
	goto e
a:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, h, g, c)
	goto g
}
func Fn21130(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, g, h, d, p, q, r, s, t, c, i, u, v, j int32
	var w, x, k, f, y, l, z, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l0 - 24
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
e:
	k = l0 - 20
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	l = y - 1
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = l
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn4982(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn21098(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	d = s
	goto f
h:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn4698(m, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j != 0 {
		c = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn21158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, p, q, r, c, s, d, f, t int32
	var g, u, v, w int32
	_ = p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn21152(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto b
	}
	e = j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(n) <= uint32(e) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + e<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
b:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = i
	goto d
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	p = Fn524(m, o, 8708153, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == f {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4697(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn21328(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn21327(m, c)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8957437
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
	Fn689(m)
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
	Fn4521(m, 0, 8745845, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn545(m, z, n, 8578413, n)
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
	Fn21316(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21329(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn21327(m, c)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8957437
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
	Fn689(m)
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
	Fn4521(m, 0, 8745845, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn545(m, z, n, 8578413, n)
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
	Fn21316(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21379(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[149]))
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
	Fn21357(m, l0, l1)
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
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 46129364
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = p - l
	q = 46129400
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = r - 1
	goto h
}
func Fn21389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, t, u, v, w, x, o, y, d, f, p, q, g, h, i int32
	var e, r, j, k, z, l, A, s, B int32
	n = 0
	if base.B2i32(l0 == n)|base.B2i32(l1 == n) != 0 {
		goto a
	}
	c = l0 + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-2))))
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c-3))))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-5))))
	if w == 0 {
		goto e
	}
b:
	c = c - 1
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	x = Fn23713(m, c-1)
	b = m.M
	a = m.StepsLeft
	o = c + x&1073741823
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if y == 0 {
		goto a
	}
	d = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto c
	}
	q = 1
	g = d + q
	h = l1 + q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto g
	}
	j = e
	k = i
c:
	m.StepsLeft = a - 1
	z = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	l = d + z&1073741823 + 1
	if j-k == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn23713(m, l)
	b = m.M
	a = m.StepsLeft
	s = l + A&1073741823
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if B != 0 {
		d = s + 1
		goto f
	}
	goto a
h:
	m.StepsLeft = a
	return l
}
func Fn21424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, g, h, q, c, i, j, r, s, t, u, d, k, l int32
	var n, v, w, x, o int32
	e = 44644816
	if l0 == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(p) <= uint32(l1) {
		goto b
	}
	c = f + l1*40
a:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	j = 514
	if i&j != j {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s
d:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	m.StepsLeft = b - 1
	Fn21422(m, g, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = e
		goto a
	}
e:
	m.StepsLeft = b
	return 0
c:
	if i&1 != 0 {
		d = 0
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn21370(m, c, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	d = t
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto i
	}
f:
	m.StepsLeft = b - 1
	w = Fn21413(m, k, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	o = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	goto h
i:
	n = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if v == n {
		o = n
		goto j
	}
	goto f
	goto f
}
func Fn21583(m *base.Module, l0 int32, l1 int32) {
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
	Fn21357(m, l0, l1)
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
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[149]))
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
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 46129364
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = p - l
	q = 46129400
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = r - 1
	goto h
}
func Fn21704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, d, p, g, h, q, i, r, j, s, k, c, t, u int32
	var v, w, l, x, y, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if f == 0 {
		goto a
	}
	d = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 != 0 {
		goto f
	}
	g = f
g:
	m.StepsLeft = a - 1
	h = Fn21459(m, g, l1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h != 0 {
		n = h
		goto h
	}
a:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+11)))
	if r == 0 {
		goto c
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(j)
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if k == j {
		goto c
	}
	c = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if t&16 == 0 {
		goto d
	}
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(u)
	v = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if v != l1 {
		goto d
	}
	w = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(w)
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		c = l
		goto i
	}
c:
	m.StepsLeft = a - 1
	x = Fn21729(m, e, l1, 0, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = x
h:
	m.StepsLeft = a
	return n
j:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i != 0 {
		d = i
		goto e
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if p != l1 {
		goto j
	}
	g = d
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn21718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, e, n, f, g, o, p, q, r, s, t int32
	var u, h int32
	m.StepsLeft = b - 1
	d = Fn21712(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = *(*int32)(unsafe.Add(a, uint32(k+l)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(n)
	f = 16711935
	m.StepsLeft = b - 1
	g = Fn21727(m, l0, base.I32_rotr(e, int32(24))&f|base.I32_rotr(e&f, int32(8)))
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	q = p & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return h
c:
	h = 0
	goto b
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	s = r - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = t | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(u)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	if d == 16 {
		goto d
	}
	h = d
	goto b
	goto d
}
func Fn21887(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn21377(m, l0, base.I64_extend_i32_u(e)+1)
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
	t = int32(*(*int8)(unsafe.Add(b, uint32(j)+uint32(_consts[150]))))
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
func Fn22057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, p, q, r, g, e, h, s, t, f int32
	var d, u, v, w int32
	_, _ = l, q
	i = m.G0
	c = i - 32
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&128 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		e = g
		goto b
	}
	f = g
	d = 0
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f)+83)))
	if u == 0 {
		goto g
	}
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn21358(m, f, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	h = 0
	m.StepsLeft = a - 1
	s = Fn21947(m, e, l1, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = e
	d = s
	goto f
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 14132
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 14133
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(k)
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	l = Fn21515(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = p
		goto b
	}
h:
	m.StepsLeft = a - 1
	q = Fn22103(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn21927(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, d, r, k, e, l, n, g, s, h, t, u, v, w, f int32
	var i, o, x, j int32
	var p int64
	c = 0
	if l1 == c {
		j = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn21377(m, l0, base.I64_extend_i32_u(q<<2+4))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		j = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if 0 < k {
		goto d
	}
e:
	j = d
b:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	e = 4
	l = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if g == n {
		i = n
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn23713(m, g)
	b = m.M
	a = m.StepsLeft
	h = s + 1
	p = base.I64_extend_i32_u(h)
	if l0 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn21363(m, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
h:
	if f == 0 {
		i = 0
		goto c
	}
	if h != 0 {
		goto i
	}
j:
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(e+d))) = i
	o = l + 1
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o < x {
		e = e + 4
		l = o
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	t = Fn21377(m, l0, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto h
i:
	base.MemoryCopy(m, f, g, h)
	goto j
}
func Fn22134(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22245(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[149]))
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
	Fn21357(m, c, l0)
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
	l = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 46129364
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = q - n
	r = 46129400
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = s - 1
	goto f
}
func Fn22291(m *base.Module, l0 int32) {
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
	n = Fn21498(m, l0, 0)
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
	Fn21419(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn22331(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, c, d, o, p, q, r, e, s, t, u int32
	var h, i int64
	var f float64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= j {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = n
e:
	if c == 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 2 <= i {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if s&144 != 0 {
		goto g
	}
b:
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	k = Fn21498(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto e
	}
c:
	m.StepsLeft = b
	return
f:
	f = base.F64_div(base.F64_convert_i64_s(h), base.F64_convert_i64_u(i-1))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if o&144 != 0 {
		goto h
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(q)
i:
	if base.F64_ne(f, f) != 0 {
		goto a
	}
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(r)
	*(*float64)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn21419(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto i
g:
	m.StepsLeft = b - 1
	Fn21419(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn22378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _ = i, p, r
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 <= 0 {
		goto b
	}
	if l1&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn22368(m, l0, l1, l2, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8731973
	m.StepsLeft = a - 1
	d = Fn21382(m, 8470277, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn21418(m, h, d, -1, e, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[145]))
	if k != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 46129364
	q = *(*int32)(unsafe.Add(b, _consts[147]))
	*(*int32)(unsafe.Add(b, _consts[147])) = q - n
	r = 46129400
	s = *(*int32)(unsafe.Add(b, _consts[148]))
	*(*int32)(unsafe.Add(b, _consts[148])) = s - 1
	goto e
}
func Fn22762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, e, f, o, p, g, q, r, s, h, i, t int32
	var d, u int32
	var v int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n-16)))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = h + 4
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+t<<3) <= uint32(d) {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	Fn22760(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = d + 8
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		goto g
	}
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4521(m, g, 8459948, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[151]))
	if o == p {
		goto a
	}
	goto c
	goto c
}
func Fn22934(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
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
	o = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn22978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, h, o, p, q, i, f, d, g, r, e, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if c != p {
		goto d
	}
	i = l0
e:
	f = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		f = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8756304, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	i = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn23137(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn728(m, l, 8478847, b)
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
	u = Fn5589(m, j, s, t)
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
	Fn4521(m, f, 8745873, f)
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
	i = Fn5592(m, q)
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
func Fn23145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, q, d, h, i, e, r, j, k, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8799485, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if q == 3 {
		goto b
	}
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8745873, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn23127(m, d, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn23135(m, d, k, l1, 2, 0, t, u)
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
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn23147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, d, h, i, e, q, j, k, r, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8799485, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8745873, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn23127(m, d, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if s == 3 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn23135(m, d, k, l1, 3, 0, t, u)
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
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn23216(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn23213(m, l0+16)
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
	c = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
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
	n = *(*int32)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[154])))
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
func Fn23278(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	j = Fn728(m, h, 8796301, b)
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
	s = Fn23279(m, d-280, p, q, r)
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
	Fn4521(m, e, 8400527, e)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, f, d, e, o, h, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn728(m, j, 8621711, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) <= 101 {
		goto c
	}
	f = 8567535
d:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(p)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[156])))
	f = n
	goto d
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn23381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, c, h, f, i, j, k, d, l int32
	e = 0
	g = m.G0
	c = g - 336
	m.G0 = c
	h = 46131600
	base.MemoryCopy(m, h, int32(10686980), int32(104))
	*(*int32)(unsafe.Add(a, _consts[157])) = 15213
	*(*int32)(unsafe.Add(a, _consts[158])) = 8
	*(*int32)(unsafe.Add(a, _consts[159])) = e
	f = c + 4
	base.MemoryFill(m, f, e, int32(332))
	i = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8539707, 9, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 44706832
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	d = Fn781(m, f, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[161])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+252)) = 15214
		*(*int32)(unsafe.Add(a, uint32(d)+240)) = 46131600
		m.G0 = c + 336
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn23384(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, d, f, t, g, h, i int32
	var j int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	p = Fn729(m, l, e, 8799438, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if d == 0 {
		goto e
	}
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	i = base.B2i32(d == g) | base.B2i32(uint32(h) < uint32(g))
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
f:
	if i != 0 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	f = 0
	m.StepsLeft = c - 1
	Fn4521(m, f, 8459385, f)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	j = 2
	goto h
}
func Fn23445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, h, c, f, d, l, e, n, i, o, p, q, r, j int32
	_ = q
	g = 0
	k = m.G0
	h = 16
	c = k - h
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	d = Fn3211(m, f+h, 8797458, l1|65536, c+12, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 15287
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15288
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15289
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn3180(m, d, i, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = g
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	j = -1
	goto c
}
func Fn23465(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, F, c, f, G, H, Y, Z, k, I, aa, ab, l, J, ac, ad int32
	var K, L, ae, af, N, ag, O, P, d, Q, e, n, R, o, p, q int32
	var g, S, r, s, t, T, u, v, w, h, U, x, y, z, V, A int32
	var B, C, i, W, D, E, j, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _ = ah, aj, al, an, ap
	if l1 == 1 {
		goto h
	}
i:
	F = 20
j:
	c = *(*int32)(unsafe.Add(b, uint32(F+l0)))
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if G == 2 {
		goto k
	}
	k = G
l:
	if k == 3 {
		goto m
	}
	l = k
n:
	if l == 4 {
		goto o
	}
	K = l
p:
	if K != 6 {
		goto c
	}
	L = 6
	m.StepsLeft = a - 1
	ae = Fn4747(m, c+16, L, 8525313, L)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 6 {
		goto c
	}
	N = 6
	m.StepsLeft = a - 1
	ag = Fn4747(m, c+16, N, 8422656, N)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
c:
	m.StepsLeft = a - 1
	O = Fn23689(m, c+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(O&255) {
		goto r
	}
	P = O
s:
	d = P
a:
	Q = 1
	e = *(*int32)(unsafe.Add(b, _consts[162]))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if base.B2i32(n == 0)|base.B2i32(n != R) != 0 {
		r = n
		s = R
		goto d
	}
	o = e + 1
	p = 8627941
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if g == 0 {
		r = g
		s = q
		goto d
	}
	S = 1
	if g == q {
		o = o + S
		p = p + S
		goto t
	}
	r = g
	s = q
d:
	if r-s == 0 {
		j = Q
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	T = int32(*(*uint8)(unsafe.Add(b, _consts[164])))
	if base.B2i32(t == 0)|base.B2i32(t != T) != 0 {
		x = t
		y = T
		goto f
	}
	u = e + 1
	v = 8628677
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto f
	}
	U = 1
	if h == w {
		u = u + U
		v = v + U
		goto u
	}
	x = h
	y = w
f:
	if x-y == 0 {
		j = Q
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[165])))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto g
	}
	A = e + 1
	B = 8651440
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if i == 0 {
		D = i
		E = C
		goto g
	}
	W = 1
	if i == C {
		A = A + W
		B = B + W
		goto v
	}
	D = i
	E = C
g:
	j = base.B2i32(D-E == 0)
e:
	switch d&255 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	m.StepsLeft = a - 1
	ap = Fn1327(m, 8654437, 3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = a
	return
h:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if X != 0 {
		F = 24
		goto j
	}
	goto i
k:
	H = 2
	m.StepsLeft = a - 1
	Y = Fn4747(m, c+16, H, 8591684, H)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = Z
	goto l
m:
	I = 3
	m.StepsLeft = a - 1
	aa = Fn4747(m, c+16, I, 8496781, I)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = ab
	goto n
o:
	J = 4
	m.StepsLeft = a - 1
	ac = Fn4747(m, c+16, J, 8660671, J)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = ad
	goto p
q:
	d = 2
	goto a
r:
	P = 1
	goto s
w:
	if j != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	an = Fn1327(m, 8602902, 2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = a
	return
x:
	if j != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aj = Fn1327(m, 8602902, 2)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.StepsLeft = a
	return
z:
	m.StepsLeft = a - 1
	ah = Fn1327(m, 8840312, 6)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	al = Fn1327(m, 8817050, 6)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn23473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn23443(m, 0, p, 8998416, c)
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
	e = 8746765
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
func Fn23477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn347(m, l1, z)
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
	Fn4515(m, 2, 8954235, 0)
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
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
	Fn4515(m, 2, 8788383, g)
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
func Fn23686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn23769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn715(m, e, c+12, 1)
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
	Fn698(m, i, 8958705, 0)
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
	Fn691(m, k, n, o, o, l)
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
	Fn1028(m, l1, p, (d-p*l3)*l2)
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
	Fn690(m, g, g)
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
func Fn23771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	t = Fn715(m, e, c+12, 1)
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
	Fn698(m, i, 8958705, 0)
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
	Fn691(m, k, n, o, o, l)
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
	Fn1028(m, l1, d*l2, 0)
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
	Fn690(m, g, g)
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
	Fn1026(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn23706(m, 8681582, k)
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
	z = Fn23706(m, 8677628, p)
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
	Fn11758(m, A, 9059171, 0)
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
	C = Fn6737(m, h, i, 0, s)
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
	Fn11758(m, F, 9059171, t)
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
	w = Fn6722(m, f, l0+l2)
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
func Fn23826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, f, k, g, r, s, t, l, c, n, u, v, w int32
	var x, y, o, z, A, B, C, D, p, q, h, E, F int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = l2 - l1
	e = l1
	d = i
	f = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		l = d
		goto a
	}
	g = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))))
	if s == t {
		e = e + g
		d = d + g
		f = f - g
		goto b
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
g:
	m.StepsLeft = b
	return l2
a:
	c = l
	goto d
c:
	l = i + j
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(n)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn12644(m, n, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, x, l1, 19)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		z = *(*int32)(unsafe.Add(a, uint32(o)+44))
		*(*int32)(unsafe.Add(a, uint32(o)+44)) = z | 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8161
		m.StepsLeft = b
		return l1
	}
h:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = l1 + (c - D)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	if l4 != 37 {
		goto i
	}
	q = 0
j:
	if 36 < uint32(l4) {
		goto k
	}
	h = l4*40 + 11103920
l:
	if h == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	m.StepsLeft = b
	return p + 1
i:
	q = l4
	goto j
k:
	h = q
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto g
}
func Fn23843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn13736(m, f, l1, l4)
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
	i = Fn13642(m, l0, c+16, c+12)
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
	j = Fn13733(m, d, 333319, l3)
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
func Fn23867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, f, c, i, j, d, k, e, o, l, p, g int32
	h = 0
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if h < n {
		g = h
		goto b
	}
	if l1 < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 <= f {
		g = 1
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = 0
	if base.B2i32(c <= i)|base.B2i32(l1 <= c) == i {
		goto c
	}
	if 1073741824 <= f {
		goto a
	}
	j = f << 1
	if l1 < j {
		goto d
	}
	d = l1
e:
	if d < c {
		goto f
	}
	k = c
g:
	if 0 < c {
		goto h
	}
	e = d
i:
	if l4 <= e {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn15494(m, o, e<<(uint(l3)%32))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto j
	}
	if l == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	g = 1
b:
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 15
	m.StepsLeft = a
	return 0
d:
	d = j
	goto e
f:
	k = d
	goto g
h:
	e = k
	goto i
j:
	m.StepsLeft = a
	return 0
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
}
func Fn23877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[167]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[167]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13368
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[168]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[167]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[167]))))
	return h & l1
}
func Fn23902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	n = Fn16184(m, k, l, l5, d, l1, c+8, c+12)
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
	Fn15590(m, l2)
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
	Fn18812(m, l0+212, l5, 0, l1, l2)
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
	u = Fn15604(m, l2, e, g, n, 0, q)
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
	x = Fn18817(m, l0, l4, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
