package p123

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p117"
	"math"
	"unsafe"
)

func Fn220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn4603(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4557(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn4603(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn276(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, q, r, s, h, t, i, j, u, v, e, w, x int32
	var f, g, y, c, z, A, B, C, D, k, E, F, G, H, l int32
	_ = G
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(t+h)))
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	u = Fn730(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = x
	g = w * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	G = Fn4605(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	f = f + l
	g = g - l
	goto j
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	e = d + 132
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	C = Fn3254(m, c, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	goto f
	goto f
}
func Fn298(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8762024
		goto a
	default:
	case 3:
		goto e
	}
	f = 8774621
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn4523(m, v, 8523913, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		goto g
	}
	if i&2 != 0 {
		goto h
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 == 10 {
		goto i
	}
	h = g
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	f = 8576202
	goto a
h:
	f = 8536808
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
	goto j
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
	n = *(*int32)(unsafe.Add(b, _consts[2]))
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
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(b, _consts[2])) = o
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
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[4])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[4]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, g, x, y, c, h, j, e, z, A, B, k int32
	var f, l, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn4561(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = y
	h = x
	j = i
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B
	f = A
	l = e
	n = c + 24
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	if o == 10 {
		goto g
	}
	d = c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn4603(m, p, k, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = F
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto k
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
a:
	c = n
	h = h - 1
	j = f
	e = l
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	k = e
	f = j
	l = e + 1
	n = c + 16
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4592(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = D
	goto j
k:
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn462(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, j, d, H, k, I, l, J, K, L, n, N int32
	var o, O, P, e, Q, p, f, R, q, S, r, T, U, s, V, W int32
	var X, t, g, Y, u, Z, v, aa, ab, ac, w, ad, x, ae, af, h int32
	var y, ag, z, i, ah, A, ai, B, aj, ak, C, al, am int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if j != d {
		goto d
	}
	l = d
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	m.StepsLeft = b - 1
	n = Fn816(m, l, J, L, 1, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 10 {
		goto f
	}
	e = o
g:
	if base.B2i32(e == 1)|base.B2i32(e == 6) == 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	if t != g {
		goto j
	}
	v = g
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	m.StepsLeft = b - 1
	w = Fn816(m, v, aa, ac, 1, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 10 {
		goto l
	}
	h = x
m:
	y = 1
	if y<<(uint(h)%32)&80|base.B2i32(h == y) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if z != i {
		goto n
	}
	B = i
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn810(m, B, aj, C+16, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	H = Fn4771(m, j, d)
	a = m.M
	b = m.StepsLeft
	if H&1 != 0 {
		goto p
	}
	k = 57529428
q:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto e
p:
	k = 57529304
	goto q
f:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	e = P
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if p != f {
		goto r
	}
	r = f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(U)+112))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn810(m, r, T, s+16, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
r:
	m.StepsLeft = b - 1
	R = Fn4771(m, p, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto t
	}
	q = 57529428
u:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto s
t:
	q = 57529304
	goto u
j:
	m.StepsLeft = b - 1
	Y = Fn4771(m, t, g)
	a = m.M
	b = m.StepsLeft
	if Y&1 != 0 {
		goto v
	}
	u = 57529428
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z
	goto k
v:
	u = 57529304
	goto w
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	h = af
	goto m
n:
	m.StepsLeft = b - 1
	ah = Fn4771(m, z, i)
	a = m.M
	b = m.StepsLeft
	if ah&1 != 0 {
		goto x
	}
	A = 57529428
y:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai
	goto o
x:
	A = 57529304
	goto y
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, q, e, r, s, t, f, u, g, v, h, w, x, y, o int32
	var i, z, A, B, j, C, k, D, l, E, F, G, n, p, H, I int32
	_, _ = w, E
	c = l2 + 12
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(d) < uint32(q)) {
		m.StepsLeft = b
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(v) {
		o = f
		i = g
		goto e
	}
	h = g
f:
	m.StepsLeft = b - 1
	w = Fn5065(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = y
	i = h
e:
	z = 123
	*(*uint8)(unsafe.Add(a, uint32(o+i+15))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	m.StepsLeft = b - 1
	Fn625(m, l0, e, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(D) {
		n = k
		p = j
		goto h
	}
	l = k
i:
	m.StepsLeft = b - 1
	E = Fn5065(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l
	p = G
h:
	H = 125
	*(*uint8)(unsafe.Add(a, uint32(n+p+15))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
j:
	c = c + 4
	d = d + 1
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn639(m, l0, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	goto f
g:
	l = 1
	goto i
}
func Fn647(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, v, p, j, w, x, k int32
	var y, l, z, A, n, B, e, C, D, E, o, f, F int32
	_, _ = t, C
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(q) {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	d = d + 1
	goto e
b:
	m.StepsLeft = b - 1
	C = Fn5065(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = E
	f = e
	goto a
d:
	e = 1
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(B) {
		o = c
		f = n
		goto a
	}
	e = n
	goto b
g:
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto i
	}
	i = h
j:
	m.StepsLeft = b - 1
	t = Fn5065(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = v
	j = i
i:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) <= uint32(l) {
		e = l
		goto b
	}
	o = k
	f = l
	goto a
h:
	i = 1
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, k, c, l, B, C, n, o, D, p, d, E, F, q, r int32
	var i, j, s, t, G, H, u, g, v, h, w, I, x, y, J, K int32
	var L, z, f int32
	A = m.G0
	e = A - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l3 == 0 {
		goto d
	}
	l = 1
	if k != l {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	f = l
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
d:
	switch k - 6 {
	case 0:
		goto e
	default:
	case 2:
		goto h
	}
i:
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	if l3 != 0 {
		goto j
	}
	o = 30
k:
	m.StepsLeft = a - 1
	Fn696(m, l2, o, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = n
	goto b
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3263(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if c != 0 {
		goto l
	}
	x = d
m:
	if x != 0 {
		goto f
	}
	if l3 != 0 {
		goto n
	}
	y = 30
o:
	m.StepsLeft = a - 1
	Fn696(m, l2, y, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn708(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	o = 31
	goto k
f:
	f = 1
	goto b
g:
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(e))) = K
	m.StepsLeft = a - 1
	Fn697(m, l2, 8604535, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	f = z
	goto b
l:
	if d == 0 {
		goto g
	}
	if d == c {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if F&1 != 0 {
		goto p
	}
	u = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(g == c)
	if g == c {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto q
	}
	h = v
c:
	w = h
r:
	if w == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = I
	goto m
p:
	q = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if q == 0 {
		goto s
	}
	r = q + 1
	i = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		h = t
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+i)))
	if H != c {
		r = j
		i = i + 4
		goto t
	}
	h = t
	goto c
s:
	w = 0
	goto r
n:
	y = 31
	goto o
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, h, j, k, l, n, f, g, o, p, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4517(m, l3, 8472086, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 2
	if l0<<1+2 == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(j)>>(uint(e)%32))&768 == 0 {
		e = h
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4517(m, l3, 8736244, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn4517(m, l3, 8443243, d+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn4517(m, l3, 8472622, d+-32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn934(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, v, c, w, x, o, p, y, d, q, z, A, r, s int32
	var t, B, e, f, g, h, C, i, j, D, E, u int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn708(m, c, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	e = 9
	f = c
	g = 4
	h = o
d:
	m.StepsLeft = a - 1
	Fn691(m, e, h, 0, g, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn932(m, d+16, z, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	i = base.B2i32(t != 0)
	goto b
e:
	i = 0
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	Fn690(m, n, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = n
		f = k
		g = 0
		h = k
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l == q {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch A - 2 {
	case 0:
		goto e
	case 1:
		i = q
		goto b
	default:
	}
	r = 2
	s = l0 - -64
	m.StepsLeft = a - 1
	t = Fn712(m, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 2 {
		goto i
	}
	e = 9
	f = s
	g = r
	h = 2
	goto d
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if E&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a
	return
j:
	u = 6
	goto k
}
func Fn1094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, t, u int32
	var V, W, X, v, w, x, y, g, z, A, h, i, j, e, B, k int32
	var l, C, Y, D, Z, E, n, F, G, o, p, q, f, H, r, s int32
	var aa, ab int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
a:
	m.StepsLeft = b - 1
	P = Fn4487(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if R == 1 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Fn4523(m, T, 8476652, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
h:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(c-t)))
	V = *(*int32)(unsafe.Add(a, uint32(d-t)))
	if u != V {
		goto i
	}
	switch u - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	v = 16
	aa = *(*int64)(unsafe.Add(a, uint32(c-v)))
	ab = *(*int64)(unsafe.Add(a, uint32(d-v)))
	m.StepsLeft = b
	return base.B2i32(aa != ab)
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if S != 0 {
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn4523(m, W, 8476593, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	C = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c-C)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d-C)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	G = 1
	o = D + G
	p = E + G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	H = 1
	if f == q {
		o = o + H
		p = p + H
		goto l
	}
	r = f
	s = q
c:
	m.StepsLeft = b
	return base.B2i32(r-s != 0)
j:
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(c-w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-w)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	A = 1
	h = x + A
	i = y + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto d
	}
	B = 1
	if e == j {
		h = h + B
		i = i + B
		goto m
	}
	k = e
	l = j
d:
	m.StepsLeft = b
	return base.B2i32(k-l != 0)
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, w, c, x, l, y, j, z, A, n, o, B, p, d, C, q int32
	var r, D, E, k, s, F, t, G, e, f, g, h, H, u, v, I int32
	var J, K, L int32
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	j = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, j, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	e = j
	f = n
	g = 4
	h = 9
b:
	m.StepsLeft = a - 1
	Fn691(m, h, f, 0, g, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	u = *(*int32)(unsafe.Add(b, _consts[9]))
	if u != 0 {
		goto h
	}
	v = 9507956
i:
	m.StepsLeft = a - 1
	I = Fn1069(m, p+16, t, c+12, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1176(m, l1, I, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
d:
	l = 2
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = i
		f = i
		g = i
		h = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 6 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	k = E
k:
	s = 16
	F = *(*int32)(unsafe.Add(b, uint32(k)+12))
	t = k + s
	m.StepsLeft = a - 1
	G = Fn24553(m, t)
	b = m.M
	a = m.StepsLeft
	if F == G {
		goto g
	}
	e = d
	f = 2
	g = s
	h = 9
	goto b
e:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	p = A
	goto c
j:
	q = 2
	m.StepsLeft = a - 1
	r = Fn708(m, d, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		k = r
		goto k
	}
	e = d
	f = q
	g = 16
	h = 9
	goto b
h:
	v = u
	goto i
}
func Fn1227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, j, k, g, l, n, o, d, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	var E, F float64
	h = m.G0
	f = 16
	c = h - f
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	l = Fn729(m, i, g, 8862314, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-20)))
	if s != 3 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = d - 16
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn745(m, l1, 8732612, 12, v+104)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*float64)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn743(m, l1, 8719492, 8, E)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	Fn743(m, l1, 8719514, 9, F)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	Fn745(m, l1, 8473017, 8, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = l0 + f
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1154(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, w, j, x, d, y, z, k, l, A, n, o, p int32
	var q, B, e, C, f, r, s, D, t, g, E, F, u, G, H, I int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != i {
		goto d
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, d, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = 9
	o = d
	p = k
	q = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	r = *(*int32)(unsafe.Add(b, _consts[9]))
	if r != 0 {
		goto g
	}
	s = 9507956
h:
	D = m.G0
	t = 16
	g = D - t
	m.G0 = g
	m.StepsLeft = a - 1
	E = Fn965(m, g+12, f, s)
	b = m.M
	a = m.StepsLeft
	m.G0 = g + t
	if E == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, _consts[11]))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	H = Fn5042(m, f, C)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[11])) = H
	goto c
d:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	e = z
	goto b
g:
	s = r
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn24279(m, 0, 8, 8752582, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = a - 1
	Fn4984(m, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[11])) = 0
	goto k
}
func Fn1341(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, A, e, g, U, V, W, X, c, B, Y, Z, n, o, aa, C int32
	var p, D, h, i, ab, E, ac, ad, F, q, G, r, s, H, ae, af int32
	var ag, ah, ai, d, I, aj, ak, t, u, al, J, v, K, j, k, am int32
	var L, an, ao, N, w, O, x, y, P, ap, aq, l, z, ar, Q, as int32
	var at, au, av, R, aw, ax, S, f int32
	_, _, _, _ = X, Y, ai, aj
	T = m.G0
	A = 16
	e = T - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	g = -1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if U&A == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn1328(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V|base.B2i32(l0 == 0) != 0 {
		f = g
		goto a
	}
	X = 57531216
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto k
	}
	n = B
l:
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if C == -1 {
		goto c
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == c {
		r = p
		goto d
	}
	h = p
	i = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ab != n) != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != ac {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn24540(m, i+16, c+16, E)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = h
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto c
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != c {
		h = q
		i = G
		goto m
	}
	r = q
d:
	s = r
n:
	if s != 0 {
		goto o
	}
p:
	ai = 57531260
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto q
	}
	t = I
r:
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	J = *(*int32)(unsafe.Add(a, uint32(u+(al|t)<<2)))
	if J == -1 {
		goto f
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == d {
		x = v
		goto g
	}
	j = v
	k = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(am != t) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != an {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn24540(m, k+16, d+16, L)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		x = j
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto f
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != d {
		j = w
		k = O
		goto s
	}
	x = w
g:
	y = x
t:
	if y == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = aq
	z = ap << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ar != 0 {
		goto v
	}
j:
	R = 16
	l = l + R
	z = z - R
	goto u
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Y = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto l
c:
	s = 0
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, H+16, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		f = g
		goto a
	}
	goto p
i:
	m.StepsLeft = b - 1
	aw = Fn432(m, 57531136, e+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[17])) = S
	f = 0
	goto a
q:
	m.StepsLeft = b - 1
	aj = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ak
	goto r
f:
	y = 0
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, Q+16, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		f = g
		goto a
	}
	goto j
	goto j
}
func Fn1355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, c, h, f, r, i, s, t, u, g int32
	var j, v, w, x int32
	var e int64
	_ = s
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o == 0 {
		goto e
	}
	q = m.G0
	c = q - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if f == 0 {
		g = h
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&16 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = c + 12
	m.StepsLeft = b - 1
	s = Fn1330(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1331(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn24279(m, 8618912, 8, 8674070, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 16
	m.StepsLeft = b - 1
	Fn24279(m, 8618912, 8, 8990951, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1416(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, f, h, e, i, g, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _, _, _, _, _ = l, q, t, v, y, A, C, F
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	k = *(*int32)(unsafe.Add(b, _consts[18]))
	if k == 0 {
		goto d
	}
e:
	f = 0
	if f < l0 {
		goto f
	}
	h = f
g:
	e = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != h {
		goto i
	}
	E = *(*int32)(unsafe.Add(b, _consts[18]))
	if E == 0 {
		goto j
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	l = Fn1327(m, 8925116, 14)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	h = l0
	goto g
i:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i + 4
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if g != 0 {
		goto k
	}
l:
	d = 9035021
m:
	p = *(*int32)(unsafe.Add(b, _consts[18]))
	if p == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	x = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn1327(m, d, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < l0-1 {
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn1327(m, 9076877, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = e + 1
	goto h
k:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o != 0 {
		d = g
		goto m
	}
	goto l
n:
	m.StepsLeft = a - 1
	q = Fn1327(m, 8909672, 4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn1327(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1327(m, 8909677, 5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = a - 1
	A = Fn1327(m, 9032314, 4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = a - 1
	F = Fn1327(m, 9060256, 6)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, s, i, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, f, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	u = Fn719(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 22
g:
	m.StepsLeft = b - 1
	Fn691(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		p = f >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = f ^ p - p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn1503(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, L, s, N, t, l, O, u, P, v, w, x, y, Q, z, i int32
	var R, n, d, g, b, A, B, j, C, D, E, e, F, G, o, H float64
	var p, f, I, k, J, S, T, q float64
	var h, K int64
	r = 1
	L = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if L != r {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if O == 5 {
		goto i
	}
	u = 1
	m.StepsLeft = a - 1
	n = Fn718(m, l, u)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto c
	}
	v = u
	w = l
	x = 9
	y = 20
j:
	m.StepsLeft = a - 1
	Fn691(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & 2047
	if uint32(z) <= 1023 {
		goto k
	}
	if uint32(z) <= 1048 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn24468(m, d)
	c = m.M
	a = m.StepsLeft
	q = base.F64_add(T, float64(0.6931471805599453))
d:
	*(*float64)(unsafe.Add(c, uint32(l1))) = q
	m.StepsLeft = a
	return
h:
	s = 1
	m.StepsLeft = a - 1
	Fn690(m, s, s)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto j
	}
b:
	m.StepsLeft = a
	return
i:
	R = *(*float64)(unsafe.Add(c, uint32(l)))
	d = R
	goto c
k:
	g = base.F64_add(d, float64(-1))
	b = base.F64_add(g, base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_add(g, g))))
	A = float64(0)
	h = base.I64_reinterpret_f64(b)
	if h <= 4601133429810003967 {
		goto m
	}
	if uint64(h) <= 9218868437227405311 {
		goto e
	}
	k = b
a:
	q = k
	goto d
f:
	k = I
	goto a
g:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	H = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	I = base.F64_add(base.F64_mul(F, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(H, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), G), H)))
	goto f
e:
	B = float64(1)
	j = base.F64_add(b, B)
	K = base.I64_reinterpret_f64(j)
	i = base.I32_wrap_i64(int64(uint64(K)>>32)) + 614242
	if 1074790399 < uint32(i) {
		goto n
	}
	C = base.F64_sub(b, base.F64_add(j, float64(-1)))
o:
	if uint32(i) <= 1129316351 {
		goto p
	}
	D = float64(0)
q:
	E = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	F = E
	G = base.F64_add(base.F64_mul(E, float64(1.9082149292705877e-10)), D)
	goto g
m:
	if 13830554455654793216 <= uint64(h) {
		goto r
	}
	if uint32(base.I32_wrap_i64(int64(uint64(h)>>31))) < 2034237440 {
		goto s
	}
	if 13822319959671308288 <= uint64(h) {
		goto e
	}
	e = b
	F = A
	G = A
	goto g
r:
	if base.F64_eq(b, float64(-1)) != 0 {
		I = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	k = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
s:
	k = b
	goto a
n:
	C = base.F64_add(base.F64_sub(b, j), B)
	goto o
p:
	D = base.F64_div(C, j)
	goto q
l:
	J = float64(-1)
	m.StepsLeft = a - 1
	S = Fn24468(m, base.F64_add(base.F64_add(d, d), base.F64_div(J, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), J))))))
	c = m.M
	a = m.StepsLeft
	q = S
	goto d
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4756(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l2
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l2
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l1
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4756(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l1
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l2
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, b, i, c, j, k, l, q, u, v int32
	var r, w, s, t int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f == 45 {
		goto d
	}
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto a
	}
	h = l0 + 1
	g = n
a:
	o = h - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto e
	}
	i = 0
	j = 0
	l = p
	b = i
	c = j
	k = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((k-48)&255) <= 9 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	if 10 < b {
		goto b
	}
	if b == 10 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto c
	}
b:
	r = 0
	m.StepsLeft = a - 1
	Fn24279(m, r, 2, 8716067, r)
	d = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if f == 45 {
		goto l
	}
	s = 2147483647
m:
	m.StepsLeft = a
	return s
d:
	h = l0 + 1
	g = -2147483648
	goto a
g:
	q = 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b+e+q))))
	i = b + q
	j = c*10 + k - 48
	l = u
	b = i
	c = j
	k = l
	goto f
h:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b + e
	goto i
c:
	if f == 45 {
		goto n
	}
	t = c
o:
	m.StepsLeft = a
	return t
j:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(uint32(g) < uint32(c))|base.B2i32(50 < uint32(v)) != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = a
	return 0
l:
	s = -2147483648
	goto m
n:
	t = 0 - c
	goto o
}
func Fn2219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, c, n, f, o, p, q, r, s, t, i, u, e, v int32
	var w, x, y, j, z, A, k, B, g int32
	var C int64
	l = m.G0
	d = l - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn3260(m, p, c, d+16, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q == e {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j != 7 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2220(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn4700(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn3110(m, l0, 0, 2, 1, 39, 9026748, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	goto c
e:
	if j != 0 {
		k = e
		goto f
	}
	g = e
	goto c
}
func Fn2242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, e, f, b, h, i, j, k, v, l, n, w, o, x, y, z int32
	var A, p, q, r, g, s, t, B, d int32
	u = m.G0
	e = u - 16
	m.G0 = e
	f = -1
	if l2 != 4097 {
		d = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		d = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if i != 0 {
		goto c
	}
	j = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if uint32(h) < uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn4984(m, t)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = f
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
c:
	j = 76
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto f
	}
	o = h
g:
	x = *(*int32)(unsafe.Add(a, uint32(v+o<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	Fn2243(m, b, x, y&1, e+12)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 1
	p = 4095
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	r = Fn24553(m, q)
	a = m.M
	c = m.StepsLeft
	if uint32(p) <= uint32(r) {
		goto h
	}
	g = r
i:
	if g != 0 {
		goto j
	}
k:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(s)
	d = 4097
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l != 0 {
		goto l
	}
	n = b + 48
m:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	o = w
	goto g
l:
	n = l + h<<2
	goto m
b:
	m.StepsLeft = c
	return 0
h:
	g = p
	goto i
j:
	base.MemoryCopy(m, l1, q, g)
	goto k
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, r, s, j, h, k, C, l, t, u, D, E, v int32
	var F, n, w, G, o, x, y, H, z, I, A, a, B, b, p, q int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if uint32(i) <= uint32(g) {
		goto e
	}
	t = l0 + f
	u = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if u != 37 {
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	E = int32(*(*int8)(unsafe.Add(c, uint32(t+1))))
	v = (E - 48) & 255
	if uint32(v) <= 54 {
		goto g
	}
	n = 0
h:
	w = (D - 48) & 255
	if uint32(w) <= 54 {
		goto i
	}
	o = 0
j:
	x = n<<4 + o
	y = x - 45
	if uint32(y) <= 81 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		goto m
	}
	I = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(I)
	switch n {
	case 0:
		A = 48
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
	}
	A = 70
n:
	a = A
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch o {
	case 0:
		B = 48
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	default:
	}
	B = 70
C:
	b = B
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	p = g
	q = d + 3
c:
	f = p + 1
	d = q
	goto d
R:
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	r = i - f
	if uint32(r) <= uint32(i) {
		goto S
	}
	s = 0
T:
	j = l0 + f
	h = d
	k = s
U:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if k == 0 {
		goto R
	}
	C = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(C)
	l = 1
	j = j + l
	h = h + l
	k = k - l
	goto U
S:
	s = r
	goto T
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(u)
	p = f
	q = d + 1
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[22]))))
	n = F
	goto h
i:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(w)+uint32(_consts[22]))))
	o = G
	goto j
k:
	H = *(*int32)(unsafe.Add(c, uint32(y<<2)+uint32(_consts[23])))
	z = H
	goto l
m:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(x)
	p = g
	q = d + 1
	goto c
B:
	a = 69
	goto a
A:
	a = 68
	goto a
z:
	a = 67
	goto a
y:
	a = 66
	goto a
x:
	a = 65
	goto a
w:
	a = 57
	goto a
v:
	a = 56
	goto a
u:
	a = 55
	goto a
t:
	a = 54
	goto a
s:
	a = 53
	goto a
r:
	a = 52
	goto a
q:
	a = 51
	goto a
p:
	a = 50
	goto a
o:
	a = 49
	goto a
Q:
	b = 69
	goto b
P:
	b = 68
	goto b
O:
	b = 67
	goto b
N:
	b = 66
	goto b
M:
	b = 65
	goto b
L:
	b = 57
	goto b
K:
	b = 56
	goto b
J:
	b = 55
	goto b
I:
	b = 54
	goto b
H:
	b = 53
	goto b
G:
	b = 52
	goto b
F:
	b = 51
	goto b
E:
	b = 50
	goto b
D:
	b = 49
	goto b
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto b
	}
	if uint32(l3-65377) <= 62 {
		goto d
	}
	h = 1
	if l3 == 165 {
		goto e
	}
	if l3 != 8722 {
		goto f
	}
	i = 65293
g:
	m.StepsLeft = b - 1
	j = Fn2424(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto h
	}
	k = j
i:
	e = k & 65535
	if e == 65535 {
		goto j
	}
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto l
	}
	o = 193
m:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto n
	}
	s = 65
o:
	c = l
	d = s + r
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
	g = c
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
b:
	c = 1
	d = t
	goto a
d:
	t = l3 - -64
	goto b
e:
	c = h
	d = 92
	goto a
f:
	if l3 != 8254 {
		i = l3
		goto g
	}
	c = h
	d = 126
	goto a
h:
	k = -1
	goto i
j:
	g = 255
	goto c
k:
	g = 254
	goto c
l:
	o = 129
	goto m
n:
	s = 64
	goto o
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, f, k, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if l2 != c {
		f = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - 1
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o
	k = i
	goto b
e:
	return d
}
func Fn2692(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, A, j, e, c, B, p, q, k, l, r, s, C, D, t int32
	var f, u, g, v, E, F, w, x, h, G, n, H, I, J, d, o int32
	var K, L, y, N, O, P, Q, R int32
	_ = O
	z = m.G0
	i = z - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if j == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	if e != c {
		goto d
	}
	w = j
	x = c
e:
	m.StepsLeft = b - 1
	h = Fn817(m, x, w, 8482280, 6, 1, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d = I
	o = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4700(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if B&1 != 0 {
		goto h
	}
	t = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
c:
	v = g
j:
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	w = F
	x = E
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto k
	}
	q = p + 1
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = q - 1
	r = 0
	s = base.B2i32(l != r)
	if l == r {
		g = s
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	D = *(*int32)(unsafe.Add(a, uint32(C+k)))
	if D != c {
		q = l
		k = k + 4
		goto l
	}
	g = s
	goto c
k:
	v = 0
	goto j
b:
	m.StepsLeft = b
	return
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K != 0 {
		goto m
	}
n:
	d = d + (H<<1&8 ^ 24)
	o = o - 1
	goto f
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if L != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	O = Fn4604(m, l0, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	goto p
}
func Fn2952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, s, c, f, k, t, u, e, l, n, v, g, w, h, x int32
	var y, z, d, i, A, o, B, p, C, q int32
	j = 0
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = s
	f = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		q = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = u
	l = c + 24
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n == 10 {
		goto i
	}
	g = c
j:
	if e == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if w != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x&4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+20))
	z = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = z
	i = y * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3217(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
d:
	p = 24
	d = d + p
	i = i - p
	goto k
b:
	m.StepsLeft = a
	return q
l:
	m.StepsLeft = a - 1
	Fn4527(m, 8668089, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = -1
	goto b
g:
	e = k
	l = c + 16
	goto h
c:
	goto l
a:
	c = l
	f = f - 1
	k = e
	goto f
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	g = v + 8
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn2958(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, e, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto e
	}
	k = 14
	l = j
	n = i
	o = 1
f:
	m.StepsLeft = a - 1
	Fn691(m, l, o, 0, k, n)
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
e:
	m.StepsLeft = a - 1
	d = Fn2950(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A != 1147 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn791(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn747(m, l1, 8589711, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn747(m, l1, 8488907, 7, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = f
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn697(m, 1, 8420735, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
	goto i
}
func Fn2992(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, f, w, j, k, x, y, l, n, o, p int32
	var z, A, g, q, r, B, C, d, e, D, s, E int32
	_ = B
	t = m.G0
	c = t - 48
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	x = Fn715(m, f, c+44, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	l = k
	n = f
	o = 9
f:
	p = 0
	m.StepsLeft = b - 1
	Fn691(m, o, l, p, p, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = base.I32_rotr(g, int32(24))&q | base.I32_rotr(g&q, int32(8))
	r = 40
	m.StepsLeft = b - 1
	B = Fn24411(m, 1, c+r, c, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(E)
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = A
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	g = j
	goto b
h:
	base.MemoryCopy(m, s, c, d)
	goto i
}
func Fn2998(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, d, n, L, o, N, h, O, p, q, P, Q, r, s, t, u int32
	var R, S, g, T, U, e, v, w, x, V, b, W, y, X, Y, Z int32
	var z, i int32
	var f, A, j, B, k, C, D, E, F, G, H, I, J, l int64
	K = m.G0
	d = K - 16
	m.G0 = d
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto e
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto f
	}
	q = 1
	m.StepsLeft = c - 1
	P = Fn715(m, h, d+12, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	r = q
	s = h
	t = 9
h:
	u = 0
	m.StepsLeft = c - 1
	Fn691(m, t, r, u, u, s)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	U = m.G0
	e = U - 16
	m.G0 = e
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = 1000000
	x = base.I32_div_u_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (g - x*w) * 1000
	f = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(y) {
		i = 28
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if A < 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn24347(m, b, A, b+20)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 0
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = j - B&1
	if X|base.B2i32(k^B != j)|base.B2i32(k < j) != 0 {
		l = -1
		goto d
	}
	C = -1
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	E = D + base.I64_extend_i32_u(y)
	F = 0
	G = base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) + k
	H = F - G&1
	if H < F {
		goto k
	}
	I = E
l:
	if H^G != 0 {
		goto m
	}
	J = I
n:
	l = J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	m.StepsLeft = c - 1
	Y = Fn24367(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (Y|Z)&65535 != 0 {
		goto o
	}
	z = 0
p:
	i = z
j:
	m.G0 = b + 112
	if i != 0 {
		goto q
	}
r:
	m.G0 = e + 16
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = S
	goto c
e:
	o = 1
	m.StepsLeft = c - 1
	Fn690(m, o, o)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		r = 0
		s = 0
		t = n
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	g = p
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	m.StepsLeft = c - 1
	Fn698(m, 1, 8420277, d)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	I = C
	goto l
m:
	J = C
	goto n
o:
	z = 58
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	goto r
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var z, a6, ar, as, t, a7, at, c, l, e, A, a8, au, B, V, C int32
	var a9, av, D, W, E, ba, X, F, Y, G, bb, aw, ax, g, h, u int32
	var ay, bc, H, Z, bd, az, aA, aB, aC, aa, aD, ab, n, o, I, aE int32
	var be, aF, aG, aH, aI, ac, aJ, ad, aK, aL, bf, d, p, f, J, bg int32
	var aM, K, ae, L, bh, aN, N, af, O, bi, ag, P, ah, Q, bj, aO int32
	var aP, i, j, v, aQ, bk, R, ai, bl, aR, aS, aT, aU, aj, aV, ak int32
	var q, r, S, aW, bm, aX, aY, s, bn, al, am, an, aZ, a0, a1, ao int32
	var a2, ap, bo, w, T, U, aq, bp, a3, a4, k, x, bq, br, bs, bt int32
	var a5, y int32
	z = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	as = a6 - ar
	if uint32(as) < uint32(l1) {
		goto l
	}
	t = l1
m:
	if uint32(t) <= uint32(l2) {
		y = z
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	at = a7 + ar
	c = at + l2
	if l4 == 1 {
		goto n
	}
	aI = t - l2
	if uint32(aI) < uint32(l4) {
		y = z
		goto a
	}
	ac = t + at
	if base.B2i32(1023 < uint32(aI))&base.B2i32(9 <= uint32(l4)) == 0 {
		goto o
	}
	bo = m.G0
	w = bo - 1024
	m.G0 = w
	if uint32(ac-c) <= uint32(l4-1) {
		goto f
	}
	T = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 1024 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(T+w))) = l4 + 1
	T = T + 4
	goto p
a:
	m.StepsLeft = a
	return y
l:
	t = as
	goto m
n:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	e = t - l2
	A = 0
	if base.B2i32(c&3 == A)|base.B2i32(e == A) == A {
		goto r
	}
	g = c
	h = e
	u = base.B2i32(e != A)
d:
	if u == 0 {
		goto g
	}
	ay = l & 255
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bc)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	aD = g
	ab = h
t:
	if ab == 0 {
		goto g
	}
	n = aD
	o = ab
b:
	I = n
	aE = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if l&255 == be {
		goto v
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		I = I + aF
		aE = aG
		goto u
	}
g:
	aH = 0
w:
	m.StepsLeft = a
	return aH
r:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == l&255 {
		goto x
	}
	au = 1
	B = e - au
	V = 0
	C = c + au
	if base.B2i32(C&3 == V)|base.B2i32(B == V) != 0 {
		g = C
		h = B
		u = base.B2i32(B != V)
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == l&255 {
		n = C
		o = B
		goto b
	}
	av = 2
	D = e - av
	W = 0
	E = c + av
	if base.B2i32(E&3 == W)|base.B2i32(D == W) != 0 {
		g = E
		h = D
		u = base.B2i32(D != W)
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == l&255 {
		n = E
		o = D
		goto b
	}
	X = 3
	F = e - X
	Y = 0
	G = c + X
	if base.B2i32(G&X == Y)|base.B2i32(F == Y) != 0 {
		g = G
		h = F
		u = base.B2i32(F != Y)
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == l&255 {
		n = G
		o = F
		goto b
	}
	aw = 4
	ax = e - aw
	g = c + aw
	h = ax
	u = base.B2i32(ax != 0)
	goto d
x:
	n = c
	o = e
	goto b
s:
	H = g
	Z = h
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	az = bd ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		n = H
		o = Z
		goto b
	}
	aB = 4
	aC = H + aB
	aa = Z - aB
	if 3 < uint32(aa) {
		H = aC
		Z = aa
		goto y
	}
	aD = aC
	ab = aa
	goto t
v:
	aH = I
	goto w
o:
	aJ = l4 - 2
	ad = 1
	aK = ac - l4
	aL = l4 - ad
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l3+aL))))
	d = c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) < uint32(d) {
		y = z
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	f = aK + ad - d
	J = 0
	if base.B2i32(d&3 == J)|base.B2i32(f == J) == J {
		goto A
	}
	i = d
	j = f
	v = base.B2i32(f != J)
e:
	if v == 0 {
		goto h
	}
	aQ = p & 255
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aQ == bk)|base.B2i32(uint32(j) < 4) == 0 {
		goto B
	}
	aV = i
	ak = j
C:
	if ak == 0 {
		goto h
	}
	q = aV
	r = ak
c:
	S = q
	aW = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if p&255 == bm {
		goto E
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		S = S + aX
		aW = aY
		goto D
	}
h:
	s = 0
F:
	if s == 0 {
		y = z
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(s+aL))))
	if bf != bn {
		goto i
	}
	al = 0
	if aJ == al {
		ap = al
		goto j
	}
	am = l3 + ad
	an = s + 1
	aZ = aJ
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if a0 == a1 {
		goto H
	}
	ap = a0 - a1
j:
	if ap != 0 {
		goto i
	}
	m.StepsLeft = a
	return s
A:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bg == p&255 {
		goto I
	}
	aM = 1
	K = f - aM
	ae = 0
	L = d + aM
	if base.B2i32(L&3 == ae)|base.B2i32(K == ae) != 0 {
		i = L
		j = K
		v = base.B2i32(K != ae)
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bh == p&255 {
		q = L
		r = K
		goto c
	}
	aN = 2
	N = f - aN
	af = 0
	O = d + aN
	if base.B2i32(O&3 == af)|base.B2i32(N == af) != 0 {
		i = O
		j = N
		v = base.B2i32(N != af)
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bi == p&255 {
		q = O
		r = N
		goto c
	}
	ag = 3
	P = f - ag
	ah = 0
	Q = d + ag
	if base.B2i32(Q&ag == ah)|base.B2i32(P == ah) != 0 {
		i = Q
		j = P
		v = base.B2i32(P != ah)
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bj == p&255 {
		q = Q
		r = P
		goto c
	}
	aO = 4
	aP = f - aO
	i = d + aO
	j = aP
	v = base.B2i32(aP != 0)
	goto e
I:
	q = d
	r = f
	goto c
B:
	R = i
	ai = j
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(R)))
	aR = bl ^ aQ*16843009
	aS = -2139062144
	if (16843008-aR|aR)&aS != aS {
		q = R
		r = ai
		goto c
	}
	aT = 4
	aU = R + aT
	aj = ai - aT
	if 3 < uint32(aj) {
		R = aU
		ai = aj
		goto J
	}
	aV = aU
	ak = aj
	goto C
E:
	s = S
	goto F
i:
	d = s + 1
	goto z
H:
	ao = 1
	a2 = aZ - ao
	if a2 != 0 {
		am = am + ao
		an = an + ao
		aZ = a2
		goto G
	}
	ap = al
	goto j
K:
	y = a5
	goto a
k:
	m.G0 = w + 1024
	goto K
f:
	a5 = 0
	goto k
q:
	U = l4
	aq = l3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != 0 {
		goto M
	}
	a4 = ac - l4
	k = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a4) < uint32(k) {
		goto f
	}
	x = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == x {
		a5 = k
		goto k
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l3+x))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+x))))
	if bq == br {
		x = x + 1
		goto O
	}
	if k == a4 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(k+l4))))
	bt = *(*int32)(unsafe.Add(b, uint32(w+bs<<2)))
	k = k + bt
	goto N
M:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	*(*int32)(unsafe.Add(b, uint32(w+bp<<2))) = U
	a3 = 1
	U = U - a3
	aq = aq + a3
	goto L
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, e, n, f, o, p, q, r, g, s, t, h, u, v int32
	var d, i, w, j, x int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = c - 1
	Fn3281(m, l0, l1, l3, b+44, b+40)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	m.StepsLeft = c - 1
	Fn697(m, l2, 8799973, b+16)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4984(m, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c - 1
	Fn697(m, l2, 8602466, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
	goto d
e:
	m.StepsLeft = c - 1
	Fn24566(m, d)
	a = m.M
	c = m.StepsLeft
	goto c
}
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3350(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3350(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3356(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3356(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, q, r, f, l, c, n, s, g, o, t, u, d, v, w int32
	var x, y, e, z, h, A, B, i, p, C, D int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 0 {
		goto d
	}
	f = k
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 10 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == 0 {
		d = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn3573(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = o
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if p&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
d:
	m.StepsLeft = b - 1
	Fn3323(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 57623504
		goto e
	}
b:
	m.StepsLeft = b
	return 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[30])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto g
f:
	if n != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3323(m, l, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	goto a
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, o, g, p, q, r, i, j, s, h, k, t int32
	var f, u, v, w int32
	var x int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	if e&65280 == 0 {
		f = d
		goto c
	}
	if e&255 != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if s == 0 {
		f = j
		goto c
	}
	h = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	f = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = x
a:
	m.StepsLeft = b - 1
	v = Fn3712(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if o&4097 != 0 {
		h = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&-1008 == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4683(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3835(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4699(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3856(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4699(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3937(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4699(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, A, g, B, n, o, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3541(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
f:
	m.StepsLeft = b - 1
	Fn4082(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn3655(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto c
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if B&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn4115(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, l, g, n, o, p, q, r, s, t, h, u, i int32
	var v, w, x, d, y, z, A, B, C, j int32
	_ = A
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&65280 != 0 {
		goto d
	}
e:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn3254(m, b, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4699(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn420(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto f
	}
b:
	m.StepsLeft = c
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto h
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4243(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	if x != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if A != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	C = Fn3346(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn4242(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if B == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4243(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	if y != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if B != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	D = Fn3346(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn4242(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3775(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 57623504
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3346(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3775(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 57623504
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3346(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3775(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 57623504
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3346(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3775(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 57623504
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3346(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4472(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, h, i, j, k, q, e, l, r, d, s, t, u, v int32
	var n, w, x, f, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4466(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&65280 == 0 {
		d = l1
		goto c
	}
	if i&255 == 10 {
		goto f
	}
	e = l1
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn3258(m, w, l0, x, f, n, c, f, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if q == 0 {
		d = k
		goto c
	}
	e = k
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4422(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, d, o, g, h, i, p, j, q, k, r int32
	var e, l int64
	n = m.G0
	c = n - 32
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l1)
	if uint64(e) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4519(m, j, 8982894, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(e)
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn4519(m, k, 8982894, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = e + base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(l) {
		goto c
	}
	f = base.I32_wrap_i64(l)
	m.StepsLeft = b - 1
	d = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l1 != 0 {
		goto d
	}
e:
	h = l1 + g
	if l3 != 0 {
		goto f
	}
g:
	i = h + l3
	if l5 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l5))) = uint8(p)
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, g, l0, l1)
	goto e
f:
	base.MemoryCopy(m, h, l2, l3)
	goto g
h:
	base.MemoryCopy(m, i, l4, l5)
	goto i
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, f, n, o, g, p, q, r, s, h, t, u int32
	var v, w, x, i, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	e = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		c = e
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, 19)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	c = 0 - (base.B2i32(v == -1) | base.B2i32(x != 0))
	goto a
c:
	c = 0
	goto a
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 58 <= n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	g = Fn4706(m, f+16, o, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if q != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8773703, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	if s != 0 {
		c = e
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, n, c, o int32
	var p, q, f, r, x, y, z, A, B int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[32]))))
	if k == s {
		d = d + 1
		goto a
	}
	l = e&-8 + 24
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn5032(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	n = 22
	c = v
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	o = 16
	p = c + o
	q = d - o
	if q != 0 {
		goto h
	}
i:
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(r) < uint32(i) {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	t = Fn4982(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 150
		c = t
		goto g
	}
f:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, p, h, q)
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto j
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
	goto d
}
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, q, d, f, g, n, o, p, c, i, j, k, l, r, s, t int32
	var u, v, h int32
	e = 0
	q = m.G0
	d = q - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		h = e
		goto a
	}
	f = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f+d))) = l2 + 1
	f = f + 4
	goto b
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g - 1
	if !(n < 0) {
		v = int32(*(*uint8)(unsafe.Add(b, uint32(g+(l1-1)))))
		*(*int32)(unsafe.Add(b, uint32(d+v<<2))) = g
		g = n
		goto d
	}
	o = l3
	p = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = o - p
	if uint32(c) < uint32(l0) {
		h = e
		goto a
	}
	i = l2
	j = c
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto g
	}
	l = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		i = i - l
		j = j + l
		k = k + l
		goto f
	}
	if l0 == c {
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	u = *(*int32)(unsafe.Add(b, uint32(d+t<<2)))
	o = c
	p = u
	goto e
g:
	h = c
	goto a
}
func Fn5097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, p, t, d, e, f, q, u, v, g, h, i, r, w, j, k int32
	var l, s, x, y, n, o int32
	if l1 == 0 {
		goto a
	}
	if uint32(l0) <= 65535 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = 0
	if base.B2i32(i == r)|base.B2i32(i <= r) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = i - 1
	k = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(uint32(j+k) >> 1)
	s = w + l<<3
	x = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(l0) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if uint32(l0) <= uint32(y) {
		goto e
	}
	n = j
	o = l + 1
f:
	if o <= n {
		j = n
		k = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(c <= p) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = c - 1
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(uint32(d+e) >> 1)
	q = t + f<<2
	u = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if l0 < u {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(q)+2)))
	if uint32(l0&65535) <= uint32(v) {
		goto i
	}
	g = d
	h = f + 1
j:
	if h <= g {
		d = g
		e = h
		goto g
	}
	goto a
h:
	g = f - 1
	h = e
	goto j
i:
	m.StepsLeft = a
	return 1
d:
	n = l - 1
	o = k
	goto f
e:
	m.StepsLeft = a
	return 1
}
func Fn5106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, j, h, n, o, k, p, q, c, r, i, s, e, t, f int32
	var u int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d <= l {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	c = m.T0[q].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = 3
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(s+i<<2))) = c
		m.StepsLeft = b
		return c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5534(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn5534(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	if d <= 0 {
		goto f
	}
	if 536870911 < uint32(d) {
		goto e
	}
	j = 1
	h = int32(uint32(d+j)>>(uint(j)%32)) + d
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	k = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, h<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	goto c
f:
	h = 4
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn5116(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, t, d, k, u, v, w, x, y, e, l, n int32
	var z, A, o, p, B, C, q, r, D, E, F, f, s, G, H, I int32
	var J int32
	g = 0
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 5 {
		f = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto k
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = F
c:
	if f != 136 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	c = g
	i = h
	j = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if d != 0 {
		goto m
	}
	e = i
n:
	l = j + 1
	if l < e {
		c = c + 4
		i = e
		j = l
		goto l
	}
	goto h
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = y
	goto n
o:
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 5 {
		f = q
		goto c
	}
	goto d
	goto d
}
func Fn5275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, g, p, y, q, d, z, r, s, h, i, t, A, u int32
	var e, v, c, B, w, j, C, D, k, E, F, G, x, l, H int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n <= 2 {
		goto e
	}
	r = n
f:
	if 9 < r {
		goto d
	}
g:
	s = 8407072
	if l1 == s {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	h = l1
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != A {
		goto k
	}
	u = 1
	if t != 0 {
		h = h + u
		i = i + u
		goto j
	}
	e = 1
a:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v < c {
		goto l
	}
	if c <= 0 {
		goto m
	}
	if 536870911 < uint32(c) {
		goto n
	}
	w = 1
	j = int32(uint32(c+w)>>(uint(w)%32)) + c
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	D = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, j<<2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	x = k
	l = G
q:
	*(*int32)(unsafe.Add(a, uint32(x+l<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	m.StepsLeft = b
	return
e:
	o = 8796310
	if l1 == o {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	f = l1
	g = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != y {
		goto u
	}
	q = 1
	if p != 0 {
		f = f + q
		g = g + q
		goto t
	}
	d = 1
c:
	if d != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = z
	goto f
r:
	d = 1
	goto c
s:
	d = 0
	goto c
u:
	d = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	goto g
h:
	e = 1
	goto a
i:
	e = 0
	goto a
k:
	e = 0
	goto a
n:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	x = B
	l = v
	goto q
m:
	j = 10
	goto o
b:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn5287(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, o, p, L, at, N, c, au, O, q, r, P, av, Q, d, aw int32
	var R, s, t, S, ax, T, e, ay, U, u, v, V, az, W, f, aA int32
	var X, w, x, Y, aB, Z, g, aC, aa, y, z, ab, aD, ac, h, aE int32
	var ad, A, B, ae, aF, af, i, aG, ag, C, D, ah, aH, ai, j, aI int32
	var aj, E, F, ak, aJ, al, k, aK, am, G, H, an, aL, ao, l, aM int32
	var ap, I, J, aq, aN, ar, n, as, aO int32
	K = 8417824
	if K == l0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	o = K
	p = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if L != at {
		goto o
	}
	N = 1
	if L != 0 {
		o = o + N
		p = p + N
		goto n
	}
	c = 1
a:
	if c != 0 {
		goto p
	}
	O = 8741464
	if O == l0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	q = O
	r = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if P != av {
		goto t
	}
	Q = 1
	if P != 0 {
		q = q + Q
		r = r + Q
		goto s
	}
	d = 1
b:
	if d != 0 {
		goto u
	}
	R = 8639369
	if R == l0 {
		goto v
	}
	if l0 == 0 {
		goto w
	}
	s = R
	t = l0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if S != ax {
		goto y
	}
	T = 1
	if S != 0 {
		s = s + T
		t = t + T
		goto x
	}
	e = 1
c:
	if e != 0 {
		goto z
	}
	U = 8528807
	if U == l0 {
		goto A
	}
	if l0 == 0 {
		goto B
	}
	u = U
	v = l0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if V != az {
		goto D
	}
	W = 1
	if V != 0 {
		u = u + W
		v = v + W
		goto C
	}
	f = 1
d:
	if f != 0 {
		goto E
	}
	X = 8796309
	if X == l0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	w = X
	x = l0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if Y != aB {
		goto I
	}
	Z = 1
	if Y != 0 {
		w = w + Z
		x = x + Z
		goto H
	}
	g = 1
e:
	if g != 0 {
		goto J
	}
	aa = 8406720
	if aa == l0 {
		goto K
	}
	if l0 == 0 {
		goto L
	}
	y = aa
	z = l0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ab != aD {
		goto N
	}
	ac = 1
	if ab != 0 {
		y = y + ac
		z = z + ac
		goto M
	}
	h = 1
f:
	if h != 0 {
		goto O
	}
	ad = 8435973
	if ad == l0 {
		goto P
	}
	if l0 == 0 {
		goto Q
	}
	A = ad
	B = l0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ae != aF {
		goto S
	}
	af = 1
	if ae != 0 {
		A = A + af
		B = B + af
		goto R
	}
	i = 1
g:
	if i != 0 {
		goto T
	}
	ag = 8710585
	if ag == l0 {
		goto U
	}
	if l0 == 0 {
		goto V
	}
	C = ag
	D = l0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ah != aH {
		goto X
	}
	ai = 1
	if ah != 0 {
		C = C + ai
		D = D + ai
		goto W
	}
	j = 1
h:
	if j != 0 {
		goto Y
	}
	aj = 8796310
	if aj == l0 {
		goto Z
	}
	if l0 == 0 {
		goto aa
	}
	E = aj
	F = l0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ak != aJ {
		goto ac
	}
	al = 1
	if ak != 0 {
		E = E + al
		F = F + al
		goto ab
	}
	k = 1
i:
	if k != 0 {
		goto ad
	}
	am = 8407072
	if am == l0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	G = am
	H = l0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if an != aL {
		goto ah
	}
	ao = 1
	if an != 0 {
		G = G + ao
		H = H + ao
		goto ag
	}
	l = 1
j:
	if l != 0 {
		goto ai
	}
	ap = 8619968
	if ap == l0 {
		goto aj
	}
	if l0 == 0 {
		goto ak
	}
	I = ap
	J = l0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aq != aN {
		goto am
	}
	ar = 1
	if aq != 0 {
		I = I + ar
		J = J + ar
		goto al
	}
	n = 1
k:
	if n != 0 {
		goto an
	}
	as = 10767992
ao:
	aO = *(*int32)(unsafe.Add(b, uint32(as)+4))
	m.StepsLeft = a
	return aO
l:
	c = 1
	goto a
m:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	au = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a
	return au
q:
	d = 1
	goto b
r:
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	aw = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a
	return aw
v:
	e = 1
	goto c
w:
	e = 0
	goto c
y:
	e = 0
	goto c
z:
	ay = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a
	return ay
A:
	f = 1
	goto d
B:
	f = 0
	goto d
D:
	f = 0
	goto d
E:
	aA = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a
	return aA
F:
	g = 1
	goto e
G:
	g = 0
	goto e
I:
	g = 0
	goto e
J:
	aC = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a
	return aC
K:
	h = 1
	goto f
L:
	h = 0
	goto f
N:
	h = 0
	goto f
O:
	aE = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a
	return aE
P:
	i = 1
	goto g
Q:
	i = 0
	goto g
S:
	i = 0
	goto g
T:
	aG = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a
	return aG
U:
	j = 1
	goto h
V:
	j = 0
	goto h
X:
	j = 0
	goto h
Y:
	aI = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a
	return aI
Z:
	k = 1
	goto i
aa:
	k = 0
	goto i
ac:
	k = 0
	goto i
ad:
	aK = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a
	return aK
ae:
	l = 1
	goto j
af:
	l = 0
	goto j
ah:
	l = 0
	goto j
ai:
	aM = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a
	return aM
aj:
	n = 1
	goto k
ak:
	n = 0
	goto k
am:
	n = 0
	goto k
an:
	as = 10767984
	goto ao
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, u, f, v, d, w, c, x, o, h, p, e, i, y, q, z int32
	var g, A, B, r, C, D, E, F, G, H, I, J, j, K, L, N int32
	var k, s, O, l int32
	var t int64
	n = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	if l0 != 0 {
		goto h
	}
	d = n
i:
	w = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 28)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		l = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	if l1 != 0 {
		goto j
	}
k:
	l = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return l
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = v
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5382(m, l0, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	goto c
j:
	o = f + 12
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(o == h) != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p == 58 {
		goto b
	}
	e = h
	i = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto e
	}
	if i != 58 {
		goto m
	}
	q = l1 + e + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = e
	g = q
n:
	if g == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn5556(m, d, l1, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = G
	m.StepsLeft = a - 1
	I = Fn5556(m, d, g, -1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
q:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if K != 0 {
		s = j
		goto f
	}
	goto d
f:
	if s == 0 {
		goto d
	}
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	s = k
	goto f
r:
	m.StepsLeft = a - 1
	L = Fn5556(m, d, l1, -1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = L
	goto g
b:
	g = 0
	goto n
e:
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e+(l1+1)))))
	e = e + 1
	i = y
	goto l
o:
	if d != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	A = Fn5076(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
	goto g
p:
	m.StepsLeft = a - 1
	C = Fn5075(m, l1, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = C
	m.StepsLeft = a - 1
	E = Fn5076(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto q
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, V, j, W, D, X, E, p, F, Y, k, d, Z, G, H, e int32
	var t, I, u, J, v, K, L, g, h, i, N, w, q, O, f, l int32
	var x, aa, y, P, z, c, Q, R, ab, A, ac, ad, n, ae, r, af int32
	var ag, ah, B, C, S, ai, T, o, aj, ak, U, al int32
	s = 0
	if l2 == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V - 1 {
	case 0, 8:
		goto l
	default:
	}
b:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D != 0 {
		goto m
	}
	E = s
n:
	p = 0
	F = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(Y+p)))
	d = 0
	if k == d {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z != 9 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn5501(m, k)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		e = G
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H == 0 {
		c = d
		goto a
	}
	e = H
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(t) {
		c = d
		goto a
	}
	I = int32(1) << (uint(t) % 32)
	if I&408 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if v == 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K == 0 {
		c = d
		goto a
	}
	Q = v
	R = K
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	A = ab<<8 | R
h:
	if A == E {
		goto s
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	E = X<<8 | D
	goto n
i:
	goto b
d:
	U = F + 1
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if U < al {
		p = p + 4
		F = U
		goto o
	}
	goto i
a:
	A = c
	goto h
p:
	e = k
	goto g
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		c = d
		goto a
	}
	g = L
	h = d
	i = 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(N-3) {
		f = h
		l = i
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if w == 0 {
		f = h
		l = i
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if q == 0 {
		f = h
		l = i
		goto e
	}
	if i == 1 {
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if O != 0 {
		goto v
	}
	f = q
	l = 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto k
	}
	switch N - 5 {
	case 0, 9:
		goto k
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aa != 17 {
		g = x
		h = f
		i = l
		goto j
	}
k:
	if g == e {
		c = f
		goto a
	}
	y = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if P != 0 {
		g = P
		h = f
		i = l
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z == 0 {
		c = f
		goto a
	}
	if z != e {
		y = z
		goto w
	}
	c = f
	goto a
q:
	if I&6 != 0 {
		goto t
	}
	if t != 18 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		c = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J == 0 {
		c = d
		goto a
	}
	Q = u
	R = J
	goto r
v:
	c = O<<8 | q
	goto a
u:
	A = q<<8 + h
	goto h
s:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	m.StepsLeft = b - 1
	n = Fn5491(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	if n == 0 {
		goto x
	}
	if l2 == n {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	if n == 0 {
		goto A
	}
	B = l2
	C = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S != ai {
		goto C
	}
	T = 1
	if S != 0 {
		B = B + T
		C = C + T
		goto B
	}
	o = 1
c:
	aj = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	if o != 0 {
		goto D
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5534(m, af, 0, ag, 12, r+136)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
y:
	o = 1
	goto c
z:
	o = 0
	goto c
A:
	o = 0
	goto c
C:
	o = 0
	goto c
D:
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
}
func Fn5680(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, j, f, w, o, k, x, y, h, z, g, A, l, B, i, p int32
	var q, C, e, D, E, F, r, s, t, u, G, n, v, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = l1
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch A - 9 {
	case 0, 9:
		c = b
		goto a
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if l != 0 {
		goto e
	}
	q = g
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e = C
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e == E {
		c = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != e {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if s == 0 {
		e = r
		goto g
	}
	t = e
	u = s
i:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if G == 9 {
		c = b
		goto a
	}
	n = u
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if v != 0 {
		n = v
		goto j
	}
	c = n
a:
	m.StepsLeft = d
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = w - 2
	if o != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = y
b:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	g = h
	goto d
k:
	if o != 16 {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x != 18 {
		h = k
		goto b
	}
	c = b
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B == 14 {
		goto l
	}
	i = g
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if p != 0 {
		t = i
		u = p
		goto i
	}
	q = i
	goto f
l:
	i = l
	goto m
h:
	m.StepsLeft = d
	return e
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, f, r, s, t, u, v, g int32
	var w, x, h, y, z, A, B, i, C, D, E, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn5504(m, l1, l2, 8719596, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	y = Fn5504(m, l1, l2, 0, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto h
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = E
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5534(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	s = Fn5504(m, l1, l2, 8719628, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		d = h
		goto b
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5534(m, v, g, w, 11, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5534(m, B, i, C, 11, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, j, g, p, q, h, r, k, s, l, t, d, u, e int32
	var v, w, n, f int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i < c {
		goto e
	}
	if c <= 0 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto g
	}
	j = 1
	g = int32(uint32(c+j)>>(uint(j)%32)) + c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, g<<2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6063(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(n+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
	m.StepsLeft = b
	return f
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = o
	f = i
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = h
	f = w
	goto c
j:
	e = 0
	m.StepsLeft = b - 1
	Fn5534(m, e, e, e, 1, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
	d = 0
	m.StepsLeft = b - 1
	Fn5534(m, d, d, d, 1, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	goto b
f:
	g = 10
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn6063(m, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, r, h, c, i, s, j, t, u, v, w, k, x, y int32
	var z, l, A, B, f, n, g, e, C, o, D, E, F, G int32
	_ = q
	p = m.G0
	d = p - 32
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	m.StepsLeft = a - 1
	q = Fn5881(m, d+28, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l7 == 0 {
		goto e
	}
	i = l7
f:
	s = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn5076(m, 8389528)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn5090(m, t, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn5090(m, v, 8389356)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l4 == 0 {
		l = k
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn5090(m, k, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = y
h:
	n = f
	g = f
i:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d+16))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn5889(m, l0, l2, 3004, 2, e, e, e, 9069085, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if o != 0 {
		goto j
	}
k:
	if g != 0 {
		goto l
	}
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	switch l6 - 1 {
	case 0, 3:
		h = 8579088
		goto m
	case 1:
		goto n
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	default:
	}
	switch l6 - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
o:
	h = 8442442
m:
	c = h
a:
	i = c
	goto f
E:
	c = 8580074
	goto a
D:
	c = 8736922
	goto a
n:
	c = 8982001
	goto a
A:
	c = 8438452
	goto a
z:
	c = 8438428
	goto a
y:
	c = 8438479
	goto a
B:
	c = 8709476
	goto a
s:
	c = 8987622
	goto a
r:
	c = 8989220
	goto a
q:
	c = 8989197
	goto a
x:
	c = 8587499
	goto a
v:
	c = 8578693
	goto a
w:
	c = 8578670
	goto a
u:
	c = 8587520
	goto a
C:
	c = 8680520
	goto a
t:
	c = 8587479
	goto a
p:
	c = 8578802
	goto a
c:
	m.StepsLeft = a - 1
	A = Fn5090(m, l, 8994161)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = A
	goto h
g:
	j = 0
	if l4 != 0 {
		n = l4
		g = j
		goto i
	}
	l = j
	goto c
j:
	D = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	goto k
l:
	F = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, d, e, c, s, t, f, n, o, p, i, u, v, j, w int32
	var x, y, g, q, k, z, h int32
	l = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if l0 == l {
		h = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e < c {
		goto c
	}
	if c <= 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if t&8 != 0 {
		goto e
	}
	f = 256
f:
	if uint32(f) <= uint32(c) {
		goto g
	}
	n = 1
	o = int32(uint32(c+n) >> (uint(n) % 32))
	if f-o < c {
		goto h
	}
	p = o + c
i:
	i = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	j = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, i<<2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = y
	q = j
l:
	*(*int32)(unsafe.Add(a, uint32(q+g<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	k = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, k, k, k, e, 9049574, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = -1
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = e
	q = s
	goto l
d:
	i = 10
	goto j
e:
	f = 2048
	goto f
h:
	p = f
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = -1
	goto a
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, u, f, b, g, h, i, n, v, j, k, o, p, q, l, r int32
	var e, s, t, w, x, d int32
	c = 0
	if base.B2i32(l2 <= c)|base.B2i32(l3 <= c) != 0 {
		d = c
		goto a
	}
	u = base.I32_div_u_s(int32(2147483647), l3)
	if uint32(u) < uint32(l2) {
		d = c
		goto a
	}
	f = l2
	b = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - b
	h = b + int32(uint32(g)>>1)
	i = l1 + h*l3
	m.StepsLeft = a - 1
	n = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto e
	}
	j = f
	k = h + 1
f:
	if k < j {
		f = j
		b = k
		goto c
	}
	o = 1
	p = 0
	if l5&o == p {
		d = p
		goto a
	}
	q = o
g:
	if l5&2 == 0 {
		goto h
	}
	if q != 0 {
		d = i
		goto a
	}
	l = 1
	r = b + int32(uint32(g)>>(uint(l)%32))
	e = l1
	s = r + l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = s - 1
	if t <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e+l3*(r-l))
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		e = e + (0 - l3)
		s = t
		goto i
	}
j:
	d = e + l3*(b+int32(uint32(g)>>1))
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	j = h
	k = b
	goto f
e:
	q = 0
	goto g
h:
	m.StepsLeft = a
	return i
}
func Fn6447(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, c, p, q, e, d, r, h, i, j, s, t, f, k int32
	var u, v, l, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g + 1
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != p {
		goto f
	}
	if c != 0 {
		goto g
	}
	e = 32
h:
	m.StepsLeft = b - 1
	d = Fn11757(m, e<<2, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	j = i << 2
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, d, h, j)
b:
	m.StepsLeft = b - 1
	Fn11761(m, h, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = t
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(k+f<<2))) = o
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto e
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8433583)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11755(m, 3, 109, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x + 1
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = c
	k = q
	goto j
g:
	e = int32(uint32(c*3) >> 1)
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn6578(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, g, n, o, p, q, r, s, t, u, v, w, x, h, y int32
	var i, z, d, j, k, A, B, C, e, f int32
	_ = q
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 24
	m.StepsLeft = a - 1
	g = Fn6260(m, c+20, 10790976, 1478, 4, 3123, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn11717(m, 64)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn11772(m, 57626148, 3122)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[47]))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[48]))
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w == 1 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, h, 8752006)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 8, 786703, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = h
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	p = *(*int32)(unsafe.Add(b, uint32(o*24)+uint32(_consts[46])))
	f = p
	goto c
f:
	d = 0
	j = *(*int32)(unsafe.Add(b, _consts[49]))
	if j == d {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 24
	m.StepsLeft = a - 1
	k = Fn6253(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(k)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	e = C
d:
	f = e
	goto c
}
func Fn6579(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, g, n, o, p, q, r, s, t, u, v, w, x, h, y int32
	var i, z, d, j, k, A, B, C, e, f int32
	_ = q
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 24
	m.StepsLeft = a - 1
	g = Fn6260(m, c+20, 10785056, 1478, 4, 3124, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn11717(m, 64)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn11772(m, 57626148, 3122)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[47]))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[48]))
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w == 1 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, h, 8752017)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 8, 786703, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = h
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	p = *(*int32)(unsafe.Add(b, uint32(o*24)+uint32(_consts[46])))
	f = p
	goto c
f:
	d = 0
	j = *(*int32)(unsafe.Add(b, _consts[49]))
	if j == d {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 24
	m.StepsLeft = a - 1
	k = Fn6253(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(k)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	e = C
d:
	f = e
	goto c
}
func Fn6588(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, d, U, e, i, E, j, k, F, l, G, V, H, W, X, Y int32
	var n, I, o, J, p, Z, aa, q, r, K, s, f, t, u, L, N int32
	var v, O, w, x, y, P, z, g, A, B, Q, R, C, S, D, ab int32
	var c, ac, T int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch U {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		T = h
	}
h:
	m.StepsLeft = b
	return T
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = c&1073741823 | ac<<30
	goto h
g:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = ab
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	if x == y {
		D = y
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if P == 0 {
		D = y
		goto b
	}
	z = 0
	g = P
	A = x + 1
	B = 256
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = B | base.I32_extend8_s(g)
	R = (int32(uint32(g)>>2) ^ g) & 15
	C = Q*Q ^ int32(int64(z<<(uint(R)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(z))>>(uint(base.I64_extend_i32_u(32-R))%64)))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != 0 {
		z = C
		g = S
		A = A + 1
		B = B + 256
		goto i
	}
	D = int32(uint32(C)>>16) ^ C
b:
	c = D
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	if q == r {
		w = r
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if K == 0 {
		w = r
		goto c
	}
	s = 0
	f = K
	t = q + 1
	u = 256
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = u | base.I32_extend8_s(f)
	N = (int32(uint32(f)>>2) ^ f) & 15
	v = L*L ^ int32(int64(s<<(uint(N)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(s))>>(uint(base.I64_extend_i32_u(32-N))%64)))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		s = v
		f = O
		t = t + 1
		u = u + 256
		goto j
	}
	w = int32(uint32(v)>>16) ^ v
c:
	c = w
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = e << 20
	if e <= 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 1 {
		goto k
	}
	J = i
	p = h
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	aa = base.I32_rem_u_s(p*3, int32(24))
	c = int32(int64(Z<<(uint(aa)%32)) ^ int64(J))
	goto a
k:
	j = 3
	k = 0
	F = i
	l = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = l + E
	V = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	H = 24
	W = base.I32_rem_u_s(j, H)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Y = base.I32_rem_u_s(k, H)
	n = int32(int64(V<<(uint(W)%32)) ^ int64(int32(int64(X<<(uint(Y)%32))^int64(F))))
	I = 6
	o = l + 2
	if e&2147483646 != o {
		j = j + I
		k = k + I
		F = n
		l = o
		goto m
	}
	if e&1 == 0 {
		c = n
		goto a
	}
	J = n
	p = o
	goto l
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, e, i, f, v, j, w, x, y, k, g, l, z, n, A int32
	var o, B, p, C, q, D, r, E, d int32
	var h, s, t int64
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == e {
		goto c
	}
	j = i
d:
	if l2 != 0 {
		goto e
	}
	t = 0
f:
	*(*int64)(unsafe.Add(b, uint32(j))) = t
	d = 1
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	f = Fn11758(m, 8, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f == 0 {
		d = e
		goto b
	}
	j = f
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	w = Fn6646(m, c+16, c+12, c+28, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	k = y & 2
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = 0
	if k|base.B2i32(g == l) == l {
		goto g
	}
	p = 0
	h = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(k == p)|g|base.B2i32(0 <= h) == p {
		goto h
	}
	if g != 0 {
		goto i
	}
	s = h
j:
	t = s
	goto f
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, n, 8635066)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 226, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = n
	goto b
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, q, 8635066)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 223, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = q
	goto b
i:
	s = 0 - h
	goto j
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, r, f, i, j, s, k, l, n, g, t, o, p, u, v int32
	var d, A, B, q, w, x, C, h, D, E, F, G, H, y, I, J int32
	var K, L, e int32
	z = m.G0
	c = z - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		goto c
	}
	f = l0
	i = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(j == 0)|base.B2i32(j != s) != 0 {
		o = j
		p = s
		goto d
	}
	k = 8567912
	l = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if g == 0 {
		o = g
		p = n
		goto d
	}
	t = 1
	if g == n {
		k = k + t
		l = l + t
		goto g
	}
	o = g
	p = n
d:
	if o-p == 0 {
		goto h
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		f = u
		i = v
		goto f
	}
c:
	e = -1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
h:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	A = Fn6752(m, f, d, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(l3) < uint32(q) {
		goto i
	}
	w = 0
j:
	if w != 0 {
		e = d
		goto a
	}
	if q == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	h = Fn11757(m, q, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h == 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn6752(m, f, h, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		y = h
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11763(m, h, G, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		e = d
		goto a
	}
b:
	m.StepsLeft = a
	return 0
i:
	w = l3
	goto j
e:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	J = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn11763(m, I, J, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L
	e = 1
	goto a
k:
	m.StepsLeft = a - 1
	x = Fn11758(m, 1, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if x == 0 {
		e = d
		goto a
	}
	y = x
	goto e
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, z, A, B, C, D, f, E, F, G, n, o, H, g, p int32
	var q, h, r, s, t, i, u, I, v, j, k, w, x, y, l, J int32
	var K, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l2 == c) != 0 {
		d = c
		goto a
	}
	e = 0
	if base.B2i32(l1&4096 == e)|base.B2i32(l1 <= e) == e {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn24553(m, l2)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	F = Fn6429(m, E, l2, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = c
		goto a
	}
	n = 1
	switch l1 + 2 {
	case 0:
		goto e
	case 1:
		d = n
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = l1
	d = n
a:
	m.StepsLeft = a
	return d
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	A = Fn6583(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn6840(m, l0+4, l2, -1, l1, A)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = a
		return base.B2i32(C != 0)
	}
b:
	m.StepsLeft = a
	return 0
e:
	o = 19
	if l2 == 0 {
		l = o
		goto c
	}
	if f < 0 {
		goto f
	}
	g = f
g:
	if g <= 0 {
		l = o
		goto c
	}
	p = 0
	q = p
	h = l2
	r = p
	s = g + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if t < 0 {
		goto i
	}
	i = r
j:
	u = t & 255
	if uint32(u) <= 127 {
		goto k
	}
	v = 0
l:
	if v != 0 {
		goto m
	}
	j = 1
n:
	k = 1
	w = s - k
	if uint32(k) < uint32(w) {
		q = j
		h = h + k
		r = i
		s = w
		goto h
	}
	if j != 0 {
		goto o
	}
	x = 19
p:
	if i != 0 {
		goto q
	}
	y = x
r:
	l = y
c:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = l
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a - 1
	H = Fn24553(m, l2)
	b = m.M
	a = m.StepsLeft
	g = H
	goto g
i:
	i = 1
	goto j
k:
	I = int32(*(*uint16)(unsafe.Add(b, uint32(u<<1)+uint32(_consts[51]))))
	v = base.B2i32(2048&I != 0)
	goto l
m:
	j = q
	goto n
o:
	x = 22
	goto p
q:
	y = 20
	goto r
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, g, n, f, d, o, p, q, h, r, s, t, u, v int32
	var c, w, x, y, z, A, e, B, i, C, D int32
	if l1 != 0 {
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
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8483759)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	d = Fn8130(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	s = Fn7013(m, d+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	if l0 == 0 {
		i = d
		goto i
	}
	e = d
j:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B == e {
		goto k
	}
	i = e
i:
	m.StepsLeft = a - 1
	Fn8132(m, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
k:
	D = *(*int32)(unsafe.Add(b, uint32(e)+56))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = D + 1
	m.StepsLeft = a
	return 0
b:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if x == 1172 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = A + 1
	if l0 != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return c
p:
	m.StepsLeft = a - 1
	u = Fn7013(m, f+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = f
		goto j
	}
	c = f
	goto b
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto p
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8483759)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524304, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = y | 4
	z = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = z + 1
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto o
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, q, i, r, d, s, t, c, u, e, j, f, v, k, l int32
	var w, x, y, z, A, B, C, n, D, E, F, o, G, g int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8406594)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786690, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	d = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	c = Fn6942(m, s, h, t, d, d, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.B2i32(l1 == d)|base.B2i32(c == 0) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto g
	}
	k = e
h:
	l = 0
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	z = Fn6942(m, w, x, y, k, c, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = G + c
b:
	g = c
c:
	m.StepsLeft = a
	return g
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	j = 0
	m.StepsLeft = a - 1
	f = Fn11757(m, c, 9076928, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f == 0 {
		g = j
		goto c
	}
	k = f
	goto h
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8406594)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 524304, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		g = l
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn11761(m, E, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a
	return o
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var cL, cM, c3, bE, cF, cN, bF, c4, c5, c6, c7, b, cO, g, i, aq int32
	var cG, ar, bG, bH, bI, bJ, bK, bL, as, bM, at, bN, bO, j, au, bP int32
	var bQ, k, bR, l, bS, n, o, bT, bU, p, q, r, s, bV, bW, t int32
	var u, v, w, bX, bY, av, x, y, bZ, z, b0, A, b1, B, C, D int32
	var E, F, G, H, I, J, K, L, aw, b2, cP, ax, ay, b3, az, aA int32
	var b4, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, d, b5 int32
	var aO, b6, aP, b7, aQ, b8, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var cQ, b9, cR, cH, cS, cT, cU, ca, a1, cI, c8, c9, da, db, dc, c int32
	var cV, h, N, a2, cJ, a3, cb, cc, cd, ce, cf, cg, a4, ch, a5, ci int32
	var cj, O, a6, ck, cl, P, cm, Q, cn, R, S, co, cp, T, U, V int32
	var W, cq, cr, X, Y, Z, aa, cs, ct, a7, ab, ac, cu, ad, cv, ae int32
	var cw, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, a8, cx, cW, a9 int32
	var ba, cy, bb, bc, cz, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, e, cA, bq, cB, br, cC, bs, cD, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, cX, cE, cY, cK, cZ, c0, c1, c2, bD int32
	if l2 == 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = cL + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cM
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c3 + base.B2i32(uint32(cM) < uint32(cL)) + int32(uint32(l2)>>29)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bE != 0 {
		goto c
	}
	ca = l1
	a1 = l2
d:
	cI = int32(uint32(a1) >> 6)
	if cI != 0 {
		goto e
	}
	c2 = ca
	bD = a1
f:
	if bD == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bD
	if bD == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c2, bD)
a:
	m.StepsLeft = f
	return 1
e:
	if cI != 0 {
		goto g
	}
b:
	c2 = ca + a1&-64
	bD = a1 & 63
	goto f
h:
	if l2 != 0 {
		goto i
	}
j:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c8 + l2
	m.StepsLeft = f
	return 1
c:
	cF = l0 + 24
	cN = cF + bE
	if uint32(l2+bE|l2) < 64 {
		goto h
	}
	bF = 64 - bE
	if bF != 0 {
		goto k
	}
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = cF
	cO = 1
	g = c5
	i = c6
	aq = c7
	cG = c4
m:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ar = 16
	bG = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	as = 4
	bM = *(*int32)(unsafe.Add(a, uint32(b+as)))
	at = 20
	bN = *(*int32)(unsafe.Add(a, uint32(b+at)))
	bO = 7
	j = base.I32_rotl(bJ+(cG+((i^aq)&g^aq))-680876936, bO) + g
	au = 12
	bP = *(*int32)(unsafe.Add(a, uint32(b+au)))
	bQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = base.I32_rotl(aq+bM+(j&(g^i)^i)-389564586, au) + j
	bR = 17
	l = base.I32_rotl(i+bQ+(k&(j^g)^g)+606105819, bR) + k
	bS = 22
	n = base.I32_rotl(g+bP+(l&(j^k)^j)-1044525330, bS) + l
	o = base.I32_rotl(bG+j+(n&(k^l)^k)-176418897, bO) + n
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	p = base.I32_rotl(k+bN+(o&(n^l)^l)+1200080426, au) + o
	q = base.I32_rotl(l+bU+(p&(n^o)^n)-1473231341, bR) + p
	r = base.I32_rotl(n+bT+(q&(p^o)^o)-45705983, bS) + q
	s = base.I32_rotl(bH+o+(r&(q^p)^p)+1770035416, bO) + r
	bV = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	t = base.I32_rotl(p+bK+(s&(q^r)^q)-1958414417, au) + s
	u = base.I32_rotl(bW+q+(t&(r^s)^r)-42063, bR) + t
	v = base.I32_rotl(bV+r+(u&(t^s)^s)-1990404162, bS) + u
	w = base.I32_rotl(bI+s+(v&(t^u)^t)+1804603682, bO) + v
	bX = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bY = *(*int32)(unsafe.Add(a, uint32(b+56)))
	av = base.I32_rotl(t+bL+(w&(u^v)^u)-40341101, au) + w
	x = base.I32_rotl(bY+u+(av&(v^w)^v)-1502002290, bR) + av
	y = base.I32_rotl(bX+v+(x&(w^av)^w)+1236535329, bS) + x
	bZ = 5
	z = base.I32_rotl(bM+w+((y^x)&av^x)-165796510, bZ) + y
	b0 = 9
	A = base.I32_rotl(av+bU+((y^z)&x^y)-1069501632, b0) + z
	b1 = 14
	B = base.I32_rotl(x+bV+((A^z)&y^z)+643717713, b1) + A
	C = base.I32_rotl(y+bJ+((B^A)&z^A)-373897302, at) + B
	D = base.I32_rotl(bN+z+((C^B)&A^B)-701558691, bZ) + C
	E = base.I32_rotl(A+bW+((C^D)&B^C)+38016083, b0) + D
	F = base.I32_rotl(B+bX+((E^D)&C^D)-660478335, b1) + E
	G = base.I32_rotl(C+bG+((F^E)&D^E)-405537848, at) + F
	H = base.I32_rotl(bK+D+((G^F)&E^F)+568446438, bZ) + G
	I = base.I32_rotl(E+bY+((G^H)&F^G)-1019803690, b0) + H
	J = base.I32_rotl(F+bP+((I^H)&G^H)-187363961, b1) + I
	K = base.I32_rotl(G+bH+((J^I)&H^I)+1163531501, at) + J
	L = base.I32_rotl(bL+H+((K^J)&I^J)-1444681467, bZ) + K
	aw = base.I32_rotl(I+bQ+((K^L)&J^K)-51403784, b0) + L
	b2 = base.I32_rotl(J+bT+((aw^L)&K^L)+1735328473, b1) + aw
	cP = b2 ^ aw
	ax = base.I32_rotl(K+bI+(cP&L^aw)-1926607734, at) + b2
	ay = base.I32_rotl(bN+L+(cP^ax)-378558, as) + ax
	b3 = 11
	az = base.I32_rotl(aw+bH+(ax^b2^ay)-2022574463, b3) + ay
	aA = base.I32_rotl(b2+bV+(az^(ax^ay))+1839030562, ar) + az
	b4 = 23
	aB = base.I32_rotl(ax+bY+(az^ay^aA)-35309556, b4) + aA
	aC = base.I32_rotl(bM+ay+(aA^az^aB)-1530992060, as) + aB
	aD = base.I32_rotl(az+bG+(aB^aA^aC)+1272893353, b3) + aC
	aE = base.I32_rotl(aA+bT+(aD^(aB^aC))-155497632, ar) + aD
	aF = base.I32_rotl(aB+bW+(aD^aC^aE)-1094730640, b4) + aE
	aG = base.I32_rotl(bL+aC+(aE^aD^aF)+681279174, as) + aF
	aH = base.I32_rotl(aD+bJ+(aF^aE^aG)-358537222, b3) + aG
	aI = base.I32_rotl(aE+bP+(aH^(aF^aG))-722521979, ar) + aH
	aJ = base.I32_rotl(aF+bU+(aH^aG^aI)+76029189, b4) + aI
	aK = base.I32_rotl(bK+aG+(aI^aH^aJ)-640364487, as) + aJ
	aL = base.I32_rotl(aH+bI+(aJ^aI^aK)-421815835, b3) + aK
	aM = base.I32_rotl(aI+bX+(aJ^aK^aL)+530742520, ar) + aL
	aN = base.I32_rotl(aJ+bQ+(aL^aK^aM)-995338651, b4) + aM
	d = -1
	b5 = 6
	aO = base.I32_rotl(bJ+aK+(aN|(aL^d)^aM)-198630844, b5) + aN
	b6 = 10
	aP = base.I32_rotl(aL+bT+(aO|(aM^d)^aN)+1126891415, b6) + aO
	b7 = 15
	aQ = base.I32_rotl(aM+bY+(aP|(aN^d)^aO)-1416354905, b7) + aP
	b8 = 21
	aR = base.I32_rotl(aN+bN+(aQ|(aO^d)^aP)-57434055, b8) + aQ
	aS = base.I32_rotl(bI+aO+(aR|(aP^d)^aQ)+1700485571, b5) + aR
	aT = base.I32_rotl(aP+bP+(aS|(aQ^d)^aR)-1894986606, b6) + aS
	aU = base.I32_rotl(aQ+bW+(aT|(aR^d)^aS)-1051523, b7) + aT
	aV = base.I32_rotl(aR+bM+(aU|(aS^d)^aT)-2054922799, b8) + aU
	aW = base.I32_rotl(bH+aS+(aV|(aT^d)^aU)+1873313359, b5) + aV
	aX = base.I32_rotl(aT+bX+(aW|(aU^d)^aV)-30611744, b6) + aW
	aY = base.I32_rotl(aU+bU+(aX|(aV^d)^aW)-1560198380, b7) + aX
	aZ = base.I32_rotl(aV+bL+(aY|(aW^d)^aX)+1309151649, b8) + aY
	a0 = base.I32_rotl(bG+aW+(aZ|(aX^d)^aY)-145523070, b5) + aZ
	cQ = cG + a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ
	b9 = base.I32_rotl(aX+bV+(a0|(aY^d)^aZ)-1120210379, b6) + a0
	cR = b9 + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cR
	cH = base.I32_rotl(aY+bQ+(b9|(aZ^d)^a0)+718787259, b7) + b9
	cS = cH + i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = cH + g + base.I32_rotl(aZ+bK+(cH|(a0^d)^b9)-343485551, b8)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cT
	cU = cO - 1
	if cU != 0 {
		b = b - -64
		cO = cU
		g = cT
		i = cS
		aq = cR
		cG = cQ
		goto m
	}
	base.MemoryFill(m, cF, int32(0), int32(68))
	ca = l1 + bF
	a1 = l2 - bF
	goto d
k:
	base.MemoryCopy(m, cN, l1, bF)
	goto l
i:
	base.MemoryCopy(m, cN, l1, l2)
	goto j
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ca
	cV = cI
	h = da
	N = db
	a2 = dc
	cJ = c9
n:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a3 = 16
	cb = *(*int32)(unsafe.Add(a, uint32(c+a3)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cd = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+52)))
	a4 = 4
	ch = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	a5 = 20
	ci = *(*int32)(unsafe.Add(a, uint32(c+a5)))
	cj = 7
	O = base.I32_rotl(ce+(cJ+((N^a2)&h^a2))-680876936, cj) + h
	a6 = 12
	ck = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	cl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	P = base.I32_rotl(a2+ch+(O&(h^N)^N)-389564586, a6) + O
	cm = 17
	Q = base.I32_rotl(N+cl+(P&(O^h)^h)+606105819, cm) + P
	cn = 22
	R = base.I32_rotl(h+ck+(Q&(O^P)^O)-1044525330, cn) + Q
	S = base.I32_rotl(cb+O+(R&(P^Q)^P)-176418897, cj) + R
	co = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+24)))
	T = base.I32_rotl(P+ci+(S&(R^Q)^Q)+1200080426, a6) + S
	U = base.I32_rotl(Q+cp+(T&(R^S)^R)-1473231341, cm) + T
	V = base.I32_rotl(R+co+(U&(T^S)^S)-45705983, cn) + U
	W = base.I32_rotl(cc+S+(V&(U^T)^T)+1770035416, cj) + V
	cq = *(*int32)(unsafe.Add(a, uint32(c+44)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+40)))
	X = base.I32_rotl(T+cf+(W&(U^V)^U)-1958414417, a6) + W
	Y = base.I32_rotl(cr+U+(X&(V^W)^V)-42063, cm) + X
	Z = base.I32_rotl(cq+V+(Y&(X^W)^W)-1990404162, cn) + Y
	aa = base.I32_rotl(cd+W+(Z&(X^Y)^X)+1804603682, cj) + Z
	cs = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ct = *(*int32)(unsafe.Add(a, uint32(c+56)))
	a7 = base.I32_rotl(X+cg+(aa&(Y^Z)^Y)-40341101, a6) + aa
	ab = base.I32_rotl(ct+Y+(a7&(Z^aa)^Z)-1502002290, cm) + a7
	ac = base.I32_rotl(cs+Z+(ab&(aa^a7)^aa)+1236535329, cn) + ab
	cu = 5
	ad = base.I32_rotl(ch+aa+((ac^ab)&a7^ab)-165796510, cu) + ac
	cv = 9
	ae = base.I32_rotl(a7+cp+((ac^ad)&ab^ac)-1069501632, cv) + ad
	cw = 14
	af = base.I32_rotl(ab+cq+((ae^ad)&ac^ad)+643717713, cw) + ae
	ag = base.I32_rotl(ac+ce+((af^ae)&ad^ae)-373897302, a5) + af
	ah = base.I32_rotl(ci+ad+((ag^af)&ae^af)-701558691, cu) + ag
	ai = base.I32_rotl(ae+cr+((ag^ah)&af^ag)+38016083, cv) + ah
	aj = base.I32_rotl(af+cs+((ai^ah)&ag^ah)-660478335, cw) + ai
	ak = base.I32_rotl(ag+cb+((aj^ai)&ah^ai)-405537848, a5) + aj
	al = base.I32_rotl(cf+ah+((ak^aj)&ai^aj)+568446438, cu) + ak
	am = base.I32_rotl(ai+ct+((ak^al)&aj^ak)-1019803690, cv) + al
	an = base.I32_rotl(aj+ck+((am^al)&ak^al)-187363961, cw) + am
	ao = base.I32_rotl(ak+cc+((an^am)&al^am)+1163531501, a5) + an
	ap = base.I32_rotl(cg+al+((ao^an)&am^an)-1444681467, cu) + ao
	a8 = base.I32_rotl(am+cl+((ao^ap)&an^ao)-51403784, cv) + ap
	cx = base.I32_rotl(an+co+((a8^ap)&ao^ap)+1735328473, cw) + a8
	cW = cx ^ a8
	a9 = base.I32_rotl(ao+cd+(cW&ap^a8)-1926607734, a5) + cx
	ba = base.I32_rotl(ci+ap+(cW^a9)-378558, a4) + a9
	cy = 11
	bb = base.I32_rotl(a8+cc+(a9^cx^ba)-2022574463, cy) + ba
	bc = base.I32_rotl(cx+cq+(bb^(a9^ba))+1839030562, a3) + bb
	cz = 23
	bd = base.I32_rotl(a9+ct+(bb^ba^bc)-35309556, cz) + bc
	be = base.I32_rotl(ch+ba+(bc^bb^bd)-1530992060, a4) + bd
	bf = base.I32_rotl(bb+cb+(bd^bc^be)+1272893353, cy) + be
	bg = base.I32_rotl(bc+co+(bf^(bd^be))-155497632, a3) + bf
	bh = base.I32_rotl(bd+cr+(bf^be^bg)-1094730640, cz) + bg
	bi = base.I32_rotl(cg+be+(bg^bf^bh)+681279174, a4) + bh
	bj = base.I32_rotl(bf+ce+(bh^bg^bi)-358537222, cy) + bi
	bk = base.I32_rotl(bg+ck+(bj^(bh^bi))-722521979, a3) + bj
	bl = base.I32_rotl(bh+cp+(bj^bi^bk)+76029189, cz) + bk
	bm = base.I32_rotl(cf+bi+(bk^bj^bl)-640364487, a4) + bl
	bn = base.I32_rotl(bj+cd+(bl^bk^bm)-421815835, cy) + bm
	bo = base.I32_rotl(bk+cs+(bl^bm^bn)+530742520, a3) + bn
	bp = base.I32_rotl(bl+cl+(bn^bm^bo)-995338651, cz) + bo
	e = -1
	cA = 6
	bq = base.I32_rotl(ce+bm+(bp|(bn^e)^bo)-198630844, cA) + bp
	cB = 10
	br = base.I32_rotl(bn+co+(bq|(bo^e)^bp)+1126891415, cB) + bq
	cC = 15
	bs = base.I32_rotl(bo+ct+(br|(bp^e)^bq)-1416354905, cC) + br
	cD = 21
	bt = base.I32_rotl(bp+ci+(bs|(bq^e)^br)-57434055, cD) + bs
	bu = base.I32_rotl(cd+bq+(bt|(br^e)^bs)+1700485571, cA) + bt
	bv = base.I32_rotl(br+ck+(bu|(bs^e)^bt)-1894986606, cB) + bu
	bw = base.I32_rotl(bs+cr+(bv|(bt^e)^bu)-1051523, cC) + bv
	bx = base.I32_rotl(bt+ch+(bw|(bu^e)^bv)-2054922799, cD) + bw
	by = base.I32_rotl(cc+bu+(bx|(bv^e)^bw)+1873313359, cA) + bx
	bz = base.I32_rotl(bv+cs+(by|(bw^e)^bx)-30611744, cB) + by
	bA = base.I32_rotl(bw+cp+(bz|(bx^e)^by)-1560198380, cC) + bz
	bB = base.I32_rotl(bx+cg+(bA|(by^e)^bz)+1309151649, cD) + bA
	bC = base.I32_rotl(cb+by+(bB|(bz^e)^bA)-145523070, cA) + bB
	cX = cJ + bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = cX
	cE = base.I32_rotl(bz+cq+(bC|(bA^e)^bB)-1120210379, cB) + bC
	cY = cE + a2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY
	cK = base.I32_rotl(bA+cl+(cE|(bB^e)^bC)+718787259, cC) + cE
	cZ = cK + N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = cK + h + base.I32_rotl(bB+cf+(cK|(bC^e)^cE)-343485551, cD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c0
	c1 = cV - 1
	if c1 != 0 {
		c = c - -64
		cV = c1
		h = c0
		N = cZ
		a2 = cY
		cJ = cX
		goto n
	}
	goto b
	goto b
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, i, g, q, r, s, d, t, u, v, w, x, j, y int32
	var z, A, B, C, D, k, e, E, F, h, G, H, I, f, J, K int32
	var L, N, O, P, Q, R, S, T, l, U, n int32
	_, _, _, _, _, _, _ = t, w, z, E, J, N, Q
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p
f:
	if i <= 0 {
		goto b
	}
	g = 0
	if base.B2i32(l1 == g)|0 != 0 {
		d = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= g {
		d = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+0)))
	d = s
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	t = Fn6356(m, l2, 9032508, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	w = Fn6560(m, l2, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = l3 + 2
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y != 0 {
		goto g
	}
h:
	if l1 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = D
j:
	if k < 2 {
		goto b
	}
	e = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn6344(m, l2, 9076877)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(e < h) != 0 {
		f = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= e {
		f = 0
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	f = I
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	J = Fn6356(m, l2, 9032508, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	N = Fn6560(m, l2, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != 0 {
		goto l
	}
m:
	l = e + 1
	if l1 == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = U
o:
	if l < n {
		e = l
		goto k
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
e:
	i = -1
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	z = Fn6344(m, l2, 9076877)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn7508(m, l2, B, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	k = -1
	goto j
l:
	m.StepsLeft = b - 1
	Q = Fn6344(m, l2, 9076877)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn7508(m, l2, S, j)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	n = -1
	goto o
}
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, j, q, r, s, t, u, v, w, x, k, y, l, f int32
	var z, g, h, A, B, C, i, n, o, D, E, d int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	if l2 == e {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	m.StepsLeft = b - 1
	j = Fn6585(m, c, 57170560, 48, 4, 3531)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	n = j
f:
	o = 1
	if l0 == 0 {
		d = o
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	d = o
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	r = Fn11772(m, 57626276, 3530)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	if t == 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	if l != 0 {
		goto h
	}
c:
	d = e
	goto a
g:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8498422)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11755(m, 8, 786703, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = e
	goto a
i:
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(f < h) != 0 {
		i = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A <= f {
		i = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	i = C
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	n = c
	goto f
h:
	m.StepsLeft = b - 1
	f = Fn6272(m, l, c+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= f {
		goto i
	}
	goto c
	goto c
}
func Fn7636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, t, i, e, g, u, v, w, f, x, j, y, k, c, z int32
	var l, A, B, C, D, E, n, F, G, H, I, J, o, K, p, L int32
	var q, r, N, O, s int32
	h = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == h {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	i = t
g:
	if 0 < i {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11758(m, 20, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8560204)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 524299, n, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return s
f:
	i = -1
	goto g
h:
	e = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if base.B2i32(d == g)|base.B2i32(e < g) != 0 {
		f = g
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if u <= e {
		f = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+e<<2)))
	f = w
c:
	x = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if l1 == x {
		s = f
		goto b
	}
	j = e + 1
	if d == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	k = y
n:
	if j < k {
		e = j
		goto l
	}
	goto i
m:
	k = -1
	goto n
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	H = Fn6275(m, G, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, o, 8560204)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 524303, p, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		s = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if l == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
o:
	m.StepsLeft = a
	return c
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, v, w, o, x, p, y, d, z, A, q, e, g, B int32
	var r, h, f, i, C, s, D, j, n, E, F, G, H, k int32
	var I, J, t, K, L int64
	u = m.G0
	c = u - 96
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn7033(m, l2, l0, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn7029(m, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6771(m, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	if base.B2i32(l1 == q)|base.B2i32(d == q) != 0 {
		k = d
		goto b
	}
	e = c + 32
	g = 0
	if base.B2i32(l1 == g)|g == g {
		goto d
	}
	r = g
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8429822
	h = c + 52
	if l3 != 0 {
		goto f
	}
	j = h
g:
	n = c + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(n))) = t
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	K = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	m.StepsLeft = b - 1
	F = Fn7032(m, d, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		k = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn7030(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, o, 8676252)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11755(m, 15, 524557, p, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = o
	goto b
d:
	m.StepsLeft = b - 1
	B = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	r = B
	goto e
f:
	f = c + 12
	i = 0
	if base.B2i32(l3 == i)|i == i {
		goto h
	}
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8508458
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	I = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = J
	j = c + 72
	goto g
h:
	m.StepsLeft = b - 1
	C = Fn24553(m, l3)
	a = m.M
	b = m.StepsLeft
	s = C
	goto i
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, c, d, g, u, h, v, i, w, j, x, y, k, z int32
	var l, A, n, B, o, p, q, C, D, f int32
	var r, E, F int64
	e = 0
	if l0 == e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if s != 0 {
		goto e
	}
	if l2 < 0 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if q == 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	C = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 9, l2, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C <= 0 {
		f = e
		goto a
	}
	f = 1
a:
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b
	return 0
e:
	t = m.G0
	c = t - 80
	m.G0 = c
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8403720
	g = c + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	E = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = F
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v + i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if j == 0 {
		k = i
		goto f
	}
	m.StepsLeft = b - 1
	x = m.T0[j].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = x
f:
	o = k
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return o
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, l, 8494299)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 163, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		o = l
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, h, s, d, f, t, i, u, v int32
	var w, j, x, y, e int32
	var k, z, A int64
	l = m.G0
	c = l - 80
	m.G0 = c
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8496320)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 408 {
		e = -1
		goto b
	}
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8612126
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	z = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = A
	m.StepsLeft = b - 1
	i = Fn8435(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch i + 2 {
	case 0:
		goto g
	default:
		e = i
		goto b
	case 3:
		goto h
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n&8 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11761(m, l1, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 1
	goto b
g:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8612066)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, ac, l, n, o, d, ad, p, q, ae, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, c, aX, r, af, aY, ag, aZ int32
	var a0, a1, ah, a2, s, a3, a4, t, ai, u, v, w, e, aj, x, y int32
	var z, ak, A, B, C, f, al, D, E, a5, a6, F, am, G, H, I int32
	var g, an, J, K, a7, a8, L, ao, N, O, P, h, ap, Q, R, aq int32
	var a9, ba, bb, ar, bc, bd, be, S, as, T, U, V, i, at, W, X int32
	var Y, j, Z, au, av, aw, bf, ax, ay, az, aA, aB, aa, aC, aD, aE int32
	var aF, bg, aG, ab, aH, bh, bi int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	if base.B2i32(k == 0)|base.B2i32(k != ac) != 0 {
		p = k
		q = ac
		goto d
	}
	l = l1 + 1
	n = 8663711
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if d == 0 {
		p = d
		q = o
		goto d
	}
	ad = 1
	if d == o {
		l = l + ad
		n = n + ad
		goto k
	}
	p = d
	q = o
d:
	if p-q == 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	if base.B2i32(t == 0)|base.B2i32(t != ai) != 0 {
		x = t
		y = ai
		goto e
	}
	u = l1 + 1
	v = 8802831
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if e == 0 {
		x = e
		y = w
		goto e
	}
	aj = 1
	if e == w {
		u = u + aj
		v = v + aj
		goto m
	}
	x = e
	y = w
e:
	if x-y == 0 {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if base.B2i32(L == 0)|base.B2i32(L != ao) != 0 {
		Q = L
		R = ao
		goto f
	}
	N = l1 + 1
	O = 8748023
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if h == 0 {
		Q = h
		R = P
		goto f
	}
	ap = 1
	if h == P {
		N = N + ap
		O = O + ap
		goto o
	}
	Q = h
	R = P
f:
	if Q-R == 0 {
		goto p
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	as = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	if base.B2i32(S == 0)|base.B2i32(S != as) != 0 {
		W = S
		X = as
		goto g
	}
	T = l1 + 1
	U = 8720067
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if i == 0 {
		W = i
		X = V
		goto g
	}
	at = 1
	if i == V {
		T = T + at
		U = U + at
		goto q
	}
	W = i
	X = V
g:
	if W-X != 0 {
		goto r
	}
	Y = l2
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = Y + 1
	Z = int32(*(*int8)(unsafe.Add(b, uint32(Y))))
	au = Z & 255
	if base.B2i32(au == 32)|base.B2i32(4294967290 < uint32(Z-14)) != 0 {
		Y = j
		goto s
	}
	av = 1
	switch au - 43 {
	case 0:
		aw = av
		goto h
	default:
	case 2:
		goto t
	}
	ax = j - 1
	ay = Z
	az = av
u:
	aA = 0
	aB = ay - 48
	if uint32(aB) <= 9 {
		goto v
	}
	ab = aA
w:
	if az != 0 {
		goto x
	}
	aH = ab
y:
	m.StepsLeft = a - 1
	bh = Fn8347(m, l0, aH)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	m.StepsLeft = a
	return bh
l:
	ae = 0
	m.StepsLeft = a - 1
	aI = Fn24546(m, 8952196, l2)
	b = m.M
	a = m.StepsLeft
	if aI == ae {
		c = 57160384
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn24546(m, 8952355, l2)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		c = 57160392
		goto a
	}
	m.StepsLeft = a - 1
	aK = Fn24546(m, 8952181, l2)
	b = m.M
	a = m.StepsLeft
	if aK == 0 {
		c = 57160400
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn24546(m, 8927864, l2)
	b = m.M
	a = m.StepsLeft
	if aL == 0 {
		c = 57160408
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn24546(m, 8965824, l2)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		c = 57160416
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn24546(m, 8952190, l2)
	b = m.M
	a = m.StepsLeft
	if aN == 0 {
		c = 57160424
		goto a
	}
	m.StepsLeft = a - 1
	aO = Fn24546(m, 8952349, l2)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		c = 57160432
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn24546(m, 8952175, l2)
	b = m.M
	a = m.StepsLeft
	if aP == 0 {
		c = 57160440
		goto a
	}
	m.StepsLeft = a - 1
	aQ = Fn24546(m, 8927858, l2)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		c = 57160448
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn24546(m, 8965818, l2)
	b = m.M
	a = m.StepsLeft
	if aR == 0 {
		c = 57160456
		goto a
	}
	m.StepsLeft = a - 1
	aS = Fn24546(m, 8955797, l2)
	b = m.M
	a = m.StepsLeft
	if aS == 0 {
		c = 57160464
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn24546(m, 8947790, l2)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		c = 57160472
		goto a
	}
	m.StepsLeft = a - 1
	aU = Fn24546(m, 8938809, l2)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		c = 57160480
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn24546(m, 8946751, l2)
	b = m.M
	a = m.StepsLeft
	if aV == 0 {
		c = 57160488
		goto a
	}
	m.StepsLeft = a - 1
	aW = Fn24546(m, 8966114, l2)
	b = m.M
	a = m.StepsLeft
	if aW != 0 {
		r = ae
		goto z
	}
	c = 57160496
a:
	aX = *(*int32)(unsafe.Add(b, uint32(c)+4))
	r = aX
z:
	if r != 0 {
		s = r
		goto c
	}
	m.StepsLeft = a - 1
	af = Fn6578(m, l2)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if af != 0 {
		s = af
		goto c
	}
	m.StepsLeft = a - 1
	ag = Fn6579(m, l2)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ag != 0 {
		s = ag
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8528385)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 141, ah, ah)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	a3 = Fn8352(m, l0, s)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		m.StepsLeft = a
		return a3
	}
b:
	m.StepsLeft = a
	return 0
n:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	if base.B2i32(z == 0)|base.B2i32(z != ak) != 0 {
		D = z
		E = ak
		goto i
	}
	A = l2 + 1
	B = 8452120
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto i
	}
	al = 1
	if f == C {
		A = A + al
		B = B + al
		goto A
	}
	D = f
	E = C
i:
	if D-E == 0 {
		goto B
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	am = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if base.B2i32(F == 0)|base.B2i32(F != am) != 0 {
		J = F
		K = am
		goto j
	}
	G = l2 + 1
	H = 8663792
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if g == 0 {
		J = g
		K = I
		goto j
	}
	an = 1
	if g == I {
		G = G + an
		H = H + an
		goto C
	}
	J = g
	K = I
j:
	if J-K != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	a7 = Fn8353(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.StepsLeft = a
	return a7
B:
	m.StepsLeft = a - 1
	a5 = Fn8353(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	m.StepsLeft = a
	return a5
D:
	m.StepsLeft = a
	return -2
p:
	m.StepsLeft = a - 1
	aq = Fn8037(m, l2)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if aq == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	bd = Fn8349(m, l0, aq)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	m.StepsLeft = a
	return bd
E:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8528385)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 151, ar, ar)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return -2
h:
	bf = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	ax = j
	ay = bf
	az = aw
	goto u
t:
	aw = 0
	goto h
v:
	aa = ax + 1
	aC = aB
	aD = aA
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 10
	aF = aD*aE - aC
	bg = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	aG = bg - 48
	if uint32(aG) < uint32(aE) {
		aa = aa + 1
		aC = aG
		aD = aF
		goto F
	}
	ab = aF
	goto w
x:
	aH = 0 - ab
	goto y
}
func Fn8472(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	if l0 <= 987 {
		goto c
	}
	switch l0 - 1102 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	switch l0 - 988 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch l0 - 1193 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = c
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
k:
	a = 10904400
	goto a
j:
	a = 10904392
	goto a
g:
	a = 10904384
	goto a
f:
	a = 10904376
	goto a
e:
	a = 10904368
	goto a
d:
	a = 10904360
	goto a
i:
	a = 10904352
	goto a
h:
	a = 10904344
	goto a
l:
	a = 10904336
	goto a
m:
	a = 10904328
	goto a
n:
	a = 10904320
	goto a
o:
	a = 10904312
	goto a
p:
	a = 10904304
	goto a
q:
	a = 10904296
	goto a
c:
	switch l0 - 797 {
	case 0:
		goto q
	case 1:
		goto p
	case 2:
		goto o
	case 3:
		goto n
	case 4:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12:
		b = c
		goto b
	case 13:
		goto l
	default:
	}
	if l0 != 163 {
		b = c
		goto b
	}
	a = 10904288
	goto a
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, g, n, o, p, q, d, B, r, s, t, u, v, h, i, w int32
	var j, b, e, x, y, z, f, A, k int32
	_ = B
	if l4&32768 != 0 {
		goto d
	}
	t = l0
	u = l1
e:
	if u == l3 {
		v = t
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	if l3 == 0 {
		goto f
	}
	h = v
	i = l2
	w = l3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	b = int32(*(*uint8)(unsafe.Add(l, uint32(h))))
	if b == j {
		k = j
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(l, uint32(i))))
	if uint32((e-65)&255) < 26 {
		goto h
	}
	x = e
i:
	y = 255
	if uint32((b-65)&y) < 26 {
		goto j
	}
	z = b
k:
	if base.B2i32(e != b)&base.B2i32(x&y != z) != 0 {
		k = j
		goto b
	}
	f = 1
	A = w - f
	if A != 0 {
		h = h + f
		i = i + f
		w = A
		goto g
	}
	k = f
b:
	m.StepsLeft = a
	return k
d:
	if uint32(l1) <= uint32(l3) {
		q = l0
		d = l1
		goto c
	}
	c = l0
	g = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(l, uint32(c))))
	if base.B2i32(n == 0)|base.B2i32(l4&16 != 0)&base.B2i32(n == 46) != 0 {
		q = c
		d = g
		goto c
	}
	o = 1
	p = g - o
	if uint32(l3) < uint32(p) {
		c = c + o
		g = p
		goto l
	}
	v = l0 + (l1 - l3)
	goto a
c:
	B = base.B2i32(l3 == d)
	if l3 == d {
		goto m
	}
	r = l1
n:
	if l3 == d {
		goto o
	}
	s = l0
p:
	t = s
	u = r
	goto e
m:
	r = l3
	goto n
o:
	s = q
	goto p
f:
	m.StepsLeft = a
	return 1
h:
	x = e | 32
	goto i
j:
	z = b | 32
	goto k
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, o, e, h, k, f, g, c, l, p, n, d int32
	if l2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + base.B2i32(uint32(j) < uint32(i)) + int32(uint32(l2)>>29)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto b
	}
	g = l1
	c = l2
c:
	l = int32(uint32(c) >> 6)
	if l != 0 {
		goto d
	}
	n = g
	d = c
e:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+28, n, d)
a:
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	Fn8615(m, l0, g, l)
	a = m.M
	b = m.StepsLeft
	n = g + c&-64
	d = c & 63
	goto e
f:
	if l2 != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p + l2
	m.StepsLeft = b
	return 1
b:
	h = l0 + 28
	k = h + e
	if uint32(l2+e|l2) < 64 {
		goto f
	}
	f = 64 - e
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn8615(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, h, int32(0), int32(68))
	g = l1 + f
	c = l2 - f
	goto c
i:
	base.MemoryCopy(m, k, l1, f)
	goto j
g:
	base.MemoryCopy(m, k, l1, l2)
	goto h
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.StepsLeft
	a := m.M
	var cS, cT, fD, b2, ch, cU, b3, fE, b, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, d, cV, H, O, by, bE, bQ, bR, ci, cj, cW, f, p, q, cX int32
	var b4, fN, fO, fP, fQ, cY, fR, fS, fT, fU, cZ, fV, fW, fX, fY, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, r, s, t, dp, u, v, w, Y int32
	var aO, dq, Z, aP, dr, aa, aQ, ds, ab, aR, dt, ac, aS, du, ad, aT int32
	var dv, ae, aU, dw, af, aV, dx, ag, aW, dy, ah, aX, dz, ai, aY, dA int32
	var aj, aZ, dB, ak, a0, dC, bz, bF, dD, bS, bT, dE, bG, bU, dF, P int32
	var dG, al, b5, b6, Q, j, ck, n, fZ, dH, dI, b7, h, f0, cl, dJ int32
	var F, cm, a1, I, am, R, b8, J, dK, dL, f1, cn, f2, f3, b9, bH int32
	var co, dM, dN, f4, cp, f5, cq, cr, dO, dP, f6, f7, cs, ct, dQ, dR int32
	var f8, cu, cv, dS, dT, f9, cw, cx, dU, an, dV, ga, cy, cz, dW, gb int32
	var a2, a3, dX, a4, a5, ao, gc, a6, dY, ap, gd, a7, dZ, aq, ge, a8 int32
	var d0, ar, gf, a9, d1, S, gg, as, d2, ba, gh, bA, d3, bI, gi, bJ int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, ca, bV, eg, gj int32
	var gk, c, gl, gm, gn, gp, gq, gr, gs, gt, e, eh, K, T, bB, bK int32
	var bW, bX, cA, cB, ei, g, x, y, ej, cb, gu, gv, gw, gx, ek, gy int32
	var gz, gA, gB, el, gC, gD, gE, gF, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, z, A, B, eL, C, D, E, at, bb, eM, au, bc, eN, av, bd int32
	var eO, aw, be, eP, ax, bf, eQ, ay, bg, eR, az, bh, eS, aA, bi, eT int32
	var aB, bj, eU, aC, bk, eV, aD, bl, eW, aE, bm, eX, aF, bn, eY, bC int32
	var bL, eZ, bY, bZ, e0, bM, b0, e1, U, e2, aG, cc, cd, V, k, cC int32
	var o, gG, e3, e4, ce, i, gH, cD, e5, G, cE, bo, L, aH, W, cf int32
	var N, e6, e7, gI, cF, gJ, gK, cg, bN, cG, e8, e9, gL, cH, gM, cI int32
	var cJ, fa, fb, gN, gO, cK, cL, fc, fd, gP, cM, cN, fe, ff, gQ, cO int32
	var cP, fg, aI, fh, gR, cQ, cR, fi, gS, bp, bq, fj, br, bs, aJ, gT int32
	var bt, fk, aK, gU, bu, fl, aL, gV, bv, fm, aM, gW, bw, fn, X, gX int32
	var aN, fo, bx, gY, bD, fp, bO, gZ, bP, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, b1 int32
	if l2 == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cT = cS + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cT
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fD + base.B2i32(uint32(cT) < uint32(cS)) + int32(uint32(l2)>>29)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b2 != 0 {
		goto b
	}
	ca = l1
	bV = l2
c:
	eg = int32(uint32(bV) >> 6)
	if eg != 0 {
		goto d
	}
	fC = ca
	b1 = bV
e:
	if b1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b1
	if b1 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+40, fC, b1)
a:
	m.StepsLeft = l
	return 1
d:
	gk = m.G0
	c = gk + -64
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ca
	eh = eg
	K = gt
	T = gp
	bB = gs
	bK = gn
	bW = gm
	bX = gr
	cA = gl
	cB = gq
f:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 16711935
	x = 8
	y = 24
	ej = base.I32_rotr(ei&g, x) | base.I32_rotr(ei, y)&g
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	cb = 16
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ek = gu | (gv<<(uint(cb)%32) | gw<<(uint(y)%32) | gx<<(uint(x)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ek
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	el = gy | (gz<<(uint(cb)%32) | gA<<(uint(y)%32) | gB<<(uint(x)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	em = gC | (gD<<(uint(cb)%32) | gE<<(uint(y)%32) | gF<<(uint(x)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	en = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eo = base.I32_rotr(en&g, x) | base.I32_rotr(en, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eq = base.I32_rotr(ep&g, x) | base.I32_rotr(ep, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(e)+24))
	es = base.I32_rotr(er&g, x) | base.I32_rotr(er, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	et = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eu = base.I32_rotr(et&g, x) | base.I32_rotr(et, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ew = base.I32_rotr(ev&g, x) | base.I32_rotr(ev, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ey = base.I32_rotr(ex&g, x) | base.I32_rotr(ex, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eA = base.I32_rotr(ez&g, x) | base.I32_rotr(ez, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eC = base.I32_rotr(eB&g, x) | base.I32_rotr(eB, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eE = base.I32_rotr(eD&g, x) | base.I32_rotr(eD, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eG = base.I32_rotr(eF&g, x) | base.I32_rotr(eF, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eI = base.I32_rotr(eH&g, x) | base.I32_rotr(eH, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eK = base.I32_rotr(eJ&g, x) | base.I32_rotr(eJ, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eK
	z = 26
	A = 21
	B = 7
	eL = base.I32_rotl(T, z) ^ base.I32_rotl(T, A) ^ base.I32_rotl(T, B) + cA + ((bK^bW)&T ^ bW) + ej + 1116352408
	C = 30
	D = 19
	E = 10
	at = eL + ((bB^bX)&K ^ bB&bX + (base.I32_rotl(K, C) ^ base.I32_rotl(K, D) ^ base.I32_rotl(K, E)))
	bb = eL + cB
	eM = bW + (bb&(T^bK) ^ bK) + (base.I32_rotl(bb, z) ^ base.I32_rotl(bb, A) ^ base.I32_rotl(bb, B)) + ek + 1899447441
	au = base.I32_rotl(at, C) ^ base.I32_rotl(at, D) ^ base.I32_rotl(at, E) + (at&(K^bB) ^ K&bB) + eM
	bc = eM + bX
	eN = el + bK + (bc&(bb^T) ^ T) + (base.I32_rotl(bc, z) ^ base.I32_rotl(bc, A) ^ base.I32_rotl(bc, B)) - 1245643825
	av = base.I32_rotl(au, C) ^ base.I32_rotl(au, D) ^ base.I32_rotl(au, E) + (au&(at^K) ^ at&K) + eN
	bd = eN + bB
	eO = em + T + (bd&(bb^bc) ^ bb) + (base.I32_rotl(bd, z) ^ base.I32_rotl(bd, A) ^ base.I32_rotl(bd, B)) - 373957723
	aw = base.I32_rotl(av, C) ^ base.I32_rotl(av, D) ^ base.I32_rotl(av, E) + (av&(at^au) ^ at&au) + eO
	be = K + eO
	eP = bb + eo + (be&(bd^bc) ^ bc) + (base.I32_rotl(be, z) ^ base.I32_rotl(be, A) ^ base.I32_rotl(be, B)) + 961987163
	ax = base.I32_rotl(aw, C) ^ base.I32_rotl(aw, D) ^ base.I32_rotl(aw, E) + (aw&(au^av) ^ au&av) + eP
	bf = at + eP
	eQ = bc + eq + (bf&(bd^be) ^ bd) + (base.I32_rotl(bf, z) ^ base.I32_rotl(bf, A) ^ base.I32_rotl(bf, B)) + 1508970993
	ay = base.I32_rotl(ax, C) ^ base.I32_rotl(ax, D) ^ base.I32_rotl(ax, E) + (ax&(aw^av) ^ aw&av) + eQ
	bg = au + eQ
	eR = bd + es + (bg&(bf^be) ^ be) + (base.I32_rotl(bg, z) ^ base.I32_rotl(bg, A) ^ base.I32_rotl(bg, B)) - 1841331548
	az = base.I32_rotl(ay, C) ^ base.I32_rotl(ay, D) ^ base.I32_rotl(ay, E) + (ay&(ax^aw) ^ ax&aw) + eR
	bh = eR + av
	eS = be + eu + (bh&(bg^bf) ^ bf) + (base.I32_rotl(bh, z) ^ base.I32_rotl(bh, A) ^ base.I32_rotl(bh, B)) - 1424204075
	aA = base.I32_rotl(az, C) ^ base.I32_rotl(az, D) ^ base.I32_rotl(az, E) + (az&(ax^ay) ^ ax&ay) + eS
	bi = eS + aw
	eT = bf + ew + (bi&(bg^bh) ^ bg) + (base.I32_rotl(bi, z) ^ base.I32_rotl(bi, A) ^ base.I32_rotl(bi, B)) - 670586216
	aB = base.I32_rotl(aA, C) ^ base.I32_rotl(aA, D) ^ base.I32_rotl(aA, E) + (aA&(ay^az) ^ ay&az) + eT
	bj = ax + eT
	eU = bg + ey + (bj&(bh^bi) ^ bh) + (base.I32_rotl(bj, z) ^ base.I32_rotl(bj, A) ^ base.I32_rotl(bj, B)) + 310598401
	aC = base.I32_rotl(aB, C) ^ base.I32_rotl(aB, D) ^ base.I32_rotl(aB, E) + (aB&(az^aA) ^ az&aA) + eU
	bk = eU + ay
	eV = bh + eA + (bk&(bi^bj) ^ bi) + (base.I32_rotl(bk, z) ^ base.I32_rotl(bk, A) ^ base.I32_rotl(bk, B)) + 607225278
	aD = base.I32_rotl(aC, C) ^ base.I32_rotl(aC, D) ^ base.I32_rotl(aC, E) + (aC&(aB^aA) ^ aB&aA) + eV
	bl = eV + az
	eW = bi + eC + (bl&(bk^bj) ^ bj) + (base.I32_rotl(bl, z) ^ base.I32_rotl(bl, A) ^ base.I32_rotl(bl, B)) + 1426881987
	aE = base.I32_rotl(aD, C) ^ base.I32_rotl(aD, D) ^ base.I32_rotl(aD, E) + (aD&(aC^aB) ^ aC&aB) + eW
	bm = eW + aA
	eX = bj + eE + (bm&(bk^bl) ^ bk) + (base.I32_rotl(bm, z) ^ base.I32_rotl(bm, A) ^ base.I32_rotl(bm, B)) + 1925078388
	aF = base.I32_rotl(aE, C) ^ base.I32_rotl(aE, D) ^ base.I32_rotl(aE, E) + (aE&(aC^aD) ^ aC&aD) + eX
	bn = eX + aB
	eY = bk + eG + (bn&(bl^bm) ^ bl) + (base.I32_rotl(bn, z) ^ base.I32_rotl(bn, A) ^ base.I32_rotl(bn, B)) - 2132889090
	bC = base.I32_rotl(aF, C) ^ base.I32_rotl(aF, D) ^ base.I32_rotl(aF, E) + (aF&(aE^aD) ^ aE&aD) + eY
	bL = aC + eY
	eZ = bl + eI + (bL&(bn^bm) ^ bm) + (base.I32_rotl(bL, z) ^ base.I32_rotl(bL, A) ^ base.I32_rotl(bL, B)) - 1680079193
	bY = base.I32_rotl(bC, C) ^ base.I32_rotl(bC, D) ^ base.I32_rotl(bC, E) + (bC&(aE^aF) ^ aE&aF) + eZ
	bZ = aD + eZ
	e0 = bm + eK + (bZ&(bn^bL) ^ bn) + (base.I32_rotl(bZ, z) ^ base.I32_rotl(bZ, A) ^ base.I32_rotl(bZ, B)) - 1046744716
	bM = bY
	b0 = bZ
	e1 = aF
	U = base.I32_rotl(bY, C) ^ base.I32_rotl(bY, D) ^ base.I32_rotl(bY, E) + (bY&(aF^bC) ^ aF&bC) + e0
	e2 = bn
	aG = aE + e0
	cc = bL
	cd = bC
	V = 10904608
	k = cb
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	cC = 9
	o = 2
	gG = *(*int32)(unsafe.Add(a, uint32(c+(k+cC)&cC<<(uint(o)%32))))
	e3 = 1
	e4 = c + (k+e3)&cC<<(uint(o)%32)
	ce = *(*int32)(unsafe.Add(a, uint32(e4)))
	i = 10
	gH = *(*int32)(unsafe.Add(a, uint32(c+(k+i)&i<<(uint(o)%32))))
	cD = 8
	e5 = k & cD
	G = c + e5<<(uint(o)%32)
	cE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bo = 25
	L = 14
	aH = 3
	W = 15
	cf = *(*int32)(unsafe.Add(a, uint32(c+(k-e3)&W<<(uint(o)%32))))
	N = 13
	e6 = ce + gH + (base.I32_rotl(cE, bo) ^ base.I32_rotl(cE, L) ^ int32(uint32(cE)>>(uint(aH)%32))) + (base.I32_rotl(cf, W) ^ base.I32_rotl(cf, N) ^ int32(uint32(cf)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6
	e7 = c + (k+o)&i<<(uint(o)%32)
	gI = *(*int32)(unsafe.Add(a, uint32(e7)))
	cF = 11
	gJ = *(*int32)(unsafe.Add(a, uint32(c+(k+cF)&cF<<(uint(o)%32))))
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+(k+L)&L<<(uint(o)%32))))
	bN = gK + (gG + (base.I32_rotl(ce, bo) ^ base.I32_rotl(ce, L) ^ int32(uint32(ce)>>(uint(aH)%32)))) + (base.I32_rotl(cg, W) ^ base.I32_rotl(cg, N) ^ int32(uint32(cg)>>(uint(i)%32)))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e8 = gI + (gJ + (base.I32_rotl(bN, W) ^ base.I32_rotl(bN, N) ^ int32(uint32(bN)>>(uint(i)%32)))) + (base.I32_rotl(cG, bo) ^ base.I32_rotl(cG, L) ^ int32(uint32(cG)>>(uint(aH)%32)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	e9 = c + (k+aH)&cF<<(uint(o)%32)
	gL = *(*int32)(unsafe.Add(a, uint32(e9)))
	cH = 12
	gM = *(*int32)(unsafe.Add(a, uint32(c+(k+cH)&cH<<(uint(o)%32))))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fa = gL + (gM + (base.I32_rotl(cI, bo) ^ base.I32_rotl(cI, L) ^ int32(uint32(cI)>>(uint(aH)%32)))) + (base.I32_rotl(cJ, W) ^ base.I32_rotl(cJ, N) ^ int32(uint32(cJ)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	fb = c + (k+4)&cH<<(uint(o)%32)
	gN = *(*int32)(unsafe.Add(a, uint32(fb)))
	gO = *(*int32)(unsafe.Add(a, uint32(c+(k+N)&N<<(uint(o)%32))))
	cK = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fc = gN + (gO + (base.I32_rotl(cK, bo) ^ base.I32_rotl(cK, L) ^ int32(uint32(cK)>>(uint(aH)%32)))) + (base.I32_rotl(cL, W) ^ base.I32_rotl(cL, N) ^ int32(uint32(cL)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = c + (k+5)&N<<(uint(o)%32)
	gP = *(*int32)(unsafe.Add(a, uint32(fd)))
	cM = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fe = cg + gP + (base.I32_rotl(cM, bo) ^ base.I32_rotl(cM, L) ^ int32(uint32(cM)>>(uint(aH)%32))) + (base.I32_rotl(cN, W) ^ base.I32_rotl(cN, N) ^ int32(uint32(cN)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	ff = c + (k+6)&L<<(uint(o)%32)
	gQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fg = cf + gQ + (base.I32_rotl(cO, bo) ^ base.I32_rotl(cO, L) ^ int32(uint32(cO)>>(uint(aH)%32))) + (base.I32_rotl(cP, W) ^ base.I32_rotl(cP, N) ^ int32(uint32(cP)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	aI = 7
	fh = c + (k+aI)&W<<(uint(o)%32)
	gR = *(*int32)(unsafe.Add(a, uint32(fh)))
	cQ = *(*int32)(unsafe.Add(a, uint32(c+(e5^cD)<<(uint(o)%32))))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fi = gR + bN + (base.I32_rotl(cQ, bo) ^ base.I32_rotl(cQ, L) ^ int32(uint32(cQ)>>(uint(aH)%32))) + (base.I32_rotl(cR, W) ^ base.I32_rotl(cR, N) ^ int32(uint32(cR)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	gS = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	bp = 26
	bq = 21
	fj = gS + (e2 + (base.I32_rotl(aG, bp) ^ base.I32_rotl(aG, bq) ^ base.I32_rotl(aG, aI)) + ((b0^cc)&aG ^ cc)) + bN
	br = 30
	bs = 19
	aJ = fj + (base.I32_rotl(U, br) ^ base.I32_rotl(U, bs) ^ base.I32_rotl(U, i) + (U&(bM^cd) ^ bM&cd))
	gT = *(*int32)(unsafe.Add(a, uint32(V+68)))
	bt = fj + e1
	fk = gT + cc + (bt&(b0^aG) ^ b0) + (base.I32_rotl(bt, bp) ^ base.I32_rotl(bt, bq) ^ base.I32_rotl(bt, aI)) + e6
	aK = base.I32_rotl(aJ, br) ^ base.I32_rotl(aJ, bs) ^ base.I32_rotl(aJ, i) + (aJ&(bM^U) ^ bM&U) + fk
	gU = *(*int32)(unsafe.Add(a, uint32(V+72)))
	bu = fk + cd
	fl = gU + b0 + e8 + (bu&(bt^aG) ^ aG) + (base.I32_rotl(bu, bp) ^ base.I32_rotl(bu, bq) ^ base.I32_rotl(bu, aI))
	aL = base.I32_rotl(aK, br) ^ base.I32_rotl(aK, bs) ^ base.I32_rotl(aK, i) + (aK&(U^aJ) ^ U&aJ) + fl
	gV = *(*int32)(unsafe.Add(a, uint32(V+76)))
	bv = bM + fl
	fm = gV + aG + fa + (bv&(bt^bu) ^ bt) + (base.I32_rotl(bv, bp) ^ base.I32_rotl(bv, bq) ^ base.I32_rotl(bv, aI))
	aM = base.I32_rotl(aL, br) ^ base.I32_rotl(aL, bs) ^ base.I32_rotl(aL, i) + (aL&(aJ^aK) ^ aJ&aK) + fm
	gW = *(*int32)(unsafe.Add(a, uint32(V+80)))
	bw = U + fm
	fn = gW + bt + fc + (bw&(bv^bu) ^ bu) + (base.I32_rotl(bw, bp) ^ base.I32_rotl(bw, bq) ^ base.I32_rotl(bw, aI))
	X = base.I32_rotl(aM, br) ^ base.I32_rotl(aM, bs) ^ base.I32_rotl(aM, i) + (aM&(aL^aK) ^ aL&aK) + fn
	gX = *(*int32)(unsafe.Add(a, uint32(V+84)))
	aN = aJ + fn
	fo = gX + bu + fe + (aN&(bv^bw) ^ bv) + (base.I32_rotl(aN, bp) ^ base.I32_rotl(aN, bq) ^ base.I32_rotl(aN, aI))
	bx = base.I32_rotl(X, br) ^ base.I32_rotl(X, bs) ^ base.I32_rotl(X, i) + (X&(aM^aL) ^ aM&aL) + fo
	gY = *(*int32)(unsafe.Add(a, uint32(V+88)))
	bD = fo + aK
	fp = gY + bv + fg + (bD&(bw^aN) ^ bw) + (base.I32_rotl(bD, bp) ^ base.I32_rotl(bD, bq) ^ base.I32_rotl(bD, aI))
	bO = base.I32_rotl(bx, br) ^ base.I32_rotl(bx, bs) ^ base.I32_rotl(bx, i) + (bx&(aM^X) ^ aM&X) + fp
	gZ = *(*int32)(unsafe.Add(a, uint32(V+92)))
	bP = aL + fp
	fq = gZ + bw + fi + (bP&(aN^bD) ^ aN) + (base.I32_rotl(bP, bp) ^ base.I32_rotl(bP, bq) ^ base.I32_rotl(bP, aI))
	fr = base.I32_rotl(bO, br) ^ base.I32_rotl(bO, bs) ^ base.I32_rotl(bO, i) + (bO&(X^bx) ^ X&bx) + fq
	fs = aM + fq
	if uint32(k) < 56 {
		bM = bO
		b0 = bP
		e1 = X
		U = fr
		e2 = aN
		aG = fs
		cc = bD
		cd = bx
		V = V + 32
		k = k + cD
		goto g
	}
	ft = aN + cA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ft
	fu = bD + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fu
	fv = bP + bK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv
	fw = fs + T
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fw
	fx = X + cB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fx
	fy = bx + bX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = bO + bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fz
	fA = fr + K
	*(*int32)(unsafe.Add(a, uint32(l0))) = fA
	fB = eh - 1
	if fB != 0 {
		e = e - -64
		eh = fB
		K = fA
		T = fw
		bB = fz
		bK = fv
		bW = fu
		bX = fy
		cA = ft
		cB = fx
		goto f
	}
	fC = ca + bV&-64
	b1 = bV & 63
	goto e
h:
	if l2 != 0 {
		goto i
	}
j:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gj + l2
	m.StepsLeft = l
	return 1
b:
	ch = l0 + 40
	cU = ch + b2
	if uint32(l2+b2|l2) < 64 {
		goto h
	}
	b3 = 64 - b2
	if b3 != 0 {
		goto k
	}
l:
	fE = m.G0
	b = fE + -64
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ch
	cV = 1
	H = fM
	O = fI
	by = fL
	bE = fH
	bQ = fG
	bR = fK
	ci = fF
	cj = fJ
m:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 16711935
	p = 8
	q = 24
	cX = base.I32_rotr(cW&f, p) | base.I32_rotr(cW, q)&f
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	b4 = 16
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	cY = fN | (fO<<(uint(b4)%32) | fP<<(uint(q)%32) | fQ<<(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	cZ = fR | (fS<<(uint(b4)%32) | fT<<(uint(q)%32) | fU<<(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	c0 = fV | (fW<<(uint(b4)%32) | fX<<(uint(q)%32) | fY<<(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = base.I32_rotr(c1&f, p) | base.I32_rotr(c1, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = base.I32_rotr(c3&f, p) | base.I32_rotr(c3, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = base.I32_rotr(c5&f, p) | base.I32_rotr(c5, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c8 = base.I32_rotr(c7&f, p) | base.I32_rotr(c7, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	da = base.I32_rotr(c9&f, p) | base.I32_rotr(c9, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dc = base.I32_rotr(db&f, p) | base.I32_rotr(db, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	de = base.I32_rotr(dd&f, p) | base.I32_rotr(dd, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dg = base.I32_rotr(df&f, p) | base.I32_rotr(df, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	di = base.I32_rotr(dh&f, p) | base.I32_rotr(dh, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dk = base.I32_rotr(dj&f, p) | base.I32_rotr(dj, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dm = base.I32_rotr(dl&f, p) | base.I32_rotr(dl, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+60))
	do = base.I32_rotr(dn&f, p) | base.I32_rotr(dn, q)&f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	r = 26
	s = 21
	t = 7
	dp = base.I32_rotl(O, r) ^ base.I32_rotl(O, s) ^ base.I32_rotl(O, t) + ci + ((bE^bQ)&O ^ bQ) + cX + 1116352408
	u = 30
	v = 19
	w = 10
	Y = dp + ((by^bR)&H ^ by&bR + (base.I32_rotl(H, u) ^ base.I32_rotl(H, v) ^ base.I32_rotl(H, w)))
	aO = dp + cj
	dq = bQ + (aO&(O^bE) ^ bE) + (base.I32_rotl(aO, r) ^ base.I32_rotl(aO, s) ^ base.I32_rotl(aO, t)) + cY + 1899447441
	Z = base.I32_rotl(Y, u) ^ base.I32_rotl(Y, v) ^ base.I32_rotl(Y, w) + (Y&(H^by) ^ H&by) + dq
	aP = dq + bR
	dr = cZ + bE + (aP&(aO^O) ^ O) + (base.I32_rotl(aP, r) ^ base.I32_rotl(aP, s) ^ base.I32_rotl(aP, t)) - 1245643825
	aa = base.I32_rotl(Z, u) ^ base.I32_rotl(Z, v) ^ base.I32_rotl(Z, w) + (Z&(Y^H) ^ Y&H) + dr
	aQ = dr + by
	ds = c0 + O + (aQ&(aO^aP) ^ aO) + (base.I32_rotl(aQ, r) ^ base.I32_rotl(aQ, s) ^ base.I32_rotl(aQ, t)) - 373957723
	ab = base.I32_rotl(aa, u) ^ base.I32_rotl(aa, v) ^ base.I32_rotl(aa, w) + (aa&(Y^Z) ^ Y&Z) + ds
	aR = H + ds
	dt = aO + c2 + (aR&(aQ^aP) ^ aP) + (base.I32_rotl(aR, r) ^ base.I32_rotl(aR, s) ^ base.I32_rotl(aR, t)) + 961987163
	ac = base.I32_rotl(ab, u) ^ base.I32_rotl(ab, v) ^ base.I32_rotl(ab, w) + (ab&(Z^aa) ^ Z&aa) + dt
	aS = Y + dt
	du = aP + c4 + (aS&(aQ^aR) ^ aQ) + (base.I32_rotl(aS, r) ^ base.I32_rotl(aS, s) ^ base.I32_rotl(aS, t)) + 1508970993
	ad = base.I32_rotl(ac, u) ^ base.I32_rotl(ac, v) ^ base.I32_rotl(ac, w) + (ac&(ab^aa) ^ ab&aa) + du
	aT = Z + du
	dv = aQ + c6 + (aT&(aS^aR) ^ aR) + (base.I32_rotl(aT, r) ^ base.I32_rotl(aT, s) ^ base.I32_rotl(aT, t)) - 1841331548
	ae = base.I32_rotl(ad, u) ^ base.I32_rotl(ad, v) ^ base.I32_rotl(ad, w) + (ad&(ac^ab) ^ ac&ab) + dv
	aU = dv + aa
	dw = aR + c8 + (aU&(aT^aS) ^ aS) + (base.I32_rotl(aU, r) ^ base.I32_rotl(aU, s) ^ base.I32_rotl(aU, t)) - 1424204075
	af = base.I32_rotl(ae, u) ^ base.I32_rotl(ae, v) ^ base.I32_rotl(ae, w) + (ae&(ac^ad) ^ ac&ad) + dw
	aV = dw + ab
	dx = aS + da + (aV&(aT^aU) ^ aT) + (base.I32_rotl(aV, r) ^ base.I32_rotl(aV, s) ^ base.I32_rotl(aV, t)) - 670586216
	ag = base.I32_rotl(af, u) ^ base.I32_rotl(af, v) ^ base.I32_rotl(af, w) + (af&(ad^ae) ^ ad&ae) + dx
	aW = ac + dx
	dy = aT + dc + (aW&(aU^aV) ^ aU) + (base.I32_rotl(aW, r) ^ base.I32_rotl(aW, s) ^ base.I32_rotl(aW, t)) + 310598401
	ah = base.I32_rotl(ag, u) ^ base.I32_rotl(ag, v) ^ base.I32_rotl(ag, w) + (ag&(ae^af) ^ ae&af) + dy
	aX = dy + ad
	dz = aU + de + (aX&(aV^aW) ^ aV) + (base.I32_rotl(aX, r) ^ base.I32_rotl(aX, s) ^ base.I32_rotl(aX, t)) + 607225278
	ai = base.I32_rotl(ah, u) ^ base.I32_rotl(ah, v) ^ base.I32_rotl(ah, w) + (ah&(ag^af) ^ ag&af) + dz
	aY = dz + ae
	dA = aV + dg + (aY&(aX^aW) ^ aW) + (base.I32_rotl(aY, r) ^ base.I32_rotl(aY, s) ^ base.I32_rotl(aY, t)) + 1426881987
	aj = base.I32_rotl(ai, u) ^ base.I32_rotl(ai, v) ^ base.I32_rotl(ai, w) + (ai&(ah^ag) ^ ah&ag) + dA
	aZ = dA + af
	dB = aW + di + (aZ&(aX^aY) ^ aX) + (base.I32_rotl(aZ, r) ^ base.I32_rotl(aZ, s) ^ base.I32_rotl(aZ, t)) + 1925078388
	ak = base.I32_rotl(aj, u) ^ base.I32_rotl(aj, v) ^ base.I32_rotl(aj, w) + (aj&(ah^ai) ^ ah&ai) + dB
	a0 = dB + ag
	dC = aX + dk + (a0&(aY^aZ) ^ aY) + (base.I32_rotl(a0, r) ^ base.I32_rotl(a0, s) ^ base.I32_rotl(a0, t)) - 2132889090
	bz = base.I32_rotl(ak, u) ^ base.I32_rotl(ak, v) ^ base.I32_rotl(ak, w) + (ak&(aj^ai) ^ aj&ai) + dC
	bF = ah + dC
	dD = aY + dm + (bF&(a0^aZ) ^ aZ) + (base.I32_rotl(bF, r) ^ base.I32_rotl(bF, s) ^ base.I32_rotl(bF, t)) - 1680079193
	bS = base.I32_rotl(bz, u) ^ base.I32_rotl(bz, v) ^ base.I32_rotl(bz, w) + (bz&(aj^ak) ^ aj&ak) + dD
	bT = ai + dD
	dE = aZ + do + (bT&(a0^bF) ^ a0) + (base.I32_rotl(bT, r) ^ base.I32_rotl(bT, s) ^ base.I32_rotl(bT, t)) - 1046744716
	bG = bS
	bU = bT
	dF = ak
	P = base.I32_rotl(bS, u) ^ base.I32_rotl(bS, v) ^ base.I32_rotl(bS, w) + (bS&(ak^bz) ^ ak&bz) + dE
	dG = a0
	al = aj + dE
	b5 = bF
	b6 = bz
	Q = 10904608
	j = b4
n:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	ck = 9
	n = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(b+(j+ck)&ck<<(uint(n)%32))))
	dH = 1
	dI = b + (j+dH)&ck<<(uint(n)%32)
	b7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	h = 10
	f0 = *(*int32)(unsafe.Add(a, uint32(b+(j+h)&h<<(uint(n)%32))))
	cl = 8
	dJ = j & cl
	F = b + dJ<<(uint(n)%32)
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a1 = 25
	I = 14
	am = 3
	R = 15
	b8 = *(*int32)(unsafe.Add(a, uint32(b+(j-dH)&R<<(uint(n)%32))))
	J = 13
	dK = b7 + f0 + (base.I32_rotl(cm, a1) ^ base.I32_rotl(cm, I) ^ int32(uint32(cm)>>(uint(am)%32))) + (base.I32_rotl(b8, R) ^ base.I32_rotl(b8, J) ^ int32(uint32(b8)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK
	dL = b + (j+n)&h<<(uint(n)%32)
	f1 = *(*int32)(unsafe.Add(a, uint32(dL)))
	cn = 11
	f2 = *(*int32)(unsafe.Add(a, uint32(b+(j+cn)&cn<<(uint(n)%32))))
	f3 = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+(j+I)&I<<(uint(n)%32))))
	bH = f3 + (fZ + (base.I32_rotl(b7, a1) ^ base.I32_rotl(b7, I) ^ int32(uint32(b7)>>(uint(am)%32)))) + (base.I32_rotl(b9, R) ^ base.I32_rotl(b9, J) ^ int32(uint32(b9)>>(uint(h)%32)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = f1 + (f2 + (base.I32_rotl(bH, R) ^ base.I32_rotl(bH, J) ^ int32(uint32(bH)>>(uint(h)%32)))) + (base.I32_rotl(co, a1) ^ base.I32_rotl(co, I) ^ int32(uint32(co)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	dN = b + (j+am)&cn<<(uint(n)%32)
	f4 = *(*int32)(unsafe.Add(a, uint32(dN)))
	cp = 12
	f5 = *(*int32)(unsafe.Add(a, uint32(b+(j+cp)&cp<<(uint(n)%32))))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dO = f4 + (f5 + (base.I32_rotl(cq, a1) ^ base.I32_rotl(cq, I) ^ int32(uint32(cq)>>(uint(am)%32)))) + (base.I32_rotl(cr, R) ^ base.I32_rotl(cr, J) ^ int32(uint32(cr)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	dP = b + (j+4)&cp<<(uint(n)%32)
	f6 = *(*int32)(unsafe.Add(a, uint32(dP)))
	f7 = *(*int32)(unsafe.Add(a, uint32(b+(j+J)&J<<(uint(n)%32))))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dQ = f6 + (f7 + (base.I32_rotl(cs, a1) ^ base.I32_rotl(cs, I) ^ int32(uint32(cs)>>(uint(am)%32)))) + (base.I32_rotl(ct, R) ^ base.I32_rotl(ct, J) ^ int32(uint32(ct)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	dR = b + (j+5)&J<<(uint(n)%32)
	f8 = *(*int32)(unsafe.Add(a, uint32(dR)))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dS = b9 + f8 + (base.I32_rotl(cu, a1) ^ base.I32_rotl(cu, I) ^ int32(uint32(cu)>>(uint(am)%32))) + (base.I32_rotl(cv, R) ^ base.I32_rotl(cv, J) ^ int32(uint32(cv)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	dT = b + (j+6)&I<<(uint(n)%32)
	f9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dU = b8 + f9 + (base.I32_rotl(cw, a1) ^ base.I32_rotl(cw, I) ^ int32(uint32(cw)>>(uint(am)%32))) + (base.I32_rotl(cx, R) ^ base.I32_rotl(cx, J) ^ int32(uint32(cx)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	an = 7
	dV = b + (j+an)&R<<(uint(n)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(dV)))
	cy = *(*int32)(unsafe.Add(a, uint32(b+(dJ^cl)<<(uint(n)%32))))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dW = ga + bH + (base.I32_rotl(cy, a1) ^ base.I32_rotl(cy, I) ^ int32(uint32(cy)>>(uint(am)%32))) + (base.I32_rotl(cz, R) ^ base.I32_rotl(cz, J) ^ int32(uint32(cz)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	gb = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	a2 = 26
	a3 = 21
	dX = gb + (dG + (base.I32_rotl(al, a2) ^ base.I32_rotl(al, a3) ^ base.I32_rotl(al, an)) + ((bU^b5)&al ^ b5)) + bH
	a4 = 30
	a5 = 19
	ao = dX + (base.I32_rotl(P, a4) ^ base.I32_rotl(P, a5) ^ base.I32_rotl(P, h) + (P&(bG^b6) ^ bG&b6))
	gc = *(*int32)(unsafe.Add(a, uint32(Q+68)))
	a6 = dX + dF
	dY = gc + b5 + (a6&(bU^al) ^ bU) + (base.I32_rotl(a6, a2) ^ base.I32_rotl(a6, a3) ^ base.I32_rotl(a6, an)) + dK
	ap = base.I32_rotl(ao, a4) ^ base.I32_rotl(ao, a5) ^ base.I32_rotl(ao, h) + (ao&(bG^P) ^ bG&P) + dY
	gd = *(*int32)(unsafe.Add(a, uint32(Q+72)))
	a7 = dY + b6
	dZ = gd + bU + dM + (a7&(a6^al) ^ al) + (base.I32_rotl(a7, a2) ^ base.I32_rotl(a7, a3) ^ base.I32_rotl(a7, an))
	aq = base.I32_rotl(ap, a4) ^ base.I32_rotl(ap, a5) ^ base.I32_rotl(ap, h) + (ap&(P^ao) ^ P&ao) + dZ
	ge = *(*int32)(unsafe.Add(a, uint32(Q+76)))
	a8 = bG + dZ
	d0 = ge + al + dO + (a8&(a6^a7) ^ a6) + (base.I32_rotl(a8, a2) ^ base.I32_rotl(a8, a3) ^ base.I32_rotl(a8, an))
	ar = base.I32_rotl(aq, a4) ^ base.I32_rotl(aq, a5) ^ base.I32_rotl(aq, h) + (aq&(ao^ap) ^ ao&ap) + d0
	gf = *(*int32)(unsafe.Add(a, uint32(Q+80)))
	a9 = P + d0
	d1 = gf + a6 + dQ + (a9&(a8^a7) ^ a7) + (base.I32_rotl(a9, a2) ^ base.I32_rotl(a9, a3) ^ base.I32_rotl(a9, an))
	S = base.I32_rotl(ar, a4) ^ base.I32_rotl(ar, a5) ^ base.I32_rotl(ar, h) + (ar&(aq^ap) ^ aq&ap) + d1
	gg = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	as = ao + d1
	d2 = gg + a7 + dS + (as&(a8^a9) ^ a8) + (base.I32_rotl(as, a2) ^ base.I32_rotl(as, a3) ^ base.I32_rotl(as, an))
	ba = base.I32_rotl(S, a4) ^ base.I32_rotl(S, a5) ^ base.I32_rotl(S, h) + (S&(ar^aq) ^ ar&aq) + d2
	gh = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	bA = d2 + ap
	d3 = gh + a8 + dU + (bA&(a9^as) ^ a9) + (base.I32_rotl(bA, a2) ^ base.I32_rotl(bA, a3) ^ base.I32_rotl(bA, an))
	bI = base.I32_rotl(ba, a4) ^ base.I32_rotl(ba, a5) ^ base.I32_rotl(ba, h) + (ba&(ar^S) ^ ar&S) + d3
	gi = *(*int32)(unsafe.Add(a, uint32(Q+92)))
	bJ = aq + d3
	d4 = gi + a9 + dW + (bJ&(as^bA) ^ as) + (base.I32_rotl(bJ, a2) ^ base.I32_rotl(bJ, a3) ^ base.I32_rotl(bJ, an))
	d5 = base.I32_rotl(bI, a4) ^ base.I32_rotl(bI, a5) ^ base.I32_rotl(bI, h) + (bI&(S^ba) ^ S&ba) + d4
	d6 = ar + d4
	if uint32(j) < 56 {
		bG = bI
		bU = bJ
		dF = S
		P = d5
		dG = as
		al = d6
		b5 = bA
		b6 = ba
		Q = Q + 32
		j = j + cl
		goto n
	}
	d7 = as + ci
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d7
	d8 = bA + bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = bJ + bE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d9
	ea = d6 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ea
	eb = S + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eb
	ec = ba + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ec
	ed = bI + by
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ed
	ee = d5 + H
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee
	ef = cV - 1
	if ef != 0 {
		d = d - -64
		cV = ef
		H = ee
		O = ea
		by = ed
		bE = d9
		bQ = d8
		bR = ec
		ci = d7
		cj = eb
		goto m
	}
	base.MemoryFill(m, ch, int32(0), int32(68))
	ca = l1 + b3
	bV = l2 - b3
	goto c
k:
	base.MemoryCopy(m, cU, l1, b3)
	goto l
i:
	base.MemoryCopy(m, cU, l1, l2)
	goto j
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, c, l, n, o, p, q, r, s, d, t int32
	var u, v, w, x, y, z, e, A int32
	if l4 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l3) < uint32(l5) {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+780)))
	if n&1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+776))
	switch o {
	case 0, 3:
		goto b
	case 1:
		goto g
	default:
	}
h:
	d = l0 + 624
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if t&2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	w = Fn9039(m, d, l4, l1, l5)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549877)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 102, e, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn9051(m, l0, l1, l2, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn9048(m, l0, 0, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549877)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+784))
	m.StepsLeft = a - 1
	r = Fn9036(m, l0+624, l0+32, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+776)) = 2
	goto h
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	m.StepsLeft = a
	return 1
i:
	m.StepsLeft = a - 1
	u = Fn9038(m, d, l4, l1, l5)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, o, e, h, k, f, g, c, l, p, n, d int32
	if l2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = i + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o + base.B2i32(uint32(j) < uint32(i)) + int32(uint32(l2)>>29)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e != 0 {
		goto b
	}
	g = l1
	c = l2
c:
	l = int32(uint32(c) >> 6)
	if l != 0 {
		goto d
	}
	n = g
	d = c
e:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+40, n, d)
a:
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	Fn9520(m, l0, g, l)
	a = m.M
	b = m.StepsLeft
	n = g + c&-64
	d = c & 63
	goto e
f:
	if l2 != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p + l2
	m.StepsLeft = b
	return 1
b:
	h = l0 + 40
	k = h + e
	if uint32(l2+e|l2) < 64 {
		goto f
	}
	f = 64 - e
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn9520(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, h, int32(0), int32(68))
	g = l1 + f
	c = l2 - f
	goto c
i:
	base.MemoryCopy(m, k, l1, f)
	goto j
g:
	base.MemoryCopy(m, k, l1, l2)
	goto h
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, o, e, h, k, f, g, c, l, p, n, d int32
	if l2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + base.B2i32(uint32(j) < uint32(i)) + int32(uint32(l2)>>29)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto b
	}
	g = l1
	c = l2
c:
	l = int32(uint32(c) >> 6)
	if l != 0 {
		goto d
	}
	n = g
	d = c
e:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+28, n, d)
a:
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	Fn9550(m, l0, g, l)
	a = m.M
	b = m.StepsLeft
	n = g + c&-64
	d = c & 63
	goto e
f:
	if l2 != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p + l2
	m.StepsLeft = b
	return 1
b:
	h = l0 + 28
	k = h + e
	if uint32(l2+e|l2) < 64 {
		goto f
	}
	f = 64 - e
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn9550(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, h, int32(0), int32(68))
	g = l1 + f
	c = l2 - f
	goto c
i:
	base.MemoryCopy(m, k, l1, f)
	goto j
g:
	base.MemoryCopy(m, k, l1, l2)
	goto h
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, q, r, b, j, d, k, e, l, n, o, f, g int32
	var s, t, u, v, w, x, y, z, p, h, A, B, C, D, E, F int64
	var G, H int64
	i = 0
	m.StepsLeft = c - 1
	q = Fn9637(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		g = i
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 16 {
		g = i
		goto a
	}
	b = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto d
	}
	d = 2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto f
	}
	e = 4
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if e != 0 {
		goto j
	}
	n = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h ^ 8387220255154660723
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o != 0 {
		goto l
	}
	f = 16
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p ^ 8317987319222330741
	if f == 16 {
		goto n
	}
o:
	A = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = H
	g = 1
a:
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
c:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	m.StepsLeft = c
	return 1
d:
	d = j
	goto e
f:
	e = k
	goto g
h:
	l = d
	goto i
j:
	n = e
	goto k
l:
	f = o
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h ^ 7237128888997146499
	goto o
}
func Fn9652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, f, e, d, g, K int32
	var L, h, N, O, i, P, Q, R int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11758(m, 68, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	o = Fn8904(m, l, n, c+20, c+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	s = Fn8904(m, q, r, c+28, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	w = Fn8904(m, u, v, c+36, c+40)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	A = Fn8904(m, y, z, c+44, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	E = Fn8904(m, C, D, c+52, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	I = Fn8904(m, G, H, c+60, c - -64)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	f = 8
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	i = 1
g:
	if i != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn9653(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	K = Fn8454(m, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = L
		goto f
	}
	i = 0
	goto g
}
func Fn9711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, f, k, g, h, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var d int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11758(m, 28, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto h
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn8904(m, n, o, c+12, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	t = Fn8904(m, r, s, c+20, c+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		m.StepsLeft = b
		return c
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn7030(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7030(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn11763(m, A, B, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11763(m, D, E, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn8669(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	h = Fn8669(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, e, f, g, h, s, t, u, v, i, w, x, y, j int32
	var z, A, k, l, B, C, D, n, o, E, F, p int32
	var q int64
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8542718
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8441939)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 182, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8436853)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 201, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	k = A - 2
	if k != 0 {
		goto d
	}
	l = -1
e:
	p = l
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return p
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, d+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = F
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	l = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto h
}
func Fn10006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, am, an, e, ao, ap, j, k, aq, ar, f, as, J, K, L, g int32
	var N, l, O, n, at, o, au, P, av, aw, Q, ax, ay, R, az, aA int32
	var v, w, x, S, y, z, T, U, aB, aC, V, A, W, X, Y, B int32
	var C, p, q, aD, aE, h, aF, i, Z, r, aa, s, aG, t, aH, ab int32
	var aI, aJ, ac, aK, aL, ad, aM, aN, D, E, F, ae, G, H, af, ag int32
	var aO, aP, ah, I, ai, aj, ak, c, d, al int32
	u = 0
	if l2&4 != 0 {
		goto c
	}
	e = 1
d:
	if l2&3 != 0 {
		goto e
	}
	al = e
f:
	m.StepsLeft = b
	return al
c:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	e = base.B2i32(am == an)
	goto d
e:
	if l2&2 == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao&1 == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto b
	}
	j = 0
	k = 1
	if e == j {
		c = j
		d = k
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aq != ar {
		c = j
		d = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if f != as {
		c = j
		d = k
		goto a
	}
	J = 9
	K = l0 + J
	L = l1 + J
	g = 0
	if f == g {
		goto g
	}
	N = f & 3
	if 4 <= uint32(f) {
		goto h
	}
	x = g
	S = g
i:
	y = K + x
	z = L + x
	T = S
	U = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	V = aB ^ aC | T
	A = 1
	W = U - A
	if W != 0 {
		y = y + A
		z = z + A
		T = V
		U = W
		goto j
	}
	X = V
k:
	Y = X & 255
l:
	c = base.B2i32(Y == 0)
	d = k
a:
	al = c & d
	goto f
b:
	if l2&1 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if C == 0 {
		goto o
	}
	p = 0
	q = 1
	if e == p {
		c = p
		d = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aD != aE {
		c = p
		d = q
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if h != aF {
		c = p
		d = q
		goto a
	}
	i = 0
	if h == i {
		goto p
	}
	Z = h & 3
	if 4 <= uint32(h) {
		goto q
	}
	F = i
	ae = i
r:
	G = B + F
	H = C + F
	af = ae
	ag = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ah = aO ^ aP | af
	I = 1
	ai = ag - I
	if ai != 0 {
		G = G + I
		H = H + I
		af = ah
		ag = ai
		goto s
	}
	aj = ah
t:
	ak = aj & 255
u:
	c = base.B2i32(ak == 0)
	d = q
	goto a
g:
	Y = 0
	goto l
h:
	l = g
	O = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = K + l
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = L + l
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+P))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	Q = 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o+Q))))
	R = 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n+R))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o+R))))
	v = O | (at ^ au) | (av ^ aw) | (ax ^ ay) | (az ^ aA)
	w = l + 4
	if f&-4 != w {
		l = w
		O = v
		goto v
	}
	if N == 0 {
		X = v
		goto k
	}
	x = w
	S = v
	goto i
m:
	c = e
	d = u
	goto a
n:
	c = e
	d = u
	goto a
o:
	c = e
	d = u
	goto a
p:
	ak = 0
	goto u
q:
	r = i
	aa = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = B + r
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = C + r
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+ab))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
	ac = 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s+ac))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t+ac))))
	ad = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
	D = aa | (aG ^ aH) | (aI ^ aJ) | (aK ^ aL) | (aM ^ aN)
	E = r + 4
	if h&-4 != E {
		r = E
		aa = D
		goto w
	}
	if Z == 0 {
		aj = D
		goto t
	}
	F = E
	ae = D
	goto r
}
func Fn10136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, h, o, e, p, q, r, s, t, u, i, v, w int32
	var x, y, j, z, A, B, C, k, D, E, F, G, f, H, g int32
	_ = s
	d = 0
	l = m.G0
	c = l - 5664
	m.G0 = c
	if l0 == d {
		g = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+40))
	if n == 0 {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if l1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if l2 != o {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(b, uint32(h)+52))
	m.StepsLeft = a - 1
	s = Fn8542(m, q, l0, 32, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
b:
	m.G0 = c + 5664
	m.StepsLeft = a
	return g
e:
	u = *(*int32)(unsafe.Add(b, uint32(h)+32))
	switch u - 1454 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		f = d
	}
c:
	m.StepsLeft = a - 1
	Fn8450(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		g = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	k = c + 4096
	m.StepsLeft = a - 1
	D = Fn10137(m, l0, l1, k, c, e, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c, 4096)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, k, 1568)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = D
	goto c
g:
	j = c + 4096
	m.StepsLeft = a - 1
	z = Fn10137(m, l0, l1, j, c, e, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c, 3072)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, j, 1088)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = z
	goto c
f:
	i = c + 4096
	m.StepsLeft = a - 1
	v = Fn10137(m, l0, l1, i, c, e, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c, 2048)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, i, 768)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v
	goto c
}
func Fn10217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, h, i, c, q, r, j, s, k, l, d, g, t, u, v int32
	var w, x, y, z, A, B, C, n, D, E, F, G, H, I, f, J int32
	var o int32
	p = m.G0
	e = p - 128
	m.G0 = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+144))
	c = *(*int32)(unsafe.Add(b, uint32(i)+12))
	q = *(*int32)(unsafe.Add(b, uint32(i)+36))
	r = *(*int32)(unsafe.Add(b, uint32(h)+160))
	m.StepsLeft = a - 1
	j = Fn8596(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j <= 0 {
		goto c
	}
	k = 0
	l = base.B2i32(c == k)
	if l == k {
		goto d
	}
e:
	if l == 0 {
		goto f
	}
g:
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn8451(m, g, d, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn8457(m, g, l1, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn8457(m, g, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn8457(m, g, l3, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn8457(m, g, l4, l5)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 1 {
		f = d
		goto b
	}
	n = c << 1
	m.StepsLeft = a - 1
	D = Fn8459(m, g, e+n, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		f = d
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+160))
	m.StepsLeft = a - 1
	H = Fn8662(m, l6, q, e, n+j, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = base.B2i32(H == 0)
b:
	m.StepsLeft = a - 1
	Fn6422(m, e, 128)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = f
h:
	m.G0 = e + 128
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	o = 0
	goto h
d:
	base.MemoryCopy(m, e, l1, c)
	goto e
f:
	base.MemoryCopy(m, c+e, l2, c)
	goto g
}
func Fn10519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, d, j, e, k, s, t, u, v, l, w, n, x, o, y int32
	var z, p, A, q, B, f, g, h, C, D, E, F, G, c int32
	i = 0
	r = m.G0
	d = r + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 != 114 {
		c = i
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	k = e & 2
	if e&8 != 0 {
		goto d
	}
	if k == 0 {
		f = e
		g = l3
		h = l4
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, p, 8401747)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 243, q, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = p
b:
	m.G0 = d - -64
	m.StepsLeft = a
	return c
c:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	F = Fn8369(m, C, g, h, l1, j+9, l0+273, D, int32(uint32(f)>>3)&1, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
d:
	if k == 0 {
		goto e
	}
	l = 64
	if l4 == l {
		f = e
		g = l3
		h = l
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, n, 8401747)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 166, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = n
	goto b
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn10518(m, s, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = i
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	f = v
	g = d
	h = 64
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn10657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, H, d, I, p, f, q, J, r, s, g, t, K, L, u, h int32
	var v, N, w, x, i, O, P, y, j, Q, R, S, z, k, A, T int32
	var B, C, l, U, V, D, n, E, W, F, G, o, X, Y, e int32
	c = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	if l0 == c {
		e = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto d
	}
	f = l1
	q = p
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn24546(m, 8649589, q)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto k
	}
	r = f + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		f = r
		q = s
		goto j
	}
d:
	g = 0
l:
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0 + 8
	t = l0 + 264
	m.StepsLeft = a - 1
	K = Fn6739(m, g, d+12, 255, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = 0
	e = c
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
b:
	e = 1
	goto a
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	h = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn24546(m, 8398442, v)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto n
	}
	w = h + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		h = w
		v = x
		goto m
	}
f:
	i = 0
o:
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l0 + 268
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	P = *(*int32)(unsafe.Add(b, uint32(O)+144))
	y = *(*int32)(unsafe.Add(b, uint32(P)+12))
	j = l0 + 300
	m.StepsLeft = a - 1
	Q = Fn6739(m, i, d+8, y, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	e = c
	goto a
k:
	g = f
	goto l
c:
	m.StepsLeft = a
	return 0
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto h
	}
	k = l1
	A = z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn24546(m, 8802928, A)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto s
	}
	B = k + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		k = B
		A = C
		goto r
	}
h:
	l = 0
t:
	if l != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto i
	}
	n = l1
	E = D
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn24546(m, 8655281, E)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto x
	}
	F = n + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		n = F
		E = G
		goto w
	}
i:
	o = 0
y:
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	X = Fn6719(m, o, l0+304)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		e = c
		goto a
	}
	goto b
n:
	i = h
	goto o
p:
	S = *(*int32)(unsafe.Add(b, uint32(j)))
	if S == y {
		goto g
	}
	goto q
s:
	l = k
	goto t
u:
	m.StepsLeft = a - 1
	U = Fn6719(m, l, l0+308)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		e = c
		goto a
	}
	goto v
x:
	o = n
	goto y
}
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, l, n, o, e, p, f, q, g, r, s, h, t, u int32
	var v, w, x, i, y, z, A, B, C, D, E, F, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	d = Fn6434(m, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn6597(m, l4, c+12, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn10815(m, l0, l2, l3, g, f, d+8, d, 1, l5, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412417)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, 103, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11761(m, z, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6432(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
e:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6422(m, C, f)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11761(m, E, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		j = d
		goto f
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412417)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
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
	Fn11754(m, 9076928, 0, 8412417)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, 102, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, o, p, q, i, r, s, j, t, u, d, v, w int32
	var x, k, y, l, z, A, B, n, C, D, g int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == e {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6573(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if p&1 == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
e:
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 6
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
g:
	g = 1
b:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	d = Fn6431(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	l = Fn7016(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = 16
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494732)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 209, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6563(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494023)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524301, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494023)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524301, n, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6432(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var bZ, b0, cj, aG, bj, b1, aH, ck, cl, cm, cn, b, b2, p, r, Y int32
	var bk, bl, bm, bn, bo, bp, bq, br, h, Z, aI, aa, k, ab, aJ, ac int32
	var ad, bs, bt, bu, ae, af, ag, ah, bv, bw, bx, ai, aj, ak, al, by int32
	var bz, bA, am, s, t, d, u, aK, v, l, w, aL, x, y, z, A int32
	var B, C, D, E, F, G, an, bB, bC, b3, e, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b4, bD, b5, b6, b7, b8, b9 int32
	var a0, ao, bE, co, cp, cq, cr, cs, c, ca, q, H, ap, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, i, aq, a1, ar, n, as, a2, at, au, bN, bO int32
	var bP, av, aw, ax, ay, bQ, bR, bS, az, aA, aB, aC, bT, bU, bV, aD int32
	var I, J, f, K, a3, L, o, N, a4, O, P, Q, R, S, T, U int32
	var V, W, X, aE, bW, bX, cb, g, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, cc, bY, cd, ce, cf, cg, ch, ci, aF int32
	if l2 == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = bZ + l2<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b0
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cj + base.B2i32(uint32(b0) < uint32(bZ)) + int32(uint32(l2)>>29)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aG != 0 {
		goto c
	}
	a0 = l1
	ao = l2
d:
	bE = int32(uint32(ao) >> 6)
	if bE != 0 {
		goto e
	}
	ci = a0
	aF = ao
f:
	if aF == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aF
	if aF == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, ci, aF)
a:
	m.StepsLeft = j
	return 1
e:
	if bE != 0 {
		goto g
	}
b:
	ci = a0 + ao&-64
	aF = ao & 63
	goto f
h:
	if l2 != 0 {
		goto i
	}
j:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = co + l2
	m.StepsLeft = j
	return 1
c:
	bj = l0 + 24
	b1 = bj + aG
	if uint32(l2+aG|l2) < 64 {
		goto h
	}
	aH = 64 - aG
	if aH != 0 {
		goto k
	}
l:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bj
	b2 = 1
	p = cl
	r = cm
	Y = cn
	bk = ck
m:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	br = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = 3
	Z = base.I32_rotl(bo+((r^Y)&p^Y+bk), h)
	aI = 7
	aa = base.I32_rotl(Y+bm+(Z&(p^r)^r), aI)
	k = 11
	ab = base.I32_rotl(r+bn+(aa&(Z^p)^p), k)
	aJ = 19
	ac = base.I32_rotl(p+bl+(ab&(Z^aa)^Z), aJ)
	ad = base.I32_rotl(br+Z+(ac&(ab^aa)^aa), h)
	bs = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = base.I32_rotl(bu+aa+(ad&(ac^ab)^ab), aI)
	af = base.I32_rotl(bt+ab+(ae&(ac^ad)^ac), k)
	ag = base.I32_rotl(bs+ac+(af&(ae^ad)^ad), aJ)
	ah = base.I32_rotl(bq+ad+(ag&(af^ae)^ae), h)
	bv = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ai = base.I32_rotl(ae+bx+(ah&(af^ag)^af), aI)
	aj = base.I32_rotl(bw+af+(ai&(ag^ah)^ag), k)
	ak = base.I32_rotl(bv+ag+(aj&(ai^ah)^ah), aJ)
	al = base.I32_rotl(bp+ah+(ak&(ai^aj)^ai), h)
	by = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+52)))
	am = base.I32_rotl(ai+bA+(al&(ak^aj)^aj), aI)
	s = base.I32_rotl(bz+aj+(am&(ak^al)^ak), k)
	t = base.I32_rotl(by+ak+(s&(al^am)^al), aJ)
	d = 1518500249
	u = base.I32_rotl(bo+al+(t&(s|am)|s&am)+d, h)
	aK = 5
	v = base.I32_rotl(am+br+(u&(s|t)|s&t)+d, aK)
	l = 9
	w = base.I32_rotl(s+bq+(v&(u|t)|u&t)+d, l)
	aL = 13
	x = base.I32_rotl(t+bp+(w&(v|u)|v&u)+d, aL)
	y = base.I32_rotl(bm+u+(x&(v|w)|v&w)+d, h)
	z = base.I32_rotl(v+bu+(y&(x|w)|x&w)+d, aK)
	A = base.I32_rotl(w+bx+(z&(x|y)|x&y)+d, l)
	B = base.I32_rotl(x+bA+(A&(z|y)|z&y)+d, aL)
	C = base.I32_rotl(bn+y+(B&(z|A)|z&A)+d, h)
	D = base.I32_rotl(z+bt+(C&(B|A)|B&A)+d, aK)
	E = base.I32_rotl(A+bw+(D&(B|C)|B&C)+d, l)
	F = base.I32_rotl(B+bz+(E&(D|C)|D&C)+d, aL)
	G = base.I32_rotl(bl+C+(F&(D|E)|D&E)+d, h)
	an = base.I32_rotl(D+bs+(G&(F|E)|F&E)+d, aK)
	bB = base.I32_rotl(E+bv+(an&(F|G)|F&G)+d, l)
	bC = base.I32_rotl(F+by+(bB&(an|G)|an&G)+d, aL)
	b3 = bC ^ bB
	e = 1859775393
	aM = base.I32_rotl(bo+G+(b3^an)+e, h)
	aN = base.I32_rotl(an+bq+(aM^b3)+e, l)
	aO = base.I32_rotl(bB+br+(aN^(aM^bC))+e, k)
	aP = 15
	aQ = base.I32_rotl(bC+bp+(aN^aM^aO)+e, aP)
	aR = base.I32_rotl(bn+aM+(aO^aN^aQ)+e, h)
	aS = base.I32_rotl(aN+bw+(aO^aQ^aR)+e, l)
	aT = base.I32_rotl(aO+bt+(aS^(aQ^aR))+e, k)
	aU = base.I32_rotl(aQ+bz+(aS^aR^aT)+e, aP)
	aV = base.I32_rotl(bm+aR+(aT^aS^aU)+e, h)
	aW = base.I32_rotl(aS+bx+(aT^aU^aV)+e, l)
	aX = base.I32_rotl(aT+bu+(aW^(aU^aV))+e, k)
	aY = base.I32_rotl(aU+bA+(aW^aV^aX)+e, aP)
	aZ = base.I32_rotl(bl+aV+(aX^aW^aY)+e, h)
	b4 = bk + aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	bD = base.I32_rotl(aW+bv+(aX^aY^aZ)+e, l)
	b5 = bD + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b5
	b6 = base.I32_rotl(aX+bs+(aY^aZ^bD)+e, k)
	b7 = b6 + r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = base.I32_rotl(aY+by+(bD^aZ^b6)+e, aP) + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b8
	b9 = b2 - 1
	if b9 != 0 {
		b = b - -64
		b2 = b9
		p = b8
		r = b7
		Y = b5
		bk = b4
		goto m
	}
	base.MemoryFill(m, bj, int32(0), int32(68))
	a0 = l1 + aH
	ao = l2 - aH
	goto d
k:
	base.MemoryCopy(m, b1, l1, aH)
	goto l
i:
	base.MemoryCopy(m, b1, l1, l2)
	goto j
g:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = a0
	ca = bE
	q = cq
	H = cr
	ap = cs
	bF = cp
n:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = 3
	aq = base.I32_rotl(bJ+((H^ap)&q^ap+bF), i)
	a1 = 7
	ar = base.I32_rotl(ap+bH+(aq&(q^H)^H), a1)
	n = 11
	as = base.I32_rotl(H+bI+(ar&(aq^q)^q), n)
	a2 = 19
	at = base.I32_rotl(q+bG+(as&(aq^ar)^aq), a2)
	au = base.I32_rotl(bM+aq+(at&(as^ar)^ar), i)
	bN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = base.I32_rotl(bP+ar+(au&(at^as)^as), a1)
	aw = base.I32_rotl(bO+as+(av&(at^au)^at), n)
	ax = base.I32_rotl(bN+at+(aw&(av^au)^au), a2)
	ay = base.I32_rotl(bL+au+(ax&(aw^av)^av), i)
	bQ = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bR = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bS = *(*int32)(unsafe.Add(a, uint32(c+36)))
	az = base.I32_rotl(av+bS+(ay&(aw^ax)^aw), a1)
	aA = base.I32_rotl(bR+aw+(az&(ax^ay)^ax), n)
	aB = base.I32_rotl(bQ+ax+(aA&(az^ay)^ay), a2)
	aC = base.I32_rotl(bK+ay+(aB&(az^aA)^az), i)
	bT = *(*int32)(unsafe.Add(a, uint32(c+60)))
	bU = *(*int32)(unsafe.Add(a, uint32(c+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aD = base.I32_rotl(az+bV+(aC&(aB^aA)^aA), a1)
	I = base.I32_rotl(bU+aA+(aD&(aB^aC)^aB), n)
	J = base.I32_rotl(bT+aB+(I&(aC^aD)^aC), a2)
	f = 1518500249
	K = base.I32_rotl(bJ+aC+(J&(I|aD)|I&aD)+f, i)
	a3 = 5
	L = base.I32_rotl(aD+bM+(K&(I|J)|I&J)+f, a3)
	o = 9
	N = base.I32_rotl(I+bL+(L&(K|J)|K&J)+f, o)
	a4 = 13
	O = base.I32_rotl(J+bK+(N&(L|K)|L&K)+f, a4)
	P = base.I32_rotl(bH+K+(O&(L|N)|L&N)+f, i)
	Q = base.I32_rotl(L+bP+(P&(O|N)|O&N)+f, a3)
	R = base.I32_rotl(N+bS+(Q&(O|P)|O&P)+f, o)
	S = base.I32_rotl(O+bV+(R&(Q|P)|Q&P)+f, a4)
	T = base.I32_rotl(bI+P+(S&(Q|R)|Q&R)+f, i)
	U = base.I32_rotl(Q+bO+(T&(S|R)|S&R)+f, a3)
	V = base.I32_rotl(R+bR+(U&(S|T)|S&T)+f, o)
	W = base.I32_rotl(S+bU+(V&(U|T)|U&T)+f, a4)
	X = base.I32_rotl(bG+T+(W&(U|V)|U&V)+f, i)
	aE = base.I32_rotl(U+bN+(X&(W|V)|W&V)+f, a3)
	bW = base.I32_rotl(V+bQ+(aE&(W|X)|W&X)+f, o)
	bX = base.I32_rotl(W+bT+(bW&(aE|X)|aE&X)+f, a4)
	cb = bX ^ bW
	g = 1859775393
	a5 = base.I32_rotl(bJ+X+(cb^aE)+g, i)
	a6 = base.I32_rotl(aE+bL+(a5^cb)+g, o)
	a7 = base.I32_rotl(bW+bM+(a6^(a5^bX))+g, n)
	a8 = 15
	a9 = base.I32_rotl(bX+bK+(a6^a5^a7)+g, a8)
	ba = base.I32_rotl(bI+a5+(a7^a6^a9)+g, i)
	bb = base.I32_rotl(a6+bR+(a7^a9^ba)+g, o)
	bc = base.I32_rotl(a7+bO+(bb^(a9^ba))+g, n)
	bd = base.I32_rotl(a9+bU+(bb^ba^bc)+g, a8)
	be = base.I32_rotl(bH+ba+(bc^bb^bd)+g, i)
	bf = base.I32_rotl(bb+bS+(bc^bd^be)+g, o)
	bg = base.I32_rotl(bc+bP+(bf^(bd^be))+g, n)
	bh = base.I32_rotl(bd+bV+(bf^be^bg)+g, a8)
	bi = base.I32_rotl(bG+be+(bg^bf^bh)+g, i)
	cc = bF + bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc
	bY = base.I32_rotl(bf+bQ+(bg^bh^bi)+g, o)
	cd = bY + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd
	ce = base.I32_rotl(bg+bN+(bh^bi^bY)+g, n)
	cf = ce + H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = base.I32_rotl(bh+bT+(bY^bi^ce)+g, a8) + q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cg
	ch = ca - 1
	if ch != 0 {
		c = c - -64
		ca = ch
		q = cg
		H = cf
		ap = cd
		bF = cc
		goto n
	}
	goto b
	goto b
}
func Fn11458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var y, z, d, p, q, h, i, j, k, r, l, b, n, f, s, A int32
	var t, o, e, u, B, C, v, D, E, F, w, g, x int32
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(c, uint32(d)+14)) = uint8(y)
	if l3 != 0 {
		p = 134217728
		if uint32(p) <= uint32(l3) {
			q = p
		} else {
			q = l3
		}
		i = l1
		k = l2
		l = l3
		n = q
		h = i
		j = k
		r = l
		b = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if b != 0 {
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					s = int32(uint32(f) >> 3)
					A = int32(*(*uint8)(unsafe.Add(c, uint32(j+s))))
					t = 7
					o = f & t
					e = 1
					u = 128
					B = (0 - int32(uint32(A)>>(uint(o^t)%32))&e) & u
					*(*uint8)(unsafe.Add(c, uint32(d)+15)) = uint8(B)
					C = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
					m.StepsLeft = a - 1
					Fn11451(m, d+15, d+14, e, e, l0+128, l0+32, int32(uint32(C)>>(uint(e)%32))&e)
					c = m.M
					a = m.StepsLeft
					v = h + s
					D = int32(*(*uint8)(unsafe.Add(c, uint32(v))))
					E = int32(*(*uint8)(unsafe.Add(c, uint32(d)+14)))
					F = D&(int32(-129)>>(uint(o)%32)) | int32(uint32(E&u)>>(uint(o)%32))
					*(*uint8)(unsafe.Add(c, uint32(v))) = uint8(F)
					w = f + e
					if b<<3 != w {
						f = w
						continue
					}
					break
					break
				}
			} else {
			}
			g = r - b
			if uint32(g) < uint32(b) {
				x = g
			} else {
				x = b
			}
			if g != 0 {
				i = h + b
				k = j + b
				l = g
				n = x
				h = i
				j = k
				r = l
				b = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
}
func Fn11511(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, u, v, e, w, x, y, z, A, B, C, D, E, f int32
	var g, F, G, H, h, I, i, j, J, K, L, k, N, l, n, O int32
	var P, Q, o, R, p, q, S, T, U, r, c int32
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
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if base.B2i32(y == 1) == 0 {
		c = 0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+36)))
	if z&2 != 0 {
		c = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		c = 0
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn11761(m, C, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+88)) = 0
	if l0 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = E
e:
	m.StepsLeft = a - 1
	g = Fn11567(m, f, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 1
g:
	if l0 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	i = I
i:
	m.StepsLeft = a - 1
	j = Fn11567(m, i, 10)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	k = 1
k:
	if l0 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	l = N
m:
	m.StepsLeft = a - 1
	n = Fn11567(m, l, 11)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n != 0 {
		goto n
	}
	o = 1
o:
	if l0 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	p = R
q:
	m.StepsLeft = a - 1
	q = Fn11567(m, p, 15)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q != 0 {
		goto r
	}
	r = 1
s:
	c = base.B2i32(h+k+o+r == 4)
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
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
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786691, e, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	goto e
f:
	m.StepsLeft = a - 1
	G = Fn6394(m, g, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto g
h:
	i = 0
	goto i
j:
	m.StepsLeft = a - 1
	K = Fn6394(m, j, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
	goto k
l:
	l = 0
	goto m
n:
	m.StepsLeft = a - 1
	P = Fn6394(m, n, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
	goto o
p:
	p = 0
	goto q
r:
	m.StepsLeft = a - 1
	T = Fn6394(m, q, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
	goto s
}
func Fn11514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, e, p, q, j, r, k, s, t, u, v, w, x, y, z int32
	var A, B, f, C, g, h, D, E, F, c, G, l, n, H, I, J int32
	var K, i int32
	_ = v
	o = m.G0
	d = o - 128
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn11567(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	base.MemoryFill(m, d+12, int32(0), int32(116))
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn11565(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn11717(m, 64)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l1
	x = *(*int32)(unsafe.Add(b, uint32(e)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if base.B2i32(y == 1) == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn6282(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn6272(m, B, d+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	h = 0
	if base.B2i32(g == h)|base.B2i32(f < h) != 0 {
		c = h
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	if D <= f {
		c = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(g)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+f<<2)))
	c = F
d:
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = 1
	n = G + l
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+104)))
	if H&l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	I = Fn8882(m, c, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11512(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	i = 0
f:
	m.G0 = d + 128
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, j, 8686704)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786691, k, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = j
	goto f
e:
	if n != 0 {
		i = c
		goto f
	}
	goto b
	goto b
}
func Fn12290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, c, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _ = s, u
	f = m.G0
	e = f - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(h) <= uint32(c) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn12304(m, y, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = z
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	if o != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
b:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 57636660
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = t - q
	u = 57636696
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = v - 1
	goto g
}
func Fn12305(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = s, u
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
e:
	c = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(h) <= uint32(c) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	if f != 0 {
		c = f
		goto g
	}
	goto f
c:
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
b:
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 57636660
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = t - q
	u = 57636696
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = v - 1
	goto j
}
func Fn12324(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, d, h, i, j, k, l, f, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _ = j, A, C
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto f
	}
	f = c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12346(m, f, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(p) <= uint32(l0) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(q) <= uint32(l0) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(s) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = l
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	if w != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12229(m, c, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 57636660
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = B - y
	C = 57636696
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = D - 1
	goto j
}
func Fn12349(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = t, v
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if e&144 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn12293(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(h) <= uint32(c) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(i) <= uint32(c) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto h
c:
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
j:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 57636660
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = u - r
	v = 57636696
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = w - 1
	goto k
}
func Fn12373(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, g, e, n, o, p, q, r, d, h, s, t, u, v int32
	var f, i, w, j, x, y, z, A, B int32
	var C, D int64
	_, _, _ = p, t, A
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if k&144 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	e = g & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e)
	if g&18 == 0 {
		d = e
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if n&32 != 0 {
		d = e
		goto b
	}
	o = e | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	m.StepsLeft = c - 1
	p = Fn12360(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = r
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if d&2 == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if s == h {
		f = d
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn12365(m, b, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	f = v
c:
	if f&18 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f&1024 != 0 {
		goto h
	}
	j = i
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if j <= y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	A = Fn12292(m, z, 8657748, -1, 1, 0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn12293(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(h)
	f = d
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w + i
	goto i
}
func Fn12402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, l, n, o, p, i, q, r, s, t, u, v, w, x int32
	var j, f, e, d, k, y, z int32
	g = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	h = c & 3
	if l1 == h {
		e = c
		d = g
		goto a
	}
	if 2 < uint32(l1) {
		goto c
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+150)))
	if 0 <= l {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if n != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(c&64 == 0)&base.B2i32(l1 == 2)|base.B2i32(o < 10) != 0 {
		goto f
	}
	f = c&252 | l1
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(f)
	e = f
	d = g
a:
	k = e & 3
	if k != 0 {
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(z)
	m.StepsLeft = b
	return d
c:
	e = c
	d = 1
	goto a
d:
	e = c
	d = 1
	goto a
e:
	e = c
	d = 5
	goto a
f:
	p = c&252 | l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(p)
	m.StepsLeft = b - 1
	i = Fn12295(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i != 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if l1 == 2 {
		goto j
	}
	j = 0
k:
	f = x&-65 | j
	goto g
b:
	m.StepsLeft = b
	return 0
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	s = r&252 | h
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn12287(m, t, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	e = w
	d = u
	goto a
j:
	j = 64
	goto k
h:
	y = k<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(y)
	m.StepsLeft = b
	return d
}
func Fn12582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, k, h, l, q, d, r, c, n, s, e, t, u, v, w int32
	var x, f, y, z, A, i, B, g int32
	var o, C int64
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if p == j {
		goto e
	}
	k = -1
	h = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if q <= l {
		goto g
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	c = *(*int32)(unsafe.Add(a, uint32(r+h)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == d {
		g = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < 2 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	switch l1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f = x
b:
	if f == 0 {
		i = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y <= l2 {
		i = d
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o & -268435457
	m.StepsLeft = b - 1
	z = m.T0[f].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C | o&268435456
	i = z
c:
	m.StepsLeft = b - 1
	Fn12324(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	g = i
a:
	if g == 0 {
		k = l
		h = h + 4
		goto f
	}
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	f = w
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 + 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+80))
	f = v
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn12632(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, n, T, aw, ax, o, u, U, v, V, w, x, W, p, X, Y int32
	var y, z, A, Z, aa, c, B, q, e, g, ab, ay, C, D, h, f int32
	var r, az, E, d, s, aA, F, G, H, ac, ad, ae, af, k, I, ag int32
	var aB, aC, ah, i, ai, t, J, K, L, aD, aE, N, aj, ak, O, al int32
	var am, aF, an, aG int32
	var ao, P, ap, Q, aq, R, ar, as, at, au, aH, j, S int64
	var l float64
	av = m.G0
	n = av - 16
	m.G0 = n
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if T&45 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aw = Fn12407(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto l
	}
	if aw&2 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = n + 8
	U = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	V = 0
	ao = 0
	w = 1
	if v == w {
		goto m
	}
	x = 3 - v
	W = U & -2
	if W <= x {
		z = x
		A = V
		goto c
	}
	p = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o+p))))
	Y = base.B2i32(X != 0)
	if X != 0 {
		z = p
		A = Y
		goto c
	}
	y = p + 2
	if y < W {
		p = y
		goto n
	}
	z = y
	A = Y
c:
	Z = 1
	aa = z ^ Z
	c = 2
	B = A
	q = o + v&Z
o:
	e = o + aa
	if uint32(e) <= uint32(q) {
		h = q
		f = w
		goto d
	}
	g = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[66]))))
	if ay&1 != 0 {
		goto q
	}
	switch ab - 43 {
	case 0:
		goto r
	default:
		D = g
	case 2:
		goto s
	}
e:
	h = D
	f = w
d:
	if uint32(e) <= uint32(h) {
		d = h
		goto f
	}
	r = h
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if az != 48 {
		d = r
		goto f
	}
	E = r + c
	if uint32(E) < uint32(e) {
		r = E
		goto t
	}
	d = E
f:
	if uint32(e) <= uint32(d) {
		goto u
	}
	s = 0
	P = ao
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*int8)(unsafe.Add(b, uint32(s+d))))
	F = aA - 48
	if uint32(F) <= 9 {
		goto w
	}
	H = s
	Q = P
x:
	ac = base.B2i32(uint32(F) < 10)
	if 0 <= Q {
		ad = ac
		ae = H
		R = Q
		goto g
	}
	if f != 0 {
		goto y
	}
	aq = int64(-9223372036854775807 - 1)
z:
	af = ac
	k = H
	as = aq
A:
	*(*int64)(unsafe.Add(b, uint32(u))) = as
	if k|base.B2i32(h != d) == 0 {
		goto B
	}
	if af|B != 0 {
		i = B
		goto a
	}
	I = k + d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[66]))))
	if aC&ag == 0 {
		i = ag
		goto a
	}
	ah = I + c
	if uint32(ah) < uint32(e) {
		I = ah
		goto C
	}
	i = 0
a:
	ai = c * 19
	if uint32(k) < uint32(ai) {
		O = i
		goto h
	}
	if uint32(ai) < uint32(k) {
		goto D
	}
	t = 0
	J = d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[67]))))
	aD = base.B2i32(K != L)
	if aD == 0 {
		goto F
	}
G:
	if K != L {
		goto H
	}
	aE = int32(*(*int8)(unsafe.Add(b, uint32(d+c*18))))
	N = aE - 56
I:
	if N < 0 {
		O = i
		goto h
	}
	if f != 0 {
		goto J
	}
	at = int64(-9223372036854775807 - 1)
K:
	*(*int64)(unsafe.Add(b, uint32(u))) = at
	if f != 0 {
		goto L
	}
	aj = i
M:
	if N != 0 {
		goto N
	}
	ak = aj
O:
	O = ak
h:
	al = O
P:
	if 1 < al {
		goto b
	}
	aH = *(*int64)(unsafe.Add(b, uint32(n)+8))
	S = aH
i:
	*(*int64)(unsafe.Add(b, uint32(l0))) = S
	am = 4
Q:
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	an = am | aF&-3520
R:
	aG = an & 64493
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(aG)
	m.G0 = n + 16
	m.StepsLeft = a
	return
k:
	an = T
	goto R
b:
	l = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		j = int64(-9223372036854775807 - 1)
		goto j
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		j = 9223372036854775807
		goto j
	}
	j = base.I64_trunc_sat_f64_s(l)
j:
	if base.F64_eq(l, float64(0)) != 0 {
		S = j
		goto i
	}
	if base.B2i32(base.I64_reinterpret_f64(l) != base.I64_reinterpret_f64(base.F64_convert_i64_s(j)))|base.B2i32(uint64(j-2251799813685248) < 18442240474082181120) != 0 {
		am = 8
		goto Q
	}
	S = j
	goto i
l:
	m.StepsLeft = a
	return
m:
	aa = U
	c = 1
	B = V
	q = o
	goto o
q:
	C = g + c
	if uint32(C) < uint32(e) {
		g = C
		goto p
	}
	D = C
	goto e
r:
	D = g + c
	goto e
s:
	h = g + c
	f = 0
	goto d
g:
	if f != 0 {
		goto S
	}
	ar = 0 - R
T:
	af = ad
	k = ae
	as = ar
	goto A
u:
	ad = 1
	ae = 0
	R = ao
	goto g
w:
	ap = base.I64_extend_i32_u(F) + P*10
	G = s + c
	if uint32(d+G) < uint32(e) {
		s = G
		P = ap
		goto v
	}
	H = G
	Q = ap
	goto x
y:
	aq = 9223372036854775807
	goto z
S:
	ar = R
	goto T
B:
	i = -1
	goto a
D:
	if f != 0 {
		goto U
	}
	au = int64(-9223372036854775807 - 1)
V:
	*(*int64)(unsafe.Add(b, uint32(u))) = au
	al = 2
	goto P
F:
	if uint32(t) < 17 {
		t = t + 1
		J = J + c
		goto E
	}
	goto G
H:
	N = (base.I32_extend8_s(K) - base.I32_extend8_s(L)) * 10
	goto I
J:
	at = 9223372036854775807
	goto K
L:
	aj = 3
	goto M
N:
	ak = 2
	goto O
U:
	au = 9223372036854775807
	goto V
}
func Fn12661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, c, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, d int32
	_, _ = v, x
	g = m.G0
	f = g - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	m.StepsLeft = b - 1
	c = Fn12304(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn12662(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(j) <= uint32(c) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(k) <= uint32(c) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(n) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	d = e
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	d = 7
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	if r != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = e
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	d = e
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 57636660
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = w - t
	x = 57636696
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = y - 1
	goto h
}
func Fn12751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, o, k, g, l, d, c, p, q, r, s, t, u, v, h int32
	var w, i, x, n, y, z int32
	var e, A int64
	j = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(o) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(z+f))) = uint8(j)
		m.StepsLeft = b
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto d
	}
	g = 100
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(g) {
		goto f
	}
	e = base.I64_extend_i32_u(l) + 101
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(r) <= uint32(c) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(s) <= uint32(c) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(t) {
		goto a
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	if uint64(e) <= uint64(A) {
		i = c
		goto b
	}
a:
	m.StepsLeft = b - 1
	u = Fn12250(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	h = u
k:
	if h != 0 {
		i = h
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(w)
c:
	m.StepsLeft = b
	return
d:
	g = k << 1
	goto e
f:
	e = base.I64_extend_i32_u(g)
	goto g
b:
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if x != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(j)
	goto c
h:
	m.StepsLeft = b - 1
	p = Fn12249(m, d, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = p
		goto k
	}
j:
	m.StepsLeft = b
	return
i:
	if 129 <= uint64(e) {
		goto a
	}
	i = c
	goto b
}
func Fn12789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, k, t, d, e, u, v, c, l, j, w, f, g, h, n int32
	var o, x, p, q, r, y, z, A, B int32
	i = 0
	if l1 == i {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		c = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	e = Fn12249(m, t, base.I64_extend_i32_u(d)+1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if e == 0 {
		c = i
		goto c
	}
	if d != 0 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(v)
	c = e
c:
	l = l1 + s<<4 - 4
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	if c == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	if 0 <= w {
		goto b
	}
	if j == 91 {
		goto g
	}
	f = j
h:
	g = 1
	h = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	if f == n {
		goto j
	}
	p = g
	q = n
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	r = 1
	g = p + r
	h = h + r
	goto i
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, e, k, d)
	goto f
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(z) < 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn12793(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto a
g:
	f = 93
	goto h
l:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
	goto b
j:
	o = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	if x != f {
		goto l
	}
	p = o
	q = f
	goto k
}
func Fn12834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, p, d, i, q, r, k, l, n, s, f, e, t, j, u int32
	var v, w, c, g int32
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn12965(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h == l2 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	d = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&532480 == 0 {
		goto d
	}
	if i&524288 != 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r != 114 {
		goto d
	}
	k = d + 12
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		d = l
		goto f
	}
c:
	f = 82
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+112))
	j = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if t <= j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+104))
	c = w + j*20
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g)
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	n = 81
	if i&4194304 != 0 {
		f = n
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 176 {
		f = n
		goto e
	}
	goto c
d:
	goto j
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = q + 8
	goto h
i:
	m.StepsLeft = b - 1
	u = Fn12428(m, e, f, h, l2, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn12891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, d, k, r, l, n, o, s, p, t, h, u, v, w int32
	var i, x, g, j, y, z, A, e int32
	_ = y
	f = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	if l0 == f {
		e = f
		goto a
	}
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if k&532480 != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = s
f:
	switch p - 44 {
	case 0:
		goto g
	default:
		g = d
	case 8:
		goto h
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	j = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(j)
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7884
	*(*uint16)(unsafe.Add(b, uint32(c)+26)) = uint16(base.B2i32(l2 != j))
	if g == j {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn12414(m, c+4, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	e = A
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
e:
	if k&524288 != 0 {
		goto i
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if l != 114 {
		p = l
		goto f
	}
	n = d + 12
j:
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		d = o
		goto d
	}
	e = f
	goto a
i:
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	n = r + 8
	goto j
g:
	h = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	v = Fn12891(m, u, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if x == 44 {
		h = i
		goto k
	}
	g = i
	goto b
h:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = t
	goto b
c:
	m.StepsLeft = a
	return 0
l:
	e = 1
	goto a
}
func Fn13074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, e int32
	_, _ = r, t
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = l1 + 60
	if c != d {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn13122(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(l1)+44)) = uint16(e)
	m.StepsLeft = b
	return
e:
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(f) <= uint32(c) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(c) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	x = 3
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	goto f
c:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	if n != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, l0, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 57636660
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = s - p
	t = 57636696
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = u - 1
	goto i
}
func Fn13144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, o, p, q, r, s, t, u, v, w, g, h, i int32
	var x, y, z, A, B, d, j, e, C, D, E, F, k, G, H int32
	_ = E
	l = m.G0
	c = l - 32
	m.G0 = c
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if 0 <= f {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	v = Fn12412(m, t, 8751507, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 2579
	h = v
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	d = i
e:
	if l1 == 2 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	E = Fn12832(m, d, 71, g, l1, 0, h, -7)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < k {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p+f*12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	r = Fn12412(m, n, 8517410, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		g = 1555
		h = r
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	A = Fn12415(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto e
j:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	z = y | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(z)
	goto k
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != 0 {
		goto l
	}
	e = l0
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	D = C | 2
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(D)
	goto g
l:
	e = j
	goto m
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+104))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(G+k*20-18))) = uint16(H)
	goto i
}
func Fn13184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, r, c int64
	var s, g, d, i, t, u, n, e, v, w, x, y, j, f, o, p int32
	var z, A, B, C, h, D int32
	var k float64
	_ = y
	l = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if i&36 != 0 {
		goto d
	}
	if i&8 != 0 {
		goto e
	}
	if i&18 == 0 {
		c = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		c = l
		goto a
	}
	u = m.G0
	n = 16
	e = u - n
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	y = Fn12408(m, v, e+8, w, x)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + n
	c = r
a:
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == j {
		h = j
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	p = 514
	if o&p != p {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if z != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = A
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	m.StepsLeft = b - 1
	Fn12224(m, base.I32_wrap_i64(c), 8527702, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	c = q
	goto a
e:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	c = base.I64_trunc_sat_f64_s(k)
	goto a
g:
	c = int64(-9223372036854775807 - 1)
	goto a
h:
	c = 9223372036854775807
	goto a
c:
	if o&1 != 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn12242(m, f, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		h = B
		goto b
	}
f:
	m.StepsLeft = b
	return
}
func Fn13242(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, z, A, B, c, e, C, f, D, d, E, F, g, G, h int32
	var H int32
	var i, o, j, I, p, k, q, r, s, t, u, J, v, K, w, l int64
	var x int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(n)+16)))
	if 0 <= y {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = B
e:
	if c == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if i <= 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	j = base.I64_div_s(o, i)
	if base.I32_wrap_i64(j) == 0 {
		goto f
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	q = base.I64_extend32_s(j)
	r = o - i*q
	s = 32
	t = (j<<(uint(s)%64) + 4294967296) >> (uint(s) % 64)
	u = r * t
	if k < u {
		goto g
	}
	K = base.I64_div_s(k-u, q)
	w = r + K + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if E&144 != 0 {
		g = d
		l = w
		goto a
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(d))) = w
b:
	m.StepsLeft = b
	return
c:
	H = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn12291(m, g, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	z = Fn12385(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	p = I + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if C&144 != 0 {
		g = e
		l = p
		goto a
	}
	h = e
	x = p
	goto c
g:
	J = base.I64_div_s(k, t)
	v = J + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if D&144 != 0 {
		g = f
		l = v
		goto a
	}
	h = f
	x = v
	goto c
}
func Fn13276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, W, c, X, C, i, D, E, Y, Z, aa, ab, j, ac, F, n int32
	var ad, G, ae, o, d, af, ag, k, ah, f, g, H, I, t, J, ai int32
	var u, p, K, aj, ak, al, q, v, w, L, N, h, r, O, x, P int32
	var am, y, z, an, Q, ao, ap, R, A, S, T, e, s, aq, ar, as int32
	var at int32
	var U, V, B int64
	l = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c = Fn13270(m, l0, W, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	C = 1
	if l1 != 2 {
		o = C
		d = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	E = 514
	if D&E != E {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if Y != 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = Z
i:
	if j == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac != 36 {
		goto j
	}
	F = j + 1
k:
	m.StepsLeft = b - 1
	n = Fn12729(m, c, 0, F, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if uint32(n) < 4294967291 {
		goto l
	}
	G = 0
	if n == -2 {
		o = G
		d = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn12740(m, l0, j, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = G
	d = l
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+d))))
	if ag&15 == 11 {
		goto m
	}
	B = 0
n:
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aq&144 != 0 {
		goto o
	}
	as = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(s))) = B
c:
	m.StepsLeft = b - 1
	Fn12765(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto h
f:
	if D&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn12242(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	j = aa
	goto i
j:
	F = 8908406
	goto k
l:
	o = C
	d = n
	goto d
m:
	k = 0
	ah = m.G0
	f = ah - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) <= uint32(d) {
		e = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+d))))
	t = int32(uint32(I) >> 4)
	if 192 <= uint32(I) {
		goto p
	}
	u = t
	p = 1
q:
	K = u & 255
	U = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(u)&255)
	if uint64(U) <= uint64(base.I64_extend_i32_u(g)) {
		q = p
		v = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(U) <= uint64(base.I64_extend_i32_u(g-aj)) {
		q = p
		v = K
		goto e
	}
	e = k
a:
	m.G0 = f + 16
	B = base.I64_extend_i32_u(e)
	goto n
e:
	if q == 0 {
		e = k
		goto a
	}
	w = d + q
	L = w + v
	if uint32(L) <= uint32(w) {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w
	r = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h+N))))
	x = int32(uint32(O) >> 4)
	if uint32(O) < 192 {
		goto s
	}
	if x != 12 {
		goto t
	}
	P = h + 1
	if uint32(g) <= uint32(P) {
		e = r
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P+N))))
	y = am
	z = 2
u:
	V = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(y)&255)
	if uint64(base.I64_extend_i32_u(g)) < uint64(V) {
		goto v
	}
w:
	Q = y & 255
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	R = Q
	A = z
x:
	S = r + 1
	if A != 0 {
		goto y
	}
z:
	e = S - 1
	goto a
A:
	m.StepsLeft = b - 1
	ak = Fn12731(m, c, d, f+12, t)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = ak
	v = al
	goto e
p:
	if t != 12 {
		goto A
	}
	J = d + 1
	if uint32(g) <= uint32(J) {
		e = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+H))))
	u = ai
	p = 2
	goto q
t:
	m.StepsLeft = b - 1
	ao = Fn12731(m, c, h, f+12, x)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ap
	A = ao
	goto x
s:
	y = x
	z = 1
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(g-an)) < uint64(V) {
		e = r
		goto a
	}
	goto w
y:
	T = h + A + R
	if uint32(T) < uint32(L) {
		h = T
		r = S
		goto r
	}
	goto z
o:
	m.StepsLeft = b - 1
	Fn12291(m, s, B)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13323(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, d, g, n, o, p, c, h, i, j, q, r, s, t int32
	var e int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-68)))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f-72))))
	if o == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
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
e:
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8772025, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	p = m.G0
	c = p - 32
	m.G0 = c
	h = 7
	if d == 0 {
		e = h
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	switch i - 109 {
	case 0, 9:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if i == 186 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8752995
	j = 21
	m.StepsLeft = b - 1
	Fn12224(m, j, 8542822, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 195486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8679647
	m.StepsLeft = b - 1
	Fn12224(m, 21, 8820234, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = j
b:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if s != 0 {
		e = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = t
	goto b
}
func Fn13353(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, g, u, h, v, d, e, w, i, j, x, y, k, l, n int32
	var o, z, A, f, B, C, D, p, E, q, r, F, G, H, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	x = Fn715(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	k = j
	l = 9
	n = e
g:
	o = 0
	m.StepsLeft = a - 1
	Fn691(m, l, k, o, o, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	if 3 <= uint32(f) {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if C != 0 {
		goto i
	}
j:
	p = 0
	m.StepsLeft = a - 1
	Fn4523(m, p, 8772025, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = A
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = 0
		l = g
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto c
h:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8474638, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if q == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	G = Fn12402(m, q, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto m
	}
	s = 3
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d-8))))
	if D != 0 {
		goto k
	}
	goto j
l:
	r = 0
	m.StepsLeft = a - 1
	Fn4523(m, r, 8771865, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	s = 2
	goto n
}
func Fn13471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, y, h, i, j, k, U, V, z, A, l, W, B, C, D int32
	var n, o, p, q, X, Y, E, F, r, Z, aa, ab, c, ac, G, d int32
	var ad, H, ae, af, I, s, ag, J, ah, ai, aj, ak, K, al, L, am int32
	var e, an, N, O, t, P, Q, ao, f, u, R, S, ap, T, aq, ar int32
	var v, as, g int32
	if l1 == 0 {
		g = -1
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w == 3 {
		goto k
	}
	B = w
l:
	if B != 2 {
		goto d
	}
	C = l1 + 16
	D = 8596385
	if C == D {
		goto m
	}
	n = C
	o = D
	p = 2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto o
	}
	q = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[32]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[32]))))
	if E == F {
		n = n + q
		o = o + q
		p = p - q
		goto n
	}
	r = E - F
e:
	if r != 0 {
		goto d
	}
	c = 1
f:
	ac = m.G0
	G = 16
	d = ac - G
	m.G0 = d
	ad = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(ad)
	m.StepsLeft = a - 1
	H = Fn340(m, 8546848, 14, d+15)
	b = m.M
	a = m.StepsLeft
	ae = *(*int32)(unsafe.Add(b, _consts[68]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	m.G0 = d + G
	if H != 0 {
		goto p
	}
	I = ae
q:
	if af != 0 {
		goto r
	}
	s = 0
s:
	if s == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(s)+12))
	J = 0
	if base.B2i32(ag == J)|base.B2i32(c == J) != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn24279(m, 8618912, 16, 9027725, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return g
d:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aa = Fn347(m, l1, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	goto f
k:
	x = l1 + 16
	y = 8661073
	if x == y {
		goto t
	}
	h = x
	i = y
	j = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto v
	}
	k = 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[32]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[32]))))
	if z == A {
		h = h + k
		i = i + k
		j = j - k
		goto u
	}
	l = z - A
h:
	if l == 0 {
		c = 0
		goto f
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	B = W
	goto l
t:
	l = 0
	goto h
v:
	l = 0
	goto h
m:
	r = 0
	goto e
o:
	r = 0
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	ai = base.B2i32(l5 != 16)
	if l5 != 16 {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	ak = *(*int32)(unsafe.Add(b, _consts[17]))
	if ak != 0 {
		goto w
	}
	K = 0
x:
	al = *(*int32)(unsafe.Add(b, _consts[70]))
	if al != 0 {
		goto y
	}
	L = 0
z:
	if (aj|K|L)&8 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn24279(m, 8618912, 2, 8441000, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
p:
	I = H
	goto q
r:
	s = I
	goto s
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = c
	e = 0
	an = *(*int32)(unsafe.Add(b, _consts[71]))
	*(*int32)(unsafe.Add(b, _consts[72])) = an
	if ai|base.B2i32(c == e) != 0 {
		g = e
		goto a
	}
	N = 23
	O = 0
	m.StepsLeft = a - 1
	t = Fn1332(m)
	b = m.M
	a = m.StepsLeft
	if t == O {
		v = O
		goto c
	}
	P = 0
	if P < t {
		goto A
	}
	Q = P
B:
	ao = *(*int32)(unsafe.Add(b, _consts[73]))
	f = Q
	u = ao
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = base.B2i32(f != R)
	if f == R {
		v = S
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(u)))
	T = *(*int32)(unsafe.Add(b, uint32(ap)))
	aq = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if N == aq {
		goto D
	}
j:
	f = f - 1
	u = u + 4
	goto C
w:
	K = 16
	goto x
y:
	L = 32
	goto z
E:
	if v != 0 {
		g = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn13466(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	g = e
	goto a
c:
	goto E
A:
	Q = t
	goto B
D:
	m.StepsLeft = a - 1
	ar = Fn24540(m, T+16, 8592147, N)
	b = m.M
	a = m.StepsLeft
	if ar == 0 {
		v = S
		goto c
	}
	goto j
	goto j
}
func Fn13544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, c, f, r, g, s, e, t, u, h, i, v, j, k, l int32
	var n, w, o, x, y, z, A, p, B, C, D, E, F int32
	d = 0
	q = m.G0
	c = q - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = d
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto d
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn708(m, e, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto b
	}
	j = e
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 272
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[74])) = c
	m.StepsLeft = a - 1
	x = Fn13531(m, c+268, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+268))
	m.StepsLeft = a - 1
	p = Fn13513(m, A, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = p
	m.StepsLeft = a - 1
	C = Fn13491(m, p, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
c:
	m.StepsLeft = a - 1
	Fn13476(m, c+268)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13476(m, c+264)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[74])) = 0
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = d
		k = f
		l = d
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	o = u
	goto b
h:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8777183, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13674(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, v, j, f, k, w, e, l, n, g, o, x, p, q, r int32
	var y, d, z, s, t, A, B, C, D, E, h, F, G, H, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if v != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	if j == f {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		e = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	e = w
c:
	if e == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, 4))
	if q == 0 {
		goto a
	}
	r = q
i:
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	h = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if H != 1 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
e:
	m.StepsLeft = c
	return i
g:
	m.StepsLeft = c
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(o != x)|base.B2i32(o == -1) != 0 {
		r = g
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p < 0 {
		goto b
	}
	i = p
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = z - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = d + 16
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B&-1008 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4683(m, t)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
l:
	m.StepsLeft = c - 1
	Fn4422(m, t)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto f
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn13877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, n, i, o, p, q, r, c, s, t, u, v, w, d int32
	var x, y, z, j, A, B, e, C, D, k, E, F, G, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8561
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == t {
		k = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if u&16 == 0 {
		goto e
	}
	d = c
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if x&1 != 0 {
		goto g
	}
	j = d
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != 0 {
		k = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b - 1
	F = Fn13817(m, l0, 8820754, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8604
	f = l1
	goto b
d:
	if g != 93 {
		goto i
	}
	h = 1
	m.StepsLeft = b - 1
	l = Fn13817(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	i = l1 + h
k:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
j:
	i = l2
	goto k
c:
	base.MemoryFill(m, k, int32(0), int32(48))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = w
	goto f
g:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = z
	goto h
}
func Fn13931(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, E, c, h, i, q, r, s, t, u, F, j, k, G, v, l int32
	var f, w, x, y, z, H, n, o, I, A, g, p, J, B, K, C int32
	var D, L, d int32
	e = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if i == e {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = i - 1
	s = *(*int32)(unsafe.Add(b, uint32(q+r<<2)))
	if s == 57637900 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	j = u<<2 + F - 4
	k = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(j)))
	if s != G {
		j = j - 4
		k = k - 1
		goto c
	}
	v = 1
e:
	if v != 0 {
		d = e
		goto a
	}
	l = i<<2 + q - 4
	f = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	w = l - 4
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 57637900 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	H = *(*int32)(unsafe.Add(b, uint32(y)))
	n = z<<2 + H - 4
	o = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	if x != I {
		n = n - 4
		o = o - 1
		goto g
	}
	A = 1
i:
	if A == 0 {
		l = w
		f = f - 1
		goto f
	}
b:
	base.MemoryFill(m, c, int32(0), int32(48))
	g = l
	p = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(J) <= uint32(p) {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	K = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = K
	C = 2
	m.StepsLeft = a - 1
	D = Fn13981(m, l0, c, C)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	if D == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = D
	g = g + 4
	p = p + 1
	goto j
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
d:
	v = 0
	goto e
h:
	A = 0
	goto i
k:
	d = 0
	goto a
l:
	m.StepsLeft = a
	return 0
}
func Fn14136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, p, q, r, f, s, t, u, v, g, h, w, x, i, b int32
	var j, y, k, l, n int32
	var e int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if o == 2 {
		goto c
	}
	n = 0
d:
	m.StepsLeft = c
	return n
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = r - 4
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t - 1
a:
	m.StepsLeft = c - 1
	Fn14127(m, l0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(v) <= uint32(g+52) {
		goto e
	}
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8747
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8748
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	l = j
g:
	n = l
	goto d
b:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn14137(m, l0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	if h != 0 {
		l = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = x
	goto f
}
func Fn14148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, f, g, l, h, n, i, j, o, p, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	c = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if uint32(l3) <= uint32(c) {
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if f < 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))))
	if n != 0 {
		goto a
	}
	if f != 92 {
		goto e
	}
	i = l2 + 2
	if uint32(l3) <= uint32(i) {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(13 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&13312 == 0) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 4
	m.StepsLeft = b - 1
	o = Fn14150(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	d = o
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn14141(m, e+12, l3)
	a = m.M
	b = m.StepsLeft
	if g != 2097151 {
		goto g
	}
	h = 1
h:
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
g:
	m.StepsLeft = b - 1
	l = Fn14151(m, g)
	a = m.M
	b = m.StepsLeft
	h = l
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
f:
	m.StepsLeft = b
	return 0
}
func Fn14273(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, s, k, e, l, t, u, v, f, w, x, n, g, y int32
	var z, A, c, B, C, D, o, h, p, i, j, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k - 16
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l)))
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	n = x + 8
	m.StepsLeft = a - 1
	g = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a - 1
	Fn14272(m, n, g, f, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = A
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn14272(m, n, g, c, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if D != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		c = o
		goto b
	}
d:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		c = p
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if f == i {
		goto h
	}
	if i != 0 {
		h = i
		goto g
	}
	j = 0
	m.StepsLeft = a - 1
	Fn4523(m, j, 8979890, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = j
	goto b
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	t = *(*int32)(unsafe.Add(b, uint32(k)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8840991, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
h:
	c = 0
	goto b
}
func Fn14315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, l, c, n, f, j, o, p, q, g, r, d, e, s, k int32
	var t, u, v int32
	h = 0
	if l0 == h {
		c = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		c = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	c = l
d:
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(f) <= 18 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	g = Fn5491(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	m.StepsLeft = b - 1
	Fn14722(m, c, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if o != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	if int32(1)<<(uint(f)%32)&412 != 0 {
		goto c
	}
	if f == 1 {
		goto j
	}
	if f == 18 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	d = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	base.MemoryCopy(m, k, g, d)
	goto l
}
func Fn14348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, j, u, k, g, v, l, n, w, o, x, c, y, z, A int32
	var d, B, e, C, p, D, E, F, G, q, H, h, r, I, s, J int32
	var K, f int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = t - 5
	if uint32(i) <= 13 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	k = base.B2i32(u == 0)
k:
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn13622(m, 7, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
d:
	m.StepsLeft = a
	return f
f:
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if y != z {
		e = c
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if A == 9 {
		goto g
	}
	d = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		e = c
		goto c
	}
	if d == l1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d = B
	goto n
i:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto k
	}
	goto j
l:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)+4))
	l = v - 5
	if uint32(l) <= 13 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(b, uint32(g)+32))
	o = base.B2i32(w == 0)
q:
	if o == 0 {
		goto f
	}
	goto m
o:
	n = 1
	if int32(base.Ui32(int32(16035))>>(uint(l)%32))&n != 0 {
		o = n
		goto q
	}
	goto p
a:
	m.StepsLeft = a
	return 0
r:
	if e == -1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if p == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if p == D {
		goto h
	}
	m.StepsLeft = a - 1
	Fn13622(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	goto r
g:
	e = -1
	goto c
s:
	m.StepsLeft = a - 1
	Fn13622(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	if l3 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if F != 11 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if G != 0 {
		goto e
	}
	q = 0
	m.StepsLeft = a - 1
	Fn24279(m, q, 2, 8390683, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r == 2 {
		goto t
	}
	s = 1
	switch h - 9 {
	case 0, 4:
		goto u
	case 1, 2, 3:
		f = s
		goto d
	default:
	}
	if base.B2i32(r == 1)|base.B2i32(h != 2) != 0 {
		f = s
		goto d
	}
	m.StepsLeft = a - 1
	Fn13622(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	switch h - 3 {
	case 0, 2:
		f = 1
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn13622(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn13622(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14362(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, ad, ae, af, d, e, ag, z, f, g, A, B, C, h, D int32
	var E, i, j, F, G, H, k, I, J, K, L, N, l, n, o, p int32
	var ah, ai, O, P, q, aj, Q, R, S, r, s, t, u, ak, al, T int32
	var U, v, am, w, x, V, W, X, y, Y, Z, aa, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	ae = Fn728(m, ad, 8844992, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	if ae != -1 {
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	switch ag {
	case 0:
		goto b
	default:
	case 3:
		goto i
	}
a:
	aa = 0
j:
	if aa != 0 {
		goto k
	}
	ab = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ab
	goto h
c:
	aa = 1
	goto j
b:
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if K == 3 {
		goto m
	}
	Q = K
n:
	if Q != 4 {
		goto a
	}
	R = d + 16
	S = 8687069
	if R == S {
		goto o
	}
	r = R
	s = S
	t = 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto q
	}
	u = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[32]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[32]))))
	if T == U {
		r = r + u
		s = s + u
		t = t - u
		goto p
	}
	v = T - U
d:
	if v != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if am != 3 {
		goto a
	}
	w = e + 16
	x = 8972214
	V = 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W == X {
		goto s
	}
	Z = W - X
t:
	if Z == 0 {
		goto c
	}
	goto a
i:
	z = e + 16
	f = z
	g = 8972214
	A = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == C {
		goto v
	}
	E = B - C
w:
	if E == 0 {
		goto b
	}
	i = z
	j = 8972042
	F = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == H {
		goto y
	}
	J = G - H
z:
	if J != 0 {
		goto a
	}
	goto b
v:
	h = 1
	D = A - h
	if D != 0 {
		f = f + h
		g = g + h
		A = D
		goto u
	}
	E = 0
	goto w
y:
	k = 1
	I = F - k
	if I != 0 {
		i = i + k
		j = j + k
		F = I
		goto x
	}
	J = 0
	goto z
m:
	L = d + 16
	N = 8870428
	if L == N {
		goto A
	}
	l = L
	n = N
	o = 3
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto C
	}
	p = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[32]))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[32]))))
	if O == P {
		l = l + p
		n = n + p
		o = o - p
		goto B
	}
	q = O - P
e:
	if q == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Q = aj
	goto n
A:
	q = 0
	goto e
C:
	q = 0
	goto e
o:
	v = 0
	goto d
q:
	v = 0
	goto d
s:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto r
	}
	Z = 0
	goto t
k:
	ab = 3
	goto l
}
func Fn14584(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, o, p, q, r, s, e, t, f, g, h, u int32
	var v, w, i, x, y, z, A, B, C, D, j int32
	_, _ = z, C
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8564676, d+-48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	r = Fn6210(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn3212(m, q, 8807567, 8, 0, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8800
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	x = Fn14586(m, d+-40, g, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	C = Fn3172(m, e, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	j = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	z = Fn3172(m, e, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 2
	goto g
}
func Fn14659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, i, e, u, v, d, w, f, g, x, j, k int32
	var h, l, n, y, z, o, p, A, B, C, D int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn728(m, r, 8571568, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	d = Fn6232(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0) != 0 {
		goto c
	}
	f = e - v
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = 1
	if uint32(j) < uint32(x-j) {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	h = k & 255
	l = 0
	if base.B2i32(h == l)|base.B2i32(l2 == h) == l {
		goto e
	}
	z = k&65280 | l2
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(z)
	o = 2
	if base.B2i32(h == o)|base.B2i32(l2 != o) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn14500(m, A, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn14660(m, d, l1, f)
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
c:
	m.StepsLeft = b - 1
	Fn697(m, 1, 8693485, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	if l2 == 2 {
		goto f
	}
	n = 8733443
g:
	m.StepsLeft = b - 1
	Fn697(m, 1, n, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = 8733486
	goto g
}
func Fn14688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	m.StepsLeft = a - 1
	Fn4616(m, 57639512)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639464)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639564)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639368)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639416)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639220)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639268)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640416)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640464)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639316)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639612)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639664)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639724)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639772)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639820)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639868)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639916)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639964)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640016)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640064)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640128)
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640176)
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640224)
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640272)
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640320)
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640368)
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640512)
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640560)
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640764)
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57640712)
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57639140)
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn14744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, t, h, d, u, v, e, o, p, q, w, f, g, j int32
	var r, x, y, s, z, k, A, B, C, D, l int32
	i = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	c = int32(1) << (uint(n) % 32)
	if l3 == -2 {
		e = i
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = l3
	d = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= h {
		goto g
	}
	if d != 0 {
		e = d
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	e = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = c
	if uint32(l4) < uint32(o) {
		goto i
	}
	p = l4
j:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = p
	if base.B2i32(l4 == 0)|base.B2i32(l3 == -2) != 0 {
		goto b
	}
	if e == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5045(m, e, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	if q == 0 {
		goto b
	}
	f = l3
	g = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	if f < j {
		l = j
		goto c
	}
	if g == 10001 {
		goto a
	}
	r = g - 1
	x = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if uint32(x) <= uint32(r) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(f) <= uint32(int32(base.Ui32(int32(-1))>>(uint(s)%32))) {
		goto l
	}
	k = -1
m:
	if c != k {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	f = C
	g = g + 1
	goto k
g:
	if base.B2i32(9999 < uint32(d))|base.B2i32(uint32(int32(uint32(t*c)>>2)) <= uint32(h)) != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(u+h<<2)))
	h = v
	d = d + 1
	goto f
i:
	p = o
	goto j
c:
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn14740(m, l5)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	l = -1
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	goto b
e:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	z = Fn14741(m, l0, (f+1)<<(uint(s)%32), int32(int64(y)+int64(r<<(uint(n)%32))), c)
	a = m.M
	b = m.StepsLeft
	k = z
	goto m
n:
	if k <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if A == g {
		l = j
		goto c
	}
	goto a
	goto a
}
func Fn14871(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var g, r, h, i, s, t, x, u, j, k, l, c, n, o, d, f int32
	var p, v, w, y, q, a int32
	g = 0
	r = l0 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = r + h
	if h != 0 {
		goto e
	}
	j = i
f:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if k == 46 {
		a = g
		goto a
	}
	l = l1 & 1048576
	if l != 0 {
		goto g
	}
h:
	c = l0 + 17
	n = 1
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = c - 1
	d = base.B2i32(uint32(j) <= uint32(o))
	if uint32(j) <= uint32(o) {
		a = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if f == 46 {
		goto j
	}
	if 63 < uint32(n&255) {
		a = d
		goto a
	}
	if l == 0 {
		goto b
	}
	if f == 45 {
		goto k
	}
c:
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 26) == 0 {
		a = d
		goto a
	}
b:
	q = n + 1
d:
	c = c + 1
	n = q
	goto i
a:
	m.StepsLeft = e
	return a
e:
	s = i - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	x = base.B2i32(t == 46)
	if 253 < uint32(h-x) {
		a = g
		goto a
	}
	if t == 46 {
		goto l
	}
	u = i
m:
	j = u
	goto f
l:
	u = s
	goto m
g:
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 26) == 0 {
		a = g
		goto a
	}
	goto h
j:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if p == 46 {
		a = d
		goto a
	}
	v = 1
	if l == 0 {
		q = v
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-2))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 26) == 0 {
		a = d
		goto a
	}
	if base.B2i32(uint32(p-48) < 10)|base.B2i32(uint32(p|32-97) < 26) != 0 {
		q = v
		goto d
	}
	a = d
	goto a
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn14957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, d, l, x, g, h, e, n, y, i, j, o, p, q, r int32
	var s, z, k, f, A, B, t, u, c int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&2 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto f
	}
	g = d
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 23
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 0 {
		goto h
	}
	i = h
i:
	if h != 0 {
		goto j
	}
	j = g
k:
	if d != 0 {
		goto l
	}
	o = j
m:
	p = (o + 32) & -64
	if p == 0 {
		c = e
		goto a
	}
	if d != 0 {
		goto n
	}
	q = i
o:
	r = (q + 32) & -64
	if r == 0 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s <= 0 {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = 0
	f = z + 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r != (A+32)&-64 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != (B+32)&-64 {
		goto b
	}
	t = 0
	if l2 == t {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 35
e:
	m.StepsLeft = b
	return 7
f:
	x = base.I32_div_s(l*d+36, int32(72))
	g = x
	goto g
h:
	y = base.I32_div_s(n*h+36, int32(72))
	i = y
	goto i
a:
	m.StepsLeft = b
	return c
j:
	j = i
	goto k
l:
	o = g
	goto m
n:
	q = j
	goto o
c:
	c = e
	goto a
b:
	u = k + 1
	if s != u {
		k = u
		f = f + 16
		goto p
	}
	goto c
	goto c
}
func Fn15076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, h, w, x, i, j, y, z, k, A, f, B, l int32
	var n, g, C, e, o, p, q, r, s, D, E, F, G, H, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	h = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668707360, l1, c+8)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(uint32(x) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = 0
	m.StepsLeft = b - 1
	y = Fn14966(m, u, 4, j, i, j, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = y
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		d = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m.StepsLeft = b - 1
	f = Fn14991(m, l1, A<<1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn14993(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if E == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn15130(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = 0
	d = 0
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(e+1) < uint32(C) {
		goto h
	}
	q = 0
	r = e
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_extend16_s(q&65535) << 6
	s = g + 4
	if uint32(s) < uint32(n+l<<2) {
		g = s
		goto g
	}
	goto e
h:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	p = 8
	q = o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))
	r = e + 2
	goto i
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
	goto b
}
func Fn15439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, N, c, o, r, j, O, k, B, P, s, t, u, d, h, C int32
	var D, E, F, G, H, v, w, e, I, x, l, Q, n, J, R, y int32
	var z, A, i, S, K, T, p, L, f, g int32
	q = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(o) <= uint32(r) {
		u = r
		goto d
	}
	j = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch O {
	case 0, 9, 10, 12, 13, 32:
		s = j
		goto b
	default:
		u = j
	case 37:
		goto g
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if uint32(d) <= uint32(h) {
		f = h
		g = q
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 91 {
		goto h
	}
	if C != 123 {
		F = h
		G = q
		H = 1
		goto i
	}
	D = 125
j:
	E = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = E
	F = E
	G = D
	H = 0
i:
	v = F
	w = l2
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(v) {
		f = v
		g = e
		goto a
	}
	I = c + 12
	x = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(d) <= uint32(x) {
		A = x
		goto e
	}
	l = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	switch Q {
	case 0, 9, 10, 12, 13, 32:
		y = l
		goto c
	default:
		A = l
	case 37:
		goto m
	}
e:
	*(*int32)(unsafe.Add(b, uint32(I))) = A
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) <= uint32(i) {
		f = i
		g = e
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == G {
		goto n
	}
	K = 0
	if base.B2i32(l2 == K)|base.B2i32(e < l1) == K {
		f = i
		g = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn15435(m, c+12, d, l3)
	b = m.M
	a = m.StepsLeft
	if l2 != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i == p {
		goto q
	}
	L = e + 1
	if H == 0 {
		v = p
		w = w + 4
		e = L
		goto k
	}
	f = p
	g = L
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = c + 16
	m.StepsLeft = a
	return g
r:
	u = t
	goto d
b:
	t = s + 1
	if uint32(t) < uint32(o) {
		j = t
		goto f
	}
	goto r
g:
	k = j + 1
	B = 37
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch B - 10 {
	case 0, 3:
		goto t
	default:
	}
	if o != k {
		goto u
	}
	s = o
	goto b
t:
	s = k - 1
	goto b
u:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	k = k + 1
	B = P
	goto s
h:
	D = 93
	goto j
v:
	A = z
	goto e
c:
	z = y + 1
	if uint32(z) < uint32(d) {
		l = z
		goto l
	}
	goto v
m:
	n = l + 1
	J = 37
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J - 10 {
	case 0, 3:
		goto x
	default:
	}
	if d != n {
		goto y
	}
	y = d
	goto c
x:
	y = n - 1
	goto c
y:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + 1
	J = R
	goto w
n:
	f = i + 1
	g = e
	goto a
o:
	*(*int32)(unsafe.Add(b, uint32(w))) = T
	goto p
q:
	f = p
	g = -1
	goto a
}
func Fn15473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, e, t, u, v, h, w, i, x, j, y, z, A int32
	var k, f, B, C, D, l, E, d, F, G, n, o, p, H, I, J int32
	var K, g int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if q != 0 {
		g = 0
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if s != 0 {
		goto c
	}
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = A + 1
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+58)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(D) < uint32(B+C+1) {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if F != 0 {
		goto h
	}
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	K = J + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= uint32(t+u) {
		goto j
	}
k:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		k = 1
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	z = y - j
	*(*uint16)(unsafe.Add(a, uint32(x+i<<(uint(j)%32)-2))) = uint16(z)
	goto d
j:
	m.StepsLeft = b - 1
	h = Fn14914(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h != 0 {
		g = h
		goto a
	}
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	l = Fn14914(m, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto a
	}
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	o = G + n<<3
	p = 10
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2 >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(o))) = l1 >> (uint(p) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(n+H))) = uint8(I)
	goto i
}
func Fn15709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var w, x, h, e, f, y, i, d, j, k, g, l, n, o, p, q int32
	var r, s, t, c, u, v int32
	if l1 != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l3)))
		x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		h = l1
		e = l2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
			if f == 0 {
			} else {
				y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
				i = w - l0*x + y*3
				d = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
				j = f & 7
				if j == 0 {
					r = f
					s = i
				} else {
					k = f
					g = i
					l = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
						n = g + 3
						o = 1
						p = k - o
						q = l + o
						if q&65535 != j {
							k = p
							g = n
							l = q
							continue
						}
						break
						break
					}
					r = p
					s = n
				}
				if uint32(f) < 8 {
				} else {
					t = r
					c = s
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(d)
						u = t - 8
						if u&65535 != 0 {
							t = u
							c = c + 24
							continue
						}
						break
						break
					}
				}
			}
			v = h - 1
			if v != 0 {
				h = v
				e = e + 6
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
func Fn15711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, o, p, h, d, i, e, j, k, q, r, l, s, t, u int32
	var n, v, f int32
	g = 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c&g != 0 {
		goto d
	}
e:
	h = 32
	d = 6
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 9795
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 9796
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 9797
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 9798
	i = 1
	e = i << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	j = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(e) >> (uint(j) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(e) >> (uint(i) % 32))
	k = 0
	q = base.B2i32(c&32 == k) | int32(uint32(c)>>2)&j
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	l = Fn15718(m, l0, k, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if t&2 == 0 {
		goto g
	}
c:
	f = 0
b:
	m.StepsLeft = b
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o+p < 256 {
		h = g
		d = 12
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 9799
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 9800
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 9801
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 9802
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	n = Fn15718(m, l0, 1, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	goto c
	goto c
}
func Fn15747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, o, p, q, r, s, t, u, v, w, x int32
	var f, y, z, A, g, h, B, C, D, E, i, F, d int32
	_ = v
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if o == 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, 1, l0+84)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	m.StepsLeft = b - 1
	z = Fn14913(m, e, x, f, y, f, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l0+84)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F | 1
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	d = 132
	goto b
d:
	d = 158
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0+84)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if t == 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	Fn14910(m, e, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = E
	goto b
}
func Fn15787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, g, h, i, o, j, k, p, l, c, d, n, t, u int32
	var v, q, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if l4 < e {
	} else {
		s = *(*int32)(unsafe.Add(b, uint32(l1)))
		if s+e <= l4 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
			g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			h = l2 + g
			if base.B2i32(l2 < 0)^base.B2i32(h < g) != 0 {
				i = h>>31 ^ -2147483648
			} else {
				i = h
			}
			if l2 < i {
				o = i
			} else {
				o = l2
			}
			j = l3 + f
			if base.B2i32(l3 < 0)^base.B2i32(j < f) != 0 {
				k = j>>31 ^ -2147483648
			} else {
				k = j
			}
			if l3 < k {
				p = k
			} else {
				p = l3
			}
			l = l3
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c == p-l3 {
					break
				}
				d = l2
				n = (l4 - e) * (f * g)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if d != o {
						t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
						u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
						v = int32(*(*uint8)(unsafe.Add(b, uint32(t+c*u+n))))
						if v != 0 {
							m.StepsLeft = a - 1
							Fn15774(m, l0, d, l, l5)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						q = 1
						d = d + q
						n = n + q
						continue
					}
					break
					break
				}
				r = 1
				l = l + r
				c = c + r
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn15846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, n, e, b, f, g, o, p, s, h, t, u, v, w, c, i int32
	var q, r, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l3) < 4 {
		j = l
		k = -2
		goto a
	}
	n = 4
	e = n
	b = l
	f = -1
	g = l3 - n
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	o = e - 4
	p = o + l2
	if b != 0 {
		goto d
	}
	h = l2 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	c = t<<16 | u<<24 | v<<8 | w
e:
	if c != 65279 {
		goto f
	}
	i = b
g:
	q = f - 8
	if 4 <= uint32(g) {
		goto h
	}
b:
	j = i
	k = q - 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	m.StepsLeft = d
	return k
i:
	if base.B2i32(c&2095104 == 55296)|base.B2i32(1114111 < uint32(c)) != 0 {
		j = b
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = d
	return e
d:
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	c = s
	goto e
f:
	if c != -131072 {
		goto i
	}
	i = b ^ 1
	goto g
h:
	r = 4
	if uint32(o) < 1073741819 {
		e = e + r
		b = i
		f = q
		g = g - r
		goto c
	}
	goto b
	goto b
}
func Fn15925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if uint32(l2-160) < 96 {
		b = -160
		c = 22281824
		goto b
	}
	if l2 == 402 {
		goto c
	}
	if uint32(l2-912) < 56 {
		b = -912
		c = 22281920
		goto b
	}
	if uint32(l2-1488) <= 26 {
		goto d
	}
	if l2 == 8319 {
		goto e
	}
	if l2 == 8359 {
		goto f
	}
	if uint32(l2-8728) < 80 {
		b = -8728
		c = 22281984
		goto b
	}
	if l2 == 8976 {
		goto g
	}
	if l2&-2 == 8992 {
		goto h
	}
	if 167 < uint32(l2-9472) {
		goto i
	}
	b = -9472
	c = 22282368
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
i:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
c:
	a = 159
	goto a
d:
	a = l2 - 80
	goto a
e:
	a = 252
	goto a
f:
	a = 158
	goto a
g:
	a = 169
	goto a
h:
	a = l2 | -44
	goto a
}
func Fn15931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var d, a, b, e, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto b
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 22283408
		goto a
	}
	if uint32(l2-304) < 104 {
		a = -304
		b = 22284448
		goto a
	}
	if l2&-32 == 704 {
		goto c
	}
	if l2 == 960 {
		goto d
	}
	if uint32(l2-8208) < 56 {
		a = -8208
		b = 22285856
		goto a
	}
	d = l2 & -8
	if d == 8480 {
		goto e
	}
	if uint32(l2-8704) < 104 {
		a = -8704
		b = 22288112
		goto a
	}
	if l2 == 9674 {
		goto f
	}
	if d != 64256 {
		goto g
	}
	a = -64256
	b = 22283504
a:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	if e != 0 {
		c = e
		goto b
	}
g:
	return -1
b:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(c)
	return 1
c:
	a = -704
	b = 22288032
	goto a
d:
	c = 185
	goto b
e:
	a = -8480
	b = 22288104
	goto a
f:
	c = 215
	goto b
}
func Fn15995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 43 {
	case 0, 1, 2, 3, 4, 79, 80, 81, 82, 83:
		goto b
	default:
		a = -1
	}
a:
	return a
b:
	if uint32(l2) < 2 {
		a = -2
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 93 < uint32((e-33)&255) {
		goto c
	}
	c = d*94 + e
	if 11500 < uint32(c) {
		goto d
	}
	if 4544 < uint32(c) {
		goto e
	}
	f = 22395776
	g = -8150
f:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(f+c<<1+g))))
	if h == 65533 {
		a = -1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	a = 2
	goto a
c:
	return -1
d:
	f = 22396720
	g = -23002
	goto f
e:
	return -1
}
func Fn16029(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var d, c, i, a, g, h, j, e, b int32
	d = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	if base.B2i32(uint32(d-33) < 7)|base.B2i32(d == 66) == 0 {
		goto d
	}
e:
	c = -1
	i = int32(*(*uint8)(unsafe.Add(f, uint32(l1)+1)))
	if 93 < uint32((i-33)&255) {
		b = c
		goto a
	}
	a = d*94 + i
	if uint32(a) <= 6236 {
		goto f
	}
	if uint32(a) <= 6424 {
		goto g
	}
	if 11825 < uint32(a) {
		b = c
		goto a
	}
	g = 22540144
	h = -12850
c:
	j = int32(*(*uint16)(unsafe.Add(f, uint32(h+(g+a<<1)))))
	if j == 65533 {
		b = c
		goto a
	}
	e = j
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = e
	b = 2
a:
	return b
d:
	if 57 < uint32((d-68)&255) {
		b = -1
		goto a
	}
	goto e
f:
	if uint32(a) < 3635 {
		goto h
	}
	switch a - 3706 {
	case 0:
		e = 20128
		goto b
	default:
		b = c
		goto a
	case 7:
		goto i
	case 12:
		goto j
	}
h:
	g = 22539056
	h = -6270
	goto c
j:
	e = 21241
	goto b
i:
	e = 20907
	goto b
g:
	if 6271 <= uint32(a) {
		b = c
		goto a
	}
	g = 22540064
	h = -12474
	goto c
}
func Fn16045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, f, c, g, h, b, i, j, k, l, e int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	f = a & 255
	if 0 <= a {
		goto b
	}
	if 93 < uint32((a+95)&255) {
		goto c
	}
	if uint32(l3) < 2 {
		e = -2
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l2)+1)))
	g = 255
	if base.B2i32(uint32((c+-64)&g) < 63)|base.B2i32(uint32((c+95)&g) <= 93) == 0 {
		goto d
	}
	if base.B2i32(uint32(a) < 4294967240)|base.B2i32(uint32((a+55)&255) <= 48) == 0 {
		goto e
	}
	if 160 < uint32(c) {
		goto f
	}
	h = -64
g:
	b = f*157 + c + h - 25277
	if uint32(b) <= 6279 {
		goto h
	}
	if 13931 < uint32(b) {
		goto i
	}
	i = b<<1 + 22826544
j:
	j = int32(*(*uint16)(unsafe.Add(d, uint32(i))))
	if j == 65533 {
		e = -1
		goto a
	}
	k = j
	l = 2
k:
	*(*int32)(unsafe.Add(d, uint32(l1))) = k
	e = l
a:
	return e
b:
	k = f
	l = 1
	goto k
c:
	return -1
d:
	return -1
e:
	return -1
f:
	h = -98
	goto g
h:
	if !(6120 < uint32(b)) {
		i = b<<1 + 22826848
		goto j
	}
	return -1
i:
	return -1
}
func Fn16090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, d, h, e, f, n, o, u, v, g, i, p, q, j, w int32
	var k, x, y, r, z, A, B, s, C, D, E, F, l int32
	m.StepsLeft = b - 1
	c = Fn5044(m, 20)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		if 3 < d {
			n = 0 - e
		} else {
			n = h
		}
		if e < 0 {
			l = n
		} else {
			o = 24
			u = base.I32_div_s(int32(uint32(e)>>(uint(o)%32))*d, int32(-8))
			v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
			if v != 0 {
				l = e&16777215 | u<<(uint(o)%32) + 2130706432
			} else {
				g = 8
				i = g - d
				p = f + 16
				q = 2
				j = h << (uint(q) % 32)
				w = *(*int32)(unsafe.Add(a, uint32(p+j)))
				k = e << (uint(q) % 32)
				x = *(*int32)(unsafe.Add(a, uint32(p+k)))
				y = base.I32_div_s(i*w+x*d, g)
				r = f + 1040
				z = *(*int32)(unsafe.Add(a, uint32(r+j)))
				A = *(*int32)(unsafe.Add(a, uint32(k+r)))
				B = base.I32_div_s(z*i+A*d, g)
				s = f + 2064
				C = *(*int32)(unsafe.Add(a, uint32(s+j)))
				D = *(*int32)(unsafe.Add(a, uint32(s+k)))
				E = base.I32_div_s(C*i+D*d, g)
				m.StepsLeft = b - 1
				F = Fn15771(m, f, y, B, E, 0)
				a = m.M
				b = m.StepsLeft
				l = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn16302(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, I, p, q, J, K, L, N, d, D, e, O, r, s, P float64
	var Q, R, S, f, E, g, T, t, u, U, V, W, X, h, F, G float64
	var i, Y, v, w, Z, aa, ab, ac, j, H, x float64
	var ad, k, y, ae, af, l, z, ag, ah, n, A, ai, aj, o, B, ak int32
	C = float64(0)
	if base.F64_lt(l0, float64(-3)) != 0 {
		x = C
		goto e
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(l0, float64(3)) == 0 {
		x = C
		goto e
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	F = float64(1)
h:
	G = base.F64_div(l0, float64(3))
	if base.F64_ne(G, float64(0)) != 0 {
		goto i
	}
	H = float64(1)
j:
	x = base.F64_mul(F, H)
e:
	m.StepsLeft = a
	return x
f:
	c = base.F64_mul(l0, float64(-3.141592653589793))
	ad = m.G0
	k = ad - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto k
	}
	if 2146435072 <= uint32(y) {
		goto l
	}
	m.StepsLeft = a - 1
	ae = Fn24453(m, c, k)
	b = m.M
	a = m.StepsLeft
	p = *(*float64)(unsafe.Add(b, uint32(k)+8))
	q = *(*float64)(unsafe.Add(b, uint32(k)))
	switch ae&3 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = a - 1
	J = Fn24454(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = J
a:
	m.G0 = k + 16
	D = base.F64_div(l0, float64(-3))
	if base.F64_ne(D, float64(0)) != 0 {
		goto p
	}
	E = float64(1)
q:
	m.StepsLeft = a
	return base.F64_mul(base.F64_div(d, c), E)
k:
	if uint32(y) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn24454(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	d = I
	goto a
l:
	d = base.F64_sub(c, c)
	goto a
o:
	m.StepsLeft = a - 1
	N = Fn24452(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(N)
	goto a
n:
	m.StepsLeft = a - 1
	L = Fn24454(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(L)
	goto a
m:
	m.StepsLeft = a - 1
	K = Fn24452(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = K
	goto a
p:
	e = base.F64_mul(D, float64(3.141592653589793))
	af = m.G0
	l = af - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto r
	}
	if 2146435072 <= uint32(z) {
		goto s
	}
	m.StepsLeft = a - 1
	ag = Fn24453(m, e, l)
	b = m.M
	a = m.StepsLeft
	r = *(*float64)(unsafe.Add(b, uint32(l)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l)))
	switch ag&3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = a - 1
	P = Fn24454(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = P
b:
	m.G0 = l + 16
	E = base.F64_div(f, e)
	goto q
r:
	if uint32(z) < 1045430272 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn24454(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = O
	goto b
s:
	f = base.F64_sub(e, e)
	goto b
v:
	m.StepsLeft = a - 1
	S = Fn24452(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(S)
	goto b
u:
	m.StepsLeft = a - 1
	R = Fn24454(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(R)
	goto b
t:
	m.StepsLeft = a - 1
	Q = Fn24452(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = Q
	goto b
g:
	g = base.F64_mul(l0, float64(3.141592653589793))
	ah = m.G0
	n = ah - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(A) {
		goto x
	}
	m.StepsLeft = a - 1
	ai = Fn24453(m, g, n)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(n)+8))
	u = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ai&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = a - 1
	U = Fn24454(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = U
c:
	m.G0 = n + 16
	F = base.F64_div(h, g)
	goto h
w:
	if uint32(A) < 1045430272 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn24454(m, g, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	h = T
	goto c
x:
	h = base.F64_sub(g, g)
	goto c
A:
	m.StepsLeft = a - 1
	X = Fn24452(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(X)
	goto c
z:
	m.StepsLeft = a - 1
	W = Fn24454(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(W)
	goto c
y:
	m.StepsLeft = a - 1
	V = Fn24452(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = V
	goto c
i:
	i = base.F64_mul(G, float64(3.141592653589793))
	aj = m.G0
	o = aj - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(B) {
		goto C
	}
	m.StepsLeft = a - 1
	ak = Fn24453(m, i, o)
	b = m.M
	a = m.StepsLeft
	v = *(*float64)(unsafe.Add(b, uint32(o)+8))
	w = *(*float64)(unsafe.Add(b, uint32(o)))
	switch ak&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	m.StepsLeft = a - 1
	Z = Fn24454(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = Z
d:
	m.G0 = o + 16
	H = base.F64_div(j, i)
	goto j
B:
	if uint32(B) < 1045430272 {
		j = i
		goto d
	}
	m.StepsLeft = a - 1
	Y = Fn24454(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	j = Y
	goto d
C:
	j = base.F64_sub(i, i)
	goto d
F:
	m.StepsLeft = a - 1
	ac = Fn24452(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ac)
	goto d
E:
	m.StepsLeft = a - 1
	ab = Fn24454(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ab)
	goto d
D:
	m.StepsLeft = a - 1
	aa = Fn24452(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = aa
	goto d
}
func Fn16363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, f, q, r, s, t, u, v, h, w, x, y, z, A int32
	var b, i, B, j, C, k, D, E, F, G, l, H, I, n, J, o int32
	var K, p, L, N, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if e < q {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	if r < e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if d < s {
		b = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if t < d {
		b = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76])))
	if u != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+d))))
	b = A
c:
	i = b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != C {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == k {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	switch F {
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
a:
	return i
d:
	return -1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<(uint(h)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<(uint(h)%32))))
	i = x
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = E + 1
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = N + 2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	c = 1
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = I + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < J {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	c = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = G + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	c = 4
	goto b
}
func Fn16385(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn745(m, l1, 8594811, 10, 8989070)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431292, 16, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn745(m, l1, 8718935, 16, 8687888)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431364, 16, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431273, 18, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431546, 12, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431534, 11, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431456, 12, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431469, 11, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431481, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431443, 12, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431457, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431559, 12, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431381, 16, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8431136, 32, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn16396(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[82]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = a - 1
	Fn691(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[83]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn690(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn712(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[82]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn16397(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[82]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = a - 1
	Fn691(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[84]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn690(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn712(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[82]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn16672(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var s, i, c, d, t, j, e, k, l, u, n, f, g, v, h, o int32
	var p, w, q, x, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = s
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l0 + c
		t = *(*int32)(unsafe.Add(a, uint32(d+1588)))
		j = 4
		e = *(*int32)(unsafe.Add(a, uint32(d+j)))
		k = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = t ^ int32(uint32(i&-2147483648|e&2147483646)>>(uint(k)%32)) ^ (0-e&k)&-1727483681
		l = c + j
		if l != 908 {
			i = e
			c = l
			continue
		}
		break
		break
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	n = u
	f = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = l0 + f
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		h = *(*int32)(unsafe.Add(a, uint32(g+912)))
		o = 1
		*(*int32)(unsafe.Add(a, uint32(g+908))) = v ^ int32(uint32(n&-2147483648|h&2147483646)>>(uint(o)%32)) ^ (0-h&o)&-1727483681
		p = f + 4
		if p != 1584 {
			n = h
			f = p
			continue
		}
		break
		break
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2492)) = w ^ int32(uint32(q&2147483646|x&-2147483648)>>(uint(r)%32)) ^ (0-q&r)&-1727483681
	m.StepsLeft = b
	return
}
func Fn16747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, r, h, f, s, i, t, u, v, w, x, y int32
	var z, j, A, B, k, d, C, D, E, F, l, G, H, g, I, J int32
	var K, L, N, O, e, P, Q int32
	_, _ = A, G
	n = m.G0
	c = n - 16
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn1909(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	m.StepsLeft = a - 1
	Fn16761(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = c + 4
	m.StepsLeft = a - 1
	f = Fn1915(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = l2 + l3
	m.StepsLeft = a - 1
	t = Fn1916(m, f, c+8, i, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if v != 6 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	y = Fn16762(m, w, x, 10, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto e
	}
c:
	j = 0
	m.StepsLeft = a - 1
	A = Fn524(m, j, 8554268, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = -1
b:
	P = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn1910(m, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
e:
	k = c + 4
	m.StepsLeft = a - 1
	d = Fn1915(m, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn1916(m, d, c+8, i, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
d:
	l = 0
	m.StepsLeft = a - 1
	G = Fn524(m, l, 8508102, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = -1
	goto b
g:
	g = 0
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+24))
	if J == g {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn4438(m, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4624(m, K, N, 303)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = g
	goto b
f:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if F == 7 {
		goto g
	}
	goto d
	goto d
}
func Fn16748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, e, o, p, q, f, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, d, D, E, F, i, G int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	l = Fn1939(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	e = c + 8
	m.StepsLeft = b - 1
	Fn16760(m, e, k-16, 10)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1931(m, c+24, e, c+4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4984(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn4438(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	m.StepsLeft = b - 1
	Fn1931(m, c+24, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1940(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	B = Fn5042(m, h+16, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn16765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, g, r, s, f, h, t, i, j, u, v, w, x, y int32
	var k, l, n, z, e, o, A, B, C, D, E, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q == 8 {
		goto e
	}
	f = l2*12 + 57643824
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch h - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	k = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z < n {
		c = n
		goto a
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if h == 1 {
		goto h
	}
	o = e
i:
	if o != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn714(m, l0, d+12, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn16628(m, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	if r != s {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - 16
	goto d
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16628(m, f, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	if l3 != 0 {
		goto j
	}
	j = l2
k:
	m.StepsLeft = b - 1
	u = Fn16762(m, f, t, i, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = base.B2i32(u != -1)
	goto a
j:
	j = i
	goto k
b:
	m.StepsLeft = b
	return 0
h:
	o = l3
	goto i
}
func Fn16778(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, A, c, B, p, C, j, d, D, E, F, q, r, G, s, k int32
	var H, I, J, K, t, h, L, l, e, N, O, P, u, v, Q, w int32
	var n, R, S, T, U, x, i, V, f, g, y, W, z, X, Y, Z int32
	var aa, ab, ac, ad int32
	o = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto h
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	D = Fn16772(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	N = Fn16772(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if P != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto k
	}
	w = e
	n = u
l:
	switch n {
	case 0:
		x = 8620802
		goto f
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	U = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = U
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8599670, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16761(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn16620(m, ab, ac, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
h:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto q
	}
	s = d
	k = q
r:
	switch k {
	case 0:
		t = 8620802
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	K = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = d
	g = j
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = G
	goto r
g:
	h = t
	goto e
t:
	t = 8667596
	goto g
s:
	h = 8681743
	goto e
u:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = Q
	goto l
f:
	i = x
	goto c
n:
	x = 8667596
	goto f
m:
	i = 8681743
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = T + 16
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	Fn701(m, Y, 2, 8565737, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16779(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, A, c, B, p, C, j, d, D, E, F, q, r, G, s, k int32
	var H, I, J, K, t, h, L, l, e, N, O, P, u, v, Q, w int32
	var n, R, S, T, U, x, i, V, f, g, y, W, z, X, Y, Z int32
	var aa, ab, ac, ad int32
	o = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto h
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	D = Fn16772(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	N = Fn16772(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if P != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto k
	}
	w = e
	n = u
l:
	switch n {
	case 0:
		x = 8620802
		goto f
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	U = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = U
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8599670, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16761(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn16650(m, ab, ac, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
h:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto q
	}
	s = d
	k = q
r:
	switch k {
	case 0:
		t = 8620802
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	K = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = d
	g = j
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = G
	goto r
g:
	h = t
	goto e
t:
	t = 8667596
	goto g
s:
	h = 8681743
	goto e
u:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = Q
	goto l
f:
	i = x
	goto c
n:
	x = 8667596
	goto f
m:
	i = 8681743
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = T + 16
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	Fn701(m, Y, 2, 8565752, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ah, c, ai, D, aj, E, f, ak, al, am, F, G, an, H, n int32
	var ao, ap, aq, ar, I, h, as, o, at, J, K, au, av, aw, e, ax int32
	var L, N, i, O, p, P, Q, R, q, j, g, r, k, ay, s, S int32
	var T, t, U, u, V, W, X, Y, Z, aa, ab, v, ac, w, d, ad int32
	var az, x, l, aA, ae, af, y, z, A, B, ag, aB int32
	C = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 2 {
		goto k
	}
	E = 1
	f = l0 + 48
	m.StepsLeft = b - 1
	ak = Fn16772(m, f, c+28, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto l
	}
	o = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 4 {
		goto m
	}
	K = 2
	m.StepsLeft = b - 1
	au = Fn715(m, o, c+24, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		z = o
		A = K
		B = 9
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = aw
n:
	if e < 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = int32(uint32(e) >> 5)
	i = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = i >> 31
	p = i ^ O - O
	if uint32(p) <= uint32(N) {
		goto p
	}
	Q = 2
	R = p << (uint(Q) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = N << (uint(Q) % 32)
	g = q + j
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if i < 0 {
		goto q
	}
	s = -1
	S = r | int32(int64(s<<(uint(e)%32))^int64(s))
	if S == s {
		goto r
	}
	W = g
	X = S
s:
	w = W
	d = X ^ -1
e:
	ad = 0
	if d&255 == ad {
		goto t
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d&(0-d))+uint32(_consts[87]))))
	ae = az - 2
u:
	af = ae + (w-q)<<3
v:
	y = af
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	ag = 0
	m.StepsLeft = b - 1
	Fn691(m, B, A, ag, ag, z)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
k:
	D = 2
	m.StepsLeft = b - 1
	Fn690(m, D, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		z = C
		A = C
		B = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	z = f
	A = E
	B = 1
	goto b
l:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	if am != 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 10 {
		goto w
	}
	H = f
	n = F
x:
	switch n {
	case 0:
		I = 8620802
		goto i
	default:
	case 2:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	ar = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	h = ar
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	n = an
	goto x
i:
	h = I
	goto c
z:
	I = 8667596
	goto i
y:
	h = 8681743
	goto c
A:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	h = aq + 16
	goto c
m:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	e = J
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 139586437119
	m.StepsLeft = b - 1
	Fn698(m, 2, 8801464, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
p:
	if i < 0 {
		goto B
	}
	P = e
C:
	y = P
	goto f
B:
	P = -1
	goto C
j:
	Z = -1
	aa = Y & (Z << (uint(e) % 32))
	if aa != 0 {
		w = g
		d = aa
		goto e
	}
	if j+4 == R {
		af = Z
		goto v
	}
	ab = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ab + 4
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		ab = v
		goto D
	}
	w = v
	d = ac
	goto e
E:
	Y = r - 1
	goto j
q:
	k = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+(q-4))))
	if ay == 0 {
		k = k - 4
		goto F
	}
	Y = r
	goto j
r:
	T = g
	t = R - j - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto H
	}
	U = 4
	u = T + U
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if V == -1 {
		T = u
		t = t - U
		goto G
	}
	W = u
	X = V
	goto s
H:
	y = p << 5
	goto f
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32((ad-l)&l)+uint32(_consts[87]))))
	ae = aA + x
	goto u
I:
	if d&16711680 != 0 {
		goto J
	}
	x = 22
	l = int32(uint32(d) >> 24)
	goto d
t:
	if d&65280 == 0 {
		goto I
	}
	x = 6
	l = int32(uint32(d) >> 8)
	goto d
J:
	x = 14
	l = int32(uint32(d) >> 16)
	goto d
}
func Fn16961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, l, e, n, g, J, d, o, f, K, L, p, N, O, P, k int32
	var q, Q, R, i, h, r, s, t, u, v, S int32
	var w, T, j, U, V, x, y, W, X, z, Y, A, Z, aa, ab, c int64
	var B, C, D, E, F, G, H int64
	_ = O
	I = m.G0
	l = -64
	e = I + l
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if n != 0 {
		g = n
	} else {
		g = l1 - l
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(w) {
		J = m.G0
		d = J + -64
		m.G0 = d
		o = 64
		base.MemoryCopy(m, e, l1, o)
		f = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(o) <= uint32(f) {
			K = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(d))) = K
			L = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			N = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			O = Fn16967(m, e, d, L, p, int32(uint32(f-1)>>6), g, N)
			a = m.M
			b = m.StepsLeft
			P = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			q = p + P + -64
		} else {
			k = 64 - f
			if k != 0 {
				base.MemoryCopy(m, d, l1+f+448, k)
			} else {
			}
			if f != 0 {
				base.MemoryCopy(m, k+d, l1+256, f)
			} else {
			}
			q = d
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		m.StepsLeft = b - 1
		Fn16974(m, e, q, g+Q-7)
		a = m.M
		b = m.StepsLeft
		m.G0 = d - -64
		T = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		R = m.G0
		i = R - 16
		m.G0 = i
		j = T * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				r = g + 11 + h
				s = 8
				U = *(*int64)(unsafe.Add(a, uint32(r+s)))
				t = e + h
				V = *(*int64)(unsafe.Add(a, uint32(t+s)))
				x = U ^ V
				y = 0
				W = *(*int64)(unsafe.Add(a, uint32(r)))
				X = *(*int64)(unsafe.Add(a, uint32(t)))
				z = W ^ X
				m.StepsLeft = b - 1
				Fn24584(m, i, x, y, z, y)
				a = m.M
				b = m.StepsLeft
				Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
				j = Y ^ x*z + j
				h = h + 16
				continue
			}
			break
			break
		}
		m.G0 = i + 16
		A = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(A)>>32) ^ A
	} else {
		u = l1 + 256
		v = base.I32_wrap_i64(w)
		S = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if S != 0 {
			Z = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			aa = Fn16964(m, u, v, Z, 23191936)
			a = m.M
			b = m.StepsLeft
			c = aa
		} else {
			m.StepsLeft = b - 1
			ab = Fn16964(m, u, v, 0, g)
			a = m.M
			b = m.StepsLeft
			c = ab
		}
	}
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(B)%64) | c&C<<(uint(D)%64) | (c&E<<(uint(F)%64) | c&G<<(uint(H)%64)) | (int64(uint64(c)>>(uint(H)%64))&G | int64(uint64(c)>>(uint(F)%64))&E | (int64(uint64(c)>>(uint(D)%64))&C | int64(uint64(c)>>(uint(B)%64))))
	m.G0 = e - -64
	m.StepsLeft = b
	return
}
func Fn17038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, f, s, t, u, v, w, g, d, h, i, x, e, j int32
	var y, z, A, B, k, C, D, E, F, G, l, H, I, J, n, K int32
	var o, L, p int32
	_ = u
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn17037(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = l0 - 12
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4417(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 16
	d = c - g
	h = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	*(*int32)(unsafe.Add(a, uint32(c-i))) = x
	e = c - 12
	m.StepsLeft = b - 1
	j = Fn17012(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, C, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+36))
	m.StepsLeft = b - 1
	n = Fn5040(m, 1, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-4))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if o == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, n, o, p)
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	u = Fn524(m, t, 8422210, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn17013(m, l, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return c
}
func Fn17106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, s, i, j, k, l, n, d, e, o, f, t, p, g, u, q int32
	var h, r int32
	if l2 <= 0 {
		goto a
	}
	if l2&1 != 0 {
		goto c
	}
	k = l0
	l = l1
	n = l2
d:
	if l2 == 1 {
		goto a
	}
	d = k
	e = l
	o = n + 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 127 {
		goto f
	}
g:
	p = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(g) <= 127 {
		goto i
	}
b:
	q = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(q)
	h = 2
	r = o - h
	if h < r {
		d = d + 4
		e = e + h
		o = r
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(c) <= 127 {
		goto k
	}
l:
	i = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	j = 1
	k = l0 + 2
	l = l1 + j
	n = l2 - j
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(s)>>(uint(c)%32))&1 != 0 {
		i = c
		goto m
	}
	goto l
f:
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(t)>>(uint(f)%32))&1 != 0 {
		p = f
		goto h
	}
	goto g
i:
	u = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(u)>>(uint(g)%32))&1 != 0 {
		q = g
		goto j
	}
	goto b
	goto b
}
func Fn17295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, p, e, f, q, j, g, k, l, r, s, t, u, v, c int32
	var w, x, y, z, n, A, B, C, o, D, h int32
	_ = B
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == p {
		goto e
	}
f:
	m.StepsLeft = b - 1
	c = Fn17078(m, 56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = c
	h = c
c:
	m.StepsLeft = b
	return h
e:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		h = i
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn17078(m, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if d <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < j {
		goto j
	}
	g = j
k:
	if g < e {
		goto l
	}
	k = e
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s != 0 {
		goto n
	}
o:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	e = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = d
	goto k
l:
	k = g
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17080(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(n)
	m.StepsLeft = b - 1
	B = Fn17147(m, c, y, x, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, e, t, u, v, w, h, j, i, x, y, k, l, n int32
	var f, z, o, A, p, B, C, D, q, r, E, d int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != t {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto b
	}
	if e <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = v
	j = e
	i = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != y {
		d = g
		goto a
	}
	k = 4
	l = j - 1
	if l != 0 {
		h = h + k
		j = l
		i = i + k
		goto d
	}
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	n = 0
	f = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = z + f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A+f)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	if C == 0 {
		goto h
	}
	q = 1
	r = n + q
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < E {
		n = r
		f = f + 4
		goto f
	}
	d = q
	goto a
b:
	if e <= 0 {
		d = 1
		goto a
	}
	goto e
c:
	d = 1
	goto a
h:
	d = 0
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn17472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ab, c, g, D, E, F, G, v, H, h, w, x, p, I, q int32
	var r, y, s, z, A, J, i, t, u, j, ac, K, L, N, O, f int32
	var P, B, Q, R, ad, S, k, T, l, U, V, W, X, d, ae, e int32
	var af, ag, ah, Y, Z, aa, ai, n, o, aj, ak int32
	_ = aj
	C = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = l0 + 55074976
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if l1 == C {
		o = g
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 0 {
		o = g
		goto b
	}
	F = E
	G = l1
	v = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = F
	h = G + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = base.I32_extend8_s(H)
	if uint32((w-65)&255) < 26 {
		goto k
	}
	x = w
l:
	p = x & 255
	switch p - 32 {
	case 0, 13:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto m
	default:
	}
	if p == 95 {
		goto g
	}
m:
	if 4 < uint32((x-9)&255) {
		goto n
	}
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 0 {
		H = I
		h = h + 1
		goto j
	}
	V = v
o:
	if V < 2 {
		o = g
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = 1
	d = W + X
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	e = int32(uint32(ae) >> (uint(X) % 32))
	if e <= 80 {
		goto p
	}
	if uint32(e) <= 107 {
		goto q
	}
	if uint32(e) <= 125 {
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 126 {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n = ai | (Z<<16 | aa<<24 | Y<<8)
c:
	o = n
b:
	m.StepsLeft = b - 1
	aj = Fn17465(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto t
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return o
n:
	if v&1 == 0 {
		o = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto u
	}
	r = q + 1
	y = int32(uint32(p)>>23)&256 + p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= z {
		goto v
	}
	if 16 <= uint32(s) {
		goto w
	}
	Q = s
	R = r
x:
	m.StepsLeft = b - 1
	ad = Fn17467(m, c, R, Q, y)
	a = m.M
	b = m.StepsLeft
	l = ad
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if U != 0 {
		F = U
		G = h
		v = l
		goto i
	}
	V = l
	goto o
k:
	x = w | 32
	goto l
u:
	l = 0
	goto d
h:
	l = T&1 ^ 3
	goto d
a:
	l = k
	goto d
e:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	k = S
	goto a
v:
	if s != y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z - A
	if z != 0 {
		k = A
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(J) < 32 {
		k = A
		goto a
	}
	T = J
	goto h
w:
	i = s
	t = q
	u = r
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i & 255
	if uint32(j) <= 31 {
		goto z
	}
	if i&1 != 0 {
		goto e
	}
	if uint32(j) < 162 {
		f = u
		goto f
	}
	if uint32(j) <= 215 {
		f = t + 2
		goto f
	}
	if uint32(j) <= 251 {
		f = t + 3
		goto f
	}
	O = 1
	f = u + int32(uint32(i)>>(uint(O)%32))&O + 3
f:
	P = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 16 <= uint32(B) {
		i = B
		t = f
		u = P
		goto y
	}
	Q = B
	R = P
	goto x
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if y != ac {
		goto e
	}
	K = t + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - 17
	L = 1
	if j != 16 {
		k = L
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(N) < 32 {
		k = L
		goto a
	}
	T = N
	goto h
p:
	n = e - 16
	goto c
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = af | e<<8 - 20736
	goto c
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = ag | (e<<16 | ah<<8) - 7077888
	goto c
s:
	n = Z<<8 | aa<<16 | Y
	goto c
t:
	m.StepsLeft = b
	return 0
}
func Fn17530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ar, d, bV, bW, L, bX, as, c, at, bY, au, av, N, aw, ax int32
	var O, ay, az, P, aA, e, i, q, aB, aC, aD, Q, aE, aF, R, r int32
	var aG, S, s, t, T, aH, aI, aJ, aK, bZ, b0, u, U, V, b1, aL int32
	var aM, aN, v, j, b2, aO, aP, W, aQ, aR, X, aS, aT, Y, aU, f int32
	var k, w, aV, aW, aX, Z, aY, aZ, aa, x, a0, ab, y, z, ac, a1 int32
	var a2, a3, a4, a5, A, l, b3, a6, a7, ad, a8, a9, ae, ba, bb, af int32
	var bc, g, n, B, bd, be, bf, ag, bg, bh, ah, C, bi, ai, D, E int32
	var aj, bj, bk, bl, bm, bn, F, o, b4, bo, bp, ak, bq, br, al, bs int32
	var bt, am, bu, h, p, G, bv, bw, bx, an, by, bz, ao, H, bA, ap int32
	var I, J, aq, bB, bC, bD, bE, b5, b6, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = l0 + 36
	if base.B2i32(K == ar)|base.B2i32(K == d) == 0 {
		goto m
	}
	L = ar
n:
	if L != d {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l1 + 36
	if as != c {
		goto q
	}
r:
	if (c^d)&3 != 0 {
		goto s
	}
	if c&3 == 0 {
		e = c
		i = d
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(au)
	if au == 0 {
		goto a
	}
	bF = 37
	av = l0 + bF
	N = l1 + bF
	if N&3 == 0 {
		goto t
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw == 0 {
		goto a
	}
	bG = 38
	ax = l0 + bG
	O = l1 + bG
	if O&3 == 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay == 0 {
		goto a
	}
	bH = 39
	az = l0 + bH
	P = l1 + bH
	if P&3 == 0 {
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	if aA == 0 {
		goto a
	}
	bI = 40
	e = l1 + bI
	i = l0 + bI
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = -2139062144
	if (16843008-q|q)&aB != aB {
		S = e
		s = q
		t = i
		goto i
	}
	aC = e
	aD = q
	Q = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	aE = 4
	aF = Q + aE
	R = aC + aE
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = -2139062144
	if (16843008-r|r)&aG == aG {
		aC = R
		aD = r
		Q = aF
		goto w
	}
	S = R
	s = r
	t = aF
i:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto a
	}
	T = S + 1
	aH = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	aJ = aH + aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	if aK != 0 {
		T = T + aI
		aH = aJ
		goto x
	}
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = bZ
	U = b0
y:
	if c == U {
		goto z
	}
	V = U
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if u == b1 {
		goto B
	}
	aL = u
C:
	if c == u {
		goto D
	}
	aM = aL
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aM
	aN = 4
	v = l0 + aN
	j = l1 + aN
	if (j^v)&3 != 0 {
		goto F
	}
	if j&3 == 0 {
		f = j
		k = v
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	bJ = 5
	aP = l0 + bJ
	W = l1 + bJ
	if W&3 == 0 {
		goto G
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	if aQ == 0 {
		goto b
	}
	bK = 6
	aR = l0 + bK
	X = l1 + bK
	if X&3 == 0 {
		goto H
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aS)
	if aS == 0 {
		goto b
	}
	bL = 7
	aT = l0 + bL
	Y = l1 + bL
	if Y&3 == 0 {
		goto I
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	if aU == 0 {
		goto b
	}
	bM = 8
	f = l1 + bM
	k = l0 + bM
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = -2139062144
	if (16843008-w|w)&aV != aV {
		ab = f
		y = w
		z = k
		goto j
	}
	aW = f
	aX = w
	Z = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	aY = 4
	aZ = Z + aY
	aa = aW + aY
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = -2139062144
	if (16843008-x|x)&a0 == a0 {
		aW = aa
		aX = x
		Z = aZ
		goto J
	}
	ab = aa
	y = x
	z = aZ
j:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(y)
	if y&255 == 0 {
		goto b
	}
	ac = ab + 1
	a1 = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	a3 = a1 + a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	if a4 != 0 {
		ac = ac + a2
		a1 = a3
		goto K
	}
b:
	a5 = 16
	A = l0 + a5
	l = l1 + a5
	if (l^A)&3 != 0 {
		goto L
	}
	if l&3 == 0 {
		g = l
		n = A
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	bN = 17
	a7 = l0 + bN
	ad = l1 + bN
	if ad&3 == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	bO = 18
	a9 = l0 + bO
	ae = l1 + bO
	if ae&3 == 0 {
		goto N
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	if ba == 0 {
		goto c
	}
	bP = 19
	bb = l0 + bP
	af = l1 + bP
	if af&3 == 0 {
		goto O
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	if bc == 0 {
		goto c
	}
	bQ = 20
	g = l1 + bQ
	n = l0 + bQ
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = -2139062144
	if (16843008-B|B)&bd != bd {
		ai = g
		D = B
		E = n
		goto k
	}
	be = g
	bf = B
	ag = n
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf
	bg = 4
	bh = ag + bg
	ah = be + bg
	C = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = -2139062144
	if (16843008-C|C)&bi == bi {
		be = ah
		bf = C
		ag = bh
		goto P
	}
	ai = ah
	D = C
	E = bh
k:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(D)
	if D&255 == 0 {
		goto c
	}
	aj = ai + 1
	bj = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(bm)
	if bm != 0 {
		aj = aj + bk
		bj = bl
		goto Q
	}
c:
	bn = 22
	F = l0 + bn
	o = l1 + bn
	if (o^F)&3 != 0 {
		goto R
	}
	if o&3 == 0 {
		h = o
		p = F
		goto h
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bo)
	if bo == 0 {
		goto d
	}
	bR = 23
	bp = l0 + bR
	ak = l1 + bR
	if ak&3 == 0 {
		goto S
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bq)
	if bq == 0 {
		goto d
	}
	bS = 24
	br = l0 + bS
	al = l1 + bS
	if al&3 == 0 {
		goto T
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bs)
	if bs == 0 {
		goto d
	}
	bT = 25
	bt = l0 + bT
	am = l1 + bT
	if am&3 == 0 {
		goto U
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	if bu == 0 {
		goto d
	}
	bU = 26
	h = l1 + bU
	p = l0 + bU
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = -2139062144
	if (16843008-G|G)&bv != bv {
		ap = h
		I = G
		J = p
		goto l
	}
	bw = h
	bx = G
	an = p
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	by = 4
	bz = an + by
	ao = bw + by
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	bA = -2139062144
	if (16843008-H|H)&bA == bA {
		bw = ao
		bx = H
		an = bz
		goto V
	}
	ap = ao
	I = H
	J = bz
l:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
	if I&255 == 0 {
		goto d
	}
	aq = ap + 1
	bB = J
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 1
	bD = bB + bC
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if bE != 0 {
		aq = aq + bC
		bB = bD
		goto W
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(b6)
	m.StepsLeft = b
	return l0
m:
	m.StepsLeft = b - 1
	Fn17080(m, K)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		L = bW
		goto n
	}
X:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn17080(m, L)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto X
	}
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if at != c {
		u = at
		U = as
		goto y
	}
	goto r
s:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = c
	s = bY
	t = d
	goto i
t:
	e = N
	i = av
	goto e
u:
	e = O
	i = ax
	goto e
v:
	e = P
	i = az
	goto e
z:
	V = d
	goto A
B:
	aL = V
	goto C
D:
	aM = d
	goto E
F:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ab = j
	y = b2
	z = v
	goto j
G:
	f = W
	k = aP
	goto f
H:
	f = X
	k = aR
	goto f
I:
	f = Y
	k = aT
	goto f
L:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ai = l
	D = b3
	E = A
	goto k
M:
	g = ad
	n = a7
	goto g
N:
	g = ae
	n = a9
	goto g
O:
	g = af
	n = bb
	goto g
R:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ap = o
	I = b4
	J = F
	goto l
S:
	h = ak
	p = bp
	goto h
T:
	h = al
	p = br
	goto h
U:
	h = am
	p = bt
	goto h
}
func Fn17655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, o, h, i, j, d, e, p, q, r, s, k, t, l, u int32
	var v, f, w, n, x int32
	g = 1114113
	if g <= l1 {
		goto e
	}
	c = l1
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < c {
		goto g
	}
h:
	m.StepsLeft = b
	return 1
e:
	c = g
	goto f
g:
	if l1 <= 24 {
		d = c + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		d = c * 5
		goto b
	}
	h = 1114113
	i = c << 1
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	d = j
b:
	m.StepsLeft = b - 1
	e = Fn17078(m, d<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = w << 2
	if n != 0 {
		goto l
	}
m:
	if l0+52 != f {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto h
i:
	j = h
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17333(m, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(v)
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn17080(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto p
l:
	base.MemoryCopy(m, e, f, n)
	goto m
n:
	m.StepsLeft = b - 1
	Fn17080(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, q, D, l, g, E, F, r, s, t, u, n, G int32
	var H, I, J, v, d, K, h, i, L, w, e, N, f, j, O, o int32
	var p, x, k, y, P int32
	var z int64
	_ = I
	A = m.G0
	c = A - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17|base.B2i32(l1 == l2) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	Fn17175(m, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn17175(m, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 != 0 {
		goto i
	}
	s = r & 30
j:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = z
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	u = c + 12
	if l < t {
		goto k
	}
	n = l >> 5
l:
	m.StepsLeft = b - 1
	G = Fn17718(m, u, n, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = (K - v) >> 1
	if h < -1 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&16 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = i & 2
	if w != 0 {
		goto o
	}
	e = L
p:
	if h == -1 {
		goto q
	}
	if h < e {
		goto r
	}
	x = e
s:
	k = x
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	y = i | -32
v:
	P = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(P)
c:
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = base.I32_extend16_s(q)
	if l&2 != 0 {
		goto w
	}
	g = D
x:
	if g != 0 {
		goto h
	}
	goto g
w:
	g = l1 + 6
	goto x
i:
	s = 2
	goto j
k:
	n = F
	goto l
m:
	m.StepsLeft = b - 1
	I = Fn17734(m, l0, g, g+n<<1, u, l3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
o:
	e = 29
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != 0 {
		goto y
	}
	f = N
z:
	if e <= 0 {
		p = f
		goto d
	}
	j = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		p = j
		goto d
	}
	o = j + 2
	if uint32(o) < uint32(f+e<<1) {
		j = o
		goto A
	}
	p = o
d:
	k = (p - f) >> 1
	goto t
y:
	f = d + 6
	goto z
r:
	x = h
	goto s
u:
	y = i&31 | k<<5
	goto v
}
func Fn17745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, A, n, B, C, o, p, c, d, D, E, e, F, q, G int32
	var r, s, j, t, u, H, k, v, w, I, x, J, y, K, z, L int32
	var f, g, N, l, O, P, Q, h int32
	i = 1
	if l1 == l2 {
		h = i
		goto a
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(b) < uint32(A) {
		h = i
		goto a
	}
	if b&63488 != 55296 {
		goto d
	}
	if b&1024 != 0 {
		goto b
	}
	o = l1 + 2
	if o == l2 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&64512 != 56320 {
		goto b
	}
	c = b<<10 + p - 56613888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D <= c {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if F != 0 {
		goto f
	}
	q = 2040
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(c)>>8)&62+G<<1))))
	s = r & 65535
	j = int32(uint32(c) >> 4)
	t = j & 31
	if 0 <= r {
		goto h
	}
	k = 1
	v = 2
	w = e + s&32767<<(uint(k)%32) + j&24<<(uint(k)%32) + int32(uint32(t)>>(uint(v)%32))&6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = j & 7 << (uint(k) % 32)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = I<<(uint(x+v)%32)&196608 | J
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = K
	g = y + c&15
c:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(N+g<<1))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(l) < uint32(O) {
		h = i
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	h = base.B2i32(uint32(l) < uint32(P)) & base.B2i32(uint32(Q) <= uint32(l))
a:
	return h
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(b)>>5)&2046))))
	f = n
	g = C + b&63
	goto c
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = z
	g = L - 1
	goto c
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d
	g = E - 2
	goto c
f:
	q = 128
	goto g
h:
	u = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = H
	goto i
}
func Fn17751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, f, s, t, u, v, w, g, x, y, d, z, A int32
	var c, B, C, D, E, F, G, H, I, J, l, K, L, N, O, n int32
	var h, i, P, Q, R, j, o, S, T, U, V, W int32
	var k int64
	_, _, _ = K, N, S
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114112 <= uint32(l2) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if q <= l2 {
		goto f
	}
	f = int32(uint32(l2) >> 4)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+52)))
	if s == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 2
	x = *(*int32)(unsafe.Add(a, uint32(w+f<<(uint(g)%32))))
	y = *(*int32)(unsafe.Add(a, uint32(v+x<<(uint(g)%32)+l2&15<<(uint(g)%32))))
	d = y
b:
	if base.B2i32(l1 == 0)|d&4194303 == 0 {
		goto h
	}
	if d&2097152 == 0 {
		goto i
	}
	n = l0 + 8
	h = d & 2097151
	i = 0
	if h < i {
		j = i
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if P <= h {
		j = i
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	j = R
d:
	o = j
j:
	m.StepsLeft = b - 1
	S = Fn17657(m, o, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(e+36)))
	d = p
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(e+44)))
	d = r
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t+f<<2)))
	d = u
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn17636(m, z, l2, l1|d, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	U = Fn17664(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	c = Fn17078(m, 152)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(c))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17636(m, F, l2, G|d&-4194304|2097152, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17338(m, l0+8, c, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < J {
		goto c
	}
	l = d & 2097151
	if l == 0 {
		o = c
		goto j
	}
	m.StepsLeft = b - 1
	K = Fn17657(m, c, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn17657(m, c, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
}
func Fn17848(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, n, o, p, q, r, s, t, u, f int32
	var v, w, x, y, z, A, B, d, C, D, g, E, F, G, H int32
	_ = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn17078(m, 56)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 55130936
	j = 55132256
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 55132344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 55132384
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 55148224
	f = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(f)
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(w)
	x = int32(uint32(f)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < y {
		goto e
	}
	m.StepsLeft = c - 1
	d = Fn17078(m, 44)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = c
	return 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(D)
	g = 55148708
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 55148568
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 55148848
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	m.StepsLeft = c
	return d
}
func Fn17894(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, d int64
	var k, g, l, n, i, b, o, p, f, q, r, s, j int32
	_, _ = l, r
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55169116
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 23198628
	g = 0
	m.StepsLeft = c - 1
	l = Fn17527(m, l0+88, 9076928, g, g, g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = e
	if l1 == i {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
d:
	if f != 0 {
		goto e
	}
b:
	m.StepsLeft = c - 1
	r = Fn17224(m, l0+24)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+324)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = j
		m.StepsLeft = c
		return l0
	}
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	b = Fn17078(m, 824)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = b
	goto d
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35253091565568
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 55125500
	goto g
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q + 1
	goto b
	goto b
}
func Fn17943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, s, j, t, u, v, w, x, y, z, A, B, k, C int32
	var l, D, n, f, E, g, o, p, F, q, G, H, r, I, J, K int32
	var L, N, O, e, P, Q, h int32
	_, _ = A, P
	d = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < s {
		h = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != -1 {
		goto d
	}
e:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if k&1 != 0 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l&1 != 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto g
	}
	f = n >> 5
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_extend16_s(l)
	if g < 0 {
		goto i
	}
	o = g >> 5
j:
	if f != o {
		e = d
		goto b
	}
	p = l0 + 76
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto k
	}
	q = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if H&2 != 0 {
		goto m
	}
	r = G
n:
	m.StepsLeft = b - 1
	I = Fn24540(m, r, q, f<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(I == 0) == 0 {
		e = d
		goto b
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l2, J)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
b:
	m.StepsLeft = b - 1
	P = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != j {
		h = d
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&1 != 0 {
		goto o
	}
	e = d
	goto b
g:
	f = D
	goto h
i:
	o = E
	goto j
k:
	q = i + -58
	goto l
m:
	r = l0 + 82
	goto n
}
func Fn17947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, h, i, q, r, f, e, c, s, j, t, k int32
	var u, v, l, w, x, y, z, A int32
	_, _, _ = n, x, z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55131652
	m.StepsLeft = b - 1
	n = Fn17186(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55171324
	m.StepsLeft = b - 1
	d = Fn17186(m, l0+72, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(g)
	h = 23198628
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = h
	i = l0 + 136
	m.StepsLeft = b - 1
	Fn17175(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if f < 0 {
		goto d
	}
	e = f >> 5
e:
	if e == 0 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f&1 != 0 {
		goto f
	}
	if c&1 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c < 0 {
		goto g
	}
	j = c >> 5
h:
	if e != j {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c&2 != 0 {
		goto i
	}
	k = t
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v&2 != 0 {
		goto k
	}
	l = u
l:
	m.StepsLeft = b - 1
	w = Fn24540(m, l, k, e<<1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	x = Fn17198(m, i, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	z = Fn17198(m, l0+200, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	e = r
	goto e
f:
	if c&1 == 0 {
		goto c
	}
	goto b
g:
	j = s
	goto h
i:
	k = l3 + 6
	goto j
k:
	l = d + 6
	goto l
}
func Fn17987(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, O, r, s, c, t, i, u, e, j, k, b, v, w, x int32
	var P, y, l, d, z, Q, g, A, B, C, D, R, E, F, S, G int32
	var H, n, I, o, h, f, J, K, L, T, N int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= 0 {
		goto f
	}
	c = l0 + 8
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i+t))))
	e = u & 255
	if u < 0 {
		goto g
	}
	f = e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < J {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < K {
		goto j
	}
	L = K + base.B2i32(65535 < f)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
j:
	if 65536 <= f {
		goto l
	}
	N = f
m:
	return N
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O - 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < r {
		goto n
	}
o:
	return (int32(uint32(p)>>10) + 55232) & 65535
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r - 1
	goto o
f:
	return -1
g:
	if e&192 != 128 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j <= 0 {
		goto a
	}
	k = j - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if uint32((b+62)&255) <= 50 {
		goto p
	}
	if base.B2i32(k <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		goto a
	}
	y = e & 63
	l = j - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	if uint32((d+32)&255) <= 20 {
		goto q
	}
	if base.B2i32(l <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto a
	}
	E = j - 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+E))))
	if 4 < uint32((F+16)&255) {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[103]))))
	G = F & 7
	if int32(uint32(S)>>(uint(G)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	H = d<<12&258048 | G<<18
	n = H | (b<<6&4032 | y)
	I = 65534
	if base.B2i32(uint32(n) < 64976)|1|(base.B2i32(n&I != I)|base.B2i32(1114111 < uint32(H)))&base.B2i32(65008 <= uint32(n)) != 0 {
		o = n
		goto c
	}
	h = 1114111
b:
	f = h
	goto h
d:
	h = 65533
	goto b
c:
	h = o
	goto b
r:
	o = 65533
	goto c
a:
	goto r
p:
	if uint32(b) <= 223 {
		goto s
	}
	if uint32(b) <= 239 {
		goto t
	}
	w = b & 7
	x = int32(uint32(e)>>4)&11 + 23198528
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if int32(uint32(P)>>(uint(w)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	h = e&63 | b<<6 - 12288
	goto b
t:
	v = 5
	w = int32(uint32(e)>>(uint(v)%32)) & v
	x = b&15 + 8971421
	goto u
q:
	if uint32(d) <= 239 {
		goto v
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[103]))))
	if int32(uint32(R)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto d
v:
	z = d & 15
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[104]))))
	if int32(uint32(Q)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	g = b<<6&4032 | z<<12 | y
	if base.B2i32(uint32(g) < 64976)|1 != 0 {
		o = g
		goto c
	}
	A = 65535
	B = 65534
	if g&B == B {
		goto w
	}
	C = g
x:
	if uint32(g) < 65008 {
		goto y
	}
	D = C
z:
	h = D
	goto b
w:
	C = A
	goto x
y:
	D = A
	goto z
i:
	L = J - 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T + 4
	N = f&1023 | 56320
	goto m
}
func Fn18170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, d, f, o, h, j, p, q, r, k, s, l, t, u, v int32
	var w, x, y, z, c, A, B, i, C, D, E, F, G, g int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+324))
	if o == 2 {
		goto c
	}
	h = f + 324
	j = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if p == j {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 1 {
		l = j
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b - 1
	c = Fn17078(m, 88)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if c == 0 {
		g = e
		goto a
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 55173336
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23198628
	m.StepsLeft = b - 1
	Fn18117(m, c, l1, d+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D <= 0 {
		goto i
	}
	m.StepsLeft = b - 1
	E = Fn18113(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17093(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = e
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)+328))
	if 0 < y {
		g = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < z {
		g = e
		goto a
	}
	goto e
j:
	if l == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	u = Fn18118(m, t, d+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x <= 0 {
		goto e
	}
	g = e
	goto a
f:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(q)
	goto g
d:
	goto j
h:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	l = k
	goto d
b:
	m.StepsLeft = b
	return 0
i:
	g = c
	goto a
}
func Fn18189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, f, o, p, q, r, s, d, t, g, u, v int32
	var w, h, x, i, y, z, j int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if l3 < e {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn17167(m, l, n, c+12, l2, l3, -1, l4)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(f == -124)|base.B2i32(f == 15) == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn5035(m, s+1, 2, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17167(m, d, u+1, g, l2, l3, -1, l4)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(d+h<<1))) = uint16(x)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto f
	}
	j = h
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto a
d:
	if f != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(o+p<<1))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto a
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = z
	goto g
}
func Fn18253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, h, q, r, s, f, i, t, d, u int32
	var v, j, w, x, y, e, z, A, B int32
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	q = Fn729(m, n, h, 8627340, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	i = f - 16
	m.StepsLeft = b - 1
	Fn18195(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if d != 0 {
		goto g
	}
c:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(f-12)))
	*(*int32)(unsafe.Add(a, _consts[107])) = u
	m.StepsLeft = b - 1
	Fn18203(m, i, 8754946)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4523(m, j, 8754946, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+92))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, d, 5, x, e+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18305(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var U, b, k, V, n, o, W, p, z, c, A, B, C, f, D, X int32
	var i, h, Y, E, F, Z, q, r, aa, s, G, d, H, I, J, g int32
	var K, e, t, ab, u, L, v, l, ac, N, ad, O, P, Q, w, ae int32
	var R, x, S, af, T, y int32
	if l1&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = U
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if b != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if E < 0 {
		goto h
	}
	F = E >> 5
i:
	if F <= i {
		e = -1
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if q < 0 {
		goto j
	}
	r = q >> 5
k:
	if uint32(r) <= uint32(i) {
		g = 65535
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&2 != 0 {
		goto l
	}
	s = aa
m:
	G = s + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if d&63488 != 55296 {
		g = d
		goto a
	}
	if d&1024 == 0 {
		goto n
	}
	if i <= 0 {
		g = d
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	if J&64512 != 55296 {
		g = d
		goto a
	}
	g = d + J<<10 - 56613888
a:
	K = g
o:
	e = K
e:
	t = 0
	if e < t {
		u = t
		goto f
	}
	if uint32(e) <= 255 {
		goto p
	}
	if 27 < uint32(e-8206) {
		u = t
		goto f
	}
	u = base.B2i32(uint32(e-8232) < 4294967272)
f:
	L = u
q:
	if L == 0 {
		goto d
	}
	if uint32(e) < 65536 {
		goto r
	}
	v = 2
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = ae + v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	x = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	if T < x {
		goto u
	}
	y = T >> 5
v:
	if R <= y {
		b = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = y
	b = x
	goto c
d:
	m.StepsLeft = j
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto w
	}
	o = n >> 5
x:
	if uint32(o) <= uint32(k) {
		f = 65535
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto y
	}
	p = W
z:
	z = p + k<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if c&63488 != 55296 {
		f = c
		goto b
	}
	if c&1024 == 0 {
		goto A
	}
	if k <= 0 {
		f = c
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if C&64512 != 55296 {
		f = c
		goto b
	}
	f = c + C<<10 - 56613888
b:
	D = f
B:
	e = D
	goto e
w:
	o = V
	goto x
y:
	p = b + 6
	goto z
A:
	A = k + 1
	if A == o {
		f = c
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p+A<<1))))
	if B&64512 != 56320 {
		f = c
		goto b
	}
	D = c<<10 + B - 56613888
	goto B
h:
	F = Y
	goto i
j:
	r = Z
	goto k
l:
	s = h + 6
	goto m
n:
	H = i + 1
	if H == r {
		g = d
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s+H<<1))))
	if I&64512 != 56320 {
		g = d
		goto a
	}
	K = d<<10 + I - 56613888
	goto o
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))))
	L = int32(uint32(ab)>>2) & 1
	goto q
r:
	v = 1
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = ac + v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if O < 0 {
		goto C
	}
	P = O >> 5
D:
	if N != P {
		b = l
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	b = Q
	goto c
C:
	P = ad
	goto D
u:
	y = af
	goto v
}
func Fn18321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, p, A, i, d, q, r, j, s, t, u, e, f, B, v int32
	var w, k, l, g, x, n, y, C, o, h int32
	z = m.G0
	c = z - 16
	m.G0 = c
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if p&1 != 0 {
		h = 255
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.I32_extend16_s(p)
	if i < 0 {
		goto c
	}
	d = i >> 5
d:
	if l1 < d {
		goto e
	}
	q = d
f:
	r = 0
	if r <= l1 {
		goto g
	}
	j = r
h:
	s = d - j
	if l2 < s {
		goto i
	}
	t = s
j:
	u = 0
	if u <= l2 {
		goto k
	}
	e = u
l:
	if l3 != 0 {
		goto m
	}
	f = 0
n:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if i&2 != 0 {
		goto o
	}
	v = B
p:
	w = j<<1 + v
	if l3 != 0 {
		goto q
	}
	k = 0
r:
	l = l3 + k<<1
	if w != l {
		goto s
	}
	if f < 0 {
		goto t
	}
	o = f
u:
	if e == o {
		goto b
	}
	h = int32(uint32(e-o)>>24) | 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return base.I32_extend8_s(h)
c:
	d = A
	goto d
e:
	q = l1
	goto f
g:
	j = q
	goto h
i:
	t = l2
	goto j
k:
	e = t
	goto l
m:
	f = l5
	goto n
b:
	h = 0
	goto a
o:
	v = l0 + 6
	goto p
q:
	k = l4
	goto r
s:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	x = Fn18296(m, w, e, l, f, 65536, g, g, c+12)
	b = m.M
	a = m.StepsLeft
	if x == g {
		goto b
	}
	h = int32(uint32(x)>>24) | 1
	goto a
t:
	n = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = n + 2
	C = int32(*(*uint16)(unsafe.Add(b, uint32(l+k<<1+n))))
	if C != 0 {
		n = y
		goto v
	}
	o = (y - 2) >> 1
	goto u
}
func Fn18558(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, o, d, i, j, c, p, q, r, s, f, t, u int32
	var v, g, w, x, h, y, z, A int32
	_ = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch k - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if i != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn17093(m, d-8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	j = 96
	c = i*j + d - j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55390980
	m.StepsLeft = b - 1
	Fn18558(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn17192(m, c+28)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != d {
		c = c - 96
		goto l
	}
	goto k
g:
	m.StepsLeft = b - 1
	Fn17560(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, g, i, d, j, k int32
	var e int64
	var f float64
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn17083(m, d, 23198404, 55390940, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	if j != 0 {
		c = d + 8
		goto c
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
h:
	goto b
d:
	switch g - 1 {
	case 0:
	case 1:
		goto i
	default:
		goto g
	case 4:
		goto j
	}
	f = *(*float64)(unsafe.Add(b, uint32(c)+8))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto k
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto l
	}
	m.StepsLeft = a
	return base.I32_trunc_sat_f64_s(f)
j:
	e = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if 2147483648 <= e {
		goto m
	}
	if e <= -2147483649 {
		goto n
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(e)
i:
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return i
m:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	m.StepsLeft = a
	return 2147483647
n:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	m.StepsLeft = a
	return -2147483648
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	m.StepsLeft = a
	return 2147483647
l:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	m.StepsLeft = a
	return -2147483648
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	goto h
f:
	m.StepsLeft = a
	return 0
}
func Fn18596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, F, c, G, H, d, I, v, J, K, f, e, w, L, x, g int32
	var N, o, p, O, q, y, P, Q, r, z, R, S, s, A, T, U int32
	var h, i, j, B, k, V, C, l, W, D, t, E, n, X, Y int32
	var Z int64
	u = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	G = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55393344
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if I == 0 {
		goto a
	}
	v = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if J == 0 {
		p = v
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if K == 0 {
		p = v
		goto b
	}
	f = d
	e = 3
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	x = e - 1
	g = L
g:
	if uint32(g) <= 127 {
		goto h
	}
i:
	o = 0
c:
	if o != 0 {
		goto j
	}
	p = 26
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
k:
	h = c + 28
	i = l0 + 12
	j = h
	B = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto m
	}
n:
	C = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto p
	}
q:
	D = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(D)
	t = 2
	E = B - t
	if t < E {
		i = i + 4
		j = j + t
		B = E
		goto l
	}
	n = c + 20
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if h == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = X
t:
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	Fn18595(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto u
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return l0
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32((q-97)&65535) < 26 {
		goto v
	}
	y = q
w:
	P = y & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if uint32((r-97)&65535) < 26 {
		goto x
	}
	z = r
y:
	R = z & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if uint32((s-97)&65535) < 26 {
		goto z
	}
	A = s
A:
	T = A & 65535
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(U)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(T)
	goto k
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if w != 0 {
		x = e
		g = w
		goto g
	}
	o = 1
	goto c
f:
	o = 1
	goto c
h:
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(N)>>(uint(g)%32))&1 != 0 {
		f = f + 2
		e = x
		goto d
	}
	goto i
v:
	y = q - 32
	goto w
x:
	z = r - 32
	goto y
z:
	A = s - 32
	goto A
m:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(V)>>(uint(k)%32))&1 != 0 {
		C = k
		goto o
	}
	goto n
p:
	W = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(W)>>(uint(l)%32))&1 != 0 {
		D = l
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto t
u:
	m.StepsLeft = b
	return 0
}
func Fn18634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, p, q, h, d, i, f, j, r, g, s, e, a, k, t, l int32
	var n, c int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q != 0 {
		goto b
	}
	h = l0 + 4
c:
	d = o<<1 + h
	i = 1
	f = l1 - i
	j = int32(*(*uint16)(unsafe.Add(b, uint32(d+f<<(uint(i)%32)))))
	if base.B2i32(j&-1024 != 56320)|base.B2i32(l1 < 2) != 0 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d+l1<<1-4))))
	if r&64512 == 55296 {
		goto e
	}
	g = f
f:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(d+g<<1))))
	e = g
	a = s
g:
	if a&63488 != 55296 {
		c = a
		goto a
	}
	if a&1024 == 0 {
		goto h
	}
	if e <= 0 {
		c = a
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(d+e<<1-2))))
	if n&64512 != 55296 {
		c = a
		goto a
	}
	c = a + n<<10 - 56613888
a:
	return c
b:
	h = p
	goto c
d:
	e = f
	a = j
	goto g
e:
	g = l1 - 2
	goto f
h:
	k = e + 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if k == t {
		c = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(d+k<<1))))
	if l&64512 != 56320 {
		c = a
		goto a
	}
	return a<<10 + l - 56613888
}
func Fn18744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, e, q, r, f, s, t, u, g, v, h, w, x, i int32
	var y, j, z, k, A, B, l, C, n, c int32
	_, _, _ = o, q, s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395144
	d = 4
	m.StepsLeft = b - 1
	o = Fn17186(m, l0+d, l1+d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	e = 76
	m.StepsLeft = b - 1
	q = Fn17186(m, l0+e, l1+e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 140
	m.StepsLeft = b - 1
	s = Fn17186(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+204)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(u)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = g
	if 0 < g {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn17078(m, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	m.StepsLeft = b - 1
	i = Fn18766(m, h, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 0 < j {
		c = j
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn17078(m, 212)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	l = Fn18744(m, k, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)+208))
	if n <= 0 {
		goto b
	}
	c = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	c = 7
	goto d
}
func Fn18856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, s, d, i, j, A, B, C, D, c, t, k, l, E, F, G int32
	var H, e, f, u, n, g, v, o, I, J, K, L, p, q, N, O int32
	var P, Q, r, w, x, h, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto d
	}
	y = l1
e:
	m.StepsLeft = b
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	s = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = d - 1
	j = *(*int32)(unsafe.Add(a, uint32(s+i<<2)))
	if j != 0 {
		goto f
	}
	c = l1
g:
	if d < 2 {
		h = c
		goto b
	}
	if i&1 == 0 {
		e = c
		f = i
		goto c
	}
	t = 2
	k = d - t
	l = *(*int32)(unsafe.Add(a, uint32(s+k<<(uint(t)%32))))
	if l == 0 {
		e = c
		f = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l, c-1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	f = k
c:
	if d == 2 {
		h = e
		goto b
	}
	u = 2
	n = e
	g = f<<(uint(u)%32) + l0 + 12
	v = f + u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != 0 {
		goto i
	}
	p = n
j:
	q = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if q != 0 {
		goto k
	}
	r = p
l:
	w = 2
	x = v - w
	if w < x {
		n = r
		g = g - 8
		v = x
		goto h
	}
	h = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	y = h
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		c = C
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, o, n-1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, p-1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
	goto l
}
func Fn18876(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, j, s, g, t, d, h, k, c, e, u, v, w int32
	var l, f, x, y, n, o, z, A, B, C, D, E, F, G, H int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, i, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = g + t
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h < d {
		goto c
	}
	n = h
	o = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, o+(n-d), s, g)
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, B+D-1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	k = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = k << 1
	if c <= d {
		k = c
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn17078(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn17080(m, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	n = c
	o = e
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn17080(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, e+(c-f), l+(x-f), f)
	goto h
}
func Fn18964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, f, u, g, i, c, h, d, j, k, v, l, n, w, x, o int32
	var y, p, q, z, A, r, s, B, C, e int32
	_, _, _ = w, z, B
	t = m.G0
	f = t - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, uint32(l6)))
	if base.B2i32(l1 < 2)|base.B2i32(0 < u) != 0 {
		goto c
	}
	g = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 1
	c = g + i
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0+g<<(uint(i)%32)))))
	if uint32(h) <= 255 {
		goto f
	}
	r = l0 + c<<1
	s = h - 256
	m.StepsLeft = a - 1
	B = Fn17173(m, l3, r, 0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = r
	e = s + c
b:
	if e < l1 {
		g = e
		goto e
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 1
	goto c
d:
	goto g
f:
	d = *(*int32)(unsafe.Add(b, uint32(l2+h<<2)))
	if d == 0 {
		goto d
	}
	if l3 == d {
		goto h
	}
	o = 0
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	p = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if p < o {
		goto i
	}
	q = p >> 5
j:
	m.StepsLeft = a - 1
	z = Fn17230(m, l3, d, o, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = c
	goto b
h:
	if l5 != 0 {
		goto d
	}
	j = 2
	if c == j {
		e = j
		goto b
	}
	k = 0
	v = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	l = int32(*(*int16)(unsafe.Add(b, uint32(l4)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	m.StepsLeft = a - 1
	w = Fn17230(m, l3, l4, k, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = c
	goto b
k:
	n = v
	goto l
a:
	m.StepsLeft = a
	return
i:
	q = y
	goto j
}
func Fn19309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, o, d, f, p, j, q, k, r, s, t, u, v, w int32
	var l, x, e, g, y, z, A, n int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(l1 == h)|base.B2i32(h < i) != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto f
	}
	if c&3 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e != 0 {
		goto k
	}
	n = -1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < x {
		goto b
	}
	e = l
	goto c
e:
	if l1 == 0 {
		goto b
	}
	goto h
d:
	if i <= 0 {
		e = l1
		goto c
	}
	goto e
m:
	d = o + 12
	f = 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+1 < c {
		goto o
	}
	j = 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if q < j {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
g:
	if c < 3 {
		e = l1
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	j = p
	goto p
q:
	k = f + 4
	if c <= k {
		goto d
	}
	d = d + 16
	f = k
	goto n
a:
	m.StepsLeft = b
	return
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	n = 0
	goto l
}
func Fn19400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q int64
	var c, r, s, d, t, u, v, e, w, x, f, y, z, g, A, B int32
	var h, C, D, i, E, F, j, G, H, k, I, J, l, K, L, n int32
	var N, O, o, P, Q, p, R int32
	_, _, _, _, _, _, _, _, _, _, _, _ = r, t, w, y, A, C, E, G, I, K, N, P
	q = *(*int64)(unsafe.Add(b, uint32(l1)+4))
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = q
	c = 12
	m.StepsLeft = a - 1
	r = Fn17200(m, l0+c, l1+c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 76
	m.StepsLeft = a - 1
	t = Fn17200(m, l0+d, l1+d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(b, uint32(l0)+140)) = uint8(v)
	e = 144
	m.StepsLeft = a - 1
	w = Fn17200(m, l0+e, l1+e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 208
	m.StepsLeft = a - 1
	y = Fn17200(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 272
	m.StepsLeft = a - 1
	A = Fn17200(m, l0+g, l1+g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 336
	m.StepsLeft = a - 1
	C = Fn17200(m, l0+h, l1+h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 400
	m.StepsLeft = a - 1
	E = Fn17200(m, l0+i, l1+i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 464
	m.StepsLeft = a - 1
	G = Fn17200(m, l0+j, l1+j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 528
	m.StepsLeft = a - 1
	I = Fn17200(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 592
	m.StepsLeft = a - 1
	K = Fn17200(m, l0+l, l1+l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 656
	m.StepsLeft = a - 1
	N = Fn17200(m, l0+n, l1+n)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 720
	m.StepsLeft = a - 1
	P = Fn17200(m, l0+o, l1+o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 784
	m.StepsLeft = a - 1
	Fn17138(m, l0+p, l1+p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn19402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n int64
	var e, o, p, f, q, r, g, s, t, u, v, h, w, x, y, z int32
	var c, i, j, d, A, B, C, D int32
	_, _ = o, q
	k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	e = 12
	m.StepsLeft = b - 1
	o = Fn17200(m, l0+e, l1+e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 76
	m.StepsLeft = b - 1
	q = Fn17200(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if g != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if h != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = 0
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn17664(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn17664(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	i = c - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	Fn17093(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	d = j<<6 + c + -64
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	A = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != A {
		d = d + -64
		goto j
	}
	goto b
	goto b
}
func Fn19615(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, l, f, d, n, e, o, g, p, h, q, i, r, j, s, k int32
	var t, b int32
	a = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = int32(*(*int16)(unsafe.Add(c, uint32(l0)+12)))
	if f < a {
		d = l
	} else {
		d = f >> 5
	}
	if uint32(d) <= uint32(l1) {
		b = a
	} else {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+24))
		if f&2 != 0 {
			e = l0 + 14
		} else {
			e = n
		}
		o = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if o&65503 != 83 {
			b = a
		} else {
			g = l1 + 1
			if uint32(d) <= uint32(g) {
				b = a
			} else {
				p = int32(*(*uint16)(unsafe.Add(c, uint32(e+g<<1))))
				if p&65503 != 69 {
					b = a
				} else {
					h = l1 + 2
					if uint32(d) <= uint32(h) {
						b = a
					} else {
						q = int32(*(*uint16)(unsafe.Add(c, uint32(e+h<<1))))
						if q&65503 != 76 {
							b = a
						} else {
							i = l1 + 3
							if uint32(d) <= uint32(i) {
								b = a
							} else {
								r = int32(*(*uint16)(unsafe.Add(c, uint32(e+i<<1))))
								if r&65503 != 69 {
									b = a
								} else {
									j = l1 + 4
									if uint32(d) <= uint32(j) {
										b = a
									} else {
										s = int32(*(*uint16)(unsafe.Add(c, uint32(e+j<<1))))
										if s&65503 != 67 {
											b = a
										} else {
											k = l1 + 5
											if uint32(d) <= uint32(k) {
												b = a
											} else {
												t = int32(*(*uint16)(unsafe.Add(c, uint32(e+k<<1))))
												b = base.B2i32(t&65503 == 84)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn19652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, g, s, h, t, i, u, v, e, j, k, l, n, w, x int32
	var y, c, z, A, f, o, B, p, C, q, D, E, F int32
	_ = E
	r = m.G0
	d = r + -64
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == s {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = v
c:
	if e != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l
	n = l0 + l1<<2 + 80
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return
b:
	h = g + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	i = Fn17079(m, t, h<<2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i
		e = i
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e+j<<2))) = l2
	l = j + 1
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(x)+576))
	m.StepsLeft = b - 1
	c = Fn17186(m, d, y+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if f < 0 {
		goto i
	}
	o = f >> 5
j:
	if o != 0 {
		goto k
	}
	q = 65535
l:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	m.StepsLeft = b - 1
	E = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if D != q&65535 {
		goto h
	}
	goto g
i:
	o = A
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f&2 != 0 {
		goto m
	}
	p = B
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = C
	goto l
m:
	p = c + 6
	goto n
}
func Fn19700(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, s, d, g, c, h, t, u, v, w, x int32
	var y, z, A, B, i, C, D, E, F, G, e, j, k int32
	var H, l int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == n {
		goto b
	}
	d = f
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if c&64512 != 55296 {
		goto d
	}
	h = d + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int64, int32) int32)(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int64, int32) int32)(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G - 1
	if E == 0 {
		k = -1
		goto h
	}
	e = i
i:
	if e&64512 == 56320 {
		goto j
	}
	j = c
k:
	k = j
h:
	m.StepsLeft = b
	return k
b:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int64, int32) int32)(m, l0, H, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = s
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return c
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+h<<1))))
	e = u
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z+A<<1))))
	i = B
	goto g
j:
	j = c<<10 + e - 56613888
	goto k
}
func Fn20005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var D, s, t, f, k, u, b, d, v, g, l, w, x, n, o, y int32
	var z, A, p, q, B, C, h, e, E, i, r, j int32
	_ = E
	D = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	s = 1
	t = D - s
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	k = *(*int32)(unsafe.Add(c, uint32(f)+8))
	if t <= k+s {
		j = k
		goto a
	}
	u = 4
	b = k
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 2
	g = base.I32_div_s(b+d, v)
	l = g << (uint(v) % 32)
	w = *(*int32)(unsafe.Add(c, uint32(f+l)))
	if w&128 == 0 {
		h = g
		e = w
		goto b
	}
	x = g + 1
	if x == d {
		goto c
	}
	n = l + (f + u)
	o = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(c, uint32(n)))
	if y&128 != 0 {
		goto f
	}
	h = o
	e = y
b:
	E = base.B2i32(uint32(l1) < uint32(e&-256))
	if uint32(l1) < uint32(e&-256) {
		goto g
	}
	i = h
h:
	if uint32(l1) < uint32(e&-256) {
		goto i
	}
	r = d
j:
	if i+1 < r {
		b = i
		d = r
		goto d
	}
	j = i
a:
	m.StepsLeft = a
	return j
c:
	A = g - 1
	if A == b {
		j = b
		goto a
	}
	p = l + (f - u)
	q = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(c, uint32(p)))
	if B&128 == 0 {
		h = q
		e = B
		goto b
	}
	C = q - 1
	if C != b {
		p = p - 4
		q = C
		goto k
	}
	j = b
	goto a
f:
	z = o + 1
	if z != d {
		n = n + 4
		o = z
		goto e
	}
	goto c
g:
	i = b
	goto h
i:
	r = h
	goto j
}
func Fn20092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, h, w, x, y, z, A, i, B, j, C, D int32
	var E, F, G, H, I, f, n, J, g, d, K, o, e, L, k, N int32
	var l, O, p, q, P, Q, R, r int32
	_, _, _, _ = z, F, H, Q
	s = m.G0
	c = s - 144
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t <= 0 {
		goto d
	}
	r = -1
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return r
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 23198628
	if l1|l2 != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn17083(m, l0, 55424904, 55424524, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn17083(m, l0, 55424904, 55434912, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+148))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, j, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn17200(m, c+80, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn17192(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	f = c + 80
	n = c + 12
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	d = g >> 5
j:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K <= 0 {
		goto k
	}
	p = d
l:
	q = p
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	m.StepsLeft = b - 1
	Q = Fn17192(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = q
	goto e
f:
	m.StepsLeft = b - 1
	Fn17225(m, c+80, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, h, c+80)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	d = J
	goto j
k:
	o = 0
	if g&1|base.B2i32(l2 < o) == o {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	q = d
	goto m
p:
	if base.B2i32(l2 < d)|base.B2i32(d <= 0) != 0 {
		l = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto q
	}
	k = L
r:
	if k == e {
		l = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn17129(m, e, k, d)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	l = N
c:
	m.StepsLeft = b - 1
	O = Fn17133(m, l, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	p = O
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e|base.B2i32(l2 == 0) != 0 {
		goto p
	}
	goto o
q:
	k = c + 86
	goto r
}
func Fn20280(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, i, b, j, k, l, n, o, p, q, r, f, s, t, u, v int32
	var g, d, w int32
	var x, h int64
	var y float64
	m.StepsLeft = c - 1
	e = Fn17078(m, 160)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn20248(m, e, l0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 55442744
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l0)+70))
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(d)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(d)
	y = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = y
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = c - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto g
}
func Fn20430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	c := m.M
	var l, n float64
	var o, j, e, p, k, f, g, u, b, v, d, q, h, r, s, i int32
	var t, a int32
	l = *(*float64)(unsafe.Add(c, uint32(l0)))
	if l1 != 0 {
		o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		j = *(*int32)(unsafe.Add(c, uint32(o)+72))
		e = 0
		p = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(c, uint32(p)+72))
		f = base.B2i32(j == e) & base.B2i32(k != e)
		g = base.B2i32(k == e) & base.B2i32(j != e)
		u = *(*int32)(unsafe.Add(c, uint32(p)+68))
		b = k + u
		v = *(*int32)(unsafe.Add(c, uint32(o)+68))
		d = v + j
		if d <= b {
			q = 3
			h = l2 & q
			if base.B2i32(h == 1)&g|base.B2i32(h == q)&f != 0 {
				a = d
			} else {
				if f&base.B2i32(h == 1) != 0 {
					a = b
				} else {
					if g&base.B2i32(h == 3) != 0 {
						a = b
					} else {
						r = 12
						if l2&r == r {
							s = d
						} else {
							s = b
						}
						a = s
					}
				}
			}
		} else {
			i = l3 & 3
			if g&base.B2i32(i == 1) != 0 {
				a = b
			} else {
				if f&base.B2i32(i == 3) != 0 {
					a = b
				} else {
					if base.B2i32(i == 1)&f|base.B2i32(i == 3)&g != 0 {
						a = d
					} else {
						if l3&12 == 4 {
							t = d
						} else {
							t = b
						}
						a = t
					}
				}
			}
		}
		n = base.F64_add(l, base.F64_convert_i32_s(a))
	} else {
		n = l
	}
	return n
}
func Fn20445(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, c, g, x, f, y, h, k, l, z, n, o, p, d, A int32
	var B, i, C, D, q, E, F, G, H, I, J, r, K, L, N, j int32
	var s, O, t, u, v, P, Q int32
	var R int64
	_, _ = K, P
	e = 0
	w = m.G0
	c = w - 96
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23198628
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != 0 {
		goto b
	}
	o = e
	p = e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	R = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	d = c + 24
	m.StepsLeft = b - 1
	Fn17231(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 38
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(B)
	i = c + 88
	m.StepsLeft = b - 1
	C = Fn17173(m, d, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	E = Fn17173(m, C, q, 0, -1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(G)
	m.StepsLeft = b - 1
	H = Fn17173(m, E, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 0 {
		goto d
	}
	r = 83
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(r)
	m.StepsLeft = b - 1
	K = Fn17173(m, H, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if j&2 != 0 {
		goto f
	}
	s = N
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < 0 {
		goto h
	}
	t = j >> 5
i:
	m.StepsLeft = b - 1
	u = Fn17135(m, s, t)
	a = m.M
	b = m.StepsLeft
	if uint32(u) <= 1 {
		goto j
	}
	v = u
k:
	m.StepsLeft = b - 1
	P = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = b
	return v
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		goto l
	}
	n = e
m:
	o = f
	p = n
	goto c
l:
	h = f + 2
	k = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if z != 0 {
		h = h + 2
		k = l
		goto n
	}
	n = l
	goto m
a:
	m.StepsLeft = b
	return 0
d:
	r = 76
	goto e
f:
	s = c + 30
	goto g
h:
	t = O
	goto i
j:
	v = 1
	goto k
}
func Fn20683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, d, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, e float64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+228))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, c, l0, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < j {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, _consts[109]))
	e = base.F64_add(base.F64_mul(z, base.F64_add(base.F64_convert_i32_s(l3), float64(-0.5))), base.F64_convert_i32_s(l1))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	l = Fn20672(m, k, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(e)), 1, l4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < o {
		goto a
	}
	d = l + l2 + 2440587
	if 30 <= l2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn20786(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	goto a
d:
	m.StepsLeft = a - 1
	Fn20786(m, l0, 20, d-1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn20785(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+88))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < l2 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < w {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20786(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, o, p, q, r, s, t, u, v, e, w, x, y, z int32
	var A, h, B, C, D, E, f, F, G, H, I, J, i, j, k, g int32
	var K, L, l float64
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		g = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s == 0 {
		goto e
	}
	h = d
f:
	K = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B == 0 {
		goto g
	}
	i = h
h:
	L = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	j = i
	l = L
i:
	if base.F64_eq(K, l) != 0 {
		k = j
		goto c
	}
	g = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
c:
	g = base.B2i32(k <= 0)
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+124))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < e {
		k = e
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if w == 0 {
		goto j
	}
k:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(y)
l:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(z)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(A)
	h = e
	goto f
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if x != 0 {
		goto l
	}
	goto k
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+124))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < f {
		j = f
		l = float64(0)
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if F == 0 {
		goto m
	}
d:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(H)
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(I)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(J)
	i = f
	goto h
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if G != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn20833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, g, e, w, x, d, y, h, z, f, j, k, l, A int32
	var n, o, B, C, D, E, F, G, p, H, q, I, r, s, J, K int32
	var L, N, O, i, P, Q, R, S, T, U, t int32
	_, _, _, _, _, _ = B, D, J, L, Q, T
	u = m.G0
	c = u - 144
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= 0 {
		goto c
	}
d:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	g = -72
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 80
	w = 64
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	x = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 55460726
	d = c + 16
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn17119(m, h)
	a = m.M
	b = m.StepsLeft
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	k = j | -32
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
i:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if n < l {
		goto j
	}
	o = n >> 5
k:
	m.StepsLeft = b - 1
	B = Fn17230(m, e, d, l, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	m.StepsLeft = b - 1
	p = Fn17184(m, d, G, -1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	m.StepsLeft = b - 1
	J = Fn17230(m, e, p, q, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn17192(m, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	i = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
b:
	m.StepsLeft = b - 1
	Fn17310(m, O, i, l0, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = g + 4
	if t != 0 {
		g = t
		goto e
	}
	goto d
f:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	goto i
g:
	k = j&31 | f<<5
	goto h
j:
	o = A
	goto k
a:
	m.StepsLeft = b
	return
l:
	s = I
	goto m
n:
	m.StepsLeft = b - 1
	Q = Fn17186(m, i, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20867(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, e, k, y, z, A, d, c, B, C, D, o, f, E, F int32
	var G, H, I, J, K, L, N, p, g, O, P, Q, R, S, T, U int32
	var V, W, X, Y int32
	var q, Z, aa, r, ab, ac, ad, s, ae int64
	var i, t, u, l, j, v, w, n, af float64
	_, _, _, _ = E, J, O, X
	h = 0
	x = m.G0
	e = x - 864
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+860)) = h
	m.StepsLeft = b - 1
	k = Fn17527(m, e+4, 8397286, h, h, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn20511(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e + 860
	m.StepsLeft = b - 1
	c = Fn20767(m, e+208, z, k, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 1582
	q = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 55460912
	D = m.G0
	o = 16
	f = D - o
	m.G0 = f
	m.StepsLeft = b - 1
	E = Fn24350(m, f)
	a = m.M
	b = m.StepsLeft
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	r = 1000
	ab = base.I64_div_s(aa, r)
	i = base.F64_convert_i64_s(Z*r + ab)
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	J = Fn17523(m, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+860))
	if L <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	X = Fn20769(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = e + 864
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
	t = float64(1.838821689216e+17)
	if base.F64_gt(i, t) != 0 {
		goto k
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(i, u) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	I = Fn17154(m, i)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if G != 0 {
		l = t
		goto d
	}
	goto c
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if H != 0 {
		l = u
		goto d
	}
	goto c
i:
	N = m.G0
	p = 16
	g = N - p
	m.G0 = g
	m.StepsLeft = b - 1
	O = Fn24350(m, g)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	s = 1000
	ae = base.I64_div_s(ad, s)
	j = base.F64_convert_i64_s(ac*s + ae)
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn20798(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn20780(m, c, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[111])) = af
	m.StepsLeft = b - 1
	V = Fn20784(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = V
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
m:
	v = float64(1.838821689216e+17)
	if base.F64_gt(j, v) != 0 {
		goto n
	}
	w = float64(-1.84303902528e+17)
	if base.F64_lt(j, w) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn17154(m, j)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if Q != 0 {
		n = v
		goto e
	}
	goto b
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if R != 0 {
		n = w
		goto e
	}
	goto b
	goto b
}
func Fn20875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, k, l, g, n, o, p, q, r, s, d, t, h int32
	var u, v, w, x, y, z, A, B, e int32
	_, _ = q, v
	f = 0
	i = m.G0
	c = i - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	j = Fn17913(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		e = f
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 55462944
	m.StepsLeft = b - 1
	n = Fn17528(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17931(m, j, c+8, 0, c+4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 55462944
	m.StepsLeft = b - 1
	q = Fn17523(m, n)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn17078(m, 968)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17591(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55461688
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 23198628
	m.StepsLeft = b - 1
	v = Fn17525(m, d+308)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = 23198628
	m.StepsLeft = b - 1
	Fn20876(m, d, h+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17591(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn20881(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, r, c, s, t, u, v, w, x, y, z, A, g, d, h int32
	var i, B, e, j, C, D, E, f, k, F, G, H, l, I, n, J int32
	var o, K int32
	_, _, _, _ = q, v, x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55462628
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = 13138
	m.StepsLeft = a - 1
	q = Fn17192(m, l0+376)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	v = Fn17192(m, l0+308)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17192(m, l0+244)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17332(m, l0+220)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if 0 < g {
		goto e
	}
f:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+184)))
	if F != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if l != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o != 0 {
		goto m
	}
b:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	d = 0
	h = g
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	e = *(*int32)(unsafe.Add(b, uint32(B+d)))
	if e != 0 {
		goto o
	}
	f = h
p:
	k = i + 1
	if k < f {
		d = d + 4
		h = f
		i = k
		goto n
	}
	goto f
o:
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn17093(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	f = E
	goto p
q:
	m.StepsLeft = a - 1
	Fn17303(m, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto r
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	m.StepsLeft = a - 1
	Fn17080(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn17303(m, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn17303(m, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	Fn17303(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21128(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, H, s, I, t, J, u, d, c, K, j, e, L, v, w, k int32
	var l, x, y, N, O, z, f, A, g, B, P, h, C, Q, D, R int32
	var E, S, T, U, n, o, p, q, r, V, W, F, G, X, Y int32
	i = 0
	m.StepsLeft = a - 1
	Fn18195(m, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 1
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I != s {
		goto f
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		h = j
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if e == c {
		h = j
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if L&1 != 0 {
		goto g
	}
	z = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(f == c)
	if f == c {
		g = A
		goto b
	}
	if f != 0 {
		z = f
		goto h
	}
	g = A
b:
	B = g
i:
	if B == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	h = P
e:
	C = h - 24
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if Q != 0 {
		goto j
	}
	D = 0
	m.StepsLeft = a - 1
	Fn4523(m, D, 8763383, D)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
j:
	W = *(*int32)(unsafe.Add(b, uint32(h-20)))
	F = 0
	m.StepsLeft = a - 1
	G = Fn21223(m, W, C, F, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn21152(m, G, l1, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, o, q, n, r, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	t = 1
	m.StepsLeft = a - 1
	Fn690(m, t, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	n = u
	o = s
	p = i
	q = i
	r = u
	goto c
d:
	E = 1
	S = *(*int32)(unsafe.Add(b, _consts[10]))
	if S == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(b, _consts[10]))
	U = *(*int32)(unsafe.Add(b, uint32(T)+4))
	n = U + 16
	o = 3
	p = d
	q = E
	r = 0
	goto c
g:
	v = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	k = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w - 1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		g = y
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+288))
	O = *(*int32)(unsafe.Add(b, uint32(N+k)))
	if O != c {
		w = l
		k = k + 4
		goto n
	}
	g = y
	goto b
m:
	B = 0
	goto i
l:
	n = 0
	o = 9
	p = d
	q = E
	r = 18
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn21191(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, o, p, q, r, h, s, t, u, i, v, f, j, w int32
	var x, y, k, z, d, e, A, l, B int32
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if q == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	s = Fn729(m, p, h, 8862314, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn18195(m, i-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+92))
	m.StepsLeft = b - 1
	k = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn24553(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(B)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4523(m, j, 8558003, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, l, k, d)
	goto g
}
func Fn21264(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, h, z, i, A, c, e, j, B, k, l, C, n, o, p int32
	var q, D, E, r, f, g, s, t, F, u, G, v, H, w, I, x int32
	var J, K, L int32
	d = 0
	m.StepsLeft = a - 1
	Fn18195(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != h {
		goto e
	}
	c = l0 + 48
	e = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 6 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if j != 1 {
		goto b
	}
	r = e
h:
	f = r
	g = 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 32
	m.StepsLeft = a - 1
	Fn18195(m, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = s - 24
	G = *(*int32)(unsafe.Add(b, uint32(u)))
	if G == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	w = Fn21154(m, f, g, t, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(u)))
	J = *(*int32)(unsafe.Add(b, uint32(x)))
	K = *(*int32)(unsafe.Add(b, uint32(J)+92))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, x, w)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e
	g = E
	goto c
d:
	m.StepsLeft = a - 1
	Fn691(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = h
	o = d
	p = d
	q = 0
	goto d
b:
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, c, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		f = e
		g = l
		goto c
	}
	n = 9
	o = c
	p = k
	q = 35
	goto d
g:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	r = B
	goto h
i:
	v = 0
	m.StepsLeft = a - 1
	Fn4523(m, v, 8542274, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn21438(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, d, B, C, h, D, n, e, o, E, i, j, F, f, k int32
	var p, q, r, s, t, u, c, G, g, v, H, I, J, K, L, w int32
	var x, N, O, P, l, y, Q int32
	_, _ = B, K
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if A != 0 {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if w&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = base.I32_extend16_s(w)
	if l < 0 {
		goto d
	}
	y = l >> 5
e:
	if y != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	d = l0 + 132
	m.StepsLeft = b - 1
	B = Fn17198(m, d, l0+68)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if n < h {
		goto i
	}
	e = n >> 5
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if o&1 != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = base.I32_extend16_s(o)
	if i&2 != 0 {
		goto l
	}
	j = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < 0 {
		goto n
	}
	f = i >> 5
o:
	if h < f {
		goto p
	}
	k = f
q:
	p = f - k
	if e < p {
		goto r
	}
	q = p
s:
	r = 0
	if r <= e {
		goto t
	}
	s = r
u:
	m.StepsLeft = b - 1
	t = Fn17122(m, j+k<<1, 95, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto v
	}
	u = -1
w:
	c = u
x:
	if 0 < c {
		goto y
	}
	m.StepsLeft = b - 1
	K = Fn17198(m, d, l0+196)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
i:
	e = D
	goto j
k:
	c = -1
	goto x
l:
	j = l0 + 138
	goto m
n:
	f = F
	goto o
p:
	k = h
	goto q
r:
	q = e
	goto s
t:
	s = q
	goto u
v:
	u = (t - j) >> 1
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if g < 0 {
		goto z
	}
	v = g >> 5
A:
	if uint32(v) <= uint32(c) {
		goto a
	}
	if uint32(c) <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	I = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(I)
a:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(J)
	m.StepsLeft = b
	return
z:
	v = G
	goto A
B:
	H = g&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(H)
	goto a
c:
	x = l0 + 132
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if N&1 != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
C:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(O)
	goto D
d:
	y = P
	goto e
f:
	Q = l & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(Q)
	goto g
}
func Fn21525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, f, c, g, t, u, v, w, x, h, i int32
	var j, y, z, k, l, d, A, B, C, D, n, E, F, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g < c {
		goto b
	}
	if g <= r {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if l3 != 0 {
		goto f
	}
	d = c
g:
	if 0 < d {
		goto h
	}
d:
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, n, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, l1, c, c, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if h < 0 {
		goto i
	}
	i = h >> 5
j:
	j = w + i
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if k < 0 {
		goto k
	}
	l = k >> 5
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y + l
	d = j
	goto g
i:
	i = x
	goto j
k:
	l = z
	goto l
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, d-1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C&64512 == 55296 {
		goto c
	}
	goto d
	goto d
}
func Fn21547(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, x, i, j, y, e, z, A, k, l, B, f, C, g int32
	var D, n, o, E, F, p, q, r, s, t, u, v, G, H, h, I int32
	var J int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn18195(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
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
		goto c
	}
	p = e
	q = k
	r = 4
g:
	s = 9
	t = p
	u = r
	v = q
h:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	I = Fn21548(m, f+16, C, h, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto d
i:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = H
	goto b
e:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = j
	t = d
	u = d
	v = d
	goto h
c:
	C = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if i == 1 {
		goto j
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	o = 2
	m.StepsLeft = a - 1
	E = Fn715(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	p = g
	q = o
	r = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	f = A
	goto c
j:
	h = 0
	goto b
k:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	h = n
	goto b
}
func Fn21596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, f, D, r, h, E, F, G, H, I, e, l, J, K int32
	var s, L, N, O, P, Q, R, t, n, i, j, S, o, p, T, q int32
	var u, d, v, w, x, g, k, y, z, U, V, W, X, A, Y, Z int32
	var aa, ab, ac, ad, ae, af int32
	_, _, _, _ = O, aa, ac, ae
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C <= 0 {
		goto f
	}
g:
	l = 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J <= 0 {
		goto h
	}
i:
	m.G0 = c + 128
	m.StepsLeft = b
	return l2
f:
	if l0 == 0 {
		goto j
	}
	f = 3
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 944111087 {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		l = l0
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 944111087 {
		e = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if F != 2 {
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if G != 0 {
		e = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if H != 0 {
		e = f
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if I == 0 {
		l = l0
		goto d
	}
	e = f
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto g
j:
	e = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 23198628
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(K)
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, c - -64, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if t < 0 {
		goto k
	}
	n = t >> 5
l:
	if 0 < n {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn17192(m, c - -64)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return 0
k:
	n = R
	goto l
m:
	i = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = c - -64
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if o < 0 {
		goto p
	}
	p = o >> 5
q:
	if uint32(p) <= uint32(i) {
		g = 65535
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if o&2 != 0 {
		goto r
	}
	q = T
s:
	u = q + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if d&63488 != 55296 {
		g = d
		goto b
	}
	if d&1024 == 0 {
		goto t
	}
	if i <= 0 {
		g = d
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if x&64512 != 55296 {
		g = d
		goto b
	}
	g = d + x<<10 - 56613888
b:
	k = g
u:
	if uint32(k) < 65536 {
		goto v
	}
	y = 2
w:
	z = y + i
	m.StepsLeft = b - 1
	U = Fn18332(m, k, 5)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto x
	}
e:
	if z < n {
		i = z
		goto o
	}
	goto n
p:
	p = S
	goto q
r:
	q = j + 6
	goto s
t:
	v = i + 1
	if v == p {
		g = d
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(q+v<<1))))
	if w&64512 != 56320 {
		g = d
		goto b
	}
	k = d<<10 + w - 56613888
	goto u
v:
	y = 1
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn21573(m, W, k, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn21714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, e, p, q, r, g, h, s, t, i, u, j, v, w, c, x int32
	var d, k, l, y, z, A, B, C, f, D, n, E int32
	o = m.G0
	e = o - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn19259(m, e+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(b, _consts[115])))
	if p != 0 {
		goto d
	}
	g = 0
e:
	h = g & 65535
	m.G0 = e + 16
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	i = 0
	m.StepsLeft = a - 1
	Fn18195(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4561(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn4567(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == h {
		goto b
	}
	x = m.G0
	d = x - 16
	m.G0 = d
	if uint32(c) <= 65535 {
		goto h
	}
i:
	n = 0
j:
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn756(m, l1, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = c + 1
		goto g
	}
a:
	m.StepsLeft = a
	return
d:
	g = r
	goto e
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = k
	l = d + 12
	m.StepsLeft = a - 1
	y = Fn19259(m, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = k
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(b, _consts[115])))
	if uint32(c) < uint32(A) {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 8
	f = 0
c:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if D <= 0 {
		n = f
		goto j
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(b, _consts[116]))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	f = C
	goto c
}
func Fn21724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, g, p, q, r, c, s, t, h, u, e int32
	var v, w, x, d, f, y, z, A int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch i - 1 {
	case 0:
		goto a
	default:
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	m.StepsLeft = b - 1
	Fn21692(m, l2, 1, 8545181, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = w
	f = x
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if y != 0 {
		goto h
	}
c:
	d = d + (v<<1&8 ^ 24)
	f = f - 1
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	s = Fn21725(m, l2, p-q, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c + h
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	l = Fn21725(m, l2, j-k, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(o)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, u+16, c)
	goto j
h:
	m.StepsLeft = b - 1
	Fn21724(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, e, f, g, h, d, j, q, r, s int32
	var t, u, v, w, x, y int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 1
	m.StepsLeft = c - 1
	o = Fn21896(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = l0
	f = l1
	g = i - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d) <= 65535 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	m.StepsLeft = c - 1
	Fn22143(m, d, 14011, l2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	v = Fn21896(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
f:
	e = e + 4
	f = f - 1
	g = g - 2
	goto c
e:
	j = 8
	q = d<<(uint(j)%32) | int32(uint32(d&65280)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 2
	goto f
}
func Fn21938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			p = w<<16 | x<<24
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn21939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			p = w<<24 | x<<16
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn22138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, c, A int32
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if base.B2i32(d == 63)|base.B2i32(e != 1) == f {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = 0
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = f
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = e
	A = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = A + 1
	m.StepsLeft = a
	return c
c:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = 63
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn22139(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
d:
	c = -1
	goto a
f:
	if l0 == -1 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn22137(m, l1, 8980959)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= q {
		goto i
	}
	goto d
g:
	if l0 != -1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
	goto a
j:
	m.StepsLeft = a - 1
	h = Fn22137(m, l1, 8414310)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn22139(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g < 0 {
		c = g
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn22137(m, l1, 8925902)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn22173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, g, l, h, n, e, d, o, p, i, q int32
	var j int64
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != 0 {
		goto d
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, _consts[118])) = j
	*(*int64)(unsafe.Add(a, _consts[119])) = j
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	if c != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(e)
	*(*uint16)(unsafe.Add(a, _consts[123])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[124])) = e
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(e)
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int64)(unsafe.Add(a, _consts[117])) = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
	goto g
j:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
	goto i
}
func Fn22245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, i, f, q, r, g, j, k, d, e, s, l, t int32
	var u, v, h, w, x int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[126]))
	if i != 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4557(m, f, 80, 14207, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 57524880
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	d = Fn24553(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	u = Fn4604(m, f, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = g + 4
	goto e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[126])) = f
	h = f
	goto b
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn22449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, w, p, x, y, z, A, B, C, D, E, F, G, H int32
	var q, f, k, l, I, h, r, g, J, n, o, s, t, d, i, K int32
	var L, u, e, N, O, P, Q, R int32
	_, _, _ = G, O, Q
	v = m.G0
	c = v - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if w == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	z = Fn728(m, y, 8851118, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if B&1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k <= 47 {
		goto g
	}
h:
	h = f + 16
	r = c + 28
	g = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = base.B2i32(J == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = g
		goto a
	}
	s = l - n
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= o) != 0 {
		e = g
		goto a
	}
	d = o - 48
	i = n + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if l == i {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto a
	}
	d = d*10 + u
	i = i + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn4523(m, p, 8777365, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	G = Fn545(m, F, 0, 8983924, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn4612(m, q, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
g:
	if k != 45 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto d
	}
	goto h
k:
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	O = Fn4615(m, q, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
a:
	goto k
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
	goto m
}
func Fn22575(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, g, q, h, r, e, i, c, s, t, j, u, k, v int32
	var l, w, x, y, z, A, B, C, f, D, E, n, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 4128
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	e = d - 4168
	i = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	w = Fn22576(m, e, l, l, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.StepsLeft = b - 1
	Fn22571(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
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
c:
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8754946, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	Fn22571(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d - 4088
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	m.StepsLeft = b
	return
h:
	j = 6
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	z = Fn3180(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn22577(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
f:
	n = 6
	goto g
}
func Fn22706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn4604(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn4561(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4604(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn4438(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4647(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn4604(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn4604(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto g
}
func Fn22740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, t, c, u, g int32
	var v, w, x, d, y, h, z, A, B, C int32
	var D, E int64
	_ = r
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn22736(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	if o != 0 {
		goto b
	}
	e = l
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(e) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = t + e<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if u != 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = E
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8409240, f)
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
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
	goto e
f:
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	r = Fn524(m, q, 8716218, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = D
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4699(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn22818(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, d, s, t, u, h, v, w, x, e, i int32
	var y, j, k, f, g, l, z, A, B, C, D, E int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn728(m, p, 8807494, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	i = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if j == 0 {
		goto b
	}
	k = 0
	f = k
	g = k
	l = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(g) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	A = *(*int32)(unsafe.Add(a, uint32(z+f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn22817(m, i, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	f = f + 4
	g = g + 1
	l = D
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = x
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn22816(m, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn22920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, d, S, T, q, c, U, V, W, X, Y, Z, r, aa, s, t int32
	var u, g, e, h, i, v, w, j, x, y, z, A, B, C, ab, D int32
	var ac, E, F, k, f, l, n, G, H, o, I, J, K, L, N, O int32
	var ad, ae, P, af, ag, ah, Q, p, ai int32
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if S != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(q-8)))
	U = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if U == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Y = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = Y
	r = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if r != 0 {
		goto f
	}
	D = c + 32
	m.StepsLeft = a - 1
	Fn756(m, l1, D)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 8971402
	F = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if F == 0 {
		goto g
	}
	k = c + 33
	f = E
	l = 5
	n = F
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(l == G)|(base.B2i32(n != H)|base.B2i32(H == G)) != 0 {
		K = f
		L = n
		goto i
	}
	o = 1
	I = f + o
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if J != 0 {
		k = k + o
		f = I
		l = l - o
		n = J
		goto h
	}
	K = I
	L = 0
i:
	N = K
	O = L
j:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O-ad == 0 {
		goto c
	}
k:
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	P = *(*int32)(unsafe.Add(b, uint32(ae)+36))
	if P == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+88))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, c, af, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = *(*int32)(unsafe.Add(b, uint32(ah)+24))
	if 2 < Q {
		goto b
	}
	p = Q - 3
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn754(m, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = p + 1
	goto l
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	V = *(*int32)(unsafe.Add(b, uint32(q)+16))
	W = *(*int32)(unsafe.Add(b, uint32(V)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = W
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8754682, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn756(m, l1, r+8)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+88))
	t = 8971402
	u = int32(*(*uint8)(unsafe.Add(b, uint32(s+8))))
	if u == 0 {
		goto m
	}
	g = s + 9
	e = t
	h = 5
	i = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 0
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == v)|(base.B2i32(i != w)|base.B2i32(w == v)) != 0 {
		z = e
		A = i
		goto o
	}
	j = 1
	x = e + j
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if y != 0 {
		g = g + j
		e = x
		h = h - j
		i = y
		goto n
	}
	z = x
	A = 0
o:
	B = z
	C = A
p:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if C-ab != 0 {
		goto k
	}
	goto c
m:
	B = t
	C = 0
	goto p
g:
	N = E
	O = 0
	goto j
}
func Fn23148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, i, e, j, f, g, c, b, k int32
	var l, n, o, p, q, r, s int64
	d = 0
	base.MemoryFill(m, l2, d, int32(144))
	if l3 == d {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
		if h&8 == 0 {
			l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
			*(*int64)(unsafe.Add(a, uint32(l2)+48)) = l
			i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			e = i&511 | 32768
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
			n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
			c = e
			b = l1 + 4
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			f = j&511 | 16384
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
			o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
			c = f
			b = l1 + 4
		}
	} else {
		g = 16895
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
		p = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+172)))
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = p
		c = g
		b = l0 + 172
	}
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = r
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if k&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c & 65389
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 12
	if l3 == 0 {
		s = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = -1
	return
}
func Fn23165(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, g, l, n, o, d, p, q, r, h, s, c, t, u int32
	var v, i, w, e, x, y int32
	_, _ = j, l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn23163(m, l0+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	if q&256 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn3172(m, f, 3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	l = Fn3172(m, g, 3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if u&256 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto j
m:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if x&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn23391(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, c, n, F, G, o, H, p, I, q, J, r, i, K, s int32
	var e, L, t, u, j, k, v, w, N, O, x, f, y, g, z, P int32
	var d, Q, R, S, T, U, V, W, h, X, Y, A, B, C, D, Z int32
	_ = R
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == l {
		goto f
	}
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != p {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c != e {
		goto h
	}
	d = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q < 0 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if U&64 != 0 {
		goto l
	}
	h = d
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if n != 0 {
		goto n
	}
o:
	o = 0
	m.StepsLeft = b - 1
	Fn4523(m, o, 8462118, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	if F == G {
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, B, D, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	A = r
	B = p
	C = l
	D = r
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = Y + 16
	B = 3
	C = i
	D = 1
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto p
	}
	x = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto c
	}
	if f != 0 {
		x = f
		goto q
	}
	g = y
c:
	z = g
r:
	if z == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	d = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	u = t + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		g = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		u = k
		j = j + 4
		goto t
	}
	g = w
	goto c
s:
	z = 0
	goto r
j:
	m.StepsLeft = b - 1
	R = Fn4431(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T < 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn4425(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto m
}
func Fn23456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, f, q, r, s, t, u, g, v, i int32
	var d, e, w, j, x int32
	_ = t
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8851118, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	f = Fn4555(m, 57530296, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4700(m, g+32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	d = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto d
	}
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = f
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	t = Fn545(m, s, 0, 8426051, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, j, i, d)
	goto e
}
func Fn23500(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, f, I, g, J, v, w, j, k int32
	var x, y, K, L, z, h, A, i, B, N, l, C, O, n, o, p int32
	var q, r, P, D, E, Q, R, s, S, T int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = c
h:
	C = 1
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 3
	o = e
	p = C
	q = O + 16
	r = 0
c:
	m.StepsLeft = b - 1
	Fn691(m, n, p, q, r, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	D = f - 32
	E = f - 12
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	T = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	m.StepsLeft = b
	return
f:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = t
		o = d
		p = d
		q = d
		r = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == c {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
b:
	B = i
m:
	if B != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[130]))
	l = N
	goto h
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto n
	}
	w = v + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto o
	}
	i = y
	goto b
n:
	B = 0
	goto m
i:
	n = 9
	o = e
	p = C
	q = d
	r = 18
	goto c
j:
	m.StepsLeft = b - 1
	Fn4700(m, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn23543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, k, g, h, l, i, n, o, p, x, q, j, y, z int32
	var A, r, B, s, c, d, C, D, E, t, F, G, u, H, I, e int32
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(v) <= uint32(w) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(k-257) < 4294967040 {
		goto b
	}
	g = k
	h = l2 + 16
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if g == l {
		p = l
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = 255
	if base.B2i32(base.B2i32(uint32((i&223-65)&n) < 26)|base.B2i32(uint32((i-48)&n) < 10) == 0)&base.B2i32(i&254 != 44) != 0 {
		goto b
	}
	o = 1
	g = g - o
	h = h + o
	goto d
a:
	m.StepsLeft = b
	return e
e:
	if p == -1 {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x+(j+y<<1)-4086) < 4294963199 {
		e = f
		goto a
	}
	if j != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = l0 + A
	B = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(B)
	s = l2 + 16
	c = r + 6
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < C {
		goto i
	}
	t = c - 5
	F = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(I)
	e = l0
	goto a
c:
	goto e
b:
	p = -1
	goto c
f:
	base.MemoryCopy(m, l0, q+16, j)
	goto g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	E = 47
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(D)
	c = c + 2
	d = d + 1
	goto h
j:
	base.MemoryCopy(m, c, s, u)
	goto k
}
func Fn23669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, u, v, e, w, g, h, x, i, j, k, y int32
	var l, n, d, z, o, f, p, A, B, C, D, E, F int32
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 14
	m.StepsLeft = b - 1
	u = Fn728(m, t, 8810590, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if w == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-72)))
	if i != 0 {
		goto f
	}
g:
	k = 0
	m.StepsLeft = b - 1
	Fn4523(m, k, 8754710, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(e-68)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	m.StepsLeft = b - 1
	C = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.StepsLeft = b - 1
	Fn23670(m, p, E, base.B2i32(B == 2), l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto d
	}
	d = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto j
	}
d:
	f = 0
l:
	if f != 0 {
		p = f
		goto c
	}
	goto h
e:
	g = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if g != 0 {
		goto i
	}
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8754710, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		p = j
		goto c
	}
	goto g
k:
	f = d
	goto l
}
func Fn23842(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, y, z, A, e, g, j, h, B, p, f, q, r, i int32
	var C, k, l, s, t, n, u, o, d, v int32
	_ = C
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	y = Fn728(m, x, 8627448, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != -1 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(A-16)))
	if e != 0 {
		goto g
	}
b:
	v = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = v
	goto f
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = -1
	if e == 0 {
		d = j
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if h == 0 {
		d = j
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if B != 1 {
		d = j
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = p
	f = p
	q = h + 48
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = f + 1
	i = *(*int32)(unsafe.Add(b, uint32(q)))
	C = base.B2i32(g <= f)
	if g <= f {
		goto j
	}
	if i != 0 {
		f = r
		q = i
		goto i
	}
j:
	if i != 0 {
		o = i
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(h)+44))
	if l == k {
		d = k
		goto a
	}
	if g <= f {
		o = l
		goto c
	}
	s = l
	t = g - r + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if n == 0 {
		d = k
		goto a
	}
	u = t - 1
	if u != 0 {
		s = n
		t = u
		goto k
	}
	o = n
c:
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = o
	d = 1
a:
	if d == 1 {
		v = 3
		goto h
	}
	goto b
	goto b
}
func Fn23882(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, p, q, k, r, s, g, t, d, u, v, h, w, i int32
	var x, y, j, z, A, B, l, C, n, D, E, e int32
	_, _ = p, u
	o = m.G0
	f = o - 32
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = s
e:
	if g == 0 {
		goto f
	}
	h = -1
	if g == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = w
h:
	if i == 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x != 16 {
		e = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn5341(m, y, 8924946)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j < 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto i
	}
	n = j
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5372(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = n
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 9075684
	c = 0
	m.StepsLeft = b - 1
	p = Fn5544(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8527702, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	g = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9075356
	d = 0
	m.StepsLeft = b - 1
	u = Fn5544(m, d, d, d, t, d, 25, 1, 3, d, d, d, d, d, 8527702, f+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = -1
	goto a
g:
	i = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn5341(m, B, 9076877)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		e = h
		goto a
	}
	n = j + l
	goto j
}
func Fn23938(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, b, j, k, l, f, n, o, p, q, g, h, r, s, t int32
	var u, v, w, i int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -16
	if k == 8 {
		goto c
	}
	f = e
d:
	m.StepsLeft = d - 1
	n = Fn729(m, j, f, 9026033, b)
	a = m.M
	d = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = d - 1
	v = Fn23902(m, g, s, t, u)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	m.StepsLeft = d
	return
c:
	f = l0 + 16
	goto d
a:
	m.StepsLeft = d
	return
e:
	h = 0
	m.StepsLeft = d - 1
	Fn4523(m, h, 8461498, h)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn23947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, e, o, p, q, r, f, g, s, t, h, u int32
	var v, w, i, x, y, z, A, B, j int32
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn729(m, k, e, 8808644, d+-48)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = 0
	m.StepsLeft = b - 1
	u = Fn24862(m, t, h, h)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	A = Fn23905(m, f, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8461498, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8703604
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if v == 8 {
		goto i
	}
	i = 2
j:
	m.StepsLeft = b - 1
	Fn698(m, i, 8604112, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
g:
	j = 2
	goto h
}
func Fn23951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, d, f, ac, E, ad, ae, af, ag, ah, F, G, p, g, q, h int32
	var r, H, ai, aj, s, I, J, K, t, u, ak, al, am, an, L, N int32
	var v, i, w, j, x, O, ao, ap, y, P, Q, R, z, A, aq, ar int32
	var as, at, e, au, av, aw, ax, k, c, S, B, C, T, U, ay, n int32
	var V, az, o, W, aA, aB, aC, X, Y, aD, aE, l, Z, aF, D, aG int32
	var aH, aa int32
	ab = m.G0
	d = ab - 4240
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn5203(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	aa = 0
j:
	m.G0 = d + 4240
	m.StepsLeft = a
	return aa
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn5218(m, l0, 8927027)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5214(m, f, E)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, E)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(f)))
	if ah == 0 {
		e = l0
		goto d
	}
	F = 8976517
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G != 0 {
		goto k
	}
	K = F
l:
	t = K
	u = 0
e:
	m.StepsLeft = a - 1
	ak = Fn24439(m, u)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	am = Fn24439(m, al)
	b = m.M
	a = m.StepsLeft
	if ak-am == 0 {
		goto m
	}
	L = 8973685
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N != 0 {
		goto n
	}
	R = L
o:
	z = R
	A = 0
f:
	m.StepsLeft = a - 1
	aq = Fn24439(m, A)
	b = m.M
	a = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	as = Fn24439(m, ar)
	b = m.M
	a = m.StepsLeft
	if aq-as != 0 {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if at == 0 {
		goto b
	}
	e = l0 + 16
d:
	m.StepsLeft = a - 1
	au = Fn1441(m, e, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	k = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto s
	}
t:
	c = d + 144
	S = 0
	if k == S {
		goto u
	}
	B = c + k
	C = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = C + (B - 1)
	if uint32(T) < uint32(c) {
		goto w
	}
	U = C - 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if ay == 47 {
		C = U
		goto v
	}
	n = U
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = n + B
	if uint32(c) <= uint32(V) {
		goto y
	}
	aB = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aB)
	l = 1
c:
	if l == 0 {
		D = l1
		goto g
	}
	Z = 0
	base.MemoryFill(m, d, Z, int32(144))
	m.StepsLeft = a - 1
	aF = Fn24830(m, c, d, Z)
	b = m.M
	a = m.StepsLeft
	if aF != 0 {
		goto b
	}
	D = l1
g:
	m.StepsLeft = a - 1
	Fn5202(m, f)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = D
	goto j
b:
	m.StepsLeft = a - 1
	Fn5202(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
k:
	p = l0 + 1
	g = F
	q = 7
	h = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	H = 0
	if base.B2i32(r == H)|base.B2i32(q == H) != 0 {
		t = g
		u = h
		goto e
	}
	if h != r {
		goto A
	}
B:
	s = 1
	I = g + s
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if J != 0 {
		p = p + s
		g = I
		q = q - s
		h = J
		goto z
	}
	K = I
	goto l
A:
	m.StepsLeft = a - 1
	ai = Fn24439(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn24439(m, r)
	b = m.M
	a = m.StepsLeft
	if ai != aj {
		t = g
		u = h
		goto e
	}
	goto B
m:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if an == 0 {
		goto b
	}
	e = l0 + 7
	goto d
n:
	v = l0 + 1
	i = L
	w = 16
	j = N
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = 0
	if base.B2i32(x == O)|base.B2i32(w == O) != 0 {
		z = i
		A = j
		goto f
	}
	if j != x {
		goto D
	}
E:
	y = 1
	P = i + y
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Q != 0 {
		v = v + y
		i = P
		w = w - y
		j = Q
		goto C
	}
	R = P
	goto o
D:
	m.StepsLeft = a - 1
	ao = Fn24439(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ap = Fn24439(m, x)
	b = m.M
	a = m.StepsLeft
	if ao != ap {
		z = i
		A = j
		goto f
	}
	goto E
p:
	D = l0
	goto g
q:
	m.StepsLeft = a - 1
	aw = Fn1443(m, e, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto r
s:
	base.MemoryCopy(m, d+144, e, k)
	goto t
u:
	l = 0
	goto c
w:
	aE = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aE)
	l = 1
	goto c
F:
	X = k + o
	Y = 1
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(c+X+Y))) = uint8(aD)
	l = X + Y
	goto c
G:
	aC = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aC)
	l = 1
	goto c
y:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if az != 47 {
		n = n - 1
		goto x
	}
	o = n
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + B
	if uint32(W) < uint32(c) {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aA != 47 {
		goto F
	}
	o = o - 1
	goto H
}
func Fn23952(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, f, k, y, l, z, c, A, n, o, B, p, C, d, q int32
	var r, D, g, h, i, j, E, s, t, F, u, G, H, v, I, w int32
	var J, K int32
	e = 0
	x = m.G0
	f = x - 4112
	m.G0 = f
	k = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != k {
		goto e
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		d = p
		goto d
	}
	C = *(*int32)(unsafe.Add(b, 12))
	s = 0
	t = C
g:
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn23951(m, s+16, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn23876(m, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn23953(m, l0, l1, v, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = f + 4112
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, g, h, 0, j, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = k
		h = e
		i = e
		j = e
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	D = Fn24553(m, d+q)
	b = m.M
	a = m.StepsLeft
	if r == D {
		s = d
		t = r
		goto g
	}
	g = 9
	h = 1
	i = c
	j = q
	goto c
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, c, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto d
	}
	g = 9
	h = n
	i = c
	j = 16
	goto c
h:
	m.StepsLeft = a - 1
	Fn703(m, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8638952, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	w = 0
	m.StepsLeft = a - 1
	Fn4523(m, w, 8543469, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, c, n, I, s, J, t, ai, u, l, d int32
	var o, e, K, i, aj, L, v, p, w, N, O, P, Q, x, R, S int32
	var y, T, U, z, A, B, ak, V, q, C, r, W, X, Y, f, g int32
	var h, Z, aa, ab, ac, ad, ae, af, j, ag, ah, al, am int32
	_ = aj
	k = l1
	if k == 0 {
		goto g
	}
	D = 1
	E = int32(uint32(l2)>>11) & 3
	switch E - D {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		G = D
		H = E
	}
k:
	m.StepsLeft = b - 1
	c = Fn24565(m, 20)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	n = Fn24565(m, k+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
o:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(I)
	if G != 0 {
		goto p
	}
	s = 0
	if c == s {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto r
	}
	ag = J
s:
	ah = ag
t:
	if ah != 5 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn24566(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn24566(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	G = 0
	H = F
	goto k
h:
	F = 2
	goto c
j:
	if l3 != 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return 0
i:
	F = 4
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto y
l:
	if l3 != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto A
m:
	if l3 != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto C
n:
	base.MemoryCopy(m, n, l0, k)
	goto o
p:
	m.StepsLeft = b
	return c
q:
	ah = 1
	goto t
r:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 1
	l = 0
	d = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + ai
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 0 <= base.I32_extend8_s(e) {
		goto F
	}
	i = 1
	aj = base.B2i32(e&224 == 192)
	if e&224 == 192 {
		goto G
	}
	if e&240 == 224 {
		goto H
	}
	L = 0
	if e&248 != 240 {
		f = L
		g = d
		h = i
		goto a
	}
	v = L
	p = 3
	w = 7
d:
	N = l + p
	if uint32(t) <= uint32(N) {
		goto I
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if O&192 != 128 {
		goto J
	}
	P = e & w
	Q = P << 6
	x = Q | O&63
	if e&224 == 192 {
		goto K
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if R&192 != 128 {
		goto L
	}
	S = x << 6
	y = S | R&63
	if v != 0 {
		goto M
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if T&192 != 128 {
		goto N
	}
	U = y << 6
	z = U | T&63
	A = U
	B = y
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[134])))
	if uint32(z) < uint32(ak) {
		goto O
	}
	V = 0
	if base.B2i32(B&131040 == 864)|base.B2i32(1114111 < uint32(A)) != 0 {
		f = V
		g = d
		h = i
		goto a
	}
	q = V
	C = N
	r = d
f:
	W = C + 1
	if uint32(W) < uint32(t) {
		u = q
		l = W
		d = r
		goto E
	}
	X = q
	Y = r
P:
	f = X
	g = Y
	h = 0
a:
	switch H {
	case 0:
		goto Q
	case 1:
		goto R
	case 2, 3:
		goto S
	default:
		j = 4
	case 5:
		goto T
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ag = j
	goto s
D:
	X = 1
	Y = s
	goto P
F:
	if int32(1)<<(uint(e)%32)&9728 != 0 {
		goto U
	}
	K = 0
V:
	if base.B2i32(31 < uint32(e))|K != 0 {
		q = u
		C = l
		r = d
		goto f
	}
	q = u
	C = l
	r = 1
	goto f
U:
	K = base.B2i32(uint32(e) <= 13)
	goto V
G:
	v = 0
	p = 1
	w = 31
	goto d
H:
	v = 1
	p = 2
	w = 15
	goto d
I:
	f = 0
	g = d
	h = i
	goto a
J:
	f = 0
	g = d
	h = i
	goto a
K:
	z = x
	A = Q
	B = P
	goto e
L:
	f = 0
	g = d
	h = i
	goto a
M:
	z = y
	A = S
	B = x
	goto e
N:
	f = 0
	g = d
	h = i
	goto a
O:
	f = 0
	g = d
	h = i
	goto a
T:
	j = 5
	goto b
Q:
	ac = 1
	if (f^-1|g)&ac == 0 {
		j = ac
		goto b
	}
	ad = 4
	if f&g != 0 {
		goto W
	}
	ae = 3
X:
	if h != 0 {
		goto Y
	}
	af = ae
Z:
	j = af
	goto b
R:
	if g != 0 {
		goto aa
	}
	aa = 1
ab:
	if f != 0 {
		goto ac
	}
	ab = 5
ad:
	j = ab
	goto b
S:
	if h != 0 {
		goto ae
	}
	Z = 2
af:
	j = Z
	goto b
ae:
	Z = 5
	goto af
aa:
	aa = 5
	goto ab
ac:
	ab = aa
	goto ad
W:
	ae = ad
	goto X
Y:
	af = ad
	goto Z
u:
	m.StepsLeft = b
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto w
}
func Fn24192(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, o, p, q, r, s, g, t, u, h, v int32
	var d, w, e, x, y, z, A, B, C int32
	var D, i int64
	j = m.G0
	c = j - 4128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8861128, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn1446(m, f+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 16
	m.StepsLeft = b - 1
	t = Fn1443(m, s+g, c+g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn24134(m, c+16, 0, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if e == 0 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)+48))
	i = D
h:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	A = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	B = Fn98(m, d, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = c + 4128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	h = 0
	m.StepsLeft = b - 1
	Fn24279(m, h, 2, 8394459, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
g:
	i = -1
	goto h
}
func Fn24236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, r, s, d, D, E, F, G, H, I, J int32
	var t, j, k, K, u, L, h, i, N, O, v, l, e, n, g, P int32
	var o, Q, w, x, p, f int32
	var q int64
	y = m.G0
	c = y - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	m.StepsLeft = b - 1
	A = Fn728(m, z, 8617491, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = C - 32
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	E = Fn24204(m, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	q = Fn24137(m, d, I, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= q {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d != 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = 0
	m.StepsLeft = b - 1
	K = Fn24052(m, d, q, k, k)
	a = m.M
	b = m.StepsLeft
	if K == k {
		p = -1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if u&2 != 0 {
		goto m
	}
	if u&8 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = L + base.I32_wrap_i64(q)<<4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+72))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	v = N
	l = O
p:
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(t == l)&base.B2i32(j == v) == 0 {
		goto q
	}
	o = 0
	if e == o {
		p = o
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Q & -17
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(l)
	p = o
d:
	f = p
c:
	if 0 <= f {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	Fn23968(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
n:
	m.StepsLeft = b - 1
	Fn23968(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
o:
	v = -2118778880
	l = 3
	goto p
q:
	if e != 0 {
		g = e
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn24046(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	if n != 0 {
		g = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn23968(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(g+9))) = uint8(t)
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P | 16
	f = 0
	goto c
r:
	m.StepsLeft = b - 1
	Fn24048(m, e)
	a = m.M
	b = m.StepsLeft
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	f = x
	goto c
}
func Fn24272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, c, k, p, q, h, l, r, s, i, f, t, d, e, u int32
	var n, v, w, g int32
	j = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto d
	}
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == h {
		goto e
	}
	m.StepsLeft = b - 1
	r = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = r
	f = h
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch t - 4 {
	case 0:
		goto f
	default:
		g = 1
	case 2:
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.G0 = c + 16
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b - 1
	p = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = j
		f = p
		goto c
	}
b:
	m.StepsLeft = b
	return 0
e:
	i = 0
	f = h
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	g = 4
	goto a
g:
	if f == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[68]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w
		g = 6
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(v)
	g = 262
	goto a
h:
	base.MemoryCopy(m, n, f, d)
	goto i
}
func Fn24344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, l, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	g = l & 65535
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn24362(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn24482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, q, k, c, l, n, o, p, r, s, b int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[136]))
	if h != 0 {
		goto e
	}
	i = 74433188
	*(*int32)(unsafe.Add(a, _consts[136])) = i
	j = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		b = 1
		goto b
	}
	k = f - 194
	if 50 < uint32(k) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[137])))
	l = 6
	if base.B2i32(c<<(uint(l1*l-l)%32) < 0)&base.B2i32(uint32(l1) <= 3) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = int32(uint32(n) >> 3)
	if 7 < uint32(o-16|(o+c>>26)) {
		goto a
	}
	p = n - 128 | c<<6
	if 0 <= p {
		b = 2
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(r-128) {
		goto a
	}
	if 0 <= p<<6 {
		b = 3
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(s-128) {
		goto a
	}
	b = 4
b:
	d = b
c:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[28])) = 25
	b = -1
	goto b
d:
	d = base.B2i32(g != 0)
	goto c
e:
	j = h
	goto f
}
func Fn24504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, g, ae, af, ag, y, z, A, ah, h, n, ai, B, C, D, E int32
	var o, F, p, i, j, k, G, aj, H, I, J, f, ak, K, L, N int32
	var al, O, q, P, Q, am, R, r, s, S, an, t, T, U, ao, ap int32
	var d, V, aq, e, u, ar, W, c, X, as, v, w, at, au, av, Y int32
	var Z, aa, aw, ab, ac, ax, ay, l, az, x int32
	_, _, _, _ = ak, au, aw, az
	ad = 8810862
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if ae == g&255 {
		goto e
	}
	af = 8810863
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ag == g&255 {
		i = af
		j = 3
		goto a
	}
	y = 2
	z = 8810864
	A = g & 255
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if base.B2i32(A == ah)|1 == 0 {
		goto f
	}
	F = z
	p = y
g:
	if p == 0 {
		goto h
	}
	i = F
	j = p
a:
	k = i
	G = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g&255 == aj {
		goto j
	}
	H = 1
	I = G - H
	if I != 0 {
		k = k + H
		G = I
		goto i
	}
h:
	J = 0
k:
	if J == 0 {
		goto l
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = base.B2i32(f == 114)
	if f == 114 {
		goto m
	}
	K = 268435456
n:
	L = 43
	m.StepsLeft = b - 1
	N = Fn24545(m, l1, L)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if al == L {
		goto o
	}
	O = 0
p:
	if O != 0 {
		goto q
	}
	q = K
r:
	P = 120
	m.StepsLeft = b - 1
	Q = Fn24545(m, l1, P)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if am == P {
		goto s
	}
	R = 0
t:
	if R != 0 {
		goto u
	}
	r = q
v:
	if f == 114 {
		goto w
	}
	s = r | 4096
x:
	if f == 119 {
		goto y
	}
	S = s
z:
	an = m.G0
	t = an - 16
	m.G0 = t
	m.StepsLeft = b - 1
	T = Fn24377(m, l0, t+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	U = -1
	if T == U {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	ap = Fn24370(m, T, ao, S|base.B2i32(f == 97))
	a = m.M
	b = m.StepsLeft
	d = ap
B:
	m.G0 = t + 16
	if d < 0 {
		x = 0
		goto b
	}
	V = 0
	aq = m.G0
	e = aq - 32
	m.G0 = e
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b - 1
	ar = Fn24539(m, 8810862, u, 4)
	a = m.M
	b = m.StepsLeft
	if ar == V {
		goto C
	}
	W = 0
	m.StepsLeft = b - 1
	c = Fn24565(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == W {
		l = W
		goto c
	}
	X = 0
	base.MemoryFill(m, c, X, int32(112))
	m.StepsLeft = b - 1
	as = Fn24544(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	if as == X {
		goto D
	}
	w = V
E:
	m.StepsLeft = b - 1
	at = Fn24544(m, l1, 101)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto F
	}
	Y = u
G:
	if Y&255 == 97 {
		goto H
	}
	ac = w
I:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if ac&8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ax = Fn24382(m, d)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15850
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15851
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15852
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15853
	m.StepsLeft = b - 1
	ay = Fn24518(m, c)
	a = m.M
	b = m.StepsLeft
	l = ay
c:
	m.G0 = e + 32
	if l != 0 {
		x = l
		goto b
	}
	m.StepsLeft = b - 1
	az = Fn24360(m, d)
	a = m.M
	b = m.StepsLeft
	x = 0
b:
	m.StepsLeft = b
	return x
e:
	i = ad
	j = 4
	goto a
f:
	h = z
	n = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	B = ai ^ A*16843009
	C = -2139062144
	if (16843008-B|B)&C != C {
		i = h
		j = n
		goto a
	}
	D = 4
	E = h + D
	o = n - D
	if 3 < uint32(o) {
		h = E
		n = o
		goto J
	}
	F = E
	p = o
	goto g
j:
	J = k
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	m.StepsLeft = b
	return 0
m:
	K = 67108864
	goto n
o:
	O = N
	goto p
q:
	q = 335544320
	goto r
s:
	R = Q
	goto t
u:
	r = q | 16384
	goto v
w:
	s = r
	goto x
y:
	S = s | 32768
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[28])) = 44
	d = U
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	l = 0
	goto c
D:
	if u == 114 {
		goto K
	}
	v = 4
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto E
K:
	v = 8
	goto L
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	au = Fn24344(m, d, 2, e+16)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Y = av
	goto G
H:
	Z = 0
	m.StepsLeft = b - 1
	aa = Fn24344(m, d, 3, Z)
	a = m.M
	b = m.StepsLeft
	if aa&1 == Z {
		goto M
	}
N:
	ab = w | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa | 1
	m.StepsLeft = b - 1
	aw = Fn24344(m, d, 4, e)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn24517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, o, p, q, n, x, r, y, s, g, z, A, B, t, C int32
	var e, D, u, h, E, v, F, G, i, j, k, d, H, f, w, I int32
	l = 0
	c = l1 * l2
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n + x
	r = 0
e:
	if r != 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(s-g) < uint32(c) {
		goto g
	}
	if c == 0 {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if C < t {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	e = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0+c)-1))))
	if D == 10 {
		goto i
	}
	u = e - 1
	if c+u != 0 {
		e = u
		goto h
	}
	i = l0
	j = g
	k = 0
	d = c
b:
	if d != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + d
	f = d + k
a:
	if c == f {
		goto l
	}
	I = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return I
c:
	s = o
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto a
	}
m:
	m.StepsLeft = b
	return 0
i:
	h = e + c
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	if uint32(v) < uint32(h) {
		f = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = l0 + h
	j = G
	k = h
	d = 0 - e
	goto b
j:
	base.MemoryCopy(m, j, i, d)
	goto k
l:
	if l1 != 0 {
		goto n
	}
	w = 0
o:
	m.StepsLeft = b
	return w
n:
	w = l2
	goto o
}
func Fn24632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, l, n, o, p, e, q, r, c, s, t int32
	var u, v, w, x, y, z, A, f, B int32
	_, _ = t, x
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l7)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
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
	Fn11754(m, 9076928, 0, l7)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, d, d)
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
	j = Fn10838(m, l0, l1, l2, 116, 8823663, 0, 5997, l5, l6, 6001, 6002)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
d:
	m.StepsLeft = a - 1
	l = Fn10838(m, l0, l1, l2, 116, 8824327, 0, 5997, l5, l6, 6001, 6003)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
e:
	if l2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8893(m, r, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn10835(m, c, l2, c, c, c, 6004, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8721931)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	t = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn24638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, d, k, l, n, o, p, q, e, r, s, t, c, u, v int32
	var w, x, g, y, z, A, B, C, D, h, E, F, G, i, H int32
	_, _, _ = r, v, A
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&132 != 0 {
		goto f
	}
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l7)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, i, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8721931)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, h, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l2 == 0 {
		goto b
	}
	f = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn8893(m, j, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto c
	}
	if l5 != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn7176(m, 6006, l0, l9, d, l2, o, 5987, l0+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(0 < p)
c:
	m.StepsLeft = a - 1
	r = Fn6329(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	l = Fn7188(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = f
		goto c
	}
	goto h
f:
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8893(m, t, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = 0
	m.StepsLeft = a - 1
	y = Fn7176(m, 6008, l0, l8, c, l2, x, g, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < y)
i:
	m.StepsLeft = a - 1
	v = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn24660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, n, i, j, k, e, l, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	p = o & l4
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = e
	goto b
d:
	k = l1 + j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = k
	goto b
a:
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < l1 {
		goto h
	}
	if uint32(d) < uint32(0-l1) {
		goto i
	}
	j = d
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h) < uint32(l1) {
		goto j
	}
	e = l1
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 < 0 {
		goto k
	}
	f = l1 + c
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) < uint32(f) {
		goto l
	}
	e = f
	goto c
k:
	if !(uint32(c) < uint32(0-l1)) {
		j = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
}
func Fn24785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, e, j, k, l, a, n, f, o, p, q, d, r, g, h int32
	i = m.G0
	e = i - 16
	m.G0 = e
	m.StepsLeft = b - 1
	Fn18195(m, 0)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn21728(m, l0, e+12)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(e)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 3596
		goto a
	}
	if 919551 < uint32(a) {
		d = 13368
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[142]))))
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[143]))))
	d = a&31 + q<<2
a:
	r = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[143]))))
	if r&3 == l2 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = h
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[143]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[143]))))
	d = a&31 + o<<2
	goto a
i:
	f = 640
	goto j
f:
	g = 3
	goto g
}
